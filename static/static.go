package static

import (
	"embed"
	"html"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"txing-ai/internal/domain"
	"txing-ai/internal/global"
	blogsvc "txing-ai/internal/service/blog"
	wikisvc "txing-ai/internal/service/wiki"
	"txing-ai/internal/utils"
)

// Go embed 默认会忽略以 "_" 或 "." 开头的文件；Vite 可能生成以下划线开头的 chunk（如 _baseIteratee-xxx.js），
// 使用 all: 前缀确保 dist 下所有文件（含下划线开头的 chunk）都被嵌入，否则动态 import 会 404。
// Use the all: prefix so files starting with "_" (e.g. Rollup chunks like _baseIteratee-xxx.js) are embedded too.
//
//go:embed all:frontend/dist
var frontend embed.FS

// Register 托管前端静态资源，并为 history 路由提供 SPA fallback。
// 生产环境 SPA base 为 /dash/，因此组路由为 /dash；未命中静态文件的页面请求回退到 index.html。
func Register(router gin.IRouter) {
	// 获取dist子文件系统
	dist, err := fs.Sub(frontend, "frontend/dist")
	if err != nil {
		panic(err)
	}
	// history 路由回退：必须在静态文件路由之前注册，才能对已匹配的 /dash/* 请求生效
	router.Use(spaFallback(dist))
	// 静态文件服务
	router.StaticFS("/", http.FS(dist))
}

// spaFallback 将 /dash 下未命中静态文件的页面请求重写到 index.html。
// 带扩展名的资源请求保持原样，由静态文件处理器返回 404，避免把 JS/CSS 缺失误当页面。
func spaFallback(dist fs.FS) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if ctx.Request.Method != http.MethodGet && ctx.Request.Method != http.MethodHead {
			ctx.Next()
			return
		}

		requestPath := strings.TrimPrefix(ctx.Request.URL.Path, "/dash")
		if requestPath == "" || requestPath == "/" {
			ctx.Next()
			return
		}
		if path.Ext(requestPath) != "" {
			ctx.Next()
			return
		}

		if _, err := fs.Stat(dist, strings.TrimPrefix(requestPath, "/")); err != nil {
			// 直接返回 index.html，避免 FileServer 对 /index.html 做 301 重定向。
			indexHTML, readErr := fs.ReadFile(dist, "index.html")
			if readErr != nil {
				ctx.Next()
				return
			}
			page := string(indexHTML)
			if meta := buildPageMeta(ctx, requestPath); meta != "" {
				page = injectHeadMeta(page, meta)
			}
			ctx.Data(http.StatusOK, "text/html; charset=utf-8", []byte(page))
			ctx.Abort()
			return
		}
		ctx.Next()
	}
}

// 博客页面保留路径（不是文章 slug）
var blogReservedSlugs = map[string]bool{
	"archive": true,
	"tags":    true,
	"series":  true,
	"themes":  true,
	"rss.xml": true,
}

// buildPageMeta 为博客/知识库页面生成 OG/Twitter 卡片与 canonical
func buildPageMeta(ctx *gin.Context, requestPath string) string {
	parts := strings.Split(strings.Trim(requestPath, "/"), "/")
	switch {
	case len(parts) == 1 && parts[0] == "blog":
		return defaultPageMeta(ctx, "博客 - Txing AI", "AI 原生写作、知识沉淀与阅读伴侣", "/blog")
	case len(parts) == 2 && parts[0] == "blog" && parts[1] == "archive":
		return defaultPageMeta(ctx, "博客归档 - Txing AI", "按时间回看全部公开文章", "/blog/archive")
	case len(parts) == 2 && parts[0] == "blog" && !blogReservedSlugs[parts[1]] && path.Ext(parts[1]) == "":
		return articlePageMeta(ctx, parts[1])
	case len(parts) == 3 && parts[0] == "blog" && parts[1] == "series" && path.Ext(parts[2]) == "":
		return seriesPageMeta(ctx, parts[2])
	case len(parts) == 3 && parts[0] == "blog" && parts[1] == "tags" && path.Ext(parts[2]) == "":
		return tagPageMeta(ctx, parts[2])
	case len(parts) == 1 && parts[0] == "wiki":
		return defaultPageMeta(ctx, "知识库 - Txing AI", "AI 整理的结构化知识页，与博客文章互链", "/wiki")
	case len(parts) == 2 && parts[0] == "wiki" && path.Ext(parts[1]) == "":
		return wikiPageMeta(ctx, parts[1])
	default:
		return ""
	}
}

// pageDB 从上下文取数据库连接；SPA 页面请求与 API 共用同一注入链
func pageDB(ctx *gin.Context) *gorm.DB {
	db, ok := utils.GetFromContextWithOK[*gorm.DB](ctx, "db")
	if !ok || db == nil {
		return nil
	}
	return db
}

func defaultPageMeta(ctx *gin.Context, title, description, pathName string) string {
	return buildMetaTags(title, description, siteBase(ctx)+pathName, "website", defaultCoverURL(), nil)
}

func articlePageMeta(ctx *gin.Context, slug string) string {
	db := pageDB(ctx)
	if db == nil {
		return ""
	}
	var article domain.BlogArticle
	err := db.Where(
		"slug = ? AND status = ? AND visibility = ?",
		slug, domain.BlogStatusPublished, domain.BlogVisibilityPublic,
	).First(&article).Error
	if err != nil {
		return ""
	}
	description := article.Summary
	if strings.TrimSpace(description) == "" {
		description = truncatePlain(article.ContentMD, 140)
	}
	image := coverDisplayURL(ctx, db, article.CoverURL)
	if image == "" {
		image = defaultCoverURL()
	}
	return buildMetaTags(
		article.Title+" - Txing AI",
		description,
		siteBase(ctx)+"/blog/"+article.Slug,
		"article",
		absoluteImageURL(ctx, image),
		article.PublishedAt,
	)
}

// seriesPageMeta 系列聚合页 meta：标题带系列名，分享出去可辨识
func seriesPageMeta(ctx *gin.Context, slug string) string {
	db := pageDB(ctx)
	if db == nil {
		return ""
	}
	var series domain.BlogSeries
	if err := db.Where("slug = ?", slug).First(&series).Error; err != nil {
		return ""
	}
	description := strings.TrimSpace(series.Description)
	if description == "" {
		description = "系列《" + series.Title + "》的全部文章，按连载顺序阅读"
	}
	return buildMetaTags(
		"《"+series.Title+"》系列 - Txing AI",
		description,
		siteBase(ctx)+"/blog/series/"+series.Slug,
		"website",
		absoluteImageURL(ctx, defaultCoverURL()),
		nil,
	)
}

// tagPageMeta 标签聚合页 meta
func tagPageMeta(ctx *gin.Context, slug string) string {
	db := pageDB(ctx)
	if db == nil {
		return ""
	}
	var tag domain.BlogTag
	if err := db.Where("slug = ?", slug).First(&tag).Error; err != nil {
		return ""
	}
	return buildMetaTags(
		tag.Name+" 标签下的文章 - Txing AI",
		"与「"+tag.Name+"」相关的全部文章",
		siteBase(ctx)+"/blog/tags/"+tag.Slug,
		"website",
		absoluteImageURL(ctx, defaultCoverURL()),
		nil,
	)
}

// wikiPageMeta 公开知识页 meta：范围与公开浏览一致（blog 库 + 已发布）
func wikiPageMeta(ctx *gin.Context, slug string) string {
	db := pageDB(ctx)
	if db == nil {
		return ""
	}
	var page domain.WikiPage
	err := db.Model(&domain.WikiPage{}).
		Joins("JOIN wiki_kbs k ON wiki_pages.kb_id = k.id").
		Where(
			"wiki_pages.slug = ? AND wiki_pages.status = ? AND k.kb_key = ? AND k.visibility = ?",
			slug, domain.WikiPageStatusPublished, wikisvc.BlogKBKey(), domain.WikiKBVisibilityPublic,
		).First(&page).Error
	if err != nil {
		return ""
	}
	description := page.Summary
	if strings.TrimSpace(description) == "" {
		description = truncatePlain(page.Content, 140)
	}
	return buildMetaTags(
		page.Title+" - Txing AI",
		description,
		siteBase(ctx)+"/wiki/"+page.Slug,
		"article",
		absoluteImageURL(ctx, defaultCoverURL()),
		nil,
	)
}

// coverDisplayURL 把库内封面值换成可访问 URL：复用博客服务的「存 key + 读取现签」逻辑
func coverDisplayURL(ctx *gin.Context, db *gorm.DB, raw string) string {
	if strings.TrimSpace(raw) == "" {
		return ""
	}
	cos := utils.GetFromContext[*utils.COSClient](ctx, "cos")
	return blogsvc.NewService(db, cos).CoverDisplayURL(raw)
}

// absoluteImageURL 相对路径补全为绝对地址：og:image 必须是绝对 URL
func absoluteImageURL(ctx *gin.Context, image string) string {
	image = strings.TrimSpace(image)
	if image == "" {
		return ""
	}
	if strings.HasPrefix(image, "http://") || strings.HasPrefix(image, "https://") {
		return image
	}
	if !strings.HasPrefix(image, "/") {
		// 未配置 COS 时 resolveCoverURL 退回存库值（裸 key），尽力补成站内绝对地址
		image = "/" + image
	}
	return siteBase(ctx) + image
}

func buildMetaTags(title, description, url, ogType, image string, publishedAt *time.Time) string {
	var b strings.Builder
	b.WriteString("<title>")
	b.WriteString(html.EscapeString(title))
	b.WriteString("</title>\n")
	b.WriteString(`<meta name="description" content="`)
	b.WriteString(html.EscapeString(description))
	b.WriteString("\">\n")
	b.WriteString(`<meta property="og:type" content="`)
	b.WriteString(ogType)
	b.WriteString("\">\n")
	b.WriteString(`<meta property="og:site_name" content="Txing AI">` + "\n")
	b.WriteString(`<meta property="og:title" content="`)
	b.WriteString(html.EscapeString(title))
	b.WriteString("\">\n")
	b.WriteString(`<meta property="og:description" content="`)
	b.WriteString(html.EscapeString(description))
	b.WriteString("\">\n")
	b.WriteString(`<meta property="og:url" content="`)
	b.WriteString(html.EscapeString(url))
	b.WriteString("\">\n")
	if image != "" {
		b.WriteString(`<meta property="og:image" content="`)
		b.WriteString(html.EscapeString(image))
		b.WriteString("\">\n")
		// X/Twitter 需要显式 twitter:card 才渲染大图卡片；标题/描述自动回退 og:*
		b.WriteString(`<meta name="twitter:card" content="summary_large_image">` + "\n")
		b.WriteString(`<meta name="twitter:image" content="`)
		b.WriteString(html.EscapeString(image))
		b.WriteString("\">\n")
	} else {
		b.WriteString(`<meta name="twitter:card" content="summary">` + "\n")
	}
	if publishedAt != nil {
		b.WriteString(`<meta property="article:published_time" content="`)
		b.WriteString(publishedAt.Format(time.RFC3339))
		b.WriteString("\">\n")
	}
	b.WriteString(`<link rel="canonical" href="`)
	b.WriteString(html.EscapeString(url))
	b.WriteString("\">")
	return b.String()
}

func injectHeadMeta(page, meta string) string {
	if start := strings.Index(page, "<title>"); start >= 0 {
		if end := strings.Index(page[start:], "</title>"); end >= 0 {
			titleEnd := start + end + len("</title>")
			return page[:start] + meta + page[titleEnd:]
		}
	}
	if idx := strings.Index(page, "</head>"); idx >= 0 {
		return page[:idx] + meta + "\n" + page[idx:]
	}
	return page
}

func siteBase(ctx *gin.Context) string {
	if cfg := global.LoadConfig().BlogConfig; cfg != nil && strings.TrimSpace(cfg.SiteURL) != "" {
		return strings.TrimRight(strings.TrimSpace(cfg.SiteURL), "/")
	}
	scheme := "http"
	if ctx.Request.TLS != nil || strings.EqualFold(ctx.GetHeader("X-Forwarded-Proto"), "https") {
		scheme = "https"
	}
	return scheme + "://" + ctx.Request.Host
}

func defaultCoverURL() string {
	if cfg := global.LoadConfig().BlogConfig; cfg != nil {
		return cfg.DefaultCover
	}
	return ""
}

func truncatePlain(markdown string, limit int) string {
	replacer := strings.NewReplacer("#", "", "*", "", "`", "", ">", "", "[", "", "]", "", "(", "", ")", "")
	text := strings.Join(strings.Fields(replacer.Replace(markdown)), " ")
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit]) + "…"
}
