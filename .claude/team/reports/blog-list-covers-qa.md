# QA：公开列表条目展示封面缩略图

- 结论：**PASS**（7/7，无 P0–P2）
- spec：`.claude/team/specs/blog-list-covers.md`
- 日期：2026-11-11
- 方式：浏览器验收（CDP 9223 / 5174）

---

## 1. 桌面（1440）

- `/blog` 列表 10 条全部带封面：封面 168×105，行宽 1120、行高 163。
- 本地 SVG 封面加载正常（`naturalWidth=286`），Docker 文章封面也正常显示。

## 2. 加载失败

- 将首条封面 `src` 改为不存在的地址：`is-failed` 生效、占位图标出现、`img` 被移除，容器仍为 168×105（无破图、无 alt 文本、无尺寸跳变）。

## 3. 窄屏（390）

- 封面 92×58 位于正文右侧、日期独占一行；`scrollWidth-innerWidth=0`。

## 4. 暗色（1440）

- 封面与占位在深色背景下正常显示。

## 5. 其他列表页

- `/blog/tags/ai`：5 条全部带封面。
- `/blog/archive`：13 条全部带封面；无横向溢出。

## 5.1 结构精简（2026-11-11 追加）

- 去掉行首序号与独立日期列：`hasIndex=false`、`hasDateCol=false`，网格列 `876px 168px 20px`。
- 日期并入底部元信息：`2026.11.07 · 5 分钟`，桌面右对齐（`foot.right == meta.right`）。
- 390：元信息位于右下角（`metaRight=258=footRight`），标签与时间同排或换行后仍右对齐；无横向滚动。

## 6. 工程

- `pnpm build` 33.71s 通过；未改动接口与数据。

## 7. 证据

`.claude/team/reports/evidence/list-covers-1440.png`、`-1440-dark.png`、`-390.png`、`-fallback.png`、`-archive.png`。

## 8. 观察点（P3）

1. 封面直接用原图，后续可接缩略图参数。
2. 封面为装饰性内容，读屏只读标题与摘要。
