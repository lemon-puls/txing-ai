package ops

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/cloudwego/eino/schema"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"txing-ai/internal/agent/opsagent"
	"txing-ai/internal/agent/workflow/resolver"
	"txing-ai/internal/domain"
	"txing-ai/internal/dto"
	"txing-ai/internal/global"
	"txing-ai/internal/global/logging/log"
	toolops "txing-ai/internal/tool/ops"
	"txing-ai/internal/utils"
)

// agentChatModelForTest 仅测试注入假模型使用；生产环境为 nil（按 Resolver + ModelName 创建真实模型）
var agentChatModelForTest opsagent.ChatModel

// buildOpsSystemPrompt 构建通用运营 Agent 系统提示词（角色 + 当前时间 + Skills 目录 + 页面上下文）
func buildOpsSystemPrompt(ctx context.Context, db *gorm.DB, pageCtx *dto.OpsChatContext) string {
	systemPrompt := toolops.OpsSystemPrompt
	systemPrompt += "\n\n## 当前时间\n" + time.Now().Format("2006-01-02 15:04:05 MST")
	if catalog := toolops.SkillCatalogForPrompt(ctx, db, 40); catalog != "" {
		systemPrompt += "\n\n## 可用 Skills（执行匹配任务前用 skill_read 加载完整 instructions）\n" + catalog
	}
	if pageCtx != nil && (pageCtx.Page != "" || len(pageCtx.Draft) > 0) {
		if ctxJSON, err := json.Marshal(pageCtx); err == nil {
			systemPrompt += "\n\n## 当前页面上下文\n" + string(ctxJSON)
		}
	}
	return systemPrompt
}

// ChatStream 运营助手 SSE 对话（Durable Run + Checkpoint + Suspend/Resume）
// @Summary 运营助手流式对话
// @Description 管理后台运营助手，基于 SSE 流式返回内容、工具调用进度与统一交互（提问/写操作确认）。遇到写操作或提问工具会强制挂起 Run 并持久化检查点，用户处理后从同一 Run 恢复执行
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

	// 继续执行模式：校验交互归属与状态
	var continueInteraction *domain.OpsAgentInteraction
	if hasContinue {
		if session.Id == 0 {
			utils.ErrorWithMsg(ctx, "继续执行需要已有会话", nil)
			return
		}
		var inter domain.OpsAgentInteraction
		if err := db.Where("id = ?", req.ContinueInteractionId).First(&inter).Error; err != nil {
			utils.ErrorWithMsg(ctx, "交互不存在", err)
			return
		}
		if inter.UserID != userId || inter.SessionId != session.Id {
			utils.ErrorWithCode(ctx, global.CodeNotPermission, nil)
			return
		}
		if inter.Status == domain.OpsInteractionStatusPending {
			utils.ErrorWithMsg(ctx, "该交互尚未处理，无法继续执行", nil)
			return
		}
		continueInteraction = &inter
	} else {
		// 同一会话存在未处理的统一交互时，禁止发起新消息，避免破坏挂起中的 Run 状态
		var pendingCount int64
		if err := db.Model(&domain.OpsAgentInteraction{}).
			Where("session_id = ? AND user_id = ? AND status = ?", session.Id, userId, domain.OpsInteractionStatusPending).
			Count(&pendingCount).Error; err == nil && pendingCount > 0 {
			utils.ErrorWithMsg(ctx, "当前会话有未处理的确认/提问，请先处理后再继续", nil)
			return
		}
		// 已处理但未恢复的 stale waiting run：关闭后开始新任务
		if session.Id > 0 {
			var staleRuns []domain.OpsAgentRun
			if err := db.Where("session_id = ? AND user_id = ? AND status = ?",
				session.Id, userId, domain.OpsAgentRunStatusWaitingInteraction).Find(&staleRuns).Error; err == nil && len(staleRuns) > 0 {
				now := time.Now()
				for i := range staleRuns {
					_ = db.Model(&domain.OpsAgentRun{}).Where("id = ?", staleRuns[i].Id).Updates(map[string]interface{}{
						"status": domain.OpsAgentRunStatusCancelled, "error": "用户发起新消息，上一轮等待交互的 Run 已关闭", "completed_at": now,
					}).Error
				}
			}
		}
	}

	var (
		run          *domain.OpsAgentRun
		systemPrompt string
		baseMessages []*schema.Message
		isResume     bool
		auditInput   string
	)
	contextJSON := ""
	if req.Context != nil {
		if b, err := json.Marshal(req.Context); err == nil {
			contextJSON = string(b)
		}
	}

	if hasContinue && continueInteraction != nil && continueInteraction.RunId > 0 {
		// 恢复挂起中的同一 Run：从 checkpoint 读取完整消息 + 回填真实工具结果
		var existing domain.OpsAgentRun
		if err := db.Where("id = ?", continueInteraction.RunId).First(&existing).Error; err != nil {
			utils.ErrorWithMsg(ctx, "关联的 Agent 运行不存在", err)
			return
		}
		if existing.UserID != userId || existing.SessionId != session.Id {
			utils.ErrorWithCode(ctx, global.CodeNotPermission, nil)
			return
		}
		if existing.PendingInteractionID != continueInteraction.Id {
			utils.ErrorWithMsg(ctx, "交互与挂起的运行不匹配", nil)
			return
		}
		if existing.Status != domain.OpsAgentRunStatusWaitingInteraction {
			utils.ErrorWithMsg(ctx, fmt.Sprintf("当前运行状态为 %s，无法恢复", existing.Status), nil)
			return
		}
		// 原子抢占 Run，防止并发恢复同一运行
		claim := db.Model(&domain.OpsAgentRun{}).
			Where("id = ? AND status = ?", existing.Id, domain.OpsAgentRunStatusWaitingInteraction).
			Updates(map[string]interface{}{
				"status":                 domain.OpsAgentRunStatusRunning,
				"resume_count":           gorm.Expr("resume_count + 1"),
				"pending_interaction_id": 0,
				"pending_tool_call_id":   "",
			})
		if claim.Error != nil {
			utils.ErrorWithMsg(ctx, "恢复运行失败", claim.Error)
			return
		}
		if claim.RowsAffected == 0 {
			utils.ErrorWithMsg(ctx, "该运行正在恢复或已结束", nil)
			return
		}
		existing.Status = domain.OpsAgentRunStatusRunning
		existing.ResumeCount++
		run = &existing
		systemPrompt = existing.SystemPrompt
		if strings.TrimSpace(systemPrompt) == "" {
			systemPrompt = buildOpsSystemPrompt(ctx, db, req.Context)
		}
		checkpoint, err := opsagent.UnmarshalMessages(existing.Messages)
		if err != nil {
			markRunFailed(db, existing.Id, err.Error())
			utils.ErrorWithMsg(ctx, "Run 检查点损坏，无法恢复", err)
			return
		}
		resumed, err := opsagent.AppendResumeToolMessages(checkpoint, continueInteraction, existing.PendingToolCallID)
		if err != nil {
			markRunFailed(db, existing.Id, err.Error())
			utils.ErrorWithMsg(ctx, "恢复 Run 失败", err)
			return
		}
		baseMessages = resumed
		isResume = true
		auditInput = fmt.Sprintf("[Run#%d 恢复统一交互#%d %s]", existing.Id, continueInteraction.Id, continueInteraction.Status)
	} else {
		// 新建 Run（包含旧版无 runId 交互的兼容续跑）
		systemPrompt = buildOpsSystemPrompt(ctx, db, req.Context)
		var inputForLLM string
		if hasContinue && continueInteraction != nil {
			hist := buildOpsHistory(session.FormattedMessages)
			inputForLLM = buildContinuationInput(continueInteraction)
			auditInput = fmt.Sprintf("[统一交互#%d %s 继续执行]", continueInteraction.Id, continueInteraction.Status)
			baseMessages = append(baseMessages, hist...)
			baseMessages = append(baseMessages, schema.UserMessage(inputForLLM))
			session.Model = modelName
			session.SetContext(req.Context)
			if err := session.Save(db); err != nil {
				log.Error("保存运营助手会话失败", zap.Error(err))
				utils.ErrorWithMsg(ctx, "保存会话失败", err)
				return
			}
		} else {
			session.AppendUserMessage(req.Content)
			session.Model = modelName
			session.SetContext(req.Context)
			if err := session.Save(db); err != nil {
				log.Error("保存运营助手会话失败", zap.Error(err))
				utils.ErrorWithMsg(ctx, "保存会话失败", err)
				return
			}
			hist := buildOpsHistory(session.FormattedMessages[:len(session.FormattedMessages)-1])
			inputForLLM = req.Content
			auditInput = req.Content
			baseMessages = append(baseMessages, hist...)
			baseMessages = append(baseMessages, schema.UserMessage(inputForLLM))
		}
		checkpoint, err := opsagent.MarshalMessages(baseMessages)
		if err != nil {
			utils.ErrorWithMsg(ctx, "初始化 Run 检查点失败", err)
			return
		}
		newRun := &domain.OpsAgentRun{
			UserID: userId, SessionId: session.Id, Status: domain.OpsAgentRunStatusRunning,
			Model: modelName, SystemPrompt: systemPrompt, Context: contextJSON,
			Input: auditInput, Messages: checkpoint,
		}
		if err := db.Create(newRun).Error; err != nil {
			log.Error("创建运营 Agent Run 失败", zap.Error(err))
			utils.ErrorWithMsg(ctx, "创建运行失败", err)
			return
		}
		run = newRun
	}

	// 工具与模型解析器（注入 RunID，写工具挂起时关联到当前 Run）
	tools := toolops.ProvideOpsTools(toolops.OpsToolDeps{
		DB: db, COS: cosClient, UserID: userId, SessionID: session.Id, RunID: run.Id,
	}, "")
	modelResolver := resolver.NewChannelModelResolver(db)

	// SSE 响应头
	ctx.Writer.Header().Set("Content-Type", "text/event-stream")
	ctx.Writer.Header().Set("Cache-Control", "no-cache")
	ctx.Writer.Header().Set("Connection", "keep-alive")
	ctx.Writer.Header().Set("Transfer-Encoding", "chunked")
	ctx.Writer.Header().Set("X-Accel-Buffering", "no")

	ctxWithCancel, cancel := context.WithCancel(ctx)
	defer cancel()

	writeFrame := func(data map[string]interface{}) error {
		jsonData, err := json.Marshal(data)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(ctx.Writer, "data: %s\n\n", jsonData); err != nil {
			cancel()
			return err
		}
		ctx.Writer.Flush()
		return nil
	}

	// 审计与流式统计
	startTime := time.Now()
	var (
		toolCallRecords      []map[string]string
		capturedInteractions []domain.OpsInteraction
		streamedContent      string
		streamedReasoning    string
		liveToolCalls        []domain.OpsChatToolCall
		emittedContent       bool
	)
	opLog := domain.OpsAgentLog{
		UserID: userId, SessionId: session.Id, Model: modelName, Input: auditInput, Status: "running",
	}
	if req.Context != nil {
		opLog.Page = req.Context.Page
		opLog.Context = contextJSON
	}
	defer func() {
		opLog.DurationMs = time.Since(startTime).Milliseconds()
		if len(toolCallRecords) > 0 {
			if tcJSON, err := json.Marshal(toolCallRecords); err == nil {
				opLog.ToolCalls = string(tcJSON)
			}
		}
		if err := db.Create(&opLog).Error; err != nil {
			log.Error("保存运营助手审计日志失败", zap.Error(err))
		}
	}()

	_ = writeFrame(map[string]interface{}{"type": "session", "sessionId": session.Id})

	callback := func(chunk *global.Chunk) error {
		if chunk.ToolCallId != "" {
			toolCallRecords = append(toolCallRecords, map[string]string{
				"id": chunk.ToolCallId, "name": chunk.ToolName,
				"params": chunk.ToolParams, "result": chunk.ToolResult, "status": chunk.ToolStatus,
			})
			upsertLiveToolCall(&liveToolCalls, chunk)
			if chunk.ToolStatus == "running" {
				return writeFrame(map[string]interface{}{
					"type": "tool_call", "toolCallId": chunk.ToolCallId,
					"toolName": chunk.ToolName, "toolParams": chunk.ToolParams,
					"status": "running", "showMsg": chunk.ShowMsg,
				})
			}
			return writeFrame(map[string]interface{}{
				"type": "tool_result", "toolCallId": chunk.ToolCallId,
				"toolName": chunk.ToolName, "toolResult": chunk.ToolResult,
				"status": chunk.ToolStatus, "showMsg": chunk.ShowMsg,
			})
		}
		if chunk.Content != "" || chunk.ReasoningContent != "" {
			emittedContent = true
			streamedContent += chunk.Content
			streamedReasoning += chunk.ReasoningContent
			return writeFrame(map[string]interface{}{
				"type": "content", "content": chunk.Content, "reasoningContent": chunk.ReasoningContent,
			})
		}
		if chunk.ShowMsg != "" {
			return writeFrame(map[string]interface{}{"type": "show_msg", "showMsg": chunk.ShowMsg})
		}
		return nil
	}

	cfg := &opsagent.Config{
		NodeID:            "ops-agent",
		NodeLabel:         "运营助手",
		ModelName:         modelName,
		SystemPrompt:      systemPrompt,
		Resolver:          modelResolver,
		ChatModel:         agentChatModelForTest,
		MaxToolRounds:     maxRounds,
		Tools:             tools,
		ToolNames:         toolops.PageToolNames(""),
		IsInteractionTool: toolops.IsInteractionTool,
		Callback:          callback,
		Stream:            true,
	}

	var (
		outcome *opsagent.Outcome
		runErr  error
	)
	if isResume {
		outcome, runErr = opsagent.Resume(ctxWithCancel, cfg, baseMessages, run.Rounds)
	} else {
		outcome, runErr = opsagent.Run(ctxWithCancel, cfg, baseMessages)
	}

	now := time.Now()
	if runErr != nil {
		runStatus := domain.OpsAgentRunStatusFailed
		assistantMsg := domain.OpsChatMessage{
			Role: "assistant", Content: streamedContent, Reasoning: streamedReasoning,
			ToolCalls: liveToolCalls, DurationMs: time.Since(startTime).Milliseconds(),
		}
		opLog.Error = runErr.Error()
		opLog.Status = auditStatusFailed
		if ctxWithCancel.Err() != nil {
			runStatus = domain.OpsAgentRunStatusInterrupted
			opLog.Status = "interrupted"
			assistantMsg.Interrupted = true
		} else {
			assistantMsg.Error = runErr.Error()
		}
		_ = db.Model(&domain.OpsAgentRun{}).Where("id = ?", run.Id).Updates(map[string]interface{}{
			"status": runStatus, "error": runErr.Error(), "completed_at": now,
		}).Error
		opLog.Output = ""
		appendAndSaveSession(db, session, assistantMsg)
		_ = writeFrame(map[string]interface{}{"type": "error", "error": runErr.Error(), "end": true})
		return
	}

	if outcome == nil {
		err := fmt.Errorf("agent 运行返回空结果")
		_ = db.Model(&domain.OpsAgentRun{}).Where("id = ?", run.Id).Updates(map[string]interface{}{
			"status": domain.OpsAgentRunStatusFailed, "error": err.Error(), "completed_at": now,
		}).Error
		appendAndSaveSession(db, session, domain.OpsChatMessage{Role: "assistant", Error: err.Error()})
		_ = writeFrame(map[string]interface{}{"type": "error", "error": err.Error(), "end": true})
		return
	}

	checkpointJSON, cpErr := opsagent.MarshalMessages(outcome.Messages)
	if cpErr != nil {
		log.Error("序列化 Run 检查点失败", zap.Int64("runId", run.Id), zap.Error(cpErr))
	}

	if outcome.Status == opsagent.StatusSuspended {
		pi := outcome.PendingInteraction
		if pi != nil {
			capturedInteractions = append(capturedInteractions, *pi)
			_ = db.Model(&domain.OpsAgentInteraction{}).Where("id = ?", pi.Id).
				Update("tool_call_id", outcome.PendingToolCallID).Error
			if b, err := json.Marshal(pi); err == nil {
				opLog.Proposal = string(b)
			}
		}
		updates := map[string]interface{}{
			"status":                 domain.OpsAgentRunStatusWaitingInteraction,
			"rounds":                 outcome.Rounds,
			"messages":               checkpointJSON,
			"pending_interaction_id": int64(0),
			"pending_tool_call_id":   outcome.PendingToolCallID,
			"result":                 "",
			"error":                  "",
			"completed_at":           nil,
		}
		if pi != nil {
			updates["pending_interaction_id"] = pi.Id
		}
		if err := db.Model(&domain.OpsAgentRun{}).Where("id = ?", run.Id).Updates(updates).Error; err != nil {
			log.Error("保存挂起 Run 状态失败", zap.Int64("runId", run.Id), zap.Error(err))
		}
		if pi != nil {
			_ = writeFrame(map[string]interface{}{"type": "interaction", "interaction": pi})
		}
		assistantMsg := domain.OpsChatMessage{
			Role: "assistant", Content: streamedContent, Reasoning: streamedReasoning,
			ToolCalls: liveToolCalls, Interactions: capturedInteractions,
			DurationMs: time.Since(startTime).Milliseconds(),
		}
		appendAndSaveSession(db, session, assistantMsg)
		opLog.Status = "waiting_interaction"
		opLog.Output = streamedContent
		_ = writeFrame(map[string]interface{}{"type": "end", "end": true, "durationMs": assistantMsg.DurationMs})
		return
	}

	// completed
	finalResult := outcome.Result
	if !emittedContent && finalResult != "" {
		streamedContent = finalResult
		_ = writeFrame(map[string]interface{}{"type": "content", "content": finalResult, "reasoningContent": ""})
	}
	if err := db.Model(&domain.OpsAgentRun{}).Where("id = ?", run.Id).Updates(map[string]interface{}{
		"status": domain.OpsAgentRunStatusCompleted, "rounds": outcome.Rounds,
		"messages": checkpointJSON, "result": finalResult, "error": "",
		"pending_interaction_id": int64(0), "pending_tool_call_id": "", "completed_at": now,
	}).Error; err != nil {
		log.Error("保存完成 Run 状态失败", zap.Int64("runId", run.Id), zap.Error(err))
	}
	assistantMsg := domain.OpsChatMessage{
		Role: "assistant", Content: streamedContent, Reasoning: streamedReasoning,
		ToolCalls: liveToolCalls, Interactions: capturedInteractions,
		DurationMs: time.Since(startTime).Milliseconds(),
	}
	if assistantMsg.Content == "" && finalResult != "" {
		assistantMsg.Content = finalResult
	}
	appendAndSaveSession(db, session, assistantMsg)
	opLog.Status = auditStatusSuccess
	opLog.Output = finalResult
	_ = writeFrame(map[string]interface{}{"type": "end", "end": true, "durationMs": assistantMsg.DurationMs})
}

func markRunFailed(db *gorm.DB, runID int64, errMsg string) {
	_ = db.Model(&domain.OpsAgentRun{}).Where("id = ?", runID).Updates(map[string]interface{}{
		"status": domain.OpsAgentRunStatusFailed, "error": errMsg, "completed_at": time.Now(),
	}).Error
}
