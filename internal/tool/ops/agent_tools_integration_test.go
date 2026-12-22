package ops

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"

	"txing-ai/internal/domain"
	wikisvc "txing-ai/internal/service/wiki"
)

func requirePendingInteraction(t *testing.T, res AgentToolResult) *domain.OpsInteraction {
	t.Helper()
	if res.Status != AgentToolPendingStatus || res.Interaction == nil || res.Interaction.Id <= 0 {
		t.Fatalf("expected pending_interaction, got status=%q interaction=%+v", res.Status, res.Interaction)
	}
	return res.Interaction
}

func confirmPending(t *testing.T, deps OpsToolDeps, inter *domain.OpsInteraction, values map[string]interface{}, confirmText string) *domain.OpsInteraction {
	t.Helper()
	payload, row, err := ResolveInteractionWithDeps(context.Background(), deps, inter.Id, deps.UserID, "confirm", values, confirmText, "")
	if err != nil {
		t.Fatalf("confirm interaction %d failed: %v", inter.Id, err)
	}
	if row.Status != domain.OpsInteractionStatusExecuted {
		t.Fatalf("interaction %d status = %s, want executed", inter.Id, row.Status)
	}
	return payload
}

func TestAgentDomainToolsIntegration(t *testing.T) {
	db := openOpsAgentTestDB(t)
	tx := db.Begin()
	if tx.Error != nil {
		t.Fatalf("begin tx: %v", tx.Error)
	}
	defer tx.Rollback()

	ctx := context.Background()
	suffix := time.Now().UnixNano() % 1_000_000
	uniq := fmt.Sprintf("%06d", suffix)
	testUser := &domain.User{
		Username: "agent-test-" + uniq, Password: "test-password-not-used",
		Email: "agent-test-" + uniq + "@example.com", Phone: "", Status: 0, Role: 1,
	}
	if err := tx.Create(testUser).Error; err != nil {
		t.Fatalf("create test user: %v", err)
	}
	deps := OpsToolDeps{DB: tx, UserID: testUser.Id, SessionID: 990101, RunID: 880101}

	// ===== Model save/update/list/delete =====
	modelName := "agent-test-model-" + uniq
	saveModelRes, err := deps.agentSaveModel(ctx, &agentModelSaveReq{
		Name: modelName, Description: "测试模型描述", Tags: []string{"通用"}, Capability: "text",
	})
	if err != nil {
		t.Fatalf("agentSaveModel: %v", err)
	}
	inter := requirePendingInteraction(t, saveModelRes)
	if inter.RiskLevel != domain.OpsRiskLevelMedium {
		t.Fatalf("model save risk = %s", inter.RiskLevel)
	}
	confirmPending(t, deps, inter, nil, "")
	var modelRow domain.Model
	if err := tx.Where("name = ?", modelName).First(&modelRow).Error; err != nil {
		t.Fatalf("model not persisted after confirm: %v", err)
	}
	if modelRow.Capability != "text" || modelRow.Tag != "通用" {
		t.Fatalf("unexpected model row: %+v", modelRow)
	}
	// update to image capability
	updRes, err := deps.agentSaveModel(ctx, &agentModelSaveReq{
		Id: modelRow.Id, Name: modelName, Description: "更新后的描述", Tags: []string{"通用"},
		Capability: "image", Multimodal: true,
	})
	if err != nil {
		t.Fatalf("agentSaveModel update: %v", err)
	}
	confirmPending(t, deps, requirePendingInteraction(t, updRes), nil, "")
	if err := tx.First(&modelRow, modelRow.Id).Error; err != nil || modelRow.Capability != "image" || !modelRow.Multimodal {
		t.Fatalf("model update failed: %+v err=%v", modelRow, err)
	}
	listModels, err := deps.listModels(ctx, &modelListRequest{Keyword: modelName, Limit: 5})
	if err != nil || len(listModels.Models) == 0 {
		t.Fatalf("listModels failed: %+v err=%v", listModels, err)
	}
	// invalid model name -> tool error result (no interaction)
	badModel, err := deps.agentSaveModel(ctx, &agentModelSaveReq{Name: "x"})
	if err != nil || badModel.Status != "error" {
		t.Fatalf("invalid model should return error result, got %+v err=%v", badModel, err)
	}
	// high-risk delete
	delModelRes, err := deps.agentDeleteModel(ctx, &agentModelDeleteReq{Id: modelRow.Id})
	if err != nil {
		t.Fatalf("agentDeleteModel propose: %v", err)
	}
	delInter := requirePendingInteraction(t, delModelRes)
	if delInter.RiskLevel != domain.OpsRiskLevelHigh || delInter.ConfirmTextRequired == "" {
		t.Fatalf("model delete must be high risk: %+v", delInter)
	}
	if _, _, err := ResolveInteractionWithDeps(ctx, deps, delInter.Id, deps.UserID, "confirm", nil, "wrong", ""); err == nil {
		t.Fatal("model delete without confirm text should fail")
	}
	confirmPending(t, deps, delInter, nil, delInter.ConfirmTextRequired)
	if err := tx.First(&domain.Model{}, modelRow.Id).Error; err == nil {
		t.Fatal("model should be deleted")
	}

	// ===== Website save/update/list/delete =====
	websiteURL := "https://agent-test-" + uniq + ".example.com/"
	webSave, err := deps.agentSaveWebsite(ctx, &agentWebsiteSaveReq{
		Name: "测试站点" + uniq, Description: "测试描述", Url: websiteURL, Tags: []string{"开发工具"},
	})
	if err != nil {
		t.Fatalf("agentSaveWebsite: %v", err)
	}
	confirmPending(t, deps, requirePendingInteraction(t, webSave), nil, "")
	var webRow domain.Website
	if err := tx.Where("url LIKE ?", "%agent-test-"+uniq+"%").First(&webRow).Error; err != nil {
		t.Fatalf("website not persisted: %v", err)
	}
	if strings.HasSuffix(webRow.Url, "/") {
		t.Fatalf("website url should be normalized without trailing slash: %s", webRow.Url)
	}
	webList, err := deps.agentListWebsites(ctx, &agentWebsiteListReq{Keyword: "测试站点" + uniq, Limit: 5})
	if err != nil || len(webList.Websites) != 1 {
		t.Fatalf("list websites failed: %+v err=%v", webList, err)
	}
	webUpd, err := deps.agentSaveWebsite(ctx, &agentWebsiteSaveReq{
		Id: webRow.Id, Description: "新的描述", Tags: []string{"AI"},
	})
	if err != nil {
		t.Fatalf("agentSaveWebsite update: %v", err)
	}
	confirmPending(t, deps, requirePendingInteraction(t, webUpd), nil, "")
	if err := tx.First(&webRow, webRow.Id).Error; err != nil || webRow.Description != "新的描述" || webRow.Tags != "AI" {
		t.Fatalf("website update failed: %+v err=%v", webRow, err)
	}
	// duplicate URL on create should return error result
	dupWeb, err := deps.agentSaveWebsite(ctx, &agentWebsiteSaveReq{
		Name: "重复站点" + uniq, Description: "重复", Url: webRow.Url, Tags: []string{"开发工具"},
	})
	if err != nil || dupWeb.Status != "error" {
		t.Fatalf("duplicate website should error: %+v err=%v", dupWeb, err)
	}
	webDel, err := deps.agentDeleteWebsite(ctx, &agentWebsiteDeleteReq{Id: webRow.Id})
	if err != nil {
		t.Fatalf("agentDeleteWebsite propose: %v", err)
	}
	webDelInter := requirePendingInteraction(t, webDel)
	confirmPending(t, deps, webDelInter, nil, webDelInter.ConfirmTextRequired)
	if err := tx.First(&domain.Website{}, webRow.Id).Error; err == nil {
		t.Fatal("website should be deleted")
	}
	// missing website delete returns error result
	if res, err := deps.agentDeleteWebsite(ctx, &agentWebsiteDeleteReq{Id: 999999999}); err != nil || res.Status != "error" {
		t.Fatalf("missing website delete should return error result: %+v err=%v", res, err)
	}

	// ===== Preset save/list/delete =====
	presetName := "测试助手" + uniq
	presetRes, err := deps.agentSavePreset(ctx, &agentPresetSaveReq{
		Name: presetName, Description: "测试助手描述", Context: "你是测试助手", Tags: []string{"tools"},
	})
	if err != nil {
		t.Fatalf("agentSavePreset: %v", err)
	}
	confirmPending(t, deps, requirePendingInteraction(t, presetRes), nil, "")
	var presetRow domain.Preset
	if err := tx.Where("name = ?", presetName).First(&presetRow).Error; err != nil {
		t.Fatalf("preset not persisted: %v", err)
	}
	if list, err := deps.listPresets(ctx, &presetListRequest{Keyword: presetName}); err != nil || len(list.Presets) == 0 {
		t.Fatalf("listPresets failed: %+v err=%v", list, err)
	}
	badPreset, err := deps.agentSavePreset(ctx, &agentPresetSaveReq{Name: "bad" + uniq, Context: "ctx", Tags: []string{"invalid-tag"}})
	if err != nil || badPreset.Status != "error" {
		t.Fatalf("invalid preset should return error result: %+v err=%v", badPreset, err)
	}
	presetUpd, err := deps.agentSavePreset(ctx, &agentPresetSaveReq{
		Id: presetRow.Id, Name: presetName, Description: "更新描述", Context: "更新后的提示词", Tags: []string{"coding"},
	})
	if err != nil {
		t.Fatalf("agentSavePreset update: %v", err)
	}
	confirmPending(t, deps, requirePendingInteraction(t, presetUpd), nil, "")
	if err := tx.First(&presetRow, presetRow.Id).Error; err != nil || presetRow.Context != "更新后的提示词" {
		t.Fatalf("preset update failed: %+v err=%v", presetRow, err)
	}
	presetDel, err := deps.agentDeletePreset(ctx, &agentPresetDeleteReq{Id: presetRow.Id})
	if err != nil {
		t.Fatalf("agentDeletePreset propose: %v", err)
	}
	presetDelInter := requirePendingInteraction(t, presetDel)
	confirmPending(t, deps, presetDelInter, nil, presetDelInter.ConfirmTextRequired)
	if err := tx.First(&domain.Preset{}, presetRow.Id).Error; err == nil {
		t.Fatal("preset should be deleted")
	}

	// ===== Channel save (secret in card) / update keep secret / list / delete =====
	// create a temp model for channel validation
	chModelName := "agent-test-chmodel-" + uniq
	chModelSave, err := deps.agentSaveModel(ctx, &agentModelSaveReq{Name: chModelName, Description: "渠道测试模型"})
	if err != nil {
		t.Fatalf("create channel model: %v", err)
	}
	confirmPending(t, deps, requirePendingInteraction(t, chModelSave), nil, "")
	channelName := "测试渠道" + uniq
	chRes, err := deps.agentSaveChannel(ctx, &agentChannelSaveReq{
		Name: channelName, ChannelType: "OpenAI", Endpoint: "https://example.com/v1",
		Priority: 10, Weight: 5, Retry: 2, Models: []string{chModelName}, Status: true,
	})
	if err != nil {
		t.Fatalf("agentSaveChannel: %v", err)
	}
	chInter := requirePendingInteraction(t, chRes)
	if len(chInter.Fields) == 0 || chInter.Fields[0].Type != "secret" {
		t.Fatalf("channel interaction should contain secret field: %+v", chInter.Fields)
	}
	secretVal := "sk-test-secret-value-should-redact"
	confirmPending(t, deps, chInter, map[string]interface{}{"secret": secretVal}, "")
	var chRow domain.Channel
	if err := tx.Where("name = ?", channelName).First(&chRow).Error; err != nil {
		t.Fatalf("channel not persisted: %v", err)
	}
	if chRow.Secret != secretVal {
		t.Fatal("channel secret not saved")
	}
	var chInteractionRow domain.OpsAgentInteraction
	if err := tx.First(&chInteractionRow, chInter.Id).Error; err != nil {
		t.Fatalf("load channel interaction: %v", err)
	}
	if strings.Contains(chInteractionRow.Response, secretVal) {
		t.Fatalf("secret leaked into stored interaction response: %s", chInteractionRow.Response)
	}
	if strings.Contains(chInteractionRow.Payload, secretVal) {
		t.Fatal("secret leaked into interaction payload")
	}
	// list channels should redact secret
	chList, err := deps.listChannels(ctx, &channelListRequest{Keyword: channelName})
	if err != nil || len(chList.Channels) != 1 {
		t.Fatalf("listChannels failed: %+v err=%v", chList, err)
	}
	if chList.Channels[0].SecretConfigured != true || chList.Channels[0].SecretKeyCount != 1 {
		t.Fatalf("channel list secret status wrong: %+v", chList.Channels[0])
	}
	// update without filling secret should keep existing secret
	chUpd, err := deps.agentSaveChannel(ctx, &agentChannelSaveReq{
		Id: chRow.Id, Name: channelName, ChannelType: "OpenAI", Endpoint: "https://example.com/v2",
		Priority: 20, Weight: 6, Retry: 3, Models: []string{chModelName}, Status: true,
	})
	if err != nil {
		t.Fatalf("agentSaveChannel update: %v", err)
	}
	confirmPending(t, deps, requirePendingInteraction(t, chUpd), map[string]interface{}{"secret": ""}, "")
	if err := tx.First(&chRow, chRow.Id).Error; err != nil || chRow.Secret != secretVal || chRow.Priority != 20 {
		t.Fatalf("channel update should keep secret and update priority: %+v err=%v", chRow, err)
	}
	chDel, err := deps.agentDeleteChannel(ctx, &agentChannelDeleteReq{Id: chRow.Id})
	if err != nil {
		t.Fatalf("agentDeleteChannel propose: %v", err)
	}
	chDelInter := requirePendingInteraction(t, chDel)
	confirmPending(t, deps, chDelInter, nil, chDelInter.ConfirmTextRequired)
	if err := tx.First(&domain.Channel{}, chRow.Id).Error; err == nil {
		t.Fatal("channel should be deleted")
	}

	// ===== overview =====
	overview, err := deps.agentOpsOverview(ctx)
	if err != nil {
		t.Fatalf("agentOpsOverview: %v", err)
	}
	if overview.BlogArticlesTotal < 0 || overview.Models < 0 {
		t.Fatalf("unexpected overview: %+v", overview)
	}
}

func TestAgentBlogWikiSkillsIntegration(t *testing.T) {
	db := openOpsAgentTestDB(t)
	if err := SeedBuiltinSkills(db); err != nil {
		t.Fatalf("SeedBuiltinSkills: %v", err)
	}
	tx := db.Begin()
	if tx.Error != nil {
		t.Fatalf("begin tx: %v", tx.Error)
	}
	defer tx.Rollback()

	ctx := context.Background()
	deps := OpsToolDeps{DB: tx, UserID: 990102, SessionID: 990102, RunID: 880102}
	uniq := fmt.Sprintf("%06d", time.Now().UnixNano()%1_000_000)
	slug := "agent-test-blog-" + uniq
	title := "Agent 测试文章 " + uniq

	draft := &domain.BlogArticle{
		Slug: slug, Title: title, Summary: "摘要", ContentMD: "# 测试\n\n" + uniq,
		Status: domain.BlogStatusDraft, Visibility: domain.BlogVisibilityPublic,
	}
	if err := tx.Create(draft).Error; err != nil {
		t.Fatalf("create fixture article: %v", err)
	}
	privateDraft := &domain.BlogArticle{
		Slug: slug + "-private", Title: "私密测试 " + uniq, ContentMD: "secret",
		Status: domain.BlogStatusDraft, Visibility: domain.BlogVisibilityPrivate,
	}
	if err := tx.Create(privateDraft).Error; err != nil {
		t.Fatalf("create private article: %v", err)
	}
	published := &domain.BlogArticle{
		Slug: slug + "-pub", Title: "已发布测试 " + uniq, ContentMD: "# pub",
		Status: domain.BlogStatusPublished, Visibility: domain.BlogVisibilityPublic,
		PublishedAt: &[]time.Time{time.Now()}[0],
	}
	if err := tx.Create(published).Error; err != nil {
		t.Fatalf("create published article: %v", err)
	}

	// ===== blog read tools =====
	listRes, err := deps.listBlogArticles(ctx, &blogArticleListRequest{
		Keyword: uniq, Status: "unpublished", Sort: "id_asc", Limit: 10,
	})
	if err != nil || listRes.Total < 2 {
		t.Fatalf("listBlogArticles failed: %+v err=%v", listRes, err)
	}
	if _, err := deps.listBlogArticles(ctx, &blogArticleListRequest{Status: "bad-status"}); err == nil {
		t.Fatal("invalid status should fail")
	}
	if _, err := deps.listBlogArticles(ctx, &blogArticleListRequest{Sort: "bad-sort"}); err == nil {
		t.Fatal("invalid sort should fail")
	}
	got, err := deps.getBlogArticle(ctx, &blogGetArticleRequest{Id: draft.Id, IncludeContent: true})
	if err != nil || !strings.Contains(got.ContentMD, uniq) || got.Status != domain.BlogStatusDraft {
		t.Fatalf("getBlogArticle failed: %+v err=%v", got, err)
	}
	if got2, err := deps.getBlogArticle(ctx, &blogGetArticleRequest{Slug: slug}); err != nil || got2.Id != draft.Id {
		t.Fatalf("getBlogArticle by slug failed: %+v err=%v", got2, err)
	}
	if _, err := deps.getBlogArticle(ctx, &blogGetArticleRequest{}); err == nil {
		t.Fatal("empty getBlogArticle should fail")
	}
	if _, err := deps.getBlogArticle(ctx, &blogGetArticleRequest{Id: 999999999}); err == nil {
		t.Fatal("missing getBlogArticle should fail")
	}

	// ===== blog write tool proposals/validation =====
	pubRes, err := deps.publishBlogIngest(ctx, &agentBlogPublishIngestReq{ArticleIds: []int64{draft.Id}, ConfirmDrafts: true})
	if err != nil {
		t.Fatalf("publishBlogIngest propose: %v", err)
	}
	pubInter := requirePendingInteraction(t, pubRes)
	if len(pubInter.Sections) == 0 || len(pubInter.Fields) == 0 {
		t.Fatalf("publish interaction missing sections/fields: %+v", pubInter)
	}
	// 非公开文章应被拒绝
	privRes, err := deps.publishBlogIngest(ctx, &agentBlogPublishIngestReq{ArticleIds: []int64{privateDraft.Id}})
	if err != nil || privRes.Status != "error" {
		t.Fatalf("private article publish should be error result: %+v err=%v", privRes, err)
	}
	if _, err := deps.publishBlogIngest(ctx, &agentBlogPublishIngestReq{}); err == nil {
		t.Fatal("empty articleIds should fail")
	}
	// confirm drafts without source -> error result
	cdRes, err := deps.confirmBlogDrafts(ctx, &blogConfirmDraftsReq{ArticleIds: []int64{draft.Id}})
	if err != nil || cdRes.Status != "error" {
		t.Fatalf("confirmBlogDrafts without source should be error: %+v err=%v", cdRes, err)
	}
	// unpublish high-risk flow
	unpRes, err := deps.unpublishBlogArticles(ctx, &blogUnpublishArticlesReq{ArticleIds: []int64{published.Id}})
	if err != nil {
		t.Fatalf("unpublishBlogArticles propose: %v", err)
	}
	unpInter := requirePendingInteraction(t, unpRes)
	if unpInter.RiskLevel != domain.OpsRiskLevelHigh {
		t.Fatalf("unpublish must be high risk: %+v", unpInter.RiskLevel)
	}
	confirmPending(t, deps, unpInter, nil, unpInter.ConfirmTextRequired)
	var afterUnpub domain.BlogArticle
	if err := tx.First(&afterUnpub, published.Id).Error; err != nil || afterUnpub.Status != domain.BlogStatusArchived {
		t.Fatalf("article not archived: %+v err=%v", afterUnpub, err)
	}
	// draft article cannot be unpublished
	if res, err := deps.unpublishBlogArticles(ctx, &blogUnpublishArticlesReq{ArticleIds: []int64{draft.Id}}); err != nil || res.Status != "error" {
		t.Fatalf("draft unpublish should be error result: %+v err=%v", res, err)
	}

	// ===== wiki read/write tools with fixtures =====
	kbID, err := resolveKBIDForTest(tx)
	if err != nil {
		t.Fatalf("resolve blog kb: %v", err)
	}
	src := &domain.WikiSource{
		KBID: kbID, Title: "测试来源 " + uniq, SourceType: domain.WikiSourceTypeMD,
		Status: domain.WikiSourceStatusIngested, ContentHash: "hash-" + uniq,
	}
	if err := tx.Create(src).Error; err != nil {
		t.Fatalf("create wiki source: %v", err)
	}
	page := &domain.WikiPage{
		KBID: kbID, Slug: "agent-test-page-" + uniq, Title: "测试知识页 " + uniq,
		PageType: "concept", Summary: "摘要", Content: "# 内容 " + uniq,
		Status: domain.WikiPageStatusPublished, Version: 1,
		SourceRefs: []domain.WikiSourceRef{{SourceId: src.Id}},
	}
	if err := tx.Create(page).Error; err != nil {
		t.Fatalf("create wiki page: %v", err)
	}
	stats, err := deps.agentWikiStats(ctx, &wikiStatsReq{KBKey: "blog"})
	if err != nil || len(stats.KnowledgeBases) == 0 || stats.TotalSources == 0 || stats.TotalPages == 0 {
		t.Fatalf("agentWikiStats failed: %+v err=%v", stats, err)
	}
	srcList, err := deps.agentWikiListSources(ctx, &wikiListSourcesReq{KBKey: "blog", Status: "ingested", PageSize: 100})
	if err != nil || srcList.Total == 0 {
		t.Fatalf("agentWikiListSources failed: %+v err=%v", srcList, err)
	}
	pageList, err := deps.agentWikiListPages(ctx, &wikiListPagesReq{KBKey: "blog", Keyword: uniq})
	if err != nil || len(pageList.Pages) == 0 {
		t.Fatalf("agentWikiListPages failed: %+v err=%v", pageList, err)
	}
	pg, err := deps.agentWikiGetPage(ctx, &wikiGetPageReq{KBKey: "blog", Slug: page.Slug})
	if err != nil || pg.Id != page.Id || !strings.Contains(pg.Content, uniq) {
		t.Fatalf("agentWikiGetPage failed: %+v err=%v", pg, err)
	}
	if _, err := deps.agentWikiGetPage(ctx, &wikiGetPageReq{KBKey: "blog"}); err == nil {
		t.Fatal("empty wiki get page should fail")
	}
	if _, err := deps.agentWikiGetPage(ctx, &wikiGetPageReq{KBKey: "missing-kb", Id: page.Id}); err == nil {
		t.Fatal("missing kb should fail")
	}
	// offline high-risk interaction + execution
	offRes, err := deps.agentWikiOfflinePage(ctx, &wikiOfflinePageReq{KBKey: "blog", Id: page.Id})
	if err != nil {
		t.Fatalf("agentWikiOfflinePage propose: %v", err)
	}
	offInter := requirePendingInteraction(t, offRes)
	if offInter.RiskLevel != domain.OpsRiskLevelHigh {
		t.Fatalf("wiki offline must be high risk")
	}
	confirmPending(t, deps, offInter, nil, offInter.ConfirmTextRequired)
	var afterOffline domain.WikiPage
	if err := tx.First(&afterOffline, page.Id).Error; err != nil || afterOffline.Status != domain.WikiPageStatusArchived {
		t.Fatalf("wiki page not archived: %+v err=%v", afterOffline, err)
	}

	// ===== skill tools =====
	skillList, err := deps.listSkills(ctx, &skillListRequest{Keyword: "blog-publish"})
	if err != nil || skillList.Total == 0 {
		t.Fatalf("listSkills failed: %+v err=%v", skillList, err)
	}
	readRes, err := deps.readSkill(ctx, &skillReadRequest{Slug: "blog-publish-ingest"})
	if err != nil || !strings.Contains(readRes.Instructions, "blog_list_articles") {
		t.Fatalf("readSkill failed: %+v err=%v", readRes, err)
	}
	if _, err := deps.readSkill(ctx, &skillReadRequest{}); err == nil {
		t.Fatal("readSkill without slug/id should fail")
	}
	if catalog := SkillCatalogForPrompt(ctx, tx, 20); !strings.Contains(catalog, "blog-publish-ingest") {
		t.Fatalf("skill catalog missing builtin: %s", catalog)
	}
	// save custom skill via confirmation
	customSlug := "agent-test-skill-" + uniq
	skRes, err := deps.saveSkill(ctx, &skillSaveRequest{
		Slug: customSlug, Name: "测试技能" + uniq, Description: "测试",
		Instructions: "步骤一\n步骤二", Triggers: "测试", Tools: "ops_overview",
	})
	if err != nil {
		t.Fatalf("saveSkill propose: %v", err)
	}
	confirmPending(t, deps, requirePendingInteraction(t, skRes), nil, "")
	var skillRow domain.OpsAgentSkill
	if err := tx.Where("slug = ?", customSlug).First(&skillRow).Error; err != nil {
		t.Fatalf("custom skill not persisted: %v", err)
	}
	if skillRow.CreatedBy != deps.UserID || skillRow.SourceSessionId != deps.SessionID {
		t.Fatalf("skill attribution wrong: %+v", skillRow)
	}
	// update custom skill + invalid slug
	updSkill, err := deps.saveSkill(ctx, &skillSaveRequest{
		Id: skillRow.Id, Slug: customSlug, Name: "更新技能" + uniq, Instructions: "新步骤",
	})
	if err != nil {
		t.Fatalf("update skill propose: %v", err)
	}
	confirmPending(t, deps, requirePendingInteraction(t, updSkill), nil, "")
	if err := tx.First(&skillRow, skillRow.Id).Error; err != nil || skillRow.Version != 2 {
		t.Fatalf("skill update version wrong: %+v err=%v", skillRow, err)
	}
	if _, err := deps.saveSkill(ctx, &skillSaveRequest{Name: "x", Instructions: "y", Slug: "BAD SLUG"}); err == nil {
		t.Fatal("invalid slug should fail")
	}
	// deliver high risk delete
	delSkill, err := deps.deleteSkill(ctx, &skillDeleteRequest{Slug: customSlug})
	if err != nil {
		t.Fatalf("deleteSkill propose: %v", err)
	}
	delSkillInter := requirePendingInteraction(t, delSkill)
	confirmPending(t, deps, delSkillInter, nil, delSkillInter.ConfirmTextRequired)
	if err := tx.First(&domain.OpsAgentSkill{}, skillRow.Id).Error; err == nil {
		t.Fatal("custom skill should be deleted")
	}
	// overview via agentOpsOverview already covered; WikiStats unknown kb empty
	emptyStats, err := deps.agentWikiStats(ctx, &wikiStatsReq{KBKey: "not-exist-kb"})
	if err != nil || len(emptyStats.KnowledgeBases) != 0 {
		t.Fatalf("unknown kb stats should be empty: %+v err=%v", emptyStats, err)
	}
}

func resolveKBIDForTest(db *gorm.DB) (int64, error) {
	var kb domain.WikiKB
	if err := db.Where("kb_key = ?", "blog").First(&kb).Error; err != nil {
		return 0, err
	}
	return kb.Id, nil
}

func TestAgentBlogActionEdgeCases(t *testing.T) {
	db := openOpsAgentTestDB(t)
	if err := SeedBuiltinSkills(db); err != nil {
		t.Fatalf("SeedBuiltinSkills: %v", err)
	}
	tx := db.Begin()
	if tx.Error != nil {
		t.Fatalf("begin tx: %v", tx.Error)
	}
	defer tx.Rollback()

	ctx := context.Background()
	deps := OpsToolDeps{DB: tx, UserID: 990103, SessionID: 990103, RunID: 880103}
	uniq := fmt.Sprintf("%06d", time.Now().UnixNano()%1_000_000)
	draft := &domain.BlogArticle{
		Slug: "agent-edge-draft-" + uniq, Title: "边界草稿 " + uniq, ContentMD: "# draft",
		Status: domain.BlogStatusDraft, Visibility: domain.BlogVisibilityPublic,
	}
	if err := tx.Create(draft).Error; err != nil {
		t.Fatalf("create draft: %v", err)
	}
	privateDraft := &domain.BlogArticle{
		Slug: "agent-edge-private-" + uniq, Title: "边界私密 " + uniq, ContentMD: "# private",
		Status: domain.BlogStatusDraft, Visibility: domain.BlogVisibilityPrivate,
	}
	if err := tx.Create(privateDraft).Error; err != nil {
		t.Fatalf("create private draft: %v", err)
	}

	// previewBlogPublishIngest 直接调用
	prev, err := deps.previewBlogPublishIngest(ctx, &blogPublishIngestPreviewRequest{ArticleIds: []int64{draft.Id}, ConfirmDrafts: true})
	if err != nil || prev.Status != "ok" || prev.Proposal == nil {
		t.Fatalf("preview valid article failed: %+v err=%v", prev, err)
	}
	prevBad, err := deps.previewBlogPublishIngest(ctx, &blogPublishIngestPreviewRequest{ArticleIds: []int64{privateDraft.Id}})
	if err != nil || prevBad.Status != "invalid" {
		t.Fatalf("preview private article should invalid: %+v err=%v", prevBad, err)
	}

	// executeBlogPublishIngestAction 失败路径（非公开文章，不触发真实 LLM ingest）
	_, execErr := executeBlogPublishIngestAction(ctx, deps, map[string]interface{}{
		"articleIds": []interface{}{float64(privateDraft.Id)}, "confirmDrafts": false,
	}, nil)
	if execErr == nil {
		t.Fatal("publish action on private article should fail")
	}

	// waitSourcesIngested / triggerIngestIgnoreBenign 分支
	kbID, err := resolveKBIDForTest(tx)
	if err != nil {
		t.Fatalf("resolve kb: %v", err)
	}
	ingestedSrc := &domain.WikiSource{KBID: kbID, Title: "ing-" + uniq, SourceType: domain.WikiSourceTypeMD, Status: domain.WikiSourceStatusIngested}
	failedSrc := &domain.WikiSource{KBID: kbID, Title: "fail-" + uniq, SourceType: domain.WikiSourceTypeMD, Status: domain.WikiSourceStatusFailed, ErrorMsg: "编译炸了"}
	ingestingSrc := &domain.WikiSource{KBID: kbID, Title: "ingesting-" + uniq, SourceType: domain.WikiSourceTypeMD, Status: domain.WikiSourceStatusIngesting}
	pendingSrc := &domain.WikiSource{KBID: kbID, Title: "pending-" + uniq, SourceType: domain.WikiSourceTypeMD, Status: domain.WikiSourceStatusPending}
	for _, src := range []*domain.WikiSource{ingestedSrc, failedSrc, ingestingSrc, pendingSrc} {
		if err := tx.Create(src).Error; err != nil {
			t.Fatalf("create source: %v", err)
		}
	}
	if failedMap, err := waitSourcesIngested(ctx, tx, []int64{ingestedSrc.Id}, time.Second); err != nil || len(failedMap) != 0 {
		t.Fatalf("wait ingested failed: map=%v err=%v", failedMap, err)
	}
	if failedMap, err := waitSourcesIngested(ctx, tx, []int64{ingestedSrc.Id, failedSrc.Id}, time.Second); err != nil || failedMap[failedSrc.Id] == "" {
		t.Fatalf("wait failed source wrong: map=%v err=%v", failedMap, err)
	}
	shortCtx, cancel := context.WithTimeout(ctx, 150*time.Millisecond)
	defer cancel()
	if _, err := waitSourcesIngested(shortCtx, tx, []int64{pendingSrc.Id}, 5*time.Second); err == nil {
		t.Fatal("wait pending source should timeout")
	}
	wikiSvc, err := wikisvc.NewService(tx, deps.COS)
	if err != nil {
		t.Fatalf("wiki.NewService: %v", err)
	}
	if err := triggerIngestIgnoreBenign(wikiSvc, ingestingSrc.Id); err != nil {
		t.Fatalf("ingesting benign error should be ignored: %v", err)
	}
	if err := triggerIngestIgnoreBenign(wikiSvc, ingestedSrc.Id); err != nil {
		t.Fatalf("ingested benign error should be ignored: %v", err)
	}
	if err := triggerIngestIgnoreBenign(wikiSvc, 999999999); err == nil {
		t.Fatal("missing source trigger should return error")
	}

	// confirmBlogDrafts 成功路径：来源 ingested + 草稿页 -> 确认后发布
	blogSrc := &domain.WikiSource{
		KBID: kbID, Title: "博客来源 " + uniq, SourceType: domain.WikiSourceTypeBlog,
		SourceRefId: draft.Id, Status: domain.WikiSourceStatusIngested, ContentHash: "hash-" + uniq,
	}
	if err := tx.Create(blogSrc).Error; err != nil {
		t.Fatalf("create blog source: %v", err)
	}
	draftPage := &domain.WikiPage{
		KBID: kbID, Slug: "agent-edge-draft-page-" + uniq, Title: "草稿页 " + uniq,
		PageType: "concept", Summary: "s", Content: "# content", Status: domain.WikiPageStatusDraft,
		Version: 1, SourceRefs: []domain.WikiSourceRef{{SourceId: blogSrc.Id}},
	}
	if err := tx.Create(draftPage).Error; err != nil {
		t.Fatalf("create draft page: %v", err)
	}
	cdRes, err := deps.confirmBlogDrafts(ctx, &blogConfirmDraftsReq{ArticleIds: []int64{draft.Id}})
	if err != nil {
		t.Fatalf("confirmBlogDrafts propose: %v", err)
	}
	confirmPending(t, deps, requirePendingInteraction(t, cdRes), nil, "")
	var afterPage domain.WikiPage
	if err := tx.First(&afterPage, draftPage.Id).Error; err != nil || afterPage.Status != domain.WikiPageStatusPublished {
		t.Fatalf("draft page not published after confirm: %+v err=%v", afterPage, err)
	}
	// confirmDrafts 参数非法/数量超限/状态已编译但无草稿场景
	if _, err := deps.confirmBlogDrafts(ctx, &blogConfirmDraftsReq{}); err == nil {
		t.Fatal("empty confirmBlogDrafts should fail")
	}
	if _, err := deps.confirmBlogDrafts(ctx, &blogConfirmDraftsReq{ArticleIds: []int64{999999999}}); err == nil {
		t.Fatal("missing article confirmBlogDrafts should fail")
	}
}
