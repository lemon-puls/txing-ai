package domain

import (
	"time"
)

// ==================== 多平台同步（掘金先行） ====================
// 博客文章同步推送到第三方博客平台。平台凭据（会话 Cookie）加密落库，
// 每篇文章 × 平台一条同步记录，支撑幂等重推（更新同一篇草稿，不产生重复）。

// BlogSyncAccount 平台凭据账号（每平台一条）
type BlogSyncAccount struct {
	Id             int64     `gorm:"primaryKey;column:id" json:"id"`
	Platform       string    `gorm:"column:platform;type:varchar(32);not null;uniqueIndex;comment:平台标识 juejin/cnblogs/..." json:"platform"`
	Enabled        bool      `gorm:"column:enabled;type:tinyint(1);not null;default:1;comment:是否启用" json:"enabled"`
	// Credential 加密后的会话凭据（AES-GCM，密钥派生自服务端配置），接口永不回传原文
	Credential     string    `gorm:"column:credential;type:varchar(4096);comment:加密凭据" json:"-"`
	// AccountName 验证时缓存的账号昵称，展示用
	AccountName    string    `gorm:"column:account_name;type:varchar(128);comment:账号昵称" json:"accountName"`
	LastVerifiedAt *time.Time `gorm:"column:last_verified_at;comment:最近验证时间" json:"lastVerifiedAt"`
	// LastVerifyError 最近一次自动校验失败原因（空=正常）；用于后台失效提醒
	LastVerifyError string `gorm:"column:last_verify_error;type:varchar(512);comment:最近校验失败原因" json:"lastVerifyError,omitempty"`
	// LastAgentSyncAt 浏览器扩展最近一次自动推送凭据的时间
	LastAgentSyncAt *time.Time `gorm:"column:last_agent_sync_at;comment:扩展最近自动同步时间" json:"lastAgentSyncAt,omitempty"`
	CreateTime     time.Time `gorm:"column:create_time;autoCreateTime" json:"createTime"`
	UpdateTime     time.Time `gorm:"column:update_time;autoUpdateTime" json:"updateTime"`
}

func (BlogSyncAccount) TableName() string { return "blog_sync_accounts" }

// 同步记录状态
const (
	SyncStatusDraft    = "draft"    // 已推送为平台草稿
	SyncStatusPublished = "published" // 已在平台发布
	SyncStatusFailed   = "failed"
)

// BlogSyncRecord 单篇文章在单平台的同步记录（article_id + platform 唯一）
type BlogSyncRecord struct {
	Id         int64     `gorm:"primaryKey;column:id" json:"id"`
	ArticleId  int64     `gorm:"column:article_id;type:bigint;not null;uniqueIndex:uk_sync_article_platform,priority:1;comment:文章ID" json:"articleId"`
	Platform   string    `gorm:"column:platform;type:varchar(32);not null;uniqueIndex:uk_sync_article_platform,priority:2;comment:平台标识" json:"platform"`
	// PlatformDraftId 平台侧草稿 ID（重复推送更新同一草稿）
	PlatformDraftId string `gorm:"column:platform_draft_id;type:varchar(64);comment:平台草稿ID" json:"platformDraftId"`
	// PlatformPostId 平台侧已发布文章 ID
	PlatformPostId  string `gorm:"column:platform_post_id;type:varchar(64);comment:平台文章ID" json:"platformPostId"`
	PlatformURL     string `gorm:"column:platform_url;type:varchar(512);comment:平台侧链接" json:"platformUrl"`
	Status          string `gorm:"column:status;type:varchar(16);not null;default:'';comment:draft/published/failed" json:"status"`
	ErrorMsg        string `gorm:"column:error_msg;type:varchar(1024);comment:最近一次失败原因" json:"errorMsg"`
	LastSyncedAt    *time.Time `gorm:"column:last_synced_at;comment:最近同步时间" json:"lastSyncedAt"`
	CreateTime      time.Time  `gorm:"column:create_time;autoCreateTime" json:"createTime"`
	UpdateTime      time.Time  `gorm:"column:update_time;autoUpdateTime" json:"updateTime"`
}

func (BlogSyncRecord) TableName() string { return "blog_sync_records" }

// 平台标识
const (
	SyncPlatformJuejin = "juejin"
)

// SyncPlatform 平台标识类型（路由参数 → 适配器查找）
type SyncPlatform string

func (p SyncPlatform) String() string { return string(p) }

// BlogImportRecord 反向导入记录：平台文章 → 本站文章。
// 唯一键 (platform, platform_post_id) 支撑「全量同步时已存在则跳过」。
type BlogImportRecord struct {
	Id             int64     `gorm:"primaryKey;column:id" json:"id"`
	Platform       string    `gorm:"column:platform;type:varchar(32);not null;uniqueIndex:uk_import_platform_post,priority:1;comment:平台标识" json:"platform"`
	PlatformPostId string    `gorm:"column:platform_post_id;type:varchar(64);not null;uniqueIndex:uk_import_platform_post,priority:2;comment:平台文章ID" json:"platformPostId"`
	PlatformURL    string    `gorm:"column:platform_url;type:varchar(512);comment:平台侧链接" json:"platformUrl"`
	ArticleId      int64     `gorm:"column:article_id;type:bigint;not null;index;comment:本站文章ID" json:"articleId"`
	Title          string    `gorm:"column:title;type:varchar(255);comment:导入时的标题" json:"title"`
	CreateTime     time.Time `gorm:"column:create_time;autoCreateTime" json:"createTime"`
	UpdateTime     time.Time `gorm:"column:update_time;autoUpdateTime" json:"updateTime"`
}

func (BlogImportRecord) TableName() string { return "blog_import_records" }

// BlogPlatformArticle 平台文章数据缓存：定期从平台列表刷新，
// 供「平台数据看板」与文章级统计使用（掘金接口只给累计值，趋势靠每日快照）。
type BlogPlatformArticle struct {
	Id             int64      `gorm:"primaryKey;column:id" json:"id"`
	Platform       string     `gorm:"column:platform;type:varchar(32);not null;uniqueIndex:uk_platform_article,priority:1;comment:平台标识" json:"platform"`
	PlatformPostId string     `gorm:"column:platform_post_id;type:varchar(64);not null;uniqueIndex:uk_platform_article,priority:2;comment:平台文章ID" json:"platformPostId"`
	Title          string     `gorm:"column:title;type:varchar(255);not null;comment:平台侧标题" json:"title"`
	URL            string     `gorm:"column:url;type:varchar(512);comment:平台侧链接" json:"url"`
	CoverURL       string     `gorm:"column:cover_url;type:varchar(1024);comment:平台侧封面" json:"coverUrl"`
	Views          int        `gorm:"column:views;type:int;not null;default:0;comment:浏览量" json:"views"`
	Diggs          int        `gorm:"column:diggs;type:int;not null;default:0;comment:点赞数" json:"diggs"`
	Comments       int        `gorm:"column:comments;type:int;not null;default:0;comment:评论数" json:"comments"`
	Collects       int        `gorm:"column:collects;type:int;not null;default:0;comment:收藏数" json:"collects"`
	PublishedAt    *time.Time `gorm:"column:published_at;comment:平台发布时间" json:"publishedAt"`
	FetchedAt      time.Time  `gorm:"column:fetched_at;comment:最近拉取时间" json:"fetchedAt"`
	// ArticleId 与本平台文章对应的本站文章（可空；推送/导入后回填）
	ArticleId int64 `gorm:"column:article_id;type:bigint;not null;default:0;index;comment:对应本站文章ID" json:"articleId"`
}

func (BlogPlatformArticle) TableName() string { return "blog_platform_articles" }

// BlogPlatformStatDaily 平台每日累计快照（趋势图数据源）
type BlogPlatformStatDaily struct {
	Id            int64     `gorm:"primaryKey;column:id" json:"id"`
	Platform      string    `gorm:"column:platform;type:varchar(32);not null;uniqueIndex:uk_platform_stat_date,priority:1;comment:平台标识" json:"platform"`
	StatDate      string    `gorm:"column:stat_date;type:varchar(10);not null;uniqueIndex:uk_platform_stat_date,priority:2;comment:日期 YYYY-MM-DD" json:"statDate"`
	ArticleCount  int       `gorm:"column:article_count;type:int;not null;default:0;comment:文章总数" json:"articleCount"`
	TotalViews    int64     `gorm:"column:total_views;type:bigint;not null;default:0;comment:总浏览量" json:"totalViews"`
	TotalDiggs    int64     `gorm:"column:total_diggs;type:bigint;not null;default:0;comment:总点赞" json:"totalDiggs"`
	TotalComments int64     `gorm:"column:total_comments;type:bigint;not null;default:0;comment:总评论" json:"totalComments"`
	TotalCollects int64     `gorm:"column:total_collects;type:bigint;not null;default:0;comment:总收藏" json:"totalCollects"`
	FetchedAt     time.Time `gorm:"column:fetched_at;comment:快照时间" json:"fetchedAt"`
}

func (BlogPlatformStatDaily) TableName() string { return "blog_platform_stat_daily" }

// SyncPlatformCSDN CSDN 平台标识
const SyncPlatformCSDN = "csdn"

// BlogSyncAgentToken 浏览器扩展接入令牌：只允许写入平台凭据，可随时吊销。
// 库中只存 SHA-256 摘要，明文仅在生成时返回一次。
type BlogSyncAgentToken struct {
	Id         int64      `gorm:"primaryKey;column:id" json:"id"`
	TokenHash  string     `gorm:"column:token_hash;type:varchar(64);not null;uniqueIndex;comment:令牌 SHA-256" json:"-"`
	Label      string     `gorm:"column:label;type:varchar(64);comment:备注（浏览器/机器名）" json:"label"`
	LastUsedAt *time.Time `gorm:"column:last_used_at;comment:最近使用时间" json:"lastUsedAt"`
	Revoked    bool       `gorm:"column:revoked;type:tinyint(1);not null;default:0;comment:是否已吊销" json:"revoked"`
	CreateTime time.Time  `gorm:"column:create_time;autoCreateTime" json:"createTime"`
}

func (BlogSyncAgentToken) TableName() string { return "blog_sync_agent_tokens" }
