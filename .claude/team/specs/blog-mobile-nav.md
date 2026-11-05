# Spec：移动端顶部导航与暗色验收

> 状态：`done`（QA PASS，2026-11-06；报告 `.claude/team/reports/blog-mobile-nav-qa.md`）
> 负责人：`blog-director`
> 实施：`blog-ux-engineer`；QA：`blog-qa-verifier`
> 日期：2026-11-06
> 关联 backlog：P1 — 移动端顶部导航与暗色验收
> 关联设计：`docs/blog_design.md` §8.1（暗色与移动端为硬性要求）、§16 开放项 3（主题切换控件位置）

---

## 1. 背景 / 用户问题

### 1.1 代码事实

1. `static/frontend/src/layouts/HeaderLayout.vue` 第 10–22 行**硬编码 8 个一级导航**：首页、AI 对话、AI 助手、网站导航、AI 应用市场、博客、知识库、关于作者。
   - `.nav-content` 是单行 flex（`justify-content: space-between`），`.nav-menu` 无 `flex-wrap`、无横向滚动；
   - 整个文件**没有任何 `@media` 查询**，也没有折叠菜单。
2. 静态宽度估算（16px 项 + 24px gap）：导航项约 620px，logo 约 105px，左侧 gap 40px，右侧 GitHub + 头像约 104px，左右 padding 48px，**合计约 900–920px**。
   - 在 390/375 下，`.nav-left` 的 min-content 宽度已超过视口，`justify-content: space-between` 无法压缩，**右侧 GitHub / 登录 / 头像被推到视口外**，并产生页面横向滚动；
   - 未登录用户因此**在手机上够不到登录入口**，这比“导航挤”更严重。
3. `HeaderLayout` 实际服务 `/assistant`、`/websites`、`/about`、`/workflow`、`/wiki`、`/blog`（`router/index.js` 33/74/121/136/159/177 行）。
   - `/`（首页）使用 `BlankLayout` + `views/welcome-page.vue` 自有 header；hero 只有 5 个入口，**不含博客与知识库**（`welcome-page.vue` 第 103–110 行）。本 spec 不改首页。
4. 头部右侧当前只有 GitHub 图标与 `UserAvatar`：
   - 未登录 = 「登录」按钮，打开 `AuthDialog`；已登录 = 头像下拉（个人中心 / 设置 / 管理后台 / 退出）。
   - **公开站当前没有任何主题切换入口**：`ThemeDrawer` 只在 `AdminLayout` 使用；`/chat` 有独立切换按钮。
5. 暗色初始化分散在各页面：`AdminLayout`（258 行）、`welcome-page`（91 行）、`chat`（2143 行）、`websites`（134 行）、`assistant`（192 行）、`workflow/Market`（400 行）调用 `initTheme()` / `applyTheme()`。
   - **`HeaderLayout` 及其下的 `/blog`、`/wiki`、`/about` 从未调用**；
   - `index.html` 只提前给 `html` 加 `dark` 类；`dark.scss` 与暗色 EP 变量都由 `stores/theme.js` 的副作用/`applyTheme` 提供，而 `theme.js` 只在上述页面被 import；
   - 结果：用户在聊天/后台选过深色后，**直接打开或刷新 `/blog`、`/wiki`、`/about`**，`html.dark` 存在但变量仍是亮色默认值，页面按亮色渲染。SPA 内从首页进入时因为 `theme.js` 已被加载而正常，所以问题只在“直达/刷新”路径，容易被遗漏。
6. 内容页本身已做移动端适配，不是本轮主要缺口：
   - 博客列表 `@media` 960/720（`views/blog/index.vue` 532/546 行）；
   - 博客详情 1024 隐藏 TOC、720 调 padding（`views/blog/Detail.vue` 691/697 行）；
   - 知识库列表 720（`views/wiki/index.vue` 447 行）、详情 1024/720（`views/wiki/Detail.vue` 366/372 行）；
   - `AiCompanion` 抽屉在 `≤720px` 时宽度 100%（`components/blog/AiCompanion.vue` `syncDrawerSize`）。
7. `AdminLayout` 是桌面优先：固定 220px 侧栏 + 宽表格 + 沉浸式编辑器；375 下整体不可用。这是独立课题，不在本轮。
8. 已知主题坑（`docs/blog_design.md` §15）：`--el-color-primary-rgb` 是坏值，透明染色必须用 `color-mix()`；scoped 样式里 `:global(.dark)` 会坍缩成全局规则，暗色选择器必须写成 `html.dark &`。

### 1.2 手机端用户问题

- **读者（最常见路径：从分享链接直接打开文章）**：头部溢出，登录/头像不可见；想在文章、知识库、博客列表之间移动，只能依赖浏览器返回键。
- **读者**：8 个入口没有任何折叠，手机上无法一屏看到，也没有「我现在在哪个栏目」的提示。
- **读者**：深色用户在手机上刷新文章页会被打回亮色，与聊天/后台的深色体验割裂；而且公开站没有切换入口，想改回来也无从下手。
- **作者**：手机打开后台无法完成编辑/审核；本轮明确不做，先记录为 P2。

### 1.3 为什么本轮做它

`docs/blog_design.md` 把「移动端、暗色」列为硬性要求，但博客模块连续几轮迭代都集中在功能闭环（汇入、空态、问答），公开站的移动端入口与暗色直达一直没验收。这一轮不新增业务能力，只把**进入内容的第一屏**修好：手机上能导航、能登录、能在深浅色之间保持一致。

### 1.4 对标

- 掘金 / Medium：移动端顶部只保留品牌 + 头像，其余入口收进抽屉或底部 Tab；当前栏目在菜单内有明确高亮。
- Linear / Vercel：抽屉带遮罩、Esc 关闭、焦点陷阱；断点切换时无布局残留。
- Element Plus 官方 Drawer：自带 scroll lock、焦点陷阱、遮罩关闭，直接复用优于自研。

只借鉴信息架构与交互，不照搬视觉。

---

## 2. 方案（含交互细节）

### 2.1 形态与断点

| 视口 | 头部 | 导航 |
|---|---|---|
| `> 960px` | 现状：logo + 8 项横排 + GitHub + 头像 | 不变，active 下划线 |
| `≤ 960px` | logo + 主题切换（可选）+ GitHub + 登录/头像 + 汉堡 | 隐藏横排，点击汉堡从右侧滑出抽屉，纵向 8 项 |

- **断点取 960px**：8 项 + 右侧控件静态估算约 900–920px，960 处仍有约 40px 余量；与博客列表既有 960 断点一致。961–1024 仍显示完整导航，不做“过早折叠”。
- **形态选抽屉，否决另两种**：
  - 横向滚动：首屏只能看到约 3 项，隐藏项无提示；滑动与页面手势冲突；当前项容易滚出视口。
  - 底部 Tab：8 项超出移动端 4–5 项上限；与右下角「问博客」悬浮球、iOS 底部工具栏冲突；还要改所有内容页底部 padding。
- **复用 `el-drawer`（Element Plus 2.13.7）**，不自研 overlay：自带遮罩、Esc 关闭、焦点陷阱、body 滚动锁。
  - **必须 `append-to-body`**：`.nav-header` 有 `backdrop-filter: blur(10px)`，会为 fixed 后代创建包含块；不 teleport 到 body 时，抽屉与遮罩会被限制在 64px 高的头部内。
  - 参数：`direction="rtl"`、`size="min(84vw, 320px)"`、`:with-header="false"`、`append-to-body`；遮罩点击与 Esc 使用默认开启。
- **不做吸顶**：文章详情的阅读进度条固定 `top: 56px`，标题锚点使用 `scroll-margin-top: 96px`；吸顶会与两者冲突，需要独立设计（见非目标/Open Questions）。

### 2.2 导航项单一数据源

当前 8 个 `router-link` 在模板里逐个书写，桌面与抽屉若各写一份必然漂移。改为在 `HeaderLayout.vue` 的 script 中定义：

```js
const navItems = [
  { label: '首页', to: '/', exact: true },
  { label: 'AI 对话', to: '/chat' },
  { label: 'AI 助手', to: '/assistant' },
  { label: '网站导航', to: '/websites' },
  { label: 'AI 应用市场', to: '/workflow' },
  { label: '博客', to: '/blog' },
  { label: '知识库', to: '/wiki' },
  { label: '关于作者', to: '/about' }
]
```

- 桌面与抽屉都 `v-for` 渲染；**不改变顺序、文案、目标路由**。
- 当前项判定：`exact` 项 `route.path === to`；其余 `route.path === to || route.path.startsWith(to + '/')`，覆盖 `/blog/archive`、`/blog/:slug`、`/wiki/:slug`、`/workflow/:id/execute`。
- 桌面端 active 视觉沿用现有下划线，行为不变。

### 2.3 头部布局（移动端）

`≤960px` 时从左到右：

1. logo（字号 20px，保留渐变字）；
2. 右侧组（gap 12px）：主题切换按钮（仅决策 3 通过时）→ GitHub 图标 → `UserAvatar`（登录 / 头像）→ 汉堡按钮（40×40，最右）。

- **登录/头像始终留在头部条上，不放进抽屉**：抽屉未打开时也能完成登录、进入个人中心；复用现有 `UserAvatar` 与 `AuthDialog`，不新增鉴权逻辑。
- `nav-content` 左右 padding 从 24 改为 16；右侧组 gap 从 24 改为 12（桌面保持原样）。
- 375/390 宽度下静态宽度约 105（logo）+ 150（右侧组）+ 32（padding）≈ 287，留有充足余量；320px 仍可容纳，**不隐藏登录入口**。
- GitHub 保留为图标并加 `aria-label="在 GitHub 上查看"`；tooltip 只在 hover 设备显示（触屏上不出现悬浮层）。

### 2.4 抽屉结构与视觉

- 自定义头部：左侧品牌 `Txing AI`（沿用头部渐变字），右侧关闭按钮（`Close` 图标，40×40，`aria-label="关闭导航菜单"`）。
- 导航区：`<nav id="mobile-nav" aria-label="主导航">`，8 个 `router-link`：
  - 每项最小高度 48px、字号 15px、圆角 10px、水平内边距 14px、项间距 4px；
  - 当前项：文字 `var(--el-color-primary)`，背景 `color-mix(in srgb, var(--el-color-primary) 9%, transparent)`，左侧 3px 主色竖条用 `::before` 绘制（不占布局），并带 `aria-current="page"`；
  - 非当前项：`var(--el-text-color-regular)`；hover/focus 使用同款浅底。
- 底部不放重复入口；GitHub 留在头部条，抽屉只承担导航。
- 抽屉背景 `var(--el-bg-color)`，分隔线 `var(--el-border-color-lighter)`，遮罩用 EP 默认。
- **样式作用域**：EP 抽屉 teleport 到 body，scoped 属性不可靠。抽屉相关样式统一写在**非 scoped** 的 `<style>` 块中，全部以 `.nav-drawer` 前缀限定；不使用 `:global(.dark)` 嵌套（已知坍缩坑），暗色完全由 EP 变量驱动。

### 2.5 交互与可访问性

- 汉堡按钮：`<button type="button">`，带 `aria-label`（开/关随状态切换）、`:aria-expanded`、`aria-controls="mobile-nav"`。
- 关闭路径：
  1. 点击汉堡按钮；
  2. 点击遮罩（EP `close-on-click-modal` 默认 true）；
  3. Esc（EP `close-on-press-escape` 默认 true）；
  4. 点击任一导航项；
  5. 路由变化后自动关闭（`watch(() => route.path, ...)`，防止 HeaderLayout 被复用时抽屉残留）；
  6. 视口放大到 `>960px` 时自动关闭（`matchMedia('(min-width: 961px)')` 监听，卸载时移除）。
- 滚动锁：使用 `el-drawer` 默认 `lock-scroll`，不自写 `body.style.overflow`，避免与 EP 的 padding 补偿冲突。
- 焦点：EP focus trap 保证 Tab 不逃出抽屉；关闭后焦点回到汉堡按钮（EP `onCloseAutoFocus` 默认行为，QA 需实测）。
- 动画：沿用 EP 默认滑入；`prefers-reduced-motion: reduce` 下不做额外自定义动画。
- 图标：汉堡 `Menu`、关闭 `Close`（`@element-plus/icons-vue`，已全量注册）。

### 2.6 暗色

1. **`HeaderLayout` 在 setup 阶段同步调用 `themeStore.initTheme()`**（与 `views/websites/index.vue` 134 行同模式，不放在 `onMounted`）。
   - 作用：`/blog`、`/wiki`、`/about` 直达或刷新时，在首帧前应用已保存的深色与主题色，并加载 `dark.scss`；
   - 不改 `main.js` 的全局初始化策略（影响面大，见 Open Questions）。
2. 新增样式只用 EP 语义变量：`--el-bg-color`、`--el-text-color-primary/regular/secondary`、`--el-border-color-lighter`、`--el-color-primary`，透明色用 `color-mix()`；**禁止 `--el-color-primary-rgb`**。
3. 头部 `border-bottom` 的硬编码 `rgba(255, 255, 255, 0.1)` 改为 `var(--el-border-color-lighter)`，亮/暗一致。
4. **主题切换（仅决策 3 选 A 时）**：头部右侧增加一个图标按钮（`Sunny` / `Moon`），点击 `themeStore.toggleTheme()`；`aria-label` 随状态变化（「切换到深色模式」/「切换到浅色模式」），桌面与移动同位置。不引入完整 `ThemeDrawer`、不做主题色选择。

### 2.7 分工

| 角色 | 范围 |
|---|---|
| `blog-ux-engineer` | 仅 `layouts/HeaderLayout.vue`：navItems 抽取、移动端抽屉、`initTheme()`、可选主题按钮、样式 |
| `blog-backend-engineer` | 无 |
| `blog-qa-verifier` | 375/390/320 + 1440；亮/暗；直达与站内跳转；抽屉交互与 a11y；报告落盘 |

---

## 3. 数据 / API 变更

- **不新增接口、表、字段、路由；不改 Swagger；不改后端。**
- 不新增第三方依赖：复用 `element-plus`（`el-drawer`、图标）、`UserAvatar`、`useThemeStore`。
- 代码改动预期集中在单个文件 `HeaderLayout.vue`（若含主题按钮也不需要新文件）。

---

## 4. 非目标

- 不做 `AdminLayout` 移动端（侧栏抽屉、表格横向滚动/卡片化、编辑器移动端）；仅作为 P2 记录。
- 不做吸顶（sticky）头部；会与阅读进度条、锚点偏移冲突，需单独 spec。
- 不做底部 Tab、不做手势滑动切换。
- 不改导航文案、顺序、目标路由；不改断点以外的桌面布局。
- 不改欢迎页 hero 的 5 个入口（缺博客/知识库，见 Open Questions）。
- 不把主题初始化提升到 `main.js` 全局层。
- 不在公开站引入完整 `ThemeDrawer` / 主题色选择器。
- 不改博客/知识库内容页布局，只修暗色下暴露的问题。
- 不改 `/profile` 等自建 header 的页面。

---

## 5. 关键决策（已确认）

> 2026-11-06 老板确认：只改 `HeaderLayout`（AdminLayout 留 P2）；`≤960px` 汉堡 + 右侧抽屉；公开站新增紧凑明暗切换按钮。

### 决策 1：本轮范围是否只覆盖公开站 HeaderLayout？

- **推荐 A：只改 `HeaderLayout.vue`。**
  理由：8 项导航溢出与暗色直达问题都集中在公开站；后台是桌面优先的作者工具，375 下的问题是侧栏 + 表格 + 编辑器，属于另一个量级，混在本轮会拖长验收且无法一次做好。
- 备选 B：同时做 `AdminLayout` 移动端。
  代价：需要侧栏抽屉、表格横向滚动/卡片化、编辑器移动端三套设计，至少再拆 2–3 个任务。

> 默认按 A 实施；B 转为 backlog P2「后台移动端可用性」。

### 决策 2：断点与菜单形态？

- **推荐 A：`≤960px` 汉堡 + 右侧抽屉（复用 `el-drawer`），当前项在抽屉内高亮。**
  理由：8 项在手机上一屏放不下；抽屉可承载全部入口且能表达当前项；EP 自带遮罩/Esc/焦点/滚动锁，成本最低。
- 备选 B：横向滚动导航。实现更小，但隐藏项无提示、与手势冲突。
- 备选 C：底部 Tab。最多 4–5 项，与「问博客」悬浮球和 iOS 工具栏冲突。

> 默认按 A；若要调整断点（如 1024），只需改一个媒体查询与 matchMedia，不影响结构。

### 决策 3：公开站是否新增主题切换入口？

- 现状：公开站**没有任何主题入口**；深色只能从聊天/后台设置，且直达博客页不生效（见 1.1 第 5 条）。
- **推荐 A：本轮新增一个紧凑的日/月图标按钮（桌面头部 + 移动头部同位置），只切换明暗，不引入完整主题设置。**
  理由：移动端用户无法进入后台，若不加入口，深色是“只能设一次、无法改回”的状态；同时顺带完成暗色验收的最后一环。成本约一个按钮 + 一个图标。
- 备选 B：只修 `initTheme()`，不加开关。本轮更小，但公开站依旧无法切换主题。

> 若选 B，验收标准第 4 条去掉“切换”部分；暗色直达修复仍必须做。

---

## 6. 验收标准

1. **移动端导航（375 / 390 / 320）**：任一 HeaderLayout 页面无横向滚动；首屏头部可见 logo、登录/头像、汉堡按钮；抽屉中 8 项全部可达，点击后正确跳转且抽屉自动关闭；当前栏目在抽屉中高亮并带 `aria-current`；桌面 8 项导航不再出现在窄屏。
2. **抽屉交互与可访问性**：汉堡、遮罩、Esc 三条关闭路径均有效；打开时背景不可滚动；Tab 焦点不逃出抽屉，关闭后回到汉堡按钮；视口放大到 `>960px` 时抽屉关闭并恢复桌面导航；控制台无 error。
3. **桌面回归（1440 与 961）**：导航顺序、文案、下划线、间距与改造前一致；`/blog/archive`、`/blog/:slug`、`/wiki/:slug`、`/workflow/:id/execute` 仍高亮正确父级；头部高度与内容页顶部留白不变。
4. **暗色链路**：`localStorage.theme=dark` 后直接打开/刷新 `/blog`、`/blog/:slug`、`/wiki`、`/wiki/:slug`、`/about`，头部、抽屉、页面均为深色且无首帧白闪；亮色不回归；无硬编码颜色；若启用主题按钮，可在不刷新情况下切换并持久化，欢迎页与聊天页的深色行为不变。
5. **质量门禁**：`pnpm build` 通过；改动仅限 `HeaderLayout.vue`（可选主题按钮不新增文件）；QA 报告写入 `.claude/team/reports/blog-mobile-nav-qa.md`，覆盖 375/390/1440、亮/暗、直达/站内跳转。

---

## 7. Open Questions

1. **欢迎页入口缺失**：hero 只有 5 个入口（无博客/知识库），手机用户从首页无法直接进入博客。是否下一轮补齐到与导航一致？本轮不改。
2. **吸顶头部**：长文读到一半要回顶部才能开导航。吸顶需要同时处理阅读进度条（`top: 56px`）与标题锚点（`scroll-margin-top`），建议独立 spec。
3. **主题入口的长期形态**：若决策 3 选 B，公开站仍无切换入口；是否留给后续「主题设置」统一设计（对应 `docs/blog_design.md` §16 开放项 3）。
4. **`initTheme()` 是否提升到 `main.js`**：可覆盖 `/login`、`/profile` 等未初始化的页面，但影响全站首屏，建议单独立项评估。
5. **`/profile` 等自建 header**：是否统一到公共导航组件？本轮不涉及。
6. **iOS Safari 真机**：安全区、动态地址栏、滚动锁本环境只能模拟；QA 需把真机项标为环境限制，不能假报通过。
7. **320px 极窄屏**：是否隐藏 GitHub 图标以换取更大触控间距？默认保留，QA 实测后按结果微调。
