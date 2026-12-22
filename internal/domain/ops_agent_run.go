package domain

import "time"

// Agent Run 状态机
const (
	OpsAgentRunStatusRunning            = "running"
	OpsAgentRunStatusWaitingInteraction = "waiting_interaction"
	OpsAgentRunStatusCompleted          = "completed"
	OpsAgentRunStatusFailed             = "failed"
	OpsAgentRunStatusInterrupted        = "interrupted"
	OpsAgentRunStatusCancelled          = "cancelled"
)

// OpsAgentRun 一次 Agent 执行运行（Durable Execution / Checkpoint）。
// 当模型调用写工具或提问工具时，run 挂起为 waiting_interaction，序列化完整 LLM 消息检查点；
// 用户处理交互后从同一 run 的 checkpoint 继续执行，而不是重新开启一轮对话。
type OpsAgentRun struct {
	BaseModel
	UserID               int64      `gorm:"column:user_id;type:bigint;not null;index;comment:操作用户ID" json:"userId"`
	SessionId            int64      `gorm:"column:session_id;type:bigint;not null;index;comment:会话ID" json:"sessionId"`
	Status               string     `gorm:"column:status;type:varchar(24);not null;default:'running';index;comment:running/waiting_interaction/completed/failed/interrupted/cancelled" json:"status"`
	Model                string     `gorm:"column:model;type:varchar(100);comment:模型名" json:"model"`
	SystemPrompt         string     `gorm:"column:system_prompt;type:mediumtext;comment:系统提示词快照" json:"-"`
	Context              string     `gorm:"column:context;type:text;comment:页面上下文JSON" json:"-"`
	Input                string     `gorm:"column:input;type:text;comment:初始输入/审计标识" json:"input"`
	Messages             string     `gorm:"column:messages;type:mediumtext;comment:LLM消息检查点JSON(不含system)" json:"-"`
	PendingInteractionID int64      `gorm:"column:pending_interaction_id;type:bigint;not null;default:0;index;comment:当前等待的交互ID" json:"pendingInteractionId"`
	PendingToolCallID    string     `gorm:"column:pending_tool_call_id;type:varchar(128);comment:挂起时的工具调用ID" json:"pendingToolCallId"`
	Result               string     `gorm:"column:result;type:mediumtext;comment:最终输出" json:"result"`
	Error                string     `gorm:"column:error;type:text;comment:错误信息" json:"error"`
	Rounds               int        `gorm:"column:rounds;type:int;not null;default:0;comment:本次run累计LLM轮次" json:"rounds"`
	ResumeCount          int        `gorm:"column:resume_count;type:int;not null;default:0;comment:挂起恢复次数" json:"resumeCount"`
	CompletedAt          *time.Time `gorm:"column:completed_at;type:datetime;comment:完成时间" json:"completedAt"`
}

func (OpsAgentRun) TableName() string {
	return "ops_agent_runs"
}
