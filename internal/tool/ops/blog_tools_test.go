package ops

import (
	"strings"
	"testing"

	"txing-ai/internal/domain"
)

func TestBuildBlogPublishIngestPreview(t *testing.T) {
	byID := map[int64]domain.BlogArticle{
		1: {Id: 1, Title: "草稿一", Slug: "draft-1", Status: domain.BlogStatusDraft, Visibility: domain.BlogVisibilityPublic, AllowIngest: false},
		2: {Id: 2, Title: "已发布二", Slug: "pub-2", Status: domain.BlogStatusPublished, Visibility: domain.BlogVisibilityPublic, AllowIngest: true},
		3: {Id: 3, Title: "已下线三", Slug: "arch-3", Status: domain.BlogStatusArchived, Visibility: domain.BlogVisibilityPublic, AllowIngest: false},
	}

	res := buildBlogPublishIngestPreview([]int64{3, 1, 2}, byID, true)
	if res.Status != "ok" || res.Proposal == nil {
		t.Fatalf("expected ok proposal, got status=%q message=%q", res.Status, res.Message)
	}
	p := res.Proposal
	if p.Type != ProposalTypeBlogPublishIngest {
		t.Fatalf("proposal type = %q, want %q", p.Type, ProposalTypeBlogPublishIngest)
	}
	if !p.Publish || !p.EnableIngest || !p.Ingest || !p.ConfirmDrafts {
		t.Fatalf("proposal flags not set as expected: %+v", p)
	}
	if len(p.ArticleIds) != 3 || p.ArticleIds[0] != 3 || p.ArticleIds[1] != 1 || p.ArticleIds[2] != 2 {
		t.Fatalf("article ids order not preserved: %v", p.ArticleIds)
	}
	if len(p.Articles) != 3 {
		t.Fatalf("articles len = %d, want 3", len(p.Articles))
	}
	if p.Articles[0].Id != 3 || p.Articles[1].Id != 1 || p.Articles[2].Id != 2 {
		t.Fatalf("articles order not preserved: %+v", p.Articles)
	}
	if p.Articles[0].WillPublish != true || p.Articles[0].WillEnableIngest != true {
		t.Fatalf("archived article flags wrong: %+v", p.Articles[0])
	}
	if p.Articles[1].WillPublish != true || p.Articles[1].WillEnableIngest != true {
		t.Fatalf("draft article flags wrong: %+v", p.Articles[1])
	}
	if p.Articles[2].WillPublish != false || p.Articles[2].WillEnableIngest != false {
		t.Fatalf("published article flags wrong: %+v", p.Articles[2])
	}
	if !strings.Contains(p.Summary, "2 篇将发布") || !strings.Contains(p.Summary, "1 篇已发布") {
		t.Fatalf("summary counts unexpected: %s", p.Summary)
	}
	if !strings.Contains(p.Summary, "自动确认") {
		t.Fatalf("confirmDrafts summary missing: %s", p.Summary)
	}
	if p.Name != "blog-publish-ingest:3,1,2" {
		t.Fatalf("proposal name = %q", p.Name)
	}

	resNoConfirm := buildBlogPublishIngestPreview([]int64{1}, byID, false)
	if resNoConfirm.Status != "ok" || resNoConfirm.Proposal.ConfirmDrafts {
		t.Fatalf("confirmDrafts=false should produce false proposal, got %+v", resNoConfirm.Proposal)
	}
	if !strings.Contains(resNoConfirm.Proposal.Summary, "待管理员人工审核") {
		t.Fatalf("summary should mention manual review: %s", resNoConfirm.Proposal.Summary)
	}
}

func TestBuildBlogPublishIngestPreviewRejectsInvalid(t *testing.T) {
	byID := map[int64]domain.BlogArticle{
		1: {Id: 1, Title: "私密文章", Status: domain.BlogStatusDraft, Visibility: domain.BlogVisibilityPrivate},
		2: {Id: 2, Title: "密码文章", Status: domain.BlogStatusDraft, Visibility: domain.BlogVisibilityPassword},
	}
	res := buildBlogPublishIngestPreview([]int64{1, 2}, byID, true)
	if res.Status != "invalid" || res.Proposal != nil {
		t.Fatalf("expected invalid result, got %+v", res)
	}
	if !strings.Contains(res.Message, "公开") || !strings.Contains(res.Message, "私密文章") {
		t.Fatalf("unexpected message: %s", res.Message)
	}

	missing := buildBlogPublishIngestPreview([]int64{1, 999}, byID, false)
	if missing.Status != "invalid" || !strings.Contains(missing.Message, "999") {
		t.Fatalf("missing id should be invalid with id in message: %+v", missing)
	}
}

func TestNormalizeBlogArticleIDs(t *testing.T) {
	ids, err := normalizeBlogArticleIDs([]int64{3, 1, 3, 2})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(ids) != 3 || ids[0] != 3 || ids[1] != 1 || ids[2] != 2 {
		t.Fatalf("dedupe/order failed: %v", ids)
	}
	if _, err := normalizeBlogArticleIDs([]int64{1, 0}); err == nil {
		t.Fatal("zero id should fail")
	}
}

func TestGeneralAgentToolSet(t *testing.T) {
	names := PageToolNames(OpsPageAssistant)
	want := map[string]bool{
		AskUserQuestionToolName:       true,
		SkillListToolName:             true,
		SkillReadToolName:             true,
		SkillSaveToolName:             true,
		SkillDeleteToolName:           true,
		BlogListArticlesToolName:      true,
		BlogGetArticleToolName:        true,
		BlogPublishIngestToolName:     true,
		BlogConfirmDraftsToolName:     true,
		BlogUnpublishArticlesToolName: true,
		WikiStatsToolName:             true,
		WikiListSourcesToolName:       true,
		WikiListPagesToolName:         true,
		WikiGetPageToolName:           true,
		WikiOfflinePageToolName:       true,
		OpsOverviewToolName:           true,
		WebsiteListToolName:           true,
		WebsiteFetchNewToolName:       true,
		WebsiteSaveToolName:           true,
		WebsiteDeleteToolName:         true,
		ModelListNewToolName:          true,
		ModelSaveToolName:             true,
		ModelDeleteToolName:           true,
		ChannelListNewToolName:        true,
		ChannelSaveToolName:           true,
		ChannelDeleteToolName:         true,
		PresetListNewToolName:         true,
		PresetSaveToolName:            true,
		PresetDeleteToolName:          true,
	}
	if len(names) != len(want) {
		t.Fatalf("general agent tool count = %d, want %d (%v)", len(names), len(want), names)
	}
	for _, n := range names {
		if !want[n] {
			t.Fatalf("unexpected general agent tool %q", n)
		}
	}
	tools := ProvideOpsTools(OpsToolDeps{}, OpsPageAssistant)
	if len(tools) != len(names) {
		t.Fatalf("registered tools = %d, names = %d", len(tools), len(names))
	}
	// 统一 Agent 不再按页面隔离工具
	if got := len(ProvideOpsTools(OpsToolDeps{}, OpsPageBlog)); got != len(names) {
		t.Fatalf("blog page tools = %d, want %d", got, len(names))
	}
	// 所有写操作必须已注册服务端执行器
	for _, actionTool := range []string{
		BlogPublishIngestToolName, BlogConfirmDraftsToolName, BlogUnpublishArticlesToolName,
		WikiOfflinePageToolName, WebsiteSaveToolName, WebsiteDeleteToolName,
		ModelSaveToolName, ModelDeleteToolName, ChannelSaveToolName, ChannelDeleteToolName,
		PresetSaveToolName, PresetDeleteToolName, SkillSaveToolName, SkillDeleteToolName,
	} {
		if _, ok := LookupAgentAction(actionTool); !ok {
			t.Fatalf("action executor missing for write tool %q", actionTool)
		}
		if !IsInteractionTool(actionTool) {
			t.Fatalf("write tool %q must trigger suspend interaction", actionTool)
		}
	}
	if !IsInteractionTool(AskUserQuestionToolName) {
		t.Fatal("ask_user_question must trigger suspend interaction")
	}
	if IsInteractionTool(BlogListArticlesToolName) {
		t.Fatal("read-only tool must not trigger suspend interaction")
	}
}

func TestRedactInteractionValues(t *testing.T) {
	fields := []domain.OpsInteractionField{
		{Key: "secret", Type: "secret"},
		{Key: "confirmDrafts", Type: "switch"},
	}
	in := map[string]interface{}{"secret": "sk-super-secret", "confirmDrafts": true}
	out := redactInteractionValues(fields, in)
	if out["secret"] != "***" {
		t.Fatalf("secret not redacted: %v", out)
	}
	if out["confirmDrafts"] != true {
		t.Fatalf("non-secret field changed: %v", out)
	}
	if len(fields) == 0 {
		t.Fatal("sanity")
	}
}
