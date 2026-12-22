// Package opsagent 实现运营 AI Agent 的 Durable Execution 运行循环（Run + Checkpoint + Suspend/Resume）。
//
// 设计参考主流 Human-in-the-Loop Agent 框架（LangGraph interrupt/Command.resume、
// OpenAI Agents SDK tool approval、Temporal durable execution）：
//   - 模型调用需要用户提问/确认的工具时，Run 立即挂起，不再次调用 LLM；
//   - 完整 LLM 消息序列作为 checkpoint 持久化，等待用户处理交互；
//   - 用户确认/回答后，将真实工具结果作为对应 tool_call_id 的 ToolMessage 回填到同一 checkpoint，
//     再从原 Run 恢复继续执行，而不是新开一轮对话。
package opsagent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
	"go.uber.org/zap"

	"txing-ai/internal/agent/workflow/types"
	"txing-ai/internal/domain"
	"txing-ai/internal/global"
	"txing-ai/internal/global/logging/log"
)

const (
	// StatusCompleted Run 正常完成
	StatusCompleted = "completed"
	// StatusSuspended Run 因统一交互挂起（等待用户回答或确认）
	StatusSuspended = "suspended"

	defaultMaxTokens      = 8192
	defaultTemperature    = 0.7
	defaultMaxToolRounds  = 8
	toolContextMaxRunes   = 8000
	skippedToolResultText = "该工具调用因等待用户统一确认而被跳过，未执行；如仍需请重新调用。"
)

// Config 运行配置
type Config struct {
	NodeID        string
	NodeLabel     string
	ModelName     string
	SystemPrompt  string
	Resolver      types.ModelResolver
	MaxTokens     int
	Temperature   float32
	MaxToolRounds int
	Tools         []tool.BaseTool
	ToolNames     []string
	// IsInteractionTool 判断工具是否触发挂起（写操作/提问工具）
	IsInteractionTool func(name string) bool
	// Callback 复用工作流 chunk 事件格式，controller 转换为 SSE 帧
	Callback func(*global.Chunk) error
	Stream   bool
}

// Outcome 一次 Run/Resume 的结果
type Outcome struct {
	// Status: completed / suspended
	Status             string
	Result             string
	Messages           []*schema.Message
	PendingInteraction *domain.OpsInteraction
	PendingToolCallID  string
	Rounds             int
}

// Run 启动一次新的 Agent Run（messages 应包含 history + 本次用户输入，不含 system）。
func Run(ctx context.Context, cfg *Config, messages []*schema.Message) (*Outcome, error) {
	if cfg == nil {
		return nil, fmt.Errorf("agent 配置为空")
	}
	if cfg.Resolver == nil {
		return nil, fmt.Errorf("模型解析器为空")
	}
	info, err := cfg.Resolver.Resolve(cfg.ModelName)
	if err != nil {
		return nil, fmt.Errorf("解析模型 %s 失败: %w", cfg.ModelName, err)
	}
	maxTokens := cfg.MaxTokens
	if maxTokens <= 0 {
		maxTokens = defaultMaxTokens
	}
	temperature := cfg.Temperature
	if temperature <= 0 {
		temperature = defaultTemperature
	}
	chatModel, err := openai.NewChatModel(ctx, &openai.ChatModelConfig{
		BaseURL:     info.Endpoint,
		Model:       info.Model,
		APIKey:      info.APIKey,
		MaxTokens:   &maxTokens,
		Temperature: &temperature,
	})
	if err != nil {
		return nil, fmt.Errorf("创建模型失败: %w", err)
	}

	selected := selectTools(ctx, cfg)
	toolMap := make(map[string]tool.InvokableTool, len(selected))
	toolInfos := make([]*schema.ToolInfo, 0, len(selected))
	for _, t := range selected {
		info, infoErr := t.Info(ctx)
		if infoErr != nil || info == nil {
			continue
		}
		invokable, ok := t.(tool.InvokableTool)
		if !ok {
			return nil, fmt.Errorf("工具 %s 不支持同步调用", info.Name)
		}
		toolMap[info.Name] = invokable
		toolInfos = append(toolInfos, info)
	}
	if len(toolInfos) > 0 {
		if err := chatModel.BindTools(toolInfos); err != nil {
			return nil, fmt.Errorf("绑定工具失败: %w", err)
		}
	}

	chatFn := func(ctx context.Context, msgs []*schema.Message) (*schema.Message, error) {
		full := msgs
		if cfg.SystemPrompt != "" {
			full = make([]*schema.Message, 0, len(msgs)+1)
			full = append(full, schema.SystemMessage(cfg.SystemPrompt))
			full = append(full, msgs...)
		}
		if cfg.Stream {
			return streamChatModel(ctx, chatModel, cfg, full)
		}
		return chatModel.Generate(ctx, full)
	}
	return runLoop(ctx, cfg, chatFn, toolMap, messages, 0)
}

// Resume 从 checkpoint 恢复同一 Run：调用方需先通过 AppendResumeToolMessages 回填工具结果。
func Resume(ctx context.Context, cfg *Config, checkpoint []*schema.Message, initialRounds int) (*Outcome, error) {
	if cfg == nil {
		return nil, fmt.Errorf("agent 配置为空")
	}
	if cfg.Resolver == nil {
		return nil, fmt.Errorf("模型解析器为空")
	}
	info, err := cfg.Resolver.Resolve(cfg.ModelName)
	if err != nil {
		return nil, fmt.Errorf("解析模型 %s 失败: %w", cfg.ModelName, err)
	}
	maxTokens := cfg.MaxTokens
	if maxTokens <= 0 {
		maxTokens = defaultMaxTokens
	}
	temperature := cfg.Temperature
	if temperature <= 0 {
		temperature = defaultTemperature
	}
	chatModel, err := openai.NewChatModel(ctx, &openai.ChatModelConfig{
		BaseURL:     info.Endpoint,
		Model:       info.Model,
		APIKey:      info.APIKey,
		MaxTokens:   &maxTokens,
		Temperature: &temperature,
	})
	if err != nil {
		return nil, fmt.Errorf("创建模型失败: %w", err)
	}

	selected := selectTools(ctx, cfg)
	toolMap := make(map[string]tool.InvokableTool, len(selected))
	toolInfos := make([]*schema.ToolInfo, 0, len(selected))
	for _, t := range selected {
		info, infoErr := t.Info(ctx)
		if infoErr != nil || info == nil {
			continue
		}
		invokable, ok := t.(tool.InvokableTool)
		if !ok {
			return nil, fmt.Errorf("工具 %s 不支持同步调用", info.Name)
		}
		toolMap[info.Name] = invokable
		toolInfos = append(toolInfos, info)
	}
	if len(toolInfos) > 0 {
		if err := chatModel.BindTools(toolInfos); err != nil {
			return nil, fmt.Errorf("绑定工具失败: %w", err)
		}
	}
	chatFn := func(ctx context.Context, msgs []*schema.Message) (*schema.Message, error) {
		full := msgs
		if cfg.SystemPrompt != "" {
			full = make([]*schema.Message, 0, len(msgs)+1)
			full = append(full, schema.SystemMessage(cfg.SystemPrompt))
			full = append(full, msgs...)
		}
		if cfg.Stream {
			return streamChatModel(ctx, chatModel, cfg, full)
		}
		return chatModel.Generate(ctx, full)
	}
	return runLoop(ctx, cfg, chatFn, toolMap, checkpoint, initialRounds)
}

// chatFn 抽象模型调用，便于单元测试注入假模型测试 Suspend/Resume 控制流
type chatFn func(ctx context.Context, messages []*schema.Message) (*schema.Message, error)

// runLoop 是 Agent 核心循环：
//   - 普通只读工具：执行并回喂 ToolMessage，继续下一轮 LLM；
//   - 交互工具（写操作/提问）：只执行该一个工具调用生成 pending 交互，立即挂起返回，
//     本次挂起的工具结果暂不写入 checkpoint，等用户响应后由 Resume 回填真实结果；
//     同批其他工具调用不会执行，恢复时以 skipped ToolMessage 占位，保证 provider 协议完整。
func runLoop(ctx context.Context, cfg *Config, chat chatFn, toolMap map[string]tool.InvokableTool, messages []*schema.Message, initialRounds int) (*Outcome, error) {
	maxRounds := cfg.MaxToolRounds
	if maxRounds <= 0 {
		maxRounds = defaultMaxToolRounds
	}
	msgs := make([]*schema.Message, len(messages))
	copy(msgs, messages)
	rounds := initialRounds

	for round := 0; round < maxRounds; round++ {
		if err := ctx.Err(); err != nil {
			return nil, fmt.Errorf("agent 执行被中断: %w", err)
		}
		resp, err := chat(ctx, msgs)
		if err != nil {
			if ctx.Err() != nil {
				return nil, fmt.Errorf("agent 执行被中断: %w", ctx.Err())
			}
			return nil, fmt.Errorf("模型调用失败: %w", err)
		}
		if resp == nil {
			return nil, fmt.Errorf("模型返回空响应")
		}
		rounds++

		if len(resp.ToolCalls) == 0 {
			return &Outcome{
				Status:   StatusCompleted,
				Result:   resp.Content,
				Messages: msgs,
				Rounds:   rounds,
			}, nil
		}

		ensureToolCallIDs(resp.ToolCalls, cfg.NodeID, round)
		msgs = append(msgs, resp)

		// 1. 优先检查是否需要挂起（写操作 / 提问）
		suspendIdx := -1
		for i := range resp.ToolCalls {
			if cfg.IsInteractionTool != nil && cfg.IsInteractionTool(resp.ToolCalls[i].Function.Name) {
				suspendIdx = i
				break
			}
		}
		if suspendIdx >= 0 {
			tc := &resp.ToolCalls[suspendIdx]
			emitToolRunning(cfg, tc)
			result, toolErr := invokeTool(ctx, toolMap, tc)
			if toolErr != nil {
				// 工具本身执行失败（例如校验/DB 异常）：按普通失败结果回喂模型，不挂起
				emitToolResult(cfg, tc, "工具执行失败: "+toolErr.Error(), "failed")
				msgs = append(msgs, toolResultMessage(tc, capToolResult("工具执行失败: "+toolErr.Error())))
				continue
			}
			emitToolResult(cfg, tc, result, "completed")
			var envelope toolEnvelope
			if json.Unmarshal([]byte(result), &envelope) == nil &&
				envelope.Status == "pending_interaction" && envelope.Interaction != nil && envelope.Interaction.Id > 0 {
				// 立即挂起：不追加 pending 工具结果（恢复时替换为真实执行/回答结果），不再次调用 LLM
				return &Outcome{
					Status:             StatusSuspended,
					Messages:           msgs,
					PendingInteraction: envelope.Interaction,
					PendingToolCallID:  tc.ID,
					Rounds:             rounds,
				}, nil
			}
			// 工具未产生交互（例如返回 error 信封）：当作普通结果回喂并继续
			msgs = append(msgs, toolResultMessage(tc, capToolResult(result)))
			continue
		}

		// 2. 普通工具调用：顺序执行全部，回喂 ToolMessage 后继续下一轮
		for i := range resp.ToolCalls {
			tc := &resp.ToolCalls[i]
			emitToolRunning(cfg, tc)
			result, toolErr := invokeTool(ctx, toolMap, tc)
			status := "completed"
			if toolErr != nil {
				status = "failed"
				result = "工具执行失败: " + toolErr.Error()
			}
			emitToolResult(cfg, tc, result, status)
			msgs = append(msgs, toolResultMessage(tc, capToolResult(result)))
		}
	}
	return nil, fmt.Errorf("工具调用轮次已达上限（%d 轮），请拆分任务后重试", maxRounds)
}

type toolEnvelope struct {
	Status      string                 `json:"status"`
	Message     string                 `json:"message"`
	Interaction *domain.OpsInteraction `json:"interaction"`
}

func selectTools(ctx context.Context, cfg *Config) []tool.BaseTool {
	if len(cfg.ToolNames) == 0 {
		return cfg.Tools
	}
	byName := make(map[string]tool.BaseTool, len(cfg.Tools))
	for _, t := range cfg.Tools {
		info, err := t.Info(ctx)
		if err != nil || info == nil {
			continue
		}
		byName[info.Name] = t
	}
	out := make([]tool.BaseTool, 0, len(cfg.ToolNames))
	for _, name := range cfg.ToolNames {
		if t, ok := byName[name]; ok {
			out = append(out, t)
		}
	}
	return out
}

func streamChatModel(ctx context.Context, model *openai.ChatModel, cfg *Config, messages []*schema.Message) (*schema.Message, error) {
	stream, err := model.Stream(ctx, messages)
	if err != nil {
		return nil, err
	}
	defer stream.Close()
	chunks := make([]*schema.Message, 0, 32)
	for {
		chunk, recvErr := stream.Recv()
		if errors.Is(recvErr, io.EOF) {
			break
		}
		if recvErr != nil {
			return nil, recvErr
		}
		chunks = append(chunks, chunk)
		if cfg.Callback != nil && (chunk.Content != "" || chunk.ReasoningContent != "") {
			if cbErr := cfg.Callback(&global.Chunk{
				NodeId:           cfg.NodeID,
				NodeType:         "agent",
				NodeLabel:        cfg.NodeLabel,
				Content:          chunk.Content,
				ReasoningContent: chunk.ReasoningContent,
			}); cbErr != nil {
				return nil, cbErr
			}
		}
	}
	if len(chunks) == 0 {
		return &schema.Message{Role: schema.Assistant}, nil
	}
	resp, err := schema.ConcatMessages(chunks)
	if err != nil {
		return nil, err
	}
	// 部分渠道不返回 ToolCall.Type，统一补默认值满足 OpenAI 协议
	for i := range resp.ToolCalls {
		if resp.ToolCalls[i].Type == "" {
			resp.ToolCalls[i].Type = "function"
		}
	}
	return resp, nil
}

func invokeTool(ctx context.Context, toolMap map[string]tool.InvokableTool, tc *schema.ToolCall) (string, error) {
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	t, ok := toolMap[tc.Function.Name]
	if !ok {
		return "", fmt.Errorf("未找到工具 %s", tc.Function.Name)
	}
	return t.InvokableRun(ctx, tc.Function.Arguments)
}

func emitToolRunning(cfg *Config, tc *schema.ToolCall) {
	if cfg.Callback != nil {
		_ = cfg.Callback(&global.Chunk{
			NodeId:     cfg.NodeID,
			NodeType:   "agent",
			NodeLabel:  cfg.NodeLabel,
			ToolCallId: tc.ID,
			ToolName:   tc.Function.Name,
			ToolParams: tc.Function.Arguments,
			ToolStatus: "running",
			ShowMsg:    fmt.Sprintf("[%s] 调用工具: %s", cfg.NodeLabel, tc.Function.Name),
		})
	}
}

func emitToolResult(cfg *Config, tc *schema.ToolCall, result, status string) {
	if cfg.Callback != nil {
		_ = cfg.Callback(&global.Chunk{
			NodeId:     cfg.NodeID,
			NodeType:   "agent",
			NodeLabel:  cfg.NodeLabel,
			ToolCallId: tc.ID,
			ToolName:   tc.Function.Name,
			ToolResult: result,
			ToolStatus: status,
			ShowMsg:    fmt.Sprintf("[%s] 工具 %s 执行%s", cfg.NodeLabel, tc.Function.Name, status),
		})
	}
}

func ensureToolCallIDs(toolCalls []schema.ToolCall, nodeID string, round int) {
	for i := range toolCalls {
		if toolCalls[i].ID == "" {
			toolCalls[i].ID = fmt.Sprintf("tc-%s-r%d-%d", nodeID, round, i)
		}
		if toolCalls[i].Type == "" {
			toolCalls[i].Type = "function"
		}
	}
}

func toolResultMessage(tc *schema.ToolCall, content string) *schema.Message {
	return &schema.Message{
		Role:       schema.Tool,
		Content:    content,
		ToolName:   tc.Function.Name,
		ToolCallID: tc.ID,
	}
}

func capToolResult(s string) string {
	runes := []rune(s)
	if len(runes) <= toolContextMaxRunes {
		return s
	}
	return string(runes[:toolContextMaxRunes]) + "\n…(内容过长已截断)"
}

// ResumeToolResult 将用户处理完的统一交互转换为回填给模型的真实工具结果。
// 注意：业务写操作已由响应接口在用户确认后执行完成，这里把真实执行结果回填到同一 Run。
func ResumeToolResult(in *domain.OpsAgentInteraction) string {
	if in == nil {
		return "交互已处理"
	}
	switch in.Kind {
	case domain.OpsInteractionKindQuestion:
		if in.Status == domain.OpsInteractionStatusAnswered {
			if strings.TrimSpace(in.Result) != "" {
				return in.Result
			}
			return "用户已回答"
		}
		if in.Status == domain.OpsInteractionStatusCancelled {
			return "用户取消了该提问"
		}
	case domain.OpsInteractionKindConfirmation:
		switch in.Status {
		case domain.OpsInteractionStatusExecuted, domain.OpsInteractionStatusConfirmed:
			if strings.TrimSpace(in.Result) != "" {
				return in.Result
			}
			return "操作已执行完成"
		case domain.OpsInteractionStatusFailed:
			if strings.TrimSpace(in.Result) != "" {
				return in.Result
			}
			if strings.TrimSpace(in.Error) != "" {
				return "执行失败：" + in.Error
			}
			return "执行失败"
		case domain.OpsInteractionStatusCancelled:
			return "用户取消了该操作，未执行任何写入。"
		}
	}
	if strings.TrimSpace(in.Result) != "" {
		return in.Result
	}
	if strings.TrimSpace(in.Error) != "" {
		return "执行失败：" + in.Error
	}
	return "交互已处理（状态：" + in.Status + "）"
}

// AppendResumeToolMessages 将挂起 Run 的 checkpoint 补齐 ToolMessage 后返回：
//   - 挂起的 tool_call_id 回填用户回答或服务端真实执行结果；
//   - 同批其他未执行的 tool_call_id 回填 skipped 说明，保证 provider 校验每个 tool_call 都有结果。
func AppendResumeToolMessages(messages []*schema.Message, in *domain.OpsAgentInteraction, pendingToolCallID string) ([]*schema.Message, error) {
	if in == nil {
		return nil, fmt.Errorf("交互记录为空")
	}
	if strings.TrimSpace(pendingToolCallID) == "" {
		return nil, fmt.Errorf("缺少挂起工具调用 ID")
	}
	msgs := make([]*schema.Message, len(messages))
	copy(msgs, messages)
	anchorIdx := -1
	for i := len(msgs) - 1; i >= 0; i-- {
		if msgs[i] == nil || msgs[i].Role != schema.Assistant {
			continue
		}
		for j := range msgs[i].ToolCalls {
			if msgs[i].ToolCalls[j].ID == pendingToolCallID {
				anchorIdx = i
				break
			}
		}
		if anchorIdx >= 0 {
			break
		}
	}
	if anchorIdx < 0 {
		return nil, fmt.Errorf("检查点中未找到挂起的工具调用 %s", pendingToolCallID)
	}
	resultContent := capToolResult(ResumeToolResult(in))
	for i := range msgs[anchorIdx].ToolCalls {
		tc := &msgs[anchorIdx].ToolCalls[i]
		content := skippedToolResultText
		if tc.ID == pendingToolCallID {
			content = resultContent
		}
		msgs = append(msgs, toolResultMessage(tc, content))
	}
	return msgs, nil
}

// MarshalMessages 序列化 checkpoint 消息（完整保留 tool_calls/tool_call_id/role/content）
func MarshalMessages(messages []*schema.Message) (string, error) {
	if len(messages) == 0 {
		return "[]", nil
	}
	b, err := json.Marshal(messages)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// UnmarshalMessages 反序列化 checkpoint 消息
func UnmarshalMessages(raw string) ([]*schema.Message, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	var messages []*schema.Message
	if err := json.Unmarshal([]byte(raw), &messages); err != nil {
		return nil, fmt.Errorf("解析 Run 消息检查点失败: %w", err)
	}
	return messages, nil
}

// LogOutcome 记录 run 结束审计信息（便于排查）
func LogOutcome(runID int64, out *Outcome, err error) {
	if err != nil {
		log.Error("ops agent run failed", zap.Int64("runId", runID), zap.Error(err))
		return
	}
	if out == nil {
		return
	}
	log.Info("ops agent run finished",
		zap.Int64("runId", runID),
		zap.String("status", out.Status),
		zap.Int("rounds", out.Rounds),
		zap.Int("messages", len(out.Messages)))
}
