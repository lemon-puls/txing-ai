package ops

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/cloudwego/eino/schema"

	"txing-ai/internal/domain"
	"txing-ai/internal/global"
	"txing-ai/internal/global/logging/log"
)

// 默认配置（config.yaml 的 ops_agent 段缺省时生效）
const (
	defaultModelName = "deepseek-v3"
	defaultMaxRounds = 8
	// opsHistoryWindow 发送给 LLM 的历史消息窗口大小（从最新往前数）
	opsHistoryWindow = 20

	auditStatusFailed  = "failed"
	auditStatusSuccess = "completed"
)

// proposalOnlyPlaceholder 纯提案消息（无正文）发给 LLM 时的占位文本，避免空 content 请求部分渠道报 400
const proposalOnlyPlaceholder = "（生成了录入提案）"

// appendAndSaveSession 持久化助手消息，失败只记日志不阻断响应
func appendAndSaveSession(db *gorm.DB, session *domain.OpsChatSession, msg domain.OpsChatMessage) {
	session.AppendAssistantMessage(msg)
	if err := session.Save(db); err != nil {
		log.Error("保存运营助手会话失败", zap.Int64("sessionId", session.Id), zap.Error(err))
	}
}

// buildOpsHistory 将持久化消息转换为 LLM 历史窗口（跳过失败消息，补充工具调用与统一交互摘要）。
// 工具调用摘要用于后续追问/复盘/Skill 沉淀，避免模型丢失上一轮执行步骤与结果。
func buildOpsHistory(messages []domain.OpsChatMessage) []*schema.Message {
	start := 0
	if len(messages) > opsHistoryWindow {
		start = len(messages) - opsHistoryWindow
	}
	window := messages[start:]

	history := make([]*schema.Message, 0, len(window))
	for i := range window {
		m := &window[i]
		if m.Role == "user" {
			history = append(history, schema.UserMessage(m.Content))
			continue
		}
		// 失败的空消息不进历史，避免误导模型
		if m.Content == "" && m.Error != "" {
			continue
		}
		// 剥离历史消息开头的英文开场白：留在历史里会被当作 few-shot 模仿，导致回复继续以英文开场
		content := strings.TrimSpace(stripLatinOpening(m.Content))
		if content == "" {
			switch {
			case len(m.Interactions) > 0:
				content = "（生成了统一交互请求）"
			case len(m.Proposals) > 0:
				content = proposalOnlyPlaceholder
			case len(m.ToolCalls) > 0:
				content = "（已调用工具）"
			case m.Content == "":
				continue // 无正文无交互的消息用占位保证格式
			default:
				content = "（上一轮助手回复）"
			}
		}
		if len(m.ToolCalls) > 0 {
			content += "\n\n" + formatToolCallsForHistory(m.ToolCalls)
		}
		if len(m.Interactions) > 0 {
			content += "\n\n" + formatInteractionsForHistory(m.Interactions)
		}
		history = append(history, schema.AssistantMessage(content, nil))
	}
	return history
}

// formatToolCallsForHistory 将一轮内的工具调用去重后压缩成历史摘要（工具名 + 参数 + 结果片段）
func formatToolCallsForHistory(calls []domain.OpsChatToolCall) string {
	type chosen struct {
		name, params, result, status string
	}
	order := make([]string, 0, len(calls))
	byID := map[string]*chosen{}
	for i := range calls {
		tc := &calls[i]
		key := tc.Id
		if key == "" {
			key = fmt.Sprintf("idx-%d", i)
		}
		c, ok := byID[key]
		if !ok {
			c = &chosen{}
			byID[key] = c
			order = append(order, key)
		}
		if tc.Name != "" {
			c.name = tc.Name
		}
		if tc.Params != "" {
			c.params = tc.Params
		}
		if tc.Result != "" {
			c.result = tc.Result
		}
		if tc.Status != "" {
			c.status = tc.Status
		}
	}
	var b strings.Builder
	b.WriteString("（本轮工具调用摘要）")
	for _, key := range order {
		c := byID[key]
		fmt.Fprintf(&b, "\n- %s", c.name)
		if c.params != "" {
			b.WriteString(" 参数=" + truncateHistoryText(c.params, 300))
		}
		if c.result != "" {
			b.WriteString(" 结果=" + truncateHistoryText(c.result, 500))
		}
		if c.status != "" {
			b.WriteString(" 状态=" + c.status)
		}
	}
	return b.String()
}

// buildContinuationInput 构造统一交互完成后的自动继续指令（不落库为用户消息）。
// 让 Agent 基于真实交互结果自动继续任务，而不是等待用户再手动催促。
func buildContinuationInput(in *domain.OpsAgentInteraction) string {
	if in == nil {
		return "用户已完成交互，请根据当前会话上下文继续执行任务。"
	}
	title := in.Title
	result := strings.TrimSpace(in.Result)
	errMsg := strings.TrimSpace(in.Error)
	switch in.Status {
	case domain.OpsInteractionStatusAnswered:
		return fmt.Sprintf("用户已回答你的提问「%s」，回答内容：%s。请基于该回答继续完成之前的任务或执行下一步；不要再次重复相同的问题。", title, result)
	case domain.OpsInteractionStatusExecuted, domain.OpsInteractionStatusConfirmed:
		return fmt.Sprintf("管理员已确认操作「%s」，服务端已执行完成。执行结果：\n%s\n请根据真实执行结果继续后续步骤；如任务已全部完成，请向用户简洁总结结果；如需进一步操作，请按需调用工具（写操作仍会生成新的确认卡片）。", title, result)
	case domain.OpsInteractionStatusFailed:
		detail := result
		if detail == "" {
			detail = errMsg
		}
		return fmt.Sprintf("管理员已确认操作「%s」，但服务端执行失败：%s。请向用户说明失败原因并给出可执行的下一步建议，不要伪造成功。", title, detail)
	case domain.OpsInteractionStatusCancelled:
		return fmt.Sprintf("管理员取消了操作「%s」。请根据当前任务状态确认是否需要调整方案或结束，不要继续执行该操作。", title)
	default:
		return fmt.Sprintf("用户已处理统一交互「%s」（状态：%s，结果：%s），请根据当前会话上下文继续。", title, in.Status, result)
	}
}

// formatInteractionsForHistory 将历史消息中的统一交互摘要回喂给 LLM，
// 让后续轮次知道之前问过什么、用户确认/取消了什么以及执行结果（不展开大段载荷）。
func formatInteractionsForHistory(items []domain.OpsInteraction) string {
	if len(items) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("（上一轮统一交互记录）")
	for i := range items {
		it := &items[i]
		status := it.Status
		if status == "" {
			status = domain.OpsInteractionStatusPending
		}
		fmt.Fprintf(&b, "\n- [%s] %s（id=%d）状态=%s", it.Kind, it.Title, it.Id, status)
		if it.Result != "" {
			b.WriteString("；结果=" + truncateHistoryText(it.Result, 500))
		}
		if it.Error != "" {
			b.WriteString("；错误=" + truncateHistoryText(it.Error, 300))
		}
	}
	return b.String()
}

func truncateHistoryText(s string, maxRunes int) string {
	runes := []rune(s)
	if len(runes) <= maxRunes {
		return s
	}
	return string(runes[:maxRunes]) + "…"
}

// stripLatinOpening 剥离文本开头第一个汉字之前的纯英文开场白
// stripLatinOpening removes a leading Latin-only opening sentence before the first CJK char.
// 例："I'll check existing models first.两个模型均无重名…" → "两个模型均无重名…"；
// 以模型名开头的内容（如 "GLM-5 与…"、"mimo flash pro 是…"）保持原样。
// 判据：前缀含 ≥2 个英文单词且命中英文停用词（虚词/常见开场词），避免误伤模型名。
func stripLatinOpening(content string) string {
	idx := strings.IndexFunc(content, func(r rune) bool {
		return unicode.Is(unicode.Han, r)
	})
	switch {
	case idx == 0:
		return content // 以汉字开头，无英文前缀
	case idx < 0:
		// 整条无汉字：仅当内容像英文句子时整条剥除
		if looksLikeLatinSentence(content) {
			return ""
		}
		return content
	default:
		if looksLikeLatinSentence(content[:idx]) {
			return content[idx:]
		}
		return content
	}
}

// latinStopWords 常见英文虚词与开场词（小而准，命中即视为英文句子而非模型名罗列）
var latinStopWords = map[string]bool{
	"the": true, "and": true, "for": true, "with": true, "this": true, "that": true,
	"will": true, "would": true, "can": true, "could": true, "let": true, "now": true,
	"first": true, "then": true, "both": true, "from": true, "have": true, "has": true,
	"are": true, "was": true, "not": true, "but": true, "about": true, "into": true,
	"start": true, "starting": true, "check": true, "checking": true, "generate": true,
	"generating": true, "already": true, "been": true, "two": true, "new": true,
}

// looksLikeLatinSentence 判断文本是否像英文句子：≥2 个长度 ≥3 的英文单词且至少命中一个停用词
func looksLikeLatinSentence(s string) bool {
	words := 0
	for _, w := range strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) }) {
		if utf8.RuneCountInString(w) < 3 {
			continue
		}
		latin := true
		for _, r := range w {
			if r >= 0x2E80 { // CJK 及东亚文字区起点
				latin = false
				break
			}
		}
		if !latin {
			continue
		}
		words++
		if words >= 2 && latinStopWords[strings.ToLower(w)] {
			return true
		}
	}
	return false
}

// upsertLiveToolCall 按 ToolCallId 更新或追加工具调用记录（running → completed 各一帧）
func upsertLiveToolCall(list *[]domain.OpsChatToolCall, chunk *global.Chunk) {
	for i := range *list {
		if (*list)[i].Id == chunk.ToolCallId {
			(*list)[i].Name = chunk.ToolName
			(*list)[i].Params = chunk.ToolParams
			(*list)[i].Result = chunk.ToolResult
			(*list)[i].Status = chunk.ToolStatus
			return
		}
	}
	*list = append(*list, domain.OpsChatToolCall{
		Id:     chunk.ToolCallId,
		Name:   chunk.ToolName,
		Params: chunk.ToolParams,
		Result: chunk.ToolResult,
		Status: chunk.ToolStatus,
	})
}
