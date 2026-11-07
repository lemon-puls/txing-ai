# 编辑器 AI 改写 · 词级 diff — QA 报告

- 日期：2026-11-07
- Spec：`.claude/team/specs/blog-ai-word-diff.md`
- 结论：**PASS**（词级高亮 + 预览收起；hunk 粒度仍为行级，属明确非目标）

## 环境与方式

- `cd static/frontend && pnpm build`：通过（39.55s，仅既有 chunk 警告）。
- UX 工程师使用独立 mock AI 后端 + 专用 Vite/Chrome 完成全链路实测，环境已清理。
- 依赖：`diff@8.0.4`，只使用 `diffArrays`；lockfile 仅新增该包。

## 验证结果

| 检查项 | 结果 |
|---|---|
| 中文单行改词 | PASS：仅改动词有内联深色 + 删除线/下划线；接受/拒绝/8 秒撤销结果精确 |
| Markdown 语法边界 | PASS：`**生成** → **创建**` 不把 `**` 染色；链接、code、Emoji、空行正常 |
| 纯增/纯删/空行 | PASS：行级高亮，无内联 span |
| fenced code block | PASS：仅行级，不内联 |
| 退化预算 | PASS：>4000 code unit、diff 中止、低公共字符比、超时均自动退化且正文正确 |
| 预览窗格 | PASS：审阅中单栏全宽、预览与切换 tab 隐藏；收尾恢复 split，预览只渲染最终正文 |
| 快捷键/计数/hunk | PASS：Alt+Y/N/↑↓、第 i/n、剩余数、自动前进、hover 小窗零回归 |
| 保存守卫 | PASS：自动拒绝 5 处、正文回原文、Toast 正确 |
| 性能 | PASS：7923 字、5 hunk 端到端 69.6ms（mock 网络 + 内联计算） |
| 控制台 | PASS：error / unhandledrejection / console.error 三类监听均为 0 |
| 移动端 | PASS：390px 无横向溢出，状态条在视口内 |
| 关于我页编辑器 | PASS：未传 `aiRewriteHandler`，AI action 不注册，无回归 |

## 已知限制 / 备注

1. **hunk 仍是行级**：同一行内多处词改动只能一起接受/拒绝；统一合并视图需重做接受模型，留后续。
2. bytemd 1.22 没有 `mode="editor"`；实现用任意非 `split/auto` 模式进入单栏并隐藏其 tab，行为满足验收。
3. 恢复分栏前等待 400ms（bytemd 预览默认 300ms debounce），常量集中在组件顶部；后台标签页可能被节流到约 1s（不影响正确性）。
4. 未新增自动化单测（仓库无 Vitest）；后续可把 `tokenizeInline` / `computeInlineRanges` 抽成 util 补测。
