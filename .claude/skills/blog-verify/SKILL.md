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
