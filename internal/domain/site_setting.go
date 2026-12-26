package domain

// SiteSetting 站点级配置（单行，id 最小的一行生效）
// Site-level settings; the row with the smallest id wins.
type SiteSetting struct {
	BaseModel
	// Features 客户端功能开关 JSON，key 为功能标识，value 为是否开放
	// Client feature switches as JSON: feature key -> enabled
	Features string `gorm:"column:features;type:text;comment:客户端功能开关 JSON" json:"features"`
}

func (SiteSetting) TableName() string { return "site_settings" }
