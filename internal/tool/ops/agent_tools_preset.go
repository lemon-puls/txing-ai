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
	PresetListNewToolName = "preset_list"
	PresetSaveToolName    = "preset_save"
	PresetDeleteToolName  = "preset_delete"
)

type agentPresetSaveReq struct {
	Id          int64    `json:"id,omitempty"`
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Context     string   `json:"context"`
	Tags        []string `json:"tags"`
	Official    bool     `json:"official,omitempty"`
	Avatar      string   `json:"avatar,omitempty"`
}

func (d OpsToolDeps) agentSavePreset(ctx context.Context, req *agentPresetSaveReq) (AgentToolResult, error) {
	preview, err := d.previewPreset(ctx, &presetPreviewRequest{
		Id: req.Id, Name: req.Name, Description: req.Description,
		Context: req.Context, Tags: req.Tags, Official: req.Official,
	})
	if err != nil {
		return AgentToolResult{}, err
	}
	if preview.Status != "ok" || preview.Proposal == nil {
		return AgentToolResult{Status: "error", Message: preview.Message}, nil
	}
	p := preview.Proposal
	tagList := make([]string, 0, 3)
	for _, tag := range strings.Split(p.Tags, ",") {
		if tag = strings.TrimSpace(tag); tag != "" {
			tagList = append(tagList, tag)
		}
	}
	args := map[string]interface{}{
		"id": p.Id, "name": p.Name, "description": p.Description, "context": p.Context,
		"tags": tagList, "official": p.Official, "avatar": req.Avatar,
	}
	title := fmt.Sprintf("录入 AI 助手：%s", p.Name)
	if p.Id > 0 {
		title = fmt.Sprintf("优化 AI 助手：%s", p.Name)
	}
	ctxPreview := p.Context
	if len([]rune(ctxPreview)) > 3000 {
		ctxPreview = string([]rune(ctxPreview)[:3000]) + "\n…（已截断预览）"
	}
	interaction := domain.OpsInteraction{
		Title: title,
		Sections: []domain.OpsInteractionSection{
			kvSection("助手信息",
				domain.OpsInteractionKV{Label: "名称", Value: p.Name},
				domain.OpsInteractionKV{Label: "描述", Value: p.Description},
				domain.OpsInteractionKV{Label: "标签", Value: p.Tags},
				domain.OpsInteractionKV{Label: "官方", Value: fmt.Sprintf("%v", p.Official)},
			),
			markdownSection("系统提示词预览", ctxPreview),
		},
		ConfirmLabel: "确认保存助手",
	}
	return d.newConfirmationInteraction(ctx, PresetSaveToolName, domain.OpsRiskLevelMedium, args, &interaction)
}

type agentPresetDeleteReq struct {
	Id int64 `json:"id"`
}

func (d OpsToolDeps) agentDeletePreset(ctx context.Context, req *agentPresetDeleteReq) (AgentToolResult, error) {
	var p domain.Preset
	if err := d.DB.WithContext(ctx).First(&p, req.Id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return AgentToolResult{Status: "error", Message: fmt.Sprintf("助手预设不存在（id=%d）", req.Id)}, nil
		}
		return AgentToolResult{}, err
	}
	interaction := domain.OpsInteraction{
		Title:               fmt.Sprintf("删除 AI 助手：%s", p.Name),
		Description:         "删除后用户将无法再选择该助手预设，此操作不可恢复。",
		ConfirmTextRequired: "确认删除",
		Sections: []domain.OpsInteractionSection{
			alertSection("danger", fmt.Sprintf("高风险操作：将删除助手预设「%s」（id=%d）", p.Name, p.Id)),
		},
		ConfirmLabel: "确认删除",
	}
	return d.newConfirmationInteraction(ctx, PresetDeleteToolName, domain.OpsRiskLevelHigh, map[string]interface{}{"id": p.Id}, &interaction)
}

func init() {
	RegisterAgentAction(AgentAction{
		ToolName:  PresetSaveToolName,
		RiskLevel: domain.OpsRiskLevelMedium,
		Execute: func(ctx context.Context, deps OpsToolDeps, args map[string]interface{}, values map[string]interface{}) (string, error) {
			req, err := decodeAgentArgs[agentPresetSaveReq](args)
			if err != nil {
				return "", err
			}
			preview, err := deps.previewPreset(ctx, &presetPreviewRequest{
				Id: req.Id, Name: req.Name, Description: req.Description,
				Context: req.Context, Tags: req.Tags, Official: req.Official,
			})
			if err != nil {
				return "", err
			}
			if preview.Status != "ok" || preview.Proposal == nil {
				return "", fmt.Errorf("%s", preview.Message)
			}
			p := preview.Proposal
			avatar := req.Avatar
			if deps.COS != nil {
				avatar = deps.COS.ConvertObjectPath(avatar)
			}
			if p.Id > 0 {
				var row domain.Preset
				if err := deps.DB.WithContext(ctx).First(&row, p.Id).Error; err != nil {
					return "", fmt.Errorf("助手预设不存在")
				}
				row.Name = p.Name
				row.Description = p.Description
				row.Context = p.Context
				row.Tags = p.Tags
				row.Official = p.Official
				if avatar != "" {
					row.Avatar = avatar
				}
				if err := deps.DB.WithContext(ctx).Save(&row).Error; err != nil {
					return "", err
				}
				return fmt.Sprintf("✅ 助手「%s」已更新（id=%d）。", row.Name, row.Id), nil
			}
			uid := deps.UserID
			row := &domain.Preset{
				UserID: &uid, Avatar: avatar, Name: p.Name, Description: p.Description,
				Context: p.Context, Tags: p.Tags, Official: p.Official,
			}
			if err := deps.DB.WithContext(ctx).Create(row).Error; err != nil {
				return "", err
			}
			return fmt.Sprintf("✅ 助手「%s」已创建（id=%d）。", row.Name, row.Id), nil
		},
	})
	RegisterAgentAction(AgentAction{
		ToolName:  PresetDeleteToolName,
		RiskLevel: domain.OpsRiskLevelHigh,
		Execute: func(ctx context.Context, deps OpsToolDeps, args map[string]interface{}, values map[string]interface{}) (string, error) {
			req, err := decodeAgentArgs[agentPresetDeleteReq](args)
			if err != nil {
				return "", err
			}
			var row domain.Preset
			if err := deps.DB.WithContext(ctx).First(&row, req.Id).Error; err != nil {
				return "", fmt.Errorf("助手预设不存在")
			}
			if err := deps.DB.WithContext(ctx).Delete(&row).Error; err != nil {
				return "", err
			}
			return fmt.Sprintf("✅ 助手预设「%s」已删除。", row.Name), nil
		},
	})
}

func presetAgentTools(deps OpsToolDeps) []tool.BaseTool {
	must := func(t tool.BaseTool, err error) tool.BaseTool {
		if err != nil {
			panic(err)
		}
		return t
	}
	list := must(toolutils.InferTool(
		PresetListNewToolName,
		"查询 AI 助手预设列表（只读）：支持 keyword、limit；返回 id/名称/描述/截断系统提示词/标签/官方标记。创建或优化助手前先调用避免重名。",
		deps.listPresets))
	save := must(toolutils.InferTool(
		PresetSaveToolName,
		"保存 AI 助手预设（写操作，生成统一确认卡片）：新建不传 id，优化已有传 id；传入名称、描述、context（系统提示词）、tags（枚举 popular/tools/writing/coding/learning/life/other，最多3个）、official、avatar；确认后写入。",
		deps.agentSavePreset))
	del := must(toolutils.InferTool(
		PresetDeleteToolName,
		"删除 AI 助手预设（高风险写操作，生成需输入确认文本的统一确认卡片）：传入 id；仅在用户明确要求删除时使用。",
		deps.agentDeletePreset))
	return []tool.BaseTool{list, save, del}
}
