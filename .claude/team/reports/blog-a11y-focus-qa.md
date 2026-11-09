# QA：可访问性收尾（跳过导航 / 命名 / 键盘标签页 / 播报 / 抽屉焦点）

- 结论：**PASS**（7/7，无 P0–P2）
- spec：`.claude/team/specs/blog-a11y-focus.md`
- 日期：2026-11-08
- 方式：浏览器验收（CDP 9223 / 5174；可见标签页 + focus emulation；真实 Tab / 方向键 / Esc 事件）

---

## 1. 跳过导航

- 首个 Tab 停靠：`{"cls":"skip-link","text":"跳到正文","top":12,"visible":true}`
- 回车：`{"tag":"MAIN","id":"main-content","scrollY":64}`（焦点进入主内容，页面滚动到正文起点）
- `/blog` 与 `/wiki` 均存在 skip link 与 `main#main-content`。

## 2. 可访问名称

- 改造前：每个页面有 1 个未命名 button（顶部账号头像触发器）。
- 改造后：`Accessibility.getFullAXTree` 中 button/link/textbox/tab 未命名数量 **0**。

## 3. 筛选标签页键盘

- 聚焦「全部」后按 →：`{"active":"系列","focus":"系列","panels":1}`（选中、焦点、面板三者同步）。

## 4. 搜索结果播报

- 搜索 `SSE` 回车后，`role=status` 区域文本：`搜索「SSE」，找到 1 篇文章`。
- 首次加载不播报（`announceReady` 标记）。

## 5. 抽屉焦点

| 抽屉 | 打开后焦点 | Esc 后焦点 |
|---|---|---|
| 目录（390） | 第一个系列目录项（`A.drawer-series-item`，在抽屉内） | 目录悬浮钮 `.toc-fab` |
| AI 面板（1440） | `TEXTAREA`（输入框，在抽屉内） | 悬浮钮 `.companion-trigger` |

说明：Element Plus 打开抽屉时会先聚焦 `.el-drawer__sr-focus` 锚点，所以聚焦逻辑挂在 `@opened` 上而不是 `watch + nextTick`，否则会被覆盖。

## 6. 回归与工程

- 390 `/blog`、`/wiki`：skip link 存在、`main#main-content` 存在、无横向滚动、控制台 0 error。
- `pnpm build` 通过（33.05s）。

## 7. 观察项（P3）

1. 正文图片不可聚焦，键盘无法打开灯箱（灯箱内部焦点管理已具备），列为下一轮。
2. 关闭抽屉后若悬浮钮处于滚动避让隐藏态，焦点可能落空（概率低）。
3. 知识库搜索暂无结果播报。
