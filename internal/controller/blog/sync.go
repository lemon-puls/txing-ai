package blog

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"txing-ai/internal/dto"
	"txing-ai/internal/domain"
	"txing-ai/internal/utils"
)

// ==================== 多平台同步（管理端） ====================
// 凭据原文只进不外带：保存即验证，接口仅返回状态与昵称。

// AdminSyncPlatforms 平台列表与连接状态
// @Summary 同步平台列表（管理端）
// @Tags 博客管理
// @Produce json
// @Success 200 {object} utils.Response{data=[]vo.SyncPlatformVO}
// @Router /api/admin/blog/sync/platforms [get]
func AdminSyncPlatforms(ctx *gin.Context) {
	utils.OkWithData(ctx, newService(ctx).SyncPlatforms(ctx))
}

// AdminSaveSyncCredential 保存平台凭据（先验证后落库）
// @Summary 保存同步平台凭据（管理端）
// @Tags 博客管理
// @Accept json
// @Produce json
// @Param platform path string true "平台标识"
// @Param data body dto.SyncCredentialReq true "凭据原文（掘金为整串 Cookie）"
// @Success 200 {object} utils.Response{data=vo.SyncPlatformVO}
// @Router /api/admin/blog/sync/platforms/{platform}/credential [put]
func AdminSaveSyncCredential(ctx *gin.Context) {
	var req dto.SyncCredentialReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	svc := newService(ctx)
	adapter, err := svc.GetPlatformAdapter(domain.SyncPlatform(ctx.Param("platform")))
	if err != nil {
		utils.ErrorWithMsg(ctx, err.Error(), nil)
		return
	}
	out, err := svc.SaveSyncCredential(ctx, adapter, strings.TrimSpace(req.Cookie))
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, out)
}

// AdminDeleteSyncCredential 移除平台凭据
// @Summary 移除同步平台凭据（管理端）
// @Tags 博客管理
// @Produce json
// @Param platform path string true "平台标识"
// @Success 200 {object} utils.Response
// @Router /api/admin/blog/sync/platforms/{platform}/credential [delete]
func AdminDeleteSyncCredential(ctx *gin.Context) {
	svc := newService(ctx)
	if err := svc.DeleteSyncCredential(ctx, ctx.Param("platform")); err != nil {
		fail(ctx, err)
		return
	}
	utils.Ok(ctx)
}

// AdminVerifySyncCredential 验证凭据（可传新凭据测试，不传则验证已保存的）
// @Summary 验证同步平台凭据（管理端）
// @Tags 博客管理
// @Accept json
// @Produce json
// @Param platform path string true "平台标识"
// @Param data body dto.SyncCredentialReq false "可选：待验证的凭据"
// @Success 200 {object} utils.Response
// @Router /api/admin/blog/sync/platforms/{platform}/verify [post]
func AdminVerifySyncCredential(ctx *gin.Context) {
	var req dto.SyncCredentialReq
	_ = ctx.ShouldBindJSON(&req)
	svc := newService(ctx)
	adapter, err := svc.GetPlatformAdapter(domain.SyncPlatform(ctx.Param("platform")))
	if err != nil {
		utils.ErrorWithMsg(ctx, err.Error(), nil)
		return
	}
	out, err := svc.VerifySyncCredential(ctx, adapter, strings.TrimSpace(req.Cookie))
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, out)
}

// AdminSyncArticleStatus 文章的各平台同步记录
// @Summary 文章同步记录（管理端）
// @Tags 博客管理
// @Produce json
// @Param id path int true "文章ID"
// @Success 200 {object} utils.Response{data=[]vo.SyncRecordVO}
// @Router /api/admin/blog/sync/articles/{id} [get]
func AdminSyncArticleStatus(ctx *gin.Context) {
	var articleID int64
	if _, err := fmt.Sscanf(ctx.Param("id"), "%d", &articleID); err != nil {
		utils.ErrorWithMsg(ctx, "文章 ID 无效", nil)
		return
	}
	svc := newService(ctx)
	utils.OkWithData(ctx, svc.SyncArticleStatus(ctx, articleID))
}

// AdminPushArticleSync 推送文章到平台
// @Summary 推送文章到同步平台（管理端）
// @Description 默认推送为平台草稿（mode=draft）；重复推送更新同一篇平台草稿，不产生重复文章
// @Tags 博客管理
// @Accept json
// @Produce json
// @Param id path int true "文章ID"
// @Param platform path string true "平台标识"
// @Param data body dto.SyncPushReq false "推送选项"
// @Success 200 {object} utils.Response{data=vo.SyncPushVO}
// @Router /api/admin/blog/sync/articles/{id}/{platform} [post]
func AdminPushArticleSync(ctx *gin.Context) {
	var req dto.SyncPushReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		req = dto.SyncPushReq{}
	}
	svc := newService(ctx)
	var articleID int64
	if _, err := fmt.Sscanf(ctx.Param("id"), "%d", &articleID); err != nil {
		utils.ErrorWithMsg(ctx, "文章 ID 无效", nil)
		return
	}
	out, err := svc.PushArticleToPlatform(ctx, articleID, ctx.Param("platform"), req.Mode, req.CategoryID, req.TagIds)
	if out == nil || err != nil {
		// 失败时也带上已生成的记录快照（含失败原因），便于前端展示
		if out != nil {
			utils.OkWithData(ctx, out)
			return
		}
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, out)
}

// AdminSyncTaxonomy 平台分类/标签字典（直接发布模式）
// @Summary 平台分类与标签（管理端）
// @Tags 博客管理
// @Produce json
// @Param platform path string true "平台标识"
// @Success 200 {object} utils.Response
// @Router /api/admin/blog/sync/platforms/{platform}/taxonomy [get]
func AdminSyncTaxonomy(ctx *gin.Context) {
	svc := newService(ctx)
	out, err := svc.SyncTaxonomy(ctx, ctx.Param("platform"))
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, out)
}

// AdminListPlatformArticles 列出平台账号文章（导入面板用）
// @Summary 列出第三方平台我的文章（管理端）
// @Tags 博客管理
// @Produce json
// @Param platform path string true "平台标识"
// @Param cursor query string false "分页游标"
// @Param limit query int false "每页数量（≤50）"
// @Success 200 {object} utils.Response{data=vo.SyncArticlePageVO}
// @Router /api/admin/blog/sync/platforms/{platform}/articles [get]
func AdminListPlatformArticles(ctx *gin.Context) {
	limit := 20
	if v, err := strconv.Atoi(ctx.Query("limit")); err == nil && v > 0 {
		limit = v
	}
	svc := newService(ctx)
	out, err := svc.ListPlatformArticles(ctx, ctx.Param("platform"), ctx.Query("cursor"), limit)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, out)
}

// AdminImportPlatformArticles 从平台导入文章
// @Summary 从第三方平台导入文章（管理端）
// @Description 勾选导入（articleIds）或全量导入（all=true）；按平台文章 ID 去重，已存在自动跳过
// @Tags 博客管理
// @Accept json
// @Produce json
// @Param platform path string true "平台标识"
// @Param data body dto.SyncImportReq true "导入选项"
// @Success 200 {object} utils.Response{data=vo.SyncImportResultVO}
// @Router /api/admin/blog/sync/platforms/{platform}/import [post]
func AdminImportPlatformArticles(ctx *gin.Context) {
	var req dto.SyncImportReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	authorID := utils.GetFromContext[int64](ctx, "userId")
	svc := newService(ctx)
	out, err := svc.ImportPlatformArticles(ctx, authorID, ctx.Param("platform"), req.ArticleIds, req.All)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, out)
}

// AdminPlatformDashboard 平台数据看板
// @Summary 第三方平台数据看板（管理端）
// @Description 平台文章总数、总阅读/点赞/评论/收藏、Top10、同步覆盖率与每日趋势（每日快照）
// @Tags 博客管理
// @Produce json
// @Param platform path string true "平台标识"
// @Param days query int false "趋势天数（默认30）"
// @Param refresh query int false "1=强制刷新平台数据"
// @Success 200 {object} utils.Response{data=vo.PlatformDashboardVO}
// @Router /api/admin/blog/sync/platforms/{platform}/dashboard [get]
func AdminPlatformDashboard(ctx *gin.Context) {
	days := 30
	if v, err := strconv.Atoi(ctx.Query("days")); err == nil && v > 0 {
		days = v
	}
	force := ctx.Query("refresh") == "1"
	svc := newService(ctx)
	out, err := svc.PlatformDashboard(ctx, ctx.Param("platform"), days, force)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, out)
}

// AdminArticlePlatformMetrics 文章级平台数据（批量）
// @Summary 文章的平台同步状态与数据（管理端）
// @Tags 博客管理
// @Accept json
// @Produce json
// @Param data body dto.ArticleIDsReq true "文章 ID 列表与平台"
// @Success 200 {object} utils.Response{data=[]vo.ArticlePlatformMetricsVO}
// @Router /api/admin/blog/sync/articles/metrics [post]
func AdminArticlePlatformMetrics(ctx *gin.Context) {
	var req dto.ArticleIDsReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	svc := newService(ctx)
	out, err := svc.ArticlePlatformMetrics(ctx, req.Platform, req.ArticleIds)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, out)
}

// AdminBulkPushArticles 批量推送文章到平台
// @Summary 批量推送文章到第三方平台（管理端）
// @Description 逐篇推送（默认草稿），单篇失败不影响其它；已推送过的更新同一草稿
// @Tags 博客管理
// @Accept json
// @Produce json
// @Param data body dto.ArticleIDsReq true "文章 ID 列表与平台"
// @Success 200 {object} utils.Response{data=vo.BulkPushResultVO}
// @Router /api/admin/blog/sync/articles/bulk [post]
func AdminBulkPushArticles(ctx *gin.Context) {
	var req dto.ArticleIDsReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	mode := strings.TrimSpace(req.Mode)
	if mode == "" {
		mode = "draft"
	}
	svc := newService(ctx)
	out, err := svc.BulkPushArticles(ctx, req.Platform, req.ArticleIds, mode)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, out)
}

// AdminSearchPlatformTags 平台标签搜索（发布选标签）
// @Summary 搜索第三方平台标签（管理端）
// @Tags 博客管理
// @Produce json
// @Param platform path string true "平台标识"
// @Param keyword query string false "关键词"
// @Success 200 {object} utils.Response
// @Router /api/admin/blog/sync/platforms/{platform}/tags [get]
func AdminSearchPlatformTags(ctx *gin.Context) {
	svc := newService(ctx)
	out, err := svc.SearchPlatformTags(ctx, ctx.Param("platform"), ctx.Query("keyword"))
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, gin.H{"tags": out})
}

// --- 浏览器扩展接入（自动续期凭据） ---

// AdminIssueSyncAgentToken 生成扩展接入令牌
// @Summary 生成浏览器扩展接入令牌（管理端）
// @Description 令牌只允许写入平台凭据，可随时吊销；明文仅返回一次
// @Tags 博客管理
// @Accept json
// @Produce json
// @Param data body dto.SyncAgentTokenReq false "备注"
// @Success 200 {object} utils.Response{data=vo.SyncAgentTokenVO}
// @Router /api/admin/blog/sync/agent-tokens [post]
func AdminIssueSyncAgentToken(ctx *gin.Context) {
	var req dto.SyncAgentTokenReq
	_ = ctx.ShouldBindJSON(&req)
	svc := newService(ctx)
	out, err := svc.IssueAgentToken(ctx, req.Label)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, out)
}

// AdminListSyncAgentTokens 接入令牌列表（不含明文）
// @Summary 扩展接入令牌列表（管理端）
// @Tags 博客管理
// @Produce json
// @Success 200 {object} utils.Response{data=[]vo.SyncAgentTokenVO}
// @Router /api/admin/blog/sync/agent-tokens [get]
func AdminListSyncAgentTokens(ctx *gin.Context) {
	svc := newService(ctx)
	out, err := svc.ListAgentTokens(ctx)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, out)
}

// AdminRevokeSyncAgentToken 吊销接入令牌
// @Summary 吊销扩展接入令牌（管理端）
// @Tags 博客管理
// @Produce json
// @Param id path int true "令牌ID"
// @Success 200 {object} utils.Response
// @Router /api/admin/blog/sync/agent-tokens/{id} [delete]
func AdminRevokeSyncAgentToken(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		utils.ErrorWithMsg(ctx, "令牌 ID 无效", nil)
		return
	}
	svc := newService(ctx)
	if err := svc.RevokeAgentToken(ctx, id); err != nil {
		fail(ctx, err)
		return
	}
	utils.Ok(ctx)
}

// AgentSyncCredential 扩展推送平台凭据（令牌鉴权，无需管理员登录态）
// @Summary 浏览器扩展同步平台凭据（公开接口 + 接入令牌）
// @Description 请求头 X-Sync-Token 携带接入令牌；只允许写入凭据
// @Tags 博客管理
// @Accept json
// @Produce json
// @Param data body dto.SyncAgentCredentialReq true "平台与 Cookie"
// @Success 200 {object} utils.Response{data=vo.SyncPlatformVO}
// @Router /api/blog/sync/agent/credential [post]
func AgentSyncCredential(ctx *gin.Context) {
	var req dto.SyncAgentCredentialReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		utils.ValidateError(ctx, err)
		return
	}
	token := ctx.GetHeader("X-Sync-Token")
	svc := newService(ctx)
	out, err := svc.AgentSyncCredential(ctx, token, req.Platform, req.Cookie)
	if err != nil {
		fail(ctx, err)
		return
	}
	utils.OkWithData(ctx, out)
}
