# QA：搜索可信度（布尔短语召回 / 相关度排序 / 命中片段）

- 结论：**PASS**（6/6，无 P0–P2）
- spec：`.claude/team/specs/blog-search-relevance.md`
- 审计原问题：`.claude/team/reports/blog-ux-audit-2026-11-08.md` P2-2
- 日期：2026-11-08
- 方式：API 实测（后端 8083，重新构建并重启）+ 浏览器验收（browser-use / CDP 9223，前端 5174）

---

## 1. 召回准确性（API）

| 关键词 | 改造前 | 改造后 | 命中字段 |
|---|---|---|---|
| `SSE` | 3 篇（2 篇正文不含 SSE） | **1 篇**（用 SSE 构建可靠的流式对话接口） | title |
| `Docker` | — | 1 篇 | title |
| `RAG` | — | 1 篇（零结果回退 LIKE） | title |
| `检索` | — | 3 篇：知识库问答 / RAG / 双向链接 | title,title,content |
| `SSE 流式` | — | 1 篇（多词 AND） | title |
| `qqqqqq` | 0 | 0，空态显示「没有找到包含「qqqqqq」的文章」 | — |
| `C`（单字） | — | 6 篇走 LIKE（ngram 无 token） | title/summary/content |

排序验证：`检索` 结果顺序为「标题命中 → 标题命中 → 正文命中（附片段）」，正文命中排在最后，符合 字段优先级 > 时间。

## 2. 命中片段（API + 浏览器）

- `检索` 的正文命中项返回：`matchField=content`、`matchSnippet="…从“存放”到“连接” 传统笔记的问题是：写完就沉底。双向链接改变的是检索路径——你从任意一个概念出发，都能沿着…"`，Markdown 标记已剥离。
- 前端：结果行显示「正文命中」徽标 + 片段，关键词 `<mark>` 高亮；标题/摘要命中同样高亮（多关键词逐个高亮）。
- 1440 亮/暗、390 窄屏（chip「搜索：检索」可见）均正常，390 无横向滚动。

## 3. 性能

- `keyword=检索`：8.25 / 8.99 / 10.14 / 9.21 / 7.90 ms。
- 无关键词列表：8.98 / 7.97 / 8.67 ms —— 关键词路径无额外查询，片段在内存中生成。

## 4. 工程

- `go build ./...` 通过、`gofmt` 无差异；后端已用新二进制重启（8083）。
- `pnpm build` 通过（36.87s）。
- 首屏请求数不变（纯后端字段 + 前端渲染）。

## 5. 证据

`.claude/team/reports/evidence/`：

- `search-rag-1440-light.png`（单词精确召回 + 标题高亮）
- `search-content-hit-1440-light.png`（正文命中片段 + 徽标 + 排序）
- `search-390-light.png`（移动端 chip + 高亮 + 片段）
- `search-sse-1440-dark.png`（暗色高亮）

## 6. 观察项（P3）

1. AI 站内检索工具（`internal/tool/blog/tools.go`）仍为 NATURAL LANGUAGE + 无相关度排序，存在同样误召回，未在本轮范围内（需 AI 链路回归）。
2. 零结果回退会扫 `content_md` 全表；当前数据量下 ≈9ms，量级上千后需再评估。
3. 片段只取最靠前的一个命中位置，不拼接多段。
