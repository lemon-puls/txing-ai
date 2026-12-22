package domain

import "time"

// 统一交互类型（Agent 向用户提问 / 请求危险操作确认）
const (
	OpsInteractionKindQuestion     = "question"
	OpsInteractionKindConfirmation = "confirmation"
)

// 统一交互状态
const (
	OpsInteractionStatusPending   = "pending"
	OpsInteractionStatusConfirmed = "confirmed"
	OpsInteractionStatusCancelled = "cancelled"
	OpsInteractionStatusAnswered  = "answered"
	OpsInteractionStatusExecuted  = "executed"
	OpsInteractionStatusFailed    = "failed"
)

// 操作风险等级（服务端策略依据，不依赖前端判断）
const (
	OpsRiskLevelLow    = "low"    // 只读或低风险
	OpsRiskLevelMedium = "medium" // 写入，必须确认
	OpsRiskLevelHigh   = "high"   // 破坏性/批量/敏感，必须确认并输入确认文本
)

// OpsInteractionOption 选项（提问卡片 / 下拉字段）
type OpsInteractionOption struct {
	Label       string `json:"label"`
	Value       string `json:"value,omitempty"`
	Description string `json:"description,omitempty"`
}

// OpsInteractionField 确认前可编辑的表单字段（通用机制，不针对具体业务写死卡片）
type OpsInteractionField struct {
	Key         string                 `json:"key"`
	Label       string                 `json:"label"`
	Type        string                 `json:"type"` // text/textarea/number/switch/select/secret
	Required    bool                   `json:"required,omitempty"`
	Placeholder string                 `json:"placeholder,omitempty"`
	Help        string                 `json:"help,omitempty"`
	Default     interface{}            `json:"default,omitempty"`
	Options     []OpsInteractionOption `json:"options,omitempty"`
}

// OpsInteractionKV 键值展示项
type OpsInteractionKV struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// OpsInteractionColumn 通用表格列
type OpsInteractionColumn struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

// OpsInteractionSection 通用展示区块（markdown / alert / kv / list / table）
type OpsInteractionSection struct {
	Kind    string                   `json:"kind"`
	Title   string                   `json:"title,omitempty"`
	Text    string                   `json:"text,omitempty"`
	Tone    string                   `json:"tone,omitempty"` // info / warning / danger / success
	Items   []OpsInteractionKV       `json:"items,omitempty"`
	Columns []OpsInteractionColumn   `json:"columns,omitempty"`
	Rows    []map[string]interface{} `json:"rows,omitempty"`
}

// OpsInteraction 统一交互载荷：同一套结构承载提问与写操作确认，前端由通用卡片渲染。
// 持久化到 ops_chat_sessions.messages[].interactions 与 ops_agent_interactions.payload。
type OpsInteraction struct {
	Id                  int64                   `json:"id,omitempty"`
	Kind                string                  `json:"kind"` // question / confirmation
	Title               string                  `json:"title"`
	Description         string                  `json:"description,omitempty"`
	RiskLevel           string                  `json:"riskLevel,omitempty"`
	Summary             string                  `json:"summary,omitempty"`
	Sections            []OpsInteractionSection `json:"sections,omitempty"`
	Fields              []OpsInteractionField   `json:"fields,omitempty"`
	Options             []OpsInteractionOption  `json:"options,omitempty"`
	MultiSelect         bool                    `json:"multiSelect,omitempty"`
	AllowCustom         bool                    `json:"allowCustom,omitempty"`
	ConfirmLabel        string                  `json:"confirmLabel,omitempty"`
	CancelLabel         string                  `json:"cancelLabel,omitempty"`
	ConfirmTextRequired string                  `json:"confirmTextRequired,omitempty"`
	Status              string                  `json:"status,omitempty"`
	Result              string                  `json:"result,omitempty"`
	Error               string                  `json:"error,omitempty"`
}

// OpsAgentInteraction 统一交互持久化记录（确认后由服务端装载参数执行动作）
type OpsAgentInteraction struct {
	BaseModel
	UserID     int64      `gorm:"column:user_id;type:bigint;not null;index;comment:操作用户ID" json:"userId"`
	SessionId  int64      `gorm:"column:session_id;type:bigint;not null;index;comment:会话ID" json:"sessionId"`
	RunId      int64      `gorm:"column:run_id;type:bigint;not null;default:0;index;comment:所属 Agent Run ID" json:"runId"`
	ToolCallId string     `gorm:"column:tool_call_id;type:varchar(128);comment:挂起时的工具调用ID" json:"toolCallId"`
	Kind       string     `gorm:"column:kind;type:varchar(20);not null;comment:question/confirmation" json:"kind"`
	Status     string     `gorm:"column:status;type:varchar(20);not null;default:'pending';index;comment:交互状态" json:"status"`
	RiskLevel  string     `gorm:"column:risk_level;type:varchar(16);not null;default:'low';comment:风险等级" json:"riskLevel"`
	Title      string     `gorm:"column:title;type:varchar(255);not null;comment:标题" json:"title"`
	ToolName   string     `gorm:"column:tool_name;type:varchar(100);comment:关联动作工具名" json:"toolName"`
	Args       string     `gorm:"column:args;type:mediumtext;comment:动作参数JSON" json:"-"`
	Payload    string     `gorm:"column:payload;type:mediumtext;comment:交互载荷JSON" json:"-"`
	Response   string     `gorm:"column:response;type:mediumtext;comment:用户响应JSON" json:"-"`
	Result     string     `gorm:"column:result;type:mediumtext;comment:执行结果" json:"result"`
	Error      string     `gorm:"column:error;type:text;comment:错误信息" json:"error"`
	ResolvedAt *time.Time `gorm:"column:resolved_at;type:datetime;comment:处理时间" json:"resolvedAt"`
}

func (OpsAgentInteraction) TableName() string {
	return "ops_agent_interactions"
}
