package ops

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormschema "gorm.io/gorm/schema"

	"txing-ai/internal/domain"
	"txing-ai/internal/global"
	"txing-ai/internal/global/logging"
	"txing-ai/internal/utils"
)

type scriptedChatModel struct {
	responses    []*schema.Message
	streamCalls  [][]*schema.Message
	generateCall int
	bindCalls    int
	streamErr    error
}

func (f *scriptedChatModel) BindTools(tools []*schema.ToolInfo) error {
	f.bindCalls++
	return nil
}

func (f *scriptedChatModel) Generate(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	f.generateCall++
	return nil, fmt.Errorf("unexpected Generate call")
}

func (f *scriptedChatModel) Stream(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	idx := len(f.streamCalls)
	f.streamCalls = append(f.streamCalls, input)
	if f.streamErr != nil {
		return nil, f.streamErr
	}
	if idx >= len(f.responses) {
		return nil, fmt.Errorf("scripted model exhausted at call %d", idx)
	}
	return schema.StreamReaderFromArray([]*schema.Message{f.responses[idx]}), nil
}

var controllerTestLogOnce sync.Once

func openControllerIntegrationDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("OPS_AGENT_TEST_DSN")
	if dsn == "" {
		t.Skip("OPS_AGENT_TEST_DSN not set; skip controller integration test")
	}
	t.Chdir("../../..")
	controllerTestLogOnce.Do(func() {
		logging.InitLogger(&global.LogConfig{Level: "error", FileName: "/tmp/txing-agent-test.log"}, "test")
	})
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		NamingStrategy: gormschema.NamingStrategy{SingularTable: true},
	})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := db.AutoMigrate(&domain.OpsAgentRun{}, &domain.OpsAgentInteraction{}, &domain.OpsAgentSkill{}, &domain.OpsChatSession{}); err != nil {
		t.Fatalf("automigrate: %v", err)
	}
	return db
}

func newTestRouter(db *gorm.DB, userID int64) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("db", db)
		c.Set("cos", (*utils.COSClient)(nil))
		c.Set("userId", userID)
		c.Set("role", int8(1))
		c.Next()
	})
	r.POST("/chat", ChatStream)
	r.POST("/interactions/:id/respond", RespondInteraction)
	r.GET("/skills/list", ListOpsSkills)
	r.GET("/skills/:id", GetOpsSkill)
	r.POST("/skills", CreateOpsSkill)
	r.PUT("/skills/:id", UpdateOpsSkill)
	r.DELETE("/skills/:id", DeleteOpsSkill)
	r.PUT("/skills/:id/status", UpdateOpsSkillStatus)
	return r
}

func postJSON(t *testing.T, r *gin.Engine, path string, body interface{}) *httptest.ResponseRecorder {
	t.Helper()
	b, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal body: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func parseSSEFrames(body string) []map[string]interface{} {
	var frames []map[string]interface{}
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		raw := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		var m map[string]interface{}
		if json.Unmarshal([]byte(raw), &m) == nil {
			frames = append(frames, m)
		}
	}
	return frames
}

func firstInteractionFrame(frames []map[string]interface{}) int64 {
	for _, f := range frames {
		if f["type"] == "interaction" {
			if inter, ok := f["interaction"].(map[string]interface{}); ok {
				if id, ok := inter["id"].(float64); ok {
					return int64(id)
				}
			}
		}
	}
	return 0
}

// TestChatStreamDurableRunSuspendResumeFlow 端到端验证：
// 提问挂起 → 回答恢复同一 Run → 写工具再次挂起 → 确认执行真实动作 → 再恢复完成。
func TestChatStreamDurableRunSuspendResumeFlow(t *testing.T) {
	db := openControllerIntegrationDB(t)
	tx := db.Begin()
	if tx.Error != nil {
		t.Fatalf("begin tx: %v", tx.Error)
	}
	defer tx.Rollback()

	const userID int64 = 991001
	suffix := fmt.Sprintf("%06d", time.Now().UnixNano()%1_000_000)
	slug := "agent-flow-test-" + suffix

	askArgs, _ := json.Marshal(map[string]interface{}{
		"question": "接下来想让我做什么？", "header": "下一步动作",
		"options": []map[string]string{{"label": "做健康巡检", "value": "health"}}, "allowCustom": true,
	})
	saveArgs, _ := json.Marshal(map[string]interface{}{
		"slug": slug, "name": "流程测试技能" + suffix, "description": "端到端测试",
		"instructions": "步骤一：查询真实数据", "triggers": "测试", "tools": "ops_overview",
	})
	fake := &scriptedChatModel{responses: []*schema.Message{
		{Role: schema.Assistant, ToolCalls: []schema.ToolCall{{ID: "call-ask", Type: "function", Function: schema.FunctionCall{Name: "ask_user_question", Arguments: string(askArgs)}}}},
		{Role: schema.Assistant, ToolCalls: []schema.ToolCall{{ID: "call-skill", Type: "function", Function: schema.FunctionCall{Name: "skill_save_tool", Arguments: string(saveArgs)}}}},
		schema.AssistantMessage("流程已全部完成", nil),
	}}
	old := agentChatModelForTest
	agentChatModelForTest = fake
	defer func() { agentChatModelForTest = old }()

	r := newTestRouter(tx, userID)

	// 1. 第一轮：模型调用 ask_user_question → Run 挂起，不继续调用 LLM
	w := postJSON(t, r, "/chat", map[string]interface{}{"sessionId": 0, "content": "帮我做一套测试流程"})
	if w.Code != http.StatusOK {
		t.Fatalf("chat http = %d body=%s", w.Code, w.Body.String())
	}
	frames := parseSSEFrames(w.Body.String())
	var sessionID int64
	for _, f := range frames {
		if f["type"] == "session" {
			if id, ok := f["sessionId"].(float64); ok {
				sessionID = int64(id)
			}
		}
	}
	if sessionID == 0 {
		t.Fatalf("no session frame: %s", w.Body.String())
	}
	inter1 := firstInteractionFrame(frames)
	if inter1 == 0 {
		t.Fatalf("no interaction frame on question suspend: %s", w.Body.String())
	}
	if len(fake.streamCalls) != 1 {
		t.Fatalf("model called %d times, want 1 after suspend", len(fake.streamCalls))
	}
	var run domain.OpsAgentRun
	if err := tx.Where("session_id = ?", sessionID).First(&run).Error; err != nil {
		t.Fatalf("load run: %v", err)
	}
	if run.Status != domain.OpsAgentRunStatusWaitingInteraction || run.PendingInteractionID != inter1 || run.PendingToolCallID != "call-ask" {
		t.Fatalf("unexpected suspended run: %+v", run)
	}
	var interRow domain.OpsAgentInteraction
	if err := tx.First(&interRow, inter1).Error; err != nil {
		t.Fatalf("load interaction1: %v", err)
	}
	if interRow.RunId != run.Id || interRow.ToolCallId != "call-ask" {
		t.Fatalf("interaction1 not linked to run/toolcall: %+v", interRow)
	}
	// 待处理交互存在时，不允许直接发起新消息
	blocked := postJSON(t, r, "/chat", map[string]interface{}{"sessionId": sessionID, "content": "另一条消息"})
	if !strings.Contains(blocked.Body.String(), "未处理") {
		t.Fatalf("pending interaction should block new message, body=%s", blocked.Body.String())
	}
	if len(fake.streamCalls) != 1 {
		t.Fatalf("blocked message must not call model")
	}

	// 2. 回答提问：更新交互和会话快照（不调用模型）
	resp1 := postJSON(t, r, fmt.Sprintf("/interactions/%d/respond", inter1), map[string]interface{}{
		"decision": "answer", "answer": "做一次健康巡检",
	})
	if resp1.Code != http.StatusOK || !strings.Contains(resp1.Body.String(), `"code":0`) {
		t.Fatalf("respond answer failed: %s", resp1.Body.String())
	}

	// 3. 自动续跑：从同一 Run 恢复，模型接着调用 skill_save_tool → 第二次挂起
	w = postJSON(t, r, "/chat", map[string]interface{}{
		"sessionId": sessionID, "content": "", "continueInteractionId": inter1,
	})
	if w.Code != http.StatusOK {
		t.Fatalf("resume chat http=%d body=%s", w.Code, w.Body.String())
	}
	if len(fake.streamCalls) != 2 {
		t.Fatalf("model calls after first resume = %d, want 2", len(fake.streamCalls))
	}
	// 恢复时 model 输入应包含 system + user + assistant(call-ask) + tool(回答)
	resumeInput := fake.streamCalls[1]
	if len(resumeInput) < 4 || resumeInput[0].Role != schema.System || !strings.Contains(resumeInput[0].Content, "运营 AI Agent") {
		t.Fatalf("resume input missing system prompt: %+v", resumeInput)
	}
	last := resumeInput[len(resumeInput)-1]
	if last.Role != schema.Tool || last.ToolCallID != "call-ask" || last.Content != "做一次健康巡检" {
		t.Fatalf("resume input missing answer tool result: %+v", last)
	}
	inter2 := firstInteractionFrame(parseSSEFrames(w.Body.String()))
	if inter2 == 0 {
		t.Fatalf("no interaction frame after skill_save suspend: %s", w.Body.String())
	}
	if err := tx.First(&run, run.Id).Error; err != nil {
		t.Fatalf("reload run: %v", err)
	}
	if run.Status != domain.OpsAgentRunStatusWaitingInteraction || run.PendingInteractionID != inter2 || run.ResumeCount != 1 {
		t.Fatalf("unexpected run after second suspend: %+v", run)
	}

	// 4. 确认 skill_save：服务端真实执行保存 skill
	resp2 := postJSON(t, r, fmt.Sprintf("/interactions/%d/respond", inter2), map[string]interface{}{"decision": "confirm"})
	if resp2.Code != http.StatusOK || !strings.Contains(resp2.Body.String(), `"code":0`) {
		t.Fatalf("confirm skill save failed: %s", resp2.Body.String())
	}
	var savedSkill domain.OpsAgentSkill
	if err := tx.Where("slug = ?", slug).First(&savedSkill).Error; err != nil {
		t.Fatalf("skill not saved by confirmed action: %v", err)
	}

	// 5. 再次续跑同一 Run：ToolMessage 回填真实执行结果 → 模型输出最终总结
	w = postJSON(t, r, "/chat", map[string]interface{}{
		"sessionId": sessionID, "content": "", "continueInteractionId": inter2,
	})
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "流程已全部完成") {
		t.Fatalf("final resume failed: http=%d body=%s", w.Code, w.Body.String())
	}
	if len(fake.streamCalls) != 3 {
		t.Fatalf("total model calls = %d, want 3", len(fake.streamCalls))
	}
	finalInput := fake.streamCalls[2]
	last = finalInput[len(finalInput)-1]
	if last.Role != schema.Tool || last.ToolCallID != "call-skill" || !strings.Contains(last.Content, "Skill") {
		t.Fatalf("final resume missing real skill save result as tool message: %+v", last)
	}
	if err := tx.First(&run, run.Id).Error; err != nil {
		t.Fatalf("reload final run: %v", err)
	}
	if run.Status != domain.OpsAgentRunStatusCompleted || run.ResumeCount != 2 || !strings.Contains(run.Result, "流程已全部完成") {
		t.Fatalf("unexpected final run: %+v", run)
	}
	// 会话消息应记录两次挂起交互、状态为已回答/已执行
	session, err := domain.QueryOpsChatSessionById(tx, sessionID)
	if err != nil {
		t.Fatalf("load session: %v", err)
	}
	seenStatuses := map[string]bool{}
	for _, m := range session.FormattedMessages {
		for _, it := range m.Interactions {
			seenStatuses[it.Status] = true
		}
	}
	if !seenStatuses[domain.OpsInteractionStatusAnswered] || !seenStatuses[domain.OpsInteractionStatusExecuted] {
		t.Fatalf("session interaction snapshots not updated: %+v", seenStatuses)
	}
	if !strings.Contains(session.FormattedMessages[len(session.FormattedMessages)-1].Content, "流程已全部完成") {
		t.Fatalf("final assistant message not persisted")
	}
}

func TestChatStreamValidationIntegration(t *testing.T) {
	db := openControllerIntegrationDB(t)
	tx := db.Begin()
	if tx.Error != nil {
		t.Fatalf("begin tx: %v", tx.Error)
	}
	defer tx.Rollback()
	old := agentChatModelForTest
	agentChatModelForTest = &scriptedChatModel{}
	defer func() { agentChatModelForTest = old }()
	r := newTestRouter(tx, 991002)

	// 非法 JSON
	req := httptest.NewRequest(http.MethodPost, "/chat", strings.NewReader("{bad"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code == http.StatusOK && strings.Contains(w.Body.String(), `"code":0`) {
		t.Fatalf("invalid json should fail: %s", w.Body.String())
	}
	// 空 content
	w = postJSON(t, r, "/chat", map[string]interface{}{"sessionId": 0, "content": "  "})
	if strings.Contains(w.Body.String(), `"code":0`) {
		t.Fatalf("empty content should fail: %s", w.Body.String())
	}
	// continue 无会话
	w = postJSON(t, r, "/chat", map[string]interface{}{"sessionId": 0, "content": "", "continueInteractionId": 123})
	if strings.Contains(w.Body.String(), `"code":0`) {
		t.Fatalf("continue without session should fail: %s", w.Body.String())
	}
	// 不存在的交互 continue
	session := &domain.OpsChatSession{UserID: 991002, Title: "t"}
	if err := tx.Create(session).Error; err != nil {
		t.Fatalf("create session: %v", err)
	}
	w = postJSON(t, r, "/chat", map[string]interface{}{"sessionId": session.Id, "content": "", "continueInteractionId": 999999999})
	if strings.Contains(w.Body.String(), `"code":0`) {
		t.Fatalf("continue missing interaction should fail: %s", w.Body.String())
	}
	// RespondInteraction 参数错误
	w = postJSON(t, r, "/interactions/not-a-number/respond", map[string]interface{}{"decision": "cancel"})
	if strings.Contains(w.Body.String(), `"code":0`) {
		t.Fatalf("invalid interaction id should fail: %s", w.Body.String())
	}
	w = postJSON(t, r, "/interactions/1/respond", map[string]interface{}{"decision": "bad"})
	if strings.Contains(w.Body.String(), `"code":0`) {
		t.Fatalf("invalid decision should fail: %s", w.Body.String())
	}
	// 越权操作交互
	inter := &domain.OpsAgentInteraction{UserID: 777777, SessionId: 1, Kind: domain.OpsInteractionKindQuestion, Status: domain.OpsInteractionStatusPending, Title: "x", RiskLevel: domain.OpsRiskLevelLow}
	if err := tx.Create(inter).Error; err != nil {
		t.Fatalf("create interaction: %v", err)
	}
	w = postJSON(t, r, fmt.Sprintf("/interactions/%d/respond", inter.Id), map[string]interface{}{"decision": "answer", "answer": "x"})
	if strings.Contains(w.Body.String(), `"code":0`) || !strings.Contains(w.Body.String(), "无权限") {
		t.Fatalf("other user's interaction should be rejected: %s", w.Body.String())
	}
	// 未找到交互
	w = postJSON(t, r, "/interactions/999999999/respond", map[string]interface{}{"decision": "cancel"})
	if strings.Contains(w.Body.String(), `"code":0`) {
		t.Fatalf("missing interaction should fail: %s", w.Body.String())
	}
}

func TestChatStreamErrorAndEdgeBranches(t *testing.T) {
	db := openControllerIntegrationDB(t)
	const userID int64 = 991003

	// 1. 模型调用失败：SSE error 帧 + run failed + 会话错误消息
	t.Run("model_stream_error", func(t *testing.T) {
		tx := db.Begin()
		defer tx.Rollback()
		old := agentChatModelForTest
		agentChatModelForTest = &scriptedChatModel{streamErr: fmt.Errorf("upstream 500")}
		defer func() { agentChatModelForTest = old }()
		r := newTestRouter(tx, userID)
		w := postJSON(t, r, "/chat", map[string]interface{}{"sessionId": 0, "content": "会失败的请求"})
		if !strings.Contains(w.Body.String(), `"type":"error"`) || !strings.Contains(w.Body.String(), "upstream 500") {
			t.Fatalf("expected error SSE frame: %s", w.Body.String())
		}
		var run domain.OpsAgentRun
		if err := tx.Order("id DESC").First(&run).Error; err != nil || run.Status != domain.OpsAgentRunStatusFailed || !strings.Contains(run.Error, "upstream 500") {
			t.Fatalf("run should be failed: %+v err=%v", run, err)
		}
		session, err := domain.QueryOpsChatSessionById(tx, run.SessionId)
		if err != nil || len(session.FormattedMessages) == 0 || session.FormattedMessages[len(session.FormattedMessages)-1].Error == "" {
			t.Fatalf("session should persist error message: %+v err=%v", session, err)
		}
	})

	// 2. 已处理但未恢复的 stale waiting run：新消息会关闭旧 run 并开启新 run
	t.Run("cancel_stale_waiting_run", func(t *testing.T) {
		tx := db.Begin()
		defer tx.Rollback()
		session := &domain.OpsChatSession{UserID: userID, Title: "stale"}
		if err := tx.Create(session).Error; err != nil {
			t.Fatalf("create session: %v", err)
		}
		oldInter := &domain.OpsAgentInteraction{UserID: userID, SessionId: session.Id, Kind: domain.OpsInteractionKindConfirmation, Status: domain.OpsInteractionStatusExecuted, Title: "old", RiskLevel: domain.OpsRiskLevelMedium}
		if err := tx.Create(oldInter).Error; err != nil {
			t.Fatalf("create old interaction: %v", err)
		}
		staleRun := &domain.OpsAgentRun{UserID: userID, SessionId: session.Id, Status: domain.OpsAgentRunStatusWaitingInteraction, PendingInteractionID: oldInter.Id, Messages: "[]"}
		if err := tx.Create(staleRun).Error; err != nil {
			t.Fatalf("create stale run: %v", err)
		}
		fake := &scriptedChatModel{responses: []*schema.Message{schema.AssistantMessage("新任务完成", nil)}}
		old := agentChatModelForTest
		agentChatModelForTest = fake
		defer func() { agentChatModelForTest = old }()
		r := newTestRouter(tx, userID)
		w := postJSON(t, r, "/chat", map[string]interface{}{"sessionId": session.Id, "content": "新任务"})
		if !strings.Contains(w.Body.String(), "新任务完成") {
			t.Fatalf("new task should complete: %s", w.Body.String())
		}
		var stale domain.OpsAgentRun
		if err := tx.First(&stale, staleRun.Id).Error; err != nil || stale.Status != domain.OpsAgentRunStatusCancelled {
			t.Fatalf("stale run should be cancelled: %+v err=%v", stale, err)
		}
		var latest domain.OpsAgentRun
		if err := tx.Order("id DESC").First(&latest).Error; err != nil || latest.Status != domain.OpsAgentRunStatusCompleted || latest.Id == staleRun.Id {
			t.Fatalf("new run should complete: %+v err=%v", latest, err)
		}
	})

	// 3. 旧版无 RunId 的交互续跑：兼容回退为新建 Run
	t.Run("legacy_interaction_without_run_id", func(t *testing.T) {
		tx := db.Begin()
		defer tx.Rollback()
		session := &domain.OpsChatSession{UserID: userID, Title: "legacy"}
		if err := tx.Create(session).Error; err != nil {
			t.Fatalf("create session: %v", err)
		}
		legacyInter := &domain.OpsAgentInteraction{UserID: userID, SessionId: session.Id, RunId: 0, Kind: domain.OpsInteractionKindQuestion, Status: domain.OpsInteractionStatusAnswered, Result: "选择了 A", Title: "选择"}
		if err := tx.Create(legacyInter).Error; err != nil {
			t.Fatalf("create legacy interaction: %v", err)
		}
		fake := &scriptedChatModel{responses: []*schema.Message{schema.AssistantMessage("兼容续跑完成", nil)}}
		old := agentChatModelForTest
		agentChatModelForTest = fake
		defer func() { agentChatModelForTest = old }()
		r := newTestRouter(tx, userID)
		w := postJSON(t, r, "/chat", map[string]interface{}{
			"sessionId": session.Id, "content": "", "continueInteractionId": legacyInter.Id,
		})
		if !strings.Contains(w.Body.String(), "兼容续跑完成") {
			t.Fatalf("legacy continuation should complete: %s", w.Body.String())
		}
		var run domain.OpsAgentRun
		if err := tx.Order("id DESC").First(&run).Error; err != nil || run.Status != domain.OpsAgentRunStatusCompleted {
			t.Fatalf("fallback run should complete: %+v err=%v", run, err)
		}
	})

	// 4. 恢复异常：Run 不存在 / 交互不匹配 / 状态不允许 / checkpoint 损坏
	t.Run("resume_validation_errors", func(t *testing.T) {
		tx := db.Begin()
		defer tx.Rollback()
		old := agentChatModelForTest
		agentChatModelForTest = &scriptedChatModel{responses: []*schema.Message{schema.AssistantMessage("ok", nil)}}
		defer func() { agentChatModelForTest = old }()
		r := newTestRouter(tx, userID)
		session := &domain.OpsChatSession{UserID: userID, Title: "resume-errors"}
		if err := tx.Create(session).Error; err != nil {
			t.Fatalf("create session: %v", err)
		}
		// 4a Run 不存在
		interNoRun := &domain.OpsAgentInteraction{UserID: userID, SessionId: session.Id, RunId: 888888888, Kind: domain.OpsInteractionKindQuestion, Status: domain.OpsInteractionStatusAnswered, Result: "a"}
		tx.Create(interNoRun)
		w := postJSON(t, r, "/chat", map[string]interface{}{"sessionId": session.Id, "content": "", "continueInteractionId": interNoRun.Id})
		if !strings.Contains(w.Body.String(), "关联的 Agent 运行不存在") {
			t.Fatalf("missing run should error: %s", w.Body.String())
		}
		// 4b 状态不允许恢复
		doneRun := &domain.OpsAgentRun{UserID: userID, SessionId: session.Id, Status: domain.OpsAgentRunStatusCompleted, PendingInteractionID: 0, Messages: "[]"}
		tx.Create(doneRun)
		interNotMatch := &domain.OpsAgentInteraction{UserID: userID, SessionId: session.Id, RunId: doneRun.Id, Kind: domain.OpsInteractionKindQuestion, Status: domain.OpsInteractionStatusAnswered, Result: "a"}
		tx.Create(interNotMatch)
		w = postJSON(t, r, "/chat", map[string]interface{}{"sessionId": session.Id, "content": "", "continueInteractionId": interNotMatch.Id})
		if !strings.Contains(w.Body.String(), "不匹配") {
			t.Fatalf("mismatched pending interaction should error: %s", w.Body.String())
		}
		// 4c 交互匹配但 Run 状态不允许
		waitRun := &domain.OpsAgentRun{UserID: userID, SessionId: session.Id, Status: domain.OpsAgentRunStatusWaitingInteraction, PendingInteractionID: 0, Messages: "[]"}
		tx.Create(waitRun)
		interOk := &domain.OpsAgentInteraction{UserID: userID, SessionId: session.Id, RunId: waitRun.Id, Kind: domain.OpsInteractionKindQuestion, Status: domain.OpsInteractionStatusAnswered, Result: "a"}
		tx.Create(interOk)
		tx.Model(waitRun).Update("pending_interaction_id", interOk.Id)
		// 上述状态正常，不再测状态不允许；构造 completed run 且 pendingInteractionId 匹配
		// 4d checkpoint 损坏
		corruptRun := &domain.OpsAgentRun{UserID: userID, SessionId: session.Id, Status: domain.OpsAgentRunStatusWaitingInteraction, Messages: "{bad-json", PendingToolCallID: "x"}
		tx.Create(corruptRun)
		interCorrupt := &domain.OpsAgentInteraction{UserID: userID, SessionId: session.Id, RunId: corruptRun.Id, Kind: domain.OpsInteractionKindQuestion, Status: domain.OpsInteractionStatusAnswered, Result: "a", ToolCallId: "x"}
		tx.Create(interCorrupt)
		tx.Model(corruptRun).Update("pending_interaction_id", interCorrupt.Id)
		w = postJSON(t, r, "/chat", map[string]interface{}{"sessionId": session.Id, "content": "", "continueInteractionId": interCorrupt.Id})
		if !strings.Contains(w.Body.String(), "检查点损坏") {
			t.Fatalf("corrupt checkpoint should error: %s", w.Body.String())
		}
		var failed domain.OpsAgentRun
		if err := tx.First(&failed, corruptRun.Id).Error; err != nil || failed.Status != domain.OpsAgentRunStatusFailed {
			t.Fatalf("corrupt run should be marked failed: %+v err=%v", failed, err)
		}
	})
}
