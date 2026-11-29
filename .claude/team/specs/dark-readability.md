# Spec：暗色可读性修复

> 状态：`done`（2026-11-08，QA PASS，报告 `.claude/team/reports/dark-readability-qa.md`；P2-1/P2-4 已修复）
>
> 负责人：`blog-director`
> 实施：`blog-ux-engineer`；QA：`blog-qa-verifier`
> 日期：2026-11-08
> 关联：`.claude/team/reports/dark-vars-qa.md`（P1-1/P1-2/P1-3、P2-4/P2-5/P2-7）

---

## 1. 目标

引入 EP 官方暗色变量后，弹层底色已修复；本轮解决**文字/控件对比度**层面的存量缺陷，优先级按 QA 报告：

| # | 级别 | 问题 | 目标 |
|---|---|---|---|
| P1-1 | P1 | 文章详情暗色正文：掘金主题 p `#2b2b2b`/`#595959` 落在 `#141414`（1.30/2.63） | 暗色下正文、列表、引用、表格、行内代码可读，且不破坏主题强调色（标题/链接保留主题色） |
| P1-2 | P1 | 后台控制台硬编码 `#52514e`/`#1f1f1f`、分段选择器 `#f2f3f5`/`#fff` 无暗色分支 | 全部改用 EP 变量或补 `html.dark` 分支，暗色下标题/标签/选择器可读 |
| P1-3 | P1 | `--el-color-primary-light-9` 在暗色下仍按白色混合（`#ecf5ff`），plain primary 按钮亮底浅字（1.10） | 暗色下 light-* 改为与 `#141414` 混合；plain 按钮文字用 `--el-color-primary` |
| P2-4 | P2 | 暗色表格 hover 无反馈（`td` 背景覆盖权重过高） | 补高权重 hover 规则或移除 cell 背景覆盖 |
| P2-5 | P2 | dark.scss 把 danger plain 按钮文字改成灰白，丢失红色 | `.el-button` 文字覆盖限定到默认按钮 |
| P2-7 | P2 | `ElMessageBox` 按钮英文（未配 locale） | `app.use(ElementPlus, { locale: zhCn })` |

## 2. 方案要点

### P1-1 文章正文暗色

- 位置：`views/blog/Detail.vue` 的 scoped 样式（只影响文章页，不动 `blogThemes.js` / `MarkdownViewer`）。
- 规则：`html.dark .blog-article[data-theme^='jj-']` 下把正文类元素颜色改为可读浅色：
  - `p, li, td, th, blockquote, blockquote p, strong, em` → `var(--el-text-color-regular)`；
  - `a` 保留主题色，若主题色过暗可提升到 `color-mix(主题色, white)`（按主题实际值决定）；
  - `code`（行内）背景 `var(--el-fill-color-light)`、文字 `var(--el-text-color-regular)`；
  - 表格边框 `var(--el-border-color-light)`；
  - 标题保留主题强调色（channing 主题为 `#4dd0e1`，暗底可读）。
- 验收：文章 8 暗色下正文对比度 ≥ 4.5:1（抽样计算），主题观感（标题/背景装饰）保留。

### P1-2 控制台

- `views/admin/dashboard/index.vue`：`#52514e`/`#1f1f1f`/`#f2f3f5`/`#fff` 等硬编码替换为 `--el-text-color-primary/secondary`、`--el-fill-color-light`、`--el-bg-color`；分段选择器补 `html.dark &` 分支（scoped SCSS 用 `html.dark &`，勿用 `:global(.dark)` 嵌套）。
- 验收：暗色下标题/说明/统计标签/分段选择器对比度 ≥ 4.5:1；亮色不变。

### P1-3 主色浅阶

- `stores/theme.js`：生成 `--el-color-primary-light-1..9` 时，暗色用 `mix(primary, '#141414', weight)`，亮色维持 `mix(primary, '#ffffff', weight)`；`applyTheme()` 与 `setPrimaryColor()` 都要处理，切换亮暗时重算。
- `styles/dark.scss`：plain primary 按钮文字改 `var(--el-color-primary)`（或 `.el-button--primary.is-plain` 用更亮的 `--el-color-primary-light-3`）。
- 风险控制：只改 light 阶的混合基色，不动主色本身；暗色下所有用到 light-N 作背景的组件应自动变深（这是期望方向）。需要对后台/博客/聊天页做亮暗回归。

### P2-4 / P2-5 / P2-7

- 表格 hover：`styles/dark.scss` 中 `.el-table .el-table__cell` 背景覆盖加 `:not(.hover-row) td` 或补 `.el-table__body tr.hover-row > td { background: var(--el-fill-color-light) }`（更高权重）。
- dark.scss `.el-button { color: ... }` 改为仅默认按钮（如 `.el-button:not(.el-button--primary):not(.el-button--danger):not(.el-button--success):not(.el-button--warning):not(.el-button--info)`），danger/success/warning plain 保留语义色。
- `main.js`：`import zhCn from 'element-plus/es/locale/lang/zh-cn'`，`app.use(ElementPlus, { locale: zhCn })`。

## 3. 非目标

- 不做「暗色自动切换主题」（文章主题仍是作者选择）；
- 不改掘金主题包本身、不改组件库；
- 不处理编辑器 bytemd/CodeMirror 浅色主题（P2-6 另议）；
- 不重构 `styles/dark.scss` 整体结构。

## 4. 验收标准

1. 文章 8（jj-channing-cyan）暗色：正文/列表/引用/表格/行内代码对比度达标，标题/链接保留主题观感；亮色逐像素不变。
2. 后台控制台暗色可读（统计卡、标题、标签、分段选择器）；亮色不变。
3. 暗色 plain primary 按钮（如渠道弹窗「添加映射规则」「导出 md」、知识库「已编译」）文字与底色可辨；danger plain 保持红色。
4. 暗色表格 hover 有可见反馈；亮色 hover 不变。
5. `ElMessageBox` 按钮为中文「取消/确定」。
6. 关键页亮/暗回归：公开博客列表/详情/wiki、后台控制台/博客列表/编辑器/渠道/知识库、聊天页；控制台 0 error；`pnpm build` 通过。
7. 主题色切换（换主色 + 切亮暗）后 light-* 正确重算，无残留旧值。

## 5. 已知坑

- `html.dark &` 写法（scoped 下 `:global(.dark)` 嵌套会坍缩）。
- theme.js 的 inline 变量优先级最高，改用 JS 计算即可；但 `applyTheme()` 被多处调用，注意 `isDark` 与 `primaryColor` 同源。
- 修改 dark.scss 时先确认选择器权重（QA 报告 P2-4 的 hover 权重坑）。
- 验证前 `activate_tab`；亮/暗 A/B 可临时禁用 dark css-vars 样式表对照。

## 6. 分工与交付

| 角色 | 交付 |
|---|---|
| `blog-ux-engineer` | 上述文件实现 + 自测截图（文章页/控制台/渠道/知识库 × 亮暗） |
| `blog-qa-verifier` | 验收 7 条；报告 `.claude/team/reports/dark-readability-qa.md` |
| `blog-director` | 验收、状态流转、技能包更新 |

## 7. 变更记录

| 日期 | 变更 |
|---|---|
| 2026-11-08 | 实施 `fcc1dd4`：文章暗色正文覆盖、控制台 `--dash-*` 色板 + ECharts computed、`applyPrimaryScale` 暗色混 `#141414`、表格 hover/按钮语义色、EP zh-cn。 |
| 2026-11-08 | 独立 QA PASS（`b6561a4` 报告）：7/7 项通过，文章正文 15.26:1、plain primary 5.80:1、亮色逐值不变、light-N 亮色完全未变；发现 P2-1（profile hover）与存量 P2-4（404 暗色）。 |
| 2026-11-08 | P2-1/P2-4 修复（`459893a`）：profile hover 改主色+白混色、404 暗色深底 + 图标主色；构建通过。P2-2/P2-5 列为已知限制。 |
| 2026-11-08 | P2-3 追加修复（`a68c523`）：编辑器 CM5 暗色 token 配色、选区高亮、分栏线；掘金主题暗色正文覆盖收敛到 `themes.scss` 并扩展到 `.markdown-body[data-theme]`（编辑器预览同时可读）；亮色逐值不变。 |
