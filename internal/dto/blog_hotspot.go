package dto

// ==================== 技术热点：请求 DTO ====================
// 设计文档：docs/hotspot_design.md 第 7 节

// HotspotDomainReq 领域与查询模板（设置保存）
type HotspotDomainReq struct {
	Key     string   `json:"key" binding:"omitempty,max=32"`
	Name    string   `json:"name" binding:"omitempty,max=64"`
	Enabled bool     `json:"enabled"`
	Queries []string `json:"queries" binding:"omitempty,max=10,dive,max=200"`
}

// HotspotSettingsReq 热点采集设置保存。
// ProviderKey 非空才更新密钥；为空保持已配置的 Key 不变。
type HotspotSettingsReq struct {
	Enabled         bool               `json:"enabled"`
	ScheduleTime    string             `json:"scheduleTime" binding:"omitempty,max=5"`
	Timezone        string             `json:"timezone" binding:"omitempty,max=64"`
	MaxItems        int                `json:"maxItems" binding:"omitempty,min=1,max=50"`
	MinHeat         int                `json:"minHeat" binding:"omitempty,min=0,max=100"`
	RetainDays      int                `json:"retainDays" binding:"omitempty,min=1,max=3650"`
	Domains         []HotspotDomainReq `json:"domains" binding:"omitempty,max=20,dive"`
	ExcludeSites    []string           `json:"excludeSites" binding:"omitempty,max=50,dive,max=100"`
	MaxSearchCalls  int                `json:"maxSearchCalls" binding:"omitempty,min=1,max=100"`
	MaxFetchCalls   int                `json:"maxFetchCalls" binding:"omitempty,min=1,max=200"`
	MaxModelTokens  int64              `json:"maxModelTokens" binding:"omitempty,min=1000,max=10000000"`
	Provider        string             `json:"provider" binding:"omitempty,oneof=deepseek mock"`
	ProviderBaseURL string             `json:"providerBaseUrl" binding:"omitempty,max=255"`
	ProviderKey     string             `json:"providerKey" binding:"omitempty,max=512"`
	WriterModel     string             `json:"writerModel" binding:"omitempty,max=100"`
}
