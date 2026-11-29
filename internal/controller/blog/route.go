package blog

import (
	"github.com/gin-gonic/gin"

	"txing-ai/internal/middleware"
)

// Register 博客路由：公开读写 + 管理端（/api/admin 前缀在 AuthMiddleware 中校验超管角色）
func Register(router gin.IRouter) {
	// 公开接口
	router.GET("/blog/articles", ListPublic)
	router.GET("/blog/recommendations", ListRecommendations)
	router.GET("/blog/articles/:slug", middleware.OptionalAuthMiddleware(), GetPublic)
	router.POST("/blog/articles/:slug/access", AccessPassword)
	router.POST("/blog/articles/:slug/view", RecordView)
	// 可选鉴权：超管登录态下跳过问答限流
	router.POST("/blog/articles/:slug/qa", middleware.OptionalAuthMiddleware(), AskCompanion)
	router.POST("/blog/ask", AskBlog)
	router.GET("/blog/tags", ListTags)
	router.GET("/blog/series", ListSeries)
	router.GET("/blog/archive", ListArchive)
	router.GET("/blog/themes", ListThemesPublic)
	router.GET("/blog/rss.xml", RSS)
	// 公开：技术热点（/hotspot 页）
	router.GET("/blog/hotspot", ListHotspotPublic)
	router.GET("/blog/hotspot/meta", HotspotMetaPublic)
	// 公开：某知识页关联的博客文章
	router.GET("/blog/by-wiki/:slug", AdminArticlesByWiki)

	// 管理端接口
	adminRouter := router.Group("/admin", middleware.AuthMiddleware())
	{
		adminRouter.GET("/blog/articles", AdminList)
		adminRouter.POST("/blog/articles", AdminCreate)
		adminRouter.GET("/blog/articles/:id", AdminGet)
		adminRouter.PUT("/blog/articles/:id", AdminUpdate)
		adminRouter.DELETE("/blog/articles/:id", AdminDelete)
		adminRouter.POST("/blog/articles/:id/publish", AdminPublish)
		adminRouter.POST("/blog/articles/:id/unpublish", AdminUnpublish)
		adminRouter.GET("/blog/articles/:id/versions", AdminListVersions)
		adminRouter.GET("/blog/articles/:id/versions/:versionId", AdminGetVersion)
		adminRouter.POST("/blog/articles/:id/versions/:versionId/restore", AdminRestoreVersion)
		adminRouter.POST("/blog/articles/:id/ingest-wiki", AdminIngestToWiki)
		adminRouter.GET("/blog/by-wiki/:slug", AdminArticlesByWiki)

		// AI 写作助手
		adminRouter.POST("/blog/ai/summary", AdminAISummary)
		adminRouter.POST("/blog/ai/tags", AdminAITags)
		adminRouter.POST("/blog/ai/titles", AdminAITitles)
		adminRouter.POST("/blog/ai/polish", AdminAIPolish)
		adminRouter.POST("/blog/ai/rewrite", AdminAIRewrite)
		adminRouter.POST("/blog/ai/proofread", AdminAIProofread)

		// --- 多平台同步（掘金先行） ---
		adminRouter.GET("/blog/sync/platforms", AdminSyncPlatforms)
		adminRouter.PUT("/blog/sync/platforms/:platform/credential", AdminSaveSyncCredential)
		adminRouter.DELETE("/blog/sync/platforms/:platform/credential", AdminDeleteSyncCredential)
		adminRouter.POST("/blog/sync/platforms/:platform/verify", AdminVerifySyncCredential)
		adminRouter.GET("/blog/sync/platforms/:platform/taxonomy", AdminSyncTaxonomy)
		adminRouter.GET("/blog/sync/platforms/:platform/tags", AdminSearchPlatformTags)
		// 浏览器扩展接入（自动续期凭据）
		adminRouter.POST("/blog/sync/agent-tokens", AdminIssueSyncAgentToken)
		adminRouter.GET("/blog/sync/agent-tokens", AdminListSyncAgentTokens)
		adminRouter.DELETE("/blog/sync/agent-tokens/:id", AdminRevokeSyncAgentToken)
		// 扩展侧接口：接入令牌鉴权，放在公开路由组
		router.POST("/blog/sync/agent/credential", AgentSyncCredential)
		adminRouter.GET("/blog/sync/platforms/:platform/articles", AdminListPlatformArticles)
		adminRouter.POST("/blog/sync/platforms/:platform/import", AdminImportPlatformArticles)
		adminRouter.GET("/blog/sync/platforms/:platform/dashboard", AdminPlatformDashboard)
		adminRouter.POST("/blog/sync/articles/metrics", AdminArticlePlatformMetrics)
		adminRouter.POST("/blog/sync/articles/bulk", AdminBulkPushArticles)
		adminRouter.GET("/blog/sync/articles/:id", AdminSyncArticleStatus)
		adminRouter.POST("/blog/sync/articles/:id/:platform", AdminPushArticleSync)
		adminRouter.POST("/blog/ai/draft-from-wiki", AdminAIDraftFromWiki)

		// 系列
		adminRouter.GET("/blog/series", AdminListSeries)
		adminRouter.POST("/blog/series", AdminCreateSeries)
		adminRouter.PUT("/blog/series/:id", AdminUpdateSeries)
		adminRouter.DELETE("/blog/series/:id", AdminDeleteSeries)

		// 统计
		adminRouter.GET("/blog/stats/overview", AdminStatsOverview)
		adminRouter.GET("/blog/stats/articles", AdminTopArticles)
		adminRouter.GET("/blog/stats/views-trend", AdminViewsTrend)
		adminRouter.GET("/blog/media", AdminMediaList)
		adminRouter.GET("/blog/questions", AdminQuestions)
		adminRouter.POST("/blog/questions/draft", AdminQuestionDraft)
		adminRouter.POST("/blog/themes/ai", AdminThemeAI)
		adminRouter.POST("/blog/ai/image/plan", AdminAIImagePlan)
		adminRouter.POST("/blog/ai/image/generate", AdminAIImageGenerate)
		adminRouter.GET("/blog/ai/image/quota", AdminAIImageQuota)
		adminRouter.GET("/blog/ai/images", AdminAIImageList)
		adminRouter.POST("/blog/ai/images/:id/regenerate", AdminAIImageRegenerate)
		adminRouter.GET("/blog/series/:id/articles", AdminSeriesArticles)
		adminRouter.PUT("/blog/series/:id/order", AdminSeriesOrder)

		// 自定义主题
		adminRouter.GET("/blog/themes", AdminListThemes)
		adminRouter.POST("/blog/themes", AdminCreateTheme)
		adminRouter.PUT("/blog/themes/:id", AdminUpdateTheme)
		adminRouter.DELETE("/blog/themes/:id", AdminDeleteTheme)

		// 技术热点：设置 / 手动运行 / 运行记录 / 条目 / 状态
		adminRouter.GET("/blog/hotspot/settings", AdminGetHotspotSettings)
		adminRouter.PUT("/blog/hotspot/settings", AdminSaveHotspotSettings)
		adminRouter.POST("/blog/hotspot/run", AdminRunHotspotNow)
		adminRouter.GET("/blog/hotspot/runs", AdminListHotspotRuns)
		adminRouter.GET("/blog/hotspot/items", AdminListHotspotItems)
		adminRouter.GET("/blog/hotspot/status", AdminHotspotStatus)
	}
}
