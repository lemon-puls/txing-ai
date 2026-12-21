package ops

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"txing-ai/internal/domain"
)

// maxBlogBatchArticles 运营助手单次批量处理文章上限，避免一次提案过大
const maxBlogBatchArticles = 50

// blogArticleListRequest blog_article_list_tool 请求参数
type blogArticleListRequest struct {
	// 关键词：模糊匹配标题或 slug，可为空
	Keyword string `json:"keyword,omitempty"`
	// 发布状态筛选：unpublished（未发布，默认推荐）/ draft / published / archived / all
	Status string `json:"status,omitempty"`
	// 可见性筛选：public / private / password / all，可为空
	Visibility string `json:"visibility,omitempty"`
	// 排序：id_asc（默认，即“前 N 篇”）/ id_desc / updated_desc / created_desc
	Sort string `json:"sort,omitempty"`
	// 返回条数上限，缺省 20，最大 50
	Limit int `json:"limit,omitempty"`
}

// blogArticleItem 供 LLM 决策的文章列表条目（不返回正文，控制上下文体积）
type blogArticleItem struct {
	Id             int64      `json:"id"`
	Slug           string     `json:"slug"`
	Title          string     `json:"title"`
	Status         string     `json:"status"`
	Visibility     string     `json:"visibility"`
	AllowIngest    bool       `json:"allowIngest"`
	Featured       bool       `json:"featured"`
	AiGenerated    bool       `json:"aiGenerated"`
	WordCount      int        `json:"wordCount"`
	ReadingMinutes int        `json:"readingMinutes"`
	Views          int64      `json:"views"`
	PublishedAt    *time.Time `json:"publishedAt,omitempty"`
	CreateTime     time.Time  `json:"createTime"`
	UpdateTime     time.Time  `json:"updateTime"`
}

// blogArticleListResult blog_article_list_tool 返回结果
type blogArticleListResult struct {
	Total    int64             `json:"total"`
	Returned int               `json:"returned"`
	Articles []blogArticleItem `json:"articles"`
}

// blogPublishIngestPreviewRequest blog_publish_ingest_preview_tool 请求参数
// 注意：bool 不加 omitempty，确保工具 schema 明确提示模型传值。
type blogPublishIngestPreviewRequest struct {
	// 目标文章 ID 列表（必须来自 blog_article_list_tool 返回结果）
	ArticleIds []int64 `json:"articleIds"`
	// 编译完成后是否自动确认生成的草稿并发布到知识库
	ConfirmDrafts bool `json:"confirmDrafts"`
}

// blogPublishIngestPreviewResult 预览工具统一信封（controller 按 status/message/proposal 拦截下发）
type blogPublishIngestPreviewResult struct {
	// "ok" | "invalid"
	Status   string                     `json:"status"`
	Message  string                     `json:"message,omitempty"`
	Proposal *BlogPublishIngestProposal `json:"proposal,omitempty"`
}

// listBlogArticles 查询博客文章列表（只读），供 LLM 获取真实文章 ID 与状态
func (d OpsToolDeps) listBlogArticles(ctx context.Context, req *blogArticleListRequest) (blogArticleListResult, error) {
	limit := req.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 50 {
		limit = 50
	}

	q := d.DB.WithContext(ctx).Model(&domain.BlogArticle{})
	switch strings.ToLower(strings.TrimSpace(req.Status)) {
	case "", "all":
	case "draft":
		q = q.Where("status = ?", domain.BlogStatusDraft)
	case "published":
		q = q.Where("status = ?", domain.BlogStatusPublished)
	case "archived":
		q = q.Where("status = ?", domain.BlogStatusArchived)
	case "unpublished", "not_published":
		q = q.Where("status <> ?", domain.BlogStatusPublished)
	default:
		return blogArticleListResult{}, fmt.Errorf("不支持的 status 筛选值：%s（可选 draft/published/archived/unpublished/all）", req.Status)
	}
	switch strings.ToLower(strings.TrimSpace(req.Visibility)) {
	case "", "all":
	case "public", "private", "password":
		q = q.Where("visibility = ?", strings.ToLower(strings.TrimSpace(req.Visibility)))
	default:
		return blogArticleListResult{}, fmt.Errorf("不支持的 visibility 筛选值：%s（可选 public/private/password/all）", req.Visibility)
	}
	if kw := strings.TrimSpace(req.Keyword); kw != "" {
		like := "%" + escapeBlogLike(kw) + "%"
		q = q.Where("(title LIKE ? OR slug LIKE ?)", like, like)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return blogArticleListResult{}, fmt.Errorf("查询文章总数失败: %w", err)
	}

	var order string
	switch strings.ToLower(strings.TrimSpace(req.Sort)) {
	case "", "id_asc":
		order = "id ASC"
	case "id_desc":
		order = "id DESC"
	case "updated_desc", "update_time_desc":
		order = "update_time DESC, id DESC"
	case "created_desc", "create_time_desc":
		order = "create_time DESC, id DESC"
	default:
		return blogArticleListResult{}, fmt.Errorf("不支持的 sort 值：%s（可选 id_asc/id_desc/updated_desc/created_desc）", req.Sort)
	}

	var rows []domain.BlogArticle
	if err := q.
		Select("id, slug, title, status, visibility, allow_ingest, featured, ai_generated, word_count, reading_minutes, views, published_at, create_time, update_time").
		Order(order).
		Limit(limit).
		Find(&rows).Error; err != nil {
		return blogArticleListResult{}, fmt.Errorf("查询文章列表失败: %w", err)
	}

	items := make([]blogArticleItem, 0, len(rows))
	for i := range rows {
		a := &rows[i]
		items = append(items, blogArticleItem{
			Id:             a.Id,
			Slug:           a.Slug,
			Title:          a.Title,
			Status:         a.Status,
			Visibility:     a.Visibility,
			AllowIngest:    a.AllowIngest,
			Featured:       a.Featured,
			AiGenerated:    a.AiGenerated,
			WordCount:      a.WordCount,
			ReadingMinutes: a.ReadingMinutes,
			Views:          a.Views,
			PublishedAt:    a.PublishedAt,
			CreateTime:     a.CreateTime,
			UpdateTime:     a.UpdateTime,
		})
	}
	return blogArticleListResult{Total: total, Returned: len(items), Articles: items}, nil
}

// previewBlogPublishIngest 校验并规范化「批量发布文章并汇入知识库」提案（只读，不写库）
func (d OpsToolDeps) previewBlogPublishIngest(ctx context.Context, req *blogPublishIngestPreviewRequest) (blogPublishIngestPreviewResult, error) {
	ids, err := normalizeBlogArticleIDs(req.ArticleIds)
	if err != nil {
		return blogPublishIngestPreviewResult{Status: "invalid", Message: err.Error()}, nil
	}
	if len(ids) == 0 {
		return blogPublishIngestPreviewResult{Status: "invalid", Message: "请至少选择 1 篇文章"}, nil
	}
	if len(ids) > maxBlogBatchArticles {
		return blogPublishIngestPreviewResult{
			Status:  "invalid",
			Message: fmt.Sprintf("单次最多处理 %d 篇文章，当前选择了 %d 篇", maxBlogBatchArticles, len(ids)),
		}, nil
	}

	var rows []domain.BlogArticle
	if err := d.DB.WithContext(ctx).
		Select("id, slug, title, status, visibility, allow_ingest, word_count").
		Where("id IN ?", ids).
		Find(&rows).Error; err != nil {
		return blogPublishIngestPreviewResult{}, fmt.Errorf("查询文章失败: %w", err)
	}
	byID := make(map[int64]domain.BlogArticle, len(rows))
	for i := range rows {
		byID[rows[i].Id] = rows[i]
	}
	return buildBlogPublishIngestPreview(ids, byID, req.ConfirmDrafts), nil
}

// buildBlogPublishIngestPreview 纯函数：根据已查到的文章构建校验结果（便于单测）
func buildBlogPublishIngestPreview(ids []int64, byID map[int64]domain.BlogArticle, confirmDrafts bool) blogPublishIngestPreviewResult {
	var (
		missing    []string
		nonPublic  []string
		articles   = make([]domain.BlogArticle, 0, len(ids))
		willPub    int
		alreadyPub int
	)
	for _, id := range ids {
		a, ok := byID[id]
		if !ok {
			missing = append(missing, strconv.FormatInt(id, 10))
			continue
		}
		if a.Visibility != domain.BlogVisibilityPublic {
			nonPublic = append(nonPublic, fmt.Sprintf("ID %d《%s》（%s）", a.Id, a.Title, a.Visibility))
		}
		articles = append(articles, a)
		if a.Status != domain.BlogStatusPublished {
			willPub++
		} else {
			alreadyPub++
		}
	}
	if len(missing) > 0 {
		return blogPublishIngestPreviewResult{
			Status:  "invalid",
			Message: fmt.Sprintf("以下文章不存在或已被删除：ID %s，请重新调用 blog_article_list_tool 获取有效文章", strings.Join(missing, "、")),
		}
	}
	if len(nonPublic) > 0 {
		return blogPublishIngestPreviewResult{
			Status:  "invalid",
			Message: fmt.Sprintf("仅公开（public）文章可以汇入知识库；以下文章不是公开状态：%s", strings.Join(nonPublic, "；")),
		}
	}

	items := make([]BlogPublishIngestProposalItem, 0, len(articles))
	proposalIDs := make([]int64, 0, len(articles))
	for i := range articles {
		a := &articles[i]
		proposalIDs = append(proposalIDs, a.Id)
		items = append(items, BlogPublishIngestProposalItem{
			Id:               a.Id,
			Title:            a.Title,
			Slug:             a.Slug,
			Status:           a.Status,
			Visibility:       a.Visibility,
			AllowIngest:      a.AllowIngest,
			WillPublish:      a.Status != domain.BlogStatusPublished,
			WillEnableIngest: !a.AllowIngest,
		})
	}

	summary := fmt.Sprintf("共 %d 篇文章：%d 篇将发布，%d 篇已发布将直接汇入知识库", len(articles), willPub, alreadyPub)
	if confirmDrafts {
		summary += "；编译完成后自动确认生成的草稿并发布到博客知识库"
	} else {
		summary += "；编译完成后生成草稿，待管理员人工审核"
	}
	proposal := &BlogPublishIngestProposal{
		Type:          ProposalTypeBlogPublishIngest,
		Name:          "blog-publish-ingest:" + joinInt64IDs(proposalIDs),
		Title:         fmt.Sprintf("发布并汇入知识库（%d 篇文章）", len(articles)),
		Summary:       summary,
		ArticleIds:    proposalIDs,
		Articles:      items,
		Publish:       true,
		EnableIngest:  true,
		Ingest:        true,
		ConfirmDrafts: confirmDrafts,
	}
	return blogPublishIngestPreviewResult{Status: "ok", Message: "校验通过", Proposal: proposal}
}

// normalizeBlogArticleIDs 去重保序并校验 ID 为正整数
func normalizeBlogArticleIDs(ids []int64) ([]int64, error) {
	seen := make(map[int64]struct{}, len(ids))
	out := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id <= 0 {
			return nil, fmt.Errorf("文章 ID 必须为正整数，收到非法值 %d", id)
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out, nil
}

// joinInt64IDs 以英文逗号拼接 ID（用于提案唯一标识 name）
func joinInt64IDs(ids []int64) string {
	parts := make([]string, 0, len(ids))
	for _, id := range ids {
		parts = append(parts, strconv.FormatInt(id, 10))
	}
	return strings.Join(parts, ",")
}

// escapeBlogLike 转义 LIKE 通配符，避免关键词里的 %/_ 扩大匹配范围
func escapeBlogLike(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "%", "\\%")
	s = strings.ReplaceAll(s, "_", "\\_")
	return s
}
