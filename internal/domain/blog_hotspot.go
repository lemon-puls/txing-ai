package domain

import (
	"time"
)

// ==================== 技术热点收集/展示 ====================
// 设计文档：docs/hotspot_design.md
// 三张表：设置（单行 id=1）/ 运行记录（run_date 唯一）/ 热点条目（url_hash 唯一）。

// 运行状态
const (
	HotspotRunRunning = "running" // 进行中
	HotspotRunSuccess = "success" // 全部成功
	HotspotRunPartial = "partial" // 部分（工具/token 超限或零入选）
	HotspotRunFailed  = "failed"  // 失败
)

// 触发方式
const (
	HotspotTriggerSchedule = "schedule" // 定时调度
	HotspotTriggerManual   = "manual"   // 后台手动
	HotspotTriggerRetry    = "retry"    // 失败重试
)

// 条目类型与状态
const (
	HotspotKindNews    = "news"    // 技术新闻
	HotspotKindProject = "project" // 热点开源项目

	HotspotItemActive   = "active"   // 前台展示中
	HotspotItemArchived = "archived" // 超过保留期，前台不再展示
)

// 搜索供应商
const (
	HotspotProviderDeepseek = "deepseek"
	HotspotProviderMock     = "mock"
)

// 日报文章 source_type 取值（blog_articles.source_type）
const BlogSourceHotspotDaily = "hotspot_daily"

// HotspotDomain 领域与查询模板配置（settings.domains JSON 元素）
type HotspotDomain struct {
	Key     string   `json:"key"`     // 领域标识（ai/opensource...）
	Name    string   `json:"name"`    // 展示名
	Enabled bool     `json:"enabled"` // 是否启用
	Queries []string `json:"queries"` // 查询模板，支持 {date} 占位符与 site:/lang:/after: 语法
}

// BlogHotspotSettings 热点采集设置（单行，id=1；provider_key 加密落库，接口永不回传）
type BlogHotspotSettings struct {
	Id           int64  `gorm:"primaryKey;column:id" json:"id"`
	Enabled      bool   `gorm:"column:enabled;type:tinyint(1);not null;default:0;comment:是否启用定时采集" json:"enabled"`
	ScheduleTime string `gorm:"column:schedule_time;type:varchar(5);not null;default:'08:00';comment:每日执行时间 HH:MM" json:"scheduleTime"`
	Timezone     string `gorm:"column:timezone;type:varchar(64);not null;default:'Asia/Shanghai';comment:时区" json:"timezone"`
	MaxItems     int    `gorm:"column:max_items;type:int;not null;default:15;comment:每日入选条目上限" json:"maxItems"`
	MinHeat      int    `gorm:"column:min_heat;type:int;not null;default:60;comment:最低热度阈值" json:"minHeat"`
	RetainDays   int    `gorm:"column:retain_days;type:int;not null;default:90;comment:条目保留天数(过期归档)" json:"retainDays"`
	// Domains 领域与查询模板（JSON 数组）
	Domains string `gorm:"column:domains;type:text;comment:领域与查询模板 JSON" json:"-"`
	// ExcludeSites 全局排除站点清单（JSON 字符串数组，拼接为 -site:x）
	ExcludeSites    string `gorm:"column:exclude_sites;type:text;comment:全局排除站点 JSON" json:"-"`
	MaxSearchCalls  int    `gorm:"column:max_search_calls;type:int;not null;default:20;comment:单次运行搜索工具上限" json:"maxSearchCalls"`
	MaxFetchCalls   int    `gorm:"column:max_fetch_calls;type:int;not null;default:30;comment:单次运行抓取工具上限" json:"maxFetchCalls"`
	MaxModelTokens  int64  `gorm:"column:max_model_tokens;type:bigint;not null;default:120000;comment:单次运行模型 token 上限" json:"maxModelTokens"`
	Provider        string `gorm:"column:provider;type:varchar(16);not null;default:'mock';comment:搜索供应商 deepseek/mock" json:"provider"`
	ProviderBaseURL string `gorm:"column:provider_base_url;type:varchar(255);not null;default:'https://api.deepseek.com';comment:供应商 Base URL" json:"providerBaseUrl"`
	// ProviderKeyEnc AES-GCM 密文（复用同步凭据加密），永不回传
	ProviderKeyEnc string    `gorm:"column:provider_key_enc;type:varchar(1024);comment:供应商 API Key 密文" json:"-"`
	WriterModel    string    `gorm:"column:writer_model;type:varchar(100);comment:写作模型(空=博客默认)" json:"writerModel"`
	CreateTime     time.Time `gorm:"column:create_time;autoCreateTime" json:"createTime"`
	UpdateTime     time.Time `gorm:"column:update_time;autoUpdateTime" json:"updateTime"`
}

func (BlogHotspotSettings) TableName() string { return "blog_hotspot_settings" }

// BlogHotspotRun 一次采集运行（run_date 唯一；同日重跑覆盖更新）
type BlogHotspotRun struct {
	Id          int64      `gorm:"primaryKey;column:id" json:"id"`
	RunDate     string     `gorm:"column:run_date;type:varchar(10);not null;uniqueIndex;comment:日期 YYYY-MM-DD" json:"runDate"`
	Status      string     `gorm:"column:status;type:varchar(16);not null;default:'running';comment:running/success/partial/failed" json:"status"`
	Trigger     string     `gorm:"column:trigger;type:varchar(16);not null;default:'manual';comment:schedule/manual/retry" json:"trigger"`
	RetryCount  int        `gorm:"column:retry_count;type:int;not null;default:0;comment:失败重试次数" json:"retryCount"`
	StartedAt   time.Time  `gorm:"column:started_at;comment:开始时间" json:"startedAt"`
	FinishedAt  *time.Time `gorm:"column:finished_at;comment:结束时间" json:"finishedAt"`
	DurationMs  int64      `gorm:"column:duration_ms;type:bigint;not null;default:0;comment:耗时毫秒" json:"durationMs"`
	ItemCount   int        `gorm:"column:item_count;type:int;not null;default:0;comment:条目数(新条目+持续关注)" json:"itemCount"`
	SearchCalls int        `gorm:"column:search_calls;type:int;not null;default:0;comment:搜索工具调用次数" json:"searchCalls"`
	FetchCalls  int        `gorm:"column:fetch_calls;type:int;not null;default:0;comment:抓取工具调用次数" json:"fetchCalls"`
	ModelTokens int64      `gorm:"column:model_tokens;type:bigint;not null;default:0;comment:模型 token(估算)" json:"modelTokens"`
	EstCostFen  int64      `gorm:"column:est_cost_fen;type:bigint;not null;default:0;comment:估算成本(分)" json:"estCostFen"`
	Error       string     `gorm:"column:error;type:varchar(1024);comment:失败/降级原因" json:"error,omitempty"`
	ArticleId   int64      `gorm:"column:article_id;type:bigint;not null;default:0;comment:日报文章ID" json:"articleId"`
	CreateTime  time.Time  `gorm:"column:create_time;autoCreateTime" json:"createTime"`
	UpdateTime  time.Time  `gorm:"column:update_time;autoUpdateTime" json:"updateTime"`
}

func (BlogHotspotRun) TableName() string { return "blog_hotspot_runs" }

// BlogHotspotItem 热点条目（url_hash 唯一；往期重复出现只更新热度与最近发现时间）
type BlogHotspotItem struct {
	BaseModel
	UrlHash       string     `gorm:"column:url_hash;type:varchar(40);not null;uniqueIndex;comment:URL 规范化后 SHA1" json:"-"`
	Url           string     `gorm:"column:url;type:varchar(1024);not null;comment:原文链接" json:"url"`
	Title         string     `gorm:"column:title;type:varchar(300);not null;comment:标题" json:"title"`
	CnName        string     `gorm:"column:cn_name;type:varchar(120);comment:AI 生成的中文名称（项目类）" json:"cnName"`
	Tags          string     `gorm:"column:tags;type:varchar(255);comment:项目分类/标签 JSON 数组" json:"tags"`
	Examples      string     `gorm:"column:examples;type:varchar(1000);comment:项目能做什么的通俗示例 JSON 数组" json:"examples"`
	Stars         int        `gorm:"column:stars;type:int;not null;default:0;comment:GitHub 总 star" json:"stars"`
	StarsToday    int        `gorm:"column:stars_today;type:int;not null;default:0;comment:今日新增 star" json:"starsToday"`
	RepoCreatedAt *time.Time `gorm:"column:repo_created_at;comment:仓库创建时间" json:"repoCreatedAt"`
	Language      string     `gorm:"column:language;type:varchar(64);comment:主要语言" json:"language"`
	SiteName      string     `gorm:"column:site_name;type:varchar(128);comment:站点名" json:"siteName"`
	SiteIcon      string     `gorm:"column:site_icon;type:varchar(512);comment:站点图标" json:"siteIcon"`
	PublishedAt   *time.Time `gorm:"column:published_at;comment:原文发布时间" json:"publishedAt"`
	Summary       string     `gorm:"column:summary;type:varchar(1000);comment:AI 介绍(150-250字)" json:"summary"`
	Snippet       string     `gorm:"column:snippet;type:varchar(1000);comment:原文短摘要" json:"snippet"`
	RerankScore   float64    `gorm:"column:rerank_score;type:double;not null;default:0;comment:检索相关性 0-3" json:"rerankScore"`
	Authority     int        `gorm:"column:authority;type:int;not null;default:0;comment:站点权威度 0-4(-1未知按0)" json:"authority"`
	Heat          int        `gorm:"column:heat;type:int;not null;default:0;comment:热度 0-100" json:"heat"`
	Domain        string     `gorm:"column:domain;type:varchar(32);not null;default:'';comment:领域 key" json:"domain"`
	Kind          string     `gorm:"column:kind;type:varchar(16);not null;default:'news';comment:news/project" json:"kind"`
	ArticleId     int64      `gorm:"column:article_id;type:bigint;not null;default:0;index;comment:归属日报文章ID" json:"articleId"`
	Anchor        string     `gorm:"column:anchor;type:varchar(64);comment:文章内锚点 hotspot-<id>" json:"anchor"`
	FirstSeenAt   time.Time  `gorm:"column:first_seen_at;comment:首次发现时间" json:"firstSeenAt"`
	LastSeenAt    time.Time  `gorm:"column:last_seen_at;comment:最近发现时间" json:"lastSeenAt"`
	Status        string     `gorm:"column:status;type:varchar(16);not null;default:'active';comment:active/archived" json:"status"`
}

func (BlogHotspotItem) TableName() string { return "blog_hotspot_items" }
