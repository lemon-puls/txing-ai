# QA：可访问性与点按区补完（P3-1 / P3-2 / P3-3）

- 结论：**PASS**（6/6，无 P0–P2）
- spec：`.claude/team/specs/blog-a11y-polish.md`
- 审计原问题：`.claude/team/reports/blog-ux-audit-2026-11-08.md` P3-1 / P3-2 / P3-3
- 日期：2026-11-08
- 方式：浏览器验收（browser-use / CDP 9223，前端 5174；命中测试用 `elementFromPoint`）

---

## 1. `<main>` landmark

| 路由 | `<main>` | `<h1>` |
|---|---|---|
| `/blog` | 1 | 1 |
| `/blog/sse-streaming-chat-api` | 1 | 1 |
| `/wiki` | 1 | 1 |
| `/about` | 1 | 1 |
| `/blog/archive` | 1 | 1 |
| `/blog/tags/ai` | 1 | 1 |

`main` 矩形实测 `y=64`（顶栏之下）、宽 1434，覆盖正文区。

## 2. 点按区（元素矩形不变，命中区扩大）

| 元素 | 原尺寸 | 探测点 | 命中结果 |
|---|---|---|---|
| `.filter-pill` | 56×31 | 中心上方 5px | `filter-pill` |
| `.filter-chip` | 58×34 | 上方 4px | `filter-chip` |
| `.search-toggle`（390） | 36×36 | 上方 3px | `search-toggle` |
| `.section-link` | 69×14 | 上方 12px | `section-link` |
| `.toolbar-link`（wiki） | 72×22 | 上方 9px | `toolbar-link` |
| `.header-link`（archive） | 69×19 | 上方 9px | `router-link-active header-link` |

回归：

- 390 坐标/程序化点击「标签」胶囊 → 激活态切换、展开 23 个 chip。
- 「全部文章」点击后平滑滚动到 `#all-posts`（可见标签页下 `scrollY=1529`；隐藏标签页 rAF 被节流导致不动，属测试假象，已复验）。
- 390 搜索展开时，输入框顶部区域仍命中 `INPUT.el-input__inner`，未被胶囊命中区覆盖。
- 390/1440 无横向滚动，控制台 0 error。

## 3. wiki 单卡分组

| 分组 | 卡片数 | 列宽 | 卡片宽 |
|---|---|---|---|
| 概览 | 1 | 364×3 | **742**（span 2） |
| 实体 | 1 | 364×3 | **742**（span 2） |
| 概念 | 6 | 364×3 | 364×6 |

390 单列布局不受影响（卡片宽 358、无横向溢出）。

## 4. 工程

- `pnpm build` 通过（33.94s，仅既有 chunk 体积提示）。

## 5. 证据

`.claude/team/reports/evidence/`：`p3-wiki-single-card-1440-light.png`、`p3-wiki-single-card-1440-dark.png`、`p3-blog-390-light.png`、`p3-archive-1440-light.png`。

## 6. 观察项（P3）

1. 命中区扩展不影响 `getBoundingClientRect`，自动化扫描需用命中测试判定。
2. `:has()` 依赖较新浏览器；不支持时退回原布局。
3. 平滑滚动在隐藏标签页不推进（测试环境假象）。
