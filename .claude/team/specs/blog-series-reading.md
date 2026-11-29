# Spec：系列连载阅读体验

> 状态：`done`（2026-11-07，QA PASS，报告 `.claude/team/reports/blog-series-reading-qa.md`；O1/O2 观察项已修复复验）
>
> 负责人：`blog-director`
> 实施：`blog-ux-engineer`；QA：`blog-qa-verifier`
> 日期：2026-11-07
> 关联 backlog：P1 — 系列连载阅读体验
> 前序能力：系列管理（后台）、`/blog/series/:slug` 系列落地页、文章详情页（主题/TOC/相关推荐）

---

## 1. 背景与用户问题

系列（series）数据与落地页已存在，但读者点进系列里的某篇文章后：

- 不知道自己是「第几篇 / 共几篇」，没有连载进度感；
- 读完只能滚回顶部点系列名，或返回系列页再选下一篇，连载被「断开」；
- 桌面端右侧只有文章目录（TOC），看不到整个系列的目录，无法快速跳篇。

对标：掘金小册（顶部系列卡 + 章节）、Vue/MDN 文档（右侧章节导航 + 文末上一篇/下一篇）、少数派专栏。

## 2. 方案（纯前端，零后端改动）

数据源：复用 `GET /api/blog/articles?series=<slug>&pageSize=50&page=N`（公开已发布、按 `series_order ASC, published_at ASC` 排序；`pageSize` 上限 50）。`Detail.vue` 在拿到 `article.series` 后拉取（`total > 50` 时翻页补齐），本组件内用完即弃，不做全局缓存。

### 2.1 文章顶部「系列卡」（有系列才显示）

- 位置：文章 header 之上（`.article-main` 第一个元素，meta 行之上）。
- 内容：`《系列标题》` + `第 N / M 篇` + 「查看系列 →」链接（`/blog/series/:slug`）；标题行可点击进系列页。
- 样式：圆角卡片、左侧主色竖条或书册图标；背景 `color-mix(primary 4%, --el-bg-color)`（勿用 rgba(primary-rgb)，见坑）。
- 当前篇进度：可选加一条细进度条 `N/M` 宽度比例，增强「连载感」。

### 2.2 文末「上一篇 / 下一篇」

- 位置：相关推荐区块之后、footer 之前。
- 左卡「← 上一篇」：标题 + 序号；右卡「下一篇 →」：标题 + 序号；无对应篇时该侧渲染占位（不可点）或隐藏（二选一：**首篇隐藏上一篇、末篇隐藏下一篇**，居中剩余一张卡）。
- 卡片可整卡点击，`router-link` 到目标文章；hover 主色描边。
- 当前篇不在公开列表中（`currentIndex === -1`，如密码篇）时：整个 prev/next 区块不渲染（避免错位语义），系列卡与目录仍显示。

### 2.3 桌面右侧「系列目录」（>1024px 且有系列才显示）

- 现有 `.toc-aside` 改造为两个区块堆叠：`系列目录`（有系列时）+ `文章目录`（有 TOC 时）；两者都无则不渲染 aside（现状逻辑保持）。
- 系列目录项：`序号 + 标题`（超长省略），当前篇高亮（主色 + `color-mix(primary 10%, transparent)` 底），当前篇自动 `scrollIntoView`（`block: 'nearest'`，仅首次进入时）。
- 系列目录容器 `max-height: min(420px, 45vh)` 内部滚动，避免长系列把 TOC 顶出视口。
- 只有系列目录没有 TOC 时 aside 也要显示（现有 `v-if="toc.length"` 条件改为 `toc.length || seriesOutline.length`）。

### 2.4 移动端（≤1024px）

- aside 现状已隐藏，不加抽屉（本轮非目标）；读者靠顶部系列卡 + 文末 prev/next 串联。
- ≤720px：系列卡与 prev/next 卡单列堆叠，390 下无横向溢出。

## 3. 非目标

- 不改后端接口、不加系列大纲接口；
- 不做系列页（`Series.vue`）重设计（现页已可用）;
- 不做「自动滚动同步双目录」「阅读位置记忆」；
- 不做键盘 ←/→ 翻篇（与浏览器历史导航冲突，后续再议）；
- 不处理草稿/私密篇在目录中的展示（公开列表天然过滤）。

## 4. 验收标准

1. 有系列的文章：顶部系列卡（含 N/M）、文末 prev/next、桌面右侧系列目录全部出现且指向正确；无系列文章三者均不出现，页面与现状完全一致。
2. 首篇无「上一篇」、末篇无「下一篇」；中间篇两侧齐全。
3. 密码/私密篇进入时（能打开详情的前提下）prev/next 不渲染、无 JS 错误。
4. 系列目录当前篇高亮 + 首次进入滚动到可见；点击目录项/prev/next 正确跳转。
5. 长系列（>50 篇）目录完整（前端翻页拉全）；本轮用现有数据（1 篇）验证逻辑路径即可。
6. 暗色：系列卡、目录高亮、prev/next 卡无白底白字。
7. 390/768/1440 三档无横向溢出；1440 桌面回归外观不变；控制台无 error；`pnpm build` 通过。

## 5. 已知坑（实现时遵守）

- 暗色自绘底色用 `color-mix`，勿用 `--el-color-primary-rgb`（坏值）或 `--el-fill-color-blank`（不反转）。
- `blogApi.list` 已存在（`Series.vue` 同款用法），不要新建 API 方法。
- `currentIndex` 按 `slug === route.params.slug` 匹配（不用 id，防深链习惯不一致）。
- 系列数据加载失败静默降级：三块 UI 全部不渲染，不影响正文阅读；`console.error` 不要刷屏（单条即可）。
- 详情页有 `reading-progress` 与滚动监听：插入系列卡后确认锚点跳转（`jump(id)`）不受布局位移影响（`scrollIntoView` 自适应，无需改）。
- 验证前 `activate_tab(current_tab())`。

## 6. 分工与交付

| 角色 | 交付 |
|---|---|
| `blog-ux-engineer` | `views/blog/Detail.vue` 实现 + 自测截图（有系列/无系列 × 390/1440 × 亮/暗） |
| `blog-qa-verifier` | 验收项逐条浏览器验证；报告 `.claude/team/reports/blog-series-reading-qa.md` |
| `blog-director` | 验收、状态流转、技能包更新 |

## 7. 变更记录

| 日期 | 变更 |
|---|---|
| 2026-11-07 | 立项并实施（`d481999`）；QA 7/7 PASS + 密码篇实测通过（`421663b` 报告），2 条 P2 观察（O1 失败弹全局 toast、O2 主题按文章记忆） |
| 2026-11-07 | O1/O2 修复并浏览器复验（`3f844d0`）：silent 调用级标记 + 读者主题全局 key（仅显式换主题持久化，防 init 污染）；数据已清理 |
