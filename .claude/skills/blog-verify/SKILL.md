---
name: blog-verify
description: 博客模块验收清单。需要构建、API 冒烟、浏览器回归、移动端/暗色/隐私隔离检查时使用。
---

# 博客验收清单

## 构建

```bash
go build ./...
go test ./internal/service/blog/ -count=1
cd static/frontend && pnpm build
```

## API 冒烟

- 公开：列表/详情/标签/系列/归档/搜索/RSS/sitemap/OG head
- 鉴权：未登录 401、非管理员 403、私密文章 404、密码文章 403 + 正确密码可读
- 知识库：`/api/wiki/pages` 只返回公开库；personal 页面不可访问；草稿不可见
- 重复编译：已 ingested 源再次触发应报错；同 slug 草稿不重复
- AI：SSE 有 start/content/end；限流生效；引用可点击

## 知识库汇入流转（ingest）

- 管理端列表 `records[].ingest` 7 态与 spec 一一对应；公开列表无 `ingest`
- 资格：未发布/非公开/未开启汇入不出现可用动作，原因文案正确
- 状态推导：最新 blog source + 该库未软删草稿数 + sha256(content_md) 对比 source.content_hash
- `pending_review` 的「去审核」不受资格限制
- 深链 `/admin/wiki?kb=blog&tab=drafts&sourceId=<id>&articleTitle=<title>`：落点正确、数量一致、刷新保持、清筛选恢复全量
- `/api/admin/wiki/drafts/list?sourceId=`：kb 隔离；非法 sourceId 报错；JSON 错误不静默降级
- 列表轮询：4s、15 分钟上限、**卸载后不得重新拉起**、手动刷新可用
- 汇入按钮 loading 防重复；并发「正在编译中」不弹红色错误
- 编辑器：开关文案「允许汇入博客知识库」；`allowIngest=false` 时按钮禁用 + tooltip
- 无登录态时以上 UI 项写 BLOCKED；代码审查不能替代 UI 通过

## 浏览器

使用 gstack `/browse`（本环境可用 browser-use，CDP 9223）。覆盖：

- 桌面 1440 / 移动 390
- 亮色 / 暗色
- 博客列表、详情、归档、标签、系列、知识库列表/详情
- 编辑器：主题切换、代码高亮、行内 AI 改写、粘贴/拖拽图片、草稿保存
- 控制台无 error；长文滚动与 TOC 正常
- 截图超时先 `activate_tab(current_tab())` + `wait_for_load()`

## 数据清理

测试文章、知识库源、草稿、页面、问答日志、本地草稿（`blog_autosave:*`）必须清理。
只读核对草稿数时手写 SQL 要加 `delete_time IS NULL`（GORM 软删不自动体现在裸 SQL）。

## 报告

写入 `.claude/team/reports/<slug>-qa.md`，问题分 P0/P1/P2，附证据路径。BLOCKED 项单独列出，不计为通过。

## 系列连载阅读 QA（2026-11-07 实战补充）

- 测试系列造数配方：SQL 直插 `blog_series`（自选大 id 如 910100）+ `blog_articles.series_id/series_order`，文章 `content_md` 必须含多级标题（`##/###`）才有文章 TOC 可验双目录。密码篇 hash 用 python3 生成同格式：`$sha512$<salt-hex>$<hex(pbkdf2_hmac('sha512', pwd, salt, 100, dklen=32))>`，与 `utils.EncryptPasswd`（SaltLen16/Iter100/KeyLen32）互通，先用解锁 API 冒烟再上 UI。
- 恢复必须覆盖衍生表：除了文章/系列本体，`blog_views`（`recordView` 自动写入）也要按 `article_id>=<测试id段>` 清；核对用「QA 前/后行集对照」写进报告。
- 后台/遮挡 tab 输入通道会整体失效：CDP 合成鼠标事件（`click_at_xy`/裸 `Input.dispatchMouseEvent`）document 级 capture 监听 0 事件，`window.scrollTo` 也不派发 scroll 事件（activate_tab 恢复不了）。判定前先挂 `document.addEventListener('click', ..., true)` 看事件是否到达。功能验证降级用 `element.click()`（走真实框架 click handler，`e.defaultPrevented===true` 证明路由接管）；scroll 类断言用 `dispatchEvent(new Event('scroll'))`。这不是产品 bug，报告里单列环境限制。
- scrollIntoView 断言留浮点容差：`curRect.bottom` 与容器 `listRect.bottom` 可能差 0.0001px，严格 `<=` 会误报不可见；用 ±1px 容差或比较 `offsetTop` 与 `scrollTop` 区间。
- 跨 reload 的 console 探针配方（`Page.addScriptToEvaluateOnNewDocument`）：收集 `console.error`（记录 `a.stack || a`，非 Error 的 reject 对象会显示 `[object Object]`，属探针序列化限制非产品问题）、`unhandledrejection`、`window.onerror`，读 `window.__qaErrs`。
- 「console.error 恰好 N 条」类断言：静默降级（如系列接口失败 `Network.setBlockedURLs ['*series=*']`）要数条数而不是只看有无——spec 要求单条不刷屏。
- api 层全局 `ElMessage.error`（auth.js handle401Error 非 401 分支）会让"静默降级"弹红 toast；验证降级 UI 时把 toast 与组件内 console 分开记录，避免误判为组件缺陷。

## 阅读端移动体验 QA（2026-11-08 实战补充）

- 遮挡窗口（`visibilityState='hidden'`）冻结 rAF/transition/smooth-scroll：el-drawer 关闭过渡停在中途、scrollIntoView 半途挂起是环境假象，先连发 `Page.captureScreenshot` 泵帧再断言；程序化滚动后要 `window.dispatchEvent(new Event('scroll'))`（监听器不自动触发）。
- `Emulation.setDeviceMetricsOverride` 不派发 matchMedia change：仿真视口只做静态布局断言（改宽后须 reload）；「resize 自动关抽屉」类响应式行为用 `Browser.setWindowBounds` 真实窗口 resize 验证（会派发真实 change），测完复原 bounds。
- 遮挡窗口 `loading=lazy` 图片不加载（IntersectionObserver 不报告）：测试脚本把测试图 `loading` 翻成 `eager`；WSL loopback 端口（127.0.0.1:xxxx）Windows Chrome 不可达，测试图片放 Vite dev public 目录最稳，测完删。
- EP 弹层关闭对 `element.click()` 免疫（`.el-overlay` 直呼不触发关层），必须真实 CDP 点击；自绘遮罩（如灯箱）`element.click()` 可关。
- el-segmented/radio 造点击用 `input.click()`；同一弹层两行有同名选项（两行都有「标准」）时 `find()` 会命中第一行，按行索引定位。
- 阅读设置类「默认态逐像素」验收：直接断言 `.article-main` 的 `style` 属性为 null/空 + computed 值等于基线，比跨版本截图 diff 更硬；「标准」档显式选择写 key `{fs:'md',lh:'normal'}` 属正常语义（仅 change 路径落盘）。
- DB 授权主题（`blog_themes.css` 经 `<style>@scope` 注入）可能用绝对 px 钉死 p/h1/h2（jj-channing-cyan 实证 p=14px、h1=30px/width:max-content）：字号档对这类文章正文段落无效属数据问题非功能 bug；同时 `width:max-content` 会在窄屏裁切长标题——QA 遇到 `.blog-article` 内部 scrollWidth>0 先查主题数据再定性。
- 造多图文章测灯箱：给临时文章写 `![alt](/qa-img-N.png)`（Vite public）+ 一张 `[![alt](图)](链接)` 测 a>img 豁免（测试监听器里 preventDefault 防真实跳转）；a>img 豁免断言「灯箱未开」而非「链接未点」。

## 暗色变量回归 QA（2026-11-08 实战补充）

- 提交前后 A/B（不 checkout、不改业务代码）：在 DevTools 样式表里找 `ownerNode.textContent.trim().startsWith('html.dark')` 的 `<style>`，`sheet.disabled=true/false` 切换官方 `element-plus/theme-chalk/dark/css-vars.css`，逐元素比较 `color/background/border`。判定「回退」= 禁用前（旧态）对比度≥3 而启用后（新态）<3；「改善」反之。亮色下做同一操作应 **0 元素变化**（证明官方变量仅 `html.dark` 生效）。
- 暗色变量基线（theme.js 内联优先）：`--el-bg-color #141414`、`--el-bg-color-page #0a0a0a`、`--el-text-color-primary #ffffff`、`--el-text-color-regular #e5eaf3`、`--el-border-color-light #363637`、`--el-fill-color-light #262727`；官方兜底：`--el-bg-color-overlay #1d1e1f`、`--el-border-color-lighter #363637`、`--el-mask-color #000c`。亮色对应 overlay `#fff`、border-lighter `#ebeef5`、mask `#ffffffe6`。
- 弹层断言配方（computed background）：`.el-select__popper` 暗 `rgb(29,30,31)` / 亮 `#fff`；`.el-select-dropdown` 暗 `#141414`（dark.scss 覆盖）；`.el-popover` 暗 `#141414`、文字 `#e5eaf3`；`.el-dialog` / `.el-message-box` / `.el-drawer` 暗 `#141414`；`.el-message` 暗按类型 `rgb(41,34,24)`（warning）等。注意 EP 弹层有 enter/leave 过渡，`getBoundingClientRect().height` 在读瞬间可能为 0——等 0.8–1.2s 再断言。
- 表格 hover 权重坑：`styles/dark.scss` 的 `:root.dark .el-table .el-table__cell { background-color: var(--el-bg-color) }` 权重 0,4,0，压过 EP `.el-table__body tr:hover>td.el-table__cell`（0,3,1）。判定 hover 不能只看 `:hover`：要同时读 `tr.classList.contains('hover-row')` 与 `td` computed bg；暗色下若仍为 `#141414` 而 `--el-table-row-hover-bg-color=#262727`，即属权重冲突。
- theme.js primary-light-N 坑：`stores/theme.js` 对 `--el-color-primary-light-1..9` 始终 `mix(primary,'#ffffff',weight)`，亮暗都一样；官方 dark css-vars 的深色 light-N 被内联覆盖。后果：`.el-button--primary.is-plain`（“添加映射规则/已编译/导出 md”）与 `el-tag--primary`（“Markdown”）在暗色下仍是 `#ecf5ff` 亮底 + `#e5eaf3` 浅字（对比≈1.1，操作不可见）。检查时单独点名 `is-plain` 按钮与 primary tag。
- 掘金主题不感知暗色：文章 `theme_key=jj-*` 的 CSS 经 `[data-theme="jj-..."]` 注入（见 `views/blog/Detail.vue` / `utils/blogThemes.js`），`jj-channing-cyan` 正文 `#2b2b2b` 落在 `#141414`。QA 遇到暗色正文低对比先看 `article theme_key` 与 `data-theme`，属主题数据/适配问题，不要误判为本轮 EP 变量回退。
- bytemd 暗色残留：`node_modules/bytemd/dist/index.css` 的 `.bytemd-split .bytemd-preview { border-left: 1px solid #e1e4e8 }` 在暗色下是近白亮线；CodeMirror 语法色也是浅色主题。两者都不受 EP 变量影响。
- 后台控制台 scoped 硬编码：`views/admin/dashboard/index.vue` 的 `#52514e` / `#1f1f1f` 与分段选择器 `#f2f3f5/#fff`（L646-664）无 `.dark` 分支；暗色下标题/统计标签不可读、胶囊发亮。跨页面暗色抽检务必包含 `/admin`。
- 隐藏标签页会冻结 transition：先 `activate_tab(current_tab())`；症状是 tag 停在 `el-zoom-in-center-enter-from`、popper 高度 0、hover 过渡缺失。程序化 hover 用 `Input.dispatchMouseEvent(type='mouseMoved')`，并用 `document.querySelectorAll(':hover')` 验证链路。
- 管理员登录态铸造：`runtime/config.yaml` `jwt_secret` + HS256，claims `{userId, role:1, iss:'txing-ai', exp}`；前端需同时写 localStorage `token`、`refreshToken`、`user-store`（pinia persist `paths:['token','refreshToken','userInfo']`）。
- 证据命名：`evidence/darkqa-<page>-<light|dark>.png`，弹层再带类型（`-select/-popover/-dialog/-messagebox/-drawer/-toast`），报告中给出 computed 值与 A/B 计数。


## 暗色可读性修复 QA（2026-11-08 实战补充，commit fcc1dd4）

- 复验 `stores/theme.js::applyPrimaryScale`：亮色 `mix(primary,#ffffff,weight)`、暗色 `mix(primary,#141414,weight)`。数值断言（primary `#409EFF`）：亮 light-9 `rgba(236,245,255,1)`；暗 light-9 `rgba(24,34,43,1)`。换 `#67C23A` 后亮 `240,249,235` / 暗 `28,37,24`；必须做「亮→暗→亮」往返 + reload 两次（亮/暗各一次）验证无残留，测完恢复 `#409EFF`。可通过 `document.querySelector('#app').__vue_app__.config.globalProperties.$pinia._s.get('theme')` 取 store，`setPrimaryColor/toggleTheme` 直接驱动真实逻辑。
- 文章正文暗色抽样：`p/li 15.26`、行内 `code 12.41`、`thead 12.41`、`blockquote 11.42`、`strong/em 15.26`；h2/a 仍为 `rgb(77,208,225)`（10.02）。亮色基线必须逐值对齐：p `rgb(43,43,43)`、li `rgb(89,89,89)`、h2/a `rgb(77,208,225)`、code `rgb(38,198,218)`。文章没有 table/blockquote/strong 时，在 `.blog-article` 内注入同结构节点验证规则（不写库，reload 清除）。
- 控制台 `--dash-*` 色板：暗色 `--dash-title #fff`、`--dash-label/--dash-note #a3a6ad`、`--dash-seg-bg #262727`、`--dash-seg-active-bg #141414`；亮色必须等于旧硬编码 `#1f1f1f/#52514e/#8a8984/#f2f3f5/#fff/#fafafa`。ECharts 颜色不要采样 canvas：取 `.dashboard-container` 的 `__vueParentComponent.setupState`，读 `chartTextColor/chartGridColor/chartSliceBorder`（暗 `#a3a6ad/#2b2b2b/#141414`，亮 `#52514e/#ececec/#fff`），并做一次实时 `toggleTheme()` 验证 computed 跟随。
- plain 按钮断言：暗色 `.el-button--primary.is-plain` 文字 `#409EFF`、底 `#18222b`（5.80）；disabled（知识库「已编译」）文字 `#a3a6ad`、底 `#262727`（6.15）；danger plain `#f56c6c` 落在 `rgb(42,29,29)`（5.61）。success/warning/info plain 可用注入按钮验证（7.05/7.18/5.24）。亮色 plain primary 必须仍是 `rgb(236,245,255)` 底 + `rgb(64,158,255)` 字。
- 表格 hover：暗色 td `rgb(38,39,39)`（`#262727`），亮色 `rgb(245,247,250)`（`#f5f7fa`）。坑：含 `fixed="right"` 的表 EP 不会加 `el-table--enable-row-hover`，**亮色本来就没有 hover**（别误判为回退），暗色靠新增高权重 `tr:hover>td` 规则生效；亮色 hover 要在 `el-table--enable-row-hover` 的表上验（如 `/admin/wiki` 草稿审核）。
- 隐藏 tab 冻结 transition：本环境 `activate_tab()/Page.bringToFront/Page.setWebLifecycleState(active)` 都救不回 `visibilityState=hidden`。hover 判定前先 `Input.dispatchMouseEvent(mouseMoved)`，再 `document.getAnimations().forEach(a=>{try{a.finish()}catch(e){}})` 推进，然后读 td computed；截图也在 finish 后拍。`Input.dispatchMouseEvent` 偶发 5s 超时，重试即可。
- `ElMessageBox` 中文：`app.use(ElementPlus,{locale:zhCn})` 后，删除确认按钮应为 `["取消","确定"]`；用 `.el-message-box__btns .el-button` 读文本，点「取消」后若 overlay 停在 `fade-in-linear-leave-from` 是隐藏 tab 过渡冻结，不代表未关闭。
- 新增回归风险：`--el-color-primary-light-*` 暗色混合不仅影响背景，也影响**文字色**。全局扫描 `color: var(--el-color-primary-light-[0-9])`：`/profile` 安全操作按钮 hover 用 light-3，暗色变 `rgb(51,117,185)`（3.85:1）。改 light-N 基色后要同时抽查「light-N 作文字」的 hover 态；亮色 light-1..9 应逐值等于 EP 标准 `#53a8ff…#ecf5ff`。
- 存量缺口（非本修复引入）：404 页暗色下 html/body/#app 背景透明（白画布）+ `#e5eaf3` 文字（1.21:1）。跨页回归若把未知路由纳入，会命中；先查该页是否调用 `themeStore.initTheme()`。
- 证据命名：`evidence/darkrqa-<page>-<light|dark>.png`，正文/hover/展开态加后缀；报告中给出 computed 值与对比度。

## 公开页视觉重构 + 推荐阅读 QA（2026-11-08 实战补充，commit 6601eca）

### 环境与路由

- Vite dev `5174` 直接服务 `/blog`；后端 `8083` 的 SPA 入口是 `/dash/blog`（`/blog` 直连后端会 404）。OG 必须查 `curl /dash/blog/<slug>`，不要用 Vite 页面判断。
- `/` 欢迎页会强制暗色；亮暗截图一律从 `/blog` 起步，`localStorage.theme=light|dark` + reload。
- 30 组截图矩阵：`home|detail|series|tag|archive × 1440/768/390 × light/dark`；全页截图用 `Page.captureScreenshot(captureBeyondViewport, clip=cssContentSize)`，先连发 3 帧 + `document.getAnimations().forEach(a=>a.finish())`，否则首帧图片未绘制、弹层停在过渡起点。Vue DevTools 悬浮球截图前临时 `display:none`（不是产品元素）。

### 视觉 tokens / 布局断言

- 亮：`--bp-bg-page #fafafa`、`--bp-surface #ffffff`、`--bp-text #0a0a0a`、`--bp-line rgba(0,0,0,.08)`、card 16 / cover 18 / pill 999、container 1120、article 720。
- 暗：`#0a0a0a / #141414 / #f5f5f5 / #9ca3af / rgba(255,255,255,.1)`；`html.dark .blog-public` 作用域正确。
- 溢出：`documentElement.scrollWidth == clientWidth`；再扫 `.blog-shell/.detail-container/.article-main/.article-card/.rr-grid/.toc-aside` 的 `scrollWidth > clientWidth`。1440/1024 有滚动条时 clientWidth 会比视口少约 6px，属正常。
- hover：卡片 `translateY(-2px)` + 边框提亮 + shadow；列表行同款。隐藏 tab 会冻结 transition，先 `Input.dispatchMouseEvent(mouseMoved)` 再 `finish()`。
- 微光晕 `.has-glow::before` 在 390/768 仍是 `display:block`（实现未按 spec「仅桌面」关闭）——实测记录，别当成测量误差。

### 首页精选/搜索/分页

- 三种形态用 SQL 切 `featured`：3 篇精选、1 篇精选、0 篇精选；断言标题「精选/FEATURED」vs「最新/LATEST」、卡数、`featured-grid is-grid`、无封面卡 `:not(.has-cover)`。
- 1 篇精选时补位卡也带「精选」label（P2 语义问题）；无封面卡不应有 `.ac-cover`，`height:auto`。
- 搜索空态用 `qqqqqq`（不含常见 2-gram）；`zzzz-no-match` 会命中 ngram 的 `no`/`ch` 属正常。`Docker` 正例应命中标题/摘要/正文。
- 分页断言：12 篇 → 第 2 页 2 条、精选区隐藏、回第 1 页恢复。
- 首屏请求数：`performance.getEntriesByType('resource')` 过滤 `/api/`；当前 4 个（tags/series/featured/articles），重构前 2 个 → +2（spec 目标 ≤+1，FAIL 记录）。
- 分页当前页对比度坑：亮色 `#409EFF` on 9% 主色底 ≈2.46；暗色白字 on `#409EFF` ≈2.78。原因是 `:root.dark .el-pagination .el-pager li.is-active`（0,5,1）压过 `.blog-public .bp-pagination ... is-active`（0,4,1）。断言时直接读 computed color/backgroundColor 并手算对比度。

### 推荐接口 / 详情推荐

- 推荐排序断言：featured 优先；exclude 当前；同标签/同系列补位（造一篇仅同系列、无共享标签且发布时间更旧的文章，验证它仍排在非相关新文章前）；limit=99 需 ≥11 篇候选才能验证上限 10；limit≤0 默认 3；无 exclude 退化；空数据。
- 空数据最稳做法：临时把除当前文章外的 published+public 全置 private，调用接口应 `data:[]`，随即按 ID 恢复（勿用改代码/重启）。
- 详情降级：`Network.setBlockedURLs(['*recommendations*'])` 验证整块隐藏；组件只 `console.warn`，控制台 error 应仍为 0。
- 推荐卡 AX name 会拼接 label+标题，出现标题重复；无显式 aria-label。

### 后台 featured

- 编辑器「推荐」开关 dirty 基线：初次加载无「未保存」；开→出现、关→消失、再开→出现；保存后消失。
- 保存 XHR 抓包：页面内 wrap `XMLHttpRequest.prototype.open/send`，过滤 `/api/admin/blog/articles/<id>`，断言 body 含 `"featured":true`；再用 DB/公开 `featured=1` 双验。
- 管理端列表 VO 的 `featured` 带 `omitempty`，false 时字段缺失；前端 `v-if` 正常，但契约断言要按「true 存在」而不是「字段恒存在」。
- 列表标记：桌面 `.el-table .featured-tag`、移动 `.post-card .featured-tag`。

### 详情回归

- 文末顺序选择器：`.series-nav → .recommend-section → .related-section → .article-footer`（`.series-card` 在正文顶部）。
- 隐藏 tab 下 theme select / EP popover 的 option rect 可能为 0，点击坐标会打空；可改用组件实例 `setupState.handleOptionSelect(option, true)` 验证 v-model+change，再读 `data-theme`/computed。阅读设置的 `el-segmented__item input.click()` 可用。
- TOC 移动抽屉：`aside display:none`、FAB 48×48 aria、抽屉 320px、body 加 `el-popup-parent--hidden`；点目录项关闭并滚动。
- 灯箱用 `img.click()` 走 `.article-main` 委托；`body overflow:hidden`、焦点在关闭按钮、`aria-label=图片预览：…`。
- 私密篇 UI 目前显示接口英文 `not found`（P2 文案）；密码篇 code 6/7/0 + 中文错误提示。
- AI 伴侣：隐藏 tab 下 drawer rect 可能为 0，但 role/aria 与流式问答可用；点击 suggestion 可直接发问，观察 `.message` 与停止按钮状态。

### 临时数据清理（本轮新增表）

除 articles/series/tags/article_tags/views 外，还要清：

- `blog_qa_logs`（详情 AI 问答会写一条，article_id=临时 id）
- `blog_article_versions`（管理端保存会写版本）
- `blog_links`（正文 `[[post:...]]`/`[[wiki:...]]` 可能生成）
- 临时封面放 `static/frontend/public/`，测完删除（含 `dist/` 副本）
- 管理端保存可能按名称新建同义 tag（测试造数 slug 与名称不一致时），按 id/slug 一并清理。

## 阅读控件视觉升级 QA（2026-11-08 实战补充，commit 0cc43b3 + 505c978）

### 主题面板 / 阅读设置

- 主题面板选项清点：`document.querySelectorAll('.theme-option')` 应为 35（内置 4 + 掘金 31）；同时统计 `getComputedStyle(dot).backgroundColor`，0 个回落灰、约 30 个不同色值。色点回落值 `rgb(156,163,175)`（`#9ca3af`）。
- 自定义主题异步圆点（`505c978`）验证优先用 CDP Fetch mock，不写 DB：`Fetch.disable` → 刷事件 → `Fetch.enable` → `goto_url` → 在**同一次 CLI 调用**内轮询 `Fetch.requestPaused`；先采样触发器圆点为灰色，`sleep(2)` 后 `Fetch.fulfillRequest`（body 里塞一条 name「QA 玫瑰」、css 含 `#e11d48` 的主题），再采样应变为 `rgb(225,29,72)`。`Fetch.enable` 不跨 CLI 调用保持，中断拦截会留下一条 `[blog] load themes failed` console.error；撤拦截后干净刷新确认 `__qaErrs=[]`。
- 面板宽度断言：主题面板 390 下应 `x≈16, width≈304`；阅读设置面板当前 `x≈102, width=288`，右边缘恰为 390（贴屏，P2）。用 `getBoundingClientRect()` 同时断言 `right` 与视口差 >0。
- 触发器 ARIA 坑：模板里的 `aria-haspopup="listbox"` 会被 Element Plus `ElPopperTrigger` 移除（role 非 tooltip 时 `ariaHaspopup=undefined` → `removeAttribute`），`aria-expanded` 也不存在；要测 ARIA 弹层语义必须读运行时 DOM，不要只看源码。设置面板的 `role=radiogroup` / `role=radio` + `aria-checked` 是自绘的，正常保留。
- 「Aa」active/open 态：主题触发器有 `.is-open`（光环 + 箭头旋转），Aa 面板打开时无样式变化——按 spec 6.3 逐项断言，别只看 hover。
- A 阶梯视觉尺寸与档位文案：实测字形约 13/15.5/18/20.5px、档位标注 10.5px、移动端触发器 36px / 桌面 32px；spec 写 15/16/18.5/20、11px、同尺寸，属 P2 字面偏差，报告单列。
- 阅读设置基线仍为桌面 17px/31.45px、390 16px/28.8px；四档 15/基线/18.5/20，三档行距 1.65/基线/2.0。恢复默认必须断言 `localStorage.blog_reading === null` + computed 回基线；初始化路径不得写盘，只有显式点击后 key 才出现。
- 暗色次要文字对比度：亮色 `--el-text-color-placeholder` `#909399` 白底约 3.08:1、placeholder `#a8abb2` 约 2.3:1，低于 AA；暗色约 5.75/4.68。判定要读 computed 并手算，不能只看截图。

### 箭头图标化

- `grep -rn '[→←]' static/frontend/src/views/blog static/frontend/src/components/blog` 只允许命中 JS 注释；模板层不得有文本箭头。
- hover 位移：`Input.dispatchMouseEvent(mouseMoved)` 后 `finish()` 过渡，读 SVG `getBoundingClientRect().x` 差值，右 +3 / 左 -3；注意 `ArticleListRow` 是既有的 `-4px → 0` 淡入，不要按 ±3 误判。
- 390 下箭头不得换行/错位；列表行箭头 ≤720 隐藏属既有行为。

### 首屏请求数

- 文章详情首屏业务 API 当前 3 个：`/api/blog/articles/<slug>`、`/api/blog/articles/<slug>/view`、`/api/blog/recommendations?...`；主题面板的 35 个主题来自前端静态数据，不新增首屏请求。统计时用 `performance.getEntriesByType('resource')` 过滤 `/api/`，排除 `/src/api/*` 与 `?t=` 开发资源。

### 数据与状态恢复

- 临时文章/图片清理后要复查 `GET /api/blog/articles/<temp-slug>` 返回 `{"code":3,"msg":"not found"}`；`blog_views` 等衍生表按 article_id 清并复查 0 行。
- 主题相关 localStorage 键：`blog_theme`（全局正文主题）、`blog_reading`（阅读设置）、`theme`（站点亮暗）；测试完恢复快照（本轮为 `theme=dark`、`blog_theme=warm`、`blog_reading=null`），清 `sessionStorage` 的 `blog_access:<slug>`，并 `Emulation.clearDeviceMetricsOverride`。
- 证据命名：`evidence/reader-controls-qa-<area>-<width>-<light|dark>.png`；自定义主题异步场景用 `-before-api` / `-after-api`。

## 复制链接入口 QA（2026-11-08 实战补充，commit 143167b）

- 剪贴板三视口断言：`Browser.grantPermissions(origin, ["clipboardReadWrite","clipboardSanitizedWrite"])`，点击前 hook `navigator.clipboard.writeText` 记录入参，`click_at_xy` 后立即 `navigator.clipboard.readText()`，两者都必须严格等于 `location.href`。共享 Chrome 剪贴板会被并行会话覆盖，必须「即时读 + hook 入参」双断言。
- 成功/失败图标区分读 SVG path 前缀：`Check` 抛勾 path 以 `M406.656 706.944…` 开头，`Link` 链环以 `M715.648 625.152…` 开头；不要只读 class。
- 回退链路注入：`navigator.clipboard.writeText=()=>Promise.reject()` 验证 textarea+`execCommand`；再 `document.execCommand=()=>false` 验证 `is-failed`。hook 原 `execCommand` 记录 `{cmd,ok}`，并断言临时 `textarea` 执行后数量为 0。失败态只允许 `console.warn('[blog] copy link failed')`，`window.__qaErrs` 必须为空。
- 1.6s 复位与连续点击：wrap `window.setTimeout/clearTimeout` 只统计 `ms===1600` 的 set/clear 次数；后台 tab 计时会被整秒节流，按可见 tab 或放宽阈值，别用 wall-clock 卡点。
- 隐藏 tab 重绘坑：`activeElement`/class 已更新但 `Page.captureScreenshot` 与 idle 图 md5 完全相同；截图前 `window.scrollBy(0,1); window.scrollBy(0,-1)` 推一帧再拍，否则「成功态截图」其实是旧帧。可见性用 `Page.bringToFront` + `Emulation.setFocusEmulationEnabled(true)` 恢复（单独 `activate_tab` 可能仍 hidden）。
- 键盘：从 body 起真实 `Input.dispatchKeyEvent` 连按 Tab（本页第 16 次到复制按钮），断言 `:focus-visible` + `outline`；Enter 需 `rawKeyDown → char(text="\r") → keyUp`，Space 同法（char text=" "）。
- 主题/Aa 触发器 ARIA 运行时正常：`aria-haspopup="dialog"`、`aria-expanded` 随开合变化；EP popover 不支持 Escape 关闭，用触发器切换或点外部关闭来验证开合，别把 Escape 当缺陷。
- 阅读偏好测量取 `.article-main .blog-article p`，不要取 `.article-main p`（后者可能命中 `article-header` 摘要段，恒 16px/28px，误判偏好失效）。基线桌面 17px/31.45px，`lg+loose` 为 18.5px/37px。
- 首屏 API 基线（`fetch` + `XMLHttpRequest` 全量 hook）：非系列 4 个（themes/detail/view/recommendations）、系列 5 个（+`articles?series=`）；复制按钮点击新增 0。spec 里的「3 个」是旧口径，别按它判 FAIL。

## 箭头图标化补完 QA（2026-11-08 实战补充，commit 79be4e1）

- 造型判定看 path 而不是 class：`svg.arrow-icon path` 必须为 `M9 18l6-6-6-6`（无横线 chevron）；旧「横线+箭头头」与文本 `→` 同形，老板会判定“没换”。
- 残留 grep：`grep -rn '[→←]' static/frontend/src --include='*.vue' --include='*.js' --include='*.ts'` 的模板层允许命中仅 `views/admin/wiki/GraphPanel.vue` 图关系标签（`A →` / `← A`）与 ECharts tooltip；其余应为注释。`grep -rn 'BlogArrow\|blog-arrow' static/frontend/src` 必须 0。
- hover 断言：右箭头 +3、左箭头 −3，读 computed `matrix(1,0,0,1,±3,0)`；wiki 卡片的位移作用在父级 `.card-arrow`（`getComputedStyle(parent).transform`），不要只读 svg 根误判为 none。
- `pending_review`「去审核」真实数据配方：选已发布公开文章，插 `wiki_sources(kb_id=2, source_type='blog', source_ref_id=<articleId>, status='ingested')` + `wiki_pages(kb_id=2, status='draft', source_refs=[{"sourceId":<sid>}])`；桌面表格与 390 移动卡片都应出现「去审核 ›」。测后硬删。
- wiki 四面板空态配方：临时建 `wiki_kbs`（`visibility='private'`，`scenario` 必须为 `blog` 才渲染博客专属「去博客文章列表」空态），访问 `/admin/wiki?kb=<key>&tab=sources|drafts|pages|graph`。所有 tab 面板都保留在 DOM 中（隐藏面板按钮 rect 为 0），按“可见 rect > 0”定位目标；按钮 `.to-blog-btn` 验证 `centerDelta=0`。
- 版本弹窗的 `.vhd-meta-arrow` 只在两版本标题/摘要不同时出现：临时插 `blog_article_versions`（同 article_id、version 更大、旧 title/summary、任意 content_md），打开「版本」弹窗后默认选中新版本，元信息 diff 才渲染箭头；测后删除。
- public wiki 真空态（`viewState=empty`）用 CDP Fetch mock `/api/wiki/pages` → `{"code":0,"data":{"list":[],"total":0}}` 验证（同一次 CLI 调用内 `drain_events()` 轮询 `Fetch.requestPaused` 并 fulfill，结束 `Fetch.disable`）；搜索空态则用真实无匹配关键词验证，不必 mock。
- 形态对照证据：在页面内 DOM 注入真实 `svg.arrow-icon` 与文本 `→` 并排截图，报告注明“合成对照、不写库”，比单纯描述更能回应“看着没换”的质疑。
- 后台 960 桌面表格「系列」列会被右侧固定操作列遮挡（EP 内部滚动既有行为），页面级 `scrollWidth==clientWidth`，不要误判为箭头导致溢出。

## 侧边阅读进度装饰 QA（2026-11-08 实战补充，commit 72fde09）

- 固定左侧装饰的**断点缝隙**比规格矩阵更容易漏：本页 TOC 侧栏在 1025px 出现，正文首字 x 从 149.2 骤降到 24，而缩小规则只写到 820px，导致 1025–1080px 轨道压字（1050 处头部遮挡约 11×12px）。验收只点名 390/768/1024/1440 时，必须补测断点两侧 ±1 与 1025–1100 连续段；用 `Range.getClientRects()` 按当前 scrollY 取真实字形矩形，不要用固定虫心估算。
- 视觉遮挡 ≠ 命中遮挡：`pointer-events:none` 只能证明点击穿透（`elementFromPoint` 命中文正文），不能证明不遮挡；两者要分别断言。弹层（全宽 AI 抽屉）与小虫矩形相交是正常的，按 z-index/实际绘制判定，不要只比 rect。
- Vue scoped CSS 会给 `@keyframes` 名称加哈希后缀：`getAnimations({subtree:true})` 读到的 `animationName` 是 `rb-star-pop-2f051302`。断言用 `startsWith('rb-star-pop')`，不要全等；CSSTransition 的 `animationName` 为 `null`。完成态星星用 `pause()` + `currentTime = delay + 360ms` 定格取证。
- `Page.captureScreenshot` 的 `clip` 是**文档坐标**：滚动后截局部放大图必须把 `scrollY` 加进 `clip.y`，否则拍到空白/错误区域（本次一度误判“完成态不可见”）。
- dev 模式资源时序缓冲（默认 250 条）会被 Vite 的 `/src/api/*.js` 模块塞满，后发的 recommendations 可能读不到。导航前用 `Page.addScriptToEvaluateOnNewDocument("performance.setResourceTimingBufferSize(3000)")`，统计时排除 `/src/api/`；系列文章详情基线为 5 个 API（themes/detail/series/view/recommendations）。
- 纯展示组件的定时器泄漏要“无自扰”测量：页面内 `setTimeout` 等待会把自己计入。改用 Python `sleep` 夹在 CDP 调用之间，再读 hook 的 `setTimeout/setInterval/requestAnimationFrame` 计数；正常应为 0，滚动监听应恰好 1 个且 `passive=true`。
- 短文章 `max=0`：用 1440×3000 高视口打开真实短文，连续 10 次 `scrollTo` 后断言 progress=0、填充 0%、无 `is-done`、内联 style 无变化；比只看首屏更稳。
- reduced-motion 用 `Emulation.setEmulatedMedia(features=[{name:'prefers-reduced-motion',value:'reduce'}])` 后 **reload**，断言 `.rb-sway/.rb-eyes/.rb-star` 的 `animationName` 为 `none`、花朵静态 `opacity:1`、位置精确；嘴部 `opacity` 过渡可能保留（终值 1），按 spec 只判摆动/眨眼/星星。
- Tab 顺序测试会把焦点推到页尾并滚动页面；之后断言屏幕内面板 rect 前先 `scrollTo(0,0)`，否则会读到负的 y 误判“面板在视口外”。TOC 按钮文本也未必等于目标元素 id，跳跃验证改为断言 `scrollY` 变化量。
- 灯箱回归无正文图片时：向 `.blog-article` 注入 data-URI `img`，走委托点击/关闭，reload 即清除；不写库、不落 `public/`。

## 小书虫 P1 修复复验（2026-11-08 实战补充，commit 3aa795c）

- 断点修复复验要同时验「断点两侧 ±1」和「区间内每个宽度 × 0/50/100% + 100% 动画多帧」；1025 起 TOC 侧栏出现，正文左缘从 149.2 跳到 24，遮挡判定用正文文本节点 `Range.getClientRects()` 的行盒（`pointer-events:none` 只能证明点击穿透，不能证明不遮挡）。
- 小书虫遮挡测量配方：取 `.rb-worm/.rb-rail/.rb-glow/.rb-sway/.rb-svg/.rb-star` 的 rect；文本用 TreeWalker 遍历 `.blog-article` 文本节点 + `Range.getClientRects()`；功能元素 `.article-cover/.toc-aside/.nav-header/.toc-fab/.companion-trigger`；另断言 `scrollWidth-clientWidth===0`。
- 100% 完成态要「9 帧 × ~180ms」覆盖星星动画（star3 延迟 0.4s，总约 1.6s）；`.rb-star` 在 `opacity:0` 时仍能取到几何，报告要区分「几何相交」与「可见」。
- 行盒相交 ≠ 字形被盖：冻结动画（`a.pause(); a.currentTime=1200`）后，隐藏/显示 `.reading-buddy` 同 clip（`scale=2`，clip 用文档坐标 = scrollY + viewport y）截图做像素差分，统计虫体 bbox 内深色字形像素与被改写像素。390 中间档行盒相交但墨迹改写 0，属 P3 观察；1050 修复后墨迹 0。
- 390/768 的中间滚动档（5% 步长）会暴露 0/50/100 采样漏掉的行盒相交：390 在 20/25/60% 有 2.6–3.7px 行盒相交、15% 虫体压封面左缘约 3.4px（存量，非本次修复引入，像素级 0 字形覆盖）。回归报告务必写明「存量 / 本次引入」。
- 断点实时复验：`Emulation.setDeviceMetricsOverride` 来回切 1100↔1101、1024↔1025（不 reload）逐帧采样；该命令偶发把请求宽度报成 +1（1101→innerWidth 1102），精确尺寸断言以 reload 后为准。
- 1025–1100 缩小档规则与 721–820 完全一致（`left:8px; scale(.82); origin left top`），可直接断言 computed `matrix(0.82,...)` + `left:8px` 证明「观感一致」。
- 控制台探针用 `Page.addScriptToEvaluateOnNewDocument` 带幂等 guard（`if(!window.__qaErrs){...}`），否则多次注入会重复包裹 `console.error`。
- 复验证据命名：`evidence/reading-buddy-reverify-<width>-<light|dark>[-zoom|-orig706].png`；本页系列文章首屏 API 基线 5 个，滚动不新增。

## 阅读端三项修复 QA（2026-11-08 实战补充，commit ddb958b + c1bccb9）

- CDP Fetch 拦截封面/图片失败必须同时 `Network.setCacheDisabled=true`：lazy 推荐卡图片会走内存缓存不触发 `@error`，失败态断言假阴（本次暗色详情首测 recFailed=0 复现）；fulfill 404 的请求不出现在 `performance resource entries`，失败态 coverReqs=0 是预期，别当回归。
- CLS 对比必须在机器空闲时测：后台并发 `pnpm build` 会拉长既有 skeleton→正文交换时序，把两条路径共有的加载位移（0–0.072 波动）错记到被测路径（本次 +0.05 假阳性复盘）。layout-shift observer 用 `addScriptToEvaluateOnNewDocument` 每个新文档重置（`buffered:true` 只缓冲脚本执行前条目，跨导航不累计），每组试验用新导航读数；失败占位 vs 成功 img 容器天然差 ~0.75px（378.0 vs 378.75，display:block 行盒 vs flex），CLS 断言允许 ±1px。
- 同一 target 反复 `addScriptToEvaluateOnNewDocument` 会累积：一次 CLI 调用被 API 中断打断时可能注册**截断的探针源**，之后该 target 每次加载都抛 `SyntaxError` 被自家探针捕获，极易误判产品报错——console error 判定前先开全新 tab（无累积注入）对照；污染 tab 直接关闭。
- TOC 高亮「逐位核对」用 100px 步长 × 全程采样（每配置 ~25 位点 × 亮/暗 × 3 宽度 ≈150 位点）比抽查 4 点强；注意判定公式（最后一个 top≤96 的标题）就是 spec 公式本身，属同义反复，必须再用独立语义锚交叉验证：点击落点 88px 附近（64–152 区间）、文末兜底最后一项、切篇后高亮重置为新篇第一项。
- 错误/404/密码态 DOM 里存在隐藏的 `input[type="password"]`（与密码表单同分支模板），守卫类断言用「是否可见」而不是「是否存在」，否则误报。
- H1 去重阈值 0.7 的实测敏感度：Docker 篇两标题 Dice≈0.83 去重；「用 SSE 构建对话接口」0.741、「从零设计一个 Agent 工作流」0.824 这类确有差异的改写也会被去重（spec 裁决接受的取舍），报告里给内容侧列出命中区间即可，不要按缺陷开。
