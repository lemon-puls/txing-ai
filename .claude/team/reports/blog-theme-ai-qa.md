# QA：自定义主题 AI 生成与修改

- 结论：**PASS**（6/6，无 P0–P2）
- spec：`.claude/team/specs/blog-theme-ai.md`
- 日期：2026-11-10
- 方式：浏览器验收（CDP 9223 / 5174，管理员会话）

---

## 1. 界面

- 「博客主题管理」→「新建自定义主题」弹窗：
  - 新增「AI 主题助手」区块：4 个胶囊预设（杂志排版 / 极简黑白 / 暖色纸面 / 夜读）、描述输入框、`AI 生成` / `在当前 CSS 上修改`（无 CSS 时禁用）、提示文案。
  - 预设间距 8px、999px 圆角，与后台按钮风格一致。

## 2. 生成

| 步骤 | 结果 |
|---|---|
| 选「杂志排版」→ AI 生成 | 约 6 秒返回 2457 字符 CSS；预览 `h2` 字体变 Georgia 衬线、颜色 `rgb(26,26,26)` |
| 选「暖色纸面」→ AI 生成 | 返回 2413 字符；预览 `h2` 颜色 `rgb(74,53,39)`（暖棕） |
| 裸 `h2` 选择器 | 被内置 `.blog-article h2` 覆盖（不生效）→ 提示词改为要求 `:scope` 前缀 |
| 带 `:scope` 的生成结果 | `:scope { … }`、`:scope p { … }` 正常生效 |

## 3. 修改

- 在已有 CSS 基础上要求「标题颜色改成深蓝 #1d4ed8」→ 返回含 `#1d4ed8` 的完整 CSS，预览 `h2` 计算色为 `rgb(29,78,216)`。

## 4. 保存与清理

- 保存后自定义主题列表出现「AI 主题验收」；通过列表删除后，接口返回的自定义主题为 `[]`（清理完成，未留测试数据）。

## 4.1 深色主题代码块修复（用户反馈）

- 复现：同一段用户 CSS（`:scope { color:#c3ccd6; background:#1a1f27 }`），修复前代码块沿用默认浅底（`rgb(246,248,250)`）。
- 修复后（AI 返回 + `ensureCodeReadability` 兜底）：
  - 正文背景 `rgb(26,31,39)`
  - 代码块背景 `rgb(17,21,27)`
  - 代码文字 `rgb(215,222,232)`
  - keyword token `rgb(255,123,114)`
- 服务端单测：`TestThemeIsDark`（5 组颜色）、`TestEnsureCodeReadability`（浅色不改、深色补齐、显式变量不覆盖）全部通过。
- 浅色主题（暖色纸面）输出不包含兜底块，验证互不影响。

## 5. 工程

- `go build ./...`、`pnpm build`（34.12s）通过；后端重启到新二进制。
- 生成的 CSS 均通过服务端 `validateThemeCSS`（禁 `@import` / `javascript:`）。

## 6. 证据

`.claude/team/reports/evidence/theme-ai-dialog-final.png`、`theme-ai-generated.png`、`theme-ai-modified.png`。

## 7. 观察点（P3）

1. 依赖提示词保证 `:scope`；缺失时不会有硬错误，只是样式可能被覆盖。
2. 同步生成 3–8 秒，无流式与撤销。
3. 只面向亮色排版。
