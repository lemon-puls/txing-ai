# Spec：UI 文本箭头图标化补完（wiki 公开页 + 后台）

> 状态：`done`（2026-11-08，QA 通过 6/6 + 34 子项，无 P0/P1；报告 `.claude/team/reports/blog-arrow-sweep-qa.md`）
> 负责人：`blog-director`
> 实施：`blog-ux-engineer`
> QA：`blog-qa-verifier`
> 日期：2026-11-08
> 来源：老板追问「我前面说的 ← → 图标没有替换吗」——上一轮 spec（`blog-reader-controls.md`）只覆盖博客公开页，wiki 公开页与后台仍残留文本箭头

---

## 1. 背景与现状

- 已完成（`0cc43b3` + QA）：`views/blog/*`、`components/blog/ArticleListRow.vue` 的 UI 文本箭头全部换成 `BlogArrow` SVG 图标。
- 仍残留（本 spec 范围，按文件清点）：
  | 文件 | 位置 |
  |---|---|
  | `views/wiki/index.vue` | ← 返回博客；卡片 `card-arrow →`；去读博客 → ×2；去后台汇入文章 →；进入博客知识库 → |
  | `views/wiki/Detail.vue` | ← 知识库；相关文章列表项 →；← 返回知识库；浏览博客 → |
  | `views/admin/blog/BlogEditor.vue` | ← 返回 |
  | `views/admin/blog/BlogList.vue` | 「去审核 →」（按钮 ×2 + 状态 label 字符串） |
  | `views/admin/blog/VersionHistoryDialog.vue` | 版本对比 `vhd-meta-arrow →` ×2 |
  | `views/admin/wiki/DraftPanel.vue` / `PagePanel.vue` / `SourcePanel.vue` / `GraphPanel.vue` | 去博客文章列表 → |

## 2. 方案

### 2.1 共享组件改名 + 造型改版

- `components/blog/BlogArrow.vue` → `components/common/ArrowIcon.vue`（`git mv`，保留 props `direction/size`、内层 `g` 翻转、`currentColor`、200ms transition）。
- **造型改为无横线 chevron**（单路径 `M9 18l6-6-6-6`，viewBox 24，stroke 1.75–2 圆头圆角），去掉原 `M4 12h15` 横线。原因：旧「横线+箭头头」与文本字符 `→` 几乎同形，老板截图判定“没换”；chevron 视觉可辨、符合科技极简（Lucide/Tabler 同款造型）。
- 更新现有 6 处引用（`views/blog/{index,Detail,Series,Tag,Archive}.vue`、`components/blog/ArticleListRow.vue`）为 `ArrowIcon`；`BlogArrow.vue` 不再保留。
- 新使用处显式 import；hover 位移规则写在各文件**顶层**（scoped 嵌套 `:deep()` 命不中，见技能包）。

### 2.2 替换规则

- 链接/按钮类导航箭头（← 返回、→ 查看/去读）：换成 `<ArrowIcon direction="left|right" :size="12|13" />`，文字与箭头间距由父级 `gap` 或 `margin` 控制；左箭头保持「图标在前」，右箭头「图标在后」。
- 后台 `el-button` 内：图标允许直接置于默认插槽，`ArrowIcon` 自带 `vertical-align`；保持按钮高度不跳。
- `BlogList.vue` 的 `label: '去审核 →'` 只保留文字，模板渲染处补 `<ArrowIcon :size="12" />`（两处）。
- 非目标（保留字符）：`GraphPanel.vue` 的图关系标签 `A → B` / `← A` 与 ECharts tooltip 字符串——它们是数据方向标注，不是 UI 图标；Markdown 正文/代码注释里的箭头不动。

## 3. 验收标准

1. 上述文件模板层无残留 UI `→`/`←`（grep 复查；注释、图关系标签除外）。
2. 公开 wiki 页（列表/详情）：链接 hover 时箭头随文字变 accent，右箭头 +3px / 左箭头 -3px 微动效；空态链接、卡片箭头不错位。
3. 后台：博客列表「去审核」按钮、编辑器返回、版本弹窗、wiki 四个面板的跳转链接视觉一致；按钮内图标垂直居中，不撑高、不换行。
4. 响应式：390/768/1440 下上述页面/弹窗无横向溢出；后台表格与移动卡片均正常。
5. 回归：博客公开页箭头（`ArrowIcon` 改名后）hover 位移与 QA 基线一致；`pnpm build` 通过；控制台 0 error；无新增请求。

## 4. 变更记录

| 日期 | 变更 |
|---|---|
| 2026-11-08 | 立项（老板追问）；派工 `blog-ux-engineer`。 |
| 2026-11-08 | 造型裁决：旧 SVG 与文本字符同形被老板判定“没换”，改为无横线 chevron（›/‹），范围不变。 |
| 2026-11-08 | 实现 `79be4e1`；QA 通过（6/6 + 子项 34，无 P0/P1；报告 `.claude/team/reports/blog-arrow-sweep-qa.md`）。真实数据复验 pending_review「去审核 ›」与 wiki 四面板空态；图关系标签按非目标保留。观察项：编辑器 text button hover 不变 accent（按钮语义，接受）；后台 960「系列」列被固定操作列遮挡为 EP 既有行为。 |
