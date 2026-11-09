# Spec：AI 问答站内检索（工具召回一致性）

> 状态：`done`（2026-11-08，集成测试 + API + 浏览器验收 PASS；报告 `.claude/team/reports/blog-ai-search-qa.md`）
> 日期：2026-11-08
> 来源：`.claude/team/specs/blog-search-relevance.md` §5 观察项 1（AI 检索工具仍为旧写法）

---

## 1. 范围

1. **博客检索工具**（`internal/tool/blog/tools.go`）仍是 `NATURAL LANGUAGE MODE`：短英文词走「或」语义，`SSE` 会带出无关文章；且只按发布时间排序。
2. **知识库检索工具**（`internal/tool/wiki/tools.go`）**只对 `MATCH` 排序、没有 WHERE 过滤**：等价于返回库内任意 8 页，关键词无关时也报「命中 8 条」。
3. **模型给出的查询常是多词长句**（如「RAG 检索增强生成」），若直接套用 AND 短语会零命中——`/api/blog/ask` 实测被判定「站内未覆盖 RAG」。

非目标：公开列表搜索行为（上一轮已完成）、AI 回答质量评估、知识库索引迁移执行。

## 2. 方案

### 2.1 共享关键词工具

新增 `internal/utils/searchtext`：`Terms`（拆词去重）、`Indexable`（全部词 ≥2 字符）、`BooleanAnd`（`+"词"`）、`BooleanOr`（`"词"`）、`ContainsAnyFold`、`LikePatterns` / `EscapeLike`。
公开列表搜索（`service/blog`）改为复用同一包，行为保持不变（复测 SSE/RAG/检索/多词/空结果一致）。

### 2.2 三档召回（两个工具统一）

1. **AND 短语**：所有词都要命中，最精确；
2. **OR 短语**：任一短语命中——承接模型的多词长查询；
3. **LIKE 子串**：ngram 停用词（`RAG → ra/ag` 含 `a`）或含单字关键词时兜底；按「任一词命中任一列」构造 OR 条件。

召回上限 40 条，再在 Go 侧排序：命中标题 > 摘要 > 正文，同级按发布时间倒序（知识页按原顺序稳定排序），最后截断到工具输出上限（8）。

### 2.3 知识库检索补上过滤

原先只有 `ORDER BY MATCH(...)`，没有任何 `WHERE`；现在与博客一致地按关键词过滤，索引缺失（本机 `sql/wiki_fulltext.sql` 未执行）时自动落到 LIKE。

## 3. 验收标准与结果

| # | 标准 | 结果 |
|---|---|---|
| 1 | 博客工具：`SSE` 只出 1 篇、`RAG` 1 篇（LIKE 兜底）、`检索` 标题命中在前 | PASS（集成测试 `TestSearchArticlesIntegration`） |
| 2 | 知识库工具：`RAG` 不返回 Docker 页面；`Docker` 首条含关键词 | PASS（集成测试 `TestSearchPagesIntegration`） |
| 3 | 全局问答 `/api/blog/ask`：问 RAG 能给出正确文章 | PASS：回答引用 `[[post:rag-retrieval-quality|RAG 的检索质量：从分块到重排]]` |
| 4 | 全局问答问 SSE 不夹带无关文章 | PASS：仅列出 SSE 一篇 |
| 5 | 浏览器：「问博客」面板提问并渲染回答 | PASS：回答正文正确、无 `panel-error`、控制台无异常 |
| 6 | 公开列表搜索不回归 | PASS：SSE 1 / RAG 1 / 检索 3 / 多词 1 / 空结果 0 |

## 4. 变更记录

| 日期 | 变更 |
|---|---|
| 2026-11-08 | 新增 `searchtext` 共享包；博客工具三档召回 + Go 排序；知识库工具补齐 WHERE 过滤；公开列表搜索改为复用共享包；补两个集成测试（默认跳过，`BLOG_DB_DSN` 开启）。 |

## 5. 观察项（P3）

1. `wiki_fulltext.sql` 已于 2026-11-09 在本地库执行（InnoDB、161 行、1.4s），索引 `ft_wiki_pages_title_content (title, content)` 生效，日志不再出现 `Can't find FULLTEXT index`；其他环境仍需各自执行一次。
2. 集成测试依赖真实 MySQL，CI 需要提供 `BLOG_DB_DSN` 才会运行，默认 skip。
3. 多词查询现在按「任一命中」放宽，极端情况下可能召回只命中共用词的文章，由模型的读取工具做二次核实。
