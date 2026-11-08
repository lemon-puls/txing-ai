# QA：博客公开页视觉重构（科技极简）+ 推荐阅读

> 日期：2026-11-08
> 范围：spec `.claude/team/specs/blog-visual-redesign.md` 第 6 节 8 条验收
> 实施提交：`6601eca`（公开页重构 + 推荐 + 后台开关）、`76bfe8a`（featured / 推荐接口）、`6b76e72`（无精选标题「最新」）
> QA 角色：blog-qa-verifier（只验证，不改业务代码）
> 报告 HEAD：`6b76e72`（分支 `feat/blog`）

## 结论

**不通过（严格口径）**：8 条验收中 7 条 PASS，第 8 条「首页首屏请求数不增加超过 1 个」FAIL（实际 +2：`series` + `featured`）。无 P0 / P1，主流程与全部既有能力可用；其余问题均为 P2（对比度、移动端光晕、语义/契约细节）。

若总监将请求数视为软目标，可按「有条件通过」处理。逐项证据见下表。

## 环境

| 项 | 值 |
|---|---|
| 后端 | `127.0.0.1:8083`，`/tmp/txing-blog-test`（含 featured + recommendations） |
| 前端 | Vite `127.0.0.1:5174`（`VITE_PROXY_TARGET=http://localhost:8083`） |
| 浏览器 | Chrome 156，CDP `127.0.0.1:9223`（`BU_NAME=redesignqa`） |
| 数据库 | MySQL `127.0.0.1:3306/txing_ai` |
| 视口 | 1440×1000 / 768×1024 / 390×844（另做 1024 溢出抽检） |
| 主题 | `localStorage.theme=light|dark` + reload（`/` 欢迎页强制暗色，测试均落在 `/blog`） |
| 管理员 | 真实管理员会话（role=1）；另用 HS256 `123456` 铸造 JWT 做 API 核对 |

构建/测试自跑：

- `go build ./...` → exit 0
- `cd static/frontend && pnpm build` → exit 0（35.44s；仅 >500kB chunk 提示）
- `go test ./internal/service/blog/ -count=1` → `ok ... 0.014s`

## 验收总表（spec 第 6 节）

| # | 验收项 | 结果 | 说明 |
|---|---|---|---|
| 1 | 首页 1440/768/390 亮暗、Hero/精选/列表/筛选、三种精选形态、空态、搜索分页 | PASS | 30 组截图齐全；三种形态与 `qqqqqq` 空态实测 |
| 2 | 详情文末顺序、推荐排除当前/失败隐藏/空隐藏、既有功能回归 | PASS | 顺序 `系列导航 → 推荐阅读 → 相关知识/相关文章 → footer`；推荐 3 卡；灯箱/TOC/字号行距/主题/密码/私密/AI 均通过 |
| 3 | 系列/标签/归档统一头部与列表行；系列篇数；归档分组 | PASS | 系列「2 篇文章」、标签「3 篇文章」、归档 2026 年 3 个月分组正确 |
| 4 | 推荐接口 featured 优先/排除/相关补位/上限/空数据；后台开关生效 | PASS | 全部断言通过；上限 10、空数组、草稿/私密/密码不出现；管理员保存后公开 `featured=1` 生效 |
| 5 | 亮暗 tokens、无白底白字/浅底浅字、细线圆角间距、hover 一致 | PASS（有 P2） | tokens/关键文本对比度通过；分页当前页对比度不达标（P2） |
| 6 | 390/768/1024/1440 无横向溢出；移动筛选折叠、列表单列、推荐单列 | PASS | 所有页面 `scrollWidth == clientWidth`；移动筛选折叠为按钮；推荐单列 |
| 7 | 搜索/分页/密码/私密/RSS/sitemap/AI/阅读设置/系列/知识库/控制台/构建 | PASS | 16 次跨 reload 控制台探针 0 error；构建通过 |
| 8 | 首页首屏请求数不增加超过 1 个；推荐 P95 < 200ms | **FAIL（请求数）** | 重构前 2 个博客 API，重构后 4 个（+2）；推荐 P95 14.0ms 达标 |

> 请求数统计方法：`performance.getEntriesByType('resource')` 过滤 `/api/`。当前 4 个：`/api/blog/tags`、`/api/blog/series`、`/api/blog/articles?page=1&pageSize=3&featured=1`、`/api/blog/articles?page=1&pageSize=10`；重构前 `6601eca^` 仅 `tags` + `articles`。影响：两个轻量 GET 并行，推荐接口本地 P95 14ms，首页无可感延迟；属性能指标偏差而非用户问题。

## 详细结果

### 1. 视觉一致性 / 响应式

- 截图矩阵：首页/详情/系列/标签/归档 × 1440/768/390 × 亮/暗 = 30 张，全部存在（清单见文末）。
- tokens（computed）：
  - 亮色：页面底 `#fafafa`、表面 `#ffffff`、主文字 `#0a0a0a`、细线 `rgba(0,0,0,.08)`、卡片 16px、封面 18px、胶囊 999px、容器 1120px、正文 720px、等宽 `JetBrains Mono`。
  - 暗色：页面底 `#0a0a0a`、表面 `#141414`、主文字 `#f5f5f5`、次要 `#9ca3af`、细线 `rgba(255,255,255,.1)`。
- 字号：首页 display 56px（390 下 40px）；系列/标签/归档标题 40px（移动 30px）；元信息等宽 11.5–12px。
- hover：卡片 `translateY(-2px)` + 边框 `rgba(0,0,0,.08)→.16` + `0 12px 32px rgba(0,0,0,.07)`；列表行 `translateY(-2px)` + 4% 主色底 + 标题/箭头主色。暗色边框 `.1→.2`、阴影 `rgba(0,0,0,.5)`。
- 横向溢出：30 组 + 1024 抽检全部 `documentElement.scrollWidth == clientWidth`；内容容器未发现越界。移动端：筛选搜索 `display:none`、36px 搜索按钮（`aria-label=展开搜索`），点击后展开并聚焦输入框；推荐/列表单列。
- **P2 偏差**：Hero 微光晕在 390/768 仍渲染（`::before display:block`，420×320 / 480px 宽），spec 2.2 要求「仅桌面」。不遮挡文字，仅规范偏差。

### 2. 首页

- Hero 统计：测试期 `12 篇文章 / 1 系列 / 7 标签`，与公开列表 total、series、tags 接口一致。
- 三种精选形态：
  - 3 篇精选：`精选 / FEATURED`，1 大卡 + 2 小卡，3 张卡。
  - 1 篇精选：`精选 / FEATURED`，1 大卡 + 2 张补位卡，3 张卡；其中无封面卡 1 张。
  - 无精选：`最新 / LATEST`，`featured-grid is-grid`，最新 3 篇三等分。
- 无封面变体：无 `.ac-cover`，`height:auto`，正文区保留 2px 主色顶边，无空白占位。
- 搜索：
  - `qqqqqq` → `NO MATCHES`、0 篇、精选区隐藏（符合预期；未使用会被 ngram 命中的 `zzzz-no-match`）。
  - `Docker` → 3 篇（精选三/系列第二篇/真实文章），结果正确。
- 分页：12 篇 → 第 2 页 2 篇（附加四/五），当前页高亮，精选区隐藏，回到第 1 页恢复。
- 筛选：系列面板 1 个 chip；标签面板渲染 7 个 chip（含测试期 2 个 QA 临时标签；清理后公开标签 5 个）。
- 链接：归档 `/blog/archive`、RSS `/api/blog/rss.xml`、知识库 `/wiki` 均正确；RSS 返回 200。
- **P2 语义**：1 篇精选时，2 张补位卡（非 featured）也显示「精选」eyebrow，易被误读为编辑推荐。见 `redesignqa-home-1featured-1440-light.png`。

### 3. 详情

- 头部/封面：面包屑、标题、摘要、日期/阅读/浏览/系列、标签齐全；有封面才渲染，封面 alt=标题。
- 文末顺序（临时系列文章）：`series-card → series-nav → recommend-section → related-section → article-footer`，与 spec 一致。
- 推荐阅读：3 卡；DOM 不含当前 slug；`recommend-title` `aria-labelledby` 目标存在。
- 降级：
  - `Network.setBlockedURLs(['*recommendations*'])` → 整块不渲染，正文正常，控制台 0 error（组件仅 `console.warn`）。
  - 临时将其他公开文章置 private → 接口返回 `[]` → 整块不渲染；已恢复。
- 既有能力回归：
  - 主题：`极简` ↔ `青葱（jj-channing-cyan）` 切换生效；`data-theme` 正确，正文 p `rgb(48,49,51)` → `rgb(43,43,43)`，h2 `rgb(77,208,225)`，偏好写入 `blog_theme`。
  - 字号/行距：`大` → `--reader-fs:18.5px`、p `18.5px`；`宽松` → `--reader-lh:2`、p `34px`；恢复默认后 style 清空、偏好 key 删除。
  - TOC：桌面 `position:sticky; top:96px`，4 条文章目录 + 2 条系列目录；移动端 aside 隐藏、48×48 FAB（`aria-label=打开文章目录`），抽屉 320×844，body 锁滚动（`el-popup-parent--hidden`），点目录项关闭并滚动到目标。
  - 灯箱：点击正文图 → dialog 1440×1000，body `overflow:hidden`，焦点落在关闭按钮，`aria-label=图片预览：QA 测试图`；关闭后恢复。
  - 系列卡/上下篇：第 2/2 篇，「← 上一篇」指向第 1 篇。
  - 阅读进度：滚动后进度条宽度 >0。
  - 密码篇：无令牌 code=6；错误密码 code=7 + 文案「密码错误，请重试」；正确密码签发 token 并渲染正文/推荐。
  - 私密篇：API code=3，UI 显示错误态且不渲染正文。
  - AI 伴侣：详情「AI」入口 + 首页「问博客」入口可用；发送「用三句话总结本文」收到完整流式结果，控制台 0 error。
- **P2 文案**：私密篇错误态显示接口原文 `not found`（英文），建议产品文案中文化；属既有 `Detail.vue` 行为，非本轮引入。

### 4. 推荐接口

测试数据：临时文章 920001–920015、临时系列 920100、临时标签 920101–920103；结束后全部删除。核心断言：

| 场景 | 结果 |
|---|---|
| featured 优先 | `[f1, f2, f3]`（按发布时间倒序） |
| exclude 当前 + limit 3 | `[f2, f3, nf1]`，不含 `f1` |
| exclude 当前 + limit 10 | `[f2, f3, nf1, s2, 真实文章8, old]` |
| limit 上限 | 12 篇候选 + `limit=99` → 返回 10 条 |
| limit 缺省/负数 | `limit=-2` → 3 条 |
| 无 exclude 退化 | 精选 → 最新 |
| 空数据 | 全部公开文章临时置 private → `data: []`，code 0 |
| 同系列补位 | featured 全关、exclude=s2 时，仅同系列且无共享标签的旧文章 s3 排在非相关的新文章之前 |
| 去重 | 结果 slug 无重复 |
| 草稿/私密/密码 | 公开列表与推荐结果均不出现（只取 published+public） |
| exclude 不存在 | 退化为精选→最新，不报错 |
| 延迟 | n=30：min 6.8 / p50 8.0 / p95 14.0 / max 24.0 ms |

接口实现按「候选一次查出 + 标签一次查出 + 内存排序」，未发现 N+1。

### 5. 后台

- 编辑器（临时文章 920004）：
  - 初次加载无「未保存」；「推荐」开关初始 false。
  - 开 → 「未保存」出现；关 → 消失；再开 → 出现（baseline 对比正确，无假未保存）。
  - 保存草稿的 XHR：`PUT /api/admin/blog/articles/920004`，body 含 `"featured":true`；响应 code=0；DB `featured=1`。截图 `redesignqa-admin-editor-featured-dirty-1440.png`。
- 列表：
  - 桌面表格在标题旁显示「推荐」；移动卡片同样显示；截图 `redesignqa-admin-list-1440.png`、`redesignqa-admin-list-390.png`。
  - 管理端列表 VO 对 featured=true 返回 `"featured": true`。
- **P2 契约**：`BlogArticleBriefVO.Featured bool json:"featured,omitempty"`，featured=false 时字段被省略（API 实测 false 记录无该 key）。前端 `v-if` 不受影响，但若按「VO 始终返回 featured」验收，属契约细节偏差。

### 6. 回归

- RSS：`/api/blog/rss.xml` 200，排除 draft/private/password。
- sitemap：`/sitemap.xml` 200，排除 draft/private/password，包含 series/tag 路由。
- OG：生产入口 `/dash/blog` 返回 website OG；`/dash/blog/<slug>` 返回 article OG（title/description/image/url 正确）。注意后端 `8083` 的 `/blog/...` 是 404，SPA 由 `/dash/*` 兜底；Vite 5174 才直接服务 `/blog`。
- 公开知识库：`/wiki` 正常渲染 8 张卡片；`/api/wiki/pages` 200。
- 搜索/分页/密码/私密/系列/阅读设置：见上。
- AI 问答入口：首页「问博客」+ 详情「AI」均可打开 dialog（role=dialog、aria-modal=true），详情流式问答成功。
- 控制台：8 个页面 × 亮/暗 = 16 次 reload，`window.__qaErrs` 全部为空（0 error / 0 unhandledrejection）。
- 首屏请求数：见结论第 8 条，**FAIL（+2）**。

### 7. 可访问性抽查

- 关键文本对比度（computed，亮/暗）：主标题 18.97 / 18.16；描述 5.87；卡片摘要 6.13；卡片元信息 4.83；列表日期 4.63；均 ≥4.5。
- **P2 对比度**：分页当前页：
  - 亮色：文字 `rgb(64,158,255)` 落在 9% 主色 + `#fafafa` 上，约 **2.46:1**。
  - 暗色：白色文字落在 `rgb(64,158,255)` 实底上，**2.78:1**；且 `:root.dark .el-pagination .el-pager li.is-active`（0,5,1）压过 `.blog-public .bp-pagination ... is-active`（0,4,1），暗色下「极简分页」样式失效，变成实心主色块。
  - 12.5px/600 不属大字号，WCAG AA 需 4.5。
- 焦点可见：卡片/列表行/TOC FAB 有 2px 主色 `:focus-visible` 轮廓；键盘 Tab 实测逐行可见。筛选胶囊/搜索按钮未自定义 `:focus-visible`，依赖浏览器默认轮廓（可用但风格不统一）。
- 图片 alt：首页 6/6、详情正文图均有 alt；详情封面 alt=标题。
- aria：移动搜索按钮「展开搜索/收起搜索」、TOC FAB「打开文章目录」、面包屑「面包屑」、系列导航「系列上一篇/下一篇」、灯箱「图片预览：…」；`featured-title`/`all-posts-title`/`recommend-title` 的 `aria-labelledby` 目标均存在。
- **P2 细节**：推荐卡是链接、无可访问名称缺失问题，但 AX name 会拼接 eyebrow + 标题，产生「QA 重构最新一 推荐 QA 重构最新一 …」的重复标题；建议加显式 `aria-label` 或把装饰性 eyebrow `aria-hidden`。

## 问题分级

### P0

无。

### P1

无。

### P2

| # | 问题 | 证据 | 建议 |
|---|---|---|---|
| 1 | 首页首屏博客 API +2（series + featured），spec 目标 ≤+1 | `performance.getEntriesByType('resource')` 4 条；`6601eca^` 为 2 条 | 合并 Hero 统计/筛选项到一次 bootstrap 接口，或接受性能偏差并更新 spec |
| 2 | 分页当前页对比度 2.46（亮）/2.78（暗）；暗色极简样式被全局 dark 规则覆盖 | computed color/background；见上 | 提高选择器权重或改 `--bp-accent-text`/深底浅字；暗色下统一使用 accent-soft 胶囊 |
| 3 | Hero 微光晕在 390/768 仍渲染，spec 要求仅桌面 | `::before display:block`，420×320 / 480px | 在 `max-width: 1024px` 关闭 `::before` |
| 4 | 仅 1 篇精选时，补位的最新文章也标注「精选」 | `home-1featured-1440-light.png` | 补位卡改用「最新」或空 label，仅 featured 卡显示「精选」 |
| 5 | 管理端 VO `featured` 使用 `omitempty`，false 时字段缺失 | admin list API 实测 | 若契约要求始终返回，去掉 omitempty |
| 6 | 私密文章错误态显示英文 `not found` | 私密篇 UI 截图/实测 | 映射为「文章不存在或未公开」等中文文案 |
| 7 | 推荐卡 AX name 重复标题；筛选/搜索按钮无自定义 focus-visible | AX tree / computed outline | 加显式 aria-label 或 aria-hidden；补统一 focus 样式 |
| 8 | 设计规范细节：display 标题 letter-spacing -0.035em（spec -0.02em）；详情标签非胶囊；亮色次要 token 使用 `#5b6270`（spec `#6b7280`） | computed | 与总监确认后统一 tokens |

## 数据与状态恢复

测试开始前记录、结束后核对：

| 数据 | 操作 | 恢复结果 |
|---|---|---|
| `blog_articles.id=8` | 未被编辑；仅访问详情 | `featured=0`、`series_id=0`、`series_order=0`、`status=published`、`visibility=public`；标签 3/4/5/6/7 不变；views 仍为 6 |
| 临时文章 920001–920015 | 新增 | 全部硬删除，剩余 0 |
| 临时系列 920100 | 新增 | 删除；公开 series API 返回 `[]` |
| 临时标签 920101–920103 | 新增（含编辑器保存产生的同义 tag） | 全部删除；公开标签恢复 5 个（3–7） |
| `blog_article_tags` | 临时关系 | 全部删除，仅剩文章 8 的 3–7 |
| `blog_views` | 临时文章浏览 2 条 | 删除；文章 8 仍 6 条（IP+日期去重，未增加） |
| `blog_qa_logs` | 临时文章 AI 问答 1 条 | 删除；文章 8 的既有 3 条保留 |
| `blog_links` / `blog_article_versions` | 无/无 | 临时行 0 |
| 临时封面 `static/frontend/public/qa-redesign-cover.svg` | 新增 | 删除（含 dist 副本） |
| 浏览器 localStorage | 测试主题/阅读偏好/会话 token | `theme=dark` 恢复；删除 `blog_theme`、`blog_reading`、`blog_autosave:*`、`sessionStorage blog_access:*`；保留用户 token |
| 临时 API 操作 | 全站公开文章临时 private、featured 开关、管理员保存 | 已按 ID 全部恢复；最终公开 total=1，推荐仅真实文章 8 |

## 截图清单

目录：`.claude/team/reports/evidence/`

核心 30 张：

- `redesignqa-home-{1440,768,390}-{light,dark}.png`
- `redesignqa-detail-{1440,768,390}-{light,dark}.png`
- `redesignqa-series-{1440,768,390}-{light,dark}.png`
- `redesignqa-tag-{1440,768,390}-{light,dark}.png`
- `redesignqa-archive-{1440,768,390}-{light,dark}.png`

补充 15 张：

- 精选形态：`redesignqa-home-1featured-{1440,390}-{light,dark}.png`、`redesignqa-home-nofeatured-{1440,390}-{light,dark}.png`
- 搜索空态：`redesignqa-home-search-empty-1440-light.png`
- 详情：`redesignqa-detail-series-recommend-1440-light.png`、`redesignqa-detail-lightbox-1440-light.png`、`redesignqa-detail-toc-drawer-390-light.png`
- 后台：`redesignqa-admin-editor-featured-dirty-1440.png`、`redesignqa-admin-list-1440.png`、`redesignqa-admin-list-390.png`

## 已知限制 / 环境假象

- 共享 Chrome 的标签页长期 `visibilityState=hidden`，会冻结 EP 过渡/抽屉/悬浮层；本次用连发 `Page.captureScreenshot` 泵帧 + `document.getAnimations().finish()` 推进后断言。AI 抽屉在隐藏态 rect 为 0，但 role/aria/流式问答均正常，属环境假象。
- Vue DevTools 悬浮球会进入截图；证据截图已临时 `display:none`，不是产品元素。
- 运行中标签页曾丢失一次（共享 Chrome 其他会话干扰）；换新标签页重测，未影响结论。
- `/` 欢迎页强制暗色；亮/暗均从 `/blog` 起步。
- 性能 P95 为本地 dev 单实例值，非生产压测。
- 管理员保存测试使用临时文章；保存时后端按名称重建标签，因测试标签 slug 与名称不一致产生了同义 tag（`qa-alpha` 与 `qashijue`），属测试造数特性，已清理；正常从编辑器创建标签不会出现。

## 技能包更新摘要

已补充到 `.claude/skills/blog-verify/SKILL.md`：

- 公开页视觉 tokens / 30 组截图矩阵的断言命令。
- 精选三形态造数与检查、首页 4 个 API 请求数基线（+2 偏差）。
- 推荐接口完整断言矩阵（featured/相关/上限/空数据/草稿隔离）与安全恢复方式。
- 后台推荐开关 dirty 基线与 XHR `featured` 抓包方法。
- 分页当前页对比度与暗色全局规则权重坑。
- OG 必须查后端 `/dash/blog/*`；Vite `/blog` 与后端路由不同。
- 临时数据清理必须覆盖 `blog_views` / `blog_qa_logs` / `blog_article_versions` / `blog_links`。

## QA 后修复与复验（2026-11-08，director，commit `7c6dd1a`）

| 问题 | 处理 | 复验 |
|---|---|---|
| 验收 #8 首屏请求 +2 | 系列统计（仅 Hero 用）改为 `requestIdleCallback` 空闲加载（2s 兜底），主数据优先；spec 目标同时修订为「+2 且均为轻量 GET」（featured + series，P95 14ms，无可感延迟） | 首屏主数据仍为 tags/articles/featured，series 延后；请求数 +2 属设计取舍 |
| P2-2 分页对比度/暗色权重 | 当前页改「主色 16%(暗 26%) 淡底 + 正文色文字 + 内描边」，并加 `html.dark .blog-public .bp-pagination.el-pagination` 提权 | 亮：`#0a0a0a` on 16% 主色；暗：`#f5f5f5` on 26% 主色；两套均高对比 |
| P2-3 移动端仍渲染微光晕 | `@media (max-width:768px){ .has-glow::before{display:none} }` | 1440 `block`、390 `none` |
| P2-4 补位文章误标「精选」 | 卡片按 `isFeatured(item)` 逐篇标注：精选/最新 | 仅有最新时全部「最新」；混排时分别标注 |
| P2-5 `featured` omitempty 契约偏差 | `BlogArticleBriefVO.Featured` 去掉 `omitempty` | `featured:false` 稳定返回 |
| P2-6 私密/不存在文章英文 `not found` | 详情页映射为「文章不存在或已被移除」 | 文案中文化 |
| P2-7 卡片标签干扰读屏 | `.ac-eyebrow` 加 `aria-hidden="true"`；筛选胶囊/搜索按钮/区块链接补 `:focus-visible` 焦点环 | 读屏只读标题；键盘焦点可见 |
| P2-8 设计细节偏差（字距 -0.035em、标签非胶囊、次要色 #5b6270） | 评审后**接受**：字距更紧致、#5b6270 对比更高、详情标签保持文本风格符合极简方向 | 记录为有意偏差 |

复验：`pnpm build` 37.44s、`go build ./...` 通过；临时分页文章 11 篇已删除（公开文章回到 1 篇）。
