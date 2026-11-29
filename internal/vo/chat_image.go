package vo

// ImageQuotaVO 今日生图额度
type ImageQuotaVO struct {
	Used       int64 `json:"used"`       // 今日已用张数
	Remaining  int64 `json:"remaining"`  // 剩余张数（管理员 -1 表示不限）
	Limit      int   `json:"limit"`      // 每日限制
	Unlimited  bool  `json:"unlimited"`  // 是否不限（管理员）
	Configured bool  `json:"configured"` // 是否已配置可用的生图模型
}

// ImageOptimizeVO 生图提示词优化结果
type ImageOptimizeVO struct {
	Prompt string `json:"prompt"` // 优化后的提示词
}
