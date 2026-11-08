# QA：首页精选收敛 + Hero 统计语义 + 小书虫 1440 放大

- 结论：**PASS**（7/7，无 P0–P2）
- 被测实现：本轮 `index.vue`、`ReadingBuddy.vue` 改动（`16e6d90` 之后）
- spec：`.claude/team/specs/blog-home-converge.md`
- 日期：2026-11-08
- 方式：直接浏览器验收（browser-use / CDP 9223；前端 5174、后端 8083），非 agent 流水线

---

## 1. 精选收敛（1440 / 768 / 390）

| 视口 | 精选条数 | 结构 | 「全部文章」y | 屏数 | 页高 |
|---|---|---|---|---|---|
| 1440×900 | 4 | hero 643×566 + 3 张横向卡（453×123/123/173） | 1055 | 1.17 | 2751 |
| 768×1024 | 3 | hero + 2 张横向卡 | 1362 | 1.33 | 3274 |
| 390×844 | 3 | hero + 2 张（≤720 转纵向） | 1497 | 1.77 | 3641（原 5984） |

featured 数量模拟（直接改组件状态）：

| featured | 1440 | 390 |
|---|---|---|
| 0 | 「最新 LATEST」3 卡网格（auto-fit） | 同左，单列 |
| 1 | 「精选」hero + 2（最新补位） | 同左 |
| 2 | 「精选」hero + 2（补位） | 同左 |
| 4 | hero + 3 | hero + 2（窄屏上限 3） |

无空洞、无单卡拉伸；亮/暗样式沿用既有卡片。

## 2. Hero 统计语义

- `/blog?year=1999`：Hero「13 篇文章」；「全部文章」计数 `0 篇 / 全站 13 篇`；空态出现 `全站共 13 篇文章，清除筛选后即可浏览。`；列表 0 条。
- `/blog`：Hero 13，计数 `13 篇`（不出现「全站」后缀）。
- 关键词搜索 `SSE`：Hero 仍 13，计数 `3 篇 / 全站 13 篇`，chip `搜索：SSE` 正常，清除后恢复 10 条/精选 3/计数 13 篇。
- 首屏请求：无筛选时零新增（复用列表 total）；筛选深链多一次 `pageSize=1` 静默请求。

## 3. 小书虫

- 1440：worm 28×42（x=24）、rail 4px（x=36）、点线 4px/10px；浅色轨道 `color-mix 68%` → 对白底 **2.04:1**；暗色不变。
- 1025/1080/1100：`scale(0.82)` + left 8，worm 18×28；1101/1200/1440：默认/放大档。全页 200px 步进扫描，小虫与 h1–h3/p/li/blockquote/pre/img/封面重叠 **0**。
- 390：worm 19×28、left 0、`animation-name: rb-sway-narrow`（±2°）；与 `.article-main` 容器盒相交 3px、与所有文本/图片元素相交 0。
- 暗色 1440 视觉复核：轨道点线与虫体可辨。

## 4. 回归与工程

- 搜索 chip：390 输入 `SSE` → 收起 → chip 可见 → 点击清除 → 结果/统计/精选区恢复，URL 无残留。
- 横向溢出：1440/768/390 均 0；控制台（error + unhandledrejection 采集）0 error。
- `pnpm build`：通过（34.98s，仅既有 chunk 体积提示）。

## 5. 证据

`.claude/team/reports/evidence/`：`home-converge-1440-light.png`、`home-converge-768-light.png`、`home-converge-390-light.png`、`home-hero-stats-empty-year-1440-light.png`、`buddy-1440-light-scaled.png`、`buddy-1440-dark-scaled.png`、`buddy-390-narrow-sway.png`。

## 6. 观察项（P3）

1. 390 小虫与正文容器盒相交 3px（字形覆盖 0），右移会加重盒相交，保持现状。
2. 精选只展示 4 篇后，其余 featured 文章只在列表出现，无独立「精选」入口。
