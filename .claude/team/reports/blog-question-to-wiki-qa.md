# QA：读者提问 → 知识页草稿

- 结论：**PASS**（5/5，无 P0–P2）
- spec：`.claude/team/specs/blog-question-to-wiki.md`
- 日期：2026-11-10
- 方式：浏览器验收（CDP 9223 / 5174，管理员会话）+ 数据库只读核对

---

## 1. 提问聚合

- `/admin/blog/stats` 新增「读者高频提问」面板，实测 12 条：
  - 「如何实现SSE心跳」5 次 · 2026-11-10
  - 「站内有哪些文章讲 RAG？请给出标题。」3 次 · 2026-11-08
  - 「如何实现 SSE 的心跳？」2 次 · 2026-11-09
- 每条带回答摘要与「生成知识页草稿」按钮。

## 2. 一键生成草稿

| 步骤 | 结果 |
|---|---|
| 点击第一条的「生成知识页草稿」 | 提示成功，面板头显示「已生成《如何实现SSE心跳》，去审核」 |
| 数据库核对 | `wiki_pages id=170`，`kb_id=2`（博客库），`slug=ruheshixianssexintiao`，`title=如何实现SSE心跳`，`status=draft`，`page_type=concept`，正文 1045 字 |
| 正文内容 | `## 问题` + 原问题 + `## 已有回答（来自站内 AI，待核实与补充）` + 回答（含 `[[post:sse-streaming-chat-api|…]]` 引用）+ `## 待补充` |
| 知识库审核列表 | `/admin/wiki?kb=blog&tab=drafts` 能看到该草稿标题 |

## 3. 清理与工程

- 测试草稿通过 `DELETE /api/admin/wiki/drafts/170?kbId=2` 软删除（库中 `delete_time` 已写入）。
- `go build ./...`、`pnpm build`（32.91s）通过；后端已用新二进制重启（8083）。

## 4. 证据

`.claude/team/reports/evidence/questions-draft-1440-light.png`（数据面板）、`questions-draft-wiki-1440-light.png`（审核列表中的草稿）。

## 5. 观察点（P3）

1. 聚合只做文本归一化，不做语义合并（多一个「的」就会分成两条）。
2. 同一问题重复生成会产生多份草稿（slug 自动加后缀），暂无去重提示。
3. 标题由问题固定生成，需到知识库后台修改。
