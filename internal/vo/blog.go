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

// BlogArticleVersionDetailVO 文章发布快照详情（含正文，供版本对比使用）
// 列表接口 BlogArticleVersionVO 保持轻量，不返回 contentMd。
type BlogArticleVersionDetailVO struct {
	Id         int64     `json:"id"`
	ArticleId  int64     `json:"articleId"`
	Title      string    `json:"title"`
	Summary    string    `json:"summary"`
	ContentMD  string    `json:"contentMd"`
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

// BlogSeriesArticleVO 系列内文章（后台排序用）
type BlogSeriesArticleVO struct {
	Id          int64  `json:"id"`
	Title       string `json:"title"`
	Slug        string `json:"slug"`
	Status      string `json:"status"`
	SeriesOrder int    `json:"seriesOrder"`
}

// BlogAIPlanItemVO AI 配图计划项
type BlogAIPlanItemVO struct {
	SectionHeading string `json:"sectionHeading"`
	// Scope 计划范围：section=按小节 / selection=按选中内容
	Scope          string `json:"scope,omitempty"`
	Kind           string `json:"kind"`
	Intent         string `json:"intent"`
	Prompt         string `json:"prompt"`
	Mermaid        string `json:"mermaid,omitempty"`
	Alt            string `json:"alt"`
	AnchorQuote    string `json:"anchorQuote"`
	AnchorFallback bool   `json:"anchorFallback"`
}

// BlogAIPlanVO 配图计划
type BlogAIPlanVO struct {
	Items   []BlogAIPlanItemVO `json:"items"`
	Skipped []string           `json:"skipped"`
	Style   string             `json:"style"`
}

// BlogAIImageVO 配图生成结果/记录
type BlogAIImageVO struct {
	Id            int64     `json:"id"`
	ArticleId     int64     `json:"articleId"`
	Kind          string    `json:"kind"`
	Url           string    `json:"url,omitempty"`
	MermaidSource string    `json:"mermaidSource,omitempty"`
	Alt           string    `json:"alt"`
	SectionAnchor string    `json:"sectionAnchor,omitempty"`
	Intent        string    `json:"intent,omitempty"`
	Prompt        string    `json:"prompt,omitempty"`
	Model         string    `json:"model,omitempty"`
	Size          string    `json:"size,omitempty"`
	CreatedAt     time.Time `json:"createdAt"`
}

// BlogAIQuotaVO 生图额度
type BlogAIQuotaVO struct {
	Used       int64 `json:"used"`
	Limit      int64 `json:"limit"`
	Unlimited  bool  `json:"unlimited"`
	Configured bool  `json:"configured"`
}

// BlogQuestionVO 读者高频提问
type BlogQuestionVO struct {
	Question     string    `json:"question"`
	Count        int64     `json:"count"`
	LastAskedAt  time.Time `json:"lastAskedAt"`
	SampleAnswer string    `json:"sampleAnswer"`
}

// BlogQuestionDraftVO 从提问生成的知识页草稿
type BlogQuestionDraftVO struct {
	Id    int64  `json:"id"`
	Slug  string `json:"slug"`
	Title string `json:"title"`
}

// BlogMediaItemVO 图片库列表项
type BlogMediaItemVO struct {
	Key          string    `json:"key"`
	Name         string    `json:"name"`
	URL          string    `json:"url"`
	Size         int64     `json:"size"`
	LastModified time.Time `json:"lastModified"`
}

// BlogMediaPageVO 图片库分页
type BlogMediaPageVO struct {
	Items      []BlogMediaItemVO `json:"items"`
	NextMarker string            `json:"nextMarker,omitempty"`
	HasMore    bool              `json:"hasMore"`
}

// BlogViewsTrendPointVO 每日阅读量（按 IP 去重）
type BlogViewsTrendPointVO struct {
	Date  string `json:"date"`
	Views int64  `json:"views"`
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

// BlogIngestStatusVO 管理端文章列表的知识库汇入状态
// 全部由 blog_articles + wiki_sources + wiki_pages 现有字段推导，不新增表/列。
// State 枚举：not_ingested / not_eligible / compiling / failed / pending_review / outdated / stored。
// Reason 枚举（eligible=false 时给出）：not_published / not_public / ingest_disabled。
type BlogIngestStatusVO struct {
	State          string `json:"state"`
	Eligible       bool   `json:"eligible"`
	Reason         string `json:"reason"`
	SourceID       int64  `json:"sourceId,omitempty"`     // 无 source 时省略
	SourceStatus   string `json:"sourceStatus,omitempty"` // pending/ingesting/ingested/failed；无 source 时省略
	ErrorMsg       string `json:"errorMsg"`
	DraftCount     int    `json:"draftCount"`
	ContentChanged bool   `json:"contentChanged"`
	WikiKBKey      string `json:"wikiKbKey"`
	WikiKBID       int64  `json:"wikiKbId"`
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
	Featured       bool               `json:"featured"`
	// AI 生成标记（技术热点日报等）：卡片显示「AI 生成」标签，列表分发接口已排除此类文章
	AiGenerated bool      `json:"aiGenerated"`
	SourceType  string    `json:"sourceType,omitempty"`
	UpdateTime  time.Time `json:"updateTime"`
	// 搜索结果上下文：仅公开列表带 keyword 时填充
	MatchField   string `json:"matchField,omitempty"`   // title / summary / content
	MatchSnippet string `json:"matchSnippet,omitempty"` // 命中正文时的上下文片段
	// Ingest 仅管理端列表填充；公开列表保持 nil（不序列化）
	Ingest *BlogIngestStatusVO `json:"ingest,omitempty"`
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
	AiImageStyle string              `json:"aiImageStyle,omitempty"`
	RelatedWiki  []BlogRelatedWikiVO `json:"relatedWiki,omitempty"`
	RelatedPosts []BlogRelatedPostVO `json:"relatedPosts,omitempty"`
	// CanEdit 当前访问者能否在后台编辑本文（公开接口按可选登录态计算）
	CanEdit bool `json:"canEdit,omitempty"`
	// Backlinks 引用了本文的其他公开文章（入链）
	Backlinks []BlogRelatedPostVO `json:"backlinks,omitempty"`
}

// BlogProofreadFinding AI 校对建议（B2）
// One proofreading suggestion anchored by an exact substring of the article.
type BlogProofreadFinding struct {
	// Original 原文中逐字存在的连续片段（前端按它定位）
	Original string `json:"original"`
	// Suggestion 建议替换为的内容
	Suggestion string `json:"suggestion"`
	// Reason 简短原因（面向作者）
	Reason string `json:"reason,omitempty"`
	// Type 问题类型：typo/grammar/punctuation/wording
	Type string `json:"type,omitempty"`
}

// ==================== 多平台同步 ====================

// SyncPlatformVO 平台连接状态（凭据只回状态，永不回原文）
type SyncPlatformVO struct {
	Platform        string     `json:"platform"`
	Enabled         bool       `json:"enabled"`
	AccountName     string     `json:"accountName,omitempty"`
	CredentialSaved bool       `json:"credentialSaved"`
	LastVerifiedAt  *time.Time `json:"lastVerifiedAt,omitempty"`
	LastVerifyError string     `json:"lastVerifyError,omitempty"`
	LastAgentSyncAt *time.Time `json:"lastAgentSyncAt,omitempty"`
}

// SyncRecordVO 单篇文章在某平台的同步记录
type SyncRecordVO struct {
	Platform     string     `json:"platform"`
	Status       string     `json:"status"`
	DraftId      string     `json:"draftId,omitempty"`
	PostId       string     `json:"postId,omitempty"`
	Url          string     `json:"url,omitempty"`
	ErrorMsg     string     `json:"errorMsg,omitempty"`
	LastSyncedAt *time.Time `json:"lastSyncedAt,omitempty"`
}

// SyncPushVO 推送结果
type SyncPushVO struct {
	Status   string   `json:"status"`
	DraftId  string   `json:"draftId,omitempty"`
	PostId   string   `json:"postId,omitempty"`
	Url      string   `json:"url,omitempty"`
	Warnings []string `json:"warnings,omitempty"`
}

// ---- 反向导入（平台 → 本站） ----

// SyncArticleItemVO 平台文章条目（导入面板列表）
type SyncArticleItemVO struct {
	ID          string     `json:"id"`
	Title       string     `json:"title"`
	Summary     string     `json:"summary,omitempty"`
	URL         string     `json:"url,omitempty"`
	CoverURL    string     `json:"coverUrl,omitempty"`
	PublishedAt *time.Time `json:"publishedAt,omitempty"`
	Views       int        `json:"views,omitempty"`
	// Imported 已导入本站（ArticleID 指向本站文章）
	Imported  bool  `json:"imported"`
	ArticleID int64 `json:"articleId,omitempty"`
}

// SyncArticlePageVO 平台文章分页
type SyncArticlePageVO struct {
	Items   []SyncArticleItemVO `json:"items"`
	Cursor  string              `json:"cursor,omitempty"`
	HasMore bool                `json:"hasMore"`
}

// SyncImportItemVO 单篇导入结果
type SyncImportItemVO struct {
	ID    string `json:"id"`
	Title string `json:"title,omitempty"`
	// Status imported / skipped / failed
	Status    string `json:"status"`
	ArticleID int64  `json:"articleId,omitempty"`
	Reason    string `json:"reason,omitempty"`
	// Warnings 图片转存等非阻断问题
	Warnings []string `json:"warnings,omitempty"`
}

// SyncImportResultVO 导入汇总
type SyncImportResultVO struct {
	Imported int                `json:"imported"`
	Skipped  int                `json:"skipped"`
	Failed   int                `json:"failed"`
	Items    []SyncImportItemVO `json:"items"`
}

// ---- 平台数据看板 ----

// PlatformArticleStatVO 平台文章（带互动数据）
type PlatformArticleStatVO struct {
	ID          string     `json:"id"`
	Title       string     `json:"title"`
	URL         string     `json:"url,omitempty"`
	Views       int        `json:"views"`
	Diggs       int        `json:"diggs"`
	Comments    int        `json:"comments"`
	Collects    int        `json:"collects"`
	PublishedAt *time.Time `json:"publishedAt,omitempty"`
	ArticleId   int64      `json:"articleId,omitempty"`
}

// PlatformTrendPointVO 每日趋势点（累计值 + 当日新增）
type PlatformTrendPointVO struct {
	Date         string `json:"date"`
	Views        int64  `json:"views"`
	NewViews     int64  `json:"newViews"`
	Diggs        int64  `json:"diggs"`
	NewDiggs     int64  `json:"newDiggs"`
	Comments     int64  `json:"comments"`
	Collects     int64  `json:"collects"`
	ArticleCount int    `json:"articleCount"`
}

// PlatformSyncActivityVO 最近同步动态
type PlatformSyncActivityVO struct {
	ArticleID    int64      `json:"articleId"`
	Title        string     `json:"title"`
	Status       string     `json:"status"`
	URL          string     `json:"url,omitempty"`
	ErrorMsg     string     `json:"errorMsg,omitempty"`
	LastSyncedAt *time.Time `json:"lastSyncedAt,omitempty"`
}

// PlatformUnsyncedArticleVO 未同步到平台的本站文章
type PlatformUnsyncedArticleVO struct {
	ArticleID int64  `json:"articleId"`
	Title     string `json:"title"`
}

// PlatformDashboardVO 平台数据看板
type PlatformDashboardVO struct {
	Platform         string                      `json:"platform"`
	ArticleCount     int                         `json:"articleCount"`
	TotalViews       int64                       `json:"totalViews"`
	TotalDiggs       int64                       `json:"totalDiggs"`
	TotalComments    int64                       `json:"totalComments"`
	TotalCollects    int64                       `json:"totalCollects"`
	PublishedCount   int64                       `json:"publishedCount"`
	SyncedCount      int64                       `json:"syncedCount"`
	TopArticles      []PlatformArticleStatVO     `json:"topArticles"`
	Trend            []PlatformTrendPointVO      `json:"trend"`
	Recent           []PlatformSyncActivityVO    `json:"recent"`
	UnsyncedArticles []PlatformUnsyncedArticleVO `json:"unsyncedArticles"`
}

// ArticlePlatformMetricsVO 单篇文章在某平台的同步与数据
type ArticlePlatformMetricsVO struct {
	ArticleID    int64      `json:"articleId"`
	Platform     string     `json:"platform"`
	Title        string     `json:"title,omitempty"`
	Status       string     `json:"status,omitempty"`
	DraftID      string     `json:"draftId,omitempty"`
	PostID       string     `json:"postId,omitempty"`
	URL          string     `json:"url,omitempty"`
	Views        int        `json:"views"`
	Diggs        int        `json:"diggs"`
	Comments     int        `json:"comments"`
	Collects     int        `json:"collects"`
	ErrorMsg     string     `json:"errorMsg,omitempty"`
	LastSyncedAt *time.Time `json:"lastSyncedAt,omitempty"`
}

// BulkPushItemVO 批量推送单条结果
type BulkPushItemVO struct {
	ArticleID int64  `json:"articleId"`
	Status    string `json:"status"`
	URL       string `json:"url,omitempty"`
	Reason    string `json:"reason,omitempty"`
}

// BulkPushResultVO 批量推送汇总
type BulkPushResultVO struct {
	Pushed int              `json:"pushed"`
	Failed int              `json:"failed"`
	Items  []BulkPushItemVO `json:"items"`
}

// SyncAgentTokenVO 浏览器扩展接入令牌（明文只在生成时返回）
type SyncAgentTokenVO struct {
	ID         int64      `json:"id"`
	Label      string     `json:"label,omitempty"`
	Token      string     `json:"token,omitempty"`
	LastUsedAt *time.Time `json:"lastUsedAt,omitempty"`
	CreateTime time.Time  `json:"createTime"`
}
