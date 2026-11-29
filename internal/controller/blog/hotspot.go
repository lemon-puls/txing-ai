package blog

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"txing-ai/internal/dto"
	"txing-ai/internal/utils"
)

// ==================== 技术热点：管理端 + 公开接口 ====================
// 设计文档：docs/hotspot_design.md 第 7 节。
// 管理端挂 /api/admin（超管校验依赖路径前缀），公开端挂 /api/blog。

// --- 管理端 ---

// AdminGetHotspotSettings 读采集设置
// @Summary 热点采集设置（管理端）
// @Description 单行配置；已配置过 API Key 时 providerKeySet=true，接口绝不回传 Key 原文
// @Tags 博客管理
// @Produce json
// @Success 200 {object} utils.Response{data=vo.HotspotSettingsVO}
// @Router /api/admin/blog/hotspot/settings [get]
func AdminGetHotspotSettings(ctx *gin.Context) {
	data, err := newService(ctx).GetHotspotSettings(ctx)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, data)
}

// AdminSaveHotspotSettings 保存采集设置
// @Summary 保存热点采集设置（管理端）
// @Description providerKey 非空才更新密钥；执行时间须为 HH:MM；provider=deepseek 时必须已配置 Key
// @Tags 博客管理
// @Accept json
// @Produce json
// @Param data body dto.HotspotSettingsReq true "采集设置"
// @Success 200 {object} utils.Response{data=vo.HotspotSettingsVO}
// @Router /api/admin/blog/hotspot/settings [put]
func AdminSaveHotspotSettings(ctx *gin.Context) {
	var req dto.HotspotSettingsReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	data, err := newService(ctx).SaveHotspotSettings(ctx, &req)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, data)
}

// AdminRunHotspotNow 立即生成今日日报（异步）
// @Summary 立即生成今日热点日报（管理端）
// @Description 异步执行并返回 runId，前端轮询 runs 接口刷新；已有任务在运行时报错
// @Tags 博客管理
// @Produce json
// @Success 200 {object} utils.Response{data=map[string]int64}
// @Router /api/admin/blog/hotspot/run [post]
func AdminRunHotspotNow(ctx *gin.Context) {
	runId, err := newService(ctx).StartHotspotRun(ctx, "", "manual")
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, gin.H{"runId": runId})
}

// AdminListHotspotRuns 运行记录分页
// @Summary 热点运行记录（管理端）
// @Description 按日期倒序，data 为 page.PageVo[vo.HotspotRunVO]；estCostYuan 为字符串展示值（元）
// @Tags 博客管理
// @Produce json
// @Param page query int false "页码"
// @Param pageSize query int false "每页数量"
// @Success 200 {object} utils.Response
// @Router /api/admin/blog/hotspot/runs [get]
func AdminListHotspotRuns(ctx *gin.Context) {
	pageNum, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(ctx.DefaultQuery("pageSize", "10"))
	data, err := newService(ctx).ListHotspotRuns(ctx, pageNum, pageSize)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, data)
}

// AdminListHotspotItems 条目分页
// @Summary 热点条目（管理端）
// @Description 含已归档条目，data 为 page.PageVo[vo.HotspotItemVO]；支持领域/类型/状态筛选
// @Tags 博客管理
// @Produce json
// @Param page query int false "页码"
// @Param pageSize query int false "每页数量"
// @Param domain query string false "领域 key"
// @Param kind query string false "news/project"
// @Param status query string false "active/archived"
// @Success 200 {object} utils.Response
// @Router /api/admin/blog/hotspot/items [get]
func AdminListHotspotItems(ctx *gin.Context) {
	pageNum, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(ctx.DefaultQuery("pageSize", "10"))
	data, err := newService(ctx).ListHotspotItems(ctx, pageNum, pageSize,
		ctx.Query("domain"), ctx.Query("kind"), ctx.Query("status"))
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, data)
}

// AdminHotspotStatus 今日/最近运行状态
// @Summary 热点运行状态（管理端）
// @Description 返回 todayStatus/lastStatus/running，菜单红点用
// @Tags 博客管理
// @Produce json
// @Success 200 {object} utils.Response{data=vo.HotspotStatusVO}
// @Router /api/admin/blog/hotspot/status [get]
func AdminHotspotStatus(ctx *gin.Context) {
	data, err := newService(ctx).GetHotspotStatus(ctx)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, data)
}

// --- 公开端 ---

// ListHotspotPublic 公开热点条目列表
// @Summary 技术热点列表（公开）
// @Description 仅返回 active 且在保留期内的条目，按发现日期倒序+热度倒序；cursor 为日期（翻页取更早日期）
// @Tags 博客
// @Produce json
// @Param tab query string false "news（默认）/project"
// @Param domain query string false "领域 key"
// @Param keyword query string false "标题/介绍关键词"
// @Param cursor query string false "游标日期 YYYY-MM-DD"
// @Param limit query int false "每页数量，默认 30，上限 100"
// @Success 200 {object} utils.Response{data=vo.HotspotPublicPageVO}
// @Router /api/blog/hotspot [get]
func ListHotspotPublic(ctx *gin.Context) {
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "30"))
	data, err := newService(ctx).ListPublicHotspotItems(ctx,
		ctx.Query("tab"), ctx.Query("domain"), ctx.Query("keyword"), ctx.Query("tag"),
		ctx.Query("cursor"), limit)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, data)
}

// HotspotMetaPublic 领域元信息
// @Summary 热点领域列表（公开）
// @Description 返回启用领域（key/name），领域筛选 chips 用
// @Tags 博客
// @Produce json
// @Success 200 {object} utils.Response{data=vo.HotspotMetaVO}
// @Router /api/blog/hotspot/meta [get]
func HotspotMetaPublic(ctx *gin.Context) {
	data, err := newService(ctx).GetHotspotMeta(ctx)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, data)
}
