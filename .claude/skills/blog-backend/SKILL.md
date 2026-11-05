---
name: blog-backend
description: 博客后端实现经验包。做博客 API、数据模型、知识库联动、AI 链路时使用，记录约定、命令与坑。
---

# 博客后端经验包

## 代码落点

- 控制器：`internal/controller/blog/{controller.go,route.go}`
- 服务：`internal/service/blog/{service.go,ai.go,links.go,feed.go,render.go}`
- 模型：`internal/domain/blog.go`、`internal/domain/wiki.go`
- 工具：`internal/tool/blog/tools.go`、`internal/tool/wiki/tools.go`

## 命令

```bash
go build ./...
make gen       # Swagger
go test ./...
```

## 约定

- 管理端路径必须在 `/api/admin/...` 下（超管校验依赖前缀）。
- 公开接口不挂 `AuthMiddleware`。
- 响应：`utils.OkWithData` / `utils.ErrorWithMsg`。
- SSE 参考 `controller/wiki/controller.go`；聊天是 WebSocket。
- 全文检索：FULLTEXT 失败降级 LIKE。
- 知识库：所有 wiki 数据按 `kb_id` 隔离；工具、index、日志都要带 KBID。
- 私有/密码文章不得进入搜索、RSS、sitemap、公开问答、公开知识库。

## 坑

- `(kb_id, slug)` 不能做唯一索引：草稿与已发布页可并存；用应用层 upsert。
- 已 `ingested` 的源再次触发编译要拒绝；原子状态更新防并发。
- 知识库 index 是 `wiki_kv` 里每库一条缓存，不是 `wiki_pages` 页面。
- 博客 AI 只检索配置的 `blog.wiki_kb_key`。
- 软删除计数用 `delete_time IS NULL` 过滤。
