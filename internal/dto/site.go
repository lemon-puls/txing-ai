package dto

// UpdateSiteFeaturesReq 更新客户端功能开关
// Update client feature switches; omitted known keys keep their current state.
type UpdateSiteFeaturesReq struct {
	Features map[string]bool `json:"features"`
}
