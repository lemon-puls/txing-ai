package ops

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"go.uber.org/zap"

	"txing-ai/internal/agent/workflow"
	"txing-ai/internal/agent/workflow/resolver"
	"txing-ai/internal/domain"
	"txing-ai/internal/dto"
	"txing-ai/internal/global"
	"txing-ai/internal/global/logging/log"
	"txing-ai/internal/tool/ops"
	"txing-ai/internal/utils"

	"github.com/cloudwego/eino/schema"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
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

// ChatStream 运营助手 SSE 对话
// @Summary 运营助手流式对话
// @Description 管理后台运营助手，基于 SSE 流式返回内容、工具调用进度与结构化提案（网站/模型/渠道/助手 录入或优化、博客文章批量发布并汇入知识库提案；确认后才执行写入）；会话由服务端持久化，首帧返回 sessionId。综合运营助手页可使用全部工具，其他页面按 context.page 门控
// @Tags 运营助手
// @Accept json
// @Produce text/event-stream
// @Param data body dto.OpsChatStreamReq true "会话ID与本次输入"
// @Success 200 {string} string "SSE stream"
// @Router /api/admin/ops/chat/stream [post]
func ChatStream(ctx *gin.Context) {
	var req dto.OpsChatStreamReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	hasContinue := req.ContinueInteractionId > 0
	if !hasContinue && strings.TrimSpace(req.Content) == "" {
		utils.ErrorWithMsg(ctx, "消息内容不能为空", nil)
		return
	}

	db := utils.GetDBFromContext[*gorm.DB](ctx)
	cosClient := utils.GetCosClientFromContext[*utils.COSClient](ctx)
	userId := utils.GetUIDFromContext(ctx)
	role := utils.GetRoleFromContext(ctx)
	_ = role // /api/admin 前缀已在 AuthMiddleware 中校验超管角色

	// 配置（ops_agent 段可能缺省或热更新后被置空，需防御性判空）
	modelName := defaultModelName
	maxRounds := defaultMaxRounds
	if opsCfg := global.LoadConfig().OpsAgentConfig; opsCfg != nil {
		if opsCfg.Model != "" {
			modelName = opsCfg.Model
		}
		if opsCfg.MaxToolRounds > 0 {
			maxRounds = opsCfg.MaxToolRounds
		}
	}

	// 加载或创建会话（SSE 头输出前失败可直接走 JSON 错误响应）
	var session *domain.OpsChatSession
	if req.SessionId > 0 {
		var err error
		session, err = domain.QueryOpsChatSessionById(db, req.SessionId)
		if err != nil {
			utils.ErrorWithMsg(ctx, "会话不存在", err)
			return
		}
		if session.UserID != userId {
			utils.ErrorWithCode(ctx, global.CodeNotPermission, nil)
			return
		}
	} else {
		session = &domain.OpsChatSession{UserID: userId}
	}

	// 流前落库用户消息（对齐用户端 HandleMessage 时点），历史窗口不含本次输入。
	// ContinueInteractionId>0 时由统一交互完成触发继续执行：不追加用户消息，
	// 直接把最新交互结果（已写回会话快照）作为上下文让 Agent 自主继续/汇报。
	var (
		history     []*schema.Message
		inputForLLM string
		auditInput  = req.Content
	)
	if hasContinue {
		if session.Id == 0 {
			utils.ErrorWithMsg(ctx, "继续执行需要已有会话", nil)
			return
		}
		var interaction domain.OpsAgentInteraction
		if err := db.Where("id = ?", req.ContinueInteractionId).First(&interaction).Error; err != nil {
			utils.ErrorWithMsg(ctx, "交互不存在", err)
			return
		}
		if interaction.UserID != userId || interaction.SessionId != session.Id {
			utils.ErrorWithCode(ctx, global.CodeNotPermission, nil)
			return
		}
		if interaction.Status == domain.OpsInteractionStatusPending {
			utils.ErrorWithMsg(ctx, "该交互尚未处理，无法继续执行", nil)
			return
		}
		inputForLLM = buildContinuationInput(&interaction)
		auditInput = fmt.Sprintf("[统一交互#%d %s 继续执行]", interaction.Id, interaction.Status)
		session.Model = modelName
		session.SetContext(req.Context)
		if err := session.Save(db); err != nil {
			log.Error("保存运营助手会话失败", zap.Error(err))
			utils.ErrorWithMsg(ctx, "保存会话失败", err)
			return
		}
		history = buildOpsHistory(session.FormattedMessages)
	} else {
		session.AppendUserMessage(req.Content)
		session.Model = modelName
		session.SetContext(req.Context)
		if err := session.Save(db); err != nil {
			log.Error("保存运营助手会话失败", zap.Error(err))
			utils.ErrorWithMsg(ctx, "保存会话失败", err)
			return
		}
		history = buildOpsHistory(session.FormattedMessages[:len(session.FormattedMessages)-1])
		inputForLLM = req.Content
	}

	// 系统提示词：通用 Agent 角色 + 当前时间 + 可用 Skills 目录 + 页面上下文
	systemPrompt := ops.OpsSystemPrompt
	systemPrompt += "\n\n## 当前时间\n" + time.Now().Format("2006-01-02 15:04:05 MST")
	if catalog := ops.SkillCatalogForPrompt(ctx, db, 40); catalog != "" {
		systemPrompt += "\n\n## 可用 Skills（执行匹配任务前用 skill_read 加载完整 instructions）\n" + catalog
	}
	if req.Context != nil && (req.Context.Page != "" || len(req.Context.Draft) > 0) {
		if ctxJSON, err := json.Marshal(req.Context); err == nil {
			systemPrompt += "\n\n## 当前页面上下文\n" + string(ctxJSON)
		}
	}

	// 审计记录（流结束后落库）
	startTime := time.Now()
	var (
		toolCallRecords      []map[string]string
		capturedProposals    []domain.OpsChatProposalItem
		capturedInteractions []domain.OpsInteraction
		seenInteractions     = map[int64]bool{}
		streamedContent      string
		streamedReasoning    string
		liveToolCalls        []domain.OpsChatToolCall
		emittedContent       bool
	)
	opLog := domain.OpsAgentLog{
		UserID:    userId,
		SessionId: session.Id,
		Model:     modelName,
		Input:     auditInput,
		Status:    "running",
	}
	if req.Context != nil {
		opLog.Page = req.Context.Page
		if ctxJSON, err := json.Marshal(req.Context); err == nil {
			opLog.Context = string(ctxJSON)
		}
	}
	defer func() {
		opLog.DurationMs = time.Since(startTime).Milliseconds()
		if len(toolCallRecords) > 0 {
			if tcJSON, err := json.Marshal(toolCallRecords); err == nil {
				opLog.ToolCalls = string(tcJSON)
			}
		}
		if len(capturedProposals) > 0 {
			// 单提案保持扁平结构（兼容既有审计查询），批量时存数组
			if len(capturedProposals) == 1 {
				opLog.Proposal = string(capturedProposals[0].Proposal)
			} else if arr, err := json.Marshal(capturedProposals); err == nil {
				opLog.Proposal = string(arr)
			}
		}
		if err := db.Create(&opLog).Error; err != nil {
			log.Error("保存运营助手审计日志失败", zap.Error(err))
		}
	}()

	// 设置 SSE 响应头（与 agent exec 流式端点保持一致）
	ctx.Writer.Header().Set("Content-Type", "text/event-stream")
	ctx.Writer.Header().Set("Cache-Control", "no-cache")
	ctx.Writer.Header().Set("Connection", "keep-alive")
	ctx.Writer.Header().Set("Transfer-Encoding", "chunked")
	ctx.Writer.Header().Set("X-Accel-Buffering", "no") // 禁用 Nginx 缓冲

	// 可取消上下文：客户端断开（SSE 写失败）时主动取消，工作流据此识别中断并停止工具循环
	ctxWithCancel, cancel := context.WithCancel(ctx)
	defer cancel()

	// SSE 帧写入（ExecuteLLM 为顺序执行，无需加锁）
	writeFrame := func(data map[string]interface{}) error {
		jsonData, err := json.Marshal(data)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(ctx.Writer, "data: %s\n\n", jsonData); err != nil {
			// 写失败（如客户端已断开，broken pipe）：立即取消上下文，
			// 否则请求 ctx 可能一直不取消，工作流会继续空跑工具轮次且中断无法被正确分类
			cancel()
			return err
		}
		ctx.Writer.Flush()
		return nil
	}

	// 首帧回传会话ID，前端据此绑定后续请求
	_ = writeFrame(map[string]interface{}{"type": "session", "sessionId": session.Id})

	// 工具集按请求构造，捕获当前请求的 DB / COS / userId / sessionId
	pageName := ""
	if req.Context != nil {
		pageName = req.Context.Page
	}
	tools := ops.ProvideOpsTools(ops.OpsToolDeps{DB: db, COS: cosClient, UserID: userId, SessionID: session.Id}, pageName)
	modelResolver := resolver.NewChannelModelResolver(db)

	// chunk → SSE 帧分发
	callback := func(chunk *global.Chunk) error {
		// 工具调用生命周期
		if chunk.ToolCallId != "" {
			record := map[string]string{
				"id": chunk.ToolCallId, "name": chunk.ToolName,
				"params": chunk.ToolParams, "result": chunk.ToolResult,
				"status": chunk.ToolStatus,
			}
			toolCallRecords = append(toolCallRecords, record)
			upsertLiveToolCall(&liveToolCalls, chunk)

			if chunk.ToolStatus == "running" {
				return writeFrame(map[string]interface{}{
					"type": "tool_call", "toolCallId": chunk.ToolCallId,
					"toolName": chunk.ToolName, "toolParams": chunk.ToolParams,
					"status": "running", "showMsg": chunk.ShowMsg,
				})
			}

			// completed / failed / interrupted
			if err := writeFrame(map[string]interface{}{
				"type": "tool_result", "toolCallId": chunk.ToolCallId,
				"toolName": chunk.ToolName, "toolResult": chunk.ToolResult,
				"status": chunk.ToolStatus, "showMsg": chunk.ShowMsg,
			}); err != nil {
				return err
			}

			// 拦截工具结果：统一交互（提问/写确认）优先，兼容旧版预览提案
			if chunk.ToolStatus == "completed" {
				var envelope struct {
					Status      string                 `json:"status"`
					Message     string                 `json:"message"`
					Interaction *domain.OpsInteraction `json:"interaction"`
				}
				if uerr := json.Unmarshal([]byte(chunk.ToolResult), &envelope); uerr == nil &&
					envelope.Status == ops.AgentToolPendingStatus && envelope.Interaction != nil && envelope.Interaction.Id > 0 {
					if !seenInteractions[envelope.Interaction.Id] {
						seenInteractions[envelope.Interaction.Id] = true
						if envelope.Interaction.Status == "" {
							envelope.Interaction.Status = domain.OpsInteractionStatusPending
						}
						capturedInteractions = append(capturedInteractions, *envelope.Interaction)
						if err := writeFrame(map[string]interface{}{
							"type": "interaction", "interaction": envelope.Interaction,
						}); err != nil {
							return err
						}
					}
				}
				if _, isPreview := ops.PreviewToolProposalTypes[chunk.ToolName]; isPreview {
					var previewPayload struct {
						Status   string          `json:"status"`
						Message  string          `json:"message"`
						Proposal json.RawMessage `json:"proposal"`
					}
					if err := json.Unmarshal([]byte(chunk.ToolResult), &previewPayload); err != nil {
						log.Warn("解析提案失败", zap.String("toolResult", chunk.ToolResult), zap.Error(err))
						return nil
					}
					if len(previewPayload.Proposal) > 0 {
						// 批量录入：每次 preview 结果独立收集并发帧（前端在消息内追加卡片，不覆盖）
						capturedProposals = append(capturedProposals, domain.OpsChatProposalItem{
							Proposal: previewPayload.Proposal,
							Status:   previewPayload.Status,
							Message:  previewPayload.Message,
						})
						return writeFrame(map[string]interface{}{
							"type": "proposal", "proposal": previewPayload.Proposal,
							"status": previewPayload.Status, "message": previewPayload.Message,
						})
					}
				}
			}
			return nil
		}

		// 内容 delta（流式）或整段内容
		if chunk.Content != "" || chunk.ReasoningContent != "" {
			emittedContent = true
			streamedContent += chunk.Content
			streamedReasoning += chunk.ReasoningContent
			return writeFrame(map[string]interface{}{
				"type":    "content",
				"content": chunk.Content, "reasoningContent": chunk.ReasoningContent,
			})
		}

		// 过程提示
		if chunk.ShowMsg != "" {
			return writeFrame(map[string]interface{}{"type": "show_msg", "showMsg": chunk.ShowMsg})
		}
		return nil
	}

	result, err := workflow.ExecuteLLM(ctxWithCancel, &workflow.LLMExecConfig{
		NodeID:           "ops-agent",
		NodeLabel:        "运营助手",
		NodeType:         "agent",
		ModelResolver:    modelResolver,
		ModelName:        modelName,
		SystemPrompt:     systemPrompt,
		History:          history,
		AllTools:         tools,
		ToolNames:        ops.PageToolNames(pageName),
		MaxToolRounds:    maxRounds,
		EmitFinalContent: true,
		Stream:           true,
	}, inputForLLM, callback)

	// 流后组装助手消息并落库（对齐用户端 SaveResponse 时点；错误/中断路径也持久化）。
	// 一条回复只落一条消息，批量提案以数组挂在消息上（回放时消息内部渲染多张卡片）
	assistantMsg := domain.OpsChatMessage{
		Role:         "assistant",
		Content:      streamedContent,
		Reasoning:    streamedReasoning,
		ToolCalls:    liveToolCalls,
		Proposals:    capturedProposals,
		Interactions: capturedInteractions,
		DurationMs:   time.Since(startTime).Milliseconds(),
	}
	if err != nil {
		opLog.Error = err.Error()
		opLog.Status = auditStatusFailed
		opLog.Output = result
		if ctxWithCancel.Err() != nil {
			// 客户端主动中断：流式模式下 result 为空，只存 callback 累积的部分内容
			opLog.Status = "interrupted"
			assistantMsg.Interrupted = true
		} else {
			assistantMsg.Error = err.Error()
		}
		log.Error("运营助手执行失败", zap.Error(err))
		appendAndSaveSession(db, session, assistantMsg)
		_ = writeFrame(map[string]interface{}{"type": "error", "error": err.Error(), "end": true})
		return
	}

	// 兜底：全程无内容时补发一次（如流式模式下产出为空走兜底文案）
	if !emittedContent && result != "" {
		assistantMsg.Content = result
		_ = writeFrame(map[string]interface{}{"type": "content", "content": result, "reasoningContent": ""})
	}

	opLog.Status = auditStatusSuccess
	opLog.Output = result
	appendAndSaveSession(db, session, assistantMsg)
	_ = writeFrame(map[string]interface{}{"type": "end", "end": true, "durationMs": assistantMsg.DurationMs})
}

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
