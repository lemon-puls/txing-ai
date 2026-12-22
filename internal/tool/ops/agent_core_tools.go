package ops

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/components/tool"
	toolutils "github.com/cloudwego/eino/components/tool/utils"

	"txing-ai/internal/domain"
)

// AskUserQuestionToolName 统一提问工具名（只提问题，不执行任何写操作）
const AskUserQuestionToolName = "ask_user_question"

// askUserQuestionRequest ask_user_question 工具参数
type askUserQuestionRequest struct {
	Question    string                        `json:"question"`
	Header      string                        `json:"header,omitempty"`
	Options     []domain.OpsInteractionOption `json:"options,omitempty"`
	MultiSelect bool                          `json:"multiSelect,omitempty"`
	AllowCustom bool                          `json:"allowCustom,omitempty"`
}

// askUserQuestion 生成统一提问交互（供 Agent 澄清模糊需求或确认分支）
func (d OpsToolDeps) askUserQuestion(ctx context.Context, req *askUserQuestionRequest) (AgentToolResult, error) {
	question := strings.TrimSpace(req.Question)
	if question == "" {
		return AgentToolResult{}, fmt.Errorf("question 不能为空")
	}
	if len([]rune(question)) > 2000 {
		return AgentToolResult{}, fmt.Errorf("问题过长（最多 2000 字符）")
	}
	if len(req.Options) > 10 {
		return AgentToolResult{}, fmt.Errorf("选项最多 10 个")
	}
	opts := make([]domain.OpsInteractionOption, 0, len(req.Options))
	for i, o := range req.Options {
		label := strings.TrimSpace(o.Label)
		if label == "" {
			label = fmt.Sprintf("选项 %d", i+1)
		}
		value := strings.TrimSpace(o.Value)
		if value == "" {
			value = label
		}
		opts = append(opts, domain.OpsInteractionOption{Label: label, Value: value, Description: strings.TrimSpace(o.Description)})
	}
	title := strings.TrimSpace(req.Header)
	if title == "" {
		title = "需要你的确认"
	}
	interaction := domain.OpsInteraction{
		Title:        title,
		Description:  question,
		Options:      opts,
		MultiSelect:  req.MultiSelect,
		AllowCustom:  req.AllowCustom || len(opts) == 0,
		ConfirmLabel: "提交回答",
		CancelLabel:  "取消",
	}
	args := map[string]interface{}{
		"question": question, "header": title, "options": opts,
		"multiSelect": req.MultiSelect, "allowCustom": req.AllowCustom,
	}
	return d.newQuestionInteraction(ctx, args, &interaction)
}

func askUserTools(deps OpsToolDeps) []tool.BaseTool {
	t, err := toolutils.InferTool(
		AskUserQuestionToolName,
		"向管理员提出一个结构化问题，用于需求不明确、缺少必要参数或需要用户在多个方案中选择时。"+
			"支持选项（单选/多选）和自定义输入。结果会作为统一提问卡片展示；用户回答前不要继续猜测。"+
			"不要用它请求写操作确认——写操作工具会自动生成统一确认卡片。",
		deps.askUserQuestion)
	if err != nil {
		panic(err)
	}
	return []tool.BaseTool{t}
}

// decodeAgentArgs 将确认后的 map 参数解码为目标结构
func decodeAgentArgs[T any](args map[string]interface{}) (T, error) {
	var out T
	raw, err := json.Marshal(args)
	if err != nil {
		return out, err
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return out, err
	}
	return out, nil
}

// kvSection 构造通用键值展示区块
func kvSection(title string, items ...domain.OpsInteractionKV) domain.OpsInteractionSection {
	return domain.OpsInteractionSection{Kind: "kv", Title: title, Items: items}
}

// alertSection 构造提示区块
func alertSection(tone, text string) domain.OpsInteractionSection {
	return domain.OpsInteractionSection{Kind: "alert", Tone: tone, Text: text}
}

// tableSection 构造通用表格区块
func tableSection(title string, columns []domain.OpsInteractionColumn, rows []map[string]interface{}) domain.OpsInteractionSection {
	return domain.OpsInteractionSection{Kind: "table", Title: title, Columns: columns, Rows: rows}
}

// markdownSection 构造 Markdown 展示区块
func markdownSection(title, text string) domain.OpsInteractionSection {
	return domain.OpsInteractionSection{Kind: "markdown", Title: title, Text: text}
}
