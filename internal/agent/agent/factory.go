package agent

import (
	"fmt"
	"txing-ai/internal/iface"
)

// AgentType represents the type of agent to create
type AgentType string

const (
	// GeneralAgentType is a general-purpose agent
	GeneralAgentType AgentType = "general"
	// ResumeAgentType is an agent for resume optimation
	ResumeAgentType = "resume"
	// TravelAgentType is an agent for travel guide generation
	TravelAgentType = "travel"
)

// AgentFactory creates agents of different types
type AgentFactory interface {
	// CreateAgent creates an agent of the specified type
	CreateAgent(agentType AgentType) (Agent, error)
}

// SimpleAgentFactory is a basic implementation of AgentFactory
type SimpleAgentFactory struct {
	// Registry of agent constructors
	constructors map[AgentType]func() Agent
}

// 接口实现校验
var _ AgentFactory = (*SimpleAgentFactory)(nil)

// NewSimpleAgentFactory creates a new simple agent factory
func NewSimpleAgentFactory(res iface.ResourceProvider) AgentFactory {
	factory := SimpleAgentFactory{
		constructors: make(map[AgentType]func() Agent),
	}
	// 注册一个通用 agent 类型
	factory.RegisterAgentType(GeneralAgentType, func() Agent {
		return NewGeneralAgent(res)
	})
	factory.RegisterAgentType(ResumeAgentType, func() Agent {
		return NewResumeAgent(res)
	})
	factory.RegisterAgentType(TravelAgentType, func() Agent {
		return NewTravelAgent(res)
	})
	return &factory
}

// RegisterAgentType registers a constructor for an agent type
func (f *SimpleAgentFactory) RegisterAgentType(agentType AgentType, constructor func() Agent) {
	f.constructors[agentType] = constructor
}

// CreateAgent creates an agent of the specified type.
// 注意：Agent 实例在 ExecuteStream 中会保存本次请求绑定的 graph/callback，不能跨请求共享，
// 因此这里每次创建新实例（构造仅组装静态工具与提示词，开销很小）。
func (f *SimpleAgentFactory) CreateAgent(agentType AgentType) (Agent, error) {
	constructor, exists := f.constructors[agentType]
	if !exists {
		return nil, fmt.Errorf("unknown agent type: %s", agentType)
	}

	return constructor(), nil
}
