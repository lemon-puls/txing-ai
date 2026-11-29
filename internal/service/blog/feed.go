package blog

import (
	"context"
	"html"
	"strings"
	"time"

	"github.com/gorilla/feeds"

	"txing-ai/internal/domain"
	wikisvc "txing-ai/internal/service/wiki"
	"txing-ai/internal/vo"
)

// RSS 生成全文 RSS（仅公开已发布文章；AI 生成的热点日报不进订阅流）
func (s *Service) RSS(ctx context.Context, siteURL string) (string, error) {
	var articles []domain.BlogArticle
	if err := s.db.WithContext(ctx).
		Where("status = ? AND visibility = ? AND ai_generated = ?",
			domain.BlogStatusPublished, domain.BlogVisibilityPublic, false).
		Order("published_at DESC, id DESC").
		Limit(20).
		Find(&articles).Error; err != nil {
		return "", err
	}

	feed := &feeds.Feed{
		Title:       "Txing AI 博客",
		Link:        &feeds.Link{Href: strings.TrimRight(siteURL, "/") + "/blog"},
		Description: "AI 原生写作、知识沉淀与阅读伴侣",
		Created:     time.Now(),
		Updated:     time.Now(),
	}

	for _, a := range articles {
		// 正文图片以稳定地址入库，进 RSS 前现签，避免订阅端拿到过期链接
		content := s.presignContent(a.ContentHTML)
		if content == "" {
			rendered, err := renderMarkdownHTML(s.presignContent(a.ContentMD))
			if err == nil {
				content = rendered
			}
		}
		item := &feeds.Item{
			Title:       a.Title,
			Link:        &feeds.Link{Href: strings.TrimRight(siteURL, "/") + "/blog/" + a.Slug},
			Description: a.Summary,
			Content:     content,
			Updated:     a.UpdateTime,
		}
		if a.PublishedAt != nil {
			item.Created = *a.PublishedAt
		}
		feed.Add(item)
	}
	return feed.ToRss()
}

// Sitemap 生成站点地图（仅公开页面）
func (s *Service) Sitemap(ctx context.Context, siteURL string) (string, error) {
	base := strings.TrimRight(siteURL, "/")

	var articles []domain.BlogArticle
	if err := s.db.WithContext(ctx).
		Select("slug, update_time, published_at").
		Where("status = ? AND visibility = ? AND ai_generated = ?",
			domain.BlogStatusPublished, domain.BlogVisibilityPublic, false).
		Order("published_at DESC, id DESC").
		Find(&articles).Error; err != nil {
		return "", err
	}
	var series []domain.BlogSeries
	if err := s.db.WithContext(ctx).Find(&series).Error; err != nil {
		return "", err
	}
	var tags []domain.BlogTag
	if err := s.db.WithContext(ctx).Find(&tags).Error; err != nil {
		return "", err
	}

	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>`)
	b.WriteString("\n")
	b.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`)
	b.WriteString("\n")

	writeURL := func(loc string, lastmod time.Time) {
		b.WriteString("  <url><loc>")
		b.WriteString(html.EscapeString(loc))
		b.WriteString("</loc>")
		if !lastmod.IsZero() {
			b.WriteString("<lastmod>")
			b.WriteString(lastmod.Format("2006-01-02"))
			b.WriteString("</lastmod>")
		}
		b.WriteString("</url>\n")
	}

	now := time.Now()
	writeURL(base+"/blog", now)
	writeURL(base+"/blog/archive", now)
	for _, item := range series {
		writeURL(base+"/blog/series/"+item.Slug, item.UpdateTime)
	}
	for _, tag := range tags {
		writeURL(base+"/blog/tags/"+tag.Slug, tag.UpdateTime)
	}
	for _, a := range articles {
		lastmod := a.UpdateTime
		if lastmod.IsZero() && a.PublishedAt != nil {
			lastmod = *a.PublishedAt
		}
		writeURL(base+"/blog/"+a.Slug, lastmod)
	}

	// 公开知识库页：与 /wiki 页面展示范围一致（blog 库 + 已发布）
	if kbID, err := wikisvc.ResolveKBID(ctx, s.db, wikisvc.BlogKBKey()); err == nil && kbID > 0 {
		var pages []domain.WikiPage
		if err := s.db.WithContext(ctx).
			Select("slug, update_time").
			Where("kb_id = ? AND status = ?", kbID, domain.WikiPageStatusPublished).
			Find(&pages).Error; err == nil && len(pages) > 0 {
			writeURL(base+"/wiki", now)
			for _, p := range pages {
				writeURL(base+"/wiki/"+p.Slug, p.UpdateTime)
			}
		}
	}

	b.WriteString("</urlset>")
	return b.String(), nil
}

// StatsOverview 管理端总览统计
func (s *Service) StatsOverview(ctx context.Context) (*vo.BlogStatsOverviewVO, error) {
	var overview vo.BlogStatsOverviewVO
	db := s.db.WithContext(ctx)

	if err := db.Model(&domain.BlogArticle{}).Count(&overview.TotalArticles).Error; err != nil {
		return nil, err
	}
	if err := db.Model(&domain.BlogArticle{}).Where("status = ?", domain.BlogStatusPublished).Count(&overview.Published).Error; err != nil {
		return nil, err
	}
	if err := db.Model(&domain.BlogArticle{}).Where("status = ?", domain.BlogStatusDraft).Count(&overview.Drafts).Error; err != nil {
		return nil, err
	}
	if err := db.Model(&domain.BlogArticle{}).Where("status = ?", domain.BlogStatusArchived).Count(&overview.Archived).Error; err != nil {
		return nil, err
	}
	if err := db.Model(&domain.BlogArticle{}).Select("COALESCE(SUM(views), 0)").Scan(&overview.TotalViews).Error; err != nil {
		return nil, err
	}
	if err := db.Model(&domain.BlogQALog{}).Count(&overview.QACount).Error; err != nil {
		return nil, err
	}
	since := time.Now().AddDate(0, 0, -6).Format("2006-01-02")
	if err := db.Model(&domain.BlogView{}).Where("viewed_date >= ?", since).Count(&overview.ViewsLast7Days).Error; err != nil {
		return nil, err
	}
	return &overview, nil
}

// ViewsTrend 每日阅读趋势（blog_views 已按 IP+日期去重，这里只做按天聚合与补零）
func (s *Service) ViewsTrend(ctx context.Context, days int) ([]vo.BlogViewsTrendPointVO, error) {
	if days <= 0 || days > 180 {
		days = 30
	}
	start := time.Now().AddDate(0, 0, -(days - 1))
	from := start.Format("2006-01-02")

	type row struct {
		Date  string
		Views int64
	}
	var rows []row
	if err := s.db.WithContext(ctx).Model(&domain.BlogView{}).
		Select("DATE_FORMAT(viewed_date, '%Y-%m-%d') AS date, COUNT(*) AS views").
		Where("viewed_date >= ?", from).
		Group("date").
		Scan(&rows).Error; err != nil {
		return nil, err
	}

	counts := make(map[string]int64, len(rows))
	for _, r := range rows {
		counts[r.Date] = r.Views
	}
	out := make([]vo.BlogViewsTrendPointVO, 0, days)
	for i := 0; i < days; i++ {
		day := start.AddDate(0, 0, i).Format("2006-01-02")
		out = append(out, vo.BlogViewsTrendPointVO{Date: day, Views: counts[day]})
	}
	return out, nil
}

// TopArticles 阅读排行
func (s *Service) TopArticles(ctx context.Context, limit int) ([]vo.BlogTopArticleVO, error) {
	if limit <= 0 || limit > 50 {
		limit = 10
	}
	var rows []vo.BlogTopArticleVO
	if err := s.db.WithContext(ctx).
		Model(&domain.BlogArticle{}).
		Select("id, slug, title, views").
		Where("status = ? AND visibility = ?", domain.BlogStatusPublished, domain.BlogVisibilityPublic).
		Order("views DESC, id DESC").
		Limit(limit).
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}
