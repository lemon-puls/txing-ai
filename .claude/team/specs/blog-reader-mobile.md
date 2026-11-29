# Spec：阅读端移动体验（文章页 TOC 抽屉 / 阅读设置 / 图片灯箱）

> 状态：`done`（2026-11-08，QA PASS，报告 `.claude/team/reports/blog-reader-mobile-qa.md`；P2-1/P2-2 已修复复验）
>
> 负责人：`blog-director`
> 实施：`blog-ux-engineer`；QA：`blog-qa-verifier`
> 日期：2026-11-07
> 关联 backlog：P2 — 阅读端移动体验
> 前序能力：文章详情系列连载 UI（done）、后台移动端（done，右侧 fixed 抽屉经验可复用）

---

## 1. 背景

文章页桌面端体验完整（主题、右侧双目录、系列导航），但 ≤1024px 下：

- 右侧目录（文章 TOC + 系列目录）直接 `display:none`，长文在手机上没有导航手段，只能硬滚；
- 没有字号/行距调节，手机小字长文阅读吃力；
- 图片只能看缩在正文里的尺寸，无灯箱放大。

## 2. 方案（纯前端，零后端、零新依赖；只动 `views/blog/Detail.vue`，灯箱可拆 `components/blog/` 子组件）

### 2.1 TOC 抽屉（≤1024px）

- 触发：右下角悬浮圆钮（fixed，`right:16px; bottom:24px`，主色底白「目录」图标），仅当 `toc.length || seriesOutline.length` 且 ≤1024px 时渲染；桌面 >1024 不出现。
- 抽屉：`el-drawer` `direction="rtl"`、`size="min(82vw, 320px)"`、`append-to-body`、`:with-header="false"`；内容复用桌面 aside 的两块结构（系列目录在上、文章目录在下，分隔线），当前篇高亮逻辑原样保留。
- 点击目录项 / 系列项：`jump()` 定位后关闭抽屉；Esc / 遮罩关闭（el-drawer 自带）。
- 桌面 aside 行为完全不变（>1024 仍是固定侧栏）。
- 注意：桌面目录用 `scrollIntoView` 的 `jump(id)` 在抽屉关闭后定位可能被抽屉过渡打断——点击后先 `drawerVisible=false` 再 `nextTick` 后 `jump`。

### 2.2 阅读设置（字号 + 行距）

- 入口：文章 header 的 `.article-actions` 行内、主题选择器旁新增「字号」按钮 + `el-popover`（宽 ~260px）：两个 `el-segmented`（或 radio-group）：
  - 字号：小 / 标准 / 大 / 特大 → 15 / 16 / 17.5 / 19px
  - 行距：紧凑 / 标准 / 宽松 → 1.65 / 1.8 / 1.95
  - 「恢复默认」文字按钮。
- 应用：`.article-main` 上绑定 `:style="{ '--reader-fs': …, '--reader-lh': … }"`；正文 `.markdown-body { font-size: var(--reader-fs); line-height: var(--reader-lh); }`；标题/代码块用 `em` 相对值跟随缩放（h1-h4、pre code 取 `0.9em` 左右），不写死 px。
- 持久化：全局 key `blog_reading`（JSON `{fs:'md', lh:'normal'}`），**读者偏好、全站生效**；默认值不写入（与 READER_THEME_KEY 同款语义）。
- ⚠️ 持久化只挂**设置控件的 change 事件**（或「恢复默认」），禁止挂 `watch`——否则默认值初始化会写 key（系列连载 O2 的教训）。
- 影响范围仅正文 `.markdown-body`（文章页），不碰评论区（无）、知识库页、后台。

### 2.3 图片灯箱（MVP）

- 事件委托：`.article-main` 上监听 `click`，`e.target.closest('.markdown-body img')` 命中且不在 `a` 内 → 打开灯箱。
- 灯箱（建议子组件 `components/blog/ImgLightbox.vue`）：fixed 全屏遮罩 `rgba(0,0,0,.86)`，图片 `max-width:92vw; max-height:88vh; object-fit:contain` 居中；关闭：遮罩点击、Esc、右上 X（`aria-label`）；`body` 滚动锁（保存/复位原值模式）。
- 同篇文章多图：左右箭头（`prev/next`，端点隐藏）+ 底部 `n / total` 计数；图片列表打开时从 `.article-main .markdown-body img` 收集 `src`（含 alt 作 aria）。
- 不做缩放/拖拽/手势（非目标）；打开用 opacity 过渡淡入（防 backdrop-filter 残影教训，这里纯色遮罩无 filter，正常过渡即可）。
- z-index 高于 el-drawer（EP 弹层 ~2000+，用 3000）；暗色无需特殊处理（深色遮罩 + 白边距）。

## 3. 非目标

- 不做 TOC 滚动高亮（scrollspy）、不做灯箱缩放手势、不做夜间模式以外的排版主题、
- 不改 `MarkdownViewer` 共享组件（wiki/about 后台共用）、不加依赖、不动后端、
- 不做字体选择（仅字号）、不做页宽调节。

## 4. 验收标准

1. ≤1024 出现目录悬浮钮，抽屉含系列+文章两目录，点击项跳转正确且抽屉关闭；>1024 无悬浮钮、aside 原样。
2. 阅读设置四档字号×三档行距即时生效且刷新后保持；「恢复默认」删 key 回到站点基线；**默认态（无偏好 key）与历史版本逐像素一致**——桌面 17px/1.85、≤720 16px/1.8（「标准」档不注入覆盖变量，字号/行距回退 themes.scss 的 `--blog-font-size/--blog-line-height`）；文章自带主题、代码高亮不受影响（掘金主题代码块 `calc(12px * var(--reader-code-scale, 1))` 跟随，默认档=12px 不变）。
3. 正文图片点击开灯箱：多图可前后翻、计数正确、遮罩/Esc/X 关闭、滚动锁无残留（跨断点与抽屉交互后仍无）；`a > img` 不触发灯箱。
4. 390/768/1024/1440 无横向溢出（documentElement + `.article-main`）；悬浮钮不遮正文末尾与 prev/next 卡。
5. 暗色：抽屉、popover、灯箱、悬浮钮正常；`html.dark` 无白底白字。
6. 桌面 1440 回归：与 `HEAD^` 基线一致（aside、主题选择、系列 UI 不变）。
7. 控制台 0 error；`pnpm build` 通过；wiki 详情页（共用 MarkdownViewer）不受影响（回归打开一次）。

## 5. 已知坑

- 暗色自绘底色 `color-mix`/`--el-fill-color-light`，禁 `primary-rgb`、`--el-fill-color-blank`、`--el-border-color-lighter`。
- `el-drawer` teleport → 样式放非 scoped 或用 `:deep` 于全局前缀类；EP focus-trap 与自定义交互的坑已知。
- 滚动锁：保存/复位原值 + `onBeforeUnmount` 兜底（编辑器抽屉 38cc4f0 教训）。
- localStorage 写入仅挂显式 change（O2 教训）。
- 浏览器验证前 `activate_tab(current_tab())`；跨 reload console 探针用 `addScriptToEvaluateOnNewDocument`。

## 7. 实施裁决与变更记录

| 日期 | 变更 |
|---|---|
| 2026-11-07 | 实施提交 `5284a3c`（Detail.vue + ImgLightbox.vue）。总监裁决三项偏离：① FAB 位置 bottom:24→**88**（避开每页常驻的 AiCompanion 触发器 right:28/bottom:28，改为其上方堆叠）——**追认**；② 字号档位重定义：**标准=站点基线不注入变量**（spec 原稿「标准=16/1.8」会把存量读者 17px/1.85 静默压到 16px，已否决），小15/标准=基线/大18.5/特大20，行距 紧凑1.65/标准=基线/宽松2.0（`0d0949a`）；③ 掘金主题代码块 12px 用 `calc(12px * var(--reader-code-scale, 1))` 跟随——**追认**（共享 blogThemes.js 不可改）。④ el-popover 暗色白底为全站通病，本轮只修自己组件，扩散另立项。 |
| 2026-11-07 | 总监浏览器复验：默认态 17px/31.45px（桌面）/16px/28.8px（390）、大+宽松 18.5/37、代码块 13.88px、刷新保持、恢复默认删 key 回基线、FAB 390 正常、无横向溢出。 |
| 2026-11-08 | 独立 QA 7/7 PASS（`40a040c`），P2×2：授权掘金主题绝对 px 致字号档无效、主题 h1 max-content 窄屏裁切。 |
| 2026-11-08 | P2-1/P2-2 修复复验（`7b831c4`）：主题 CSS 字号改 `calc(Npx * var(--reader-text-scale,1))`（标准档=1 基线不变，特大 p 17.5/h1 30）、jj 主题 h1 改 fit-content + max-width 可换行、内部溢出 785→358；自定义主题不参与换算（保持作者原样）。 |

## 6. 分工与交付

| 角色 | 交付 |
|---|---|
| `blog-ux-engineer` | `Detail.vue` + `ImgLightbox.vue` 实现；自测 390/768/1024/1440 × 亮/暗 截图 |
| `blog-qa-verifier` | 验收 7 条逐项；报告 `.claude/team/reports/blog-reader-mobile-qa.md` |
| `blog-director` | 验收、状态流转、技能包更新 |
