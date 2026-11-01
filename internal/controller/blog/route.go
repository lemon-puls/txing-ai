package blog

import (
	"github.com/gin-gonic/gin"

	"txing-ai/internal/middleware"
)

// Register 博客路由：公开读写 + 管理端（/api/admin 前缀在 AuthMiddleware 中校验超管角色）
func Register(router gin.IRouter) {
	// 公开接口
	router.GET("/blog/articles", ListPublic)
	router.GET("/blog/articles/:slug", GetPublic)
	router.POST("/blog/articles/:slug/view", RecordView)
	router.GET("/blog/tags", ListTags)
	router.GET("/blog/series", ListSeries)
	router.GET("/blog/archive", ListArchive)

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
	}
}
