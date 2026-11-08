# 阅读端体验修复批次 独立 QA 报告（2026-11-08）

- QA：`blog-qa-verifier`（独立验收，未改产品代码）
- 工作区：`/home/lemon/orca/workspaces/txing-ai/feat-blog`（worktree，分支 `feat/blog`）
- 依据：`.claude/team/specs/blog-reading-polish.md` §3 验收 1–6；实现 `ddb958b` + `c1bccb9`
- 结论：**PASS（6/6 项通过，0 个 P0/P1/P2 缺陷，3 个 P3 观察项）**

---

## 1. 环境与口径

| 项 | 值 |
|---|---|
| 前端 | `http://127.0.0.1:5174`（Vite dev，进程 cwd=本 worktree，已核实） |
| 后端 | `8083`（`txing-blog-test`，cwd=本 worktree，已核实） |
| 浏览器 | `BU_CDP_URL=127.0.0.1:9223`，独立 `BU_NAME=qa-reading-polish`，Chrome DPR 1 |
| 数据 | 公开已发布文章 13 篇（API 核对），长文 `sse-streaming-chat-api`、短文 `design-system-dark-mode`、Docker 篇 `docker-bushu-rabbitmq-…chajian`（COS 签名封面，实测过期域 404） |
| 主题 | 亮 `theme=light`、暗 `html.dark`（均 reload 后断言）；文章主题 `blog_theme=warm` |
| 假did | 全部用 CDP Fetch 拦截响应实现（不写库、不改原文）；结束均恢复并干净复载确认 |
| 测试态清理 | localStorage 恢复 `theme=dark / blog_theme=warm / blog_reading=null`，`sessionStorage.clear()`，`Emulation.clearDeviceMetricsOverride`；无临时文章/图片/系列落库（本轮零 DB 写） |

工具痕迹说明：QA 中途一次 API 中断把旧 tab 上一个 `addScriptToEvaluateOnNewDocument` 探针源截断，导致该 tab 后续每次加载都报一条 `WINDOWERR: SyntaxError`——已用全新 tab（无累积注入）对照证实 0 error，属测试污染非产品问题；污染 tab 已关闭。

---

## 2. 逐项结论表

| # | 验收项 | 结果 | 关键证据 |
|---|---|---|---|
| 1 | H1 去重（13 篇 + 反例 + 边界） | **PASS** | §3.1；`evidence/reading-polish-qa-h1-*.png` |
| 2 | TOC 粘性 + 高亮（1025/1280/1440 × 亮/暗） | **PASS** | §3.2；`evidence/reading-polish-qa-toc-*.png` |
| 3 | `#app` overflow 移除回归（18 路由 + 慢网） | **PASS** | §3.3 |
| 4 | 封面兜底（首页/详情/推荐/COS 404，亮暗） | **PASS** | §3.4；`evidence/reading-polish-qa-coverfail-*.png` |
| 5 | 小书虫四态守卫 | **PASS** | §3.5 |
| 6 | 整批回归 + build + 请求数 + 宽度矩阵 | **PASS** | §3.6 |

---

## 3. 实际结果 vs 期望结果

### 3.1 验收 1：H1 去重 — PASS

- **13 篇遍历**：每篇 `document h1 == 1` 且 `.blog-article h1 == 0`（Docker 篇从 2→1）；TOC 首项全部为 `toc-item level-2`，与文章标题重复的 TOC 条目 0（逐篇断言 `tocDup==0`）。
- **Docker 篇逐字对比**（单元级，取真实 API `contentMd` 跑 `stripLeadingArticleTitle`）：13/13 篇输出满足 `原md.endsWith(处理后md)` 且被删前缀 = 首行 H1 + 恰一个空行（38 字符：`"# Docker 部署 RabbitMQ：管理界面与延时队列插件一步到位\n\n"`）；正文首段仍为「RabbitMQ 这玩意儿，装起来不算难…」，页面 `firstP` 与之吻合。
- **反例夹具**（Fetch 拦截 `tech-minimal-design` 详情响应，首行替换为 `# 前言`）：该 H1 **保留**，页面 `h1==2`（头部 + 正文），TOC 出现 `前言` 条目（level-1，按既有规则 `display:none`，可见首项仍是「少 ≠ 极简」level-2）。恢复后复载 `h1==1`。截图 `reading-polish-qa-h1-fixture-keep-1440-light.png`。
- **边界（单元级 14 例全过）**：精确匹配去重；`## 标题` 不删；`#标题`（无空格）不删；首行空行/BOM 正确跳过且保留 BOM；CRLF 仅删标题行不吞 `\r`；行内标记 `# **标题**`、尾随 `##` 闭合均识别为重复；短标题对短不同标题（`前言`/`写在前面`）精确匹配不误删；相似夹具（Docker 两标题）Dice=0.831 去重。
- **P3 观察项（阈值权衡，非缺陷）**：阈值 0.7 的改写会命中「用 SSE 构建对话接口」(0.741)、「从零设计一个 Agent 工作流」(0.824) 这类**确有信息差异**的改写标题。与 spec §2.1 裁决一致（Dice ≥ 0.7 且双方 ≥6 字符），是设计取舍；记录供内容侧知悉：这类改写首行也会被展示层去掉。

### 3.2 验收 2：TOC 粘性 + 当前章节高亮 — PASS

- **粘性几何**：1025/1280/1440 × 亮/暗共 6 组配置，全程（0→文末，100px 步长 + 文末兜点，每组 25 个滚动位点，合计 150 位点）`.toc-aside` computed `position: sticky; top: 96px`，几何 y ∈ {120(顶部未触发), 96(粘住)}，无一例越出视口。
- **高亮逐位核对**：每个位点断言「高亮项 = 最后一个 top≤96px 的标题」（spec 公式），150/150 位点误差 0；`is-active` 恰 1 个、`aria-current="location"` 恰 1 个；顶部默认高亮第一项「为什么是 SSE」；滚到底高亮最后一项「结语」。
- **点击落点**：1440 点击 3 个不同条目，目标标题 top = 87.8 / 87.7 / 88.3px（要求 64–152，spec 锚点偏移 88px 精确成立），点击后高亮与 aria 同步。
- **390 抽屉**：FAB 打开后抽屉内 `is-active` 与桌面同步（同为「一个最小实现」），`aria-current` 恰 1；点抽屉项「结语」跳转落点 top=90.8px 且桌面 TOC 同步高亮；抽屉关闭干净（overlay display:none、body 释放 `el-popup-parent--hidden`）。截图 `reading-polish-qa-toc-drawer-390-light.png`。
- **切篇/返回无残留**：SPA 小书虫侧跳→列表→再进文章，进入新篇高亮=新篇第一项、aria 恰 1；离开文章页后 `aria=0`、无 `is-active`；IntersectionObserver 计数 created/disconnected=1/1（离开时 disconnect，重进后 live=1 属当前页正常持有）。
- **level-1 处理**：代码过滤 `item.level !== 1` 后再绑 IO，与反例夹具观察一致（level-1 条目 display:none 不参与高亮）。

### 3.3 验收 3：`#app` overflow 移除回归 — PASS

- **computed overflow**：18 条路由（`/`、`/blog`、长文、短文、`/blog/archive`、`/blog/tags/ai`、`/blog/series/ai-engineering`、`/blog/does-not-exist`、未知路由、`/wiki`、`/wiki/docker`、`/about`、`/chat`、`/assistant`、`/workflow`、`/workflow/1/execute`、`/market`、`/admin`）全部 `#app overflow: visible`，`html/body` 亦 visible。
- **滚动与滚动条**：18/18 逐路由滚到底（scrollY==max）；`overflowX = scrollWidth-clientWidth = 0`；无幻影滚动条（`app.clientWidth==appOffsetWidth`）；且对 `#app` 直接赋 `scrollTop=100` 全部不可滚（证明它不再是 scrollport）。
- **首屏加载中 / 慢网抽测**：`/blog` 在 `latency=600ms、download=60kbps` 下按 250ms 采样 14 帧，全程 `overflow: visible`、无横向溢出、`appClientW==appOffsetW`。
- **后台**：浏览器无登录态，`/admin` 被路由守卫重定向到 `/`（记录为未实机覆盖）；代码证据：`AdminLayout.vue` 自带滚动容器 `.main { height: calc(100vh - 60px); overflow-y: auto }`（且 `.layout-container` 自身 `overflow:hidden`），滚动不依赖 `#app`，理论上不受本批影响。
- **控制台**：博客/wiki/about/404 等全部 0 error；`/workflow` 未登录有一条既有 `Load workflows error: 请先登录`（`api/auth.js handle401Error` 存量行为，与博客批次无关，不计入博客 journey 的 0 error 判定）。

### 3.4 验收 4：封面兜底 — PASS

- **失败态注入**（CDP Fetch 对 `*covers/*` 与 `*static.ai.txing.vip*` 一律 404；复测时 `Network.setCacheDisabled=true` 保证 lazy 推荐图也真实发请求）：
  - 首页：8/8 卡片进入失败态，`img` 0 个、`.ac-cover-fallback` 8 个、`[alt]` 0 个（无 alt 文本）；亮色占位 `radial/linear-gradient` 主色染（`color(srgb 0.251 0.620 1 / 0.18)` 叠 `#f4f4f5` 底）、暗色 0.24 透明度叠 `#1b1b1c` 底，亮暗可辨。截图 home-1440-light/dark。
  - 详情头部：失败占位 `.article-cover-fallback` 378px（同 1200/630 比例），无破图、无 alt；亮暗样式同上。截图 detail-1440-light/dark。
  - 详情推荐：3/3 推荐卡失败占位，高度 125.1px 与成功态逐像素一致。截图 recommend-1440-dark（暗色下 3/3 失败态）。
  - Docker 篇（真实过期 COS URL）：头部同样占位，推荐区 2/3 失败（另一篇无封面），无破图。截图 docker-1440-light。
- **CLS 定位（本次重点复核）**：见 §4 P3-1。结论：封面兜底本身 **CLS 0**——空闲机器上失败路径 3/3 次试验 CLS=0；容器高失败 378.0 vs 成功 378.75（0.75px，img 行盒 vs flex 容器之差，P3-2）。此前测得的 +0.05 复现为**测量期 CPU 争用假象**（当时后台同时在跑 `pnpm build`，把两条路径共有的既有 skeleton→正文交换位移错记到失败路径），见 §4 P3-1 量化。
- **恢复正常**：撤拦截后干净复载，7 张正常封面 `naturalWidth=286` 全部显示、失败态 0；`coverReqs` 正常态 1（头部封面；推荐卡 lazy 未滚动时不发）、失败态 0（fulfill 404 不产生 resource entry，非请求丢失）。

### 3.5 验收 5：小书虫守卫 — PASS

| 状态 | 注入方式 | `.reading-buddy` 数量 | 期望 | 结果 |
|---|---|---|---|---|
| 文章不存在 | 访问 `/blog/does-not-exist` | 0 | 0 | PASS |
| 需要密码 | Fetch fulfill 详情接口 `{"code":6}` | 0 | 0 | PASS |
| 加载失败 | Fetch fulfill 详情接口 HTTP 500 | 0 | 0 | PASS |
| 正常文章 | 直接访问 | 1 | 1 | PASS |

- 错误/密码态页面文案正确（「文章不存在或已被移除」「这篇文章需要访问密码」「加载文章失败，请稍后重试」）。
- 50% 精度不回归：scrollY=1161/max=2322 时 `.rb-rail-fill` height 与 `.rb-worm` top 均为 `49.9914%`（理论 49.99%，与修复前同款计算）。

### 3.6 验收 6：整批回归 — PASS

- **共享链接复制**：hook `clipboard.writeText` + 即时 `readText()` 双断言，均严格等于 `location.href`；按钮 `is-copied` + aria「链接已复制」。
- **主题/Aa 面板**：主题面板 35 个选项、2 分组正常弹出；Aa 面板 2 个 radiogroup / 7 个 radio 正常。
- **TOC 抽屉**：见 §3.2。
- **灯箱**：注入测试图点击开灯箱（body overflow:hidden、图片正确），关闭按钮正常关。
- **系列卡/上下篇**：首篇仅「下一篇」，中间篇「上一篇/下一篇」且「第 1/5、第 3/5」索引正确。
- **暗色**：`html.dark` 下页面底 `rgb(10,10,10)`、正文白字、封面兜底/TOC/面板均正常（各节已分述）。
- **移动导航抽屉**：390 下汉堡开合 aria-expanded 正确、8 个导航项、body 弹层锁正常。
- **控制台 0 error**：博客全 journey（含 404、密码、失败态）0 error（工具污染单列 §1）。
- **首屏请求数**：首页 4（tags/articles×2/series）、详情 5（themes/detail/series 列表/view/recommendations）= 既有基线，本批 0 新增。
- **横向滚动**：390/768/1024/1025/1440 × 6 页面（home/长文/wiki/wiki 详情/archive/about）= 30 组全 0 横向溢出。
- **构建**：`cd static/frontend && pnpm build` 退出码 0（35.6s，仅既有的 chunk 体积警告）。

### 3.7 验收 7（任务附加）：性能 / 清理 — PASS

- **代码核对**：文章页 scroll 监听仍只有 1 处（`Detail.vue:1068` 既有 `updateProgress, {passive:true}`）；高亮同步 `syncActiveHeading()` 复用该监听 + IO 回调，未新增 scroll 监听。
- **快速甩动**：60 步全幅滚动 burst 脚本耗时 0.9ms；200 次 scroll 事件派发共 2ms（≈10µs/次）；Performance.getMetrics TaskDuration 增量 7.1ms——无主线程长阻塞。
- **无定时器累积**：hook `setTimeout/setInterval/rAF`，滚动全程计数 0/0/0。
- **SPA 往返**：IO created/disconnected 平衡（离开即 disconnect），重进后 live=1 属当前页正常持有；无 observer/定时器累积迹象。

---

## 4. 缺陷清单

### P0 / P1 / P2

无。

### P3

| # | 描述 | 量化 / 复现 | 判定 |
|---|---|---|---|
| P3-1 | **失败态 CLS「+0.05」为测量假象**：首次测量（后台并发跑 `pnpm build` 时）失败路径 CLS 0.1224 vs 正常 0.0721；空闲机器复测失败路径 3/3 次 CLS=0，正常路径 0–0.0721（波动本身来自**既有的** el-skeleton→正文交换时序竞态，两条路径共有、与本批无关） | 复现：失败态拦截 + `Network.setCacheDisabled` + 空闲机器 → CLS 0；CPU 争用时复测即现 0.12 | 观察项：失败占位是一次性布局建立，无破图/无 alt/容器高度稳定（378.0 vs 378.75，见 P3-2）。不修 |
| P3-2 | 封面失败占位容器与成功 img 高差 0.75px（378.0 vs 378.75） | `.article-cover-wrap` 高度对比；来源是 `display:block img`（SVG 行盒）与 `flex` 容器的基线差 | 亚像素，CLS 无感；如要求逐像素一致可给 `.article-cover` 也设 `aspect-ratio:1200/630`。不修 |
| P3-3 | 相似去重阈值 0.7 会吞掉「确有差异」的改写标题（如「用 SSE 构建对话接口」Dice 0.741、「从零设计一个 Agent 工作流」0.824） | 单元级 Dice 计算，见 §3.1 | spec §2.1 明示裁决接受该取舍；记录供内容侧知悉，不动代码 |

### 未覆盖项

1. **后台 `/admin` 及子页实机滚动**：浏览器无登录态，路由守卫重定向到 `/`；已用代码证据（`AdminLayout.vue` `.main{overflow-y:auto}` 独立滚动容器，不依赖 `#app`）佐证不受影响，待有登录态会话补实机复验。
2. `/workflow` 未登录报错为存量行为，不在本批范围（已记录）。

---

## 5. 证据路径

- 截图（12 张）：`.claude/team/reports/evidence/reading-polish-qa-*.png`
  - H1：`h1-docker-1440-light.png`（Docker 去重后）、`h1-fixture-keep-1440-light.png`（反例 H1 保留）
  - TOC：`toc-sticky-1440-light/dark.png`、`toc-sticky-1025-light.png`、`toc-drawer-390-light.png`
  - 封面：`coverfail-home-1440-light/dark.png`、`coverfail-detail-1440-light/dark.png`、`coverfail-recommend-1440-dark.png`、`coverfail-docker-1440-light.png`
- 数据/命令输出：本文各节内联（13 篇遍历表、150 位点 sweep、18 路由矩阵、30 组宽度矩阵、CLS 试验分布、四态守卫表、请求计数）。
- 单元级夹具：`stripLeadingArticleTitle` 14 例边界 + 13 篇真实 `contentMd` 逐字节对比（Node 直跑源码函数，临时脚本在 `/tmp/qa-h1/`，不入库）。

## 6. 变更记录

| 日期 | 变更 |
|---|---|
| 2026-11-08 | 独立 QA 完成：6/6 PASS，3 个 P3 观察项，无产品代码改动；环境已恢复。 |
