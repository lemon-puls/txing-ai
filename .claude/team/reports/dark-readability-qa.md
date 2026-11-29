# 暗色可读性修复 QA（commit `fcc1dd4`）

> 结论：**通过**。spec 第 4 节 7 条验收全部 PASS，未发现本次提交引入的 P0/P1 回退。
> 另报告 1 项**存量** P2（404 页暗色白底浅字，非本次改动引入）与 1 项本次改动带来的 **P2 hover 边缘回退**（`/profile` 安全操作按钮 hover 用 `--el-color-primary-light-3` 作文字色，暗色下 3.85:1）。
> 对象：`fcc1dd4 fix: 暗色可读性——主题正文、控制台硬编码、主色浅阶与语义按钮`
> 范围：5 个源文件（`Detail.vue`、`admin/dashboard/index.vue`、`stores/theme.js`、`styles/dark.scss`、`main.js`）→ 亮/暗两轮、10 个关键页 + 额外抽查页。
> 日期：2026-11-08

---

## 1. 环境与命令

| 项 | 值 |
|---|---|
| 工作目录 | `/home/lemon/orca/workspaces/txing-ai/feat-blog` |
| HEAD | `fcc1dd4` |
| 后端 | `/tmp/txing-blog-test -port 8083`（pid 1028555） |
| 前端 | Vite `http://localhost:5174`（`VITE_PROXY_TARGET=http://localhost:8083`） |
| 浏览器 | Chrome 156 / CDP `http://127.0.0.1:9223`；`BU_NAME=darkrqa`；独立 tab |
| 登录态 | 管理员 `userId=2 / lemon / role=1`；HS256（`jwt_secret=123456`，`iss=txing-ai`），写入 `token`/`refreshToken`/`user-store` |
| 视口 | 桌面 1440×900（移动快检 390×844） |
| 亮/暗 | `localStorage.theme=light|dark` + reload；验证亮色时不进 `/`（欢迎页强制暗色） |
| 控制台探针 | `Page.addScriptToEvaluateOnNewDocument` 收集 `console.error` / `unhandledrejection` / `window.onerror` |
| 对比度 | WCAG 相对亮度公式；背景按祖先 `background-color` 逐层 alpha 合成 |

构建（自跑）：

| 命令 | 结果 |
|---|---|
| `go build ./...` | exit 0 |
| `cd static/frontend && pnpm build` | exit 0，`✓ built in 37.70s`；仅既有大 chunk warning |

---

## 2. 验收总表（spec 第 4 节 7 条）

| # | 验收项 | 结果 | 关键数值 |
|---|---|---|---|
| 1 | 文章 8 暗色正文/列表/引用/表格/行内代码可读；标题/链接保留主题色；亮色基线不变 | **PASS** | p/li 15.26、行内 code 12.41、thead 12.41、blockquote 11.42、strong/em 15.26；h2/a `#4dd0e1` 10.02；亮色 p `rgb(43,43,43)`、h2/a `rgb(77,208,225)`、code `rgb(38,198,218)` |
| 2 | 后台控制台暗色可读（统计卡/标题/标签/分段选择器）；亮色不变 | **PASS** | 暗：标签/说明 7.56、数值/区块标题 18.42、分段未选 6.15、选中 6.63、表头 6.15、图表文字 7.56；亮：基线逐值一致 |
| 3 | 暗色 plain primary 可辨；danger plain 保持红；success/warning/info 保留；亮色 plain primary 仍 `#ecf5ff` 底 + `#409EFF` 字 | **PASS** | 暗：添加映射规则/添加目标模型/添加条件/导出 md 5.80；已编译禁用 6.15；danger plain 5.61；success 7.05、warning 7.18、info 5.24；亮：`rgb(236,245,255)` + `rgb(64,158,255)` |
| 4 | 暗色表格 hover 有可见反馈；亮色 hover 仍 `#f5f7fa` | **PASS** | 暗 td `rgb(38,39,39)`（`#262727`）；亮 td `rgb(245,247,250)`（`#f5f7fa`） |
| 5 | `ElMessageBox` 按钮为中文「取消/确定」 | **PASS** | 知识库源删除确认：`["取消","确定"]` |
| 6 | 换主色 + 亮/暗往返后 light-* 正确重算、无残留；刷新保持 | **PASS** | `#67C23A`：亮 light-9 `240,249,235`；暗 `28,37,24`；往返回亮 `240,249,235`；reload 后主色与 light-9 均保持 |
| 7 | 10 页亮/暗回归、console 0 error、无横向溢出、`pnpm build` 通过 | **PASS** | 10 页 × 2 主题：`errs=0`、`docOverflow=0`、`.main` overflow 0；构建 exit 0 |
| 8 | P1-3 全局影响：暗色 light-* 背景组件无新“过深/看不清”；亮色 light-* 完全不变 | **PASS（1 项 P2 边缘）** | 亮色 light-1..9 与 EP 标准值逐值一致；聊天页 0 低对比、wiki tag 5.80/7.05/7.18；另见 P2-1（`/profile` hover 文字 light-3 3.85） |

---

## 3. 逐项证据

### 3.1 文章 8（`jj-channing-cyan`）暗色正文

页面：`/blog/docker-bushu-rabbitmq-bingqiyongguanlijiemianyuyanshiduiliechajian`，`html.dark` 生效，`--el-bg-color=#141414`。

| 元素 | computed color | 有效背景 | 对比度 | 期望 |
|---|---|---|---|---|
| `p` | `rgb(229,234,243)` | `rgb(20,20,20)` | **15.26** | ≥4.5 PASS |
| `li` | `rgb(229,234,243)` | `rgb(20,20,20)` | **15.26** | PASS |
| 行内 `p code` / `li code` | `rgb(229,234,243)` | `rgb(38,39,39)` | **12.41** | PASS |
| `thead` | `rgb(229,234,243)` | `rgb(38,39,39)` | **12.41** | PASS |
| `th` | `rgb(229,234,243)` | `rgb(36,37,37)` | **12.73** | PASS |
| `td` | `rgb(229,234,243)` | `rgb(20,20,20)` | **15.26** | PASS |
| `blockquote` | `rgb(229,234,243)` | `rgb(29,48,51)`（主题深青底） | **11.42** | PASS |
| `strong` / `em` | `rgb(229,234,243)` | `rgb(20,20,20)` | **15.26** | PASS |
| `h2` | `rgb(77,208,225)`（保留 `#4dd0e1`） | `rgb(20,20,20)` | **10.02** | 保留主题色 PASS |
| `a` | `rgb(77,208,225)`（保留 `#4dd0e1`） | `rgb(20,20,20)` | **10.02** | 保留主题色 PASS |
| 表格/单元格边框 | — | — | `#363637`（`--el-border-color-light`） | PASS |
| `pre code` | 主题高亮（白底深字） | 白底 | 14.67 | 非目标，保持原样 |

说明：文章 8 的 Markdown 不含表格/引用/strong/em，`td/th/thead/blockquote/strong/em` 通过**运行时在 `.blog-article` 内注入同结构节点**验证 CSS 规则（未写库、未造数，reload 即清除）。截图 `darkrqa-article8-dark-body.png` 为真实正文。

亮色基线（同页、同选择器）：

| 元素 | 实测 | 基线（`fcc1dd4^`） | 结论 |
|---|---|---|---|
| `p` | `rgb(43,43,43)` | `rgb(43,43,43)` | 一致 |
| `li` | `rgb(89,89,89)` | `rgb(89,89,89)` | 一致 |
| `h2` / `a` | `rgb(77,208,225)` | `rgb(77,208,225)` | 一致 |
| `p code` / `li code` | `rgb(38,198,218)` | `rgb(38,198,218)` | 一致 |

「逐像素不变」以 computed 值逐项对齐基线；新增规则全部限定在 `html.dark` 前缀下。

### 3.2 后台控制台（`/admin`）

暗色（`html.dark .dashboard-container` 局部色板生效）：

| 项 | computed | 背景 | 对比度 |
|---|---|---|---|
| 统计标签 `.stat-top .title` | `rgb(163,166,173)` | `#141414` | **7.56** |
| 说明 `.note` / `.header-note` | `rgb(163,166,173)` | `#141414` | **7.56** |
| 数值 `.card-content .value` | `rgb(255,255,255)` | `#141414` | **18.42** |
| 区块标题 `.card-header > span:first-child` | `rgb(255,255,255)` | `#141414` | **18.42** |
| 分段容器 `.el-radio-group` | 文字 `rgb(163,166,173)` | `#262727` | **6.15** |
| 分段选中项 | `rgb(64,158,255)` | `#141414` | **6.63** |
| 表头 | `rgb(163,166,173)` | `#262727` | **6.15** |
| 图表文字（legend/axisLabel） | `#a3a6ad` | `#141414` | **7.56** |
| 图表网格线 | `#2b2b2b` | `#141414` | 装饰线，无需 4.5 |
| 饼图扇区描边 | `#141414` | — | 与卡片底一致 |

亮色基线（逐值一致）：

| 项 | 实测 | 期望基线 |
|---|---|---|
| `--dash-title` / 数值 / 区块标题 | `#1f1f1f` / `rgb(31,31,31)` | `rgb(31,31,31)` |
| `--dash-label` / 表头字 | `#52514e` / `rgb(82,81,78)` | `rgb(82,81,78)` |
| `--dash-note` | `#8a8984` / `rgb(138,137,132)` | `rgb(138,137,132)` |
| 分段容器 / 选中项 | `rgb(242,243,245)` / `rgb(255,255,255)` | `#f2f3f5` / `#fff` |
| 表头底 | `rgb(250,250,250)` | `#fafafa` |
| 图表文字 / 网格 / 扇区描边 | `#52514e` / `#ececec` / `#ffffff` | 与改前一致 |

图表由 canvas 绘制且当前数据集为空（「暂无数据」），grid/axis 颜色通过读取 dashboard 组件 setup 的 computed（`chartTextColor` / `chartGridColor` / `chartSliceBorder`）验证；饼图 legend 与深色描边另有截图。实时切换主题后 computed 从 `#52514e/#ececec` 变为 `#a3a6ad/#2b2b2b`，响应式正常。

### 3.3 plain / 语义按钮（暗色）

| 按钮 | computed color | 背景 | 对比度 | 结论 |
|---|---|---|---|---|
| 渠道「添加映射规则」 | `rgb(64,158,255)` | `rgb(24,34,43)` | **5.80** | PASS（原 1.10） |
| 渠道「添加目标模型」 | `rgb(64,158,255)` | `rgb(24,34,43)` | **5.80** | PASS |
| 渠道「添加条件」 | `rgb(64,158,255)` | `rgb(24,34,43)` | **5.80** | PASS |
| 知识库「导出 md」 | `rgb(64,158,255)` | `rgb(24,34,43)` | **5.80** | PASS |
| 知识库「已编译」（disabled） | `rgb(163,166,173)` | `rgb(38,39,39)` | **6.15** | PASS |
| danger plain「删除」 | `rgb(245,108,108)` | `rgb(42,29,29)` | **5.61** | 保持红 PASS |
| success plain（注入验证） | `rgb(103,194,58)` | `rgb(28,37,24)` | **7.05** | 语义色保留 |
| warning plain（注入验证） | `rgb(230,162,60)` | `rgb(41,34,24)` | **7.18** | 语义色保留 |
| info plain（注入验证） | `rgb(144,147,153)` | `rgb(32,33,33)` | **5.24** | 语义色保留 |

语义变量实测：success `#67c23a`、warning `#e6a23c`、info `#909399`、danger `#f56c6c`、primary `#409EFF`。

亮色 plain primary（未受 `:root.dark` 规则影响）：

| 按钮 | 实测 |
|---|---|
| 「导出 md」 | `color rgb(64,158,255)` / `bg rgb(236,245,255)`（`#409EFF` / `#ecf5ff`） |
| 「已编译」（disabled） | `color rgb(160,207,255)` / `bg rgb(236,245,255)`（EP 既有禁用态，未变） |

### 3.4 表格 hover

| 主题 | 页面/表 | td 背景 | 判定 |
|---|---|---|---|
| 暗 | `/admin/users`（fixed right 列） | `rgb(38,39,39)`（`#262727`），`tr:matches(:hover)=true` | 有可见反馈 PASS |
| 暗 | `/admin/blog` | `rgb(38,39,39)` | PASS |
| 亮 | `/admin/wiki` 草稿审核表（`el-table--enable-row-hover`） | `rgb(245,247,250)`（`#f5f7fa`） | PASS |

说明：含 `fixed="right"` 列的表格（`/admin/users`、`/admin/blog`）EP 不添加 `el-table--enable-row-hover`，**亮色本来就没有行 hover**（存量行为，与本次提交无关）；本次新增的暗色 `tr:hover > td` 高权重规则让这些表在暗色下也有 hover 反馈。亮色 hover 在 EP 启用行 hover 的表上仍为 `#f5f7fa`，未变。

### 3.5 ElMessageBox 本地化

- `/admin/wiki` 源管理 → 删除 → 确认框标题「提示」、正文「确认删除源「…」？…」、按钮 **`["取消","确定"]`**。
- 点击「取消」关闭；未执行删除（数据库无变更）。

### 3.6 主题色切换（`#67C23A`）

| 步骤 | primary | light-9 | 期望 | 结果 |
|---|---|---|---|---|
| 亮色设置 `#67C23A` | `#67C23A` | `rgba(240,249,235,1)` | 240,249,235 | PASS |
| 切暗 | `#67C23A` | `rgba(28,37,24,1)` | 28,37,24 | PASS |
| 切回亮 | `#67C23A` | `rgba(240,249,235,1)` | 无残留 | PASS |
| reload（亮） | `#67C23A` | `rgba(240,249,235,1)` | 保持 | PASS |
| reload（暗） | `#67C23A` | `rgba(28,37,24,1)` | 保持 | PASS |

测试后已恢复默认主色 `#409EFF`（亮 light-9 回到 `rgba(236,245,255,1)`）。

### 3.7 跨页亮/暗回归（10 页）

`/blog`、`/wiki`、文章 8、`/admin`、`/admin/blog`、`/admin/blog/editor/8`、`/admin/users`、`/admin/channels`、`/admin/wiki`、`/chat`。

| 主题 | dark class | console error / unhandledrejection | document 横向溢出 | `.main` 横向溢出 |
|---|---|---|---|---|
| 暗（10/10） | `true` | 0 | 0 | 0 |
| 亮（10/10） | `false` | 0 | 0 | 0 |

移动快检（390×844，暗色）：`/blog`、文章 8 → 横向溢出 0、console 0。

### 3.8 `--el-color-primary-light-*` 全局影响（P1-3 风险）

亮色（`#409EFF`）light-1..9 实测与 EP 标准浅色阶逐值一致：

`#53a8ff` / `#66b1ff` / `#79bbff` / `#8cc5ff` / `#a0cfff` / `#b3d8ff` / `#c6e2ff` / `#d9ecff` / `#ecf5ff` → 亮色**完全不变**。

暗色 light-1..9 改为与 `#141414` 混合（如 light-3 `rgb(51,117,185)`、light-5 `rgb(42,89,138)`、light-9 `rgb(24,34,43)`）。

抽查结果：

| 抽查对象 | 结果 |
|---|---|
| `/chat` 暗色页级文本对比（89 个文本节点） | 0 个 <4.5 |
| `/admin/wiki` 暗色 tag | primary 5.80、success 7.05、warning 7.18 |
| 后台列表主按钮/分页 | 0 个新增低对比（EP 默认白字见 P2-2） |
| 高亮块/卡片底色 | 未见“过深/看不清”回退 |
| 额外页 `/profile`、`/websites`、`/assistant`、`/workflow` | 仅 EP 默认白字主按钮 2.78，无新增 light-* 背景回退 |

---

## 4. 缺陷分级

### P0

无。

### P1

无。

### P2

| # | 级别 | 问题 | 归属 | 证据 |
|---|---|---|---|---|
| P2-1 | P2 | `/profile` 安全操作按钮 **hover** 文字用 `--el-color-primary-light-3`，暗色下变为 `rgb(51,117,185)`，落在 `#141414` 上 **3.85:1**（常态 `#409EFF` 为 6.63）。本次将 light-3 改为暗底混合后新增；仅 hover 态、非关键文案。 | **本次改动引入（边缘）** | 实测 hover `rgb(51,117,185)`；源码 `views/profile/index.vue:754` |
| P2-2 | P2 | EP 默认主/语义按钮白字对比：primary/success/danger 正常按钮分别 2.78 / 2.24 / 2.90。本次已把 primary 文字从 `#e5eaf3`（2.30）恢复为白字（2.78），但仍低于 4.5；属 EP 默认配色。 | 存量/EP 默认 | `/admin/users` 查询、`/admin/channels` 新增渠道 |
| P2-3 | P2 | 后台编辑器 CodeMirror 暗色下仍用浅色语法（`cm-header #0000ff` 2.14、`cm-variable-2 #0055aa` 2.53、`cm-comment #aa5500` 3.52）。spec 明确本轮不改 bytemd/CodeMirror（非目标）。 | 存量，spec 非目标 | `/admin/blog/editor/8` 暗色 79 个低对比 span |
| P2-4 | P2 | **404 页暗色白底浅字**：未知路由（如 `/resume`，该路由已注释）渲染 404，`html.dark` 生效但 html/body/#app 背景透明（白画布），标题 `rgb(229,234,243)` 对比 **1.21**，说明文字 `rgb(163,166,173)` **2.44**。**非本次 5 个源文件改动引入**，为存量全局暗色缺口。 | 存量，超出本次 spec 范围 | `evidence/darkrqa-404-dark.png` |
| P2-5 | P2 | 含固定列的表格 EP 不启用行 hover；亮色下 `/admin/users`、`/admin/blog` 行 hover 无反馈。存量行为，暗色本次已有反馈。 | 存量 | 见 3.4 |

---

## 5. 已知限制

1. **隐藏标签页冻结 transition**：本 Chrome 实例 `document.visibilityState` 始终为 `hidden`，`activate_tab()` / `Page.bringToFront` / `Page.setWebLifecycleState(active)` 均未能恢复可见。hover 的 `background-color` 过渡停在起始值；判定时用 `document.getAnimations().forEach(a=>a.finish())` 推进后读取，并同时校验 `tr.matches(':hover')` 与 `td` computed。hover 截图在 finish 后捕获。
2. 文章 8 无真实表格/引用/strong/em，对应规则用**运行时 DOM 注入**验证；未修改数据库/文章内容。
3. 控制台图表当前数据集为空（「暂无数据」），网格/坐标轴色通过组件 computed（`chartTextColor`/`chartGridColor`）读取，并验证主题实时切换；非像素采样。
4. `/about` 使用 Three.js 星空背景（背景图/canvas），页级对比审计因无法合成背景图产生大量假阳性，未计入结论。
5. 编辑器 CodeMirror 浅色语法、主/语义按钮 EP 默认白字属既有 P2，按 spec 非目标不修。
6. 测试数据：未创建/修改任何文章、知识库源、草稿或页面；删除确认点击「取消」；渠道「展开」仅 UI 状态。未清理 `localhost:5174` localStorage 的管理员 token / theme（与上轮 QA 一致，便于复验）。
7. 亮色「逐像素不变」以 computed 色值逐项对齐基线（新增样式全部位于 `html.dark` 作用域；dashboard 亮色变量与原硬编码逐值相同）。

---

## 6. 证据索引

页面（亮/暗成对）：

- `evidence/darkrqa-{blog,wiki,article8,admin,admin-blog,admin-editor8,admin-users,admin-channels,admin-wiki,chat}-{dark,light}.png`
- 文章正文：`evidence/darkrqa-article8-{dark,light}-body.png`
- 移动：`evidence/darkrqa-{blog,article8}-dark-mobile.png`
- 按钮/展开：`evidence/darkrqa-admin-channels-expanded-dark.png`
- hover：`evidence/darkrqa-admin-users-hover-dark.png`、`darkrqa-admin-blog-hover-dark.png`、`darkrqa-admin-wiki-drafts-hover-light.png`
- Message box：`evidence/darkrqa-wiki-messagebox-light.png`
- 主题色：`evidence/darkrqa-primary-green-dark.png`
- 额外发现：`evidence/darkrqa-404-dark.png`

命令摘要：

- `go build ./...` → exit 0
- `pnpm build` → exit 0 / 37.70s（仅 chunk size warning）
- 跨页探针：10 页 × 2 主题，`__qaErrs` 均为 0

---

## 7. 技能包更新摘要

已向 `.claude/skills/blog-verify/SKILL.md` 追加「暗色可读性修复 QA（2026-11-08）」小节：

- 复验 `applyPrimaryScale` 的数值断言：亮色 light-9 `#ecf5ff`、暗色 `#18222b`；换 `#67C23A` 后亮 `240,249,235` / 暗 `28,37,24`，亮/暗往返 + reload。
- 暗色正文抽样选择器与对比度（p/li/code/thead/blockquote/strong/em），主题色 h2/a `#4dd0e1` 保留；文章无表格时用运行时 DOM 注入验证。
- 控制台 `--dash-*` 暗色切换与 ECharts computed 读取法。
- plain primary / disabled / danger plain / success-warning-info plain 的 computed 断言。
- 表格 hover 的固定列坑（EP `el-table--enable-row-hover` 缺失）与 hidden tab 下 `getAnimations().finish()` 推进法。
- `ElMessageBox` 中文 locale 验证。
- 新增风险：`--el-color-primary-light-*` 暗色混合后，**用作文字色**（如 `/profile` hover `light-3`）会变暗；背景用法需页级对比度抽查。

## 后续修复与复验（2026-11-08，director，commit `459893a`）

- **P2-1（本次引入）**：`views/profile/index.vue` 安全操作按钮 hover `--el-color-primary-light-3` → `color-mix(in srgb, var(--el-color-primary) 72%, #ffffff)`，暗色下 ≈ `#71b7ff` on `#141414`（≈8:1），亮色与旧 hover 视觉接近。构建产物已确认选择器存在。
- **P2-4（存量，顺手修）**：`views/error/404.vue` 暗色下补 `html.dark .not-found-container` 深色渐变（#141414→#1e1e1e），图标由 light-3 改为主色。浏览器复验：背景 `rgb(20,20,20)→rgb(30,30,30)`、标题 `rgb(229,234,243)`（≈15:1）、图标 `#409EFF`（≈5.8:1）。
- P2-2（EP 默认白字按钮对比度）、P2-3（CodeMirror 暗色浅色语法）、P2-5（固定列表格无 hover）保持为已知限制，不在本轮范围。
- `pnpm build` 32.43s 通过。

## 追加修复：编辑器暗色（2026-11-08，commit `a68c523`，原 P2-3）

- `components/common/MarkdownInput.vue`：
  - CM5 token 暗色配色（GitHub-dark 风格）：header `#79c0ff`、comment/formatting/quote `#8b949e`、link/string `#a5d6ff`、keyword `#ff7b72`、variable-2/def `#d2a8ff`、builtin/type `#ffa657`、tag `#7ee787` 等，均 ≥4.5:1；
  - 选区/匹配括号暗色可辨；
  - 分栏线：上游 `#e1e4e8`（近白）→ `--el-border-color-light`；注意 `.bytemd` 根同时带 `.bytemd-split`，需 `&.bytemd-split .bytemd-preview`，后代写法不命中。
- `styles/blog/themes.scss`：掘金主题暗色正文覆盖从 `Detail.vue` 收敛到共享样式，并扩展到 `.markdown-body[data-theme^='jj-']`——修复后台编辑器预览里正文（`#2b2b2b` on `#141414`）不可读的问题。
- 复验：暗色编辑器 CM header `rgb(121,192,255)`、分栏线 `rgb(54,54,55)`、预览 p `rgb(229,234,243)`、行内 code 底 `rgb(38,39,39)`；亮色 p `rgb(43,43,43)`、cm-header 默认蓝、分栏线 `rgb(225,228,232)` 全部不变；`pnpm build` 通过。
- 证据：`darksyntax-editor-1440.png`、`darksyntax-editor-light-1440.png`、`darksyntax-editor-preview-1440.png`。
