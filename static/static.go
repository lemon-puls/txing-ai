package static

import (
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"

	"github.com/gin-gonic/gin"
)

//go:embed frontend/dist/*
var frontend embed.FS

// Register 托管前端静态资源，并为 history 路由提供 SPA fallback。
// 生产环境 SPA base 为 /dash/，因此组路由为 /dash；未命中静态文件的页面请求回退到 index.html。
func Register(router gin.IRouter) {
	// 获取dist子文件系统
	dist, err := fs.Sub(frontend, "frontend/dist")
	if err != nil {
		panic(err)
	}
	// history 路由回退：必须在静态文件路由之前注册，才能对已匹配的 /dash/* 请求生效
	router.Use(spaFallback(dist))
	// 静态文件服务
	router.StaticFS("/", http.FS(dist))
}

// spaFallback 将 /dash 下未命中静态文件的页面请求重写到 index.html。
// 带扩展名的资源请求保持原样，由静态文件处理器返回 404，避免把 JS/CSS 缺失误当页面。
func spaFallback(dist fs.FS) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if ctx.Request.Method != http.MethodGet && ctx.Request.Method != http.MethodHead {
			ctx.Next()
			return
		}

		requestPath := strings.TrimPrefix(ctx.Request.URL.Path, "/dash")
		if requestPath == "" || requestPath == "/" {
			ctx.Next()
			return
		}
		if path.Ext(requestPath) != "" {
			ctx.Next()
			return
		}

		if _, err := fs.Stat(dist, strings.TrimPrefix(requestPath, "/")); err != nil {
			// 直接返回 index.html，避免 FileServer 对 /index.html 做 301 重定向。
			indexHTML, readErr := fs.ReadFile(dist, "index.html")
			if readErr != nil {
				ctx.Next()
				return
			}
			ctx.Data(http.StatusOK, "text/html; charset=utf-8", indexHTML)
			ctx.Abort()
			return
		}
		ctx.Next()
	}
}
