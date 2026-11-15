package vo

import "time"

// ==================== 技术热点：响应 VO ====================
// 设计文档：docs/hotspot_design.md 第 7 节

// HotspotDomainVO 领域配置（设置页）
type HotspotDomainVO struct {
	Key     string   `json:"key"`
	Name    string   `json:"name"`
	Enabled bool     `json:"enabled"`
	Queries []string `json:"queries"`
}

// HotspotSettingsVO 采集设置（绝不回传 API Key 原文，只回 providerKeySet）
type HotspotSettingsVO struct {
	Enabled         bool              `json:"enabled"`
	ScheduleTime    string            `json:"scheduleTime"`
	Timezone        string            `json:"timezone"`
	MaxItems        int               `json:"maxItems"`
	MinHeat         int               `json:"minHeat"`
	RetainDays      int               `json:"retainDays"`
	Domains         []HotspotDomainVO `json:"domains"`
	ExcludeSites    []string          `json:"excludeSites"`
	MaxSearchCalls  int               `json:"maxSearchCalls"`
	MaxFetchCalls   int               `json:"maxFetchCalls"`
	MaxModelTokens  int64             `json:"maxModelTokens"`
	Provider        string            `json:"provider"`
	ProviderBaseURL string            `json:"providerBaseUrl"`
	ProviderKeySet  bool              `json:"providerKeySet"`
	WriterModel     string            `json:"writerModel,omitempty"`
	UpdateTime      time.Time         `json:"updateTime"`
}

// HotspotRunVO 一次运行记录（estCostYuan 为字符串，前端直接展示，避免浮点精度问题）
type HotspotRunVO struct {
	Id          int64      `json:"id"`
	RunDate     string     `json:"runDate"`
	Status      string     `json:"status"`
	Trigger     string     `json:"trigger"`
	RetryCount  int        `json:"retryCount"`
	StartedAt   time.Time  `json:"startedAt"`
	FinishedAt  *time.Time `json:"finishedAt,omitempty"`
	DurationMs  int64      `json:"durationMs"`
	ItemCount   int        `json:"itemCount"`
	SearchCalls int        `json:"searchCalls"`
	FetchCalls  int        `json:"fetchCalls"`
	ModelTokens int64      `json:"modelTokens"`
	EstCostFen  int64      `json:"estCostFen"`
	EstCostYuan string     `json:"estCostYuan"`
	Error       string     `json:"error,omitempty"`
	ArticleId   int64      `json:"articleId,omitempty"`
	ArticleSlug string     `json:"articleSlug,omitempty"`
}

// HotspotItemVO 热点条目（管理端，含已归档）
type HotspotItemVO struct {
	Id            int64      `json:"id"`
	Url           string     `json:"url"`
	Title         string     `json:"title"`
	CnName        string     `json:"cnName,omitempty"`
	Tags          []string   `json:"tags,omitempty"`
	Examples      []string   `json:"examples,omitempty"`
	Stars         int        `json:"stars,omitempty"`
	StarsToday    int        `json:"starsToday,omitempty"`
	RepoCreatedAt *time.Time `json:"repoCreatedAt,omitempty"`
	Language      string     `json:"language,omitempty"`
	SiteName      string     `json:"siteName,omitempty"`
	SiteIcon      string     `json:"siteIcon,omitempty"`
	PublishedAt   *time.Time `json:"publishedAt,omitempty"`
	Summary       string     `json:"summary,omitempty"`
	Snippet       string     `json:"snippet,omitempty"`
	RerankScore   float64    `json:"rerankScore"`
	Authority     int        `json:"authority"`
	Heat          int        `json:"heat"`
	Domain        string     `json:"domain,omitempty"`
	Kind          string     `json:"kind"`
	ArticleId     int64      `json:"articleId,omitempty"`
	Anchor        string     `json:"anchor,omitempty"`
	FirstSeenAt   time.Time  `json:"firstSeenAt"`
	LastSeenAt    time.Time  `json:"lastSeenAt"`
	Status        string     `json:"status"`
}

// HotspotPublicItemVO 热点条目（公开 /hotspot 页）
type HotspotPublicItemVO struct {
	Id            int64      `json:"id"`
	Title         string     `json:"title"`
	CnName        string     `json:"cnName,omitempty"`
	Tags          []string   `json:"tags,omitempty"`
	Examples      []string   `json:"examples,omitempty"`
	Stars         int        `json:"stars,omitempty"`
	StarsToday    int        `json:"starsToday,omitempty"`
	RepoCreatedAt *time.Time `json:"repoCreatedAt,omitempty"`
	Language      string     `json:"language,omitempty"`
	Url           string     `json:"url"`
	SiteName      string     `json:"siteName,omitempty"`
	SiteIcon      string     `json:"siteIcon,omitempty"`
	PublishedAt   *time.Time `json:"publishedAt,omitempty"`
	Summary       string     `json:"summary,omitempty"`
	Heat          int        `json:"heat"`
	Domain        string     `json:"domain,omitempty"`
	Kind          string     `json:"kind"`
	ArticleSlug   string     `json:"articleSlug,omitempty"` // 点击「详情」跳 /blog/{slug}#anchor
	Anchor        string     `json:"anchor,omitempty"`
	Date          string     `json:"date"` // first_seen 日期 YYYY-MM-DD（分组展示用）
	// Recurring 该条目曾被再次收录（持续关注），前台可加小标
	Recurring bool `json:"recurring"`
}

// HotspotPublicPageVO 公开条目列表（cursor 为日期 YYYY-MM-DD）
type HotspotPublicPageVO struct {
	Items      []HotspotPublicItemVO `json:"items"`
	NextCursor string                `json:"nextCursor,omitempty"`
	HasMore    bool                  `json:"hasMore"`
}

// HotspotDomainBriefVO 领域筛选 chips（公开 meta）
type HotspotDomainBriefVO struct {
	Key  string `json:"key"`
	Name string `json:"name"`
}

// HotspotMetaVO 公开领域元信息
type HotspotMetaVO struct {
	Domains []HotspotDomainBriefVO `json:"domains"`
	// ProjectTags 开源项目分类标签（按出现次数排序，前台筛选 chips）
	ProjectTags []string `json:"projectTags,omitempty"`
}

// HotspotStatusVO 今日/最近运行状态（后台菜单红点用）
type HotspotStatusVO struct {
	TodayStatus string `json:"todayStatus"` // 今日运行状态，未运行为空
	LastStatus  string `json:"lastStatus"`  // 最近一次运行状态，无记录为空
	Running     bool   `json:"running"`
}
