package ops

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"gorm.io/gorm"

	"txing-ai/internal/domain"
)

// AgentToolPendingStatus 统一工具返回信封中的 pending 状态。
// controller 拦截该信封后下发 interaction SSE 帧；模型看到的结果明确说明“尚未执行”。
const AgentToolPendingStatus = "pending_interaction"

// AgentToolResult 通用 Agent 工具返回信封（读写工具统一结构）
type AgentToolResult struct {
	// status: ok | pending_interaction | error
	Status      string                 `json:"status"`
	Message     string                 `json:"message,omitempty"`
	Data        interface{}            `json:"data,omitempty"`
	Interaction *domain.OpsInteraction `json:"interaction,omitempty"`
}

// AgentActionExecutor 经用户确认后由服务端执行的写操作执行器。
// args 为模型调用工具时提交并经交互字段覆盖后的参数；values 为确认卡片表单字段值。
type AgentActionExecutor func(ctx context.Context, deps OpsToolDeps, args map[string]interface{}, values map[string]interface{}) (string, error)

// AgentAction 写操作注册信息（模型不可见的服务端执行入口 + 风险元数据）
type AgentAction struct {
	ToolName  string
	RiskLevel string
	Execute   AgentActionExecutor
}

var agentActionRegistry = map[string]AgentAction{}

// RegisterAgentAction 注册一个需要确认的写操作执行器（仅供包内 init 调用）
func RegisterAgentAction(action AgentAction) {
	if action.ToolName == "" || action.Execute == nil {
		panic("invalid agent action registration")
	}
	if action.RiskLevel == "" {
		action.RiskLevel = domain.OpsRiskLevelMedium
	}
	agentActionRegistry[action.ToolName] = action
}

// LookupAgentAction 根据工具名获取写操作执行器（供确认接口调用）
func LookupAgentAction(toolName string) (AgentAction, bool) {
	action, ok := agentActionRegistry[toolName]
	return action, ok
}

// IsInteractionTool 判断工具是否会产生统一交互（写操作或主动提问）。
// Agent 运行时遇到这类工具调用会立即挂起当前 Run（不继续调用 LLM），等待用户确认/回答后恢复。
func IsInteractionTool(toolName string) bool {
	if toolName == AskUserQuestionToolName {
		return true
	}
	_, ok := agentActionRegistry[toolName]
	return ok
}

// newQuestionInteraction 创建统一提问交互（模型调用 ask_user_question 时使用）
func (d OpsToolDeps) newQuestionInteraction(ctx context.Context, args interface{}, in *domain.OpsInteraction) (AgentToolResult, error) {
	in.Kind = domain.OpsInteractionKindQuestion
	if in.ConfirmLabel == "" {
		in.ConfirmLabel = "提交回答"
	}
	if in.CancelLabel == "" {
		in.CancelLabel = "取消"
	}
	if in.Status == "" {
		in.Status = domain.OpsInteractionStatusPending
	}
	return d.persistInteraction(ctx, args, in, "", domain.OpsRiskLevelLow, "已生成提问卡片，等待用户回答；在用户回答前不要假设答案。")
}

// newConfirmationInteraction 校验写操作并创建统一确认交互（绝不直接执行写库）
func (d OpsToolDeps) newConfirmationInteraction(ctx context.Context, toolName, riskLevel string, args interface{}, in *domain.OpsInteraction) (AgentToolResult, error) {
	action, ok := agentActionRegistry[toolName]
	if !ok {
		return AgentToolResult{}, fmt.Errorf("未注册的写操作工具：%s", toolName)
	}
	if riskLevel == "" {
		riskLevel = action.RiskLevel
	}
	in.Kind = domain.OpsInteractionKindConfirmation
	in.RiskLevel = riskLevel
	if in.ConfirmLabel == "" {
		if riskLevel == domain.OpsRiskLevelHigh {
			in.ConfirmLabel = "确认执行高风险操作"
		} else {
			in.ConfirmLabel = "确认执行"
		}
	}
	if in.CancelLabel == "" {
		in.CancelLabel = "取消"
	}
	if riskLevel == domain.OpsRiskLevelHigh && in.ConfirmTextRequired == "" {
		in.ConfirmTextRequired = "确认执行"
	}
	if in.Status == "" {
		in.Status = domain.OpsInteractionStatusPending
	}
	msg := "已生成统一确认交互，等待管理员确认；确认前尚未执行任何写入操作。"
	return d.persistInteraction(ctx, args, in, toolName, riskLevel, msg)
}

// persistInteraction 落库统一交互并返回带 id 的工具信封
func (d OpsToolDeps) persistInteraction(ctx context.Context, args interface{}, in *domain.OpsInteraction, toolName, riskLevel, pendingMessage string) (AgentToolResult, error) {
	if d.DB == nil {
		return AgentToolResult{}, fmt.Errorf("数据库未初始化")
	}
	argsJSON, err := json.Marshal(args)
	if err != nil {
		return AgentToolResult{}, fmt.Errorf("序列化工具参数失败: %w", err)
	}
	row := &domain.OpsAgentInteraction{
		UserID:    d.UserID,
		SessionId: d.SessionID,
		RunId:     d.RunID,
		Kind:      in.Kind,
		Status:    domain.OpsInteractionStatusPending,
		RiskLevel: riskLevel,
		Title:     in.Title,
		ToolName:  toolName,
		Args:      string(argsJSON),
	}
	if err := d.DB.WithContext(ctx).Create(row).Error; err != nil {
		return AgentToolResult{}, fmt.Errorf("创建交互记录失败: %w", err)
	}
	in.Id = row.Id
	payload, err := json.Marshal(in)
	if err != nil {
		return AgentToolResult{}, fmt.Errorf("序列化交互载荷失败: %w", err)
	}
	if err := d.DB.WithContext(ctx).Model(&domain.OpsAgentInteraction{}).
		Where("id = ?", row.Id).Update("payload", string(payload)).Error; err != nil {
		return AgentToolResult{}, fmt.Errorf("保存交互载荷失败: %w", err)
	}
	return AgentToolResult{
		Status:      AgentToolPendingStatus,
		Message:     pendingMessage,
		Interaction: in,
	}, nil
}

// interactionTTL 统一交互等待确认/回答的最长时间，超时自动失效
const interactionTTL = 24 * time.Hour

// ResolveInteractionWithDeps 使用 controller 构造的 deps 处理统一交互响应。
// decision: confirm | cancel | answer
func ResolveInteractionWithDeps(ctx context.Context, deps OpsToolDeps, interactionID, userID int64, decision string, values map[string]interface{}, confirmText, answer string) (*domain.OpsInteraction, *domain.OpsAgentInteraction, error) {
	if deps.DB == nil {
		return nil, nil, fmt.Errorf("数据库未初始化")
	}
	var row domain.OpsAgentInteraction
	if err := deps.DB.WithContext(ctx).Where("id = ?", interactionID).First(&row).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil, fmt.Errorf("交互不存在")
		}
		return nil, nil, err
	}
	if row.UserID != userID {
		return nil, nil, fmt.Errorf("无权限操作该交互")
	}
	if row.Status != domain.OpsInteractionStatusPending {
		return nil, &row, fmt.Errorf("该交互已处理，当前状态：%s", row.Status)
	}
	if !row.CreateTime.IsZero() && time.Since(row.CreateTime) > interactionTTL {
		now := time.Now()
		_ = deps.DB.WithContext(ctx).Model(&domain.OpsAgentInteraction{}).Where("id = ?", row.Id).Updates(map[string]interface{}{
			"status": domain.OpsInteractionStatusFailed, "error": "交互已过期，请重新发起任务",
			"result": "交互已过期，请重新发起任务", "resolved_at": now,
		}).Error
		row.Status = domain.OpsInteractionStatusFailed
		row.Error = "交互已过期，请重新发起任务"
		row.Result = row.Error
		row.ResolvedAt = &now
		return nil, &row, fmt.Errorf("交互已过期，请重新发起任务")
	}
	var payload domain.OpsInteraction
	if row.Payload != "" {
		if err := json.Unmarshal([]byte(row.Payload), &payload); err != nil {
			return nil, &row, fmt.Errorf("交互载荷损坏: %w", err)
		}
	}
	now := time.Now()
	updateRow := func(status, result, errMsg, response string) error {
		updates := map[string]interface{}{
			"status":      status,
			"result":      result,
			"error":       errMsg,
			"response":    response,
			"resolved_at": now,
		}
		return deps.DB.WithContext(ctx).Model(&domain.OpsAgentInteraction{}).Where("id = ?", row.Id).Updates(updates).Error
	}

	switch decision {
	case "cancel":
		payload.Status = domain.OpsInteractionStatusCancelled
		payload.Result = "用户已取消"
		respJSON, _ := json.Marshal(map[string]interface{}{"decision": "cancel"})
		if err := updateRow(domain.OpsInteractionStatusCancelled, payload.Result, "", string(respJSON)); err != nil {
			return nil, &row, err
		}
		row.Status = domain.OpsInteractionStatusCancelled
		row.Result = payload.Result
		row.ResolvedAt = &now
		return &payload, &row, nil

	case "answer":
		if row.Kind != domain.OpsInteractionKindQuestion {
			return nil, &row, fmt.Errorf("仅提问交互支持 answer 动作")
		}
		if answer == "" && len(values) > 0 {
			if b, err := json.Marshal(values); err == nil {
				answer = string(b)
			}
		}
		if answer == "" {
			return nil, &row, fmt.Errorf("回答内容不能为空")
		}
		payload.Status = domain.OpsInteractionStatusAnswered
		payload.Result = answer
		respJSON, _ := json.Marshal(map[string]interface{}{"decision": "answer", "answer": answer})
		if err := updateRow(domain.OpsInteractionStatusAnswered, answer, "", string(respJSON)); err != nil {
			return nil, &row, err
		}
		row.Status = domain.OpsInteractionStatusAnswered
		row.Result = answer
		row.ResolvedAt = &now
		return &payload, &row, nil

	case "confirm":
		if row.Kind != domain.OpsInteractionKindConfirmation {
			return nil, &row, fmt.Errorf("仅确认交互支持 confirm 动作")
		}
		if row.RiskLevel == domain.OpsRiskLevelHigh {
			required := payload.ConfirmTextRequired
			if required == "" {
				required = "确认执行"
			}
			if confirmText != required {
				return nil, &row, fmt.Errorf("高风险操作需要输入确认文本「%s」", required)
			}
		}
		action, ok := LookupAgentAction(row.ToolName)
		if !ok {
			return nil, &row, fmt.Errorf("未知写操作：%s", row.ToolName)
		}
		args := map[string]interface{}{}
		if row.Args != "" {
			if err := json.Unmarshal([]byte(row.Args), &args); err != nil {
				return nil, &row, fmt.Errorf("工具参数损坏: %w", err)
			}
		}
		// 将确认卡片表单字段值合并到顶层参数（例如 confirmDrafts / secret）
		for k, v := range values {
			args[k] = v
		}
		// 确认瞬间再读一次状态，防止并发重复确认
		claim := deps.DB.WithContext(ctx).Model(&domain.OpsAgentInteraction{}).
			Where("id = ? AND status = ?", row.Id, domain.OpsInteractionStatusPending).
			Update("status", domain.OpsInteractionStatusConfirmed)
		if claim.Error != nil {
			return nil, &row, claim.Error
		}
		if claim.RowsAffected == 0 {
			return nil, &row, fmt.Errorf("该交互已被处理")
		}
		respJSON, _ := json.Marshal(map[string]interface{}{"decision": "confirm", "values": redactInteractionValues(payload.Fields, values)})
		result, execErr := action.Execute(ctx, deps, args, values)
		if execErr != nil {
			msg := execErr.Error()
			payload.Status = domain.OpsInteractionStatusFailed
			payload.Error = msg
			payload.Result = "执行失败：" + msg
			_ = updateRow(domain.OpsInteractionStatusFailed, payload.Result, msg, string(respJSON))
			row.Status = domain.OpsInteractionStatusFailed
			row.Error = msg
			row.Result = payload.Result
			row.Response = string(respJSON)
			row.ResolvedAt = &now
			return &payload, &row, execErr
		}
		payload.Status = domain.OpsInteractionStatusExecuted
		payload.Result = result
		if err := updateRow(domain.OpsInteractionStatusExecuted, result, "", string(respJSON)); err != nil {
			return nil, &row, err
		}
		row.Status = domain.OpsInteractionStatusExecuted
		row.Result = result
		row.Response = string(respJSON)
		row.ResolvedAt = &now
		return &payload, &row, nil

	default:
		return nil, &row, fmt.Errorf("不支持的交互决策：%s", decision)
	}
}

// redactInteractionValues 持久化用户响应前脱敏 secret 类型字段，避免密钥进入审计记录
func redactInteractionValues(fields []domain.OpsInteractionField, values map[string]interface{}) map[string]interface{} {
	if len(values) == 0 {
		return nil
	}
	out := make(map[string]interface{}, len(values))
	secretKeys := map[string]bool{}
	for i := range fields {
		f := &fields[i]
		if f.Type == "secret" {
			secretKeys[f.Key] = true
		}
	}
	for k, v := range values {
		if secretKeys[k] {
			if s, ok := v.(string); ok && s == "" {
				out[k] = ""
			} else {
				out[k] = "***"
			}
			continue
		}
		out[k] = v
	}
	return out
}
