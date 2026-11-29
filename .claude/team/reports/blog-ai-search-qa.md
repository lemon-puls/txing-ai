# QA：AI 问答站内检索（工具召回一致性）

- 结论：**PASS**（6/6，无 P0–P2）
- spec：`.claude/team/specs/blog-ai-search.md`
- 日期：2026-11-08
- 方式：Go 集成测试（真实 MySQL）+ API 实测（8083，新二进制）+ 浏览器验收（CDP 9223 / 5174）

---

## 1. 集成测试

命令（DSN 从 `runtime/config.yaml` 读取，未设置时测试自动 skip）：

```
BLOG_DB_DSN='...' go test ./internal/tool/blog ./internal/tool/wiki -run Integration -v
```

| 测试 | 断言 | 结果 |
|---|---|---|
| `TestSearchArticlesIntegration` | `SSE` → 首条 `sse-streaming-chat-api` 且无 RabbitMQ；`RAG` → `rag-retrieval-quality`；`检索` 返回 ≤8 | PASS |
| `TestSearchPagesIntegration` | `RAG` 不返回无关页；`Docker` 首条包含关键词 | PASS |

知识库侧日志确认：当时 `wiki_pages` 未建 FULLTEXT 索引，查询自动落到 LIKE 并通过断言；该索引已于 2026-11-09 补建（见 backlog），后续复跑无 FULLTEXT 报错。

## 2. 全局问答（/api/blog/ask）

| 问题 | 回答要点 | 结果 |
|---|---|---|
| 站内有哪些文章讲 RAG？ | 「站内目前只有 1 篇博客文章专门讲 RAG」+ `[[post:rag-retrieval-quality|RAG 的检索质量：从分块到重排]]` | PASS（改造前回答「博客与知识库暂未覆盖 RAG」） |
| 站内有哪些文章讲 SSE？ | 仅列出「用 SSE 构建可靠的流式对话接口」 | PASS（未夹带 RabbitMQ / RAG 文章） |

## 3. 浏览器验收

- 1440 `/blog` → 打开「问博客」→ 提问「站内有哪些文章讲 RAG？请给出标题。」
- 面板正常流式渲染回答，列出 RAG 文章与一篇补充阅读（向量检索），无 `panel-error`，控制台 0 error。
- 证据：`.claude/team/reports/evidence/ai-search-rag-1440-light.png`。

## 4. 公开列表搜索回归

| 关键词 | 结果 |
|---|---|
| `SSE` | 1（SSE 文章） |
| `RAG` | 1 |
| `检索` | 3（标题 2 + 正文 1） |
| `SSE 流式` | 1 |
| `qqqqqq` | 0 |

与上一轮验收一致，共享包替换未改变行为。

## 5. 工程

- `go build ./...` 通过；`gofmt` 无新增差异。
- 后端已用新二进制重启（8083）。

## 6. 观察项（P3）

1. 知识库 FULLTEXT 索引未建，工具每次先尝试 MATCH 报错再降级 LIKE，日志偏吵（生产执行 `sql/wiki_fulltext.sql` 后消失）。
2. 集成测试默认 skip，CI 需配置 `BLOG_DB_DSN`。
3. 多词查询放宽为「任一命中」，个别情况下可能召回只命中共用词的文章，由读取工具二次核实。
