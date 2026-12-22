package ops

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"txing-ai/internal/domain"
	"txing-ai/internal/dto"
	"txing-ai/internal/global/logging/log"
	toolops "txing-ai/internal/tool/ops"
	"txing-ai/internal/utils"
	"txing-ai/internal/vo"
)

var opsSkillSlugPattern = regexp.MustCompile(`^[a-z][a-z0-9-]{1,63}$`)

const (
	opsSkillNameMaxRunes        = 100
	opsSkillDescriptionMaxRunes = 512
	opsSkillInstructionsMax     = 30000
	opsSkillMetaMaxRunes        = 500
)

func opsSkillVO(s *domain.OpsAgentSkill, withInstructions bool) vo.OpsSkillVO {
	out := vo.OpsSkillVO{
		Id: s.Id, Slug: s.Slug, Name: s.Name, Description: s.Description,
		Triggers: s.Triggers, Tools: s.Tools, Builtin: s.Builtin, Enabled: s.Enabled,
		Version: s.Version, CreatedBy: s.CreatedBy, SourceSessionId: s.SourceSessionId,
		UsageCount: s.UsageCount, LastUsedAt: s.LastUsedAt,
		CreateTime: s.CreateTime, UpdateTime: s.UpdateTime,
	}
	if withInstructions {
		out.Instructions = s.Instructions
	}
	return out
}

func normalizeAndValidateOpsSkillReq(req *dto.OpsSkillSaveReq) error {
	req.Name = strings.TrimSpace(req.Name)
	req.Slug = strings.TrimSpace(req.Slug)
	req.Description = strings.TrimSpace(req.Description)
	req.Instructions = strings.TrimSpace(req.Instructions)
	req.Triggers = strings.TrimSpace(req.Triggers)
	req.Tools = strings.TrimSpace(req.Tools)

	if req.Name == "" {
		return fmt.Errorf("技能名称不能为空")
	}
	if n := len([]rune(req.Name)); n > opsSkillNameMaxRunes {
		return fmt.Errorf("技能名称不能超过 %d 字", opsSkillNameMaxRunes)
	}
	if !opsSkillSlugPattern.MatchString(req.Slug) {
		return fmt.Errorf("slug 需为小写字母开头，仅含小写字母/数字/短横线，长度 2-64")
	}
	if n := len([]rune(req.Description)); n > opsSkillDescriptionMaxRunes {
		return fmt.Errorf("技能描述不能超过 %d 字", opsSkillDescriptionMaxRunes)
	}
	if req.Instructions == "" {
		return fmt.Errorf("instructions 不能为空")
	}
	if n := len([]rune(req.Instructions)); n > opsSkillInstructionsMax {
		return fmt.Errorf("instructions 不能超过 %d 字", opsSkillInstructionsMax)
	}
	if n := len([]rune(req.Triggers)); n > opsSkillMetaMaxRunes {
		return fmt.Errorf("触发词不能超过 %d 字", opsSkillMetaMaxRunes)
	}
	if n := len([]rune(req.Tools)); n > opsSkillMetaMaxRunes {
		return fmt.Errorf("建议工具不能超过 %d 字", opsSkillMetaMaxRunes)
	}
	return nil
}

func opsSkillLike(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "%", "\\%")
	s = strings.ReplaceAll(s, "_", "\\_")
	return s
}

func parseOpsSkillID(ctx *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		utils.ErrorWithMsg(ctx, "无效的 Skill ID", err)
		return 0, false
	}
	return id, true
}

// ListOpsSkills 运营 Agent Skill 列表
// @Summary 运营 Agent Skill 列表
// @Description 分页查询内置与自定义 Skill，支持关键词、是否内置、是否启用筛选；返回可用工具名供表单选择
// @Tags 运营助手
// @Produce json
// @Param page query int false "页码"
// @Param pageSize query int false "每页数量（最大 100）"
// @Param keyword query string false "关键词（匹配 slug/名称/描述/触发词）"
// @Param builtin query bool false "是否内置"
// @Param enabled query bool false "是否启用"
// @Success 200 {object} utils.Response{data=vo.OpsSkillListVO}
// @Router /api/admin/ops/skills/list [get]
func ListOpsSkills(ctx *gin.Context) {
	var req dto.OpsSkillListReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	pageNo, pageSize := req.Page, req.PageSize
	if pageNo <= 0 {
		pageNo = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	db := utils.GetDBFromContext[*gorm.DB](ctx)
	q := db.Model(&domain.OpsAgentSkill{})
	if kw := strings.TrimSpace(req.Keyword); kw != "" {
		like := "%" + opsSkillLike(kw) + "%"
		q = q.Where("(slug LIKE ? OR name LIKE ? OR description LIKE ? OR triggers LIKE ?)", like, like, like, like)
	}
	if req.Builtin != nil {
		q = q.Where("builtin = ?", *req.Builtin)
	}
	if req.Enabled != nil {
		q = q.Where("enabled = ?", *req.Enabled)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		utils.ErrorWithMsg(ctx, "查询 Skill 总数失败", err)
		return
	}
	var rows []domain.OpsAgentSkill
	if err := q.Select("id, slug, name, description, triggers, tools, builtin, enabled, version, created_by, source_session_id, usage_count, last_used_at, create_time, update_time").
		Order("builtin DESC, update_time DESC, id DESC").
		Offset((pageNo - 1) * pageSize).Limit(pageSize).
		Find(&rows).Error; err != nil {
		utils.ErrorWithMsg(ctx, "查询 Skill 列表失败", err)
		return
	}
	list := make([]vo.OpsSkillVO, 0, len(rows))
	for i := range rows {
		list = append(list, opsSkillVO(&rows[i], false))
	}
	utils.OkWithData(ctx, vo.OpsSkillListVO{
		List: list, Total: total, Page: pageNo, PageSize: pageSize,
		AvailableTools: toolops.AvailableAgentToolNames(),
	})
}

// GetOpsSkill 运营 Agent Skill 详情
// @Summary 运营 Agent Skill 详情
// @Description 获取指定 Skill 完整信息（含 instructions）
// @Tags 运营助手
// @Produce json
// @Param id path int true "Skill ID"
// @Success 200 {object} utils.Response{data=vo.OpsSkillVO}
// @Router /api/admin/ops/skills/{id} [get]
func GetOpsSkill(ctx *gin.Context) {
	id, ok := parseOpsSkillID(ctx)
	if !ok {
		return
	}
	db := utils.GetDBFromContext[*gorm.DB](ctx)
	var skill domain.OpsAgentSkill
	if err := db.First(&skill, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			utils.ErrorWithMsg(ctx, "Skill 不存在", err)
			return
		}
		utils.ErrorWithMsg(ctx, "查询 Skill 失败", err)
		return
	}
	utils.OkWithData(ctx, opsSkillVO(&skill, true))
}

// CreateOpsSkill 新建自定义 Skill
// @Summary 新建自定义 Skill
// @Description 创建自定义运营 Skill（slug 唯一）；保存后立即可被运营 Agent 使用
// @Tags 运营助手
// @Accept json
// @Produce json
// @Param data body dto.OpsSkillSaveReq true "Skill 内容"
// @Success 200 {object} utils.Response{data=vo.OpsSkillVO}
// @Router /api/admin/ops/skills [post]
func CreateOpsSkill(ctx *gin.Context) {
	var req dto.OpsSkillSaveReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	if err := normalizeAndValidateOpsSkillReq(&req); err != nil {
		utils.ErrorWithMsg(ctx, err.Error(), err)
		return
	}
	db := utils.GetDBFromContext[*gorm.DB](ctx)
	var dup int64
	if err := db.Model(&domain.OpsAgentSkill{}).Where("slug = ?", req.Slug).Count(&dup).Error; err != nil {
		utils.ErrorWithMsg(ctx, "查询 Skill 失败", err)
		return
	}
	if dup > 0 {
		utils.ErrorWithMsg(ctx, fmt.Sprintf("slug %q 已存在，请更换", req.Slug), nil)
		return
	}
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	uid := utils.GetUIDFromContext(ctx)
	skill := &domain.OpsAgentSkill{
		Slug: req.Slug, Name: req.Name, Description: req.Description,
		Instructions: req.Instructions, Triggers: req.Triggers, Tools: req.Tools,
		Builtin: false, Enabled: enabled, Version: 1, CreatedBy: uid,
	}
	if err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(skill).Error; err != nil {
			return err
		}
		// Enabled 字段有数据库默认值 true，GORM 创建时会忽略 false 零值；需要显式写入禁用状态
		if !enabled {
			if err := tx.Model(skill).Update("enabled", false).Error; err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		utils.ErrorWithMsg(ctx, "创建 Skill 失败", err)
		return
	}
	if !enabled {
		skill.Enabled = false
	}
	log.Info("ops skill created", zap.Int64("userId", uid), zap.Int64("skillId", skill.Id), zap.String("slug", skill.Slug))
	utils.OkWithData(ctx, opsSkillVO(skill, true))
}

// UpdateOpsSkill 编辑自定义 Skill
// @Summary 编辑自定义 Skill
// @Description 更新自定义 Skill 内容（内置 Skill 只读，不支持编辑）；同步更新版本号并立即生效
// @Tags 运营助手
// @Accept json
// @Produce json
// @Param id path int true "Skill ID"
// @Param data body dto.OpsSkillSaveReq true "Skill 内容"
// @Success 200 {object} utils.Response{data=vo.OpsSkillVO}
// @Router /api/admin/ops/skills/{id} [put]
func UpdateOpsSkill(ctx *gin.Context) {
	id, ok := parseOpsSkillID(ctx)
	if !ok {
		return
	}
	var req dto.OpsSkillSaveReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	if err := normalizeAndValidateOpsSkillReq(&req); err != nil {
		utils.ErrorWithMsg(ctx, err.Error(), err)
		return
	}
	db := utils.GetDBFromContext[*gorm.DB](ctx)
	var skill domain.OpsAgentSkill
	if err := db.First(&skill, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			utils.ErrorWithMsg(ctx, "Skill 不存在", err)
			return
		}
		utils.ErrorWithMsg(ctx, "查询 Skill 失败", err)
		return
	}
	if skill.Builtin {
		utils.ErrorWithMsg(ctx, "内置 Skill 不支持编辑，仅支持查看或启停", nil)
		return
	}
	var dup int64
	if err := db.Model(&domain.OpsAgentSkill{}).Where("slug = ? AND id <> ?", req.Slug, id).Count(&dup).Error; err != nil {
		utils.ErrorWithMsg(ctx, "查询 Skill 失败", err)
		return
	}
	if dup > 0 {
		utils.ErrorWithMsg(ctx, fmt.Sprintf("slug %q 已存在，请更换", req.Slug), nil)
		return
	}
	contentChanged := skill.Slug != req.Slug || skill.Name != req.Name || skill.Description != req.Description ||
		skill.Instructions != req.Instructions || skill.Triggers != req.Triggers || skill.Tools != req.Tools
	skill.Slug = req.Slug
	skill.Name = req.Name
	skill.Description = req.Description
	skill.Instructions = req.Instructions
	skill.Triggers = req.Triggers
	skill.Tools = req.Tools
	if req.Enabled != nil {
		skill.Enabled = *req.Enabled
	}
	if contentChanged {
		skill.Version++
	}
	if err := db.Save(&skill).Error; err != nil {
		utils.ErrorWithMsg(ctx, "更新 Skill 失败", err)
		return
	}
	log.Info("ops skill updated", zap.Int64("userId", utils.GetUIDFromContext(ctx)), zap.Int64("skillId", skill.Id), zap.String("slug", skill.Slug))
	utils.OkWithData(ctx, opsSkillVO(&skill, true))
}

// DeleteOpsSkill 删除自定义 Skill
// @Summary 删除自定义 Skill
// @Description 删除自定义 Skill（硬删除，释放 slug）；内置 Skill 禁止删除
// @Tags 运营助手
// @Produce json
// @Param id path int true "Skill ID"
// @Success 200 {object} utils.Response "成功"
// @Router /api/admin/ops/skills/{id} [delete]
func DeleteOpsSkill(ctx *gin.Context) {
	id, ok := parseOpsSkillID(ctx)
	if !ok {
		return
	}
	db := utils.GetDBFromContext[*gorm.DB](ctx)
	var skill domain.OpsAgentSkill
	if err := db.First(&skill, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			utils.ErrorWithMsg(ctx, "Skill 不存在", err)
			return
		}
		utils.ErrorWithMsg(ctx, "查询 Skill 失败", err)
		return
	}
	if skill.Builtin {
		utils.ErrorWithMsg(ctx, "内置 Skill 禁止删除，可将其禁用", nil)
		return
	}
	if err := db.Unscoped().Delete(&skill).Error; err != nil {
		utils.ErrorWithMsg(ctx, "删除 Skill 失败", err)
		return
	}
	log.Info("ops skill deleted", zap.Int64("userId", utils.GetUIDFromContext(ctx)), zap.Int64("skillId", skill.Id), zap.String("slug", skill.Slug))
	utils.Ok(ctx)
}

// UpdateOpsSkillStatus 启用/禁用 Skill
// @Summary 启用/禁用 Skill
// @Description 切换 Skill 启用状态；禁用后不会出现在运营 Agent 的可用 Skill 目录中，也无法被 skill_read 加载
// @Tags 运营助手
// @Accept json
// @Produce json
// @Param id path int true "Skill ID"
// @Param data body dto.OpsSkillStatusReq true "启用状态"
// @Success 200 {object} utils.Response{data=vo.OpsSkillVO}
// @Router /api/admin/ops/skills/{id}/status [put]
func UpdateOpsSkillStatus(ctx *gin.Context) {
	id, ok := parseOpsSkillID(ctx)
	if !ok {
		return
	}
	var req dto.OpsSkillStatusReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	db := utils.GetDBFromContext[*gorm.DB](ctx)
	var skill domain.OpsAgentSkill
	if err := db.First(&skill, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			utils.ErrorWithMsg(ctx, "Skill 不存在", err)
			return
		}
		utils.ErrorWithMsg(ctx, "查询 Skill 失败", err)
		return
	}
	if req.Enabled == nil {
		utils.ErrorWithMsg(ctx, "enabled 不能为空", nil)
		return
	}
	skill.Enabled = *req.Enabled
	if err := db.Save(&skill).Error; err != nil {
		utils.ErrorWithMsg(ctx, "更新 Skill 状态失败", err)
		return
	}
	log.Info("ops skill status updated", zap.Int64("userId", utils.GetUIDFromContext(ctx)), zap.Int64("skillId", skill.Id), zap.Bool("enabled", skill.Enabled))
	utils.OkWithData(ctx, opsSkillVO(&skill, false))
}
