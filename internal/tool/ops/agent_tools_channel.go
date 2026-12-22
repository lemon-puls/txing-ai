package ops

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/components/tool"
	toolutils "github.com/cloudwego/eino/components/tool/utils"
	"gorm.io/gorm"

	"txing-ai/internal/domain"
	"txing-ai/internal/global"
)

const (
	ChannelListNewToolName = "channel_list"
	ChannelSaveToolName    = "channel_save"
	ChannelDeleteToolName  = "channel_delete"
)

type agentChannelSaveReq struct {
	Id          int64                 `json:"id,omitempty"`
	Name        string                `json:"name"`
	ChannelType string                `json:"channelType"`
	Endpoint    string                `json:"endpoint"`
	Priority    int                   `json:"priority"`
	Weight      int                   `json:"weight"`
	Retry       int                   `json:"retry"`
	Models      []string              `json:"models"`
	Status      bool                  `json:"status"`
	Mappings    []global.ModelMapping `json:"mappings,omitempty"`
}

func (d OpsToolDeps) validateAgentChannel(ctx context.Context, req *agentChannelSaveReq) (*channelPreviewResult, error) {
	preview, err := d.previewChannel(ctx, &channelPreviewRequest{
		Id: req.Id, Name: req.Name, ChannelType: req.ChannelType, Endpoint: req.Endpoint,
		Priority: req.Priority, Weight: req.Weight, Retry: req.Retry,
		Models: req.Models, Status: req.Status, Mappings: req.Mappings,
	})
	if err != nil {
		return nil, err
	}
	return &preview, nil
}

func (d OpsToolDeps) agentSaveChannel(ctx context.Context, req *agentChannelSaveReq) (AgentToolResult, error) {
	preview, err := d.validateAgentChannel(ctx, req)
	if err != nil {
		return AgentToolResult{}, err
	}
	if preview.Status != "ok" || preview.Proposal == nil {
		return AgentToolResult{Status: "error", Message: preview.Message}, nil
	}
	p := preview.Proposal
	args := map[string]interface{}{
		"id": p.Id, "name": p.Name, "channelType": p.ChannelType, "endpoint": p.Endpoint,
		"priority": p.Priority, "weight": p.Weight, "retry": p.Retry,
		"models": p.Models, "status": p.Status, "mappings": p.Mappings,
	}
	secretField := domain.OpsInteractionField{
		Key: "secret", Label: "API 密钥", Type: "secret",
		Placeholder: "由管理员在此填写，AI 不会读取或记录密钥",
		Help:        "多个密钥可用换行分隔（与渠道管理页一致）",
	}
	if p.Id == 0 {
		secretField.Required = true
	} else {
		secretField.Placeholder = "留空保持原密钥不变"
		secretField.Help = "密钥不会被 AI 读取；仅在需要更换时填写"
	}
	title := fmt.Sprintf("录入渠道：%s", p.Name)
	if p.Id > 0 {
		title = fmt.Sprintf("优化渠道：%s", p.Name)
	}
	sections := []domain.OpsInteractionSection{
		kvSection("渠道配置",
			domain.OpsInteractionKV{Label: "名称", Value: p.Name},
			domain.OpsInteractionKV{Label: "类型", Value: p.ChannelType},
			domain.OpsInteractionKV{Label: "服务地址", Value: p.Endpoint},
			domain.OpsInteractionKV{Label: "模型", Value: strings.Join(p.Models, ", ")},
			domain.OpsInteractionKV{Label: "调度", Value: fmt.Sprintf("优先级 %d / 权重 %d / 重试 %d", p.Priority, p.Weight, p.Retry)},
			domain.OpsInteractionKV{Label: "状态", Value: fmt.Sprintf("%v", p.Status)},
		),
	}
	if preview.Message != "" && preview.Message != "校验通过" {
		sections = append(sections, alertSection("warning", preview.Message))
	}
	interaction := domain.OpsInteraction{
		Title:        title,
		Description:  "渠道配置会影响线上模型路由；密钥由管理员在确认卡片中填写，不会进入对话记录。",
		Sections:     sections,
		Fields:       []domain.OpsInteractionField{secretField},
		ConfirmLabel: "确认保存渠道",
	}
	return d.newConfirmationInteraction(ctx, ChannelSaveToolName, domain.OpsRiskLevelMedium, args, &interaction)
}

type agentChannelDeleteReq struct {
	Id int64 `json:"id"`
}

func (d OpsToolDeps) agentDeleteChannel(ctx context.Context, req *agentChannelDeleteReq) (AgentToolResult, error) {
	var c domain.Channel
	if err := d.DB.WithContext(ctx).First(&c, req.Id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return AgentToolResult{Status: "error", Message: fmt.Sprintf("渠道不存在（id=%d）", req.Id)}, nil
		}
		return AgentToolResult{}, err
	}
	interaction := domain.OpsInteraction{
		Title:               fmt.Sprintf("删除渠道：%s", c.Name),
		Description:         "删除渠道会导致使用该渠道的模型不可用，请确认。",
		ConfirmTextRequired: "确认删除",
		Sections: []domain.OpsInteractionSection{
			alertSection("danger", fmt.Sprintf("高风险操作：将删除渠道「%s」（id=%d，类型 %s）", c.Name, c.Id, c.Type)),
		},
		ConfirmLabel: "确认删除",
	}
	return d.newConfirmationInteraction(ctx, ChannelDeleteToolName, domain.OpsRiskLevelHigh, map[string]interface{}{"id": c.Id}, &interaction)
}

func init() {
	RegisterAgentAction(AgentAction{
		ToolName:  ChannelSaveToolName,
		RiskLevel: domain.OpsRiskLevelMedium,
		Execute: func(ctx context.Context, deps OpsToolDeps, args map[string]interface{}, values map[string]interface{}) (string, error) {
			req, err := decodeAgentArgs[agentChannelSaveReq](args)
			if err != nil {
				return "", err
			}
			var secret string
			secretProvided := false
			if v, ok := values["secret"]; ok {
				if s, ok := v.(string); ok {
					secret = strings.TrimSpace(s)
					secretProvided = secret != ""
				}
			}
			if req.Id > 0 {
				var existing domain.Channel
				if err := deps.DB.WithContext(ctx).First(&existing, req.Id).Error; err != nil {
					return "", fmt.Errorf("渠道不存在")
				}
				if secret == "" {
					secret = existing.Secret
				}
			}
			if secret == "" {
				return "", fmt.Errorf("必须填写 API 密钥")
			}
			preview, err := deps.validateAgentChannel(ctx, &req)
			if err != nil {
				return "", err
			}
			if preview.Status != "ok" || preview.Proposal == nil {
				return "", fmt.Errorf("%s", preview.Message)
			}
			p := preview.Proposal
			if p.Id > 0 {
				var row domain.Channel
				if err := deps.DB.WithContext(ctx).First(&row, p.Id).Error; err != nil {
					return "", fmt.Errorf("渠道不存在")
				}
				row.Name = p.Name
				row.Type = p.ChannelType
				row.Endpoint = p.Endpoint
				row.Priority = p.Priority
				row.Weight = p.Weight
				row.Retry = p.Retry
				row.Models = p.Models
				row.Status = p.Status
				row.Mappings = p.Mappings
				row.Secret = secret
				if err := deps.DB.WithContext(ctx).Save(&row).Error; err != nil {
					return "", err
				}
				secretAction := "保留"
				if secretProvided {
					secretAction = "更新"
				}
				return fmt.Sprintf("✅ 渠道「%s」已更新（id=%d），密钥已%s。", row.Name, row.Id, secretAction), nil
			}
			row := &domain.Channel{
				Name: p.Name, Type: p.ChannelType, Endpoint: p.Endpoint,
				Priority: p.Priority, Weight: p.Weight, Retry: p.Retry,
				Models: p.Models, Status: p.Status, Mappings: p.Mappings, Secret: secret,
			}
			if err := deps.DB.WithContext(ctx).Create(row).Error; err != nil {
				return "", err
			}
			return fmt.Sprintf("✅ 渠道「%s」已录入（id=%d）。", row.Name, row.Id), nil
		},
	})
	RegisterAgentAction(AgentAction{
		ToolName:  ChannelDeleteToolName,
		RiskLevel: domain.OpsRiskLevelHigh,
		Execute: func(ctx context.Context, deps OpsToolDeps, args map[string]interface{}, values map[string]interface{}) (string, error) {
			req, err := decodeAgentArgs[agentChannelDeleteReq](args)
			if err != nil {
				return "", err
			}
			var row domain.Channel
			if err := deps.DB.WithContext(ctx).First(&row, req.Id).Error; err != nil {
				return "", fmt.Errorf("渠道不存在")
			}
			if err := deps.DB.WithContext(ctx).Delete(&row).Error; err != nil {
				return "", err
			}
			return fmt.Sprintf("✅ 渠道「%s」已删除。", row.Name), nil
		},
	})
}

func channelAgentTools(deps OpsToolDeps) []tool.BaseTool {
	must := func(t tool.BaseTool, err error) tool.BaseTool {
		if err != nil {
			panic(err)
		}
		return t
	}
	list := must(toolutils.InferTool(
		ChannelListNewToolName,
		"查询渠道列表（只读，密钥已脱敏）：返回 id/名称/类型/服务地址/优先级/权重/重试/模型/状态/映射，以及 availableModels（平台已录入模型）。录入或优化渠道前先调用；models 只能从 availableModels 或已有渠道原值中选择。",
		deps.listChannels))
	save := must(toolutils.InferTool(
		ChannelSaveToolName,
		"保存渠道配置（写操作，生成统一确认卡片；密钥输入框由管理员在卡片内填写，AI 不接触密钥）：新建不传 id，优化传 id；传入名称/类型/服务地址/优先级/权重/重试/模型列表/状态/映射；确认后写入。",
		deps.agentSaveChannel))
	del := must(toolutils.InferTool(
		ChannelDeleteToolName,
		"删除渠道（高风险写操作，生成需输入确认文本的统一确认卡片）：传入 id；仅在用户明确要求删除时使用。",
		deps.agentDeleteChannel))
	return []tool.BaseTool{list, save, del}
}
