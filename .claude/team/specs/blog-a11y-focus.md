# Spec：可访问性收尾（跳过导航 / 命名 / 键盘标签页 / 播报 / 抽屉焦点）

> 状态：`done`（2026-11-08，浏览器验收 PASS；报告 `.claude/team/reports/blog-a11y-focus-qa.md`）
> 日期：2026-11-08
> 来源：老板选定「可访问性剩余」批次（D）

---

## 1. 现状（实测）

- 公开站已有 `<main>` landmark，但 Tab 顺序从 8 个导航链接开始，没有「跳到正文」入口。
- 顶部账号头像触发器在无障碍树里是一个**没有名字**的 button（`role=button`、`aria-haspopup=menu`、无 `aria-label`）。
- 筛选条是 `role="tablist"`，但只能 Tab 逐个穿过，方向键无效。
- 搜索结果变化没有任何播报，读屏用户只能重新浏览列表。
- 移动端目录抽屉、AI 面板抽屉打开后焦点不动（停在触发器），关闭后焦点落到 `body`。
- （既有）图片灯箱已有 `aria-modal`、关闭按钮初始焦点、Esc 关闭；文章图片本身不可聚焦（见观察项）。

## 2. 方案

1. **跳过导航链接**：`HeaderLayout` 首个可聚焦元素 `<a class="skip-link" href="#main-content">跳到正文</a>`，默认移出视口，`:focus` 滑入；`<main id="main-content" tabindex="-1">` 接收焦点（`scrollY` 落到 64）。
2. **账号菜单命名**：`UserAvatar` 的头像触发器补 `aria-label="账号菜单"`。
3. **筛选标签页键盘支持**（ARIA tabs 惯例）：`ArrowLeft/ArrowRight` 循环、`Home/End` 到首尾，切换后焦点跟随；保留点击切换语义。
4. **搜索结果播报**：`/blog` 加视觉隐藏的 `role="status" aria-live="polite"` 区域，搜索/时间筛选/翻页后播报「搜索「kw」，找到 N 篇文章」；首次加载不播报。
5. **抽屉焦点管理**：
   - 目录抽屉 `@opened` 后聚焦第一个目录项；关闭（Esc/遮罩/选中项）后焦点还给目录悬浮钮。
   - AI 面板抽屉 `@opened` 后聚焦输入框；关闭后焦点还给悬浮钮。
   - 统一用 `@opened` 而非 `watch + nextTick`：Element Plus 会先聚焦自己的 `el-drawer__sr-focus` 锚点，事件时机才稳定。

## 3. 验收标准与结果

| # | 标准 | 结果 |
|---|---|---|
| 1 | 首个 Tab 停在「跳到正文」，回车后焦点进入 `main` | PASS：首个焦点 `skip-link`（top=12 可见）；Enter 后 `activeElement=MAIN#main-content`，`scrollY=64` |
| 2 | 公开页交互元素均有可访问名称 | PASS：`/blog` 无障碍树未命名 button/link/tab 数 **0**（原 1：账号头像） |
| 3 | 方向键切换筛选标签并跟随焦点 | PASS：右方向键后「系列」选中、焦点在其上、面板展开 |
| 4 | 搜索后播报结果数 | PASS：播报文本「搜索「SSE」，找到 1 篇文章」 |
| 5 | 目录抽屉焦点进入/归还 | PASS：打开焦点在第一个系列目录项；Esc 后回到 `.toc-fab` |
| 6 | AI 面板焦点进入输入框/归还 | PASS：打开焦点在 textarea；Esc 后回到悬浮钮 |
| 7 | 无回归、无报错、构建通过 | PASS：390/1440 无横向滚动、0 error、`pnpm build` 33.05s |

## 4. 变更记录

| 日期 | 变更 |
|---|---|
| 2026-11-08 | `HeaderLayout` 加 skip link 与 `main#main-content`；`UserAvatar` 补名称；筛选标签页方向键；搜索结果 `aria-live` 播报；目录/AI 抽屉 `@opened` 聚焦与关闭归还；完成浏览器验收。 |

## 5. 观察项（P3）

1. 文章正文图片不是可聚焦元素，键盘用户仍无法打开灯箱（灯箱自身焦点管理已就绪）；需要给正文图片加 `tabindex="0"` 并在事件委托里处理 Enter/Space，属下一轮。
2. 关闭抽屉后焦点回到悬浮钮，若悬浮钮此时因滚动避让被隐藏（`display:none`），焦点会落空；概率低，暂不处理。
3. 播报只覆盖 `/blog` 列表；知识库搜索暂无播报。
