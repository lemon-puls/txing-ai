package ops

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/cloudwego/eino/components/tool"
	toolutils "github.com/cloudwego/eino/components/tool/utils"
	"gorm.io/gorm"

	"txing-ai/internal/domain"
	blogsvc "txing-ai/internal/service/blog"
	wikisvc "txing-ai/internal/service/wiki"
)

// 通用博客 Agent 工具名
const (
	BlogListArticlesToolName      = "blog_list_articles"
	BlogGetArticleToolName        = "blog_get_article"
	BlogPublishIngestToolName     = "blog_publish_ingest"
	BlogConfirmDraftsToolName     = "blog_confirm_drafts"
	BlogUnpublishArticlesToolName = "blog_unpublish_articles"
)

const actionIngestWaitTimeout = 4 * time.Minute

// blogGetArticleRequest blog_get_article 参数
type blogGetArticleRequest struct {
	Id             int64  `json:"id,omitempty"`
	Slug           string `json:"slug,omitempty"`
	IncludeContent bool   `json:"includeContent,omitempty"`
}

type blogArticleSourceInfo struct {
	SourceId       int64  `json:"sourceId"`
	SourceStatus   string `json:"sourceStatus"`
	SourceError    string `json:"sourceError,omitempty"`
	DraftCount     int64  `json:"draftCount"`
	PublishedPages int64  `json:"publishedPages"`
}

type blogGetArticleResult struct {
	Id             int64                  `json:"id"`
	Slug           string                 `json:"slug"`
	Title          string                 `json:"title"`
	Summary        string                 `json:"summary,omitempty"`
	Status         string                 `json:"status"`
	Visibility     string                 `json:"visibility"`
	AllowIngest    bool                   `json:"allowIngest"`
	Featured       bool                   `json:"featured"`
	WordCount      int                    `json:"wordCount"`
	ReadingMinutes int                    `json:"readingMinutes"`
	PublishedAt    *time.Time             `json:"publishedAt,omitempty"`
	UpdateTime     time.Time              `json:"updateTime"`
	WikiSource     *blogArticleSourceInfo `json:"wikiSource,omitempty"`
	ContentMD      string                 `json:"contentMd,omitempty"`
}

func (d OpsToolDeps) getBlogArticle(ctx context.Context, req *blogGetArticleRequest) (blogGetArticleResult, error) {
	if req.Id <= 0 && strings.TrimSpace(req.Slug) == "" {
		return blogGetArticleResult{}, fmt.Errorf("请提供文章 id 或 slug")
	}
	q := d.DB.WithContext(ctx).Model(&domain.BlogArticle{})
	if req.Id > 0 {
		q = q.Where("id = ?", req.Id)
	} else {
		q = q.Where("slug = ?", strings.TrimSpace(req.Slug))
	}
	var a domain.BlogArticle
	if err := q.First(&a).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return blogGetArticleResult{}, fmt.Errorf("文章不存在")
		}
		return blogGetArticleResult{}, err
	}
	res := blogGetArticleResult{
		Id: a.Id, Slug: a.Slug, Title: a.Title, Summary: a.Summary,
		Status: a.Status, Visibility: a.Visibility, AllowIngest: a.AllowIngest,
		Featured: a.Featured, WordCount: a.WordCount, ReadingMinutes: a.ReadingMinutes,
		PublishedAt: a.PublishedAt, UpdateTime: a.UpdateTime,
	}
	if req.IncludeContent {
		res.ContentMD = a.ContentMD
	}
	if d.DB != nil {
		if kbID, err := wikisvc.ResolveKBID(ctx, d.DB, wikisvc.BlogKBKey()); err == nil {
			var src domain.WikiSource
			if err := d.DB.WithContext(ctx).
				Where("kb_id = ? AND source_type = ? AND source_ref_id = ?", kbID, domain.WikiSourceTypeBlog, a.Id).
				Order("id DESC").First(&src).Error; err == nil {
				info := &blogArticleSourceInfo{
					SourceId: src.Id, SourceStatus: src.Status, SourceError: src.ErrorMsg,
				}
				_ = d.DB.WithContext(ctx).Model(&domain.WikiPage{}).
					Where("kb_id = ? AND status = ? AND JSON_CONTAINS(source_refs, JSON_OBJECT('sourceId', ?))", kbID, domain.WikiPageStatusDraft, src.Id).
					Count(&info.DraftCount).Error
				_ = d.DB.WithContext(ctx).Model(&domain.WikiPage{}).
					Where("kb_id = ? AND status = ? AND JSON_CONTAINS(source_refs, JSON_OBJECT('sourceId', ?))", kbID, domain.WikiPageStatusPublished, src.Id).
					Count(&info.PublishedPages).Error
				res.WikiSource = info
			}
		}
	}
	return res, nil
}

// agentBlogPublishIngestReq blog_publish_ingest 工具参数
type agentBlogPublishIngestReq struct {
	// 目标文章 ID 列表（1-50 篇）
	ArticleIds []int64 `json:"articleIds"`
	// 编译完成后是否自动确认知识页草稿
	ConfirmDrafts bool `json:"confirmDrafts"`
}

// publishBlogIngest 写工具：校验参数并生成统一确认卡片（不执行写操作）
func (d OpsToolDeps) publishBlogIngest(ctx context.Context, req *agentBlogPublishIngestReq) (AgentToolResult, error) {
	ids, err := normalizeBlogArticleIDs(req.ArticleIds)
	if err != nil {
		return AgentToolResult{}, err
	}
	if len(ids) == 0 {
		return AgentToolResult{}, fmt.Errorf("请至少选择 1 篇文章")
	}
	if len(ids) > maxBlogBatchArticles {
		return AgentToolResult{}, fmt.Errorf("单次最多处理 %d 篇文章，当前 %d 篇", maxBlogBatchArticles, len(ids))
	}
	var rows []domain.BlogArticle
	if err := d.DB.WithContext(ctx).
		Select("id, slug, title, status, visibility, allow_ingest, word_count").
		Where("id IN ?", ids).Find(&rows).Error; err != nil {
		return AgentToolResult{}, err
	}
	byID := make(map[int64]domain.BlogArticle, len(rows))
	for i := range rows {
		byID[rows[i].Id] = rows[i]
	}
	preview := buildBlogPublishIngestPreview(ids, byID, req.ConfirmDrafts)
	if preview.Status != "ok" || preview.Proposal == nil {
		return AgentToolResult{Status: "error", Message: preview.Message}, nil
	}
	p := preview.Proposal
	tableRows := make([]map[string]interface{}, 0, len(p.Articles))
	for i := range p.Articles {
		a := &p.Articles[i]
		actions := make([]string, 0, 2)
		if a.WillPublish {
			actions = append(actions, "发布")
		}
		if a.WillEnableIngest {
			actions = append(actions, "开启汇入")
		}
		actions = append(actions, "汇入知识库")
		tableRows = append(tableRows, map[string]interface{}{
			"id": a.Id, "title": a.Title, "status": a.Status,
			"visibility": a.Visibility, "actions": strings.Join(actions, " / "),
		})
	}
	interaction := domain.OpsInteraction{
		Title:       p.Title,
		Description: p.Summary,
		Summary:     p.Summary,
		Sections: []domain.OpsInteractionSection{
			tableSection("目标文章", []domain.OpsInteractionColumn{
				{Key: "id", Label: "ID"}, {Key: "title", Label: "标题"},
				{Key: "status", Label: "当前状态"}, {Key: "actions", Label: "将执行"},
			}, tableRows),
		},
		Fields: []domain.OpsInteractionField{
			{
				Key: "confirmDrafts", Label: "编译完成后自动确认知识页草稿", Type: "switch",
				Default: req.ConfirmDrafts,
				Help:    "开启后会在编译完成时自动确认本次生成的草稿并发布到博客知识库；关闭则等待人工审核。",
			},
		},
		ConfirmLabel: "确认发布并汇入",
	}
	args := map[string]interface{}{
		"articleIds": ids, "confirmDrafts": req.ConfirmDrafts,
	}
	return d.newConfirmationInteraction(ctx, BlogPublishIngestToolName, domain.OpsRiskLevelMedium, args, &interaction)
}

// blogConfirmDraftsReq blog_confirm_drafts 参数
type blogConfirmDraftsReq struct {
	ArticleIds []int64 `json:"articleIds"`
}

func (d OpsToolDeps) confirmBlogDrafts(ctx context.Context, req *blogConfirmDraftsReq) (AgentToolResult, error) {
	ids, err := normalizeBlogArticleIDs(req.ArticleIds)
	if err != nil {
		return AgentToolResult{}, err
	}
	if len(ids) == 0 {
		return AgentToolResult{}, fmt.Errorf("请至少选择 1 篇文章")
	}
	if len(ids) > maxBlogBatchArticles {
		return AgentToolResult{}, fmt.Errorf("单次最多处理 %d 篇文章", maxBlogBatchArticles)
	}
	kbID, err := wikisvc.ResolveKBID(ctx, d.DB, wikisvc.BlogKBKey())
	if err != nil {
		return AgentToolResult{}, err
	}
	rows := make([]map[string]interface{}, 0, len(ids))
	valid := make([]int64, 0, len(ids))
	for _, id := range ids {
		var a domain.BlogArticle
		if err := d.DB.WithContext(ctx).Select("id, title, status").First(&a, id).Error; err != nil {
			return AgentToolResult{}, fmt.Errorf("文章 #%d 不存在", id)
		}
		var src domain.WikiSource
		err := d.DB.WithContext(ctx).
			Where("kb_id = ? AND source_type = ? AND source_ref_id = ?", kbID, domain.WikiSourceTypeBlog, id).
			Order("id DESC").First(&src).Error
		if err != nil || src.Status != domain.WikiSourceStatusIngested {
			status := "未汇入"
			if err == nil {
				status = src.Status
			}
			return AgentToolResult{Status: "error", Message: fmt.Sprintf("文章 #%d《%s》尚未完成知识库编译（状态：%s），无法确认草稿", id, a.Title, status)}, nil
		}
		var draftCount int64
		_ = d.DB.WithContext(ctx).Model(&domain.WikiPage{}).
			Where("kb_id = ? AND status = ? AND JSON_CONTAINS(source_refs, JSON_OBJECT('sourceId', ?))", kbID, domain.WikiPageStatusDraft, src.Id).
			Count(&draftCount).Error
		rows = append(rows, map[string]interface{}{
			"id": id, "title": a.Title, "sourceId": src.Id, "drafts": draftCount,
		})
		valid = append(valid, id)
	}
	interaction := domain.OpsInteraction{
		Title:       fmt.Sprintf("确认知识页草稿（%d 篇文章）", len(valid)),
		Description: "确认后会把以下文章最新来源生成的待审核知识页草稿发布到博客知识库；不影响其他来源的草稿。",
		Sections: []domain.OpsInteractionSection{
			tableSection("待确认文章", []domain.OpsInteractionColumn{
				{Key: "id", Label: "文章ID"}, {Key: "title", Label: "标题"},
				{Key: "sourceId", Label: "来源ID"}, {Key: "drafts", Label: "待审核草稿数"},
			}, rows),
		},
		ConfirmLabel: "确认发布草稿",
	}
	args := map[string]interface{}{"articleIds": valid}
	return d.newConfirmationInteraction(ctx, BlogConfirmDraftsToolName, domain.OpsRiskLevelMedium, args, &interaction)
}

// blogUnpublishArticlesReq blog_unpublish_articles 参数
type blogUnpublishArticlesReq struct {
	ArticleIds []int64 `json:"articleIds"`
}

func (d OpsToolDeps) unpublishBlogArticles(ctx context.Context, req *blogUnpublishArticlesReq) (AgentToolResult, error) {
	ids, err := normalizeBlogArticleIDs(req.ArticleIds)
	if err != nil {
		return AgentToolResult{}, err
	}
	if len(ids) == 0 {
		return AgentToolResult{}, fmt.Errorf("请至少选择 1 篇文章")
	}
	if len(ids) > maxBlogBatchArticles {
		return AgentToolResult{}, fmt.Errorf("单次最多处理 %d 篇文章", maxBlogBatchArticles)
	}
	rows := make([]map[string]interface{}, 0, len(ids))
	for _, id := range ids {
		var a domain.BlogArticle
		if err := d.DB.WithContext(ctx).Select("id, title, status, visibility").First(&a, id).Error; err != nil {
			return AgentToolResult{}, fmt.Errorf("文章 #%d 不存在", id)
		}
		if a.Status == domain.BlogStatusDraft {
			return AgentToolResult{Status: "error", Message: fmt.Sprintf("文章 #%d《%s》是草稿，无需下线", id, a.Title)}, nil
		}
		rows = append(rows, map[string]interface{}{
			"id": id, "title": a.Title, "status": a.Status, "visibility": a.Visibility,
		})
	}
	interaction := domain.OpsInteraction{
		Title:               fmt.Sprintf("下线文章（%d 篇）", len(ids)),
		Description:         "下线后文章从公开页面不可访问，并联动知识页来源撤下；重新发布可恢复因来源撤下自动下线的知识页。",
		ConfirmTextRequired: "确认下线",
		Sections: []domain.OpsInteractionSection{
			alertSection("danger", fmt.Sprintf("高风险操作：将下线 %d 篇已发布文章，请确认无误后执行。", len(ids))),
			tableSection("目标文章", []domain.OpsInteractionColumn{
				{Key: "id", Label: "ID"}, {Key: "title", Label: "标题"},
				{Key: "status", Label: "状态"}, {Key: "visibility", Label: "可见性"},
			}, rows),
		},
		ConfirmLabel: "确认下线",
	}
	args := map[string]interface{}{"articleIds": ids}
	return d.newConfirmationInteraction(ctx, BlogUnpublishArticlesToolName, domain.OpsRiskLevelHigh, args, &interaction)
}

func init() {
	RegisterAgentAction(AgentAction{
		ToolName:  BlogPublishIngestToolName,
		RiskLevel: domain.OpsRiskLevelMedium,
		Execute:   executeBlogPublishIngestAction,
	})
	RegisterAgentAction(AgentAction{
		ToolName:  BlogConfirmDraftsToolName,
		RiskLevel: domain.OpsRiskLevelMedium,
		Execute:   executeBlogConfirmDraftsAction,
	})
	RegisterAgentAction(AgentAction{
		ToolName:  BlogUnpublishArticlesToolName,
		RiskLevel: domain.OpsRiskLevelHigh,
		Execute:   executeBlogUnpublishAction,
	})
}

func triggerIngestIgnoreBenign(wikiSvc *wikisvc.Service, sourceID int64) error {
	if err := wikiSvc.TriggerIngest(sourceID); err != nil {
		msg := err.Error()
		if strings.Contains(msg, "正在编译中") || strings.Contains(msg, "已完成编译") {
			return nil
		}
		return err
	}
	return nil
}

// waitSourcesIngested 等待来源编译完成（ingested/failed），返回失败明细
func waitSourcesIngested(ctx context.Context, db *gorm.DB, sourceIDs []int64, timeout time.Duration) (map[int64]string, error) {
	if len(sourceIDs) == 0 {
		return nil, nil
	}
	waitCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	ticker := time.NewTicker(1500 * time.Millisecond)
	defer ticker.Stop()
	for {
		var rows []domain.WikiSource
		if err := db.WithContext(waitCtx).Where("id IN ?", sourceIDs).Find(&rows).Error; err != nil {
			return nil, err
		}
		allDone := len(rows) == len(sourceIDs)
		failed := map[int64]string{}
		for i := range rows {
			switch rows[i].Status {
			case domain.WikiSourceStatusIngested:
			case domain.WikiSourceStatusFailed:
				errMsg := rows[i].ErrorMsg
				if errMsg == "" {
					errMsg = "编译失败"
				}
				failed[rows[i].Id] = errMsg
			default:
				allDone = false
			}
		}
		if len(failed) > 0 && allDone {
			return failed, nil
		}
		if allDone {
			return nil, nil
		}
		select {
		case <-waitCtx.Done():
			return map[int64]string{}, fmt.Errorf("等待知识库编译超时：%w", waitCtx.Err())
		case <-ticker.C:
		}
	}
}

func executeBlogPublishIngestAction(ctx context.Context, deps OpsToolDeps, args, values map[string]interface{}) (string, error) {
	req, err := decodeAgentArgs[agentBlogPublishIngestReq](args)
	if err != nil {
		return "", err
	}
	ids, err := normalizeBlogArticleIDs(req.ArticleIds)
	if err != nil || len(ids) == 0 {
		return "", fmt.Errorf("参数无效：%v", err)
	}
	if len(ids) > maxBlogBatchArticles {
		return "", fmt.Errorf("单次最多处理 %d 篇文章", maxBlogBatchArticles)
	}
	blogSvc := blogsvc.NewService(deps.DB, deps.COS)
	wikiSvc, err := wikisvc.NewService(deps.DB, deps.COS)
	if err != nil {
		return "", fmt.Errorf("知识库服务初始化失败: %w", err)
	}
	kbID, err := wikisvc.ResolveKBID(ctx, deps.DB, wikisvc.BlogKBKey())
	if err != nil {
		return "", fmt.Errorf("博客知识库不存在: %w", err)
	}

	var (
		published  int
		alreadyPub int
		sourceIDs  []int64
		skippedNum int
		failures   []string
	)
	for _, id := range ids {
		var a domain.BlogArticle
		if err := deps.DB.WithContext(ctx).Select("id, title, status, visibility, allow_ingest").First(&a, id).Error; err != nil {
			failures = append(failures, fmt.Sprintf("#%d 不存在", id))
			continue
		}
		if a.Visibility != domain.BlogVisibilityPublic {
			failures = append(failures, fmt.Sprintf("#%d《%s》不是公开文章", id, a.Title))
			continue
		}
		if err := blogSvc.SetAllowIngest(ctx, id, true); err != nil {
			failures = append(failures, fmt.Sprintf("#%d 开启汇入失败：%v", id, err))
			continue
		}
		if a.Status != domain.BlogStatusPublished {
			if _, err := blogSvc.Publish(ctx, id); err != nil {
				failures = append(failures, fmt.Sprintf("#%d 发布失败：%v", id, err))
				continue
			}
			published++
		} else {
			alreadyPub++
		}
		src, skipped, err := blogSvc.CreateWikiSourceForArticle(ctx, id)
		if err != nil {
			failures = append(failures, fmt.Sprintf("#%d 创建知识库来源失败：%v", id, err))
			continue
		}
		if skipped {
			skippedNum++
		} else if err := triggerIngestIgnoreBenign(wikiSvc, src.Id); err != nil {
			failures = append(failures, fmt.Sprintf("#%d 提交编译失败：%v", id, err))
			continue
		}
		sourceIDs = append(sourceIDs, src.Id)
	}

	if len(sourceIDs) == 0 && len(failures) > 0 {
		return "", fmt.Errorf("执行失败：%s", strings.Join(failures, "；"))
	}
	if req.ConfirmDrafts && len(sourceIDs) > 0 {
		failedSources, err := waitSourcesIngested(ctx, deps.DB, sourceIDs, actionIngestWaitTimeout)
		if err != nil {
			return "", err
		}
		if len(failedSources) > 0 {
			parts := make([]string, 0, len(failedSources))
			for sid, msg := range failedSources {
				parts = append(parts, fmt.Sprintf("source#%d: %s", sid, msg))
			}
			return "", fmt.Errorf("部分文章知识库编译失败：%s", strings.Join(parts, "；"))
		}
	}
	confirmed := 0
	if req.ConfirmDrafts && len(sourceIDs) > 0 {
		scoped := wikiSvc.WithKB(kbID)
		confirmed, err = scoped.ConfirmDraftsBySources(ctx, sourceIDs)
		if err != nil {
			return "", fmt.Errorf("确认知识页草稿失败（已发布和编译已完成）：%w", err)
		}
	}
	var b strings.Builder
	b.WriteString("✅ 执行完成：\n")
	fmt.Fprintf(&b, "- 新发布文章：%d 篇；已发布直接处理：%d 篇\n", published, alreadyPub)
	fmt.Fprintf(&b, "- 提交知识库编译：%d 篇（内容未变化沿用已有来源 %d 篇）\n", len(sourceIDs), skippedNum)
	if req.ConfirmDrafts {
		fmt.Fprintf(&b, "- 已确认并发布知识页草稿：%d 个\n", confirmed)
	} else {
		b.WriteString("- 未自动确认草稿：生成的草稿等待管理员审核\n")
	}
	if len(failures) > 0 {
		b.WriteString("- 未完成项：" + strings.Join(failures, "；") + "\n")
	}
	return strings.TrimSpace(b.String()), nil
}

func executeBlogConfirmDraftsAction(ctx context.Context, deps OpsToolDeps, args, values map[string]interface{}) (string, error) {
	req, err := decodeAgentArgs[blogConfirmDraftsReq](args)
	if err != nil {
		return "", err
	}
	ids, err := normalizeBlogArticleIDs(req.ArticleIds)
	if err != nil || len(ids) == 0 {
		return "", fmt.Errorf("参数无效：%v", err)
	}
	wikiSvc, err := wikisvc.NewService(deps.DB, deps.COS)
	if err != nil {
		return "", fmt.Errorf("知识库服务初始化失败: %w", err)
	}
	kbID, err := wikisvc.ResolveKBID(ctx, deps.DB, wikisvc.BlogKBKey())
	if err != nil {
		return "", err
	}
	var sourceIDs []int64
	for _, id := range ids {
		var src domain.WikiSource
		err := deps.DB.WithContext(ctx).
			Where("kb_id = ? AND source_type = ? AND source_ref_id = ?", kbID, domain.WikiSourceTypeBlog, id).
			Order("id DESC").First(&src).Error
		if err != nil {
			return "", fmt.Errorf("文章 #%d 未找到知识库来源", id)
		}
		if src.Status != domain.WikiSourceStatusIngested {
			return "", fmt.Errorf("文章 #%d 的来源尚未编译完成（当前：%s）", id, src.Status)
		}
		sourceIDs = append(sourceIDs, src.Id)
	}
	confirmed, err := wikiSvc.WithKB(kbID).ConfirmDraftsBySources(ctx, sourceIDs)
	if err != nil {
		return "", fmt.Errorf("确认草稿失败: %w", err)
	}
	return fmt.Sprintf("✅ 已确认并发布 %d 个知识页草稿（涉及 %d 篇文章）。", confirmed, len(ids)), nil
}

func executeBlogUnpublishAction(ctx context.Context, deps OpsToolDeps, args, values map[string]interface{}) (string, error) {
	req, err := decodeAgentArgs[blogUnpublishArticlesReq](args)
	if err != nil {
		return "", err
	}
	ids, err := normalizeBlogArticleIDs(req.ArticleIds)
	if err != nil || len(ids) == 0 {
		return "", fmt.Errorf("参数无效：%v", err)
	}
	blogSvc := blogsvc.NewService(deps.DB, deps.COS)
	done := 0
	for _, id := range ids {
		if _, err := blogSvc.Unpublish(ctx, id); err != nil {
			return "", fmt.Errorf("下线文章 #%d 失败: %w", id, err)
		}
		done++
	}
	return fmt.Sprintf("✅ 已下线 %d 篇文章。", done), nil
}

// blogAgentTools 构建通用博客 Agent 工具集
func blogAgentTools(deps OpsToolDeps) []tool.BaseTool {
	must := func(t tool.BaseTool, err error) tool.BaseTool {
		if err != nil {
			panic(err)
		}
		return t
	}
	list := must(toolutils.InferTool(
		BlogListArticlesToolName,
		"查询博客文章列表（只读）。支持 status: draft/published/archived/unpublished/all、visibility、keyword、sort(id_asc 默认=前N篇/id_desc/updated_desc/created_desc)、limit(<=50)。"+
			"返回真实文章 id/标题/状态/可见性/allowIngest 等；任何发布或汇入操作必须先调用本工具获取真实 ID，严禁臆测。",
		deps.listBlogArticles))
	get := must(toolutils.InferTool(
		BlogGetArticleToolName,
		"获取单篇博客文章详情（只读）：按 id 或 slug 查询，返回状态、可见性、allowIngest、最新知识库来源状态、草稿数、已发布知识页数；includeContent=true 时返回正文。用于核对文章与汇入状态。",
		deps.getBlogArticle))
	publish := must(toolutils.InferTool(
		BlogPublishIngestToolName,
		"发布文章并汇入博客知识库（写操作，会生成统一确认卡片，用户确认前不执行）：传入 articleIds（来自 blog_list_articles 的真实 ID）与 confirmDrafts（true=编译完成后自动确认生成的知识页草稿并发布；false=仅编译等待人工审核）。"+
			"确认后服务端会开启 allow_ingest、发布未发布文章、提交知识库编译；confirmDrafts=true 时等待编译并确认草稿。",
		deps.publishBlogIngest))
	confirmDrafts := must(toolutils.InferTool(
		BlogConfirmDraftsToolName,
		"确认文章汇入生成的知识页草稿（写操作，生成统一确认卡片）：传入 articleIds；只确认这些文章最新来源对应的草稿，不影响知识库内其他草稿。",
		deps.confirmBlogDrafts))
	unpublish := must(toolutils.InferTool(
		BlogUnpublishArticlesToolName,
		"下线已发布文章（高风险写操作，生成需要输入确认文本的统一确认卡片）：传入 articleIds；下线后公开页不可访问并联动知识页来源撤下。仅在用户明确要求下线/撤回文章时使用。",
		deps.unpublishBlogArticles))
	return []tool.BaseTool{list, get, publish, confirmDrafts, unpublish}
}
