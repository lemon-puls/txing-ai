package aboutme

import (
	"encoding/json"
	"regexp"
	"sort"
	"strings"

	"gorm.io/gorm"

	"github.com/gin-gonic/gin"

	"txing-ai/internal/domain"
	"txing-ai/internal/dto"
	"txing-ai/internal/utils"
	"txing-ai/internal/utils/page"
	"txing-ai/internal/vo"
)

// ============================================================================
// Hero 单例（只允许 1 条；不存在的表返回空对象）
// ============================================================================

// GetHero 获取 Hero 配置
// @Summary 获取 Hero 配置
// @Description 获取关于我页面 Hero 区配置
// @Tags 关于我管理
// @Produce json
// @Success 200 {object} utils.Response{data=vo.AboutMeHeroVO}
// @Router /api/admin/about/hero [get]
func GetHero(ctx *gin.Context) {
	db := utils.GetDBFromContext[*gorm.DB](ctx)
	var hero domain.AboutMeHero
	if err := db.First(&hero).Error; err != nil {
		// 记录不存在时返回空对象
		utils.OkWithData(ctx, vo.AboutMeHeroVO{})
		return
	}
	heroVO := vo.ToAboutMeHeroVO(hero)
	signHeroAvatar(ctx, &heroVO)
	utils.OkWithData(ctx, heroVO)
}

// signHeroAvatar 将 Hero 头像的 COS key 原地换成带签名的临时下载 URL（AvatarImageKey 保留原 key）
// signHeroAvatar replaces the hero avatar COS key in place with a signed temporary
// download URL (AvatarImageKey keeps the raw key)
func signHeroAvatar(ctx *gin.Context, heroVO *vo.AboutMeHeroVO) {
	if heroVO == nil || heroVO.AvatarImageKey == "" {
		return
	}
	client := utils.GetCosClientFromContext[*utils.COSClient](ctx)
	if client == nil {
		return
	}
	if url, err := client.GenerateDownloadPresignedURL(heroVO.AvatarImageKey); err == nil {
		heroVO.AvatarImage = url
	}
}

// UpsertHero 创建或更新 Hero 配置
// @Summary 创建或更新 Hero 配置
// @Description 不存在则创建，存在则更新
// @Tags 关于我管理
// @Accept json
// @Produce json
// @Param data body dto.UpdateAboutMeHeroReq true "Hero 配置"
// @Success 200 {object} utils.Response{data=vo.AboutMeHeroVO}
// @Router /api/admin/about/hero [put]
func UpsertHero(ctx *gin.Context) {
	var req dto.UpdateAboutMeHeroReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	db := utils.GetDBFromContext[*gorm.DB](ctx)
	var hero domain.AboutMeHero
	err := db.First(&hero).Error
	if err == nil {
		hero.AvatarText = req.AvatarText
		hero.AvatarImage = req.AvatarImage
		hero.StatusText = req.StatusText
		hero.Name = req.Name
		hero.Subtitle = req.Subtitle
		if req.QuickQuestions != nil {
			hero.QuickQuestions = req.QuickQuestions
		}
		if err := db.Save(&hero).Error; err != nil {
			utils.ErrorWithMsg(ctx, "更新 Hero 失败", err)
			return
		}
	} else {
		hero = domain.AboutMeHero{
			AvatarText:     req.AvatarText,
			AvatarImage:    req.AvatarImage,
			StatusText:     req.StatusText,
			Name:           req.Name,
			Subtitle:       req.Subtitle,
			QuickQuestions: req.QuickQuestions,
		}
		if err := db.Create(&hero).Error; err != nil {
			utils.ErrorWithMsg(ctx, "创建 Hero 失败", err)
			return
		}
	}
	heroVO := vo.ToAboutMeHeroVO(hero)
	signHeroAvatar(ctx, &heroVO)
	utils.OkWithData(ctx, heroVO)
}

// ============================================================================
// Floating Icon
// ============================================================================

// ListFloatingIcons 浮动图标列表
// @Summary 浮动图标列表
// @Tags 关于我管理
// @Produce json
// @Param page query int true "页码"
// @Param limit query int true "每页数量"
// @Param order_by query string false "排序字段"
// @Param order query string false "排序方式"
// @Success 200 {object} utils.Response
// @Router /api/admin/about/floating-icon/list [get]
func ListFloatingIcons(ctx *gin.Context) {
	var req dto.ListAboutMeFloatingIconReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	db := utils.GetDBFromContext[*gorm.DB](ctx)
	query := db.Model(&domain.AboutMeFloatingIcon{})
	var items []domain.AboutMeFloatingIcon
	pageVo, err := page.Paginate[domain.AboutMeFloatingIcon](query, req.PageRequest, &items)
	if err != nil {
		utils.ErrorWithMsg(ctx, "获取浮动图标失败", err)
		return
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].Sort < items[j].Sort })
	convert := page.Convert(pageVo, vo.ToAboutMeFloatingIconVOs(items))
	utils.OkWithData(ctx, convert)
}

// CreateFloatingIcon 新增浮动图标
// @Summary 新增浮动图标
// @Tags 关于我管理
// @Accept json
// @Produce json
// @Param data body dto.CreateAboutMeFloatingIconReq true "浮动图标"
// @Success 200 {object} utils.Response{data=vo.AboutMeFloatingIconVO}
// @Router /api/admin/about/floating-icon [post]
func CreateFloatingIcon(ctx *gin.Context) {
	var req dto.CreateAboutMeFloatingIconReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	db := utils.GetDBFromContext[*gorm.DB](ctx)
	item := domain.AboutMeFloatingIcon{
		Name:   req.Name,
		Symbol: req.Symbol,
		Sort:   req.Sort,
	}
	if err := db.Create(&item).Error; err != nil {
		utils.ErrorWithMsg(ctx, "创建浮动图标失败", err)
		return
	}
	utils.OkWithData(ctx, vo.ToAboutMeFloatingIconVO(item))
}

// UpdateFloatingIcon 更新浮动图标
// @Summary 更新浮动图标
// @Tags 关于我管理
// @Accept json
// @Produce json
// @Param id path int true "ID"
// @Param data body dto.UpdateAboutMeFloatingIconReq true "浮动图标"
// @Success 200 {object} utils.Response{data=vo.AboutMeFloatingIconVO}
// @Router /api/admin/about/floating-icon/{id} [put]
func UpdateFloatingIcon(ctx *gin.Context) {
	var req dto.UpdateAboutMeFloatingIconReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	db := utils.GetDBFromContext[*gorm.DB](ctx)
	var item domain.AboutMeFloatingIcon
	if err := db.First(&item, ctx.Param("id")).Error; err != nil {
		utils.ErrorWithMsg(ctx, "记录不存在", err)
		return
	}
	if req.Name != "" {
		item.Name = req.Name
	}
	if req.Symbol != "" {
		item.Symbol = req.Symbol
	}
	item.Sort = req.Sort
	if err := db.Save(&item).Error; err != nil {
		utils.ErrorWithMsg(ctx, "更新浮动图标失败", err)
		return
	}
	utils.OkWithData(ctx, vo.ToAboutMeFloatingIconVO(item))
}

// DeleteFloatingIcon 删除浮动图标
// @Summary 删除浮动图标
// @Tags 关于我管理
// @Param id path int true "ID"
// @Success 200 {object} utils.Response
// @Router /api/admin/about/floating-icon/{id} [delete]
func DeleteFloatingIcon(ctx *gin.Context) {
	db := utils.GetDBFromContext[*gorm.DB](ctx)
	if err := db.Delete(&domain.AboutMeFloatingIcon{}, ctx.Param("id")).Error; err != nil {
		utils.ErrorWithMsg(ctx, "删除浮动图标失败", err)
		return
	}
	utils.OkWithMsg(ctx, "删除成功")
}

// ============================================================================
// Reason
// ============================================================================

// ListReasons "为什么选择我"卡片列表
// @Summary "为什么选择我"列表
// @Tags 关于我管理
// @Produce json
// @Param page query int true "页码"
// @Param limit query int true "每页数量"
// @Param order_by query string false "排序字段"
// @Param order query string false "排序方式"
// @Success 200 {object} utils.Response
// @Router /api/admin/about/reason/list [get]
func ListReasons(ctx *gin.Context) {
	var req dto.ListAboutMeReasonReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	db := utils.GetDBFromContext[*gorm.DB](ctx)
	query := db.Model(&domain.AboutMeReason{})
	var items []domain.AboutMeReason
	pageVo, err := page.Paginate[domain.AboutMeReason](query, req.PageRequest, &items)
	if err != nil {
		utils.ErrorWithMsg(ctx, "获取列表失败", err)
		return
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].Sort < items[j].Sort })
	convert := page.Convert(pageVo, vo.ToAboutMeReasonVOs(items))
	utils.OkWithData(ctx, convert)
}

// CreateReason @Summary 新增"为什么选择我"卡片
// @Tags 关于我管理
// @Accept json
// @Produce json
// @Param data body dto.CreateAboutMeReasonReq true "卡片内容"
// @Success 200 {object} utils.Response{data=vo.AboutMeReasonVO}
// @Router /api/admin/about/reason [post]
func CreateReason(ctx *gin.Context) {
	var req dto.CreateAboutMeReasonReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	db := utils.GetDBFromContext[*gorm.DB](ctx)
	item := domain.AboutMeReason{
		Emoji:  req.Emoji,
		Title:  req.Title,
		Desc:   req.Desc,
		Tags:   req.Tags,
		Points: req.Points,
		Sort:   req.Sort,
	}
	if req.Question != nil {
		item.Question = domain.AboutMeReasonQuestion{Pre: req.Question.Pre, Hl: req.Question.Hl, Post: req.Question.Post}
	}
	// GORM 不支持直接给嵌套结构体赋值，需要序列化到 JSON 列
	if err := db.Create(&item).Error; err != nil {
		utils.ErrorWithMsg(ctx, "创建失败", err)
		return
	}
	// 二阶段更新 Stats（嵌套结构体的 JSON 列）
	if len(req.Stats) > 0 {
		if err := db.Model(&item).Update("stats", req.Stats).Error; err != nil {
			utils.ErrorWithMsg(ctx, "更新 stats 失败", err)
			return
		}
	}
	utils.OkWithData(ctx, vo.ToAboutMeReasonVO(item))
}

// UpdateReason @Summary 更新"为什么选择我"卡片
// @Tags 关于我管理
// @Accept json
// @Produce json
// @Param id path int true "ID"
// @Param data body dto.UpdateAboutMeReasonReq true "卡片内容"
// @Success 200 {object} utils.Response{data=vo.AboutMeReasonVO}
// @Router /api/admin/about/reason/{id} [put]
func UpdateReason(ctx *gin.Context) {
	var req dto.UpdateAboutMeReasonReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	db := utils.GetDBFromContext[*gorm.DB](ctx)
	var item domain.AboutMeReason
	if err := db.First(&item, ctx.Param("id")).Error; err != nil {
		utils.ErrorWithMsg(ctx, "记录不存在", err)
		return
	}
	item.Emoji = req.Emoji
	item.Title = req.Title
	item.Desc = req.Desc
	item.Tags = req.Tags
	item.Sort = req.Sort
	if req.Stats != nil {
		item.Stats = req.Stats
	}
	if req.Question != nil {
		item.Question = domain.AboutMeReasonQuestion{Pre: req.Question.Pre, Hl: req.Question.Hl, Post: req.Question.Post}
	}
	if req.Points != nil {
		item.Points = req.Points
	}
	if err := db.Save(&item).Error; err != nil {
		utils.ErrorWithMsg(ctx, "更新失败", err)
		return
	}
	utils.OkWithData(ctx, vo.ToAboutMeReasonVO(item))
}

// DeleteReason @Summary 删除"为什么选择我"卡片
// @Tags 关于我管理
// @Param id path int true "ID"
// @Success 200 {object} utils.Response
// @Router /api/admin/about/reason/{id} [delete]
func DeleteReason(ctx *gin.Context) {
	db := utils.GetDBFromContext[*gorm.DB](ctx)
	if err := db.Delete(&domain.AboutMeReason{}, ctx.Param("id")).Error; err != nil {
		utils.ErrorWithMsg(ctx, "删除失败", err)
		return
	}
	utils.OkWithMsg(ctx, "删除成功")
}

// ============================================================================
// Skill
// ============================================================================

// ListSkills 核心能力分类列表
// @Summary 核心能力列表
// @Tags 关于我管理
// @Produce json
// @Param page query int true "页码"
// @Param limit query int true "每页数量"
// @Param order_by query string false "排序字段"
// @Param order query string false "排序方式"
// @Success 200 {object} utils.Response
// @Router /api/admin/about/skill/list [get]
func ListSkills(ctx *gin.Context) {
	var req dto.ListAboutMeSkillReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	db := utils.GetDBFromContext[*gorm.DB](ctx)
	query := db.Model(&domain.AboutMeSkill{})
	var items []domain.AboutMeSkill
	pageVo, err := page.Paginate[domain.AboutMeSkill](query, req.PageRequest, &items)
	if err != nil {
		utils.ErrorWithMsg(ctx, "获取列表失败", err)
		return
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].Sort < items[j].Sort })
	convert := page.Convert(pageVo, vo.ToAboutMeSkillVOs(items))
	utils.OkWithData(ctx, convert)
}

// CreateSkill @Summary 新增核心能力
// @Tags 关于我管理
// @Accept json
// @Produce json
// @Param data body dto.CreateAboutMeSkillReq true "技能"
// @Success 200 {object} utils.Response{data=vo.AboutMeSkillVO}
// @Router /api/admin/about/skill [post]
func CreateSkill(ctx *gin.Context) {
	var req dto.CreateAboutMeSkillReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	db := utils.GetDBFromContext[*gorm.DB](ctx)
	item := domain.AboutMeSkill{
		Category: req.Category,
		IconKey:  req.IconKey,
		Tags:     req.Tags,
		Level:    req.Level,
		Sort:     req.Sort,
	}
	if err := db.Create(&item).Error; err != nil {
		utils.ErrorWithMsg(ctx, "创建失败", err)
		return
	}
	utils.OkWithData(ctx, vo.ToAboutMeSkillVO(item))
}

// UpdateSkill @Summary 更新核心能力
// @Tags 关于我管理
// @Accept json
// @Produce json
// @Param id path int true "ID"
// @Param data body dto.UpdateAboutMeSkillReq true "技能"
// @Success 200 {object} utils.Response{data=vo.AboutMeSkillVO}
// @Router /api/admin/about/skill/{id} [put]
func UpdateSkill(ctx *gin.Context) {
	var req dto.UpdateAboutMeSkillReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	db := utils.GetDBFromContext[*gorm.DB](ctx)
	var item domain.AboutMeSkill
	if err := db.First(&item, ctx.Param("id")).Error; err != nil {
		utils.ErrorWithMsg(ctx, "记录不存在", err)
		return
	}
	if req.Category != "" {
		item.Category = req.Category
	}
	if req.IconKey != "" {
		item.IconKey = req.IconKey
	}
	item.Tags = req.Tags
	item.Level = req.Level
	item.Sort = req.Sort
	if err := db.Save(&item).Error; err != nil {
		utils.ErrorWithMsg(ctx, "更新失败", err)
		return
	}
	utils.OkWithData(ctx, vo.ToAboutMeSkillVO(item))
}

// DeleteSkill @Summary 删除核心能力
// @Tags 关于我管理
// @Param id path int true "ID"
// @Success 200 {object} utils.Response
// @Router /api/admin/about/skill/{id} [delete]
func DeleteSkill(ctx *gin.Context) {
	db := utils.GetDBFromContext[*gorm.DB](ctx)
	if err := db.Delete(&domain.AboutMeSkill{}, ctx.Param("id")).Error; err != nil {
		utils.ErrorWithMsg(ctx, "删除失败", err)
		return
	}
	utils.OkWithMsg(ctx, "删除成功")
}

// ============================================================================
// Project
// ============================================================================

// mediaReqToDomain DTO 媒体列表转 domain（只保留 type/key/caption，URL 一律不落库）
// Convert request media items to domain (persist key only)
func mediaReqToDomain(items []dto.AboutMeMediaReq) []domain.AboutMeMediaItem {
	if items == nil {
		return nil
	}
	out := make([]domain.AboutMeMediaItem, 0, len(items))
	for _, m := range items {
		out = append(out, domain.AboutMeMediaItem{Type: m.Type, Key: m.Key, Caption: m.Caption})
	}
	return out
}

// coverMediaReqToDomain DTO 封面轮播转 domain
// Convert request cover carousel items to domain
func coverMediaReqToDomain(items []dto.AboutMeCoverMediaReq) []domain.AboutMeCoverMediaItem {
	if items == nil {
		return nil
	}
	out := make([]domain.AboutMeCoverMediaItem, 0, len(items))
	for _, m := range items {
		out = append(out, domain.AboutMeCoverMediaItem{Type: m.Type, Key: m.Key})
	}
	return out
}

// cosRefPattern 匹配 Markdown 内容中的 COS 对象引用 cos://<key>
// Matches COS object references (cos://<key>) embedded in Markdown content.
var cosRefPattern = regexp.MustCompile(`cos://([A-Za-z0-9._\-/]+)`)

// replaceMarkdownCosRefs 将 Markdown 中的 cos://<key> 替换为签名 URL（同一 key 只签一次）
// Rewrites cos://<key> references into signed URLs; sign returns ok=false to keep the original ref.
func replaceMarkdownCosRefs(text string, sign func(key string) (string, bool)) string {
	if !strings.Contains(text, "cos://") {
		return text
	}
	cache := make(map[string]string)
	return cosRefPattern.ReplaceAllStringFunc(text, func(ref string) string {
		key := strings.TrimPrefix(ref, "cos://")
		if u, ok := cache[key]; ok {
			return u
		}
		u, ok := sign(key)
		if !ok || u == "" {
			return ref
		}
		cache[key] = u
		return u
	})
}

// signMarkdownCosRefs 为公开快照中的 Markdown 图片引用现签 COS 下载链接
// Signs COS references in the public snapshot's Markdown at read time.
func signMarkdownCosRefs(ctx *gin.Context, text string) string {
	if !strings.Contains(text, "cos://") {
		return text
	}
	client := utils.GetCosClientFromContext[*utils.COSClient](ctx)
	if client == nil {
		return text
	}
	return replaceMarkdownCosRefs(text, func(key string) (string, bool) {
		u, err := client.GenerateDownloadPresignedURL(key)
		return u, err == nil
	})
}

// signProjectMarkdownCosRefs 处理项目架构与亮点详情里的图片引用
func signProjectMarkdownCosRefs(ctx *gin.Context, p *vo.AboutMeProjectVO) {
	if p == nil {
		return
	}
	p.Architecture = signMarkdownCosRefs(ctx, p.Architecture)
	for j := range p.Features {
		p.Features[j].Detail = signMarkdownCosRefs(ctx, p.Features[j].Detail)
	}
}

// signOneProjectMedia 将项目媒体/封面的 key 换成带签名的临时下载 URL
// 兼容旧数据：历史记录里直接存了完整签名 URL（会过期），读取时提取 key 再重新签名
// Fill signed download URLs for media/cover keys; legacy rows store full URLs — extract key and re-sign
func signOneProjectMedia(ctx *gin.Context, p *domain.AboutMeProject) {
	if p == nil {
		return
	}
	client := utils.GetCosClientFromContext[*utils.COSClient](ctx)
	if client == nil {
		return
	}
	for j := range p.Media {
		m := &p.Media[j]
		if m.Key == "" {
			m.Key = utils.COSKeyFromURL(m.URL)
		}
		if m.Key == "" {
			continue
		}
		if url, err := client.GenerateDownloadPresignedURL(m.Key); err == nil {
			m.URL = url
		}
	}
	for j := range p.CoverMedia {
		m := &p.CoverMedia[j]
		if m.Key == "" {
			m.Key = utils.COSKeyFromURL(m.URL)
		}
		if m.Key == "" {
			continue
		}
		if url, err := client.GenerateDownloadPresignedURL(m.Key); err == nil {
			m.URL = url
		}
	}
}

// signProjectMedia 批量签名项目媒体
func signProjectMedia(ctx *gin.Context, projects []domain.AboutMeProject) {
	for i := range projects {
		signOneProjectMedia(ctx, &projects[i])
	}
}

// ListProjects 精选作品列表
// @Summary 精选作品列表
// @Tags 关于我管理
// @Produce json
// @Param page query int true "页码"
// @Param limit query int true "每页数量"
// @Param order_by query string false "排序字段"
// @Param order query string false "排序方式"
// @Success 200 {object} utils.Response
// @Router /api/admin/about/project/list [get]
func ListProjects(ctx *gin.Context) {
	var req dto.ListAboutMeProjectReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	db := utils.GetDBFromContext[*gorm.DB](ctx)
	query := db.Model(&domain.AboutMeProject{})
	var items []domain.AboutMeProject
	pageVo, err := page.Paginate[domain.AboutMeProject](query, req.PageRequest, &items)
	if err != nil {
		utils.ErrorWithMsg(ctx, "获取列表失败", err)
		return
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].Sort < items[j].Sort })
	signProjectMedia(ctx, items)
	convert := page.Convert(pageVo, vo.ToAboutMeProjectVOs(items))
	utils.OkWithData(ctx, convert)
}

// GetProject @Summary 获取单个项目
// @Tags 关于我管理
// @Param id path int true "ID"
// @Success 200 {object} utils.Response{data=vo.AboutMeProjectVO}
// @Router /api/admin/about/project/{id} [get]
func GetProject(ctx *gin.Context) {
	db := utils.GetDBFromContext[*gorm.DB](ctx)
	var item domain.AboutMeProject
	if err := db.First(&item, ctx.Param("id")).Error; err != nil {
		utils.ErrorWithMsg(ctx, "项目不存在", err)
		return
	}
	signOneProjectMedia(ctx, &item)
	utils.OkWithData(ctx, vo.ToAboutMeProjectVO(item))
}

// CreateProject @Summary 新增项目
// @Tags 关于我管理
// @Accept json
// @Produce json
// @Param data body dto.CreateAboutMeProjectReq true "项目"
// @Success 200 {object} utils.Response{data=vo.AboutMeProjectVO}
// @Router /api/admin/about/project [post]
func CreateProject(ctx *gin.Context) {
	var req dto.CreateAboutMeProjectReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	db := utils.GetDBFromContext[*gorm.DB](ctx)
	if req.Gradient == "" {
		req.Gradient = "1"
	}
	item := domain.AboutMeProject{
		Name:         req.Name,
		Desc:         req.Desc,
		IconKey:      req.IconKey,
		Gradient:     req.Gradient,
		Tags:         req.Tags,
		Link:         req.Link,
		Badge:        req.Badge,
		Highlights:   req.Highlights,
		Category:     req.Category,
		Architecture: req.Architecture,
		ShowPromo:    req.ShowPromo,
		Sort:         req.Sort,
	}
	if err := db.Create(&item).Error; err != nil {
		utils.ErrorWithMsg(ctx, "创建项目失败", err)
		return
	}
	// 更新嵌套 JSON 列
	updates := map[string]interface{}{}
	if req.Media != nil {
		updates["media"] = mediaReqToDomain(req.Media)
	}
	if req.CoverMedia != nil {
		updates["cover_media"] = coverMediaReqToDomain(req.CoverMedia)
	}
	if req.TechStack != nil {
		updates["tech_stack"] = req.TechStack
	}
	if req.Features != nil {
		updates["features"] = req.Features
	}
	if len(updates) > 0 {
		if err := db.Model(&item).Updates(updates).Error; err != nil {
			utils.ErrorWithMsg(ctx, "更新嵌套字段失败", err)
			return
		}
	}
	// 重新查询以包含所有字段
	db.First(&item, item.Id)
	signOneProjectMedia(ctx, &item)
	utils.OkWithData(ctx, vo.ToAboutMeProjectVO(item))
}

// UpdateProject @Summary 更新项目
// @Tags 关于我管理
// @Accept json
// @Produce json
// @Param id path int true "ID"
// @Param data body dto.UpdateAboutMeProjectReq true "项目"
// @Success 200 {object} utils.Response{data=vo.AboutMeProjectVO}
// @Router /api/admin/about/project/{id} [put]
func UpdateProject(ctx *gin.Context) {
	var req dto.UpdateAboutMeProjectReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	db := utils.GetDBFromContext[*gorm.DB](ctx)
	var item domain.AboutMeProject
	if err := db.First(&item, ctx.Param("id")).Error; err != nil {
		utils.ErrorWithMsg(ctx, "项目不存在", err)
		return
	}
	if req.Name != "" {
		item.Name = req.Name
	}
	if req.Desc != "" {
		item.Desc = req.Desc
	}
	if req.IconKey != "" {
		item.IconKey = req.IconKey
	}
	if req.Gradient != "" {
		item.Gradient = req.Gradient
	}
	if req.Tags != nil {
		item.Tags = req.Tags
	}
	item.Link = req.Link
	item.Badge = req.Badge
	if req.Category != "" {
		item.Category = req.Category
	}
	if req.Highlights != nil {
		item.Highlights = req.Highlights
	}
	if req.Media != nil {
		item.Media = mediaReqToDomain(req.Media)
	}
	if req.CoverMedia != nil {
		item.CoverMedia = coverMediaReqToDomain(req.CoverMedia)
	}
	if req.TechStack != nil {
		item.TechStack = req.TechStack
	}
	// 架构总览允许清空，故不做空值跳过
	// Architecture can be cleared, so assign unconditionally
	item.Architecture = req.Architecture
	if req.Features != nil {
		item.Features = req.Features
	}
	item.ShowPromo = req.ShowPromo
	item.Sort = req.Sort
	if err := db.Save(&item).Error; err != nil {
		utils.ErrorWithMsg(ctx, "更新项目失败", err)
		return
	}
	signOneProjectMedia(ctx, &item)
	utils.OkWithData(ctx, vo.ToAboutMeProjectVO(item))
}

// DeleteProject @Summary 删除项目
// @Tags 关于我管理
// @Param id path int true "ID"
// @Success 200 {object} utils.Response
// @Router /api/admin/about/project/{id} [delete]
func DeleteProject(ctx *gin.Context) {
	db := utils.GetDBFromContext[*gorm.DB](ctx)
	if err := db.Delete(&domain.AboutMeProject{}, ctx.Param("id")).Error; err != nil {
		utils.ErrorWithMsg(ctx, "删除失败", err)
		return
	}
	utils.OkWithMsg(ctx, "删除成功")
}

// ============================================================================
// Timeline
// ============================================================================

// ListTimelines 成长轨迹列表
// @Summary 成长轨迹列表
// @Tags 关于我管理
// @Produce json
// @Param page query int true "页码"
// @Param limit query int true "每页数量"
// @Param order_by query string false "排序字段"
// @Param order query string false "排序方式"
// @Success 200 {object} utils.Response
// @Router /api/admin/about/timeline/list [get]
func ListTimelines(ctx *gin.Context) {
	var req dto.ListAboutMeTimelineReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	db := utils.GetDBFromContext[*gorm.DB](ctx)
	query := db.Model(&domain.AboutMeTimeline{})
	var items []domain.AboutMeTimeline
	pageVo, err := page.Paginate[domain.AboutMeTimeline](query, req.PageRequest, &items)
	if err != nil {
		utils.ErrorWithMsg(ctx, "获取列表失败", err)
		return
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].Sort < items[j].Sort })
	convert := page.Convert(pageVo, vo.ToAboutMeTimelineVOs(items))
	utils.OkWithData(ctx, convert)
}

// CreateTimeline @Summary 新增时间线
// @Tags 关于我管理
// @Accept json
// @Produce json
// @Param data body dto.CreateAboutMeTimelineReq true "时间线"
// @Success 200 {object} utils.Response{data=vo.AboutMeTimelineVO}
// @Router /api/admin/about/timeline [post]
func CreateTimeline(ctx *gin.Context) {
	var req dto.CreateAboutMeTimelineReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	db := utils.GetDBFromContext[*gorm.DB](ctx)
	item := domain.AboutMeTimeline{
		Time:  req.Time,
		Title: req.Title,
		Desc:  req.Desc,
		Tags:  req.Tags,
		Sort:  req.Sort,
	}
	if err := db.Create(&item).Error; err != nil {
		utils.ErrorWithMsg(ctx, "创建失败", err)
		return
	}
	utils.OkWithData(ctx, vo.ToAboutMeTimelineVO(item))
}

// UpdateTimeline @Summary 更新时间线
// @Tags 关于我管理
// @Accept json
// @Produce json
// @Param id path int true "ID"
// @Param data body dto.UpdateAboutMeTimelineReq true "时间线"
// @Success 200 {object} utils.Response{data=vo.AboutMeTimelineVO}
// @Router /api/admin/about/timeline/{id} [put]
func UpdateTimeline(ctx *gin.Context) {
	var req dto.UpdateAboutMeTimelineReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	db := utils.GetDBFromContext[*gorm.DB](ctx)
	var item domain.AboutMeTimeline
	if err := db.First(&item, ctx.Param("id")).Error; err != nil {
		utils.ErrorWithMsg(ctx, "记录不存在", err)
		return
	}
	if req.Time != "" {
		item.Time = req.Time
	}
	if req.Title != "" {
		item.Title = req.Title
	}
	if req.Desc != "" {
		item.Desc = req.Desc
	}
	if req.Tags != nil {
		item.Tags = req.Tags
	}
	item.Sort = req.Sort
	if err := db.Save(&item).Error; err != nil {
		utils.ErrorWithMsg(ctx, "更新失败", err)
		return
	}
	utils.OkWithData(ctx, vo.ToAboutMeTimelineVO(item))
}

// DeleteTimeline @Summary 删除时间线
// @Tags 关于我管理
// @Param id path int true "ID"
// @Success 200 {object} utils.Response
// @Router /api/admin/about/timeline/{id} [delete]
func DeleteTimeline(ctx *gin.Context) {
	db := utils.GetDBFromContext[*gorm.DB](ctx)
	if err := db.Delete(&domain.AboutMeTimeline{}, ctx.Param("id")).Error; err != nil {
		utils.ErrorWithMsg(ctx, "删除失败", err)
		return
	}
	utils.OkWithMsg(ctx, "删除成功")
}

// ============================================================================
// Contact
// ============================================================================

// GetContact 获取联系区配置
// @Summary 获取联系区配置
// @Tags 关于我管理
// @Produce json
// @Success 200 {object} utils.Response{data=vo.AboutMeContactVO}
// @Router /api/admin/about/contact [get]
func GetContact(ctx *gin.Context) {
	db := utils.GetDBFromContext[*gorm.DB](ctx)
	var c domain.AboutMeContact
	if err := db.First(&c).Error; err != nil {
		utils.OkWithData(ctx, vo.AboutMeContactVO{})
		return
	}
	utils.OkWithData(ctx, vo.ToAboutMeContactVO(c))
}

// UpsertContact 创建或更新联系区配置
// @Summary 创建或更新联系区配置
// @Tags 关于我管理
// @Accept json
// @Produce json
// @Param data body dto.UpdateAboutMeContactReq true "联系区配置"
// @Success 200 {object} utils.Response{data=vo.AboutMeContactVO}
// @Router /api/admin/about/contact [put]
func UpsertContact(ctx *gin.Context) {
	var req dto.UpdateAboutMeContactReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	db := utils.GetDBFromContext[*gorm.DB](ctx)
	var c domain.AboutMeContact
	err := db.First(&c).Error
	if err == nil {
		c.Title = req.Title
		c.Desc = req.Desc
		c.Links = req.Links
		if err := db.Save(&c).Error; err != nil {
			utils.ErrorWithMsg(ctx, "更新联系区失败", err)
			return
		}
	} else {
		c = domain.AboutMeContact{
			Title: req.Title,
			Desc:  req.Desc,
			Links: req.Links,
		}
		if err := db.Create(&c).Error; err != nil {
			utils.ErrorWithMsg(ctx, "创建联系区失败", err)
			return
		}
	}
	utils.OkWithData(ctx, vo.ToAboutMeContactVO(c))
}

// ============================================================================
// 公开接口：聚合快照
// ============================================================================

// PublicSnapshot 公开的关于我页面聚合快照
// @Summary 关于我页面聚合数据（公开）
// @Description 返回 Hero/Reasons/Skills/Projects/Timeline/Contact 完整数据，无需鉴权
// @Tags 关于我
// @Produce json
// @Success 200 {object} utils.Response{data=vo.AboutMeSnapshotVO}
// @Router /api/about [get]
func PublicSnapshot(ctx *gin.Context) {
	db := utils.GetDBFromContext[*gorm.DB](ctx)

	var hero domain.AboutMeHero
	_ = db.First(&hero).Error

	var floatingIcons []domain.AboutMeFloatingIcon
	db.Order("sort asc, id asc").Find(&floatingIcons)

	var reasons []domain.AboutMeReason
	db.Order("sort asc, id asc").Find(&reasons)

	var skills []domain.AboutMeSkill
	db.Order("sort asc, id asc").Find(&skills)

	var projects []domain.AboutMeProject
	db.Order("sort asc, id asc").Find(&projects)
	signProjectMedia(ctx, projects)

	var timelines []domain.AboutMeTimeline
	db.Order("sort asc, id asc").Find(&timelines)

	var contact domain.AboutMeContact
	_ = db.First(&contact).Error

	heroVO := vo.ToAboutMeHeroVO(hero)
	signHeroAvatar(ctx, &heroVO)

	projectsVO := vo.ToAboutMeProjectVOs(projects)
	for i := range projectsVO {
		signProjectMarkdownCosRefs(ctx, &projectsVO[i])
	}

	var filmVO *vo.AboutMeFilmVO
	var film domain.AboutMeFilm
	if err := db.First(&film).Error; err == nil && film.Enabled {
		signFilmShots(ctx, &film)
		v := vo.ToAboutMeFilmVO(&film)
		filmVO = &v
	}

	snapshot := vo.AboutMeSnapshotVO{
		Hero:         heroVO,
		FloatingIcon: vo.ToAboutMeFloatingIconVOs(floatingIcons),
		Reasons:      vo.ToAboutMeReasonVOs(reasons),
		Skills:       vo.ToAboutMeSkillVOs(skills),
		Projects:     projectsVO,
		Timeline:     vo.ToAboutMeTimelineVOs(timelines),
		Contact:      vo.ToAboutMeContactVO(contact),
		Film:         filmVO,
	}
	utils.OkWithData(ctx, snapshot)
}

// ============================================================================
// Film 单例
// ============================================================================

// signFilmShots 将影片截图的 COS key 换成带签名的临时下载 URL
func signFilmShots(ctx *gin.Context, film *domain.AboutMeFilm) {
	if film == nil || len(film.Shots) == 0 {
		return
	}
	client := utils.GetCosClientFromContext[*utils.COSClient](ctx)
	if client == nil {
		return
	}
	for i := range film.Shots {
		if film.Shots[i].Key == "" {
			continue
		}
		if url, err := client.GenerateDownloadPresignedURL(film.Shots[i].Key); err == nil {
			film.Shots[i].URL = url
		}
	}
}

// GetFilm 获取自我介绍影片配置
// @Summary 获取自我介绍影片配置
// @Tags 关于我管理
// @Produce json
// @Success 200 {object} utils.Response{data=vo.AboutMeFilmVO}
// @Router /api/admin/about/film [get]
func GetFilm(ctx *gin.Context) {
	db := utils.GetDBFromContext[*gorm.DB](ctx)
	var film domain.AboutMeFilm
	if err := db.First(&film).Error; err != nil {
		utils.OkWithData(ctx, vo.ToAboutMeFilmVO(&domain.AboutMeFilm{Enabled: true}))
		return
	}
	signFilmShots(ctx, &film)
	utils.OkWithData(ctx, vo.ToAboutMeFilmVO(&film))
}

// UpsertFilm 创建或更新自我介绍影片配置
// @Summary 创建或更新自我介绍影片配置
// @Tags 关于我管理
// @Accept json
// @Produce json
// @Param data body dto.UpdateAboutMeFilmReq true "影片配置"
// @Success 200 {object} utils.Response{data=vo.AboutMeFilmVO}
// @Router /api/admin/about/film [put]
func UpsertFilm(ctx *gin.Context) {
	var req dto.UpdateAboutMeFilmReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	if req.Content == nil {
		utils.ValidateError(ctx, errInvalidFilmContent{})
		return
	}
	contentBytes, err := json.Marshal(req.Content)
	if err != nil {
		utils.ErrorWithMsg(ctx, "影片内容序列化失败", err)
		return
	}
	content := string(contentBytes)
	shots := make([]domain.AboutMeFilmShot, 0, len(req.Shots))
	for _, s := range req.Shots {
		if s.Key == "" {
			continue
		}
		shots = append(shots, domain.AboutMeFilmShot{Key: s.Key, Caption: s.Caption})
	}
	db := utils.GetDBFromContext[*gorm.DB](ctx)
	var film domain.AboutMeFilm
	err = db.First(&film).Error
	if err == nil {
		film.Enabled = req.Enabled
		film.Content = content
		film.Shots = shots
		if err := db.Save(&film).Error; err != nil {
			utils.ErrorWithMsg(ctx, "更新影片配置失败", err)
			return
		}
	} else {
		film = domain.AboutMeFilm{
			Enabled: req.Enabled,
			Content: content,
			Shots:   shots,
		}
		if err := db.Create(&film).Error; err != nil {
			utils.ErrorWithMsg(ctx, "创建影片配置失败", err)
			return
		}
	}
	signFilmShots(ctx, &film)
	utils.OkWithData(ctx, vo.ToAboutMeFilmVO(&film))
}

type errInvalidFilmContent struct{}

func (errInvalidFilmContent) Error() string { return "影片内容必须是合法 JSON 对象" }
