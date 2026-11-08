# Spec：可访问性与点按区补完（P3-1 / P3-2 / P3-3）

> 状态：`done`（2026-11-08，浏览器验收 PASS；报告 `.claude/team/reports/blog-a11y-polish-qa.md`）
> 日期：2026-11-08
> 来源：`.claude/team/reports/blog-ux-audit-2026-11-08.md` P3-1 / P3-2 / P3-3

---

## 1. 范围

1. **P3-1 语义 landmark**：公开站所有页面没有 `<main>`，读屏用户无法跳过导航直达正文（封面 `alt=""` 已在阅读端修复批次完成）。
2. **P3-2 点按区偏小**：筛选项 31px、搜索按钮 36px、「全部文章」14px、wiki「返回博客」22px、头部导航 31px、归档返回链接 19px、标签胶囊 34px，均低于触屏 44px 推荐值。
3. **P3-3 wiki 单卡分组**：1440 下只有一个词条的分组仍占 3 列中的 1 列，右侧两个空列像「没加载完」。

非目标：完整 WCAG 审计、读屏器实机、键盘焦点顺序调整、AdminLayout 语义。

## 2. 方案

### 2.1 `<main>` landmark

- `layouts/HeaderLayout.vue` 的 `.layout-content` 由 `<div>` 改为 `<main>`：公开站（`/blog`、文章详情、`/wiki`、`/about`、归档/系列/标签）共用同一布局，一次改动全覆盖。
- AdminLayout 后台不改（独立滚动容器与结构）。

### 2.2 触屏点按区补到 44px（视觉尺寸不变）

用透明伪元素扩展命中区域，不改变字号、间距与排版：

| 元素 | 原高度 | 扩展后 |
|---|---|---|
| `.filter-pill`（全部/系列/标签） | 31 | 45（`inset: -7px 0`） |
| `.search-chip` | 31 | 45 |
| `.search-toggle`（移动搜索钮） | 36 | 44（`inset: -4px`） |
| `.filter-chip`（系列/标签胶囊） | 34 | 44（`inset: -5px 0`） |
| `.section-link`（全部文章） | 14 | 44（`inset: -15px 0`） |
| `.menu-item`（头部导航） | 31 | 45（`::before inset: -7px 0`，避免与 active 下划线的 `::after` 冲突） |
| `.toolbar-link`（wiki 返回博客） | 22 | 44（`inset: -11px 0`） |
| `.header-link` / `.state-link`（归档/系列/标签返回与空态链接） | 19 | 43（`styles/blog/public.scss` 统一加 `inset: -12px 0`） |

- 横向不扩展，避免相邻元素命中区互相覆盖；纵向扩展后实测未压到下方搜索框（390 搜索展开时输入框区域仍命中 `INPUT`）。

### 2.3 wiki 单卡跨列

```css
@media (min-width: 721px) {
  .wiki-grid:has(.wiki-card:only-child) .wiki-card { grid-column: span 2; }
}
```
- 单卡从 364px 宽扩到 742px（占 3 列中的 2 列），既不撑满整行、也不再显得缺内容；窄屏单列布局不受影响。

## 3. 验收标准与结果

| # | 标准 | 结果 |
|---|---|---|
| 1 | `/blog`、文章详情、`/wiki`、`/about`、`/blog/archive`、`/blog/tags/ai` 均恰好 1 个 `<main>` | PASS：6/6 路由 `main` 数 = 1，`h1` 数 = 1 |
| 2 | 各小目标元素扩展后的命中区可命中自身 | PASS：`elementFromPoint` 探测 pill(y-5)/chip(y-4)/toggle(y-3)/section-link(y-12)/toolbar-link(y-9)/header-link(y-9) 均返回目标元素 |
| 3 | 扩展后不影响正常点击与布局 | PASS：390 点「标签」胶囊切换成功并展开 23 个 chip；「全部文章」点击生效（可见 tab 下 smooth 滚动到 y=1529）；390 搜索展开时输入框区域仍命中 `INPUT`；无横向溢出 |
| 4 | wiki 单卡分组跨列，多卡分组不变 | PASS：两个单条分组卡片宽 742（原 364），6 条分组仍为 3×364 |
| 5 | 亮/暗、390/1440 视觉不变 | PASS：截图对比无可见变化 |
| 6 | 控制台 0 error、build 通过 | PASS：`pnpm build` 33.94s |

## 4. 变更记录

| 日期 | 变更 |
|---|---|
| 2026-11-08 | 立项并实现：HeaderLayout `<main>`、7 类小目标点按区扩展、wiki 单卡 `span 2`；完成浏览器验收与截图留档。 |

## 5. 观察项（P3）

1. 点按区通过伪元素扩展，`getBoundingClientRect` 仍返回原尺寸，后续做自动化 a11y 扫描时需用命中测试而不是 rect 判断。
2. 平滑滚动在隐藏标签页不会推进（rAF 被节流），属测试环境假象；可见状态下正常。
3. `:has()` 需要 Chrome 105+/Safari 15.4+/Firefox 121+；不支持时退化为原三列布局，无破版风险。
