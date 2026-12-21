package blog

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"sync/atomic"
	"time"
	"unicode"

	"github.com/mozillazg/go-pinyin"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"txing-ai/internal/global/logging/log"
	wikisvc "txing-ai/internal/service/wiki"

	"txing-ai/internal/domain"
	"txing-ai/internal/dto"
	"txing-ai/internal/enum"
	"txing-ai/internal/utils"
	"txing-ai/internal/utils/page"
	"txing-ai/internal/utils/searchtext"
	"txing-ai/internal/vo"
)

// 常见业务错误
var (
	// hotspotRunning 进程内运行标志：调度/手动/重试共用，运行中忽略新触发。
	// 必须是包级变量：Service 按请求构造，字段级标志无法跨请求互斥。
	hotspotRunning atomic.Bool

	ErrNotFound          = errors.New("文章不存在")
	ErrPasswordRequired  = errors.New("密码文章必须设置访问密码")
	ErrVisibilityInvalid = errors.New("可见性取值不合法")
	ErrTitleRequired     = errors.New("标题不能为空")
	ErrThemeCSSInvalid   = errors.New("自定义主题 CSS 不合法（禁止 @import 与 javascript:）")
	ErrPasswordInvalid   = errors.New("访问密码错误")
	ErrAccessRateLimited = errors.New("尝试次数过多，请稍后再试")
	ErrEditConflict      = errors.New("文章已在别处被修改，请先重新加载")
)

// Service 博客业务逻辑
type Service struct {
	db  *gorm.DB
	cos *utils.COSClient // 可选：用于把 COS key 现签成可访问 URL

	// --- 技术热点（docs/hotspot_design.md） ---
	// 可注入阶段函数：默认真实现，单测注入假实现（LLM 不真实调用）
	hotspotCollectFn HotspotCollectFn
	hotspotWriteFn   HotspotWriteFn
	hotspotPublishFn HotspotPublishFn
	// hotspotSettingsOverride 仅测试注入：绕过数据库读取设置（DryRun DB 无法返回行）
	hotspotSettingsOverride *domain.BlogHotspotSettings
	// hotspotTrendingFn GitHub Trending 抓取（测试注入空实现，避免依赖外网）
	hotspotTrendingFn func(ctx context.Context) ([]GitHubTrendingRepo, error)
	// hotspotProjectMetaFn 项目元信息写作（测试注入空实现，避免真实 LLM）
	hotspotProjectMetaFn func(ctx context.Context, settings *domain.BlogHotspotSettings, projects []hotspotCandidate) (*HotspotWriteResult, error)
}

// NewService 构造 Service；cosClient 可选，未提供时封面按存库值原样返回
func NewService(db *gorm.DB, cosClients ...*utils.COSClient) *Service {
	s := &Service{db: db}
	if len(cosClients) > 0 {
		s.cos = cosClients[0]
	}
	s.initHotspotDefaults()
	return s
}

// --- 公开读 ---

// ListPublic 公开文章列表
func (s *Service) ListPublic(ctx context.Context, req *dto.BlogListReq) (*page.PageVo[vo.BlogArticleBriefVO], error) {
	pageNum, pageSize := normalizePage(req.Page, req.PageSize, 10)
	keyword := strings.TrimSpace(req.Keyword)
	terms := searchtext.Terms(keyword)
	// ngram 的最小 token 是 2 个字符：单字关键词无 token 可匹配，直接走 LIKE
	useFulltext := searchtext.Indexable(terms)
	matchExpr := searchtext.BooleanAnd(terms)
	keywordLike := "%" + escapeLike(keyword) + "%"

	// 关键词优先走 MySQL ngram FULLTEXT；索引缺失时自动降级 LIKE
	buildQuery := func(useFulltext bool) *gorm.DB {
		// AI 生成文章（技术热点日报）不进公开列表；详情页仍可直接访问
		q := s.db.WithContext(ctx).Model(&domain.BlogArticle{}).
			Where("status = ? AND visibility = ? AND ai_generated = ?",
				domain.BlogStatusPublished, domain.BlogVisibilityPublic, false)

		if req.Featured {
			q = q.Where("featured = ?", true)
		}
		if req.Tag != "" {
			q = q.Joins("JOIN blog_article_tags AS bat ON bat.article_id = blog_articles.id").
				Joins("JOIN blog_tags AS bt ON bt.id = bat.tag_id").
				Where("bt.slug = ?", req.Tag)
		}
		if req.Series != "" {
			q = q.Joins("JOIN blog_series AS bs ON bs.id = blog_articles.series_id").
				Where("bs.slug = ?", req.Series)
		}
		if req.Year > 0 {
			start := time.Date(req.Year, 1, 1, 0, 0, 0, 0, time.Local)
			end := start.AddDate(1, 0, 0)
			if req.Month >= 1 && req.Month <= 12 {
				start = time.Date(req.Year, time.Month(req.Month), 1, 0, 0, 0, 0, time.Local)
				end = start.AddDate(0, 1, 0)
			}
			q = q.Where("published_at >= ? AND published_at < ?", start, end)
		}
		if keyword != "" {
			if useFulltext {
				// BOOLEAN MODE 短语：ngram 二元组必须相邻，等价于整词匹配，
				// 避免 NATURAL LANGUAGE MODE 下 SS/SE 之类的宽松「或」召回
				q = q.Where("MATCH(title, summary, content_md) AGAINST(? IN BOOLEAN MODE)", matchExpr)
			} else {
				q = q.Where("(title LIKE ? OR summary LIKE ? OR content_md LIKE ?)", keywordLike, keywordLike, keywordLike)
			}
		}
		return q
	}

	q := buildQuery(keyword != "" && useFulltext)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		if keyword == "" {
			return nil, err
		}
		useFulltext = false
		q = buildQuery(false)
		if err := q.Count(&total).Error; err != nil {
			return nil, err
		}
	}
	// ngram 会把「含停用词的二元组」排除出索引（如 RAG → ra/ag 含 a，AI → ai 含 a），
	// 这类短英文词 FULLTEXT 命中为 0；此时退回 LIKE 子串匹配，保证技术术语可搜到
	if keyword != "" && useFulltext && total == 0 {
		useFulltext = false
		q = buildQuery(false)
		if err := q.Count(&total).Error; err != nil {
			return nil, err
		}
	}

	order := "published_at DESC, id DESC"
	if req.Series != "" {
		// 系列页按作者指定的顺序阅读
		order = "series_order ASC, published_at ASC, id ASC"
	}

	// 关键词检索：先按命中字段（标题 > 摘要 > 正文），再按 FULLTEXT 相关度，最后按时间
	findQ := q
	if keyword != "" && req.Series == "" {
		const fieldRank = "CASE WHEN title LIKE ? THEN 3 WHEN summary LIKE ? THEN 2 ELSE 1 END AS field_rank"
		if useFulltext {
			findQ = findQ.Select(
				"blog_articles.*, MATCH(title, summary, content_md) AGAINST(? IN BOOLEAN MODE) AS relevance, "+fieldRank,
				matchExpr, keywordLike, keywordLike,
			).Order("field_rank DESC, relevance DESC, " + order)
		} else {
			findQ = findQ.Select("blog_articles.*, "+fieldRank, keywordLike, keywordLike).
				Order("field_rank DESC, " + order)
		}
	} else {
		findQ = findQ.Order(order)
	}

	var records []domain.BlogArticle
	if err := findQ.
		Limit(pageSize).Offset((pageNum - 1) * pageSize).
		Find(&records).Error; err != nil {
		return nil, err
	}

	items := s.toBriefList(records, false)
	// 命中正文时补一段片段，读者才能理解「为什么这篇结果会出现」
	if keyword != "" && req.Series == "" {
		for i := range items {
			if i >= len(records) {
				break
			}
			field := matchField(records[i].Title, records[i].Summary, records[i].ContentMD, terms)
			if field == "" {
				continue
			}
			items[i].MatchField = field
			if field == "content" {
				items[i].MatchSnippet = buildContentSnippet(records[i].ContentMD, terms, snippetRadius)
			}
		}
	}
	return &page.PageVo[vo.BlogArticleBriefVO]{
		Total:   total,
		Page:    pageNum,
		Limit:   pageSize,
		Records: items,
	}, nil
}

// Recommendations 公开推荐阅读：精选 → 与当前文章共享标签/系列 → 其余最新。
// 候选集一次查出后在内存排序/去重，避免逐篇查询（N+1）。
func (s *Service) Recommendations(ctx context.Context, req *dto.BlogRecommendReq) ([]vo.BlogArticleBriefVO, error) {
	limit := req.Limit
	if limit <= 0 {
		limit = 3
	}
	if limit > 10 {
		limit = 10
	}
	exclude := strings.TrimSpace(req.Exclude)

	// 排他文章可能不是公开文章（密码/私密详情页也会请求推荐），仅用于取 ID/系列/标签。
	var excludeID, excludeSeriesID int64
	tagSet := make(map[int64]bool)
	if exclude != "" {
		var current domain.BlogArticle
		err := s.db.WithContext(ctx).Select("id, series_id").Where("slug = ?", exclude).First(&current).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
		if err == nil {
			excludeID = current.Id
			excludeSeriesID = current.SeriesId
		}
	}

	// 候选集一次查出（只取列表所需列）。AI 生成文章不参与推荐。
	q := s.db.WithContext(ctx).Model(&domain.BlogArticle{}).
		Select("id, slug, title, summary, cover_url, theme_key, series_id, featured, published_at, reading_minutes, word_count, views, update_time").
		Where("status = ? AND visibility = ? AND ai_generated = ?",
			domain.BlogStatusPublished, domain.BlogVisibilityPublic, false)
	if excludeID > 0 {
		q = q.Where("id <> ?", excludeID)
	}
	var candidates []domain.BlogArticle
	if err := q.Find(&candidates).Error; err != nil {
		return nil, err
	}
	if len(candidates) == 0 {
		return []vo.BlogArticleBriefVO{}, nil
	}

	// 一次查出候选集标签；有 exclude 时同时取当前文章标签集合。
	candidateTags := make(map[int64]map[int64]bool, len(candidates))
	ids := make([]int64, 0, len(candidates)+1)
	for _, c := range candidates {
		ids = append(ids, c.Id)
	}
	if excludeID > 0 {
		ids = append(ids, excludeID)
	}
	var rows []struct {
		ArticleId int64 `gorm:"column:article_id"`
		TagId     int64 `gorm:"column:tag_id"`
	}
	if err := s.db.WithContext(ctx).Table("blog_article_tags").
		Select("article_id, tag_id").Where("article_id IN ?", ids).Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, r := range rows {
		if r.ArticleId == excludeID {
			tagSet[r.TagId] = true
			continue
		}
		if candidateTags[r.ArticleId] == nil {
			candidateTags[r.ArticleId] = make(map[int64]bool)
		}
		candidateTags[r.ArticleId][r.TagId] = true
	}

	// 分组：0=精选，1=相关（共享标签/同系列），2=其余最新。
	rank := make(map[int64]int, len(candidates))
	for _, c := range candidates {
		switch {
		case c.Featured:
			rank[c.Id] = 0
		case excludeID > 0 && (isRelated(c, excludeSeriesID, candidateTags[c.Id], tagSet)):
			rank[c.Id] = 1
		default:
			rank[c.Id] = 2
		}
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		a, b := candidates[i], candidates[j]
		if rank[a.Id] != rank[b.Id] {
			return rank[a.Id] < rank[b.Id]
		}
		return publishedAtDesc(a, b)
	})
	if len(candidates) > limit {
		candidates = candidates[:limit]
	}
	return s.toBriefList(candidates, false), nil
}

// isRelated 判断候选文章是否与当前文章相关（共享标签或同系列）。
func isRelated(c domain.BlogArticle, excludeSeriesID int64, tags map[int64]bool, tagSet map[int64]bool) bool {
	if excludeSeriesID > 0 && c.SeriesId == excludeSeriesID {
		return true
	}
	for tagID := range tags {
		if tagSet[tagID] {
			return true
		}
	}
	return false
}

// publishedAtDesc 按发布时间倒序，空发布时间视为最旧；时间相同按 ID 倒序保证稳定。
func publishedAtDesc(a, b domain.BlogArticle) bool {
	var at, bt time.Time
	if a.PublishedAt != nil {
		at = *a.PublishedAt
	}
	if b.PublishedAt != nil {
		bt = *b.PublishedAt
	}
	if !at.Equal(bt) {
		return at.After(bt)
	}
	return a.Id > b.Id
}

// GetPublicBySlug 公开文章详情（仅 public + published）
func (s *Service) GetPublicBySlug(ctx context.Context, slug string) (*vo.BlogArticleVO, error) {
	var article domain.BlogArticle
	err := s.db.WithContext(ctx).
		Where("slug = ? AND status = ? AND visibility = ?", slug, domain.BlogStatusPublished, domain.BlogVisibilityPublic).
		First(&article).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return s.toDetailVO(article, false), nil
}

// CanEditArticle 判断当前管理员能否在后台编辑该文章。
// 作者本人可编辑；历史/种子数据（作者已不是有效管理员）视为当前管理员的作品，
// 避免账号迁移后旧文章在公开页丢失编辑入口。
// The author can always edit. Legacy rows whose author is no longer an active
// admin are treated as the current admin's own articles.
func (s *Service) CanEditArticle(ctx context.Context, articleID, uid int64) bool {
	if articleID <= 0 || uid <= 0 {
		return false
	}
	var article domain.BlogArticle
	if err := s.db.WithContext(ctx).Select("id", "author_id").First(&article, articleID).Error; err != nil {
		return false
	}
	if article.AuthorId == uid || article.AuthorId == 0 {
		return true
	}
	var activeAdmins int64
	if err := s.db.WithContext(ctx).Model(&domain.User{}).
		Where("id = ? AND role = ?", article.AuthorId, enum.UserTypeSuper).
		Count(&activeAdmins).Error; err != nil {
		return false
	}
	return activeAdmins == 0
}

// 访问令牌在 Redis 中的 key 前缀
const blogAccessKeyPrefix = "blog:access:"

// GetPublicBySlugWithAccess 按可见性返回文章；密码文章需要有效访问令牌
func (s *Service) GetPublicBySlugWithAccess(ctx context.Context, slug, token string, rdb *redis.Client) (*vo.BlogArticleVO, error) {
	var article domain.BlogArticle
	err := s.db.WithContext(ctx).
		Where("slug = ? AND status = ?", slug, domain.BlogStatusPublished).
		First(&article).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	switch article.Visibility {
	case domain.BlogVisibilityPublic:
		return s.toDetailVO(article, false), nil
	case domain.BlogVisibilityPassword:
		if !s.checkAccessToken(ctx, article.Id, token, rdb) {
			return nil, ErrPasswordRequired
		}
		return s.toDetailVO(article, false), nil
	default:
		// 仅自己可见的文章在公开接口中不暴露存在性
		return nil, ErrNotFound
	}
}

// VerifyAccess 校验密码并签发短期访问令牌（存 Redis）
func (s *Service) VerifyAccess(ctx context.Context, slug, password string, rdb *redis.Client, ttl time.Duration) (string, error) {
	var article domain.BlogArticle
	err := s.db.WithContext(ctx).
		Where("slug = ? AND status = ? AND visibility = ?", slug, domain.BlogStatusPublished, domain.BlogVisibilityPassword).
		First(&article).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	if article.PasswordHash == "" || !utils.VerifyPasswd(password, article.PasswordHash) {
		return "", ErrPasswordInvalid
	}
	if rdb == nil {
		return "", errors.New("redis unavailable")
	}
	raw := make([]byte, 24)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	token := hex.EncodeToString(raw)
	if ttl <= 0 {
		ttl = 30 * time.Minute
	}
	if err := rdb.Set(ctx, blogAccessKeyPrefix+token, article.Id, ttl).Err(); err != nil {
		return "", err
	}
	return token, nil
}

// CheckAccessLimit 密码尝试限流（按 IP + 小时）
func (s *Service) CheckAccessLimit(ctx context.Context, rdb *redis.Client, ip string) error {
	if rdb == nil {
		return nil
	}
	key := fmt.Sprintf("blog:access:rate:%s:%s", hashIP(ip), time.Now().Format("2006010215"))
	count, err := rdb.Incr(ctx, key).Result()
	if err != nil {
		return nil // Redis 异常时放行，可用性优先
	}
	if count == 1 {
		rdb.Expire(ctx, key, time.Hour)
	}
	if count > 10 {
		return ErrAccessRateLimited
	}
	return nil
}

func (s *Service) checkAccessToken(ctx context.Context, articleID int64, token string, rdb *redis.Client) bool {
	if token == "" || rdb == nil {
		return false
	}
	id, err := rdb.Get(ctx, blogAccessKeyPrefix+token).Int64()
	return err == nil && id == articleID
}

// RecordViewBySlug 按 slug 记录一次阅读（密码文章需有效令牌）
func (s *Service) RecordViewBySlug(ctx context.Context, slug, token, ip string, rdb *redis.Client) error {
	var article domain.BlogArticle
	err := s.db.WithContext(ctx).
		Where("slug = ? AND status = ?", slug, domain.BlogStatusPublished).
		First(&article).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	switch article.Visibility {
	case domain.BlogVisibilityPublic:
	case domain.BlogVisibilityPassword:
		if !s.checkAccessToken(ctx, article.Id, token, rdb) {
			return ErrPasswordRequired
		}
	default:
		return ErrNotFound
	}
	return s.RecordView(ctx, article.Id, ip)
}

// RecordView 记录一次阅读（按 IP + 日期去重）
func (s *Service) RecordView(ctx context.Context, articleID int64, ip string) error {
	if articleID <= 0 {
		return ErrNotFound
	}
	ipHash := hashIP("blog-view:" + ip)
	date := time.Now().Format("2006-01-02")

	res := s.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).
		Create(&domain.BlogView{ArticleId: articleID, IpHash: ipHash, ViewedDate: date})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected > 0 {
		if err := s.db.WithContext(ctx).Model(&domain.BlogArticle{}).
			Where("id = ?", articleID).
			UpdateColumn("views", gorm.Expr("views + 1")).Error; err != nil {
			return err
		}
	}
	return nil
}

// ListTags 公开标签及文章数
func (s *Service) ListTags(ctx context.Context) ([]vo.BlogTagVO, error) {
	var rows []struct {
		Id           int64  `gorm:"column:id"`
		Slug         string `gorm:"column:slug"`
		Name         string `gorm:"column:name"`
		ArticleCount int64  `gorm:"column:article_count"`
	}
	err := s.db.WithContext(ctx).Table("blog_tags AS bt").
		Select("bt.id, bt.slug, bt.name, COUNT(a.id) AS article_count").
		Joins("JOIN blog_article_tags AS bat ON bat.tag_id = bt.id").
		Joins("JOIN blog_articles AS a ON a.id = bat.article_id").
		Where("bt.delete_time IS NULL AND a.delete_time IS NULL AND a.status = ? AND a.visibility = ? AND a.ai_generated = ?",
			domain.BlogStatusPublished, domain.BlogVisibilityPublic, false).
		Group("bt.id, bt.slug, bt.name").
		Order("article_count DESC, bt.id ASC").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	tags := make([]vo.BlogTagVO, 0, len(rows))
	for _, r := range rows {
		tags = append(tags, vo.BlogTagVO{Id: r.Id, Slug: r.Slug, Name: r.Name, ArticleCount: r.ArticleCount})
	}
	return tags, nil
}

// ListSeries 公开系列及文章数
func (s *Service) ListSeries(ctx context.Context) ([]vo.BlogSeriesVO, error) {
	var rows []struct {
		Id           int64  `gorm:"column:id"`
		Slug         string `gorm:"column:slug"`
		Title        string `gorm:"column:title"`
		Description  string `gorm:"column:description"`
		SortOrder    int    `gorm:"column:sort_order"`
		ArticleCount int64  `gorm:"column:article_count"`
	}
	err := s.db.WithContext(ctx).Table("blog_series AS bs").
		Select("bs.id, bs.slug, bs.title, bs.description, bs.sort_order, COUNT(a.id) AS article_count").
		Joins("LEFT JOIN blog_articles AS a ON a.series_id = bs.id AND a.delete_time IS NULL AND a.status = ? AND a.visibility = ? AND a.ai_generated = ?",
			domain.BlogStatusPublished, domain.BlogVisibilityPublic, false).
		Where("bs.delete_time IS NULL").
		Group("bs.id, bs.slug, bs.title, bs.description, bs.sort_order").
		Order("bs.sort_order ASC, bs.id ASC").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	series := make([]vo.BlogSeriesVO, 0, len(rows))
	for _, r := range rows {
		series = append(series, vo.BlogSeriesVO{
			Id: r.Id, Slug: r.Slug, Title: r.Title, Description: r.Description,
			SortOrder: r.SortOrder, ArticleCount: r.ArticleCount,
		})
	}
	return series, nil
}

// ListArchive 公开归档（年月）
func (s *Service) ListArchive(ctx context.Context) ([]vo.BlogArchiveVO, error) {
	var rows []struct {
		Year  int   `gorm:"column:year"`
		Month int   `gorm:"column:month"`
		Count int64 `gorm:"column:count"`
	}
	err := s.db.WithContext(ctx).Table("blog_articles").
		Select("YEAR(published_at) AS year, MONTH(published_at) AS month, COUNT(*) AS count").
		Where("delete_time IS NULL AND status = ? AND visibility = ? AND ai_generated = ? AND published_at IS NOT NULL",
			domain.BlogStatusPublished, domain.BlogVisibilityPublic, false).
		Group("YEAR(published_at), MONTH(published_at)").
		Order("year DESC, month DESC").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	archives := make([]vo.BlogArchiveVO, 0, len(rows))
	for _, r := range rows {
		archives = append(archives, vo.BlogArchiveVO{Year: r.Year, Month: r.Month, Count: r.Count})
	}
	return archives, nil
}

// --- 管理端 ---

// AdminList 管理端文章列表（全部状态）
func (s *Service) AdminList(ctx context.Context, req *dto.BlogListReq) (*page.PageVo[vo.BlogArticleBriefVO], error) {
	pageNum, pageSize := normalizePage(req.Page, req.PageSize, 10)

	q := s.db.WithContext(ctx).Model(&domain.BlogArticle{})
	if req.Status != "" {
		q = q.Where("status = ?", req.Status)
	}
	if kw := strings.TrimSpace(req.Keyword); kw != "" {
		like := "%" + escapeLike(kw) + "%"
		q = q.Where("(title LIKE ? OR slug LIKE ?)", like, like)
	}
	// 第三方平台同步筛选（多平台组合，条件之间为 AND）：
	//   syncFilters=csdn:synced,juejin:unsynced → CSDN 已同步 且 掘金未同步
	// 已同步 = 平台数据缓存中有对应文章，或有推送记录；用 EXISTS 避免 NOT IN 的 NULL 陷阱
	mappedSQL := `EXISTS (SELECT 1 FROM blog_platform_articles p
		WHERE p.article_id = blog_articles.id AND p.platform = ? AND p.article_id > 0)`
	pushedSQL := `EXISTS (SELECT 1 FROM blog_sync_records r
		WHERE r.article_id = blog_articles.id AND r.platform = ?)`
	applySyncFilter := func(platform, state string) {
		platform = strings.TrimSpace(platform)
		if platform == "" {
			return
		}
		cond := "(" + mappedSQL + " OR " + pushedSQL + ")"
		switch state {
		case "synced":
			q = q.Where(cond, platform, platform)
		case "unsynced":
			q = q.Where("NOT "+cond, platform, platform)
		}
	}
	if filters := strings.TrimSpace(req.SyncFilters); filters != "" {
		for _, pair := range strings.Split(filters, ",") {
			parts := strings.SplitN(strings.TrimSpace(pair), ":", 2)
			if len(parts) != 2 {
				continue
			}
			applySyncFilter(parts[0], parts[1])
		}
	} else if platform := strings.TrimSpace(req.Platform); platform != "" {
		// 兼容旧参数：单平台筛选
		applySyncFilter(platform, req.SyncState)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, err
	}

	var records []domain.BlogArticle
	if err := q.Order("update_time DESC, id DESC").
		Limit(pageSize).Offset((pageNum - 1) * pageSize).
		Find(&records).Error; err != nil {
		return nil, err
	}

	items := s.toBriefList(records, true)
	// 仅管理端列表填充知识库汇入状态（批量查询，避免 N+1）。
	// 知识库异常不应拖垮文章管理列表：记录日志并降级为 ingest 缺失（前端显示“—”）。
	if err := s.fillIngestStatus(ctx, records, items); err != nil {
		log.Error("填充博客知识库汇入状态失败", zap.Error(err))
	}
	return &page.PageVo[vo.BlogArticleBriefVO]{
		Total:   total,
		Page:    pageNum,
		Limit:   pageSize,
		Records: items,
	}, nil
}

// GetByID 管理端文章详情
func (s *Service) GetByID(ctx context.Context, id int64) (*vo.BlogArticleVO, error) {
	var article domain.BlogArticle
	err := s.db.WithContext(ctx).First(&article, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return s.toDetailVO(article, true), nil
}

// Create 新建草稿
func (s *Service) Create(ctx context.Context, authorID int64, req *dto.BlogSaveReq) (*vo.BlogArticleVO, error) {
	if strings.TrimSpace(req.Title) == "" {
		return nil, ErrTitleRequired
	}
	visibility, err := normalizeVisibility(req.Visibility)
	if err != nil {
		return nil, err
	}
	if visibility == domain.BlogVisibilityPassword && req.Password == "" {
		return nil, ErrPasswordRequired
	}

	slug, err := s.uniqueSlug(slugOrTitle(req.Slug, req.Title), 0)
	if err != nil {
		return nil, err
	}

	// 正文里的本桶图片统一存稳定地址，读取时再现签
	contentMD := s.canonicalContent(req.ContentMD)
	wordCount := countWords(contentMD)
	article := domain.BlogArticle{
		AuthorId:       authorID,
		Slug:           slug,
		Title:          strings.TrimSpace(req.Title),
		Summary:        req.Summary,
		CoverURL:       s.coverKeyValue(req.CoverURL),
		ContentMD:      contentMD,
		Status:         domain.BlogStatusDraft,
		Visibility:     visibility,
		SeriesId:       req.SeriesID,
		SeriesOrder:    req.SeriesOrder,
		ThemeKey:       req.ThemeKey,
		CodeTheme:      req.CodeTheme,
		AiImageStyle:   strings.TrimSpace(req.AiImageStyle),
		AllowIngest:    req.AllowIngest,
		Featured:       req.Featured,
		WordCount:      wordCount,
		ReadingMinutes: readingMinutes(wordCount),
	}
	if visibility == domain.BlogVisibilityPassword {
		article.PasswordHash = utils.EncryptPasswd(req.Password)
	}

	if err := s.db.WithContext(ctx).Create(&article).Error; err != nil {
		return nil, err
	}
	if err := s.replaceTags(ctx, article.Id, req.Tags); err != nil {
		return nil, err
	}
	if err := s.rebuildLinks(ctx, article.Id, article.ContentMD); err != nil {
		return nil, err
	}
	return s.toDetailVO(article, true), nil
}

// Update 更新文章内容
func (s *Service) Update(ctx context.Context, id int64, req *dto.BlogSaveReq) (*vo.BlogArticleVO, error) {
	if strings.TrimSpace(req.Title) == "" {
		return nil, ErrTitleRequired
	}
	var article domain.BlogArticle
	if err := s.db.WithContext(ctx).First(&article, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	wasPublicVisibility := article.Visibility

	visibility, err := normalizeVisibility(req.Visibility)
	if err != nil {
		return nil, err
	}
	if visibility == domain.BlogVisibilityPassword && req.Password == "" && article.PasswordHash == "" {
		return nil, ErrPasswordRequired
	}
	// 乐观锁：客户端基于旧的 update_time 提交时，说明别处已经改过（自动保存/多标签页）
	if req.BaseUpdateTime != nil && article.UpdateTime.After(req.BaseUpdateTime.Add(time.Second)) {
		return nil, ErrEditConflict
	}

	if req.Slug != "" && req.Slug != article.Slug {
		slug, err := s.uniqueSlug(req.Slug, id)
		if err != nil {
			return nil, err
		}
		article.Slug = slug
	}

	article.Title = strings.TrimSpace(req.Title)
	article.Summary = req.Summary
	article.CoverURL = s.coverKeyValue(req.CoverURL)
	article.ContentMD = s.canonicalContent(req.ContentMD)
	article.Visibility = visibility
	article.SeriesId = req.SeriesID
	article.SeriesOrder = req.SeriesOrder
	article.ThemeKey = req.ThemeKey
	article.CodeTheme = req.CodeTheme
	article.AiImageStyle = strings.TrimSpace(req.AiImageStyle)
	article.AllowIngest = req.AllowIngest
	article.Featured = req.Featured
	article.WordCount = countWords(article.ContentMD)
	article.ReadingMinutes = readingMinutes(article.WordCount)

	if visibility == domain.BlogVisibilityPassword {
		if req.Password != "" {
			article.PasswordHash = utils.EncryptPasswd(req.Password)
		}
	} else {
		article.PasswordHash = ""
	}

	if err := s.db.WithContext(ctx).Save(&article).Error; err != nil {
		return nil, err
	}
	if err := s.replaceTags(ctx, article.Id, req.Tags); err != nil {
		return nil, err
	}
	if err := s.rebuildLinks(ctx, article.Id, article.ContentMD); err != nil {
		return nil, err
	}
	s.notifyWikiVisibilityChange(ctx, article.Id, article.Status == domain.BlogStatusPublished, wasPublicVisibility, visibility)
	return s.toDetailVO(article, true), nil
}

// notifyWikiVisibilityChange 文章可见性变化的知识库联动（仅已发布文章）：
// public → 非 public 触发来源撤下联动（唯一来源页下线、多来源页 AI 修剪）；
// 非 public → public 触发恢复补偿（找回来源撤下期间自动下线的知识页）。
// 联动失败只记日志，不影响文章保存。
func (s *Service) notifyWikiVisibilityChange(ctx context.Context, articleID int64, published bool, oldVisibility, newVisibility string) {
	if !published || oldVisibility == newVisibility {
		return
	}
	wikiSvc, err := wikisvc.NewService(s.db, s.cos)
	if err != nil {
		log.Warn("[blog] 知识库服务构造失败，跳过可见性联动", zap.Int64("articleId", articleID), zap.Error(err))
		return
	}
	if newVisibility != domain.BlogVisibilityPublic {
		if err := wikiSvc.HandleArticleWithdrawn(ctx, articleID); err != nil {
			log.Warn("[blog] 可见性撤下联动触发失败", zap.Int64("articleId", articleID), zap.Error(err))
		}
		return
	}
	if n, err := wikiSvc.RestoreArchivedPagesForArticle(ctx, articleID); err != nil {
		log.Warn("[blog] 可见性恢复补偿失败", zap.Int64("articleId", articleID), zap.Error(err))
	} else if n > 0 {
		log.Info("[blog] 文章恢复公开，已恢复来源撤下期间下线的知识页", zap.Int64("articleId", articleID), zap.Int("count", n))
	}
}

// Delete 软删除文章
func (s *Service) Delete(ctx context.Context, id int64) error {
	res := s.db.WithContext(ctx).Delete(&domain.BlogArticle{}, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return s.db.WithContext(ctx).Where("article_id = ?", id).Delete(&domain.BlogArticleTag{}).Error
}

// Publish 发布文章
func (s *Service) Publish(ctx context.Context, id int64) (*vo.BlogArticleVO, error) {
	var article domain.BlogArticle
	if err := s.db.WithContext(ctx).First(&article, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if strings.TrimSpace(article.Slug) == "" {
		slug, err := s.uniqueSlug(slugOrTitle("", article.Title), id)
		if err != nil {
			return nil, err
		}
		article.Slug = slug
	}
	article.WordCount = countWords(article.ContentMD)
	article.ReadingMinutes = readingMinutes(article.WordCount)
	article.Status = domain.BlogStatusPublished
	if article.PublishedAt == nil {
		now := time.Now()
		article.PublishedAt = &now
	}
	contentHTML, err := renderMarkdownHTML(article.ContentMD)
	if err != nil {
		return nil, err
	}
	article.ContentHTML = contentHTML

	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 保存本次发布内容快照，供后续恢复
		version := domain.BlogArticleVersion{
			ArticleId: article.Id,
			Title:     article.Title,
			Summary:   article.Summary,
			ContentMD: article.ContentMD,
			Version:   s.nextVersion(ctx, article.Id),
		}
		if err := tx.Create(&version).Error; err != nil {
			return err
		}
		return tx.Save(&article).Error
	}); err != nil {
		return nil, err
	}
	if err := s.rebuildLinks(ctx, article.Id, article.ContentMD); err != nil {
		return nil, err
	}
	return s.toDetailVO(article, true), nil
}

// SetAllowIngest 仅更新文章的「允许汇入知识库」开关，不改动正文、状态、版本等字段。
// 供运营助手批量“发布并汇入知识库”动作在发布/汇入前开启资格，避免用全量保存接口覆盖正文。
func (s *Service) SetAllowIngest(ctx context.Context, id int64, allow bool) error {
	res := s.db.WithContext(ctx).Model(&domain.BlogArticle{}).Where("id = ?", id).Update("allow_ingest", allow)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		// MySQL 在值未变化时 RowsAffected 可能为 0，需单独确认文章是否存在
		var count int64
		if err := s.db.WithContext(ctx).Model(&domain.BlogArticle{}).Where("id = ?", id).Count(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			return ErrNotFound
		}
	}
	return nil
}

// Unpublish 下线文章
func (s *Service) Unpublish(ctx context.Context, id int64) (*vo.BlogArticleVO, error) {
	var article domain.BlogArticle
	if err := s.db.WithContext(ctx).First(&article, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	article.Status = domain.BlogStatusArchived
	if err := s.db.WithContext(ctx).Save(&article).Error; err != nil {
		return nil, err
	}
	return s.toDetailVO(article, true), nil
}

// ListVersions 发布快照列表
func (s *Service) ListVersions(ctx context.Context, articleID int64) ([]vo.BlogArticleVersionVO, error) {
	var versions []domain.BlogArticleVersion
	if err := s.db.WithContext(ctx).
		Where("article_id = ?", articleID).
		Order("version DESC, id DESC").
		Find(&versions).Error; err != nil {
		return nil, err
	}
	items := make([]vo.BlogArticleVersionVO, 0, len(versions))
	for _, v := range versions {
		items = append(items, vo.BlogArticleVersionVO{
			Id: v.Id, ArticleId: v.ArticleId, Title: v.Title,
			Summary: v.Summary, Version: v.Version, CreateTime: v.CreateTime,
		})
	}
	return items, nil
}

// GetVersion 发布快照详情（含正文），versionID 必须属于 articleID
func (s *Service) GetVersion(ctx context.Context, articleID, versionID int64) (*vo.BlogArticleVersionDetailVO, error) {
	var version domain.BlogArticleVersion
	if err := s.db.WithContext(ctx).
		Where("id = ? AND article_id = ?", versionID, articleID).
		First(&version).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &vo.BlogArticleVersionDetailVO{
		Id:         version.Id,
		ArticleId:  version.ArticleId,
		Title:      version.Title,
		Summary:    version.Summary,
		ContentMD:  s.presignContent(version.ContentMD),
		Version:    version.Version,
		CreateTime: version.CreateTime,
	}, nil
}

// RestoreVersion 恢复指定快照（恢复前先保存当前内容为快照）
func (s *Service) RestoreVersion(ctx context.Context, articleID, versionID int64) (*vo.BlogArticleVO, error) {
	var article domain.BlogArticle
	if err := s.db.WithContext(ctx).First(&article, articleID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	var version domain.BlogArticleVersion
	if err := s.db.WithContext(ctx).Where("id = ? AND article_id = ?", versionID, articleID).First(&version).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 恢复前把当前内容留档
		current := domain.BlogArticleVersion{
			ArticleId: article.Id,
			Title:     article.Title,
			Summary:   article.Summary,
			ContentMD: article.ContentMD,
			Version:   s.nextVersion(ctx, article.Id),
		}
		if err := tx.Create(&current).Error; err != nil {
			return err
		}
		article.Title = version.Title
		article.Summary = version.Summary
		article.ContentMD = version.ContentMD
		article.WordCount = countWords(article.ContentMD)
		article.ReadingMinutes = readingMinutes(article.WordCount)
		contentHTML, renderErr := renderMarkdownHTML(article.ContentMD)
		if renderErr != nil {
			return renderErr
		}
		article.ContentHTML = contentHTML
		return tx.Save(&article).Error
	})
	if err != nil {
		return nil, err
	}
	if err := s.rebuildLinks(ctx, article.Id, article.ContentMD); err != nil {
		return nil, err
	}
	return s.toDetailVO(article, true), nil
}

// --- 系列管理 ---

// AdminListSeries 管理端系列列表（统计全部文章）
func (s *Service) AdminListSeries(ctx context.Context) ([]vo.BlogSeriesVO, error) {
	var rows []struct {
		Id           int64  `gorm:"column:id"`
		Slug         string `gorm:"column:slug"`
		Title        string `gorm:"column:title"`
		Description  string `gorm:"column:description"`
		SortOrder    int    `gorm:"column:sort_order"`
		ArticleCount int64  `gorm:"column:article_count"`
	}
	err := s.db.WithContext(ctx).Table("blog_series AS bs").
		Select("bs.id, bs.slug, bs.title, bs.description, bs.sort_order, COUNT(a.id) AS article_count").
		Joins("LEFT JOIN blog_articles AS a ON a.series_id = bs.id AND a.delete_time IS NULL").
		Where("bs.delete_time IS NULL").
		Group("bs.id, bs.slug, bs.title, bs.description, bs.sort_order").
		Order("bs.sort_order ASC, bs.id ASC").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	items := make([]vo.BlogSeriesVO, 0, len(rows))
	for _, r := range rows {
		items = append(items, vo.BlogSeriesVO{
			Id: r.Id, Slug: r.Slug, Title: r.Title, Description: r.Description,
			SortOrder: r.SortOrder, ArticleCount: r.ArticleCount,
		})
	}
	return items, nil
}

// CreateSeries 新建系列
func (s *Service) CreateSeries(ctx context.Context, req *dto.BlogSeriesSaveReq) (*vo.BlogSeriesVO, error) {
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return nil, ErrTitleRequired
	}
	slug, err := s.uniqueSeriesSlug(slugOrTitle(req.Slug, title), 0)
	if err != nil {
		return nil, err
	}
	series := domain.BlogSeries{Slug: slug, Title: title, Description: req.Description, SortOrder: req.SortOrder}
	if err := s.db.WithContext(ctx).Create(&series).Error; err != nil {
		return nil, err
	}
	return &vo.BlogSeriesVO{Id: series.Id, Slug: series.Slug, Title: series.Title, Description: series.Description, SortOrder: series.SortOrder}, nil
}

// UpdateSeries 更新系列
func (s *Service) UpdateSeries(ctx context.Context, id int64, req *dto.BlogSeriesSaveReq) (*vo.BlogSeriesVO, error) {
	var series domain.BlogSeries
	if err := s.db.WithContext(ctx).First(&series, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return nil, ErrTitleRequired
	}
	if req.Slug != "" && req.Slug != series.Slug {
		slug, err := s.uniqueSeriesSlug(req.Slug, id)
		if err != nil {
			return nil, err
		}
		series.Slug = slug
	}
	series.Title = title
	series.Description = req.Description
	series.SortOrder = req.SortOrder
	if err := s.db.WithContext(ctx).Save(&series).Error; err != nil {
		return nil, err
	}
	return &vo.BlogSeriesVO{Id: series.Id, Slug: series.Slug, Title: series.Title, Description: series.Description, SortOrder: series.SortOrder}, nil
}

// DeleteSeries 删除系列（文章保留，解除关联）
func (s *Service) DeleteSeries(ctx context.Context, id int64) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&domain.BlogArticle{}).Where("series_id = ?", id).Update("series_id", 0).Error; err != nil {
			return err
		}
		res := tx.Delete(&domain.BlogSeries{}, id)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrNotFound
		}
		return nil
	})
}

func (s *Service) uniqueSeriesSlug(base string, excludeID int64) (string, error) {
	base = strings.Trim(base, "-")
	if base == "" {
		base = "series"
	}
	if len(base) > 140 {
		base = base[:140]
	}
	for i := 1; i <= 200; i++ {
		candidate := base
		if i > 1 {
			candidate = fmt.Sprintf("%s-%d", base, i)
		}
		q := s.db.Model(&domain.BlogSeries{}).Where("slug = ?", candidate)
		if excludeID > 0 {
			q = q.Where("id <> ?", excludeID)
		}
		var count int64
		if err := q.Count(&count).Error; err != nil {
			return "", err
		}
		if count == 0 {
			return candidate, nil
		}
	}
	return fmt.Sprintf("%s-%d", base, time.Now().UnixNano()), nil
}

// --- 自定义主题 ---

// ListThemes 自定义主题列表（公开与后台共用）
func (s *Service) ListThemes(ctx context.Context) ([]vo.BlogThemeVO, error) {
	var themes []domain.BlogTheme
	if err := s.db.WithContext(ctx).Order("id ASC").Find(&themes).Error; err != nil {
		return nil, err
	}
	items := make([]vo.BlogThemeVO, 0, len(themes))
	for _, t := range themes {
		items = append(items, vo.BlogThemeVO{Id: t.Id, Key: t.Key, Name: t.Name, CSS: t.CSS})
	}
	return items, nil
}

// CreateTheme 新建自定义主题
func (s *Service) CreateTheme(ctx context.Context, userID int64, req *dto.BlogThemeSaveReq) (*vo.BlogThemeVO, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, ErrTitleRequired
	}
	if err := validateThemeCSS(req.CSS); err != nil {
		return nil, err
	}
	key := s.uniqueThemeKey("custom-" + Slugify(name))
	theme := domain.BlogTheme{Key: key, Name: name, CSS: req.CSS, CreatedBy: userID}
	if err := s.db.WithContext(ctx).Create(&theme).Error; err != nil {
		return nil, err
	}
	return &vo.BlogThemeVO{Id: theme.Id, Key: theme.Key, Name: theme.Name, CSS: theme.CSS}, nil
}

// UpdateTheme 更新自定义主题
func (s *Service) UpdateTheme(ctx context.Context, id int64, req *dto.BlogThemeSaveReq) (*vo.BlogThemeVO, error) {
	var theme domain.BlogTheme
	if err := s.db.WithContext(ctx).First(&theme, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, ErrTitleRequired
	}
	if err := validateThemeCSS(req.CSS); err != nil {
		return nil, err
	}
	theme.Name = name
	theme.CSS = req.CSS
	if err := s.db.WithContext(ctx).Save(&theme).Error; err != nil {
		return nil, err
	}
	return &vo.BlogThemeVO{Id: theme.Id, Key: theme.Key, Name: theme.Name, CSS: theme.CSS}, nil
}

// DeleteTheme 删除自定义主题（文章自动回退到内置主题）
func (s *Service) DeleteTheme(ctx context.Context, id int64) error {
	res := s.db.WithContext(ctx).Delete(&domain.BlogTheme{}, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Service) uniqueThemeKey(base string) string {
	for i := 1; i <= 200; i++ {
		candidate := base
		if i > 1 {
			candidate = fmt.Sprintf("%s-%d", base, i)
		}
		var count int64
		s.db.Model(&domain.BlogTheme{}).Where("key = ?", candidate).Count(&count)
		if count == 0 {
			return candidate
		}
	}
	return fmt.Sprintf("%s-%d", base, time.Now().UnixNano())
}

func validateThemeCSS(css string) error {
	lower := strings.ToLower(css)
	if strings.Contains(lower, "@import") {
		return ErrThemeCSSInvalid
	}
	if strings.Contains(lower, "javascript:") {
		return ErrThemeCSSInvalid
	}
	return nil
}

// --- 内部工具 ---

func (s *Service) nextVersion(ctx context.Context, articleID int64) int {
	var count int64
	s.db.WithContext(ctx).Model(&domain.BlogArticleVersion{}).Where("article_id = ?", articleID).Count(&count)
	return int(count) + 1
}

func (s *Service) replaceTags(ctx context.Context, articleID int64, names []string) error {
	names = normalizeTags(names)
	if err := s.db.WithContext(ctx).Where("article_id = ?", articleID).Delete(&domain.BlogArticleTag{}).Error; err != nil {
		return err
	}
	for _, name := range names {
		tag, err := s.findOrCreateTag(ctx, name)
		if err != nil {
			return err
		}
		link := domain.BlogArticleTag{ArticleId: articleID, TagId: tag.Id}
		if err := s.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&link).Error; err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) findOrCreateTag(ctx context.Context, name string) (*domain.BlogTag, error) {
	slug := Slugify(name)
	if slug == "" {
		slug = fmt.Sprintf("tag-%d", time.Now().UnixNano())
	}
	var tag domain.BlogTag
	err := s.db.WithContext(ctx).Where("slug = ?", slug).First(&tag).Error
	if err == nil {
		return &tag, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	tag = domain.BlogTag{Slug: slug, Name: name}
	if err := s.db.WithContext(ctx).Create(&tag).Error; err != nil {
		// 并发创建冲突时回读一次
		if e := s.db.WithContext(ctx).Where("slug = ?", slug).First(&tag).Error; e == nil {
			return &tag, nil
		}
		return nil, err
	}
	return &tag, nil
}

func (s *Service) uniqueSlug(base string, excludeID int64) (string, error) {
	base = strings.Trim(base, "-")
	if base == "" {
		base = "post"
	}
	if len(base) > 140 {
		base = base[:140]
	}
	for i := 1; i <= 200; i++ {
		candidate := base
		if i > 1 {
			candidate = fmt.Sprintf("%s-%d", base, i)
		}
		// 软删除行仍占着 slug 唯一索引：必须一并计入，否则新建时会撞唯一键
		q := s.db.Unscoped().Model(&domain.BlogArticle{}).Where("slug = ?", candidate)
		if excludeID > 0 {
			q = q.Where("id <> ?", excludeID)
		}
		var count int64
		if err := q.Count(&count).Error; err != nil {
			return "", err
		}
		if count == 0 {
			return candidate, nil
		}
	}
	return fmt.Sprintf("%s-%d", base, time.Now().UnixNano()), nil
}

func (s *Service) toBriefList(records []domain.BlogArticle, admin bool) []vo.BlogArticleBriefVO {
	if len(records) == 0 {
		return []vo.BlogArticleBriefVO{}
	}
	tagMap := s.loadTags(records)
	seriesMap := s.loadSeries(records)

	items := make([]vo.BlogArticleBriefVO, 0, len(records))
	for _, a := range records {
		item := vo.BlogArticleBriefVO{
			Id:             a.Id,
			Slug:           a.Slug,
			Title:          a.Title,
			Summary:        a.Summary,
			CoverURL:       s.resolveCoverURL(a.CoverURL),
			ThemeKey:       a.ThemeKey,
			PublishedAt:    a.PublishedAt,
			ReadingMinutes: a.ReadingMinutes,
			WordCount:      a.WordCount,
			Views:          a.Views,
			Tags:           tagMap[a.Id],
			Series:         seriesMap[a.SeriesId],
			Featured:       a.Featured,
			AiGenerated:    a.AiGenerated,
			SourceType:     a.SourceType,
			UpdateTime:     a.UpdateTime,
		}
		if admin {
			item.Status = a.Status
			item.Visibility = a.Visibility
		}
		items = append(items, item)
	}
	return items
}

func (s *Service) toDetailVO(a domain.BlogArticle, admin bool) *vo.BlogArticleVO {
	detail := &vo.BlogArticleVO{
		BlogArticleBriefVO: vo.BlogArticleBriefVO{
			Id:             a.Id,
			Slug:           a.Slug,
			Title:          a.Title,
			Summary:        a.Summary,
			CoverURL:       s.resolveCoverURL(a.CoverURL),
			ThemeKey:       a.ThemeKey,
			PublishedAt:    a.PublishedAt,
			ReadingMinutes: a.ReadingMinutes,
			WordCount:      a.WordCount,
			Views:          a.Views,
			Tags:           []vo.BlogTagVO{},
			Featured:       a.Featured,
			AiGenerated:    a.AiGenerated,
			SourceType:     a.SourceType,
		},
		ContentMD:    s.presignContent(a.ContentMD),
		AiImageStyle: a.AiImageStyle,
		CodeTheme:    a.CodeTheme,
		SeriesID:     a.SeriesId,
		SeriesOrder:  a.SeriesOrder,
		AllowIngest:  a.AllowIngest,
		CreateTime:   a.CreateTime,
		UpdateTime:   a.UpdateTime,
	}
	if admin {
		detail.Status = a.Status
		detail.Visibility = a.Visibility
	}
	if a.SeriesId > 0 {
		var series domain.BlogSeries
		if err := s.db.First(&series, a.SeriesId).Error; err == nil {
			detail.Series = &vo.BlogSeriesBriefVO{Id: series.Id, Slug: series.Slug, Title: series.Title}
		}
	}
	if tags := s.loadTags([]domain.BlogArticle{a}); tags[a.Id] != nil {
		detail.Tags = tags[a.Id]
	}
	detail.RelatedWiki, detail.RelatedPosts = s.loadRelated(context.Background(), a.Id)
	detail.Backlinks = s.loadBacklinks(context.Background(), a.Slug, a.Id)
	return detail
}

func (s *Service) loadTags(records []domain.BlogArticle) map[int64][]vo.BlogTagVO {
	result := make(map[int64][]vo.BlogTagVO)
	if len(records) == 0 {
		return result
	}
	ids := make([]int64, 0, len(records))
	for _, r := range records {
		ids = append(ids, r.Id)
	}
	var rows []struct {
		ArticleId int64  `gorm:"column:article_id"`
		Id        int64  `gorm:"column:id"`
		Slug      string `gorm:"column:slug"`
		Name      string `gorm:"column:name"`
	}
	err := s.db.Table("blog_article_tags AS bat").
		Select("bat.article_id, bt.id, bt.slug, bt.name").
		Joins("JOIN blog_tags AS bt ON bt.id = bat.tag_id").
		Where("bat.article_id IN ?", ids).
		Order("bt.id ASC").
		Scan(&rows).Error
	if err != nil {
		return result
	}
	for _, r := range rows {
		result[r.ArticleId] = append(result[r.ArticleId], vo.BlogTagVO{Id: r.Id, Slug: r.Slug, Name: r.Name})
	}
	return result
}

func (s *Service) loadSeries(records []domain.BlogArticle) map[int64]*vo.BlogSeriesBriefVO {
	result := make(map[int64]*vo.BlogSeriesBriefVO)
	ids := make([]int64, 0)
	seen := make(map[int64]bool)
	for _, r := range records {
		if r.SeriesId > 0 && !seen[r.SeriesId] {
			seen[r.SeriesId] = true
			ids = append(ids, r.SeriesId)
		}
	}
	if len(ids) == 0 {
		return result
	}
	var list []domain.BlogSeries
	if err := s.db.Where("id IN ?", ids).Find(&list).Error; err != nil {
		return result
	}
	for _, s := range list {
		result[s.Id] = &vo.BlogSeriesBriefVO{Id: s.Id, Slug: s.Slug, Title: s.Title}
	}
	return result
}

func normalizePage(pageNum, pageSize, defaultSize int) (int, int) {
	if pageNum <= 0 {
		pageNum = 1
	}
	if pageSize <= 0 {
		pageSize = defaultSize
	}
	if pageSize > 50 {
		pageSize = 50
	}
	return pageNum, pageSize
}

func normalizeVisibility(v string) (string, error) {
	switch v {
	case "", domain.BlogVisibilityPublic:
		return domain.BlogVisibilityPublic, nil
	case domain.BlogVisibilityPrivate:
		return domain.BlogVisibilityPrivate, nil
	case domain.BlogVisibilityPassword:
		return domain.BlogVisibilityPassword, nil
	default:
		return "", ErrVisibilityInvalid
	}
}

func normalizeTags(names []string) []string {
	result := make([]string, 0, len(names))
	seen := make(map[string]bool)
	for _, name := range names {
		name = strings.TrimSpace(name)
		if name == "" || seen[name] {
			continue
		}
		seen[name] = true
		result = append(result, name)
		if len(result) >= 8 {
			break
		}
	}
	return result
}

func slugOrTitle(slug, title string) string {
	if strings.TrimSpace(slug) != "" {
		return Slugify(slug)
	}
	return Slugify(title)
}

var slugCleaner = regexp.MustCompile(`-{2,}`)

// Slugify 生成 URL 友好的拼音 slug（中文转拼音，其他字符转连字符）
func Slugify(input string) string {
	args := pinyin.NewArgs()
	args.Style = pinyin.Normal
	var b strings.Builder
	lastDash := true
	for _, r := range input {
		switch {
		case unicode.Is(unicode.Han, r):
			py := pinyin.Pinyin(string(r), args)
			if len(py) > 0 && len(py[0]) > 0 {
				b.WriteString(py[0][0])
				lastDash = false
			}
		case (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9'):
			b.WriteRune(unicode.ToLower(r))
			lastDash = false
		default:
			if !lastDash {
				b.WriteByte('-')
				lastDash = true
			}
		}
	}
	slug := strings.Trim(slugCleaner.ReplaceAllString(b.String(), "-"), "-")
	return slug
}

// countWords 估算字数：中文按字符、英文按词
func countWords(content string) int {
	cjk, words := 0, 0
	inWord := false
	for _, r := range content {
		switch {
		case unicode.Is(unicode.Han, r):
			cjk++
			inWord = false
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			if !inWord {
				words++
				inWord = true
			}
		default:
			inWord = false
		}
	}
	return cjk + words
}

func readingMinutes(words int) int {
	m := words / 400
	if m < 1 {
		m = 1
	}
	return m
}

func hashIP(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:8])
}

func escapeLike(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "%", "\\%")
	s = strings.ReplaceAll(s, "_", "\\_")
	return s
}
