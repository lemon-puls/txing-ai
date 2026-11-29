# Spec：搜索可信度（MySQL 布尔短语召回 + 相关度排序 + 命中片段）

> 状态：`done`（2026-11-08，浏览器验收 PASS；报告 `.claude/team/reports/blog-search-relevance-qa.md`）
> 日期：2026-11-08
> 来源：`.claude/team/reports/blog-ux-audit-2026-11-08.md` P2-2
> 决策：老板 2026-11-08 选定「全文 + 相关度排序 + 命中片段」，要求先说明技术底座（MySQL ngram FULLTEXT）

---

## 0. 技术底座（现状）

- 引擎：**MySQL InnoDB FULLTEXT**，无外部搜索引擎。
- 索引：`sql/blog_fulltext.sql` 手动迁移
  `ADD FULLTEXT INDEX ft_blog_articles_title_summary_content (title, summary, content_md) WITH PARSER ngram`。
- 解析器：ngram，`ngram_token_size` 默认 2，把文本切成 2 字符的二元组（中文无空格也能检索）。
- 查询（改造前）：`MATCH(...) AGAINST('SSE' IN NATURAL LANGUAGE MODE)` —— 多 token 之间是**或**关系，`SSE` 被切成 `SS`+`SE`，正文含 `ss`/`se`（process、usage）即被召回。
- 排序（改造前）：固定 `published_at DESC, id DESC`，MySQL 算出的相关度分数**未使用**。

## 1. 范围

1. 短英文词误召回：`keyword=SSE` 返回 3 篇，其中 2 篇正文不含 SSE。
2. 结果不可解释：命中正文时结果卡只显示摘要，读者看不出为什么命中。
3. 排序不代表相关度：命中标题的文章可能排在命中正文的文章之后。

非目标：只搜标题+摘要的模式、向量语义检索、AI 问答内部检索工具（`internal/tool/blog/tools.go`，见 backlog 跟进）、分词器参数调整。

## 2. 方案

### 2.1 召回：BOOLEAN MODE 短语

- 按空白拆词、去重；每个词生成必需短语 `+"词"`（引号剔除，避免破坏语法），多词为 AND 语义。
- ngram 下短语要求二元组相邻，等价整词匹配，`SSE` 不再命中 `process`。
- 所有词 ≥2 字符才走 FULLTEXT；含单字关键词时直接 LIKE（ngram 无 token）。

### 2.2 零结果回退（实现中发现的 MySQL 特性）

- ngram 解析器会**排除包含停用词的二元组**（默认停用词含 `a` 等），因此 `RAG → ra/ag`、`AI → ai`、`API → ap/pi` 等短术语在索引里不存在，FULLTEXT 恒为 0。
- 处理：FULLTEXT 召回为 0 且关键词非空时，自动退回 LIKE 子串匹配（复用索引缺失时的降级链路），保证技术术语可搜到。

### 2.3 排序

`字段优先级（标题 3 > 摘要 2 > 正文 1）→ MATCH 相关度 DESC → 发布时间 DESC → id DESC`。
字段优先级用 `CASE WHEN title LIKE ? THEN 3 WHEN summary LIKE ? THEN 2 ELSE 1 END`（LIKE 只参与排序，不参与召回）；系列页保持作者顺序不变。

### 2.4 命中片段

- `content_md` 本就在列表查询中取出；命中正文时在 Go 侧截取首个命中位置前后各 40 字符，剥掉图片/链接/标题/引用/加粗/行内码标记并压缩空白，返回 `matchSnippet`（带 `…`）与 `matchField`（`title|summary|content`），VO 字段 `omitempty`，老前端无感。
- 前端 `ArticleListRow`：标题命中高亮；正文命中时用片段替换摘要行，前置「正文命中」小徽标；`<mark>` 改为主色淡底（亮 20%/暗 36%），支持多关键词高亮。

## 3. 验收标准与结果

| # | 标准 | 结果 |
|---|---|---|
| 1 | `SSE` 只返回 SSE 文章，`Docker`/`RAG` 各 1 篇 | PASS：SSE 1（原 3）、Docker 1、RAG 1（零结果 LIKE 回退） |
| 2 | 中文检索按相关度：标题命中在前、正文命中在后并带片段 | PASS：`检索` 3 篇 = 标题 2 + 正文 1（片段含「检索路径」） |
| 3 | 多词 AND、单字、空结果 | PASS：`SSE 流式` 1 篇；`C` 6 篇（LIKE，主标题/摘要/正文）；`qqqqqq` 0 篇并显示「没有找到包含「qqqqqq」的文章」 |
| 4 | 前端高亮与片片段、亮暗、390/1440 | PASS：标题/摘要/片段均高亮；暗色可辨；390 无横向滚动；chip 正常 |
| 5 | 性能不退化 | PASS：关键词查询 8–10ms（基线 8–9ms），无新增查询、无新增首屏请求 |
| 6 | 构建 | PASS：`go build ./...`、`pnpm build`（36.87s） |

## 4. 变更记录

| 日期 | 变更 |
|---|---|
| 2026-11-08 | 老板确认方案（先说清 MySQL ngram 底座）；实现 `search.go`（拆词/布尔短语/片段/高亮工具）+ `service.go` 召回与排序 + VO 两个字段 + `ArticleListRow` 片段与高亮。 |
| 2026-11-08 | 自测发现 ngram 停用词导致 `RAG/AI/API` FULLTEXT 恒 0，追加「零结果回退 LIKE」；复测通过并完成浏览器验收。 |

## 5. 观察项（P3）

1. `internal/tool/blog/tools.go` 的 AI 站内检索当时仍用 NATURAL LANGUAGE 且无相关度排序；已在 `blog-ai-search` 批次修复（共享 `searchtext` + 三档召回 + 命中字段排序）。
2. 零结果回退会对 `content_md` 做一次全表 LIKE 扫描；当前 13 篇文章无感（≈9ms），文章量上千后建议加短词专用索引或改为标题/摘要 LIKE + 正文 FULLTEXT。
3. 片段只取首个命中位置；多关键词时取最靠前的一个，不做多段拼接。
