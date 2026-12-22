package ops

import (
	"github.com/gin-gonic/gin"
	"txing-ai/internal/middleware"
)

func Register(router gin.IRouter) {

	// 管理端路由（/api/admin 前缀在 AuthMiddleware 中校验超管角色）
	adminRouter := router.Group("/admin", middleware.AuthMiddleware())
	{
		adminRouter.POST("/ops/chat/stream", ChatStream)

		// 会话持久化（聊天记录）
		adminRouter.POST("/ops/chat/sessions/list", GetOpsSessionList)
		adminRouter.GET("/ops/chat/sessions/:id", GetOpsSessionDetail)
		adminRouter.DELETE("/ops/chat/sessions/:id", DeleteOpsSession)
		adminRouter.POST("/ops/chat/sessions/:id/append", AppendOpsSession)

		// 运营助手：博客文章批量发布并汇入知识库（确认卡片调用，两步执行 + 状态轮询）
		adminRouter.POST("/ops/blog/publish-ingest", ExecuteBlogPublishIngest)
		adminRouter.POST("/ops/blog/publish-ingest/status", GetBlogPublishIngestStatus)
		adminRouter.POST("/ops/blog/publish-ingest/confirm-drafts", ConfirmBlogPublishIngestDrafts)

		// 通用 Agent 统一交互响应（回答提问 / 确认或取消写操作；服务端强制校验与执行）
		adminRouter.POST("/ops/agent/interactions/:id/respond", RespondInteraction)

		// 运营 Agent Skills 后台管理
		adminRouter.GET("/ops/skills/list", ListOpsSkills)
		adminRouter.GET("/ops/skills/:id", GetOpsSkill)
		adminRouter.POST("/ops/skills", CreateOpsSkill)
		adminRouter.PUT("/ops/skills/:id", UpdateOpsSkill)
		adminRouter.DELETE("/ops/skills/:id", DeleteOpsSkill)
		adminRouter.PUT("/ops/skills/:id/status", UpdateOpsSkillStatus)
	}

}
