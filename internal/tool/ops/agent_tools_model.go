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
)

const (
	ModelListNewToolName = "model_list"
	ModelSaveToolName    = "model_save"
	ModelDeleteToolName  = "model_delete"
)

type agentModelSaveReq struct {
	Id          int64    `json:"id,omitempty"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Default     bool     `json:"default"`
	HighContext bool     `json:"high_context"`
	Multimodal  bool     `json:"multimodal"`
	Capability  string   `json:"capability,omitempty"` // text/image
	Avatar      string   `json:"avatar,omitempty"`
	Tags        []string `json:"tags"`
}

func normalizeAgentModelCapability(c string) string {
	if strings.EqualFold(strings.TrimSpace(c), "image") {
		return "image"
	}
	return "text"
}

func (d OpsToolDeps) agentSaveModel(ctx context.Context, req *agentModelSaveReq) (AgentToolResult, error) {
	origCap := req.Capability
	preview, err := d.previewModel(ctx, &modelPreviewRequest{
		Id: req.Id, Name: req.Name, Description: req.Description,
		Default: req.Default, HighContext: req.HighContext, Multimodal: req.Multimodal,
		Avatar: req.Avatar, Tags: req.Tags,
	})
	if err != nil {
		return AgentToolResult{}, err
	}
	if preview.Status != "ok" || preview.Proposal == nil {
		return AgentToolResult{Status: "error", Message: preview.Message}, nil
	}
	p := preview.Proposal
	capability := normalizeAgentModelCapability(origCap)
	if origCap == "" && req.Id > 0 {
		var existing domain.Model
		if err := d.DB.WithContext(ctx).First(&existing, req.Id).Error; err == nil {
			capability = normalizeAgentModelCapability(existing.Capability)
		}
	}
	tagList := make([]string, 0, 3)
	for _, tag := range strings.Split(p.Tags, ",") {
		if tag = strings.TrimSpace(tag); tag != "" {
			tagList = append(tagList, tag)
		}
	}
	args := map[string]interface{}{
		"id": req.Id, "name": p.Name, "description": p.Description,
		"default": p.Default, "high_context": p.HighContext, "multimodal": p.Multimodal,
		"capability": capability, "avatar": p.Avatar, "tags": tagList,
	}
	title := fmt.Sprintf("录入模型：%s", p.Name)
	if req.Id > 0 {
		title = fmt.Sprintf("优化模型：%s", p.Name)
	}
	interaction := domain.OpsInteraction{
		Title: title,
		Sections: []domain.OpsInteractionSection{
			kvSection("模型信息",
				domain.OpsInteractionKV{Label: "名称", Value: p.Name},
				domain.OpsInteractionKV{Label: "描述", Value: p.Description},
				domain.OpsInteractionKV{Label: "能力", Value: capability},
				domain.OpsInteractionKV{Label: "高上下文", Value: fmt.Sprintf("%v", p.HighContext)},
				domain.OpsInteractionKV{Label: "多模态", Value: fmt.Sprintf("%v", p.Multimodal)},
				domain.OpsInteractionKV{Label: "默认模型", Value: fmt.Sprintf("%v", p.Default)},
				domain.OpsInteractionKV{Label: "标签", Value: p.Tags},
			),
		},
		ConfirmLabel: "确认保存模型",
	}
	return d.newConfirmationInteraction(ctx, ModelSaveToolName, domain.OpsRiskLevelMedium, args, &interaction)
}

type agentModelDeleteReq struct {
	Id int64 `json:"id"`
}

func (d OpsToolDeps) agentDeleteModel(ctx context.Context, req *agentModelDeleteReq) (AgentToolResult, error) {
	var m domain.Model
	if err := d.DB.WithContext(ctx).First(&m, req.Id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return AgentToolResult{Status: "error", Message: fmt.Sprintf("模型不存在（id=%d）", req.Id)}, nil
		}
		return AgentToolResult{}, err
	}
	interaction := domain.OpsInteraction{
		Title:               fmt.Sprintf("删除模型：%s", m.Name),
		Description:         "删除后引用该模型的渠道/流程可能无法正常路由，请确认。",
		ConfirmTextRequired: "确认删除",
		Sections: []domain.OpsInteractionSection{
			alertSection("danger", fmt.Sprintf("高风险操作：将删除模型「%s」（id=%d）", m.Name, m.Id)),
		},
		ConfirmLabel: "确认删除",
	}
	return d.newConfirmationInteraction(ctx, ModelDeleteToolName, domain.OpsRiskLevelHigh, map[string]interface{}{"id": m.Id}, &interaction)
}

func init() {
	RegisterAgentAction(AgentAction{
		ToolName:  ModelSaveToolName,
		RiskLevel: domain.OpsRiskLevelMedium,
		Execute: func(ctx context.Context, deps OpsToolDeps, args map[string]interface{}, values map[string]interface{}) (string, error) {
			req, err := decodeAgentArgs[agentModelSaveReq](args)
			if err != nil {
				return "", err
			}
			// 执行时重新校验名称/重复
			preview, err := deps.previewModel(ctx, &modelPreviewRequest{
				Id: req.Id, Name: req.Name, Description: req.Description,
				Default: req.Default, HighContext: req.HighContext, Multimodal: req.Multimodal,
				Avatar: req.Avatar, Tags: req.Tags,
			})
			if err != nil {
				return "", err
			}
			if preview.Status != "ok" || preview.Proposal == nil {
				return "", fmt.Errorf("%s", preview.Message)
			}
			p := preview.Proposal
			avatar := p.Avatar
			if deps.COS != nil {
				avatar = deps.COS.ConvertObjectPath(avatar)
			}
			capability := normalizeAgentModelCapability(req.Capability)
			if req.Id > 0 {
				var row domain.Model
				if err := deps.DB.WithContext(ctx).First(&row, req.Id).Error; err != nil {
					return "", fmt.Errorf("模型不存在")
				}
				row.Name = p.Name
				row.Description = p.Description
				row.Default = p.Default
				row.HighContext = p.HighContext
				row.Multimodal = p.Multimodal
				if req.Capability != "" {
					row.Capability = capability
				}
				if avatar != "" {
					row.Avatar = avatar
				}
				row.Tag = p.Tags
				if err := deps.DB.WithContext(ctx).Save(&row).Error; err != nil {
					return "", err
				}
				return fmt.Sprintf("✅ 模型「%s」已更新（id=%d）。", row.Name, row.Id), nil
			}
			row := &domain.Model{
				Name: p.Name, Description: p.Description, Default: p.Default,
				HighContext: p.HighContext, Multimodal: p.Multimodal,
				Capability: capability, Avatar: avatar, Tag: p.Tags,
			}
			if err := deps.DB.WithContext(ctx).Create(row).Error; err != nil {
				return "", err
			}
			return fmt.Sprintf("✅ 模型「%s」已录入（id=%d）。", row.Name, row.Id), nil
		},
	})
	RegisterAgentAction(AgentAction{
		ToolName:  ModelDeleteToolName,
		RiskLevel: domain.OpsRiskLevelHigh,
		Execute: func(ctx context.Context, deps OpsToolDeps, args map[string]interface{}, values map[string]interface{}) (string, error) {
			req, err := decodeAgentArgs[agentModelDeleteReq](args)
			if err != nil {
				return "", err
			}
			var row domain.Model
			if err := deps.DB.WithContext(ctx).First(&row, req.Id).Error; err != nil {
				return "", fmt.Errorf("模型不存在")
			}
			if err := deps.DB.WithContext(ctx).Delete(&row).Error; err != nil {
				return "", err
			}
			return fmt.Sprintf("✅ 模型「%s」已删除。", row.Name), nil
		},
	})
}

func modelAgentTools(deps OpsToolDeps) []tool.BaseTool {
	must := func(t tool.BaseTool, err error) tool.BaseTool {
		if err != nil {
			panic(err)
		}
		return t
	}
	list := must(toolutils.InferTool(
		ModelListNewToolName,
		"查询平台 AI 模型列表（只读）：支持 keyword、limit；返回 id/名称/描述/标签/高上下文/多模态/默认标记。录入或优化模型前先调用，避免重名。",
		deps.listModels))
	save := must(toolutils.InferTool(
		ModelSaveToolName,
		"保存 AI 模型（写操作，生成统一确认卡片）：新建不传 id；优化已有模型传 id。传入名称、描述、能力开关、capability(text/image)、标签；确认后才会写入数据库。",
		deps.agentSaveModel))
	del := must(toolutils.InferTool(
		ModelDeleteToolName,
		"删除 AI 模型（高风险写操作，生成需输入确认文本的统一确认卡片）：传入 id；仅在用户明确要求删除时使用。",
		deps.agentDeleteModel))
	return []tool.BaseTool{list, save, del}
}
