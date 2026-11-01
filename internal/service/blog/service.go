package blog

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/mozillazg/go-pinyin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"txing-ai/internal/domain"
	"txing-ai/internal/dto"
	"txing-ai/internal/utils"
	"txing-ai/internal/utils/page"
	"txing-ai/internal/vo"
)

// 常见业务错误
var (
	ErrNotFound          = errors.New("文章不存在")
	ErrPasswordRequired  = errors.New("密码文章必须设置访问密码")
	ErrVisibilityInvalid = errors.New("可见性取值不合法")
	ErrTitleRequired     = errors.New("标题不能为空")
)

// Service 博客业务逻辑
type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{db: db}
}

// --- 公开读 ---

// ListPublic 公开文章列表
func (s *Service) ListPublic(ctx context.Context, req *dto.BlogListReq) (*page.PageVo[vo.BlogArticleBriefVO], error) {
	pageNum, pageSize := normalizePage(req.Page, req.PageSize, 10)

	q := s.db.WithContext(ctx).Model(&domain.BlogArticle{}).
		Where("status = ? AND visibility = ?", domain.BlogStatusPublished, domain.BlogVisibilityPublic)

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
		q = q.Where("published_at >= ? AND published_at < ?", start, start.AddDate(1, 0, 0))
	}
	if kw := strings.TrimSpace(req.Keyword); kw != "" {
		like := "%" + escapeLike(kw) + "%"
		q = q.Where("(title LIKE ? OR summary LIKE ? OR content_md LIKE ?)", like, like, like)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, err
	}

	var records []domain.BlogArticle
	if err := q.Order("published_at DESC, id DESC").
		Limit(pageSize).Offset((pageNum - 1) * pageSize).
		Find(&records).Error; err != nil {
		return nil, err
	}

	items := s.toBriefList(records)
	return &page.PageVo[vo.BlogArticleBriefVO]{
		Total:   total,
		Page:    pageNum,
		Limit:   pageSize,
		Records: items,
	}, nil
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

// RecordViewBySlug 按 slug 记录一次公开文章阅读
func (s *Service) RecordViewBySlug(ctx context.Context, slug, ip string) error {
	var article domain.BlogArticle
	err := s.db.WithContext(ctx).
		Where("slug = ? AND status = ? AND visibility = ?", slug, domain.BlogStatusPublished, domain.BlogVisibilityPublic).
		First(&article).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrNotFound
	}
	if err != nil {
		return err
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
		Where("bt.delete_time IS NULL AND a.delete_time IS NULL AND a.status = ? AND a.visibility = ?",
			domain.BlogStatusPublished, domain.BlogVisibilityPublic).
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
		Joins("LEFT JOIN blog_articles AS a ON a.series_id = bs.id AND a.delete_time IS NULL AND a.status = ? AND a.visibility = ?",
			domain.BlogStatusPublished, domain.BlogVisibilityPublic).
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
		Where("delete_time IS NULL AND status = ? AND visibility = ? AND published_at IS NOT NULL",
			domain.BlogStatusPublished, domain.BlogVisibilityPublic).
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

	return &page.PageVo[vo.BlogArticleBriefVO]{
		Total:   total,
		Page:    pageNum,
		Limit:   pageSize,
		Records: s.toBriefList(records),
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

	wordCount := countWords(req.ContentMD)
	article := domain.BlogArticle{
		AuthorId:       authorID,
		Slug:           slug,
		Title:          strings.TrimSpace(req.Title),
		Summary:        req.Summary,
		CoverURL:       req.CoverURL,
		ContentMD:      req.ContentMD,
		Status:         domain.BlogStatusDraft,
		Visibility:     visibility,
		SeriesId:       req.SeriesID,
		SeriesOrder:    req.SeriesOrder,
		ThemeKey:       req.ThemeKey,
		AllowIngest:    req.AllowIngest,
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

	visibility, err := normalizeVisibility(req.Visibility)
	if err != nil {
		return nil, err
	}
	if visibility == domain.BlogVisibilityPassword && req.Password == "" && article.PasswordHash == "" {
		return nil, ErrPasswordRequired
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
	article.CoverURL = req.CoverURL
	article.ContentMD = req.ContentMD
	article.Visibility = visibility
	article.SeriesId = req.SeriesID
	article.SeriesOrder = req.SeriesOrder
	article.ThemeKey = req.ThemeKey
	article.AllowIngest = req.AllowIngest
	article.WordCount = countWords(req.ContentMD)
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
	return s.toDetailVO(article, true), nil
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
	return s.toDetailVO(article, true), nil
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
		q := s.db.Model(&domain.BlogArticle{}).Where("slug = ?", candidate)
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

func (s *Service) toBriefList(records []domain.BlogArticle) []vo.BlogArticleBriefVO {
	if len(records) == 0 {
		return []vo.BlogArticleBriefVO{}
	}
	tagMap := s.loadTags(records)
	seriesMap := s.loadSeries(records)

	items := make([]vo.BlogArticleBriefVO, 0, len(records))
	for _, a := range records {
		items = append(items, vo.BlogArticleBriefVO{
			Id:             a.Id,
			Slug:           a.Slug,
			Title:          a.Title,
			Summary:        a.Summary,
			CoverURL:       a.CoverURL,
			ThemeKey:       a.ThemeKey,
			PublishedAt:    a.PublishedAt,
			ReadingMinutes: a.ReadingMinutes,
			WordCount:      a.WordCount,
			Views:          a.Views,
			Tags:           tagMap[a.Id],
			Series:         seriesMap[a.SeriesId],
		})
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
			CoverURL:       a.CoverURL,
			ThemeKey:       a.ThemeKey,
			PublishedAt:    a.PublishedAt,
			ReadingMinutes: a.ReadingMinutes,
			WordCount:      a.WordCount,
			Views:          a.Views,
			Tags:           []vo.BlogTagVO{},
		},
		ContentMD:   a.ContentMD,
		SeriesID:    a.SeriesId,
		SeriesOrder: a.SeriesOrder,
		AllowIngest: a.AllowIngest,
		CreateTime:  a.CreateTime,
		UpdateTime:  a.UpdateTime,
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
