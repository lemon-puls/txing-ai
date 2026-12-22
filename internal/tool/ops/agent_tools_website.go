package ops

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/cloudwego/eino/components/tool"
	toolutils "github.com/cloudwego/eino/components/tool/utils"
	"gorm.io/gorm"

	"txing-ai/internal/domain"
)

const (
	WebsiteListToolName     = "website_list"
	WebsiteFetchNewToolName = "website_fetch"
	WebsiteSaveToolName     = "website_save"
	WebsiteDeleteToolName   = "website_delete"
)

type agentWebsiteListReq struct {
	Keyword string `json:"keyword,omitempty"`
	Tag     string `json:"tag,omitempty"`
	Status  *int   `json:"status,omitempty"`
	Limit   int    `json:"limit,omitempty"`
}

type agentWebsiteItem struct {
	Id          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Url         string `json:"url"`
	Avatar      string `json:"avatar,omitempty"`
	Tags        string `json:"tags"`
	Sort        int    `json:"sort"`
	Status      int    `json:"status"`
}

type agentWebsiteListResult struct {
	Total    int64              `json:"total"`
	Websites []agentWebsiteItem `json:"websites"`
}

func (d OpsToolDeps) agentListWebsites(ctx context.Context, req *agentWebsiteListReq) (agentWebsiteListResult, error) {
	limit := req.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 50 {
		limit = 50
	}
	q := d.DB.WithContext(ctx).Model(&domain.Website{})
	if kw := strings.TrimSpace(req.Keyword); kw != "" {
		like := "%" + escapeBlogLike(kw) + "%"
		q = q.Where("(name LIKE ? OR description LIKE ? OR url LIKE ?)", like, like, like)
	}
	if tag := strings.TrimSpace(req.Tag); tag != "" {
		q = q.Where("tags LIKE ?", "%"+escapeBlogLike(tag)+"%")
	}
	if req.Status != nil {
		q = q.Where("status = ?", *req.Status)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return agentWebsiteListResult{}, err
	}
	var rows []domain.Website
	if err := q.Order("sort ASC, id ASC").Limit(limit).Find(&rows).Error; err != nil {
		return agentWebsiteListResult{}, err
	}
	items := make([]agentWebsiteItem, 0, len(rows))
	for i := range rows {
		w := &rows[i]
		items = append(items, agentWebsiteItem{
			Id: w.Id, Name: w.Name, Description: w.Description, Url: w.Url,
			Avatar: w.Avatar, Tags: w.Tags, Sort: w.Sort, Status: w.Status,
		})
	}
	return agentWebsiteListResult{Total: total, Websites: items}, nil
}

type agentWebsiteSaveReq struct {
	Id          int64    `json:"id,omitempty"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Url         string   `json:"url"`
	Avatar      string   `json:"avatar,omitempty"`
	Tags        []string `json:"tags"`
	Sort        *int     `json:"sort,omitempty"`
	Status      *int     `json:"status,omitempty"`
}

// normalizeAgentWebsite 校验并规范化网站保存参数（返回标准化请求 + 原记录）
func (d OpsToolDeps) normalizeAgentWebsite(ctx context.Context, req *agentWebsiteSaveReq) (*agentWebsiteSaveReq, *domain.Website, error) {
	var existing *domain.Website
	next := *req
	if req.Id > 0 {
		var row domain.Website
		if err := d.DB.WithContext(ctx).First(&row, req.Id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, nil, fmt.Errorf("网站不存在（id=%d）", req.Id)
			}
			return nil, nil, err
		}
		existing = &row
		if strings.TrimSpace(next.Name) == "" {
			next.Name = row.Name
		}
		if strings.TrimSpace(next.Description) == "" {
			next.Description = row.Description
		}
		if strings.TrimSpace(next.Url) == "" {
			next.Url = row.Url
		}
		if next.Avatar == "" {
			next.Avatar = row.Avatar
		}
		if len(next.Tags) == 0 && strings.TrimSpace(row.Tags) != "" {
			for _, t := range strings.Split(row.Tags, ",") {
				if t = strings.TrimSpace(t); t != "" {
					next.Tags = append(next.Tags, t)
				}
			}
		}
	}
	next.Name = strings.TrimSpace(next.Name)
	next.Description = strings.TrimSpace(next.Description)
	rawURL := strings.TrimSpace(next.Url)
	if rawURL != "" && !strings.Contains(rawURL, "://") {
		rawURL = "https://" + rawURL
	}
	parsed, err := url.Parse(rawURL)
	if err != nil || !isValidHost(parsed) || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return nil, existing, fmt.Errorf("URL 不合法，必须是完整的 http(s) 地址")
	}
	next.Url = parsed.Scheme + "://" + parsed.Host + strings.TrimSuffix(parsed.Path, "/")
	if n := len([]rune(next.Name)); n < 2 || n > 50 {
		return nil, existing, fmt.Errorf("网站名称长度需在 2-50 个字之间，当前 %d 个字", n)
	}
	if next.Description == "" {
		return nil, existing, fmt.Errorf("网站描述不能为空")
	}
	if n := len([]rune(next.Description)); n > 200 {
		return nil, existing, fmt.Errorf("网站描述不能超过 200 个字，当前 %d 个字", n)
	}
	next.Tags = reorderTagsPresetFirst(normalizeTags(next.Tags))
	if len(next.Tags) == 0 {
		return nil, existing, fmt.Errorf("至少需要 1 个标签")
	}
	var dup domain.Website
	dq := d.DB.WithContext(ctx).Where("url = ?", next.Url)
	if req.Id > 0 {
		dq = dq.Where("id <> ?", req.Id)
	}
	if err := dq.First(&dup).Error; err == nil {
		return nil, existing, fmt.Errorf("该网站地址已存在（id=%d %s），请勿重复录入", dup.Id, dup.Name)
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, existing, err
	}
	return &next, existing, nil
}

func (d OpsToolDeps) agentSaveWebsite(ctx context.Context, req *agentWebsiteSaveReq) (AgentToolResult, error) {
	next, existing, err := d.normalizeAgentWebsite(ctx, req)
	if err != nil {
		return AgentToolResult{Status: "error", Message: err.Error()}, nil
	}
	sortVal, statusVal := 0, 1
	if existing != nil {
		sortVal, statusVal = existing.Sort, existing.Status
	}
	if next.Sort != nil {
		sortVal = *next.Sort
	}
	if next.Status != nil {
		if *next.Status != 0 && *next.Status != 1 {
			return AgentToolResult{Status: "error", Message: "status 只能为 0（禁用）或 1（启用）"}, nil
		}
		statusVal = *next.Status
	}
	args := map[string]interface{}{
		"id": next.Id, "name": next.Name, "description": next.Description,
		"url": next.Url, "avatar": next.Avatar, "tags": next.Tags,
		"sort": sortVal, "status": statusVal,
	}
	title := fmt.Sprintf("录入网站：%s", next.Name)
	if next.Id > 0 {
		title = fmt.Sprintf("优化网站：%s", next.Name)
	}
	interaction := domain.OpsInteraction{
		Title: title,
		Sections: []domain.OpsInteractionSection{
			kvSection("网站信息",
				domain.OpsInteractionKV{Label: "名称", Value: next.Name},
				domain.OpsInteractionKV{Label: "地址", Value: next.Url},
				domain.OpsInteractionKV{Label: "描述", Value: next.Description},
				domain.OpsInteractionKV{Label: "标签", Value: strings.Join(next.Tags, ", ")},
				domain.OpsInteractionKV{Label: "状态", Value: fmt.Sprintf("%d（1启用/0禁用）", statusVal)},
			),
		},
		ConfirmLabel: "确认保存网站",
	}
	return d.newConfirmationInteraction(ctx, WebsiteSaveToolName, domain.OpsRiskLevelMedium, args, &interaction)
}

type agentWebsiteDeleteReq struct {
	Id int64 `json:"id"`
}

func (d OpsToolDeps) agentDeleteWebsite(ctx context.Context, req *agentWebsiteDeleteReq) (AgentToolResult, error) {
	var w domain.Website
	if err := d.DB.WithContext(ctx).First(&w, req.Id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return AgentToolResult{Status: "error", Message: fmt.Sprintf("网站不存在（id=%d）", req.Id)}, nil
		}
		return AgentToolResult{}, err
	}
	args := map[string]interface{}{"id": w.Id}
	interaction := domain.OpsInteraction{
		Title:               fmt.Sprintf("删除网站：%s", w.Name),
		Description:         "删除后该导航站点将不可恢复。",
		ConfirmTextRequired: "确认删除",
		Sections: []domain.OpsInteractionSection{
			alertSection("danger", fmt.Sprintf("高风险操作：将删除网站「%s」（%s）", w.Name, w.Url)),
		},
		ConfirmLabel: "确认删除",
	}
	return d.newConfirmationInteraction(ctx, WebsiteDeleteToolName, domain.OpsRiskLevelHigh, args, &interaction)
}

func init() {
	RegisterAgentAction(AgentAction{
		ToolName:  WebsiteSaveToolName,
		RiskLevel: domain.OpsRiskLevelMedium,
		Execute: func(ctx context.Context, deps OpsToolDeps, args map[string]interface{}, values map[string]interface{}) (string, error) {
			req, err := decodeAgentArgs[agentWebsiteSaveReq](args)
			if err != nil {
				return "", err
			}
			// 执行前再校验一次（防止确认期间重复 URL 等状态变化）
			next, _, err := deps.normalizeAgentWebsite(ctx, &req)
			if err != nil {
				return "", err
			}
			avatar := next.Avatar
			if deps.COS != nil {
				avatar = deps.COS.ConvertObjectPath(avatar)
			}
			sortVal, statusVal := 0, 1
			if next.Sort != nil {
				sortVal = *next.Sort
			}
			if next.Status != nil {
				statusVal = *next.Status
			}
			if next.Id > 0 {
				var row domain.Website
				if err := deps.DB.WithContext(ctx).First(&row, next.Id).Error; err != nil {
					return "", err
				}
				row.Name = next.Name
				row.Description = next.Description
				row.Url = next.Url
				if avatar != "" {
					row.Avatar = avatar
				}
				row.Tags = strings.Join(next.Tags, ",")
				if next.Sort != nil {
					row.Sort = sortVal
				}
				if next.Status != nil {
					row.Status = statusVal
				}
				if err := deps.DB.WithContext(ctx).Save(&row).Error; err != nil {
					return "", err
				}
				return fmt.Sprintf("✅ 网站「%s」已更新（id=%d）。", row.Name, row.Id), nil
			}
			row := &domain.Website{
				Name: next.Name, Description: next.Description, Url: next.Url,
				Avatar: avatar, Tags: strings.Join(next.Tags, ","), Sort: sortVal, Status: statusVal,
			}
			if err := deps.DB.WithContext(ctx).Create(row).Error; err != nil {
				return "", err
			}
			return fmt.Sprintf("✅ 网站「%s」已录入（id=%d）。", row.Name, row.Id), nil
		},
	})
	RegisterAgentAction(AgentAction{
		ToolName:  WebsiteDeleteToolName,
		RiskLevel: domain.OpsRiskLevelHigh,
		Execute: func(ctx context.Context, deps OpsToolDeps, args map[string]interface{}, values map[string]interface{}) (string, error) {
			req, err := decodeAgentArgs[agentWebsiteDeleteReq](args)
			if err != nil {
				return "", err
			}
			var row domain.Website
			if err := deps.DB.WithContext(ctx).First(&row, req.Id).Error; err != nil {
				return "", fmt.Errorf("网站不存在")
			}
			if err := deps.DB.WithContext(ctx).Delete(&row).Error; err != nil {
				return "", err
			}
			return fmt.Sprintf("✅ 网站「%s」已删除。", row.Name), nil
		},
	})
}

func websiteAgentTools(deps OpsToolDeps) []tool.BaseTool {
	must := func(t tool.BaseTool, err error) tool.BaseTool {
		if err != nil {
			panic(err)
		}
		return t
	}
	list := must(toolutils.InferTool(
		WebsiteListToolName,
		"查询网站导航列表（只读）：支持 keyword（名称/描述/URL）、tag、status(0/1)、limit。用于收录前查重与优化前获取 id。",
		deps.agentListWebsites))
	fetch := must(toolutils.InferTool(
		WebsiteFetchNewToolName,
		"抓取网站或 GitHub 仓库真实信息（只读）：GitHub 仓库走 GitHub API，其他网页提取标题/描述/正文摘要，并上传站点图标返回 avatarCandidate。生成网站资料前必须先调用，禁止编造抓取结果。",
		deps.fetchWebsite))
	save := must(toolutils.InferTool(
		WebsiteSaveToolName,
		"保存网站导航（写操作，生成统一确认卡片）：新建时不传 id；优化已有网站传 id。传入 name/description/url/avatar/tags/sort/status；确认后才会写入数据库。",
		deps.agentSaveWebsite))
	del := must(toolutils.InferTool(
		WebsiteDeleteToolName,
		"删除网站导航条目（高风险写操作，生成需输入确认文本的统一确认卡片）：传入 id。仅在用户明确要求删除时使用。",
		deps.agentDeleteWebsite))
	return []tool.BaseTool{list, fetch, save, del}
}
