# Spec：后台移动端可用性

> 状态：`done`（2026-11-07，QA PASS，报告 `.claude/team/reports/blog-admin-mobile-qa.md`）
>
> 负责人：`blog-director`
> 实施：`blog-ux-engineer`；QA：`blog-qa-verifier`
> 日期：2026-11-07
> 关联 backlog：P2 — 后台（AdminLayout）移动端可用性
> 前序能力：公开站移动端导航（`blog-mobile-nav.md`，done）

---

## 1. 背景

公开站已经在 ≤960px 收成「汉堡 + 抽屉」，但后台完全没动：

- `AdminLayout` 固定 220px 侧栏 + 60px 顶栏，窄屏内容区被挤到不可用；
- 博客列表是 7 列 `el-table`（含 `fixed="right"` 操作列），手机上横向溢出；
- 编辑器顶栏 7 个按钮排成一行、右侧 380px 设置栏并排，390px 下按钮换行压住正文；
- 知识库管理的知识库选择器 + Tab + 面板表格同样溢出。

目标是让单作者在手机上能完成最高频的三件事：**看/筛文章、改文章、审核知识库草稿**。

## 2. 已确认决策

| # | 决策 | 选择 |
|---|---|---|
| D1 | 侧栏 | ≤960px 隐藏侧栏，顶栏左侧汉堡 + 右侧抽屉导航（与公开站一致，当前项高亮） |
| D2 | 列表 | 博客文章列表 ≤768px 改卡片；其余后台表格保留 `el-table` + 横向滚动 |
| D3 | 编辑器 | ≤960px 右侧 AI/设置改抽屉；主区全宽；保存/发布固定在底部操作条 |

## 3. 方案

### 3.1 AdminLayout（影响全部后台页）

- 用 `matchMedia('(max-width: 960px)')` 维护 `isMobile`（监听 change，卸载移除）。
- `isMobile` 时：`el-aside` 不渲染；顶栏左侧汉堡按钮（`Fold/Expand` 复用现有 toggle 图标语义）打开 `el-drawer`。
- 抽屉：`direction="ltr"`、宽 240px、`append-to-body`、无 header；内容与侧栏一致（Logo + 同一份菜单数据源），当前路由项高亮；点击菜单项后关闭抽屉。
- 菜单项抽成数组单一数据源（title / path / icon），侧栏与抽屉复用，避免两套手写菜单漂移。
- 顶栏：≤960 隐藏全局搜索框与全屏图标；保留主题设置、用户下拉；面包屑在窄屏只显示当前页标题（首页项可隐藏）。
- 内容区 `el-main`：≤960 `padding: 12px`；`el-main` 自身允许纵向滚动（现状）。
- 沉浸式页面（编辑器 `meta.fullscreen`）行为不变。

### 3.2 博客列表（`BlogList.vue`）

- 新增 `isNarrow`（`matchMedia('(max-width: 768px)')`）。
- `isNarrow` 时渲染**卡片列表**（同一 `list` 数据），不渲染 `el-table`：
  - 第一行：标题（最多 2 行省略）+ 状态 tag；
  - 第二行：`/slug`、可见性、系列（有则显示）；
  - 第三行：知识库状态 tag + 行内动作（去审核/汇入/重试），与表格复用 **同一套 `ingestState/ingestLabel/ingestTagType/ingestAction/ingestHint` 函数**，禁止复制状态机逻辑；
  - 第四行：更新时间、阅读数；
  - 操作区（右对齐或底部）：编辑 / 发布 / 下线 / 删除，按钮 `size="small"`，删除仍走 `ElMessageBox` 确认；
  - 整卡点击进入编辑器（按钮点击 `stopPropagation`）。
- 筛选卡：≤768 搜索框占满一行，状态选择与按钮换行；分页保留。
- 统计卡：≤768 两列网格（5 个卡片时最后一个占整行或自然换行），不横向溢出。

### 3.3 编辑器（`BlogEditor.vue`）

- 新增 `isMobile`（≤960）。
- 顶栏：
  - 左侧：返回（图标）+ 标题（可省略）+ 状态 tag；
  - 右侧：`设置`（图标，打开侧栏抽屉）+ `更多`（`el-dropdown`，含 版本 / 汇入知识库 / 导入 .md / 导出 .md / 保存草稿）；
  - 隐藏桌面端的 7 个平铺按钮。
- 底部操作条（≤960 固定）：`保存草稿`（次要）+ `保存并发布`（主要）；编辑区 `padding-bottom` 预留 64px，避免遮挡正文末尾。
- 侧栏：≤960 不参与 flex 布局，改成 `position: fixed` 右侧抽屉（宽 `min(88vw, 380px)`，`transform: translateX(100%)` → `is-open` 归零），带半透明遮罩（点击关闭）；桌面端样式不变。
  - 抽屉内保持现有的 AI 助手 / 发布设置 / 组织与样式 / 元信息四块，滚动独立。
  - 打开抽屉时 `body` 锁滚动；关闭或路由离开时复位。
  - 注意：`el-main` 在沉浸式下 `overflow: hidden`；`position: fixed` 无 transform 祖先时以视口定位，路由过渡结束后无残留 transform（过渡中打开抽屉的概率可忽略）。
- 编辑器正文：≤960 默认单栏（`MarkdownInput` 的 `defaultMode="tab"`），由 bytemd 工具栏「编辑 / 预览」切换，避免 390 下分栏各 ~180px；跨断点响应式切换，AI 改写审阅结束恢复原布局（含 `tab`）。
- 版本弹窗 / 恢复确认 / AI 改写弹窗：复用已有 ≤900 全屏逻辑，不改。
- 顶栏「版本」在 `rewritePending` 时仍禁用（现有守卫不丢）。

### 3.4 知识库管理（`WikiAdmin.vue` + 子面板）

- 卡片 header：≤768 标题与操作分两行，知识库选择器占满宽度；「新建知识库」保持可见。
- `el-tabs`：≤768 `--el-tabs-header-height` 不变但 Tab 允许横向滚动或换行，不撑破卡片。
- 面板内表格：给表格容器加 `overflow-x: auto`（或依赖 `el-table` 自身滚动），保证页面本身不产生横向滚动条。
- 新建知识库弹窗：`width` 用 `min(520px, 92vw)`。
- GraphPanel 的图谱容器在窄屏保持正方形/可缩放，不溢出（只做容器约束，不改图谱逻辑）。

### 3.5 其它后台页（本轮只做“不破”）

- 列表页（用户/渠道/模型等）依靠 `el-table` 横向滚动；给主内容容器加 `min-width: 0` / `overflow-x: auto` 兜底，避免页面级横向滚动。
- 控制台统计卡 ≤768 单列或两列，图表容器不溢出。
- 不重排这些页面的信息架构。

## 4. 非目标

- 不做后台独立移动端路由/页面；
- 不做表格列拖拽、列显隐、虚拟滚动；
- 不改公开站 `HeaderLayout`；
- 不改任何后端接口；
- 不做 PWA / 离线；
- 编辑器不做移动端专用富文本交互（仍用 bytemd）。

## 5. 验收标准

1. **断点**：390 / 768 / 960 / 961 / 1440 五档下，后台任意页面 `document.documentElement.scrollWidth === clientWidth`（无横向滚动）。
2. **导航**：≤960 汉堡可用，抽屉含全部菜单项、当前项高亮、点击跳转并关闭；961 恢复固定侧栏，抽屉不出现。
3. **博客列表**：≤768 显示卡片，字段与表格一致；「去审核/汇入/重试」状态与动作正确；卡片点击进编辑器；分页可用。
4. **编辑器**：390 下顶栏不换行压正文；「设置」能打开侧栏抽屉并完成修改可见性/主题等操作；底部保存条常驻且不遮挡正文末尾；保存成功 Toast 与桌面一致。
5. **知识库**：390 下知识库选择器与 Tab 可用，表格可在卡片内横向滚动，页面无横向溢出。
6. **暗色**：抽屉、卡片、底部操作条在 `html.dark` 下对比度可辨（不出现白底白字）。
7. **回归**：桌面 1440 后台外观与交互不变；`pnpm build` 通过；控制台无 error / unhandledrejection。

## 6. 分工与交付

| 角色 | 交付 |
|---|---|
| `blog-ux-engineer` | `AdminLayout.vue`、`BlogList.vue`、`BlogEditor.vue`、`WikiAdmin.vue`（及必要的面板容器样式）实现；自测 390/768/1440 截图 |
| `blog-qa-verifier` | 五档断点 + 暗色 + 关键流程回归；报告 `.claude/team/reports/blog-admin-mobile-qa.md` |
| `blog-director` | 验收、backlog/spec 状态、技能包更新 |

## 7. 已知坑（实现时直接遵守）

- 暗色：本项目 `--el-color-primary-light-9` / `--el-fill-color-blank` 不随暗色反转，自绘选中态/按钮必须用 `color-mix` 或 `--el-fill-color-light`。
- `<script setup>` 内取 `matchMedia` 要在 `onMounted` 注册、`onBeforeUnmount` 移除；SSR 不存在，可直接读 `window`。
- 抽屉里放菜单时不要复制 `el-menu` 的 11 项手写代码——抽数组。
- 后台页面可能被 keep-alive 缓存：断点变化用响应式 `ref`，不要只在 `onMounted` 读一次。
- 验截图前先 `activate_tab(current_tab())`，后台标签页的 transitions/rAF 会冻结。

## 8. 变更记录

| 日期 | 变更 |
|---|---|
| 2026-11-07 | 老板确认 D1–D3，立项并实施（`9202168`） |
| 2026-11-07 | 修复编辑器窄屏抽屉跨断点关闭时 body 滚动锁泄漏（`38cc4f0`） |
| 2026-11-07 | 独立 QA：功能项全部 PASS，发现 D1（遗留 P1，编辑器选项接口错名）+ D2/D3（本次 P2，纯 CSS 嵌套 `:deep()` 不生效）+ D4（Tab 可发现性建议）（`f7c3e77` 报告） |
| 2026-11-07 | 修复 D1–D3，附带修「系列为空显示 0」与后台 22 处固定宽弹窗 `min(Npx, 92vw)`；浏览器复验 + `pnpm build` 通过，QA 报告更新为 PASS（`a82591f`） |
| 2026-11-07 | 收尾优化：编辑器 ≤960 默认单栏（bytemd `mode="tab"`，工具栏切编辑/预览），跨断点响应式、改写审阅恢复保留 tab（`0d8d8a0`；截图 `admin-mobile-editor-singlepane-{390,768}.png`） |
| 2026-11-07 | 收尾优化：知识库后台 ≤768 隐藏 Tab 图标，4 个标签在 390 下完整可见，D4 关闭（`4734d07`；截图 `admin-mobile-wiki-tabs-390.png`） |
