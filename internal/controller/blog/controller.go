package blog

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"txing-ai/internal/dto"
	blogsvc "txing-ai/internal/service/blog"
	"txing-ai/internal/utils"
)

func newService(ctx *gin.Context) *blogsvc.Service {
	db := utils.GetDBFromContext[*gorm.DB](ctx)
	return blogsvc.NewService(db)
}

func fail(ctx *gin.Context, err error) {
	switch {
	case errors.Is(err, blogsvc.ErrNotFound):
		utils.ErrorWithMsg(ctx, "文章不存在", nil)
	default:
		utils.ErrorWithMsg(ctx, err.Error(), err)
	}
}

// --- 公开接口 ---

// ListPublic 公开文章列表
// @Summary 博客文章列表（公开）
// @Description 匿名可读，仅返回已发布且公开的文章；支持标签/系列/年份/关键词筛选
// @Tags 博客
// @Produce json
// @Param page query int false "页码"
// @Param pageSize query int false "每页数量"
// @Param tag query string false "标签 slug"
// @Param series query string false "系列 slug"
// @Param year query int false "年份"
// @Param keyword query string false "关键词"
// @Success 200 {object} utils.Response
// @Router /api/blog/articles [get]
func ListPublic(ctx *gin.Context) {
	var req dto.BlogListReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	result, err := newService(ctx).ListPublic(ctx, &req)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, result)
}

// GetPublic 公开文章详情
// @Summary 博客文章详情（公开）
// @Description 匿名可读；仅 public + published 的正文可访问
// @Tags 博客
// @Produce json
// @Param slug path string true "文章 slug"
// @Success 200 {object} utils.Response{data=vo.BlogArticleVO}
// @Router /api/blog/articles/{slug} [get]
func GetPublic(ctx *gin.Context) {
	detail, err := newService(ctx).GetPublicBySlug(ctx, ctx.Param("slug"))
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, detail)
}

// RecordView 记录一次阅读
// @Summary 记录文章阅读
// @Description 按 IP + 日期去重，公开文章有效
// @Tags 博客
// @Produce json
// @Param slug path string true "文章 slug"
// @Success 200 {object} utils.Response
// @Router /api/blog/articles/{slug}/view [post]
func RecordView(ctx *gin.Context) {
	if err := newService(ctx).RecordViewBySlug(ctx, ctx.Param("slug"), ctx.ClientIP()); err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, gin.H{"ok": true})
}

// ListTags 公开标签列表
// @Summary 博客标签列表（公开）
// @Tags 博客
// @Produce json
// @Success 200 {object} utils.Response{data=[]vo.BlogTagVO}
// @Router /api/blog/tags [get]
func ListTags(ctx *gin.Context) {
	data, err := newService(ctx).ListTags(ctx)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, data)
}

// ListSeries 公开系列列表
// @Summary 博客系列列表（公开）
// @Tags 博客
// @Produce json
// @Success 200 {object} utils.Response{data=[]vo.BlogSeriesVO}
// @Router /api/blog/series [get]
func ListSeries(ctx *gin.Context) {
	data, err := newService(ctx).ListSeries(ctx)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, data)
}

// ListArchive 公开归档列表
// @Summary 博客归档（公开）
// @Tags 博客
// @Produce json
// @Success 200 {object} utils.Response{data=[]vo.BlogArchiveVO}
// @Router /api/blog/archive [get]
func ListArchive(ctx *gin.Context) {
	data, err := newService(ctx).ListArchive(ctx)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, data)
}

// --- 管理端 ---

// AdminList 管理端文章列表
// @Summary 文章列表（管理端）
// @Tags 博客管理
// @Produce json
// @Param page query int false "页码"
// @Param pageSize query int false "每页数量"
// @Param status query string false "draft/published/archived"
// @Param keyword query string false "标题或 slug 关键词"
// @Success 200 {object} utils.Response
// @Router /api/admin/blog/articles [get]
func AdminList(ctx *gin.Context) {
	var req dto.BlogListReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	result, err := newService(ctx).AdminList(ctx, &req)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, result)
}

// AdminCreate 新建文章
// @Summary 新建文章（管理端）
// @Tags 博客管理
// @Accept json
// @Produce json
// @Param data body dto.BlogSaveReq true "文章内容"
// @Success 200 {object} utils.Response{data=vo.BlogArticleVO}
// @Router /api/admin/blog/articles [post]
func AdminCreate(ctx *gin.Context) {
	var req dto.BlogSaveReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	detail, err := newService(ctx).Create(ctx, utils.GetUIDFromContext(ctx), &req)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, detail)
}

// AdminGet 文章详情
// @Summary 文章详情（管理端）
// @Tags 博客管理
// @Produce json
// @Param id path int true "文章 ID"
// @Success 200 {object} utils.Response{data=vo.BlogArticleVO}
// @Router /api/admin/blog/articles/{id} [get]
func AdminGet(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorWithMsg(ctx, "无效的文章 ID", err)
		return
	}
	detail, err := newService(ctx).GetByID(ctx, id)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, detail)
}

// AdminUpdate 更新文章
// @Summary 更新文章（管理端）
// @Tags 博客管理
// @Accept json
// @Produce json
// @Param id path int true "文章 ID"
// @Param data body dto.BlogSaveReq true "文章内容"
// @Success 200 {object} utils.Response{data=vo.BlogArticleVO}
// @Router /api/admin/blog/articles/{id} [put]
func AdminUpdate(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorWithMsg(ctx, "无效的文章 ID", err)
		return
	}
	var req dto.BlogSaveReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	detail, err := newService(ctx).Update(ctx, id, &req)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, detail)
}

// AdminDelete 删除文章
// @Summary 删除文章（管理端）
// @Tags 博客管理
// @Produce json
// @Param id path int true "文章 ID"
// @Success 200 {object} utils.Response
// @Router /api/admin/blog/articles/{id} [delete]
func AdminDelete(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorWithMsg(ctx, "无效的文章 ID", err)
		return
	}
	if err := newService(ctx).Delete(ctx, id); err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, gin.H{"ok": true})
}

// AdminPublish 发布文章
// @Summary 发布文章（管理端）
// @Tags 博客管理
// @Produce json
// @Param id path int true "文章 ID"
// @Success 200 {object} utils.Response{data=vo.BlogArticleVO}
// @Router /api/admin/blog/articles/{id}/publish [post]
func AdminPublish(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorWithMsg(ctx, "无效的文章 ID", err)
		return
	}
	detail, err := newService(ctx).Publish(ctx, id)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, detail)
}

// AdminUnpublish 下线文章
// @Summary 下线文章（管理端）
// @Tags 博客管理
// @Produce json
// @Param id path int true "文章 ID"
// @Success 200 {object} utils.Response{data=vo.BlogArticleVO}
// @Router /api/admin/blog/articles/{id}/unpublish [post]
func AdminUnpublish(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorWithMsg(ctx, "无效的文章 ID", err)
		return
	}
	detail, err := newService(ctx).Unpublish(ctx, id)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, detail)
}
