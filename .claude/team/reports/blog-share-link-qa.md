# QA 报告：文章「复制链接」入口

> QA：`blog-qa-verifier`；日期：2026-11-08
> 实施提交：`143167b`（feat(blog): 文章复制链接入口）
> Spec：`.claude/team/specs/blog-share-link.md` 第 3 节
> 结论：**通过**（6 条验收全部 PASS；P0 0 / P1 0 / P2 0）

## 结论

- 复制、失败回退、响应式、键盘、回归、构建六类验收全部通过；未发现 P0/P1/P2 缺陷。
- 统计：**PASS 6 / FAIL 0**；**P0 0 / P1 0 / P2 0**。
- 一条「基线口径」观察（非缺陷）：任务预期首屏 3 个 API，实测非系列文章 4 个、系列文章 5 个（多出既有的 `/api/blog/themes` 与系列列表请求）；复制链接按钮本身 **+0 请求**，且 `143167b` diff 无任何网络代码，属既有功能基线，不是本次引入。

## 环境

| 项 | 值 |
|---|---|
| 后端 | `127.0.0.1:8083`（feat-blog 工作区，`143167b`） |
| 前端 | Vite `http://127.0.0.1:5174`（`VITE_PROXY_TARGET=http://localhost:8083`） |
| 浏览器 | Windows Chrome 156，CDP `http://127.0.0.1:9223`（browser-use，`BU_CDP_URL`/`BU_NAME=qa-share1`） |
| 数据库 | MySQL `txing_ai`（127.0.0.1:3306） |
| 文章 | `sse-streaming-chat-api`（系列 `ai-engineering`，第 1/5 篇）；另用非系列篇 `docker-bushu-…` 核对首屏请求 |
| 构建 | `pnpm build` 通过，38.62s（仅既有 chunk >500kB 警告） |

## 测试数据与恢复

- 未造临时文章、未改业务数据。仅对真实文章做只读/点击验证。
- `recordView` 每次加载都会 POST，但按 `(article_id, ip_hash, viewed_date)` 去重：`blog_views` 中 `article_id=920027` 仍为 1 行（`2026-11-08 13:24`，QA 前），文章 `views=327` 未变；`blog_qa_logs` 0 行，`blog_article_versions` 1 行（QA 前既有）。
- localStorage 已恢复 QA 前快照：`theme=dark`、`blog_theme=warm`、`blog_reading=null`、`sessionStorage` 为空；CDP `Emulation` 视口仿真已 `clearDeviceMetricsOverride`。
- 恢复后复验：`html.dark` 生效、按钮 `title/aria-label=复制链接`、控制台 error `[]`。

## 逐项验收结果（对照 spec 第 3 节）

### 验收 #1：复制内容与成功反馈 — PASS

| 视口 | 剪贴板 == `location.href` | 成功态 | 复位 |
|---|---|---|---|
| 1440 | 一致 `http://127.0.0.1:5174/blog/sse-streaming-chat-api` | `is-copied` + Check 图标（path `M406.656 706.944…`）+ `title/aria-label=链接已复制` | 1.6s 后回 Link（path `M715.648 625.152…`）+ `复制链接` |
| 768 | 一致 | 同上 | 同上 |
| 390 | 一致 | 同上 | 同上 |

- 双重断言：点击前 hook `navigator.clipboard.writeText` 记录入参 == `location.href`；点击后立即 `navigator.clipboard.readText()` 严格相等。
- 连续点击计时器重置：1.6s 内点两次，统计到 `setTimeout(1600)` 2 次、`clearTimeout` 2 次（旧 timer 被清理后才起新 timer），1.7s 后回到 idle。
- 证据：`share-link-qa-1440-light.png`、`share-link-qa-1440-copied.png`、`share-link-qa-768-light.png`、`share-link-qa-390-light.png`、`share-link-qa-390-dark.png`。

### 验收 #2：回退与失败 — PASS

- **writeText reject**（注入 `navigator.clipboard.writeText = () => Promise.reject(...)`）：`document.execCommand('copy')` 被调用且返回 `true`（hook 记录 `{"cmd":"copy","ok":true}`），剪贴板更新为文章 URL；临时 `textarea` 执行后残留 0 个；控制台新增 error 0、warn 0。
- **execCommand 返回 false**：按钮进入 `is-failed`，`title=复制失败`，图标保持 Link；`console.warn('[blog] copy link failed')` 仅 1 条，error 0；1.6s 后复位为 `复制链接`。
- 证据：`share-link-qa-1440-failed.png`。

### 验收 #3：响应式与亮暗可辨 — PASS

| 视口 | 按钮尺寸 | 工具簇同一行 | 工具簇 scroll/client | 文档 scroll/client | header overflow |
|---|---|---|---|---|---|
| 375 | 36 | 是（子元素 y 全 130.4） | 338/338 | 370/370 | 0 |
| 390 | 36 | 是（130.4） | 353/353 | 385/385 | 0 |
| 768 | 32 | 是（120） | 178/178 | 762/762 | 0 |
| 1024 | 32 | 是（120） | 178/178 | 1018/1018 | 0 |
| 1440 | 32 | 是（120） | 178/178 | 1434/1434 | 0 |

- 尺寸符合「桌面 32 / ≤720 36」；`flex-wrap` 虽为 `wrap`，但各视口子元素同一基线、无换行、无横向滚动。
- 图标对比度估值：亮色 `#5b6270` on 约 `#fdfdfd` ≈ **6.0:1**；暗色 `#9ca3af` on 约 `#0d0d0d` ≈ **7.7:1**；成功态 `#15803d` on 约 `#f2f7f2` ≈ 4.5:1；失败态 `#b91c1c` ≈ 5.7:1——均 ≥3:1（图标）/接近或超过 4.5:1（文字色仅用于图标）。
- 证据：`share-link-qa-390-light.png`、`share-link-qa-390-dark.png`、`share-link-qa-768-light.png`、`share-link-qa-768-dark.png`、`share-link-qa-1024-light.png`、`share-link-qa-1440-dark.png`。

### 验收 #4：键盘可达 — PASS

- 从 body 起用真实 `Input.dispatchKeyEvent` 连按 Tab，第 16 次聚焦到 `button.reader-share-btn`（前三枚工具控件依次为正文主题 → 阅读设置 → 复制链接）。
- `document.activeElement.matches(':focus-visible') === true`；`outline: solid 1.6px rgb(64,158,255)`，`outline-offset: 1.6px`。
- Enter（rawKeyDown + char + keyUp）与 Space 均触发复制，状态 `is-copied`、剪贴板 == `location.href`。
- 证据：`share-link-qa-1440-focus.png`。

### 验收 #5：回归 — PASS

- 主题胶囊：点击打开，面板可见、`theme-option` 数量 35；触发按钮运行时 `aria-haspopup="dialog"`、`aria-expanded` 随开合 `false→true`；弹层 `role="dialog"`。选择「极简」后 `blog_theme=minimal`、触发器名称变「极简」、面板收起。
- Aa 面板：打开后 2 个 `role=radiogroup`、7 个 `role=radio`；`aria-haspopup="dialog"`、`aria-expanded` 正常。390 下面板左右留边：主题面板 `x=28.8 / right=307.2`，阅读设置 `x=93.8 / right=356.2`（右留边 33.8px），均不贴屏。
- 开合方式：点触发器切换、点另一枚工具按钮会关闭前一个弹层；Escape 不关闭属 Element Plus popover 既有行为（非本次引入，不影响「开合正常」）。
- 正文偏好：选「大 + 宽松」后 `.blog-article p` = **18.5px / 37px**，`blog_reading={"fs":"lg","lh":"loose"}`；点「恢复默认」后回到基线 **17px / 31.45px**、`blog_reading=null`、`.article-main` 内联 style 清空。主题切换（warm→minimal）同样生效。
- 首屏请求（hook `fetch` + `XMLHttpRequest` 全量记录）：
  - 非系列文章：`themes` + `detail` + `POST /view` + `recommendations` = **4**；
  - 系列文章（本篇）：再加 `articles?...series=ai-engineering` = **5**；
  - 点击复制链接前后均为 5 → **分享功能新增请求 0**；`143167b` diff 无网络代码。
  - 与任务文本「3 个」的差异来自既有的 `/api/blog/themes`（自定义主题）与系列列表请求，非本次引入。
- 控制台：干净刷新后 `window.__qaErrs=[]`（0 error）；warn 7 条均为既有项（Vue Router 路由命名、EP `type.text` 弃用、analytics 未配置），不属本次功能。

### 验收 #6：构建 — PASS

- `cd static/frontend && pnpm build` → `✓ built in 38.62s`；仅既有 chunk 体积警告，无新增错误。

## 缺陷清单（按严重级）

无。

- **P0**：0
- **P1**：0
- **P2**：0

### 观察项（不计缺陷，不阻塞）

1. **首屏请求基线口径**：任务/spec 文本写「详情/view/推荐 3 个」，实测非系列 4、系列 5（多 `/api/blog/themes` 与系列列表）。分享按钮新增请求 0，且本次 diff 无网络代码。建议后续把 spec 的基线数字更新为「非系列 4 / 系列 5」，避免误判。
2. **Escape 不关 Element Plus popover**：主题/Aa 弹层可用触发器切换或点击外部关闭，Escape 不关闭。属 EP 既有交互，非本功能缺陷。

## 环境限制（非产品问题）

- 共享 Chrome 的 tab 常处于 `visibilityState=hidden`，`activate_tab()` 单独调用不足以恢复；本次用 `Page.bringToFront` + `Emulation.setFocusEmulationEnabled(true)` 才得到 `visible`/`hasFocus`（剪贴板读写与真实键盘事件依赖用户激活）。
- 隐藏/离屏 tab 下**持续 DOM 变化不会自动重绘**：点击后按钮已变 `is-copied`，但 `Page.captureScreenshot` 与 idle 截图 md5 完全相同；截图前执行 `window.scrollBy(0,1); window.scrollBy(0,-1)` 轻推后 md5 才变化。截图断言必须「先推帧再拍」，不要以截图相同判定状态未变。
- 剪贴板被并行会话共享：本次同时用「hook `writeText` 入参」+「点击后立即 `readText()`」双重断言；通过 `Browser.grantPermissions(clipboardReadWrite, clipboardSanitizedWrite)` 授权。
- `Emulation.setDeviceMetricsOverride` 不派发 matchMedia change，响应式走「改宽 → reload → 静态断言」；390 下真实 resize 行为未涉及本次功能。
- 测量阅读偏好时不要取 `.article-main p`：它可能命中 `article-header` 的摘要段落（16px/28px，不受偏好影响）；应取 `.article-main .blog-article p`。

## 证据

目录：`.claude/team/reports/evidence/`

- `share-link-qa-1440-light.png`（亮色 idle）
- `share-link-qa-1440-copied.png`（亮色成功态：绿色对勾 + 描边）
- `share-link-qa-1440-failed.png`（亮色失败态：红色链接图标 + 复制失败）
- `share-link-qa-1440-focus.png`（键盘 focus-visible 轮廓）
- `share-link-qa-1440-dark.png`（暗色 idle）
- `share-link-qa-768-light.png` / `share-link-qa-768-dark.png`
- `share-link-qa-1024-light.png`
- `share-link-qa-390-light.png` / `share-link-qa-390-dark.png`
