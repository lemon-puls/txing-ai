package site

import (
	"github.com/gin-gonic/gin"

	"txing-ai/internal/middleware"
)

// Register 注册客户端功能开关路由：公开读取 + 管理端读写
// Public read endpoint + admin read/write endpoints.
func Register(router gin.IRouter) {
	router.GET("/site/features", PublicFeatures)

	adminGroup := router.Group("/admin/site", middleware.AuthMiddleware())
	{
		adminGroup.GET("/features", AdminGetFeatures)
		adminGroup.PUT("/features", AdminUpdateFeatures)
	}
}
