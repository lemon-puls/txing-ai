# 后台移动端可用性 QA 报告

- 结论：**有条件通过**
  - 移动端断点、抽屉导航、博客列表卡片、编辑器抽屉/底部保存条、跨断点 body 滚动锁修复、暗色、桌面 1440 回归，功能均通过。
  - 本次变更（`9202168` + `38cc4f0`）**未引入 P0/P1**。
  - 发现 **2 个本次引入的 P2 样式缺陷**（底部保存条按钮未撑满、卡片操作按钮间距偏大），根因相同：纯 CSS `<style scoped>` 中嵌套 `:deep()` 编译后无法命中直接子组件根元素。
  - 发现 **1 个遗留 P1 功能缺陷**（编辑器 `blogApi.themes is not a function`，导致系列/标签/自定义主题选项全空），已确认在 `9202168^` 与更早的 `b57b67a` 就存在，非本次引入。
  - 严格按“控制台无 error”验收项判 **FAIL（遗留）**；按“本次变更无新增 error”判通过。

## 环境

| 项 | 值 |
| --- | --- |
| 日期 | 2026-11-07 |
| 工作目录 | `/home/lemon/orca/workspaces/txing-ai/feat-blog` |
| 后端 | `/tmp/txing-blog-test -port 8083` |
| 前端 | Vite dev `http://localhost:5174`（本 worktree，代理 `/api` → 8083） |
| 浏览器 | Chrome CDP `http://127.0.0.1:9223`，`browser-use` CLI（`BU_CDP_URL=http://127.0.0.1:9223`） |
| 视口 | 390 / 768 / 960 / 961 / 1440，CDP `Emulation.setDeviceMetricsOverride` |
| 登录态 | 后台 admin 已登录（localStorage `token` / `refreshToken` / `user-store`） |
| 主题 | 亮色为主；390 下补测暗色 |
| 构建 | `pnpm build` 由实施方已执行并通过，本轮未重复执行（代码未变） |

## 逐项验收结果

| # | 验收项 | 结果 | 说明 |
| --- | --- | --- | --- |
| 1 | 五个宽度 × 仪表盘/博客列表/编辑器/知识库后台，无页面级横向溢出 | **PASS** | 390/768/960/961/1440 均满足 `documentElement.scrollWidth <= clientWidth`，且 `.el-main` 内部 `scrollWidth <= clientWidth`；用户/渠道/模型页 390 亦无溢出 |
| 2 | 960/961 与 768/769 边界 | **PASS** | ≤960 抽屉导航、961 侧栏恢复；≤768 卡片、769 表格恢复；`matchMedia` 行为正确 |
| 3 | 抽屉导航 11 项、当前项高亮 | **PASS** | 11 项齐全，当前路由高亮 |
| 4 | 抽屉导航点击跳转并关闭、Esc/遮罩关闭 | **PASS** | 点击知识库管理跳转并关闭；Esc（合成事件 + 原始 CDP 验证）与遮罩均可关闭 |
| 5 | 抽屉导航无 body 残留锁、汉堡 `aria-expanded` 正确 | **PASS** | 关闭后 `body.style.overflow` 为空；汉堡 false → true → false |
| 6 | 博客列表卡片字段完整 | **PASS** | 标题/状态/slug/可见性/系列/汇入状态/时间/浏览量/操作齐全；系列与 5 种汇入状态用运行时注入验证渲染 |
| 7 | 「去审核」深链到知识库草稿 Tab | **PASS** | `/admin/wiki?kb=blog&tab=drafts&sourceId=6&articleId=8&articleTitle=...` 正确落到草稿审核并显示筛选条 |
| 8 | 「汇入/重试」状态与表格一致 | **PASS** | 卡片与表格复用同一组状态映射函数；`pending_review` / `failed` / `not_ingested` / `not_eligible` / `outdated` / `stored` 输出一致 |
| 9 | 整卡点击进编辑器、按钮点击不触发整卡跳转 | **PASS** | 卡片空白区进入编辑器；删除、去审核按钮均 `@click.stop`，未触发跳转 |
| 10 | 卡片分页可用 | **PASS** | 造 10 条临时数据验证第 2 页切换，随后全部删除 |
| 11 | 编辑器 390 顶栏不换行 | **PASS** | 顶栏高度 56px，`设置`/`更多` 一行显示 |
| 12 | 编辑器设置抽屉打开/关闭（遮罩/Esc），可改可见性与主题 | **PASS** | 打开/关闭正常；可见性、主题下拉可操作并写回表单 |
| 13 | 底部保存条常驻且不遮挡正文末尾 | **PASS** | 固定底部，正文滚动到底后与保存条间距 28px，无遮挡 |
| 14 | 保存草稿、保存并发布各走通一次 | **PASS** | 临时文章 id 11 分别出现 `已保存` 与 `已保存并发布`，测试后删除 |
| 15 | 「更多」菜单完整，`rewritePending` 时版本历史禁用 | **PASS** | 菜单项齐全；运行时置 `rewritePending=true` 后版本历史为禁用态 |
| 16 | 跨断点回归（38cc4f0）：390 开设置抽屉 → 961 body 锁释放、抽屉消失、侧栏正常；回 390 可再开/关 | **PASS** | 961 下 `body.style.overflow` 已复位为空，`editor-side` 不再以抽屉形态存在，桌面侧栏正常；回 390 重开/关闭正常 |
| 17 | 暗色：导航抽屉、博客卡片、设置抽屉、底部保存条无白底白字 | **PASS** | 4+ 张暗色截图，无白底白字、无浅色残留 |
| 18 | 桌面 1440 回归不变 | **PASS** | 与 `9202168^` 对比，侧栏、列表表格、编辑器三栏布局无变化 |
| 19 | 控制台无 error / unhandledrejection | **FAIL（遗留，非本次引入）** | 进入编辑器必现 `[blog-editor] load options failed blogApi.themes is not a function`；无 unhandledrejection；见 D1 |
| 20 | 构建 | **PASS** | 由实施方执行 `pnpm build` 通过；本轮无代码改动，未重复 |

## 缺陷清单

### D1（P1，遗留，非本次引入）编辑器选项加载报错，系列/标签/自定义主题全空

- 复现：登录后台 → 打开任意文章编辑器（390 或 1440 均可）→ 打开控制台。
- 实际：
  - 控制台 `console.error`：`[blog-editor] load options failed blogApi.themes is not a function`。
  - 设置面板中系列、标签、自定义主题选项数量均为 0。
- 期望：无报错，选项正常加载。
- 根因：`static/frontend/src/views/admin/blog/BlogEditor.vue` 调用 `blogApi.themes()`，而 `static/frontend/src/api/blog.js` 导出的是 `adminThemes()`（第 140 行附近）。
- 归属：已在 `9202168^` 与更早的 `b57b67a`（BlogEditor M1）复现，**不是本次移动端提交引入**；但会命中“控制台无 error”验收项。
- 修复建议：改为 `blogApi.adminThemes()`（或恢复导出别名），并回归系列/标签/自定义主题下拉。
- 证据：
  - `/home/lemon/orca/workspaces/txing-ai/feat-blog/.claude/team/reports/evidence/admin-mobile-qa-editor-settings-open-390.png`
  - 控制台文本见本报告环境记录

### D2（P2，本次引入）390/768 底部保存条按钮未撑满，右侧留白

- 复现：390 或 768 打开编辑器 → 滚动到底部查看 `mobile-save-bar`。
- 实际：`保存`/`保存并发布` 按钮 computed `flex: 0 1 auto`，宽度约 88px / 102px，右侧约 154px 空白；第二个按钮仍带 12px `margin-left`。
- 期望：两个按钮 `flex: 1`、`margin-left: 0`，平分整行。
- 根因：`BlogEditor.vue` 的 `<style scoped>` 是纯 CSS，嵌套写法
  ```css
  .mobile-save-bar {
    :deep(.el-button) { flex: 1; margin-left: 0; }
  }
  ```
  编译为 `.mobile-save-bar [data-v-xxx] .el-button`，要求 `.el-button` 是后代；但 `el-button` 是直接子组件根元素，scoped 属性落在按钮自身，选择器不命中。
- 修复建议：改为 `:deep(.mobile-save-bar .el-button)` 这类非嵌套复合选择器，或把 `<style scoped>` 改为 `lang="scss"`。
- 证据：
  - `/home/lemon/orca/workspaces/txing-ai/feat-blog/.claude/team/reports/evidence/admin-mobile-qa-editor-bottom-390.png`
  - `/home/lemon/orca/workspaces/txing-ai/feat-blog/.claude/team/reports/evidence/admin-mobile-qa-editor-bottom-768.png`

### D3（P2，本次引入）390 博客卡片操作按钮间距偏大（20px，期望 8px）

- 复现：390 打开博客列表 → 看卡片底部「汇入/删除/去审核」按钮行。
- 实际：按钮 `margin-left` 仍为 12px，加上容器 `gap: 8px`，视觉间距约 20px。
- 期望：按钮 `margin-left: 0`，间距为 8px。
- 根因：与 D2 相同，`BlogList.vue` 纯 CSS 中
  ```css
  .post-card-actions {
    :deep(.el-button) { margin-left: 0; }
  }
  ```
  编译为 `.post-card-actions [data-v-xxx] .el-button`，不命中直接子按钮。
- 证据：
  - `/home/lemon/orca/workspaces/txing-ai/feat-blog/.claude/team/reports/evidence/admin-mobile-qa-blog-list-card-390.png`
  - `/home/lemon/orca/workspaces/txing-ai/feat-blog/.claude/team/reports/evidence/admin-mobile-qa-blog-list-390.png`

### D4（P2，UX 建议，非 spec 违规）390 知识库后台第 4 个 Tab 只露出图标

- 实际：4 个 Tab 横向滚动，390 首屏第 4 个「知识图谱」只显示图标，文字被裁切。
- 说明：spec 明确允许 Tab 横向滚动，且可滑动访问，不算功能缺陷；仅提示可发现性偏弱。
- 证据：`/home/lemon/orca/workspaces/txing-ai/feat-blog/.claude/team/reports/evidence/admin-mobile-qa-wiki-390.png`

## 已知限制 / 环境说明

- 仅使用 Chrome DevTools 设备模拟，未在真实 iOS/Android 设备验证；安全区、软键盘、手势返回未覆盖。
- CDP `Emulation.setDeviceMetricsOverride` 在 961 宽度下偶发 `innerWidth` 读数为 962；`matchMedia('(max-width: 960px)')` 判定仍正确（961 显示侧栏），未影响边界结论。
- `browser-use` 的 `dispatch_key("Escape")` 在焦点位于按钮/下拉时未触发编辑器抽屉关闭；用合成 `KeyboardEvent` 与原始 CDP `Input.dispatchKeyEvent` 均验证可关闭，判定为工具差异而非产品缺陷。
- 编辑器 390 分栏预览每栏约 180px，预览标题会横向裁切；spec 将复杂编辑列为非目标，不作为缺陷。
- 共享 Chrome 中其他残留编辑器标签页会按 30s 自动保存重写 `blog_autosave:8`，造成“恢复草稿”提示；已清理并关闭本轮测试标签页，确认为测试环境残留，不是产品缺陷。
- `pnpm build` 未重复执行；本轮没有业务代码改动。

## 测试数据清理说明

- 为验证保存/发布新建临时文章 id 11；为验证分页新建 id 12–21；均已通过后台 API 删除。
- 最终后台文章总数恢复为 **1**，仅剩真实文章 id 8。
- 文章 id 8 复核未变：
  - `status=published`
  - `visibility=public`
  - `themeKey=jj-channing-cyan`
  - `allowIngest=true`
  - `updateTime=2026-11-07T14:00:00.488+08:00`
  - `contentMd` 长度 2725
- 知识库后台仅浏览与深链跳转，未创建/修改/删除任何知识库、源、草稿、页面。
- 已清理 localStorage `blog_autosave:*`，主题恢复亮色，清除设备模拟，关闭本轮 5174 测试标签页。

## 证据清单

目录：`/home/lemon/orca/workspaces/txing-ai/feat-blog/.claude/team/reports/evidence/`

- 博客列表：`admin-mobile-qa-blog-list-{390,768,960,961,1440}.png`、`-390-dark.png`、`-card-390.png`、`-page2-390.png`
- 抽屉导航：`admin-mobile-qa-nav-drawer-{390,960,390-dark}.png`
- 编辑器：`admin-mobile-qa-editor-{390,768,960,961,1440}.png`、`-390-dark.png`、`-settings-390.png`、`-settings-open-390.png`、`-settings-390-dark.png`、`-bottom-390.png`、`-bottom-768.png`、`-more-390.png`、`-more-rewrite-pending-390.png`
- 知识库后台：`admin-mobile-qa-wiki-{390,768,960,961,1440}.png`、`-sources-390.png`、`-drafts-390.png`、`-pages-390.png`、`-graph-390.png`、`-dialog-390.png`、`-review-deeplink-390.png`
- 仪表盘：`admin-mobile-qa-dashboard-{390,768,960,961,1440}.png`
- 其他页 390：`admin-mobile-qa-users-390.png`、`-channels-390.png`、`-models-390.png`

## 建议补充到技能包（本轮未改 SKILL.md，遵循“只提交报告与截图”）

- 截图/几何测量前先 `activate_tab(current_tab())`；后台标签页 rAF 冻结会让 `matchMedia` 不更新，误判为桌面布局。
- 横向溢出必须同时测 `.el-main` 的 `scrollWidth/clientWidth`，不能只看 `documentElement`。
- 纯 CSS `<style scoped>` 里嵌套 `:deep()` 会编译成后代选择器，命中不了直接子组件根元素；新组件优先用 `lang="scss"` 或在复合选择器里写 `:deep()`。
- 移动端抽屉/弹层验收固定加两项：关闭后 `body.style.overflow` 为空；跨断点（390 → 961）后仍为空。
- 编辑器验收先排除 `blogApi.themes is not a function` 这条遗留 error，并检查系列/标签/自定义主题是否为空。
- 共享 Chrome 中其他标签页会重写 `blog_autosave:*`；清理时先关闭残留编辑器标签页再删 key。
- CDP 961 宽度可能读成 962，以 `matchMedia` + 侧栏 DOM 存在性判定边界。

## QA 后修复与复验（2026-11-07，commit `a82591f`）

QA 报告的 D1–D3 已全部修复并由 director 在浏览器复验；结论更新为 **PASS**。

| 缺陷 | 修复 | 复验 |
| --- | --- | --- |
| D1（P1，遗留）`blogApi.themes is not a function`，loadOptions 整体 reject，系列/标签/自定义主题全空 | `api/blog.js` 补公开 `themes()`（`GET /api/blog/themes`，`Detail.vue` 使用）；`BlogEditor.vue` 改用 `adminThemes()` | 编辑器重载后 `console.error`/`error`/`unhandledrejection` 监听均为 0；三个接口均 `code=0`；标签正常显示；截图 `admin-mobile-fix-editor-bottom-390.png` |
| D2（P2）底部保存条按钮未撑满 | `:deep()` 移出嵌套，编译为 `.mobile-save-bar[data-v] .el-button` | 390 下两按钮各 178px（`flex: 1 1 0%`，`margin-left: 0`），条宽 390；截图同上 |
| D3（P2）卡片操作按钮间距 20px | 同上，`.post-card-actions :deep(.el-button) { margin-left: 0 }` | 390 下三个按钮 `margin-left` 均 0，`gap: 8px`；截图 `admin-mobile-fix-blog-cards-390.png` |
| 附带：系列为空时下拉显示「0」 | 显式补 `<el-option label="不归属系列" :value="0" />` | 编辑器系列下拉显示「不归属系列」 |
| 附带：固定像素宽弹窗在 390 溢出 | 后台 22 处 `el-dialog` 宽统一 `min(Npx, 92vw)`；`BlogThemes` 弹窗窄屏 `min-width:0` + 预览横滚 + body padding 12px | 新建自定义主题弹窗 359px（92vw），body `scrollWidth=322=clientWidth`，页面 390/390；截图 `admin-mobile-fix-theme-dialog-390.png` |

D4（知识库 Tab 可发现性）按 spec 保留横向滚动，不修；后续如做 Tab 图标化再评估。

复验后 `pnpm build` 通过（35.92s，仅既有 chunk 体积警告）。

## 收尾优化：窄屏正文单栏（2026-11-07，commit `0d8d8a0`）

针对本报告「编辑器 390 分栏每栏约 180px」的已知限制，`MarkdownInput` 新增 `defaultMode`，博客编辑器在 ≤960 传 `tab`：

- 390/768：bytemd 单栏全宽（359/737px），工具栏「编辑 / 预览」切换；预览页签同样全宽，页面 390/390 无横向滚动。
- 961：自动恢复 `split`（455/455）。
- AI 改写审阅仍强制单栏源码，结束后恢复进入前的 `tab`/`split` 布局（`previousMode` 保留 tab）。
- 截图：`admin-mobile-editor-singlepane-{390,768}.png`。

## 收尾优化：知识库 Tab 完整可见（2026-11-07，commit `4734d07`）

针对 D4：≤768 隐藏 Tab 图标，4 个标签（源管理 / 草稿审核 / 已发布页 / 知识图谱）在 390 下完整显示，`navScrollWidth=341=clientWidth`，页面 390/390。截图：`admin-mobile-wiki-tabs-390.png`。D4 关闭。
