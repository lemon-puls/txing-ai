# 全站暗色变量回归 QA（commit 405e391）

> 对象：`405e391 fix: 引入 Element Plus 官方暗色变量，补齐 popover/dropdown/dialog 等暗色缺失项`
> 范围：`/blog`、文章详情（文章 8）、`/wiki`、后台 6 页；亮 / 暗各一轮；7 类弹层
> 结论：**通过（本次修复目标达成，未发现由本次引入带来的新视觉回退）**。全站暗色仍存在 3 项存量 P1、若干 P2，建议另立任务处理，不计入本次提交回归。

## 1. 环境与命令

| 项 | 值 |
|---|---|
| 工作目录 | `/home/lemon/orca/workspaces/txing-ai/feat-blog` |
| 后端 | `/tmp/txing-blog-test -port 8083` |
| 前端 | Vite `http://localhost:5174`（`VITE_PROXY_TARGET=http://localhost:8083`） |
| 浏览器 | Chrome CDP `http://127.0.0.1:9223`，`BU_NAME=darkqa BU_CDP_URL=...` 独立 daemon |
| 登录态 | 管理员 `userId=2 / lemon / role=1`；HS256 铸造，`jwt_secret=123456`，`iss=txing-ai`；写入 localStorage `token`/`refreshToken`/`user-store` |
| 视口 | 桌面 1440×900；移动 390×844（drawer 验证） |
| 亮色 | `html` 无 `.dark`，`localStorage.theme=light` |
| 暗色 | `html.dark`，`localStorage.theme=dark`；文章/首页外的页面均可正常切换 |

构建：

- `cd static/frontend && pnpm build` → `✓ built in 35.38s`（仅既有大 chunk warning）
- `go build ./...` → exit 0

## 2. 验证方法

1. **逐页亮/暗审计**：内联脚本遍历文本节点，向上合成实际背景色计算 WCAG 对比度；同时扫描“近白边框 + 深色背景”和 7 类弹层的 computed background。
2. **提交前后 A/B**：运行时定位 `<style>` 中 `html.dark{...}` 的官方 css-vars 表，`sheet.disabled=true/false` 切换，等价模拟“引入前 = theme.js 内联 + 亮色 EP 默认值”。逐元素比较文字色/背景/边框，统计回退（引入前可读 → 引入后不可读）与改善。
3. **真实交互**：CDP 点击打开 select / popover / dialog / message-box / drawer / toast；表格 hover 用 `Input.dispatchMouseEvent(mouseMoved)`，以 `tr.hover-row` + `:hover` 链确认命中。
4. **控制台探针**：`Page.addScriptToEvaluateOnNewDocument` 收集 `console.error` / `unhandledrejection` / `window.onerror`。所有页面先 `activate_tab(current_tab())`，避免隐藏标签页冻结 transition 造成假象。

## 3. 本次修复目标（全部 PASS）

| 检查项 | 暗色实测 | 亮色实测 | 结论 |
|---|---|---|---|
| `--el-bg-color-overlay` | `#1d1e1f` | `#fff` | PASS |
| `--el-border-color-lighter` | `#363637` | `#ebeef5` | PASS |
| `--el-mask-color` | `#000c`（rgba(0,0,0,.8)） | `#ffffffe6` | PASS |
| `--el-bg-color`（theme.js 仍优先） | `#141414` | `#fff` | PASS |
| `--el-text-color-primary/regular`（仍优先） | `#ffffff` / `#e5eaf3` | `#303133` / `#606266` | PASS |
| 亮色无 `.dark` 类、官方变量不生效 | — | `dark=false`，A/B 禁用 css-vars 后 **0 个元素变化** | PASS |

选择器下拉弹层：

- 暗：`.el-select__popper` bg `rgb(29,30,31)`、border `rgb(54,54,55)`、选项 `#e5eaf3`；`.el-select-dropdown` bg `#141414`（dark.scss 覆盖）
- 亮：`.el-select__popper` bg `#fff`、border `#e4e7ed`、选项 `#606266`

## 4. 逐页 PASS / FAIL

### 暗色

| 页面 | 结果 | 说明 |
|---|---|---|
| `/blog` | PASS | 0 低对比文本、0 近白边框、0 console error；分页/搜索框/标签正常 |
| 文章详情（文章 8） | **PARTIAL (P1)** | 页头/目录/主题选择/字号 popover 正常；正文 `jj-channing-cyan` 主题文字 `rgb(43,43,43)` 落在 `#141414` 上，正文不可读（存量，非本次引入） |
| `/wiki` | PASS | 0 低对比文本、0 近白边框、0 error |
| `/admin`（控制台） | **PARTIAL (P1/P2)** | 卡片/图表/表格正常；区块标题与统计标签硬编码深色（`#1f1f1f`/`#52514e`）不可读；分段选择器为亮色胶囊（存量） |
| `/admin/blog` | PASS（P2 备注） | 表格/标签/分页/新建弹窗均正常；主按钮文字对比 2.3:1 偏低 |
| `/admin/blog/editor/8` | **PARTIAL (P2)** | 编辑区/预览/版本历史弹窗正常；分栏分隔线近白 `#e1e4e8`，CodeMirror 语法色沿用浅色主题 |
| `/admin/wiki` | **PARTIAL (P1)** | 表格/标签（success/warning 已转深色）正常；`el-button--primary.is-plain` 的“已编译/导出 md”为 `#ecf5ff` 亮底 + `#e5eaf3` 文字，文字不可见（存量） |
| `/admin/users` | PASS（P2 备注） | 表格/输入/下拉/分页正常；主按钮文字对比偏低 |
| `/admin/channels` | **PARTIAL (P1)** | 列表/新增渠道弹窗正常；“添加映射规则”plain primary 按钮亮底浅字不可见；表格行 hover 无反馈 |

### 亮色回归（9 页）

| 页面 | 结果 | 关键实测 |
|---|---|---|
| `/blog` | PASS | body `#fff`、文本 `#2c3e50`，无 `.dark` |
| 文章详情（文章 8） | PASS | 主题正文 `#2b2b2b` 落在白底，可读；无近白边框问题 |
| `/wiki` | PASS | 白底浅灰边框 |
| `/admin` | PASS | 白色卡片、浅灰分段选择器 |
| `/admin/blog` | PASS | 表格白底、浅灰边框、标签浅色 |
| `/admin/blog/editor/8` | PASS | 编辑器白底、分隔线 `#e1e4e8` 属亮色预期 |
| `/admin/wiki` | PASS | 标签浅色（亮色预期） |
| `/admin/users` | PASS | 表格行 hover 生效（cell `#f5f7fa`） |
| `/admin/channels` | PASS | 列表/弹窗白底 |

> 亮色审计中出现的 `#a8abb2` 次级文字、渐变字（`.trigger-label` 白字 + 渐变背景）均为既有设计/探测假阳性，非回退。

## 5. 弹层类 PASS / FAIL

| 弹层 | 暗色实测 | 亮色实测 | 结论 |
|---|---|---|---|
| el-select 下拉（文章主题、后台状态） | popper `#1d1e1f` / 选项 `#e5eaf3` | `#fff` / `#606266` | PASS |
| el-popover（文章页「字号」） | `#141414` / 文字 `#e5eaf3` / border `#363637` | `#fff` / `#606266` | PASS |
| el-dialog（新建系列 / 新增渠道 / 版本历史） | `#141414`，输入框 `#262727` | `#fff`，输入框 `#fff` | PASS |
| el-message-box（知识库源删除确认） | `#141414`，文字浅色 | `#fff`，文字深色 | PASS（按钮英文 Cancel/OK 见 P2-4） |
| el-drawer（移动端导航） | `#141414`，文字 `#fff/#e5eaf3` | `#fff`，文字 `#303133` | PASS |
| el-message toast（空标题保存草稿） | 盒 `rgb(41,34,24)`，警告橙字 | 盒 `rgb(253,246,236)`，深字 | PASS |

截图：见 `evidence/darkqa-*`（popover/select/dialog/messagebox/drawer/toast 各亮暗一份）。

## 6. 逐项检查结果

1. **白底白字 / 浅底浅字**：页级抽样未发现“本次引入导致”的问题；存量 P1 见第 7 节。
2. **弹层类**：全部通过（见上表）。
3. **分割线/边框**：暗色表格/卡片/输入框边框均为 `#363637`；唯一近白线为编辑器分栏 `.bytemd-split .bytemd-preview { border-left: 1px solid #e1e4e8 }`（P2-3）。
4. **亮色回归**：9 页全部正常；禁用官方 css-vars 后亮色 **0 元素变化**，证明仅 `html.dark` 生效。
5. **表格/分页/输入/按钮**：
   - 表格头、行、分页、输入框：暗色可辨 PASS
   - 行 hover：暗色**无可见反馈**（P2-1）；亮色正常
   - 选中行：以上列表均无行选择功能，N/A
   - 按钮：default/link 可辨；primary 文字对比 2.3:1（P2-2）；plain primary 亮底浅字不可见（P1-3）
6. **控制台**：9 暗 + 9 亮页面加载及全部弹层交互，`__qaErrs` 均为 0。
7. **截图**：35 张，覆盖 6 类弹层 + 后台 6 页 + 阅读端 3 页，亮暗成对。

## 7. 缺陷分级

> 以下均为**存量问题**：A/B 证明引入官方 dark css-vars 前后文本对比无回退、亮色 0 变化；根因位于 theme.js 手写变量生成、dark.scss、后台 scoped 硬编码样式或第三方主题 CSS。**本次不修**。

### P1-1 文章正文暗色不可读（jj-channing-cyan）
- 复现：暗色打开 `/blog/docker-bushu-rabbitmq-bingqiyongguanlijiemianyuyanshiduiliechajian`，滚动到正文。
- 实际：正文 `p/li` computed `color: rgb(43,43,43)` / `rgb(89,89,89)`，背景 `#141414`，对比 1.30 / 2.63，正文几乎不可见；代码块为白底高亮。
- 期望：暗色下正文使用浅色文本（如 `#e5eaf3`）。
- 根因：文章 `theme_key=jj-channing-cyan`，第三方掘金主题 CSS 经 `[data-theme="jj-channing-cyan"]` 注入（`Detail.vue` / `utils/blogThemes.js`），主题未做暗色适配。
- 证据：`evidence/darkqa-article8-dark-body.png`（对比 `darkqa-article8-light.png`）。
- 修复建议（任选）：暗色下对 `.dark .blog-article[data-theme^='jj-']` 的 `p/li/h1-h6` 追加 `color: var(--el-text-color-regular)`；或暗色时默认切到深色友好主题/提供“主题跟随深浅色”开关。需产品决策。

### P1-2 后台控制台暗色文字不可读 + 亮色胶囊
- 复现：暗色打开 `/admin`。
- 实际：`对话趋势`/`模型使用占比` 等区块标题 `rgb(31,31,31)` 落在 `#141414`（对比 1.12）；统计标签 `rgb(82,81,78)`（2.32）；分段选择器容器 `#f2f3f5`、选中项白底 `#fff` + 蓝字。
- 期望：暗色下标题/标签为浅色，分段选择器为深色胶囊。
- 根因：`views/admin/dashboard/index.vue` scoped 样式硬编码：`TEXT_SECONDARY='#52514e'`、`color:#1f1f1f`（L193/556/566/624 等）、`.el-radio-group{background:#f2f3f5}` / `.is-active .el-radio-button__inner{background:#fff}`（L646-664），无 `.dark` 分支。
- 证据：`evidence/darkqa-admin-dark.png`（对比 `darkqa-admin-light.png`）。
- 修复建议：新增暗色覆盖，例如 `.dark .dashboard-container { --dash-title: var(--el-text-color-primary); --dash-secondary: var(--el-text-color-secondary) }`，分段选择器改用 `var(--el-fill-color-light)` / `var(--el-bg-color)` / `var(--el-text-color-regular)`。

### P1-3 暗色 plain primary 按钮亮底浅字，操作不可见
- 复现：暗色 `/admin/wiki` 源管理列表（“已编译”禁用按钮、“导出 md”）；`/admin/channels` 新增/展开后的“添加映射规则”。
- 实际：`.el-button--primary.is-plain` 背景 `rgb(236,245,255)`（`--el-color-primary-light-9`），文字 `#e5eaf3`，对比 1.10；“添加映射规则”看起来像一块空白亮条。
- 期望：暗色下 plain primary 使用深色底 + 主色文字，或浅底 + 深色文字。
- 根因：`stores/theme.js` L44-45 / L67-68 在亮暗两种模式下都用 `mix(primary,'#ffffff',weight)` 生成 `--el-color-primary-light-1..9`，内联覆盖了官方 dark css-vars 的深色 light-N；同时 `styles/dark.scss` 的 `.el-button{color:var(--el-text-color-regular)}` 把 plain 按钮文字改成浅色。
- 证据：`evidence/darkqa-admin-channels-dialog-dark.png`（白色“添加映射规则”）、`evidence/darkqa-admin-wiki-dark.png`（空白色胶囊）。
- 修复建议：暗色下改为 `mix(primary,'#141414',weight)` 生成 light-N；或暗色下不内联覆盖 `--el-color-primary-light-6..9`，让官方 dark css-vars 兜底（自定义主色场景需保留生成逻辑）。plain 按钮文字建议 `color: var(--el-color-primary)`，并显式设置深色 tint 背景。

### P2-1 暗色表格行 hover 无反馈
- 复现：暗色 `/admin/users`、`/admin/blog` 用真实鼠标移入行。
- 实际：`tr.hover-row` 与 `:hover` 链已命中，但 `td` 背景仍 `rgb(20,20,20)`；`--el-table-row-hover-bg-color=#262727` 已设置却未生效。亮色下 `td` 正常变为 `#f5f7fa`。
- 根因：`styles/dark.scss` `:root.dark .el-table .el-table__cell { background-color: var(--el-bg-color) }` 选择器权重 0,4,0，高于 EP hover 规则 `.el-table__body tr:hover>td.el-table__cell`（0,3,1）。
- 修复建议：移除 `.el-table__cell` 的背景覆盖，改由 `--el-table-bg-color/--el-table-tr-bg-color` 控制；或新增 `:root.dark .el-table .el-table__body tr:hover > td.el-table__cell { background-color: var(--el-table-row-hover-bg-color) }`。

### P2-2 暗色按钮语义色/对比度
- 实际：primary 按钮文字 `#e5eaf3` 落在 `#409EFF`，对比 2.30:1（白色为 3.30:1）；`.el-button--danger.is-plain`（删除）文字被 dark.scss 改为 `#e5eaf3`，丢失红色语义（亮色为红色）。
- 根因：`styles/dark.scss` `.el-button{color:var(--el-text-color-regular)}` 覆盖了 EP 各类型按钮的文字色。
- 修复建议：把该规则限定为默认按钮（`:not([class*='el-button--'])` 或改用 `--el-button-text-color` 变量），primary 保持 `#fff`，danger 保持 `#f56c6c`。

### P2-3 编辑器暗色分栏近白线 + 浅色语法
- 实际：`.bytemd-split .bytemd-preview` 左边框 `#e1e4e8`，暗色下形成明显亮线；CodeMirror 标题/变量沿用 `#00f`/`#05a` 等浅色主题色，对比 2.1–2.5。
- 根因：第三方 `bytemd/dist/index.css` 与 CodeMirror 默认主题，未做暗色覆盖。
- 证据：`evidence/darkqa-admin-editor8-dark.png`、`evidence/darkqa-toast-dark.png`。
- 修复建议：暗色下 `.dark .bytemd-split .bytemd-preview{border-left-color:var(--el-border-color-light)}`，并为 `.bytemd .CodeMirror` 引入/覆盖暗色语法主题。

### P2-4 el-message-box 按钮语言不一致
- 实际：删除确认弹窗按钮为英文 `Cancel` / `OK`，同页其他弹窗为“取消 / 保存”。暗色/亮色均如此。
- 根因：`main.js` `app.use(ElementPlus)` 未配置中文 locale，MessageBox 使用默认英文文案（项目内其他弹窗为组件自带中文）。
- 修复建议：`app.use(ElementPlus, { locale: zhCn })`。
- 证据：`evidence/darkqa-admin-messagebox-dark.png`、`darkqa-admin-messagebox-light.png`。

### P2-5 暗色 `el-tag--primary` 仍为浅蓝底
- 实际：`/admin/wiki` 的 `Markdown` 标签背景 `#ecf5ff`、文字 `#409EFF`（2.53:1）；与 P1-3 同根因（`--el-color-primary-light-9` 被内联为浅色）。
- 修复建议：同 P1-3。

## 8. 已知限制 / 说明

- 共享 Chrome 实例上执行；测试前已 `activate_tab`，否则隐藏标签页会冻结 transition（曾观察到 tag 停在 enter-from、popper 高度为 0）。
- A/B 通过禁用运行时 `<style>` 模拟提交前状态，能覆盖变量级差异；不覆盖服务端/构建差异。
- 列表页无行选择功能，“选中行”检查 N/A。
- 未创建/修改任何文章、知识库源、草稿。删除确认仅打开后点“取消”；新建弹窗未保存；空标题保存仅触发前端 warning。
- 测试向 `localhost:5174` localStorage 写入管理员 token 与 `theme`，未清理（便于后续复验）；未影响其他端口 worktree。
- 文章主题为掘金第三方 CSS；后台控制台缺陷为 scoped 硬编码；两者均与 Element Plus 暗色变量无因果关系。

## 9. 证据索引

- 页面：`evidence/darkqa-{blog,article8,wiki,admin,admin-blog,admin-editor8,admin-wiki,admin-users,admin-channels}-{dark,light}.png`
- 暗色正文：`evidence/darkqa-article8-dark-body.png`
- 弹层：`darkqa-article8-{select,popover}-{dark,light}.png`、`darkqa-admin-dialog-series-{dark,light}.png`、`darkqa-admin-channels-dialog-dark.png`、`darkqa-admin-version-dialog-dark.png`、`darkqa-admin-messagebox-{dark,light}.png`、`darkqa-blog-drawer-{dark,light}.png`、`darkqa-toast-{dark,light}.png`、`darkqa-admin-users-select-dark.png`
- 命令：`pnpm build` 输出摘要、`go build ./...` exit 0、A/B 与对比度脚本结果见本报告第 3–6 节。

## 10. 技能包更新摘要

已向 `.claude/skills/blog-verify/SKILL.md` 追加「暗色变量回归 QA」小节：A/B 禁用 `html.dark` 样式表、7 类弹层的 computed 断言、表格 hover 权重坑、theme.js primary-light-N 混白坑、掘金主题未适配暗色、bytemd 近白分隔线、隐藏标签页先 `activate_tab`。
