package blog

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"regexp"
	"strings"

	"gorm.io/gorm"

	"txing-ai/internal/domain"
	wikisvc "txing-ai/internal/service/wiki"
	"txing-ai/internal/vo"
)

// 博客双链语法：[[slug]] / [[wiki:slug]] / [[post:slug]]，可选 |显示文字
var blogLinkPattern = regexp.MustCompile(`\[\[(?:([a-z]+):)?([0-9a-z][0-9a-z-]*)(?:\|([^\]]*))?\]\]`)

var (
	ErrIngestNotAllowed = errors.New("仅已发布且公开的文章可汇入知识库")
	ErrIngestForbidden  = errors.New("文章未开启知识库汇入")
)

func parseBlogLinks(markdown string) []domain.BlogLink {
	matches := blogLinkPattern.FindAllStringSubmatch(markdown, -1)
	links := make([]domain.BlogLink, 0, len(matches))
	seen := make(map[string]bool)
	for _, m := range matches {
		targetType := domain.BlogLinkTargetWiki
		if m[1] == "post" {
			targetType = domain.BlogLinkTargetPost
		} else if m[1] != "" && m[1] != "wiki" {
			continue
		}
		slug := m[2]
		key := targetType + ":" + slug
		if seen[key] {
			continue
		}
		seen[key] = true
		links = append(links, domain.BlogLink{
			TargetType: targetType,
			TargetSlug: slug,
			AnchorText: strings.TrimSpace(m[3]),
		})
	}
	return links
}

// rebuildLinks 保存文章时全量重建双链关系
func (s *Service) rebuildLinks(ctx context.Context, articleID int64, markdown string) error {
	links := parseBlogLinks(markdown)
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 双链是派生数据，直接物理删除，避免软删除行随保存次数累积
		if err := tx.Unscoped().Where("article_id = ?", articleID).Delete(&domain.BlogLink{}).Error; err != nil {
			return err
		}
		for i := range links {
			links[i].ArticleId = articleID
		}
		if len(links) == 0 {
			return nil
		}
		return tx.Create(&links).Error
	})
}

// loadBacklinks 找出正文里引用了当前文章的其他公开文章（入链）。
func (s *Service) loadBacklinks(ctx context.Context, slug string, articleID int64) []vo.BlogRelatedPostVO {
	if slug == "" || articleID <= 0 {
		return nil
	}
	var links []domain.BlogLink
	if err := s.db.WithContext(ctx).
		Where("target_type = ? AND target_slug = ? AND article_id <> ?", domain.BlogLinkTargetPost, slug, articleID).
		Limit(20).
		Find(&links).Error; err != nil || len(links) == 0 {
		return nil
	}
	seen := make(map[int64]bool, len(links))
	ids := make([]int64, 0, len(links))
	for _, link := range links {
		if seen[link.ArticleId] {
			continue
		}
		seen[link.ArticleId] = true
		ids = append(ids, link.ArticleId)
	}
	var articles []domain.BlogArticle
	if err := s.db.WithContext(ctx).
		Where("id IN ? AND status = ? AND visibility = ?", ids, domain.BlogStatusPublished, domain.BlogVisibilityPublic).
		Limit(6).
		Find(&articles).Error; err != nil {
		return nil
	}
	out := make([]vo.BlogRelatedPostVO, 0, len(articles))
	for _, a := range articles {
		out = append(out, vo.BlogRelatedPostVO{Slug: a.Slug, Title: a.Title})
	}
	return out
}

// loadRelated 加载文章关联的知识页与博客文章。
// 知识页关联 = 人工双链（正文 [[wiki:slug]]，表达"引用"语义，优先展示）
// ∪ 自动溯源（source_refs 含本文来源的已发布知识页，表达"由本文编译而来"）。
func (s *Service) loadRelated(ctx context.Context, articleID int64) ([]vo.BlogRelatedWikiVO, []vo.BlogRelatedPostVO) {
	relatedWiki := make([]vo.BlogRelatedWikiVO, 0, 8)
	linkedSlugs := make(map[string]bool)

	var links []domain.BlogLink
	if err := s.db.WithContext(ctx).Where("article_id = ?", articleID).Find(&links).Error; err != nil {
		links = nil // 双链查询失败不阻断溯源关联
	}
	wikiSlugs := make([]string, 0)
	postSlugs := make([]string, 0)
	for _, link := range links {
		switch link.TargetType {
		case domain.BlogLinkTargetWiki:
			wikiSlugs = append(wikiSlugs, link.TargetSlug)
		case domain.BlogLinkTargetPost:
			postSlugs = append(postSlugs, link.TargetSlug)
		}
	}

	if len(wikiSlugs) > 0 {
		kbID, _ := wikisvc.ResolveKBID(ctx, s.db, wikisvc.BlogKBKey())
		var pages []domain.WikiPage
		if err := s.db.WithContext(ctx).
			Where("kb_id = ? AND slug IN ? AND status = ?", kbID, wikiSlugs, domain.WikiPageStatusPublished).
			Limit(8).
			Find(&pages).Error; err == nil {
			for _, page := range pages {
				linkedSlugs[page.Slug] = true
				relatedWiki = append(relatedWiki, vo.BlogRelatedWikiVO{
					Slug: page.Slug, Title: page.Title, Summary: page.Summary,
				})
			}
		}
	}

	// 自动溯源补充（查得失败/为空都静默，人工双链仍可用）
	if autoPages, err := s.publishedWikisDerivedFromArticle(ctx, articleID); err == nil && len(autoPages) > 0 {
		for _, page := range autoPages {
			if linkedSlugs[page.Slug] {
				continue
			}
			relatedWiki = append(relatedWiki, vo.BlogRelatedWikiVO{
				Slug: page.Slug, Title: page.Title, Summary: page.Summary,
			})
		}
	}
	if len(relatedWiki) > 8 {
		relatedWiki = relatedWiki[:8]
	}

	var relatedPosts []vo.BlogRelatedPostVO
	if len(postSlugs) > 0 {
		var articles []domain.BlogArticle
		if err := s.db.WithContext(ctx).
			Where("slug IN ? AND status = ? AND visibility = ? AND id <> ?",
				postSlugs, domain.BlogStatusPublished, domain.BlogVisibilityPublic, articleID).
			Limit(8).
			Find(&articles).Error; err == nil {
			for _, article := range articles {
				relatedPosts = append(relatedPosts, vo.BlogRelatedPostVO{Slug: article.Slug, Title: article.Title})
			}
		}
	}
	return relatedWiki, relatedPosts
}

// publishedWikisDerivedFromArticle 自动溯源反查：本文登记为 blog 来源后，
// 公开博客知识库中哪些已发布知识页的 source_refs 包含该来源（即由本文编译/更新而来）。
// source_refs 是 JSON 数组，页面量级小，全量取回后在 Go 内过滤，避免多条件 JSON_CONTAINS 拼 OR。
func (s *Service) publishedWikisDerivedFromArticle(ctx context.Context, articleID int64) ([]domain.WikiPage, error) {
	kbID, err := wikisvc.ResolveKBID(ctx, s.db, wikisvc.BlogKBKey())
	if err != nil || kbID <= 0 {
		return nil, err
	}
	var srcIDs []int64
	if err := s.db.WithContext(ctx).Model(&domain.WikiSource{}).
		Where("kb_id = ? AND source_type = ? AND source_ref_id = ?", kbID, domain.WikiSourceTypeBlog, articleID).
		Pluck("id", &srcIDs).Error; err != nil {
		return nil, err
	}
	if len(srcIDs) == 0 {
		return nil, nil
	}
	var rows []struct {
		Id         int64
		Slug       string
		Title      string
		PageType   string
		Summary    string
		SourceRefs *string `gorm:"column:source_refs"`
	}
	if err := s.db.WithContext(ctx).Model(&domain.WikiPage{}).
		Select("id, slug, title, page_type, summary, source_refs").
		Where("kb_id = ? AND status = ?", kbID, domain.WikiPageStatusPublished).
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	wanted := make(map[int64]struct{}, len(srcIDs))
	for _, id := range srcIDs {
		wanted[id] = struct{}{}
	}
	out := make([]domain.WikiPage, 0, len(rows))
	seen := make(map[string]bool, len(rows))
	for _, r := range rows {
		if r.SourceRefs == nil || *r.SourceRefs == "" || *r.SourceRefs == "null" || seen[r.Slug] {
			continue
		}
		var refs []domain.WikiSourceRef
		if err := json.Unmarshal([]byte(*r.SourceRefs), &refs); err != nil {
			continue // 单条脏数据跳过，不拖垮整页
		}
		for _, ref := range refs {
			if _, ok := wanted[ref.SourceId]; ok {
				seen[r.Slug] = true
				out = append(out, domain.WikiPage{
					BaseModel: domain.BaseModel{Id: r.Id},
					Slug:      r.Slug, Title: r.Title, PageType: r.PageType, Summary: r.Summary,
				})
				break
			}
		}
	}
	return out, nil
}

// ArticlesByWikiSlug 反向查询与某个知识页相关的文章（公开 wiki 详情与后台共用）。
// 关联 = 人工双链（文章正文 [[wiki:slug]] 引用了本页，优先）∪ 自动溯源（本页由哪些文章编译而来）。
func (s *Service) ArticlesByWikiSlug(ctx context.Context, slug string) ([]vo.BlogArticleBriefVO, error) {
	linkedIDs := make([]int64, 0, 8)
	var links []domain.BlogLink
	if err := s.db.WithContext(ctx).
		Where("target_type = ? AND target_slug = ?", domain.BlogLinkTargetWiki, slug).
		Limit(50).
		Find(&links).Error; err != nil {
		return nil, err
	}
	seen := make(map[int64]bool, len(links))
	for _, link := range links {
		if !seen[link.ArticleId] {
			seen[link.ArticleId] = true
			linkedIDs = append(linkedIDs, link.ArticleId)
		}
	}

	// 自动溯源：知识页 source_refs → blog 来源 → 文章（人工双链优先，合并去重）
	if sourceArticleIDs, err := s.articleIDsDerivedFromWikiPage(ctx, slug); err == nil {
		for _, id := range sourceArticleIDs {
			if !seen[id] {
				seen[id] = true
				linkedIDs = append(linkedIDs, id)
			}
		}
	}
	if len(linkedIDs) == 0 {
		return []vo.BlogArticleBriefVO{}, nil
	}
	var articles []domain.BlogArticle
	if err := s.db.WithContext(ctx).
		Where("id IN ? AND status = ? AND visibility = ?", linkedIDs, domain.BlogStatusPublished, domain.BlogVisibilityPublic).
		Order("published_at DESC").
		Find(&articles).Error; err != nil {
		return nil, err
	}
	return s.toBriefList(articles, false), nil
}

// articleIDsDerivedFromWikiPage 自动溯源：读取知识页（公开博客知识库）的 source_refs，
// 解析其中的 blog 来源并返回对应文章 ID。解析失败返回空（调用方静默降级为纯人工双链）。
func (s *Service) articleIDsDerivedFromWikiPage(ctx context.Context, slug string) ([]int64, error) {
	kbID, err := wikisvc.ResolveKBID(ctx, s.db, wikisvc.BlogKBKey())
	if err != nil || kbID <= 0 {
		return nil, err
	}
	var refRow struct {
		SourceRefs *string `gorm:"column:source_refs"`
	}
	if err := s.db.WithContext(ctx).Model(&domain.WikiPage{}).
		Select("source_refs").
		Where("kb_id = ? AND slug = ? AND status = ?", kbID, slug, domain.WikiPageStatusPublished).
		Scan(&refRow).Error; err != nil {
		return nil, err
	}
	if refRow.SourceRefs == nil || *refRow.SourceRefs == "" || *refRow.SourceRefs == "null" {
		return nil, nil
	}
	var refs []domain.WikiSourceRef
	if err := json.Unmarshal([]byte(*refRow.SourceRefs), &refs); err != nil || len(refs) == 0 {
		return nil, nil
	}
	sourceIDs := make([]int64, 0, len(refs))
	for _, ref := range refs {
		sourceIDs = append(sourceIDs, ref.SourceId)
	}
	var articleIDs []int64
	if err := s.db.WithContext(ctx).Model(&domain.WikiSource{}).
		Where("id IN ? AND source_type = ?", sourceIDs, domain.WikiSourceTypeBlog).
		Distinct().
		Pluck("source_ref_id", &articleIDs).Error; err != nil {
		return nil, err
	}
	return articleIDs, nil
}

// articleHasPublishedWikiPages 本文章的来源是否仍支撑着已发布知识页
// （文章曾被删除/下线联动后页面全部归档时为 false，重新汇入应触发编译恢复）
func (s *Service) articleHasPublishedWikiPages(ctx context.Context, kbID, articleID int64) bool {
	var srcIDs []int64
	if err := s.db.WithContext(ctx).Model(&domain.WikiSource{}).
		Where("kb_id = ? AND source_type = ? AND source_ref_id = ?", kbID, domain.WikiSourceTypeBlog, articleID).
		Pluck("id", &srcIDs).Error; err != nil || len(srcIDs) == 0 {
		return false
	}
	sourceSet := make(map[int64]struct{}, len(srcIDs))
	for _, id := range srcIDs {
		sourceSet[id] = struct{}{}
	}
	var rows []draftRefRow
	if err := s.db.WithContext(ctx).
		Model(&domain.WikiPage{}).
		Select("source_refs").
		Where("kb_id = ? AND status = ?", kbID, domain.WikiPageStatusPublished).
		Scan(&rows).Error; err != nil {
		return false
	}
	for _, row := range rows {
		if row.SourceRefs == nil || *row.SourceRefs == "" || *row.SourceRefs == "null" {
			continue
		}
		var refs []domain.WikiSourceRef
		if err := json.Unmarshal([]byte(*row.SourceRefs), &refs); err != nil {
			continue
		}
		for _, ref := range refs {
			if _, hit := sourceSet[ref.SourceId]; hit {
				return true
			}
		}
	}
	return false
}

// CreateWikiSourceForArticle 创建博客来源登记；skipped=true 表示内容未变化无需重复汇入
func (s *Service) CreateWikiSourceForArticle(ctx context.Context, articleID int64) (*domain.WikiSource, bool, error) {
	var article domain.BlogArticle
	if err := s.db.WithContext(ctx).First(&article, articleID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, false, ErrNotFound
		}
		return nil, false, err
	}
	if article.Status != domain.BlogStatusPublished || article.Visibility != domain.BlogVisibilityPublic {
		return nil, false, ErrIngestNotAllowed
	}
	if !article.AllowIngest {
		return nil, false, ErrIngestForbidden
	}

	sum := sha256.Sum256([]byte(article.ContentMD))
	hash := hex.EncodeToString(sum[:])

	kbID, err := wikisvc.ResolveKBID(ctx, s.db, wikisvc.BlogKBKey())
	if err != nil {
		return nil, false, err
	}

	var existing domain.WikiSource
	err = s.db.WithContext(ctx).
		Where("kb_id = ? AND source_type = ? AND source_ref_id = ? AND content_hash = ? AND status <> ?",
			kbID, domain.WikiSourceTypeBlog, article.Id, hash, domain.WikiSourceStatusFailed).
		Order("id DESC").
		First(&existing).Error
	if err == nil && s.articleHasPublishedWikiPages(ctx, kbID, article.Id) {
		// 同 hash 且其来源仍支撑着已发布页 → 内容未变化，跳过。
		// 页面已全部下线（文章曾被删除/下线后恢复）时不跳过：重新编译以恢复知识页。
		return &existing, true, nil
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, false, err
	}

	src := &domain.WikiSource{
		KBID:        kbID,
		Title:       article.Title,
		SourceType:  domain.WikiSourceTypeBlog,
		SourceRefId: article.Id,
		ContentHash: hash,
		Status:      domain.WikiSourceStatusPending,
	}
	if err := s.db.WithContext(ctx).Create(src).Error; err != nil {
		return nil, false, err
	}
	return src, false, nil
}
