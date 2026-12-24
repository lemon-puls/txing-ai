package vo

// SiteFeatureVO 单个客户端功能开关
type SiteFeatureVO struct {
	Key         string `json:"key"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Path        string `json:"path"`
	Enabled     bool   `json:"enabled"`
}

// SiteFeaturesVO 客户端功能开关列表
type SiteFeaturesVO struct {
	Features []SiteFeatureVO `json:"features"`
}
