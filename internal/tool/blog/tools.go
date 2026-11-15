// Package blog 博客 AI 问答的 agent 工具集（按请求构造，非全局单例）。
//
// 工具：
//   - blog_search_articles：公开已发布文章的全文检索（FULLTEXT，索引缺失时降级 LIKE）
//   - blog_read_article：按 slug 读取文章正文（带输出预算）
//
// 与 internal/tool/wiki 的 QA 工具组合，支撑「博客 + 个人知识库」联合问答。
package blog

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/cloudwego/eino/components/tool"
	toolutils "github.com/cloudwego/eino/components/tool/utils"
	"gorm.io/gorm"

	"txing-ai/internal/domain"
	mytool "txing-ai/internal/tool"
	"txing-ai/internal/utils/searchtext"
)

const (
	SearchArticlesToolName = "blog_search_articles"
	ReadArticleToolName    = "blog_read_article"
)

const (
	searchLimit = 8
	// searchCandidateLimit 召回候选上限：先多取再在 Go 侧按命中字段排序
	searchCandidateLimit = 40
	snippetRunes         = 160
	readMaxRunes         = 8000
	relatedWikiLimit     = 5
)

// QAToolDeps QA 工具依赖（按请求构造）
type QAToolDeps struct {
	DB *gorm.DB
}

// ProvideQATools 构建博客问答只读工具集
func ProvideQATools(deps QAToolDeps) []tool.BaseTool {
	search, err := toolutils.InferTool(
		SearchArticlesToolName,
		"Full-text search over published public blog articles (title, summary, content). "+
			"Returns matched articles as [[post:slug|title]] lines with summaries and snippets. "+
			"Use it to locate candidate articles before reading. If no hits, try different keywords "+
			"once, then honestly say the blog does not cover the topic.",
		deps.searchArticles)
	if err != nil {
		panic(err)
	}

	read, err := toolutils.InferTool(
		ReadArticleToolName,
		"Read one published public blog article by its slug. Returns the full markdown content "+
			"(may be truncated by an output budget) plus related wiki page slugs. Use it to verify "+
			"facts before answering; search results are routing hints, not evidence.",
		deps.readArticle)
	if err != nil {
		panic(err)
	}

	return mytool.WrapSafeTools([]tool.BaseTool{search, read})
}

type searchParams struct {
	Query string `json:"query" binding:"required"`
}

type searchItem struct {
	Slug        string     `json:"slug"`
	Title       string     `json:"title"`
	Summary     string     `json:"summary,omitempty"`
	Snippet     string     `json:"snippet,omitempty"`
	PublishedAt *time.Time `json:"publishedAt,omitempty"`
}

type searchResult struct {
	Items []searchItem `json:"items"`
	Note  string       `json:"note,omitempty"`
}

func (d *QAToolDeps) searchArticles(ctx context.Context, p *searchParams) (searchResult, error) {
	query := strings.TrimSpace(p.Query)
	if query == "" {
		return searchResult{Note: "empty query"}, nil
	}

	// 三档召回（与公开列表同一套 ngram 规则）：
	// 1) AND 短语：多词都要命中，最精确；
	// 2) OR 短语：模型常给「RAG 检索增强生成」这类长查询，AND 过严时放宽；
	// 3) LIKE 子串：ngram 停用词（RAG → ra/ag）或短词时兜底。
	// AI 生成的热点日报不进问答检索语料（分发边界，与公开列表一致）
	terms := searchtext.Terms(query)
	scope := func() *gorm.DB {
		return d.DB.WithContext(ctx).Model(&domain.BlogArticle{}).
			Where("status = ? AND visibility = ? AND ai_generated = ?",
				domain.BlogStatusPublished, domain.BlogVisibilityPublic, false)
	}

	var candidates []domain.BlogArticle
	recall := func(where string, args ...interface{}) bool {
		candidates = nil
		if err := scope().Where(where, args...).Limit(searchCandidateLimit).Find(&candidates).Error; err != nil {
			return false
		}
		return len(candidates) > 0
	}

	found := false
	if expr := searchtext.BooleanAnd(terms); expr != "" {
		found = recall("MATCH(title, summary, content_md) AGAINST(? IN BOOLEAN MODE)", expr)
	}
	if !found {
		if expr := searchtext.BooleanOr(terms); expr != "" {
			found = recall("MATCH(title, summary, content_md) AGAINST(? IN BOOLEAN MODE)", expr)
		}
	}
	if !found {
		patterns := searchtext.LikePatterns(terms)
		if len(patterns) > 0 {
			conds := make([]string, 0, len(patterns))
			args := make([]interface{}, 0, len(patterns)*3)
			for _, pattern := range patterns {
				conds = append(conds, "(title LIKE ? OR summary LIKE ? OR content_md LIKE ?)")
				args = append(args, pattern, pattern, pattern)
			}
			if !recall(strings.Join(conds, " OR "), args...) {
				candidates = nil
			}
		}
	}

	// 排序在 Go 侧做：命中标题 > 摘要 > 正文，同级按发布时间倒序
	sortArticlesByRelevance(candidates, terms)
	articles := candidates
	if len(articles) > searchLimit {
		articles = articles[:searchLimit]
	}

	items := make([]searchItem, 0, len(articles))
	for _, a := range articles {
		items = append(items, searchItem{
			Slug:        a.Slug,
			Title:       a.Title,
			Summary:     a.Summary,
			Snippet:     makeSnippet(a.ContentMD, query),
			PublishedAt: a.PublishedAt,
		})
	}
	res := searchResult{Items: items}
	if len(items) == 0 {
		res.Note = "no matching articles; try different keywords or tell the user the blog does not cover it"
	}
	return res, nil
}

type readParams struct {
	Slug string `json:"slug" binding:"required"`
}

type readResult struct {
	Slug          string     `json:"slug"`
	Title         string     `json:"title"`
	Summary       string     `json:"summary,omitempty"`
	PublishedAt   *time.Time `json:"publishedAt,omitempty"`
	Content       string     `json:"content"`
	Truncated     bool       `json:"truncated,omitempty"`
	RelatedWiki   []string   `json:"relatedWiki,omitempty"`
	RelatedSeries string     `json:"relatedSeries,omitempty"`
}

func (d *QAToolDeps) readArticle(ctx context.Context, p *readParams) (readResult, error) {
	var article domain.BlogArticle
	err := d.DB.WithContext(ctx).
		Where("slug = ? AND status = ? AND visibility = ?", p.Slug,
			domain.BlogStatusPublished, domain.BlogVisibilityPublic).
		First(&article).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return readResult{}, fmt.Errorf("no published public blog article with slug %q", p.Slug)
		}
		return readResult{}, err
	}

	content := article.ContentMD
	truncated := false
	if utf8.RuneCountInString(content) > readMaxRunes {
		content = string([]rune(content)[:readMaxRunes])
		truncated = true
	}

	res := readResult{
		Slug:        article.Slug,
		Title:       article.Title,
		Summary:     article.Summary,
		PublishedAt: article.PublishedAt,
		Content:     content,
		Truncated:   truncated,
	}

	// 文章里显式引用的知识页，方便模型继续用 wiki_read_page 核实
	var links []domain.BlogLink
	if err := d.DB.WithContext(ctx).
		Where("article_id = ? AND target_type = ?", article.Id, domain.BlogLinkTargetWiki).
		Limit(relatedWikiLimit).
		Find(&links).Error; err == nil {
		for _, link := range links {
			res.RelatedWiki = append(res.RelatedWiki, link.TargetSlug)
		}
	}
	if article.SeriesId > 0 {
		var series domain.BlogSeries
		if err := d.DB.WithContext(ctx).First(&series, article.SeriesId).Error; err == nil {
			res.RelatedSeries = series.Title
		}
	}
	return res, nil
}

func makeSnippet(content, query string) string {
	text := strings.Join(strings.Fields(content), " ")
	runes := []rune(text)
	if len(runes) <= snippetRunes {
		return text
	}
	lower := []rune(strings.ToLower(text))
	q := []rune(strings.ToLower(strings.TrimSpace(query)))
	idx := indexRunes(lower, q)
	start := 0
	if idx > 20 {
		start = idx - 20
	}
	if start+42 > len(runes) {
		start = len(runes) - 42
	}
	if start < 0 {
		start = 0
	}
	end := start + snippetRunes
	if end > len(runes) {
		end = len(runes)
	}
	prefix := ""
	if start > 0 {
		prefix = "…"
	}
	suffix := ""
	if end < len(runes) {
		suffix = "…"
	}
	return prefix + string(runes[start:end]) + suffix
}

func indexRunes(haystack, needle []rune) int {
	if len(needle) == 0 || len(haystack) < len(needle) {
		return -1
	}
	for i := 0; i+len(needle) <= len(haystack); i++ {
		match := true
		for j := range needle {
			if haystack[i+j] != needle[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}

func escapeLike(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "%", "\\%")
	s = strings.ReplaceAll(s, "_", "\\_")
	return s
}

// sortArticlesByRelevance 命中标题 > 摘要 > 正文，同级按发布时间倒序、ID 倒序。
func sortArticlesByRelevance(items []domain.BlogArticle, terms []string) {
	rank := func(a domain.BlogArticle) int {
		switch {
		case searchtext.ContainsAnyFold(a.Title, terms):
			return 3
		case searchtext.ContainsAnyFold(a.Summary, terms):
			return 2
		case searchtext.ContainsAnyFold(a.ContentMD, terms):
			return 1
		default:
			return 0
		}
	}
	sort.SliceStable(items, func(i, j int) bool {
		ri, rj := rank(items[i]), rank(items[j])
		if ri != rj {
			return ri > rj
		}
		ti, tj := items[i].PublishedAt, items[j].PublishedAt
		if ti != nil && tj != nil && !ti.Equal(*tj) {
			return ti.After(*tj)
		}
		if (ti != nil) != (tj != nil) {
			return ti != nil
		}
		return items[i].Id > items[j].Id
	})
}
