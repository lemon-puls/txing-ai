package site

import (
	"encoding/json"
	"errors"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"txing-ai/internal/domain"
	"txing-ai/internal/dto"
	"txing-ai/internal/global"
	"txing-ai/internal/utils"
	"txing-ai/internal/vo"
)

// featureDef 客户端功能目录：key 与前端路由 meta.feature 一一对应
// Client feature catalog; keys match frontend route meta.feature.
type featureDef struct {
	Key         string
	Name        string
	Description string
	Path        string
}

var featureCatalog = []featureDef{
	{Key: "chat", Name: "AI 对话", Description: "智能对话页面，支持流式对话与多模型切换", Path: "/chat"},
	{Key: "assistant", Name: "AI 助手", Description: "预设助手列表与快捷对话入口", Path: "/assistant"},
	{Key: "websites", Name: "网站导航", Description: "精选网站导航页面", Path: "/websites"},
	{Key: "workflow", Name: "AI 应用市场", Description: "工作流应用市场与应用执行页", Path: "/workflow"},
	{Key: "blog", Name: "博客", Description: "博客文章列表、详情、归档、标签与系列", Path: "/blog"},
	{Key: "hotspot", Name: "热点", Description: "技术热点日报页面", Path: "/hotspot"},
	{Key: "wiki", Name: "知识库", Description: "知识库浏览与页面详情", Path: "/wiki"},
	{Key: "about", Name: "关于作者", Description: "个人介绍与项目作品页面", Path: "/about"},
}

// defaultFeatureStates 默认全部开放
func defaultFeatureStates() map[string]bool {
	states := make(map[string]bool, len(featureCatalog))
	for _, f := range featureCatalog {
		states[f.Key] = true
	}
	return states
}

// parseFeatureStates 将库内 JSON 合并到默认值：未知键忽略，缺失键默认开放
func parseFeatureStates(raw string) map[string]bool {
	states := defaultFeatureStates()
	if strings.TrimSpace(raw) == "" {
		return states
	}
	var saved map[string]bool
	if err := json.Unmarshal([]byte(raw), &saved); err != nil {
		return states
	}
	for _, f := range featureCatalog {
		if v, ok := saved[f.Key]; ok {
			states[f.Key] = v
		}
	}
	return states
}

// applyFeatureUpdates 校验并合并更新：未知键返回错误，省略的已知键保持原值
func applyFeatureUpdates(current, updates map[string]bool) (map[string]bool, error) {
	known := make(map[string]bool, len(featureCatalog))
	for _, f := range featureCatalog {
		known[f.Key] = true
	}
	next := make(map[string]bool, len(current))
	for k, v := range current {
		next[k] = v
	}
	for k, v := range updates {
		if !known[k] {
			return nil, errors.New("未知功能: " + k)
		}
		next[k] = v
	}
	return next, nil
}

func loadFeatureStates(ctx *gin.Context) (map[string]bool, error) {
	db := utils.GetDBFromContext[*gorm.DB](ctx)
	var row domain.SiteSetting
	err := db.Order("id asc").First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return defaultFeatureStates(), nil
	}
	if err != nil {
		return nil, err
	}
	return parseFeatureStates(row.Features), nil
}

func buildSiteFeaturesVO(states map[string]bool) vo.SiteFeaturesVO {
	items := make([]vo.SiteFeatureVO, 0, len(featureCatalog))
	for _, f := range featureCatalog {
		items = append(items, vo.SiteFeatureVO{
			Key:         f.Key,
			Name:        f.Name,
			Description: f.Description,
			Path:        f.Path,
			Enabled:     states[f.Key],
		})
	}
	return vo.SiteFeaturesVO{Features: items}
}

// PublicFeatures 客户端功能开关（公开）
// @Summary 客户端功能开关（公开）
// @Description 返回客户端各页面功能是否开放，前端用于隐藏导航与拦截路由
// @Tags 站点设置
// @Produce json
// @Success 200 {object} utils.Response{data=vo.SiteFeaturesVO}
// @Router /api/site/features [get]
func PublicFeatures(ctx *gin.Context) {
	states, err := loadFeatureStates(ctx)
	if err != nil {
		utils.ErrorWithMsg(ctx, "获取功能开关失败", err)
		return
	}
	utils.OkWithData(ctx, buildSiteFeaturesVO(states))
}

// AdminGetFeatures 获取客户端功能开关（管理端）
// @Summary 获取客户端功能开关（管理端）
// @Description 返回全部客户端功能开关
// @Tags 站点设置
// @Produce json
// @Success 200 {object} utils.Response{data=vo.SiteFeaturesVO}
// @Router /api/admin/site/features [get]
func AdminGetFeatures(ctx *gin.Context) {
	states, err := loadFeatureStates(ctx)
	if err != nil {
		utils.ErrorWithMsg(ctx, "获取功能开关失败", err)
		return
	}
	utils.OkWithData(ctx, buildSiteFeaturesVO(states))
}

// AdminUpdateFeatures 更新客户端功能开关（管理端）
// @Summary 更新客户端功能开关（管理端）
// @Description 仅更新传入的已知功能键，省略的键保持原值；未知键返回参数错误
// @Tags 站点设置
// @Accept json
// @Produce json
// @Param data body dto.UpdateSiteFeaturesReq true "功能开关"
// @Success 200 {object} utils.Response{data=vo.SiteFeaturesVO}
// @Router /api/admin/site/features [put]
func AdminUpdateFeatures(ctx *gin.Context) {
	var req dto.UpdateSiteFeaturesReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	if len(req.Features) == 0 {
		utils.ErrorWithCodeAndMsg(ctx, global.CodeInvalidParams, "请提供需要更新的功能开关", nil)
		return
	}
	current, err := loadFeatureStates(ctx)
	if err != nil {
		utils.ErrorWithMsg(ctx, "获取功能开关失败", err)
		return
	}
	next, err := applyFeatureUpdates(current, req.Features)
	if err != nil {
		utils.ErrorWithCodeAndMsg(ctx, global.CodeInvalidParams, err.Error(), err)
		return
	}
	raw, err := json.Marshal(next)
	if err != nil {
		utils.ErrorWithMsg(ctx, "保存功能开关失败", err)
		return
	}

	db := utils.GetDBFromContext[*gorm.DB](ctx)
	var row domain.SiteSetting
	err = db.Order("id asc").First(&row).Error
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		row = domain.SiteSetting{Features: string(raw)}
		if err := db.Create(&row).Error; err != nil {
			utils.ErrorWithMsg(ctx, "保存功能开关失败", err)
			return
		}
	case err != nil:
		utils.ErrorWithMsg(ctx, "保存功能开关失败", err)
		return
	default:
		row.Features = string(raw)
		if err := db.Save(&row).Error; err != nil {
			utils.ErrorWithMsg(ctx, "保存功能开关失败", err)
			return
		}
	}

	utils.OkWithData(ctx, buildSiteFeaturesVO(next))
}
