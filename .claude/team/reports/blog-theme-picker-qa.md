# QA：正文主题 / 代码高亮自定义选择器

- 结论：**PASS**（7/7，无 P0–P2）
- spec：`.claude/team/specs/blog-theme-picker.md`
- 日期：2026-11-10
- 方式：浏览器验收（CDP 9223 / 5174，管理员会话；新建文章页避免改动真实文章）

---

## 1. 正文主题

- 触发器：圆点 + 「极简」/「编辑」。
- 面板：分组「内置主题 / 掘金主题 / 自定义主题」；圆点颜色与主题一致（`rgb(64,158,255)`、`rgb(138,90,43)`、`rgb(37,99,235)`、`rgb(180,83,9)`）。
- 搜索「掘金」→ 只剩 1 项。
- 选择「技术」→ 触发器变「技术」，右侧预览容器类名为 `blog-theme-technical`。

## 2. 代码高亮

- 面板顶部实时预览：hover `github-dark` → 背景 `rgb(13,17,23)`、文字 `rgb(201,209,217)`、keyword `rgb(255,123,114)`；hover `monokai` → `rgb(39,40,34)` / keyword `rgb(249,38,114)`。
- 选择 `github-dark` 后触发器显示该名称；底部「跟随正文主题」保持可选。
- 列表去掉了无意义的灰点，只显示名称与选中勾。

## 3. 键盘与 ARIA

- 打开后焦点进入列表；↑↓ 移动高亮（观察到 active 从「极简」到「编辑」），Enter 选中并关闭。
- `aria-expanded`：关闭 false → 打开 true → 关闭 false；`aria-haspopup=listbox` 存在；关闭后焦点回到触发器。

## 4. 过程中修复的问题

1. 预览样式原作用域写成 `.theme-picker .tp-preview-box`，但弹层 teleport 到 body 后没有 `.theme-picker` 祖先 → 改为 `@scope (.tp-preview-box)`，颜色才生效。
2. Element Plus 会把参考元素上的 `aria-*` 覆盖掉；改为把按钮包一层 `<span>` 作为 trigger 引用，按钮自身保留 `aria-expanded`。
3. 触发器同时用 `trigger="click"` 和手动 `@click` 切换会导致双重开合，已移除手动切换。

## 5. 工程

- `pnpm build` 35.20s 通过。
- 全程在新建文章页验证，未改动真实文章；测试后未产生草稿。

## 6. 证据

`.claude/team/reports/evidence/theme-picker-article.png`、`theme-picker-code.png`。

## 7. 观察点（P3）

1. 代码主题预览按需加载并缓存，避免一次加载全部主题。
2. 暂无「最近使用」分组。
