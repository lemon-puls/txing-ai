package auth

import (
	"github.com/gin-gonic/gin"

	"txing-ai/internal/middleware"
)

// Register 第三方登录路由
// Register third-party login routes.
func Register(r *gin.RouterGroup) {
	authGroup := r.Group("/auth")
	{
		// 公开：可用性探测 + 发起登录 + 回调 + 换取令牌
		authGroup.GET("/providers", Providers)
		authGroup.GET("/github/login", GithubLogin)
		authGroup.GET("/github/callback", GithubCallback)
		authGroup.POST("/exchange", Exchange)

		// 需要登录：发起绑定、查看绑定、解绑
		auth := middleware.AuthMiddleware()
		authGroup.POST("/github/bind", auth, GithubBindStart)
		authGroup.GET("/bindings", auth, ListBindings)
		authGroup.DELETE("/bindings/:provider", auth, Unbind)
	}
}
