package domain

import "time"

// OpsAgentSkill 运营 Agent 可复用技能（内置 + 会话沉淀的自定义 skill）。
// Instructions 是给 Agent 看的工作流说明书（Markdown），不是直接展示给用户的文案。
type OpsAgentSkill struct {
	BaseModel
	Slug            string     `gorm:"column:slug;type:varchar(64);not null;uniqueIndex;comment:技能唯一标识" json:"slug"`
	Name            string     `gorm:"column:name;type:varchar(128);not null;comment:技能名称" json:"name"`
	Description     string     `gorm:"column:description;type:varchar(512);comment:技能描述" json:"description"`
	Instructions    string     `gorm:"column:instructions;type:mediumtext;not null;comment:工作流说明(Markdown)" json:"instructions"`
	Triggers        string     `gorm:"column:triggers;type:varchar(512);comment:触发关键词/场景，逗号分隔" json:"triggers"`
	Tools           string     `gorm:"column:tools;type:varchar(512);comment:建议使用的工具名，逗号分隔" json:"tools"`
	Builtin         bool       `gorm:"column:builtin;type:tinyint(1);not null;default:0;comment:是否内置技能" json:"builtin"`
	Enabled         bool       `gorm:"column:enabled;type:tinyint(1);not null;default:1;comment:是否启用" json:"enabled"`
	Version         int        `gorm:"column:version;type:int;not null;default:1;comment:版本号" json:"version"`
	CreatedBy       int64      `gorm:"column:created_by;type:bigint;not null;default:0;comment:创建人ID" json:"createdBy"`
	SourceSessionId int64      `gorm:"column:source_session_id;type:bigint;not null;default:0;comment:沉淀来源会话ID" json:"sourceSessionId"`
	UsageCount      int64      `gorm:"column:usage_count;type:bigint;not null;default:0;comment:被加载次数" json:"usageCount"`
	LastUsedAt      *time.Time `gorm:"column:last_used_at;type:datetime;comment:最近使用时间" json:"lastUsedAt"`
}

func (OpsAgentSkill) TableName() string {
	return "ops_agent_skills"
}
