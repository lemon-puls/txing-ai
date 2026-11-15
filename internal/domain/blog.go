package domain

import (
	"time"
)

// 博客模块数据模型
// 设计文档：docs/blog_design.md

// 文章状态
const (
	BlogStatusDraft     = "draft"     // 草稿
	BlogStatusPublished = "published" // 已发布
	BlogStatusArchived  = "archived"  // 已归档/下线
)

// 文章可见性
const (
	BlogVisibilityPublic   = "public"   // 公开
	BlogVisibilityPrivate  = "private"  // 仅作者可见
	BlogVisibilityPassword = "password" // 密码访问（unlisted）
)

// 双链目标类型
const (
	BlogLinkTargetWiki = "wiki"
	BlogLinkTargetPost = "post"
)

// BlogArticle 文章主体
type BlogArticle struct {
	BaseModel
	AuthorId     int64  `gorm:"column:author_id;type:bigint;not null;default:0;index;comment:作者ID(预留)" json:"authorId"`
	Slug         string `gorm:"type:varchar(160);not null;uniqueIndex;comment:URL 标识" json:"slug"`
	Title        string `gorm:"type:varchar(200);not null;comment:标题" json:"title"`
	Summary      string `gorm:"type:varchar(500);comment:摘要" json:"summary"`
	CoverURL     string `gorm:"column:cover_url;type:varchar(1024);comment:封面地址" json:"coverUrl"`
	ContentMD    string `gorm:"column:content_md;type:longtext;comment:markdown 原文" json:"contentMd"`
	ContentHTML  string `gorm:"column:content_html;type:longtext;comment:发布时的 HTML 快照" json:"-"`
	Status       string `gorm:"type:varchar(16);not null;default:'draft';index:idx_blog_articles_public,priority:1;comment:draft/published/archived" json:"status"`
	Visibility   string `gorm:"type:varchar(16);not null;default:'public';index:idx_blog_articles_public,priority:2;comment:public/private/password" json:"visibility"`
	PasswordHash string `gorm:"column:password_hash;type:varchar(255);comment:密码哈希" json:"-"`
	SeriesId     int64  `gorm:"column:series_id;type:bigint;default:0;index;comment:系列ID" json:"seriesId"`
	SeriesOrder  int    `gorm:"column:series_order;type:int;default:0;comment:系列内排序" json:"seriesOrder"`
	ThemeKey     string `gorm:"column:theme_key;type:varchar(64);comment:正文主题 key" json:"themeKey"`
	CodeTheme    string `gorm:"column:code_theme;type:varchar(64);comment:代码高亮主题(highlight.js style，空=跟随正文主题)" json:"codeTheme"`
	// AiImageStyle AI 配图风格（空=按正文主题映射）
	AiImageStyle string `gorm:"column:ai_image_style;type:varchar(32);comment:AI 配图风格" json:"aiImageStyle"`
	// AiGenerated 是否 AI 生成（技术热点日报等）；分发边界（公开列表/标签/系列/归档/推荐/RSS/
	// sitemap/博客问答检索）一律排除，AdminList 不过滤，详情页可直接访问
	AiGenerated    bool       `gorm:"column:ai_generated;type:tinyint(1);not null;default:0;comment:AI生成标记" json:"aiGenerated"`
	SourceType     string     `gorm:"column:source_type;type:varchar(32);comment:来源类型(hotspot_daily等)" json:"sourceType"`
	AllowIngest    bool       `gorm:"column:allow_ingest;type:tinyint(1);default:0;comment:是否允许汇入知识库" json:"allowIngest"`
	Featured       bool       `gorm:"column:featured;type:tinyint(1);default:0;comment:是否推荐" json:"featured"`
	WordCount      int        `gorm:"column:word_count;type:int;default:0;comment:字数" json:"wordCount"`
	ReadingMinutes int        `gorm:"column:reading_minutes;type:int;default:0;comment:阅读时长(分钟)" json:"readingMinutes"`
	Views          int64      `gorm:"type:bigint;default:0;comment:浏览量" json:"views"`
	PublishedAt    *time.Time `gorm:"column:published_at;type:datetime;index:idx_blog_articles_public,priority:3;comment:发布时间" json:"publishedAt"`
}

func (BlogArticle) TableName() string { return "blog_articles" }

// BlogSeries 系列（有序连载）
type BlogSeries struct {
	BaseModel
	Slug        string `gorm:"type:varchar(160);not null;uniqueIndex;comment:URL 标识" json:"slug"`
	Title       string `gorm:"type:varchar(200);not null;comment:系列标题" json:"title"`
	Description string `gorm:"type:varchar(500);comment:系列描述" json:"description"`
	SortOrder   int    `gorm:"column:sort_order;type:int;default:0;comment:排序" json:"sortOrder"`
}

func (BlogSeries) TableName() string { return "blog_series" }

// BlogTag 标签
type BlogTag struct {
	BaseModel
	Slug string `gorm:"type:varchar(96);not null;uniqueIndex;comment:URL 标识" json:"slug"`
	Name string `gorm:"type:varchar(96);not null;comment:标签名" json:"name"`
}

func (BlogTag) TableName() string { return "blog_tags" }

// BlogArticleTag 文章-标签关联
type BlogArticleTag struct {
	ArticleId int64 `gorm:"column:article_id;type:bigint;not null;primaryKey;comment:文章ID" json:"articleId"`
	TagId     int64 `gorm:"column:tag_id;type:bigint;not null;primaryKey;index;comment:标签ID" json:"tagId"`
}

func (BlogArticleTag) TableName() string { return "blog_article_tags" }

// BlogArticleVersion 发布前快照（仅保留上一发布版）
type BlogArticleVersion struct {
	BaseModel
	ArticleId int64  `gorm:"column:article_id;type:bigint;not null;index;comment:文章ID" json:"articleId"`
	Title     string `gorm:"type:varchar(200);comment:标题快照" json:"title"`
	Summary   string `gorm:"type:varchar(500);comment:摘要快照" json:"summary"`
	ContentMD string `gorm:"column:content_md;type:mediumtext;comment:正文快照" json:"contentMd"`
	Version   int    `gorm:"type:int;default:1;comment:版本号" json:"version"`
}

func (BlogArticleVersion) TableName() string { return "blog_article_versions" }

// BlogView 浏览量去重明细（article_id + ip_hash + 日期 唯一）
type BlogView struct {
	BaseModel
	ArticleId  int64  `gorm:"column:article_id;type:bigint;not null;uniqueIndex:uk_blog_views_daily,priority:1;comment:文章ID" json:"articleId"`
	IpHash     string `gorm:"column:ip_hash;type:varchar(64);not null;uniqueIndex:uk_blog_views_daily,priority:2;comment:IP 哈希" json:"-"`
	ViewedDate string `gorm:"column:viewed_date;type:date;not null;uniqueIndex:uk_blog_views_daily,priority:3;comment:浏览日期" json:"viewedDate"`
}

func (BlogView) TableName() string { return "blog_views" }

// BlogLink 文章内解析出的引用关系
type BlogLink struct {
	BaseModel
	ArticleId  int64  `gorm:"column:article_id;type:bigint;not null;index;comment:来源文章ID" json:"articleId"`
	TargetType string `gorm:"column:target_type;type:varchar(16);not null;comment:wiki/post" json:"targetType"`
	TargetSlug string `gorm:"column:target_slug;type:varchar(160);not null;index;comment:目标 slug" json:"targetSlug"`
	AnchorText string `gorm:"column:anchor_text;type:varchar(255);comment:链接文字" json:"anchorText"`
}

func (BlogLink) TableName() string { return "blog_links" }

// BlogQALog AI 阅读伴侣问答留存
type BlogQALog struct {
	BaseModel
	SessionId  string `gorm:"column:session_id;type:varchar(64);not null;index;comment:前端会话标识" json:"sessionId"`
	ArticleId  int64  `gorm:"column:article_id;type:bigint;not null;index;comment:文章ID" json:"articleId"`
	Question   string `gorm:"type:text;not null;comment:问题" json:"question"`
	AnswerMd   string `gorm:"column:answer_md;type:mediumtext;comment:回答(markdown)" json:"answerMd"`
	IpHash     string `gorm:"column:ip_hash;type:varchar(64);comment:IP 哈希" json:"-"`
	DurationMs int64  `gorm:"column:duration_ms;type:bigint;default:0;comment:耗时毫秒" json:"durationMs"`
	Status     string `gorm:"type:varchar(16);not null;default:'completed';comment:completed/failed" json:"status"`
	ErrorMsg   string `gorm:"column:error_msg;type:varchar(1024);comment:失败原因" json:"errorMsg"`
}

func (BlogQALog) TableName() string { return "blog_qa_logs" }

// BlogAIImage AI 配图生成记录
type BlogAIImage struct {
	BaseModel
	ArticleId     int64  `gorm:"column:article_id;type:bigint;not null;index;comment:文章ID" json:"articleId"`
	SectionAnchor string `gorm:"column:section_anchor;type:varchar(255);comment:所在小节" json:"sectionAnchor"`
	Kind          string `gorm:"type:varchar(16);not null;comment:illustration/diagram" json:"kind"`
	Intent        string `gorm:"type:varchar(500);comment:画面意图" json:"intent"`
	Prompt        string `gorm:"type:text;comment:生图提示词" json:"prompt"`
	MermaidSource string `gorm:"column:mermaid_source;type:longtext;comment:Mermaid 源码" json:"mermaidSource"`
	Alt           string `gorm:"type:varchar(500);comment:图片 alt" json:"alt"`
	Model         string `gorm:"type:varchar(100);comment:生图模型" json:"model"`
	ChannelId     int64  `gorm:"column:channel_id;type:bigint;default:0;comment:渠道ID" json:"channelId"`
	Size          string `gorm:"type:varchar(32);comment:尺寸" json:"size"`
	CosKey        string `gorm:"column:cos_key;type:varchar(512);comment:对象 key" json:"cosKey"`
	Status        string `gorm:"type:varchar(16);not null;default:'completed';comment:completed/failed" json:"status"`
	CreatedBy     int64  `gorm:"column:created_by;type:bigint;default:0;comment:操作者" json:"createdBy"`
}

func (BlogAIImage) TableName() string { return "blog_ai_images" }

// BlogTheme 自定义主题（内置主题由前端静态注册，不入库）
type BlogTheme struct {
	BaseModel
	Key       string `gorm:"type:varchar(64);not null;uniqueIndex;comment:主题 key" json:"key"`
	Name      string `gorm:"type:varchar(96);not null;comment:主题名称" json:"name"`
	CSS       string `gorm:"type:mediumtext;comment:作用域限定后的 CSS" json:"css"`
	CreatedBy int64  `gorm:"column:created_by;type:bigint;default:0;comment:创建者" json:"createdBy"`
}

func (BlogTheme) TableName() string { return "blog_themes" }
