package ops

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"

	"txing-ai/internal/domain"
)

func openOpsAgentTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("OPS_AGENT_TEST_DSN")
	if dsn == "" {
		t.Skip("OPS_AGENT_TEST_DSN not set; skip ops agent DB integration test")
	}
	t.Chdir("../../..")
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{SingularTable: true},
	})
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	if err := db.AutoMigrate(&domain.OpsAgentInteraction{}, &domain.OpsAgentSkill{}); err != nil {
		t.Fatalf("automigrate: %v", err)
	}
	return db
}

func TestAgentInteractionSkillAndQuestionFlow(t *testing.T) {
	db := openOpsAgentTestDB(t)
	if err := SeedBuiltinSkills(db); err != nil {
		t.Fatalf("SeedBuiltinSkills: %v", err)
	}
	var builtinCount int64
	if err := db.Model(&domain.OpsAgentSkill{}).Where("builtin = ?", true).Count(&builtinCount).Error; err != nil {
		t.Fatalf("count builtin skills: %v", err)
	}
	if builtinCount < int64(len(builtinSkills)) {
		t.Fatalf("builtin skills = %d, want >= %d", builtinCount, len(builtinSkills))
	}

	ctx := context.Background()
	deps := OpsToolDeps{DB: db, UserID: 990001, SessionID: 990001, RunID: 880001}
	slug := fmt.Sprintf("test-agent-skill-%d", time.Now().UnixNano())
	defer func() {
		db.Unscoped().Where("slug = ?", slug).Delete(&domain.OpsAgentSkill{})
		db.Unscoped().Where("user_id IN ?", []int64{990001, 990002}).Delete(&domain.OpsAgentInteraction{})
	}()

	// 1. skill_save 写工具只能生成 pending 交互，不能直接落库
	res, err := deps.saveSkill(ctx, &skillSaveRequest{
		Slug: slug, Name: "测试 Skill", Description: "临时测试",
		Instructions: "1. 查询真实数据\n2. 调用写工具并等待确认",
		Triggers:     "测试", Tools: "ops_overview",
	})
	if err != nil {
		t.Fatalf("saveSkill: %v", err)
	}
	if res.Status != AgentToolPendingStatus || res.Interaction == nil || res.Interaction.Id <= 0 {
		t.Fatalf("expected pending interaction envelope, got %+v", res)
	}
	var beforeCount int64
	db.Model(&domain.OpsAgentSkill{}).Where("slug = ?", slug).Count(&beforeCount)
	if beforeCount != 0 {
		t.Fatalf("write tool executed directly without confirmation!")
	}
	// 确认前数据库交互记录应为 pending
	var row domain.OpsAgentInteraction
	if err := db.First(&row, res.Interaction.Id).Error; err != nil {
		t.Fatalf("load interaction: %v", err)
	}
	if row.Status != domain.OpsInteractionStatusPending || row.ToolName != SkillSaveToolName {
		t.Fatalf("unexpected interaction row: status=%s tool=%s", row.Status, row.ToolName)
	}
	if row.RunId != deps.RunID {
		t.Fatalf("interaction RunId = %d, want %d", row.RunId, deps.RunID)
	}

	// 2. 用户确认后由服务端执行，Skill 才真正写入
	payload, resolved, err := ResolveInteractionWithDeps(ctx, deps, res.Interaction.Id, deps.UserID, "confirm", nil, "", "")
	if err != nil {
		t.Fatalf("confirm skill_save: %v", err)
	}
	if resolved.Status != domain.OpsInteractionStatusExecuted || payload.Status != domain.OpsInteractionStatusExecuted {
		t.Fatalf("expected executed, got row=%s payload=%s", resolved.Status, payload.Status)
	}
	var saved domain.OpsAgentSkill
	if err := db.Where("slug = ?", slug).First(&saved).Error; err != nil {
		t.Fatalf("skill not saved after confirmation: %v", err)
	}
	if saved.Builtin {
		t.Fatal("custom skill must not be builtin")
	}

	// 3. 删除 skill 是高风险操作：缺少确认文本必须被服务端拦截
	delRes, err := deps.deleteSkill(ctx, &skillDeleteRequest{Slug: slug})
	if err != nil {
		t.Fatalf("deleteSkill propose: %v", err)
	}
	if delRes.Interaction == nil || delRes.Interaction.RiskLevel != domain.OpsRiskLevelHigh {
		t.Fatalf("expected high-risk interaction, got %+v", delRes.Interaction)
	}
	if _, _, err := ResolveInteractionWithDeps(ctx, deps, delRes.Interaction.Id, deps.UserID, "confirm", nil, "wrong", ""); err == nil {
		t.Fatal("high-risk action without matching confirm text must be rejected")
	}
	payload2, resolved2, err := ResolveInteractionWithDeps(ctx, deps, delRes.Interaction.Id, deps.UserID, "confirm", nil, "确认删除", "")
	if err != nil || resolved2.Status != domain.OpsInteractionStatusExecuted {
		t.Fatalf("high-risk confirm failed: payload=%+v err=%v", payload2, err)
	}
	var afterDelete int64
	db.Model(&domain.OpsAgentSkill{}).Where("slug = ?", slug).Count(&afterDelete)
	if afterDelete != 0 {
		t.Fatal("custom skill should be deleted after confirmed high-risk action")
	}

	// 4. 统一提问交互：生成 pending question，回答后状态变 answered 并保存回答
	qRes, err := deps.askUserQuestion(ctx, &askUserQuestionRequest{
		Question: "请选择处理方式", Header: "选择处理方式",
		Options: []domain.OpsInteractionOption{{Label: "发布并确认", Value: "publish_confirm"}, {Label: "仅发布", Value: "publish"}},
	})
	if err != nil {
		t.Fatalf("askUserQuestion: %v", err)
	}
	if qRes.Interaction == nil || qRes.Interaction.Kind != domain.OpsInteractionKindQuestion {
		t.Fatalf("expected question interaction, got %+v", qRes)
	}
	qPayload, qRow, err := ResolveInteractionWithDeps(ctx, deps, qRes.Interaction.Id, deps.UserID, "answer", nil, "", "发布并确认")
	if err != nil || qRow.Status != domain.OpsInteractionStatusAnswered || qPayload.Result != "发布并确认" {
		t.Fatalf("answer question failed: payload=%+v row=%+v err=%v", qPayload, qRow, err)
	}

	// 5. 越权用户不能操作他人交互
	otherDeps := OpsToolDeps{DB: db, UserID: 990002, SessionID: 990002}
	qRes2, _ := deps.askUserQuestion(ctx, &askUserQuestionRequest{Question: "确认？", AllowCustom: true})
	if _, _, err := ResolveInteractionWithDeps(ctx, otherDeps, qRes2.Interaction.Id, otherDeps.UserID, "answer", nil, "", "x"); err == nil {
		t.Fatal("other user must not resolve another user's interaction")
	}
}

func TestAgentInteractionRedactionAndValidation(t *testing.T) {
	out := redactInteractionValues([]domain.OpsInteractionField{{Key: "secret", Type: "secret"}}, map[string]interface{}{"secret": "abc", "x": 1})
	if out["secret"] != "***" || out["x"] != 1 {
		t.Fatalf("redaction failed: %+v", out)
	}
	deps := OpsToolDeps{}
	if _, err := deps.askUserQuestion(context.Background(), &askUserQuestionRequest{Question: "  "}); err == nil {
		t.Fatal("empty question should fail")
	}
}
