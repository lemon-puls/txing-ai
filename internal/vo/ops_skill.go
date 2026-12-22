package vo

import "time"

// OpsSkillVO 运营 Agent Skill 视图对象（列表不返回 Instructions，详情返回）
type OpsSkillVO struct {
	Id              int64      `json:"id"`
	Slug            string     `json:"slug"`
	Name            string     `json:"name"`
	Description     string     `json:"description"`
	Instructions    string     `json:"instructions,omitempty"`
	Triggers        string     `json:"triggers"`
	Tools           string     `json:"tools"`
	Builtin         bool       `json:"builtin"`
	Enabled         bool       `json:"enabled"`
	Version         int        `json:"version"`
	CreatedBy       int64      `json:"createdBy"`
	SourceSessionId int64      `json:"sourceSessionId,omitempty"`
	UsageCount      int64      `json:"usageCount"`
	LastUsedAt      *time.Time `json:"lastUsedAt,omitempty"`
	CreateTime      time.Time  `json:"createTime"`
	UpdateTime      time.Time  `json:"updateTime"`
}

// OpsSkillListVO Skill 分页列表响应
type OpsSkillListVO struct {
	List           []OpsSkillVO `json:"list"`
	Total          int64        `json:"total"`
	Page           int          `json:"page"`
	PageSize       int          `json:"pageSize"`
	AvailableTools []string     `json:"availableTools"`
}
