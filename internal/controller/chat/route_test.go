package chat

import (
	"testing"

	"github.com/gin-gonic/gin"
)

// 生图 HTTP 路由必须注册成功且路径与前端约定一致
// （gin 同 method 下静态/参数段冲突会在注册时 panic，这里顺带做启动级 smoke）
func TestRegisterImageRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	Register(engine.Group("/api/chat"), nil)

	routes := make(map[string]bool)
	for _, r := range engine.Routes() {
		routes[r.Method+" "+r.Path] = true
	}

	for _, want := range []string{
		"GET /api/chat/image/quota",
		"POST /api/chat/image/optimize",
	} {
		if !routes[want] {
			t.Fatalf("route %q not registered, got %v", want, routes)
		}
	}
}
