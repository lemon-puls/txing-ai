# 博客模块设计方案（Blog Module Design）

> 状态：已确认（2026-11-01）
> 分支：`feat/blog`
> 关联模块：LLM Wiki（`internal/wiki`，已合入 master，P0 完成）
> 本文档只描述设计与边界，不包含实现代码。

---

## 1. 背景与目标

在 txing-ai 中新增一个「博客」功能模块。它不是传统博客的复制品，而是一个 **AI 原生、与个人知识库联动的公开写作空间**：

1. **公开可读**：匿名读者可直接访问，支持分享。
2. **AI 是卖点**：写作侧生成摘要/标签/标题，阅读侧提供「文章 AI 阅读伴侣」。
3. **与 LLM Wiki 联动**：博客文章可作为知识源汇入现有 wiki 编译流程；wiki 页面也可反向辅助生成文章初稿；两者双向引用。
4. **简洁高级**：产品感外壳 + 编辑式阅读排版；文章级主题系统支持内置与自定义样式。
5. **Markdown 优先**：统一 Markdown 编写，后台在线编辑，支持导入导出。

### 1.1 非目标（首版）

- 不做多作者/多租户博客平台。
- 不做评论系统、多语言、邮件订阅。
- 不做向量检索/RAG 基建。
- 不做主题市场与自动 OG 生图。

---

## 2. 设计原则

| 原则 | 说明 |
|---|---|
| 复用优先 | Markdown 编辑复用 bytemd；上传复用 COS 预签名；AI 复用 `workflow.ExecuteLLM`；SSE 复用 wiki 问答模式；搜索复用 MySQL FULLTEXT。 |
| 内容与能力解耦 | 文章存储只关心 Markdown 原文；渲染、主题、AI、搜索都是其上的可替换层。 |
| 可见性单一事实源 | 公开读接口、搜索、RSS、sitemap、AI 问答共用同一套 `status + visibility` 判定。 |
| 人工把关的 AI | 所有生成内容先落草稿/编辑器，不自动发布；汇入知识库也需审核。 |
| 渐进增强 | 首版不做 SSR/预渲染，但路由与数据结构为后续 SEO 预渲染预留。 |

---

## 3. 决策台账

| # | 决策项 | 结论 |
|---|---|---|
| D1 | 作者模型 | 单作者（admin），表结构预留 `author_id` 与 `visibility` |
| D2 | 内容形态 | 长文为主 + 系列 + 标签 + `[[双链]]`，时间归档 |
| D3 | 可见性 | 公开匿名可读；单篇 private / password；SEO 不阻塞首版 |
| D4 | AI 定位 | 核心卖点：写作侧 + 阅读伴侣 + 博客/知识库联合问答（均已实现） |
| D5 | 样式系统 | 文章级主题：内置 4 套 + 掘金社区主题 31 套（`juejin-markdown-themes`）+ 自定义 CSS；代码高亮主题独立可选（highlight.js 全量样式）；每篇可设默认，读者可临时切换正文主题 |
| D6 | 写作形态 | 后台 bytemd CMS + Markdown 导入/导出 |
| D7 | 视觉基调 | 产品感外壳（Linear/Vercel 式）+ 编辑式阅读（Medium/Quartz 式） |
| D8 | 评论 | 首版不做，详情页预留插槽 |
| D9 | 组织体系 | 系列（有序）+ 标签（横向）+ 归档；不做互斥分类 |
| D10 | 搜索 | 关键词：MySQL ngram FULLTEXT；语义搜索推迟 |
| D11 | 私有文章 | 仅自己可见 + 密码访问；密码文章 unlisted |
| D12 | 度量 | 浏览量、后台面板、全文 RSS、sitemap、OG 卡片；无第三方分析/邮件 |
| D13 | 语言 | 仅中文，字段与路由预留 |
| D14 | wiki 主数据流 | 博客独立成表 → 手动汇入 wiki 编译；双向引用；双链命名空间隔离 |
| D15 | 阅读伴侣 | 当前文章全文 + 关联 wiki 摘要直接入 prompt，SSE |
| D16 | 汇入自动化 | 手动一键汇入 → 异步 ingest → 草稿审核 |
| D17 | 反向生成 | 勾选 wiki 页 → AI 生成大纲/初稿 → 编辑器人工改写 |
| D18 | 私有隔离 | 硬隔离；显式 `allow_ingest`；公开问答只取已发布+已汇入内容 |
| D19 | 路由 | `createWebHistory` + Go SPA fallback + 旧 hash 链接跳转 |
| D20 | slug | 标题拼音自动生成 + 后台可手改，冲突加序号 |
| D21 | 版本 | 仅保留上一发布版快照，可一键恢复 |
| D22 | RSS | 发布时 `goldmark` 渲染 HTML 快照，全文 feed |
| D23 | 优先级 | 内容与阅读 → AI → 搜索/SEO/度量 → wiki 联动 → 打磨 |
| D24 | 技术整包 | marked + DOMPurify + highlight.js + mermaid + KaTeX；bytemd；goldmark；FULLTEXT；gorilla/feeds；COS；ExecuteLLM + SSE |
| D25 | 入口命名 | 顶部导航「博客」，路径 `/blog` |

---

## 4. 范围

### 4.1 首版包含

1. 文章管理：创建、编辑、草稿、发布、下线、删除、上一版恢复。
2. 内容组织：系列、标签、归档。
3. 公开发布：列表、详情、系列页、标签页、归档页。
4. 主题：4 套内置主题 + 自定义 CSS；文章默认主题 + 读者切换。
5. AI 写作侧：摘要、标签、标题生成；选区润色。
6. AI 阅读伴侣：基于当前文章的流式问答。
7. 知识库联动：一键汇入、草稿审核、从 wiki 生成初稿、双向相关展示。
8. 搜索：标题/摘要/正文关键词检索。
9. 传播：全文 RSS、sitemap、OG head 注入、浏览量统计。
10. 安全：Markdown 清洗、密码访问、私有内容隔离、限流。

### 4.2 明确不做（首版）

评论、多语言、邮件订阅、向量 RAG、分享 token、主题市场、多作者、自动 OG 生图、版本对比视图、Wiki Lint、读者账号体系、站内通知、文章付费/赞赏。

---

## 5. 信息架构与路由

### 5.1 公开路径（前端）

挂在 `HeaderLayout` 下，位于现有公共路由组：

| 路径 | 页面 | 说明 |
|---|---|---|
| `/blog` | 文章列表 | 默认按发布时间倒序，支持标签/系列/年份筛选与搜索 |
| `/blog/archive` | 归档 | 按年月分组 |
| `/blog/series/:slug` | 系列页 | 有序列出系列内文章 |
| `/blog/tags/:slug` | 标签页 | 同标签文章列表 |
| `/blog/:slug` | 文章详情 | 正文 + TOC + 阅读伴侣 + 主题切换 |
| `/blog/rss` | — | 仅作页面展示/订阅入口，实际 feed 由后端输出 |

> Vue Router 4 对静态段优先级高于动态段，`/blog/archive` 不会被 `/blog/:slug` 吞掉；路由声明仍建议静态在前。

### 5.2 后台路径

挂在 `AdminLayout` 下，并在 `AdminLayout.vue` 侧边栏手动添加「博客」菜单：

| 路径 | 页面 |
|---|---|
| `/admin/blog` | 文章列表（筛选、状态、批量操作） |
| `/admin/blog/editor/:id?` | 编辑器（新建/编辑、AI 侧栏、主题选择、导入导出） |
| `/admin/blog/series` | 系列管理 |
| `/admin/blog/themes` | 自定义主题管理 |

### 5.3 路由模式迁移

- 现状：`createWebHashHistory(import.meta.env.BASE_URL)`，生产 base 为 `/dash/`，开发为 `/`。
- 目标：改为 `createWebHistory(import.meta.env.BASE_URL)`。
- Go 侧：为 `GET /dash/*` 中未命中静态文件的请求返回 `index.html`（SPA fallback）；`/api/*` 不受影响。
- 兼容：应用启动时检测 `location.hash` 以 `#/` 开头则重定向到对应 path，保留 query。
- 公开地址形如 `/dash/blog/my-post`；未来可考虑把 SPA 挂到根路径，属于独立改造，不在本模块范围。

### 5.4 导航入口

`HeaderLayout.vue` 顶部菜单新增「博客」项，位置建议在「AI 应用市场」与「关于作者」之间。

---

## 6. 数据模型

### 6.1 表清单

| 表 | 用途 |
|---|---|
| `blog_articles` | 文章主体 |
| `blog_series` | 系列 |
| `blog_tags` | 标签 |
| `blog_article_tags` | 文章-标签关联 |
| `blog_article_versions` | 上一发布版快照 |
| `blog_views` | 浏览量去重明细 |
| `blog_links` | 文章出链（wiki / post） |
| `blog_qa_logs` | AI 阅读伴侣问答留存 |
| `blog_themes` | 自定义主题 CSS |
| `wiki_sources`（扩展） | 新增博客来源类型 |

### 6.2 字段定义

**`blog_articles`**

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | bigint PK | |
| `author_id` | bigint | 预留，当前为 admin |
| `slug` | varchar(160) unique | URL 标识，拼音生成可手改 |
| `title` | varchar(200) | |
| `summary` | varchar(500) | 列表/SEO/OG 描述 |
| `cover_url` | varchar(1024) | COS 地址，可空 |
| `content_md` | longtext | Markdown 原文 |
| `content_html` | longtext | 发布时的 goldmark 渲染快照，供 RSS/摘要 |
| `status` | tinyint | 0 草稿 / 1 已发布 / 2 已归档 |
| `visibility` | tinyint | 0 公开 / 1 仅自己 / 2 密码 |
| `password_hash` | varchar(255) | bcrypt，可空 |
| `series_id` | bigint | 可空 |
| `series_order` | int | 系列内排序 |
| `theme_key` | varchar(64) | 内置主题 key 或自定义主题 id |
| `allow_ingest` | tinyint(1) | 是否允许汇入知识库 |
| `word_count` | int | 中文按字符、英文按词估算 |
| `reading_minutes` | int | 阅读时长 |
| `views` | bigint | 累计浏览量 |
| `published_at` | datetime | 首次发布时间 |
| `created_at` / `updated_at` / `deleted_at` | datetime | GORM 约定 |

**`blog_series`**：`id, slug(unique), title, description, sort_order, created_at, updated_at`

**`blog_tags`**：`id, slug(unique), name, created_at`

**`blog_article_tags`**：`article_id, tag_id`，联合主键；按 `tag_id` 建索引。

**`blog_article_versions`**：`id, article_id, title, summary, content_md, version, created_at`；按 `article_id` 建索引。每次发布前写入上一版，默认每篇保留最近 5 份。

**`blog_views`**：`id, article_id, ip_hash, viewed_date`；`unique(article_id, ip_hash, viewed_date)` 实现按天去重。

**`blog_links`**：`id, article_id, target_type('wiki'/'post'), target_slug, anchor_text`；保存文章时全量重建。

**`blog_qa_logs`**：`id, session_id, article_id, question, answer_md, ip_hash, duration_ms, status, created_at`。

**`blog_themes`**：`id, key(unique), name, css, created_by, created_at, updated_at`。内置主题不入库，由前端静态注册表提供。

### 6.3 索引与迁移

- `blog_articles`：`unique(slug)`；`index(status, visibility, published_at)`；`index(series_id)`。
- 全文索引需在 AutoMigrate 之后手动执行一次（与 wiki 相同的运维方式）：

```sql
ALTER TABLE blog_articles
  ADD FULLTEXT INDEX ft_blog_articles_title_summary_content (title, summary, content_md)
  WITH PARSER ngram;
```

- 索引不存在时搜索降级为 `LIKE`，行为与 `internal/tool/wiki/tools.go` 一致。

### 6.4 Wiki 表扩展

`wiki_sources` 增加：

- `source_type` 取值新增 `blog`；
- `source_ref_id` bigint：指向 `blog_articles.id`；
- 复用现有 `content_hash` 做去重，`cos_key` 为空。

---

## 7. API 设计

### 7.1 通用约定

- 统一前缀 `/api`；管理端必须在 `/api/admin/...` 下（超管校验依赖 URL 前缀）。
- 响应使用项目现有的 `utils.OkWithData` / `utils.ErrorWithMsg`（注意：`CLAUDE.md` 中提到的 `httpresp` 与实际代码不一致，以实现为准）。
- 所有接口补 Swagger 注释，完成后 `make gen` 并重新生成前端客户端。
- 公开接口不挂 `AuthMiddleware`；管理接口挂 `AuthMiddleware`。
- 路由命名使用 `articles` 静态段，避免 Gin 中 `/:slug` 与静态路径冲突。

### 7.2 公开 API

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/api/blog/articles` | 列表；query：`page,size,tag,series,year,keyword` |
| GET | `/api/blog/articles/:slug` | 详情；密码/私有文章按规则拒绝 |
| POST | `/api/blog/articles/:slug/access` | 密码校验，返回短期访问令牌 |
| POST | `/api/blog/articles/:slug/view` | 浏览量 +1（按 IP+天去重） |
| POST | `/api/blog/articles/:slug/qa` | AI 阅读伴侣，SSE |
| GET | `/api/blog/tags` | 标签及文章数 |
| GET | `/api/blog/series` | 系列及文章数 |
| GET | `/api/blog/archive` | 年月归档及文章数 |
| GET | `/api/blog/rss.xml` | 全文 RSS |
| GET | `/sitemap.xml` | 站点地图（仅已发布公开文章与聚合页） |

列表与详情响应只包含公开字段；私密文章正文、`password_hash`、`content_html` 不得出现在公开响应中。

### 7.3 管理 API

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/api/admin/blog/articles` | 管理列表（全部状态） |
| POST | `/api/admin/blog/articles` | 新建草稿 |
| GET | `/api/admin/blog/articles/:id` | 详情 |
| PUT | `/api/admin/blog/articles/:id` | 保存 |
| DELETE | `/api/admin/blog/articles/:id` | 软删除 |
| POST | `/api/admin/blog/articles/:id/publish` | 发布（生成快照、HTML、slug、重建链接） |
| POST | `/api/admin/blog/articles/:id/unpublish` | 下线 |
| GET | `/api/admin/blog/articles/:id/versions` | 版本列表 |
| POST | `/api/admin/blog/articles/:id/restore` | 恢复指定快照 |
| POST | `/api/admin/blog/articles/:id/ingest-wiki` | 汇入知识库 |
| POST | `/api/admin/blog/ai/summary` | 生成摘要 |
| POST | `/api/admin/blog/ai/tags` | 生成标签 |
| POST | `/api/admin/blog/ai/title` | 生成标题候选 |
| POST | `/api/admin/blog/ai/polish` | 选区润色 |
| POST | `/api/admin/blog/ai/draft-from-wiki` | 从 wiki 页生成初稿 |
| GET/POST/PUT/DELETE | `/api/admin/blog/themes` | 自定义主题管理 |
| POST | `/api/admin/blog/import` | 导入 Markdown |
| GET | `/api/admin/blog/articles/:id/export` | 导出 Markdown |
| GET | `/api/admin/blog/stats/overview` | 总览统计 |
| GET | `/api/admin/blog/stats/articles` | 文章阅读排行/趋势 |

### 7.4 SSE（阅读伴侣）

- 复用 `internal/controller/wiki/controller.go` 的 SSE 写法与 `src/api/sseRequest.js`。
- 请求体：`{ question, history: [{role, content}], session_id }`。
- 事件：`meta`（模型/会话）、`delta`（增量文本）、`done`（结束、耗时）、`error`（错误码与提示）。
- 密码/私有文章必须在请求头携带访问令牌（`X-Blog-Access`）；公开文章无需令牌。
- 历史窗口 10 条；上下文预算可配置。

### 7.5 可见性与错误码

| 场景 | 行为 |
|---|---|
| 公开文章 | 正常返回 |
| 仅自己可见 | 公开接口返回 404（不暴露存在性） |
| 密码文章 | 未携带有效令牌时返回 403 + 专用错误码，前端展示密码框 |
| 草稿/归档 | 公开接口 404；管理接口正常 |
| 搜索/RSS/sitemap | 仅收录已发布且公开的文章 |

### 7.6 限流

- 阅读伴侣：沿用 wiki 的形态，按 IP 与全站日配额双限流，配置独立在 `blog` 段。
- 密码校验：按 IP 限制尝试次数（如 10 次/小时），失败不泄露文章是否存在。
- 浏览量：按 `article_id + ip_hash + 日期` 唯一约束去重。

---

## 8. 前端设计

### 8.1 页面与布局

- 公开页面使用 `HeaderLayout`；列表页采用产品感外壳，详情页切换为编辑式排版。
- 详情页结构建议：封面（可选）→ 标题/摘要/元信息 → 正文（窄栏约 68ch）+ 右侧或顶部 TOC → 文末「相关知识页 / 相关文章」→ 阅读伴侣入口 → 评论插槽（隐藏）。
- 暗色与移动端为硬性要求。

### 8.2 组件划分

| 组件 | 位置 | 职责 |
|---|---|---|
| `MarkdownViewer` | `components/blog/` | marked + DOMPurify + hljs + mermaid + KaTeX 统一渲染 |
| `ArticleContainer` | `components/blog/` | 主题作用域容器、TOC 锚点、阅读进度 |
| `ThemeSwitcher` | `components/blog/` | 内置/自定义主题切换，读写 localStorage |
| `AiCompanion` | `components/blog/` | SSE 问答面板、引用展示、错误重试 |
| `BlogCard` / `BlogList` | `components/blog/` | 列表卡片与分组 |
| `SearchBox` | `components/blog/` | 列表页搜索与高亮 |
| `ViewCounter` | `components/blog/` | 浏览上报与展示 |
| `MarkdownInput` | `components/common/` | 从 `views/admin/about/components/editors/MarkdownInput.vue` 抽取为通用编辑器 |

### 8.3 主题系统

- 内置主题：`minimal`、`editorial`、`technical`、`warm`，以 SCSS 文件实现，选择器统一挂在 `.blog-theme-<key>` 下。
- 掘金主题：引入官方开源包 `juejin-markdown-themes`（`xitu/juejin-markdown-themes`），提供 31 套社区主题（`jj-<name>`）；主题 CSS 以 `[data-theme="jj-<name>"]` 作用域注入，语法高亮按主题映射 highlight.js 样式。
- 代码高亮主题：文章字段 `code_theme` 独立于正文主题，从 highlight.js 全量样式中选择（Vite glob 懒加载，按需注入）；空值表示跟随正文主题。编辑器预览通过 highlight.js 补充 `.hljs` token，保证预览与文章页一致。
- 容器：`<article class="blog-article md-body" :data-theme="themeKey">`。
- 主题变量：通过主题作用域内的 CSS 变量控制字体、行高、代码块、引用、表格、间距；不得依赖页面级变量。
- 自定义主题：
  - 仅 admin 可写；
  - 存储原始 CSS，渲染时用 CSS `@scope (.blog-article[data-theme="<key>"]) { ... }` 限定作用域（不支持的浏览器安全忽略）；
  - 服务端拒绝 `@import` 与 `javascript:`；
  - 保存时做基础校验，失败拒绝。
- 读者切换：key 为 `blog_theme:<slug>`，仅存 localStorage；未切换时使用文章 `theme_key`。

### 8.4 Markdown 渲染约束

- **编辑器图片**：使用 bytemd 原生 `uploadImages`，工具栏选择文件、粘贴、拖拽图片都走同一条 COS 预签名上传链路；单图上限 10MB，上传成功后自动插入 Markdown。

- 新组件使用独立类名 `md-body`，**禁止复用 `.markdown-body`**，避免与聊天页全局引入的 `github-markdown-css` 互相污染。
- 代码高亮复用 `highlight.js`；mermaid 与 KaTeX 按需动态加载，避免首屏体积膨胀。
- 渲染结果必须经 DOMPurify 清洗；不允许原始 HTML 直出。

### 8.5 状态与缓存

- 列表/详情数据不引入新的全局 store，页面级组合式函数即可。
- 编辑器每 30 秒本地草稿自动保存（localStorage），服务端保存由用户触发。
- 文章详情可按 slug 做前端短时缓存，避免返回列表时重复请求。

---

## 9. AI 能力

### 9.1 写作侧（admin）

- 能力：生成摘要、标签、标题候选；**编辑器内选区改写**（选中文本 + 修改要求 → 预览原文/改写结果 → 接受并替换或拒绝）。
- 输入：标题 + 正文（可截断）；普通生成直接回填表单，改写结果需用户确认后才替换选区。
- 交互：bytemd 自定义 action 读取 CodeMirror 选区，宿主页面弹窗调用 `/api/admin/blog/ai/rewrite`。
- 模型：复用 `resolver.NewChannelModelResolver` + `workflow.ExecuteLLM`；模型可配置。
- 不做自动保存、不自动发布。

### 9.2 阅读伴侣（首版核心）

上下文组装：

1. 当前文章全文（超长按配置截断，默认 30k rune）；
2. 文章显式链接的 wiki 页摘要（最多 5 条）；
3. 当前系列内相邻文章标题与摘要（可选）；
4. 最近 10 轮对话。

系统提示约束：

- 只基于提供的上下文回答，不编造；
- 回答尽量引用所在小节标题；
- 上下文没有答案时明确说「本文未涉及」；
- 与文章无关的请求礼貌拒绝并引导回文章内容；
- 输出 Markdown，简洁，不输出与问题无关的客套话。

工程约束：

- SSE 流式；失败返回 `error` 事件并提供重试；
- 记录 `blog_qa_logs`（问题、回答、IP hash、耗时、状态）；
- 限流同 7.6；
- 私有/密码文章先通过访问校验才允许调用。

### 9.3 从 wiki 生成初稿（admin）

- 后台勾选若干已发布 wiki 页 → 一次 LLM 调用生成「大纲 + 初稿」Markdown → 写入编辑器草稿。
- 产出必须人改；不自动发布，不自动汇回 wiki。
- 提示词要求注明素材来源页，便于作者核对。

### 9.4 全站问答（已实现）

- `POST /api/blog/ask`：博客 + 个人知识库联合问答，SSE 流式，匿名限流并记录问答日志。
- agentic 工具：新增 `blog_search_articles` / `blog_read_article`，与 wiki 的 `wiki_search_pages` / `wiki_read_page` 组合；博客检索优先 FULLTEXT，索引缺失时降级 LIKE，仅覆盖已发布公开内容。
- 引用语法：文章用 `[[post:slug|标题]]`，知识页用 `[[wiki:slug|标题]]`。
- 前端入口：博客列表页右下角「问博客」面板；文章页仍使用单文阅读伴侣。
- 语义检索（向量库）仍不在当前范围。

---

## 10. Wiki 联动

### 10.1 博客 → wiki（汇入）

1. 管理端在已发布文章上点击「汇入知识库」。
2. 创建 `wiki_sources`：`source_type='blog'`、`source_ref_id=article_id`、`content_hash=正文哈希`。
3. 复用现有异步 ingest：分片 → compiler 产出草稿页 → 进入草稿审核。
4. 每次汇入前比对 `content_hash`，未变化则提示无需重复汇入。
5. 配置项 `blog.auto_ingest` 预留，默认关闭。

### 10.2 wiki → 博客（反向）

- 从 wiki 页生成初稿，见 9.3。
- 生成结果不写回 wiki。

### 10.3 双向引用

- 文章正文支持 `[[wiki:slug|文字]]` 与 `[[post:slug|文字]]`；裸 `[[slug]]` 仍解析为 wiki，保持向后兼容。
- 保存文章时解析并重建 `blog_links`。
- 文章详情页展示「相关知识页」；wiki 后台页面展示「相关文章」（按 `blog_links` 反查）。
- 目标不存在时渲染为普通文字并加弱提示，不报错。

### 10.4 公开知识库浏览

- 新增公开只读接口：
  - `GET /api/wiki/pages`：分页列出已发布知识页（不含正文）；
  - `GET /api/wiki/pages/:slug`：读取已发布知识页详情；
  - `GET /api/blog/by-wiki/:slug`：某知识页关联的公开博客文章。
- 未发布（draft）页面不会出现在任何公开接口中。
- 前端新增 `/wiki` 列表页与 `/wiki/:slug` 详情页；正文中的 `[[slug]]` 与 `[[wiki:slug]]` 现在渲染为可点击链接（兼容编译器转义过的 `\|`）。
- 博客详情页的「相关知识页」、知识页的「相关博客文章」均互相可跳转。

### 10.5 多知识库隔离

- 新增 `wiki_kbs`：`key / name / visibility(private|public) / scenario(personal|blog|custom)`。
- `wiki_sources / wiki_pages / wiki_links / wiki_kv / wiki_qa_logs` 全部增加 `kb_id`；页面 slug、KV key 的唯一位于知识库内。
- 启动时自动确保两个库存在：
  - `personal`（private）：历史数据全部迁入，保持原有私有状态；
  - `blog`（public）：博客场景专用，初始为空。
- 配置：
  - `wiki.default_kb_key`：关于我页 AI 问答使用的知识库（默认 `personal`）；
  - `wiki.public_kb_key`：前台 `/wiki` 浏览使用的知识库（默认 `blog`，且必须 visibility=public）；
  - `blog.wiki_kb_key`：博客汇入、双链、AI 问答绑定的知识库（默认 `blog`）。
- 隔离点：Ingest、草稿/已发布页、双链重建、index 缓存、问答工具检索、Q&A 日志、图谱、导出全部按 `kb_id` 过滤。
- 后台知识库管理支持切换与新建；新建一个场景只需创建 KB 并修改对应配置，无需改数据结构。

### 10.6 隔离规则（硬性）

- `visibility != public` 的文章永不汇入、永不被公开问答引用。
- 只有 `status=published && visibility=public && allow_ingest=1` 才允许进入 ingest 流程。
- 阅读伴侣的 wiki 摘要来源只取已发布 wiki 页。

---

## 11. 搜索 / RSS / SEO

### 11.1 搜索

- 服务端：优先 `MATCH ... AGAINST`，索引缺失降级 `LIKE`。
- 范围：标题、摘要、正文；仅公开已发布文章。
- 返回片段与命中位置，前端高亮。
- 语义搜索不在首版。

### 11.2 RSS

- `GET /api/blog/rss.xml`，输出全文（来自 `content_html`）。
- 仅公开已发布文章；密码/私有文章不出现。
- 使用 `gorilla/feeds` 生成；站点域名与 feed 元信息从配置读取。

### 11.3 Sitemap 与 OG

- `GET /sitemap.xml`：公开文章、系列页、标签页；不含私有/密码文章。
- OG 注入：Go 对 `GET /dash/blog/:slug` 返回 `index.html` 时注入 `<title>`、`description`、`og:*`、`canonical`。仅注入 head，不做整页 SSR。
- 首版不生成 OG 图片；`og:image` 使用封面，缺失时用站点默认图。
- 预渲染/SSR 不在首版，但路由与数据已满足后续接入条件。

---

## 12. 安全设计

| 面 | 措施 |
|---|---|
| XSS | Markdown 渲染统一 DOMPurify；禁止原始 HTML 直出 |
| 自定义 CSS | 仅 admin；PostCSS 作用域前缀；禁 `@import`/外部 `url()` |
| 密码访问 | 复用 `utils.EncryptPasswd`（sha512 + 盐）；访问令牌为随机串，存 Redis（默认 30 分钟，可配置），绑定文章 id |
| 私有内容 | 统一可见性判定；公开接口不暴露存在性；搜索/RSS/sitemap/QA 同步过滤 |
| 限流 | QA 按 IP + 全站额度；密码尝试按 IP 限制；依赖现有 Redis |
| 浏览防刷 | IP hash + 日粒度去重；IP 不明时不计数 |
| 上传 | 复用 COS 预签名；限制类型与大小；正文图片走 CDN |
| 日志 | QA 日志只存 IP hash，不存原始 IP |
| 管理端 | 全部路径位于 `/api/admin/blog/...`，由现有中间件强制超管 |

---

## 13. 配置项（`runtime/config.yaml`）

```yaml
blog:
  enabled: true
  wiki_kb_key: "blog"           # 博客场景绑定的知识库
  qa_model: ""                  # 留空走默认渠道解析
  qa_max_context_runes: 30000
  qa_history_limit: 10
  rate_limit_per_ip_per_hour: 10
  daily_quota: 200
  access_token_ttl_minutes: 30
  auto_ingest: false
  site_url: "https://example.com"   # RSS/sitemap/OG 使用
  default_cover: ""

wiki:
  default_kb_key: "personal"    # 关于我页问答使用
  public_kb_key: "blog"         # 前台 /wiki 浏览使用（必须 public）
```

> 当前 `runtime/config.yaml` 缺少 wiki 段导致公开问答默认关闭；博客配置段需在部署时显式开启。

---

## 14. 里程碑与验收标准

### M0 地基

- 历史路由迁移：`createWebHistory` + Go SPA fallback + 旧 hash 跳转。
- 领域模型、DTO/VO、公开与管理路由骨架、`blog` 配置段。
- 验收：旧 hash 链接可跳转；任意前端路由刷新不 404；`/api/admin/blog/*` 返回 401/403 符合预期。

### M1 内容与阅读

- 文章 CRUD、编辑器、发布/下线、快照恢复、导入导出。
- 列表/详情/归档/系列/标签页；4 套内置主题。
- 验收：从零发布一篇文章并在匿名窗口读到；主题切换生效；暗色与移动端无破版；草稿不出现在公开面。

### M2 AI

- 写作侧四项生成；阅读伴侣 SSE 全链路。
- 验收：阅读伴侣流式输出、回答有边界且引用小节；限流生效；私有文章未授权不可问答。

### M3 搜索与传播

- FULLTEXT 搜索、浏览量、统计面板、RSS、sitemap、OG 注入。
- 验收：搜索命中并高亮；feed 可被阅读器订阅；分享卡片标题/描述/封面正确；私有文章不可检索。

### M4 Wiki 联动

- 一键汇入、草稿审核、从 wiki 生成初稿、双向相关展示。
- 验收：公开文章汇入后能在 wiki 草稿审核中看到；未授权文章无法汇入；双链渲染正确，悬空链接不报错。

### M5 打磨

- 移动端、暗色、空态/错误态、加载性能、验收清单回归。
- 验收：Lighthouse 基础项无明显劣化；长文滚动与 TOC 正常；AI 面板在弱网下可重试。

---

## 15. 实施注意事项（现有代码约定与踩坑）

1. **后端分层**：`domain → dto/vo → controller/blog/{controller.go,route.go} → internal/route/route.go` 注册；复杂写逻辑放 `internal/service/blog`，参考 wiki。
2. **响应函数**：以现有 `utils.OkWithData` / `utils.ErrorWithMsg` 为准。
3. **SSE**：复制 `internal/controller/wiki/controller.go` 的帧格式与心跳处理。
4. **上传**：前端复用 `src/utils/ossUpload.js` 的 `uploadFileToOSS` 与 `apiCosPresignedUrlPost`；正文图片直接插入 Markdown。
5. **前端 API**：优先走 `make gen` + `pnpm generate-api`；如需手写，参考 `src/api/wiki.js` 的 `call()` 模式。
6. **主题变量**：`--bg-primary`、`--text-primary` 等是页面级变量，未调用 `initTheme` 的页面会失效；全局组件必须用 Element Plus 变量兜底。
7. **透明色**：不要使用 `--el-color-primary-rgb`（当前为坏值），用 `color-mix()`。
8. **暗色选择器**：scoped 样式中使用 `:global(.dark)` 会坍缩成全局规则，必须写 `html.dark &`。
9. **Markdown 类名**：新组件统一 `md-body`，禁止 `.markdown-body`，避免 `github-markdown-css` 污染。
10. **bytemd**：`viewerEffect` 不能是 async（Promise 泄漏会导致全局冻结）；全屏 Teleport 需处理 Element Plus focus-trap；locale 需给全键。
11. **搜索索引**：FULLTEXT 需迁移后手动执行，代码中必须保留 LIKE 降级路径。
12. **静态托管**：生产 SPA 在 `/dash/`，新增 Go 路由时注意不要与静态文件路由冲突。
13. **提交规范**：每个里程碑完成后按项目习惯提交，消息使用 `feat:` / `docs:` / `style:` 前缀。

---

## 16. 开放设计项（进入视觉设计阶段再定）

1. 首页编排：精选置顶 / 最新文章 / 系列入口的优先级与布局。
2. 阅读伴侣入口形态：悬浮球、文末卡片或侧栏，以及移动端呈现。
3. 主题切换控件位置与交互。
4. 空态、加载态、错误态的视觉语言。
5. 打印样式与「复制为 Markdown」等附加操作。
6. 文章详情页封面图比例与缺省封面策略。

---

## 17. 风险与缓解

| 风险 | 影响 | 缓解 |
|---|---|---|
| history 路由迁移引入回归 | 全站页面刷新 404、旧链接失效 | Go fallback + hash 跳转 + 全路由回归清单 |
| 主题 CSS 注入 | 样式破坏或信息泄露 | 仅 admin、作用域前缀、禁用外链、语法校验 |
| AI 幻觉 | 阅读伴侣答错或越界 | 严格系统提示、仅提供文章上下文、标注「未涉及」、日志可回溯 |
| wiki ingest 成本与噪音 | LLM 开销、草稿堆积 | 手动触发、content_hash 去重、审核后才发布 |
| FULLTEXT 未建索引 | 搜索退化 | LIKE 降级 + 启动日志提示 + 部署文档注明 |
| OG 注入与 SPA 渲染不一致 | 分享卡片信息异常 | 以数据库字段为准注入 head，不依赖客户端渲染 |
| 长文渲染性能 | 滚动卡顿 | mermaid/KaTeX 按需加载、图片懒加载、TOC 使用 IntersectionObserver |

---

## 18. 变更记录

| 日期 | 变更 |
|---|---|
| 2026-11-01 | 初版：完成决策确认并形成方案 |
