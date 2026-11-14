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
