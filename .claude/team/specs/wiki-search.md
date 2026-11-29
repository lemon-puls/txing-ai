# Spec：知识库公开搜索（正文覆盖 + 通配符转义 + 标题优先）

> 状态：`done`（2026-11-08，API + 浏览器验收 PASS；报告 `.claude/team/reports/wiki-search-qa.md`）
> 日期：2026-11-08
> 来源：站内检索改造时发现的同源问题（`blog-ai-search` 批次的延伸）

---

## 1. 范围

`/wiki` 搜索框调用的 `applyPageFilters`（`internal/service/wiki/service.go`）存在三个问题：

1. **只搜标题/slug/摘要**：只在正文出现的概念（命令、端口的补充说明、类名）搜不到。
2. **未转义 LIKE 通配符**：输入 `%` 会匹配全部页面，`_` 会匹配任意单字符。
3. **无相关性排序**：命中标题与命中正文的页面混在一起，按更新时间排。

非目标：知识库 FULLTEXT 索引迁移（本机未执行，`sql/wiki_fulltext.sql`）、后台审核列表交互、AI 检索工具（已在 `blog-ai-search` 修复）。

## 2. 方案

- `applyPageFilters`：关键词 `TrimSpace` 后用 `searchtext.EscapeLike` 转义，过滤条件扩展为 `title / slug / summary / content` 任一命中。
- `PublicListPublished`：`Count` 之后给查询加排序 `CASE WHEN title LIKE ? THEN 0 ELSE 1 END`，标题命中优先，其余仍按 `update_time DESC`（避免把 ORDER BY 混进计数查询）。
- 复用 `internal/utils/searchtext` 的转义函数，与博客检索保持一致。

## 3. 验收标准与结果

| # | 标准 | 结果 |
|---|---|---|
| 1 | 只在正文出现的词可搜到 | PASS：`3.13-management` 命中 3 页（含 Docker 部署页正文） |
| 2 | `%` / `_` 不再作为通配符 | PASS：`keyword=%` 返回 0，页面显示「没有找到匹配的知识页」 |
| 3 | 标题命中优先 | PASS：`Docker` 首条为标题「Docker」的概念页 |
| 4 | 无结果 / 有结果三态正常 | PASS：`RAG` → 0 条空态；`25672` → 2 条 |
| 5 | 后台列表不受破坏（共用同一过滤器） | PASS：接口返回结构不变，仅多匹配正文 |
| 6 | 控制台 0 error、无横向溢出 | PASS |

## 4. 变更记录

| 日期 | 变更 |
|---|---|
| 2026-11-08 | `applyPageFilters` 扩展正文匹配 + 转义通配符；公开列表标题优先排序；完成 API 与浏览器验收。 |

## 5. 观察项（P3）

1. 正文 `LIKE` 是全表扫描；知识页数量上千后建议改用 FULLTEXT（需先执行 `sql/wiki_fulltext.sql`）或引入摘要字段。
2. 关键词不拆分，多词短语按整体子串匹配；如需 AND/OR 语义需再接 `searchtext.BooleanAnd`。
