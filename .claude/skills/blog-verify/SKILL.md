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
