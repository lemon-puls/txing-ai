package blog

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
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

// loadRelated 加载文章关联的知识页与博客文章
func (s *Service) loadRelated(ctx context.Context, articleID int64) ([]vo.BlogRelatedWikiVO, []vo.BlogRelatedPostVO) {
	var links []domain.BlogLink
	if err := s.db.WithContext(ctx).Where("article_id = ?", articleID).Find(&links).Error; err != nil || len(links) == 0 {
		return nil, nil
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

	var relatedWiki []vo.BlogRelatedWikiVO
	if len(wikiSlugs) > 0 {
		kbID, _ := wikisvc.ResolveKBID(ctx, s.db, wikisvc.BlogKBKey())
		var pages []domain.WikiPage
		if err := s.db.WithContext(ctx).
			Where("kb_id = ? AND slug IN ? AND status = ?", kbID, wikiSlugs, domain.WikiPageStatusPublished).
			Limit(8).
			Find(&pages).Error; err == nil {
			for _, page := range pages {
				relatedWiki = append(relatedWiki, vo.BlogRelatedWikiVO{
					Slug: page.Slug, Title: page.Title, Summary: page.Summary,
				})
			}
		}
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

// ArticlesByWikiSlug 反向查询引用了某个知识页的文章（wiki 后台展示用）
func (s *Service) ArticlesByWikiSlug(ctx context.Context, slug string) ([]vo.BlogArticleBriefVO, error) {
	var links []domain.BlogLink
	if err := s.db.WithContext(ctx).
		Where("target_type = ? AND target_slug = ?", domain.BlogLinkTargetWiki, slug).
		Limit(50).
		Find(&links).Error; err != nil {
		return nil, err
	}
	if len(links) == 0 {
		return []vo.BlogArticleBriefVO{}, nil
	}
	ids := make([]int64, 0, len(links))
	seen := make(map[int64]bool)
	for _, link := range links {
		if !seen[link.ArticleId] {
			seen[link.ArticleId] = true
			ids = append(ids, link.ArticleId)
		}
	}
	var articles []domain.BlogArticle
	if err := s.db.WithContext(ctx).
		Where("id IN ? AND status = ? AND visibility = ?", ids, domain.BlogStatusPublished, domain.BlogVisibilityPublic).
		Order("published_at DESC").
		Find(&articles).Error; err != nil {
		return nil, err
	}
	return s.toBriefList(articles, false), nil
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
	if err == nil {
		return &existing, true, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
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
