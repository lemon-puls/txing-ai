package vo

import "time"

// BlogTagVO 标签视图
type BlogTagVO struct {
	Id           int64  `json:"id"`
	Slug         string `json:"slug"`
	Name         string `json:"name"`
	ArticleCount int64  `json:"articleCount,omitempty"`
}

// BlogSeriesVO 系列视图
type BlogSeriesVO struct {
	Id           int64  `json:"id"`
	Slug         string `json:"slug"`
	Title        string `json:"title"`
	Description  string `json:"description,omitempty"`
	SortOrder    int    `json:"sortOrder"`
	ArticleCount int64  `json:"articleCount,omitempty"`
}

// BlogSeriesBriefVO 文章所属系列摘要
type BlogSeriesBriefVO struct {
	Id    int64  `json:"id"`
	Slug  string `json:"slug"`
	Title string `json:"title"`
}

// BlogArticleVersionVO 文章发布快照
type BlogArticleVersionVO struct {
	Id         int64     `json:"id"`
	ArticleId  int64     `json:"articleId"`
	Title      string    `json:"title"`
	Summary    string    `json:"summary"`
	Version    int       `json:"version"`
	CreateTime time.Time `json:"createTime"`
}

// BlogStatsOverviewVO 博客总览统计
type BlogStatsOverviewVO struct {
	TotalArticles  int64 `json:"totalArticles"`
	Published      int64 `json:"published"`
	Drafts         int64 `json:"drafts"`
	Archived       int64 `json:"archived"`
	TotalViews     int64 `json:"totalViews"`
	QACount        int64 `json:"qaCount"`
	ViewsLast7Days int64 `json:"viewsLast7Days"`
}

// BlogTopArticleVO 阅读排行项
type BlogTopArticleVO struct {
	Id    int64  `json:"id"`
	Slug  string `json:"slug"`
	Title string `json:"title"`
	Views int64  `json:"views"`
}

// BlogThemeVO 自定义主题视图
type BlogThemeVO struct {
	Id   int64  `json:"id"`
	Key  string `json:"key"`
	Name string `json:"name"`
	CSS  string `json:"css,omitempty"`
}

// BlogArchiveVO 归档分组
type BlogArchiveVO struct {
	Year  int   `json:"year"`
	Month int   `json:"month"`
	Count int64 `json:"count"`
}

// BlogArticleBriefVO 文章列表项
type BlogArticleBriefVO struct {
	Id             int64              `json:"id"`
	Slug           string             `json:"slug"`
	Title          string             `json:"title"`
	Summary        string             `json:"summary"`
	CoverURL       string             `json:"coverUrl,omitempty"`
	ThemeKey       string             `json:"themeKey,omitempty"`
	PublishedAt    *time.Time         `json:"publishedAt"`
	ReadingMinutes int                `json:"readingMinutes"`
	WordCount      int                `json:"wordCount"`
	Views          int64              `json:"views"`
	Tags           []BlogTagVO        `json:"tags"`
	Series         *BlogSeriesBriefVO `json:"series,omitempty"`
	Status         string             `json:"status,omitempty"`
	Visibility     string             `json:"visibility,omitempty"`
	UpdateTime     time.Time          `json:"updateTime"`
}

// BlogRelatedWikiVO 文章关联的知识页
type BlogRelatedWikiVO struct {
	Slug    string `json:"slug"`
	Title   string `json:"title"`
	Summary string `json:"summary,omitempty"`
}

// BlogRelatedPostVO 文章关联的其他文章
type BlogRelatedPostVO struct {
	Slug  string `json:"slug"`
	Title string `json:"title"`
}

// BlogArticleVO 文章详情（公开接口不会填充 Status/Visibility）
type BlogArticleVO struct {
	BlogArticleBriefVO
	ContentMD    string              `json:"contentMd"`
	CodeTheme    string              `json:"codeTheme,omitempty"`
	SeriesID     int64               `json:"seriesId,omitempty"`
	SeriesOrder  int                 `json:"seriesOrder,omitempty"`
	AllowIngest  bool                `json:"allowIngest,omitempty"`
	Status       string              `json:"status,omitempty"`
	Visibility   string              `json:"visibility,omitempty"`
	CreateTime   time.Time           `json:"createTime"`
	UpdateTime   time.Time           `json:"updateTime"`
	RelatedWiki  []BlogRelatedWikiVO `json:"relatedWiki,omitempty"`
	RelatedPosts []BlogRelatedPostVO `json:"relatedPosts,omitempty"`
}
