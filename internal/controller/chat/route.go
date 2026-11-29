package chat

import (
	"txing-ai/internal/iface"
	"txing-ai/internal/middleware"

	"github.com/gin-gonic/gin"
)

func Register(router gin.IRouter, resProvider iface.ResourceProvider) {
	// WebSocket 连接
	router.GET("/ws", middleware.AuthMiddleware(), func(ctx *gin.Context) {
		Chat(ctx, resProvider)
	})
	// 获取会话列表
	router.POST("/conversation/list", middleware.AuthMiddleware(), GetConversationList)

	// 获取会话详情
	router.GET("/conversations/:id", middleware.AuthMiddleware(), GetConversationDetail)

	// 更新会话高级参数（不发送消息也可持久化）
	router.PUT("/conversations/:id/params", middleware.AuthMiddleware(), UpdateConversationParams)

	// 批量删除会话
	router.POST("/conversations/deletebatch", middleware.AuthMiddleware(), BatchDeleteConversations)

	// AI 对话生图：今日额度 / 提示词优化
	router.GET("/image/quota", middleware.AuthMiddleware(), GetImageQuota)
	router.POST("/image/optimize", middleware.AuthMiddleware(), OptimizeImagePrompt)
}
