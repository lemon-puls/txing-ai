# QA 报告：UI 文本箭头图标化补完（wiki 公开页 + 后台）

> QA：`blog-qa-verifier`；日期：2026-11-08
> 实施提交：`79be4e1`（替换 + chevron 造型）；改名提交：`85c346d`（`BlogArrow.vue` → `components/common/ArrowIcon.vue`）
> Spec：`.claude/team/specs/blog-arrow-sweep.md` 第 3 节
> 结论：**通过**（必覆盖 6/6 PASS；子检查 34 PASS / 0 FAIL / 0 BLOCKED；无 P0/P1）

## 结论

- 老板上一轮质疑的「箭头看起来没换」已解决：`ArrowIcon` 现为无横线 chevron（单路径 `M9 18l6-6-6-6`，stroke 2、圆头圆角），与文本字符 `→` 横向对比形态明显不同（对照截图见证据）。
- 所有目标位置（博客公开页、wiki 公开列表/详情、后台博客列表/编辑器/版本弹窗、wiki 四面板空态）均为 chevron；全前端无 `BlogArrow` / `.blog-arrow` 残留；模板层无目标外 UI 文本箭头（仅 `GraphPanel` 图关系标签与注释保留 `→/←`，符合 spec 例外）。
- hover 位移、颜色继承、响应式与暗色全部通过；`pnpm build` 与 `go build ./...` 通过；浏览器控制台 0 error。
- 真实数据复验的两处工程师盲区已覆盖：`pending_review` 的「去审核 ›」在桌面表格与 390 移动卡片均正确渲染；wiki 四面板空态按钮在临时空库（blog scenario）下全部可见且图标垂直居中。
- 无 P0/P1；2 条 P2 观察为非本轮缺陷（见「缺陷分级」）。

验收统计：**必覆盖 6/6 PASS；子检查 34 PASS / 0 FAIL / 0 BLOCKED；P0=0，P1=0，P2=2（观察项）**。

## 环境

| 项 | 值 |
|---|---|
| 后端 | `127.0.0.1:8083`（feat-blog 工作区，`79be4e1`） |
| 前端 | Vite `http://127.0.0.1:5174`（代理到 8083） |
| 浏览器 | Windows Chrome，CDP `http://127.0.0.1:9223`（browser-use，`BU_NAME=qaarrow`） |
| 数据库 | MySQL `txing_ai`（127.0.0.1:3306） |
| 构建 | `pnpm build` ✓（34.86s，仅既有 chunk 体积/Sass deprecation 警告）；`go build ./...` ✓ |
| 视口 | 公开 390 / 768 / 1440；后台 960 / 1440 |
| 主题 | 亮色 / 暗色（`localStorage.theme` + reload） |

## 测试数据与恢复

本轮为复验「真实数据」临时造数，全部已硬删除并复查 0 行：

| 用途 | 临时数据 | 清理 |
|---|---|---|
| `pending_review`「去审核」 | `wiki_sources` id=7（blog，source_ref_id=920038）+ `wiki_pages` id=169（draft，source_refs 指向 7） | 已 DELETE，blog 源回到 1 条 |
| wiki 四面板空态 | `wiki_kbs` id=5（`qa-arrow-sweep`，visibility=private，scenario 临时置 `blog`） | 已 DELETE，仅剩 personal/blog 两个库 |
| wiki 详情「相关博客文章」 | `blog_links` id=5（article 920038 → wiki `docker`） | 已 DELETE，`blog_links` 0 行 |
| 版本弹窗元信息 diff | `blog_article_versions` id=990000038（version 2，旧标题/旧摘要） | 已 DELETE |
| 空态 hover 复测 | `wiki_kbs` id=6（`qa-arrow-hover`） | 已 DELETE |

- 文章 920038 本体未改动：`title/slug/status/visibility/update_time` 与 QA 前一致（`update_time=2026-11-08 13:22:57.666`）。
- localStorage 已恢复 QA 前快照：`theme=dark`、`blog_theme=warm`、`token/refreshToken/user-store` 均不存在。
- `Emulation.clearDeviceMetricsOverride` 已执行；本轮新建的 QA 标签页已关闭；Fetch 拦截已 disable。

## 逐项验收结果（对照任务「必须覆盖」）

### 1. 视觉：chevron 造型与横向对比 — PASS

- **博客首页**：`知识库 ›`、`全部文章 ›` 均为 `svg.arrow-icon`，路径 `M9 18l6-6-6-6`；无横线，视觉上就是 `›`。
- **博客详情**：`查看系列 ›`、系列导航「下一篇 ›」、`‹ 返回博客`、相关文章箭头均为 chevron。
- **wiki 列表**：`‹ 返回博客`、卡片右下角箭头为 chevron；卡片箭头位置在卡内右下（`align-self:flex-end`）。
- **wiki 详情**：`‹ 知识库`、相关文章 `›`、页脚 `‹ 返回知识库` / `浏览博客 ›` 全部 chevron。
- **后台**：博客列表「去审核 ›」、编辑器 `‹ 返回`、版本弹窗元信息 `›` ×2、wiki 四面板「去博客文章列表 ›」全部 chevron。
- **横向对比文本箭头**：DOM 合成对照图（真实 `svg.arrow-icon` + 文本 `→` 并排，未写库）显示两者形态明显不同：图标是单折 chevron，文本箭头带整条横线。亮/暗各一张。
- **暗色可辨**：wiki 列表/详情、博客首页/详情、后台「去审核」、编辑器返回、wiki 空态按钮在暗色下均清晰可见（继承 `currentColor`；链接为 accent，按钮文字为 EP 主色/浅色文本）。

证据：`arrow-sweep-qa-blog-index-hero-1440-light.png`、`-blog-index-section-1440-light.png`、`-blog-detail-series-1440-light.png`、`-blog-detail-back-1440-light.png`、`-wiki-list-1440-light.png`、`-wiki-detail-1440-light.png`、`-wiki-detail-footer-1440-light.png`、`-wiki-detail-related-1440-light.png`、`-wiki-search-empty-1440-light.png`、`-wiki-empty-1440-light.png`、`-admin-blog-review-1440-light.png`、`-admin-blog-review-390-light.png`、`-admin-editor-1440-light.png`、`-admin-version-dialog-meta-1440-light.png`、`-admin-wiki-{sources,drafts,pages,graph}-empty-1440-light.png`、`-admin-*-1440-dark.png`、`-blog-index-1440-dark.png`、`-blog-detail-1440-dark.png`、`-wiki-list-1440-dark.png`、`-wiki-detail-1440-dark.png`、`-compare-chevron-vs-text-1440-{light,dark}.png`。

### 2. 残留扫描 — PASS

命令与结果：

```bash
grep -rn '[→←]' static/frontend/src --include='*.vue' --include='*.js' --include='*.ts'
grep -rn 'BlogArrow\|blog-arrow' static/frontend/src
```

- 模板层非注释命中仅 `views/admin/wiki/GraphPanel.vue:98,111`（图关系标签 `A →` / `← A`，spec 明确例外）及 `:255` ECharts tooltip 字符串。
- 其余命中全部位于 JS 注释（如 `ArrowIcon.vue` 自身注释、`mdDiff.js`、`VersionHistoryDialog.vue` 注释）或 `api/generated` 注释。
- `BlogArrow` / `.blog-arrow`：**0 命中**（grep 退出码 1）；改名后旧名无残留引用。
- 结论：无 UI 文本箭头漏网。

### 3. hover 微动效 — PASS

`Input.dispatchMouseEvent(mouseMoved)` + `getAnimations().finish()` 后读 computed transform / SVG 矩形：

| 位置 | 位移 | computed transform | 颜色 |
|---|---|---|---|
| 博客首页 `知识库` | x 1265.2 → 1268.2（+3） | `matrix(1, 0, 0, 1, 3, 0)` | 与链接同 accent |
| 博客首页 `全部文章` | x 1265.2 → 1268.2（+3） | 同上 | 灰 `rgb(91,98,112)` → accent |
| 博客详情 `查看系列` | x 908.4 → 911.4（+3） | 同上 | 灰 → accent `color(srgb 0.187,0.445,0.712)` |
| 博客详情 `‹ 返回博客` | x 219.2 → 216.2（−3） | `matrix(1, 0, 0, 1, -3, 0)` | 灰 → accent |
| wiki 列表 `‹ 返回博客` | x 1205.2 → 1202.2（−3） | `matrix(1, 0, 0, 1, -3, 0)` | `rgb(144,147,153)` → `rgb(64,158,255)` |
| wiki 列表卡片 | x 487.4 → 490.4（+3，位移在父级 `.card-arrow`） | 父级 `matrix(1,0,0,1,3,0)` | 灰 → accent，opacity 0→1（既有行为） |
| wiki 详情 `‹ 知识库` / 页脚返回 | x → −3 | `matrix(1, 0, 0, 1, -3, 0)` | `rgb(144,147,153)` → `rgb(64,158,255)` |
| wiki 详情相关文章 | x 395.6 → 398.6（+3） | `matrix(1, 0, 0, 1, 3, 0)` | `rgb(96,98,102)` → `rgb(64,158,255)` |
| 后台「去审核」 | x 819.1 → 822.1（+3） | `matrix(1, 0, 0, 1, 3, 0)` | `rgb(64,158,255)` → `rgb(160,207,255)` |
| 后台编辑器 `‹ 返回` | x 35 → 32（−3） | `matrix(1, 0, 0, 1, -3, 0)` | 保持 `rgb(96,98,102)`（EP text button 无 accent hover，文字与图标一致） |

- 采样时均先移开鼠标复位（`transform:none`），hover 后过渡结束再读，无抖动；图标宽高固定 12/13px，位移不改变布局盒。
- 左箭头方向通过内层 `g` 的 `scaleX(-1)` 实现，父级 hover 位移作用在根 SVG，两者不互相覆盖（代码与实测一致）。

### 4. 布局与响应式 — PASS

| 视口 | 页面 | `documentElement.scrollWidth / clientWidth` | 结果 |
|---|---|---|---|
| 1440 | `/blog`、`/blog/sse-streaming-chat-api`、`/wiki`、`/wiki/docker` | 1434 / 1434 | 无横向溢出 |
| 768 | 同上 | 762 / 762（滚动条 6px） | 无横向溢出 |
| 390 | 同上 | 390 / 390 | 无横向溢出，箭头不换行/错位 |
| 960 | `/admin/blog`、`/admin/blog/editor/920038`、`/admin/wiki?...&tab=drafts` | 960 / 960 | 无横向溢出 |
| 1440 | 同上 | 1440 / 1440 | 无横向溢出 |

- 后台按钮垂直居中：`去审核` 图标中心 Y = 按钮中心 Y（925.6 / 925.6）；编辑器返回 button 高 32px，图标中心偏差 0；wiki 空态按钮 145.6×32，`centerDelta=0`，不撑高、不换行。
- 版本弹窗元信息「标题 / 摘要」两行箭头内联渲染，右侧长文本正常换行，未挤压左列版本列表与 diff 区。
- wiki 卡片箭头矩形（x≈487–500）完全落在卡片（x≈157–521）内，桌面/390/768 均正常。

### 5. 回归与构建 — PASS

- 博客公开页既有箭头（改名后）hover 位移与 2026-11-08 基线一致：右 +3 / 左 −3；过渡 200ms；无布局跳动。
- `pnpm build` ✓：`✓ built in 34.86s`，退出码 0；仅既有 chunk >500kB 与 Sass deprecation 警告，无新增错误。
- `go build ./...` ✓：退出码 0。
- 控制台：`/blog`、`/blog/sse-streaming-chat-api`、`/wiki`、`/wiki/docker`、`/admin/blog`、编辑器、`/admin/wiki` 四面板在亮/暗色下 `window.__qaErrs` 均为 `[]`（0 error / 0 unhandled rejection）。
- 请求：箭头为内联 SVG；公开 wiki 首屏业务 API 仍为 1 个 `/api/wiki/pages`，无箭头资源请求（dev 下仅有 Vite 模块加载 `ArrowIcon.vue`，生产构建内联，不算网络资产）。
- 既有环境项：外部头像 `cube.elemecdn.com` 正常加载；页面存在 4 个空 `src` 的 `<img>`（解析为当前页 URL、`naturalWidth=0`），无 console error，属既有占位图行为，非本轮引入。

### 6. 真实数据复验 — PASS

- **`pending_review`「去审核」**：临时把文章 920038 置为待审核后，桌面表格显示「待审核 1」标签 + `去审核 ›`，路径 `M9 18l6-6-6-6`，按钮 55.1×22，图标中心与按钮中心一致；390 移动卡片同样显示`去审核 ›`。清理后列表恢复原状态。
- **wiki 四面板空态**：临时空库（scenario=blog）下：
  - 源管理：「还没有汇入来源 / 去博客文章列表 ›」
  - 草稿审核：「暂无待审核草稿 / 去博客文章列表 ›」
  - 已发布页：空态按钮可见
  - 知识图谱：「暂无已发布页面 / 去博客文章列表 ›」
  - 四者均 `centerDelta=0`、无横向溢出；暗色草稿面板按钮文字 `#409EFF` 落在 `#18222b` 底（清晰可读）。
- **版本弹窗**：临时 version 2 制造标题/摘要差异后，`.vhd-meta-arrow` 实测 2 个，路径均为 `M9 18l6-6-6-6`；清理后版本列表恢复。

### Spec 第 3 节逐条对照

| spec 验收 | 结果 | 说明 |
|---|---|---|
| 1. 模板层无残留 UI `→/←`，`BlogArrow` 无残留 | PASS | 仅 GraphPanel 图关系标签/注释例外；旧组件名 0 命中 |
| 2. wiki 公开页 hover 变 accent、右 +3 / 左 −3、空态/卡片不错位 | PASS | 全部实测；空态含真实搜索空态 + 模拟真空态 |
| 3. 后台四处入口视觉一致，图标垂直居中、不撑高/换行 | PASS | 中心偏差 0；版本弹窗不挤压 |
| 4. 390/768/1440 无横向溢出；后台表格/移动卡片正常 | PASS | 各视口 `scrollWidth==clientWidth` |
| 5. 回归：公开页箭头、`pnpm build`、0 console error、无新增请求 | PASS | 构建/控制台/请求均通过 |

## 缺陷分级

- **P0：无**
- **P1：无**
- **P2（2 条，均为观察/既有行为，不影响本轮通过）**
  1. 编辑器顶部「‹ 返回」为 Element Plus `text` 按钮，hover 时文字与图标保持 `rgb(96,98,102)`，不随 accent 变色。图标与文字颜色始终一致，符合按钮语义；spec 的「hover 变 accent」针对链接，判为非缺陷，记录供视觉统一时参考。
  2. 后台博客列表在 960 桌面宽度下，「系列」列会被右侧固定「操作」列遮挡，需表格内部横向滚动。此为 Element Plus 固定列既有行为（页面级无横向溢出，与本轮箭头无关），非本轮引入。

## 环境限制与口径

- **wiki 真空态**（无任何已发布页）无法在真实库中构造而不影响 17 个已发布页，故用 CDP `Fetch` 把 `/api/wiki/pages` 模拟为 `{list:[],total:0}` 验证 UI；未写库，验证后 `Fetch.disable`。搜索空态则用真实数据（输入无匹配关键词）验证。
- **wiki 四面板空态**用临时空库复验（真实 UI + 真实接口），临时把该库 scenario 置为 `blog` 以触发博客专属空态；验证后整库删除。
- 隐藏标签页会冻结 transition：断言/截图前均 `activate_tab()` 并 `getAnimations().finish()`；hover 用 `Input.dispatchMouseEvent(mouseMoved)`。
- 对照截图（chevron vs 文本 `→`）为页面内 DOM 临时注入的合成对照，仅用于形态对比，不写业务代码/数据。
- 空 `src` 图片导致的 `naturalWidth=0` 为既有占位图行为，未计入控制台错误。

## 证据清单（`reports/evidence/`）

按区域分组（均为 `arrow-sweep-qa-` 前缀）：

- 博客公开：`blog-index-hero-1440-light`、`blog-index-section-1440-light`、`blog-index-hover-kb-1440-light`、`blog-index-1440-dark`、`blog-detail-series-1440-light`、`blog-detail-back-1440-light`、`blog-detail-1440-dark`、`blog390-light`、`blog768-light`、`blogdetail390-light`、`blogdetail768-light`
- wiki 公开：`wiki-list-1440-light`、`wiki-list-hover-1440-light`、`wiki-list-1440-dark`、`wiki-detail-1440-light`、`wiki-detail-footer-1440-light`、`wiki-detail-related-1440-light`、`wiki-detail-1440-dark`、`wiki-detail-footer-1440-dark`、`wiki-search-empty-1440-light`、`wiki-empty-1440-light`、`wiki390-light`、`wiki768-light`、`wikidetail390-light`
- 后台：`admin-blog-review-1440-light`、`admin-blog-review-hover-1440-light`、`admin-blog-review-1440-dark`、`admin-blog-review-390-light`、`admin-editor-1440-light`、`admin-editor-hover-1440-light`、`admin-editor-1440-dark`、`admin-version-dialog-1440-light`、`admin-version-dialog-meta-1440-light`、`admin-wiki-sources-empty-1440-light`、`admin-wiki-drafts-empty-1440-light`、`admin-wiki-pages-empty-1440-light`、`admin-wiki-graph-empty-1440-light`、`admin-wiki-drafts-empty-1440-dark`、`adminblog960-light`、`adminwiki960-light`、`admineditor960-light`
- 形态对照：`compare-chevron-vs-text-1440-light`、`compare-chevron-vs-text-1440-dark`
