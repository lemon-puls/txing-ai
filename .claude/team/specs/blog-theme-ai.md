# Spec：自定义主题支持 AI 生成与修改

> 状态：`done`（2026-11-10，浏览器验收 PASS；报告 `.claude/team/reports/blog-theme-ai-qa.md`）
> 日期：2026-11-10
> 来源：老板要求「新建自定义主题支持让 AI 生成或修改」

---

## 1. 现状

后台「博客主题管理」只能手写 CSS：新建/编辑自定义主题时，作者要自己写正文排版样式，并靠右侧实时预览反复试。没有样式基础的人基本用不起来。

## 2. 方案

### 2.1 后端：AI 生成 CSS

- 新接口 `POST /api/admin/blog/themes/ai`，入参 `{ name, instruction, currentCss }`。
- `GenerateThemeCSS` 复用现有 `runLLM`（与摘要/标签同一模型链路），系统提示约束：
  - 只输出 CSS，禁止 Markdown 围栏、`@import`、`url()`、`javascript:`、`position: fixed`；
  - 不写 `html/body/:root` 选择器；
  - **每个选择器以 `:scope` 开头**（自定义 CSS 会包在 `@scope` 里，`:scope` 既能命中正文根、又能压过内置主题的同级选择器；实测裸 `h2` 会被 `.blog-article h2` 覆盖）；
  - 中文正文 15–18px、行高 1.7–2.0，风格克制、≤120 行。
- 输出经 `stripCSSFence` 去围栏 + 现有 `validateThemeCSS` 校验后才返回。

### 2.3 深色主题的代码块可读性兜底（2026-11-10 补充）

AI 生成深色主题时经常只改正文背景/文字，代码块仍沿用默认的浅色变量；或者给 `pre/code` 直接写死背景，导致语法高亮 token 在深色底上不可读（实测用户反馈：代码块白底白字）。改进：

- **提示词补全设计变量契约**：把正文渲染器使用的 17 个 CSS 变量（`--blog-text/--blog-muted/--blog-accent/--blog-border/--blog-code-bg/--blog-code-text/--blog-inline-code-*/--blog-quote-*/--blog-font-*/--blog-font-size/--blog-line-height/--blog-letter-spacing/--blog-heading-weight`）告诉模型，要求优先在 `:scope` 上设置变量；深色主题必须同时给出正文与代码/行内码/引用的配色，对比度 ≥ 4.5:1。
- **服务端确定性兜底** `ensureCodeReadability`：解析 `:scope` 的 `background` 亮度，判定为深色时追加一段安全配色：
  - 若模型没写 `--blog-code-bg/--blog-code-text`，补齐深色代码块变量与行内码/引用/边框变量；
  - 无论模型怎么写，都追加一套适配深色的 highlight.js token 调色板（keyword/string/number/comment/function 等），避免浅色 token 落在深色底上。
- 浅色主题完全不受影响（不改写、不追加）。

### 2.2 前端：主题弹窗内的 AI 助手

- 新建/编辑弹窗在「主题名称」与「CSS」之间新增「AI 主题助手」：
  - 4 个风格预设（杂志排版 / 极简黑白 / 暖色纸面 / 夜读）一键填入描述；
  - 自由描述输入框 + 「AI 生成」「在当前 CSS 上修改」两个按钮（没有 CSS 时后者禁用）；
  - 生成结果直接写入 CSS 文本域，右侧预览实时生效，可继续手改后保存。

## 3. 验收标准与结果

| # | 标准 | 结果 |
|---|---|---|
| 1 | 弹窗出现 AI 助手与 4 个预设，预设可一键填入 | PASS：杂志排版 / 极简黑白 / 暖色纸面 / 夜读，点击后描述框填充 |
| 2 | AI 生成返回可用的 CSS 并渲染到预览 | PASS：约 6 秒返回 2.4–2.9KB CSS；杂志风格下预览 `h2` 变为 Georgia 衬线；暖色纸面下正文变暖棕 `rgb(74,53,39)` |
| 3 | 选择器带 `:scope` 才能覆盖内置样式 | PASS：裸 `h2` 不生效（被 `.blog-article h2` 覆盖），提示词要求 `:scope` 后生成 `:scope { … }` / `:scope p { … }` 并生效 |
| 4 | 「在当前 CSS 上修改」生效 | PASS：要求「标题改深蓝 #1d4ed8」后返回含该色值的完整 CSS，预览 `h2` 颜色变为 `rgb(29,78,216)` |
| 5 | 生成结果可保存为自定义主题并可删除 | PASS：保存后出现在自定义主题列表；删除后列表为空（清理完成） |
| 6 | 构建与回归 | PASS：`go build ./...`、`pnpm build` 34.12s；后端新二进制运行（8083） |
| 7 | 深色主题代码块可读（反馈修复） | PASS：同一段用户 CSS（深色正文、未设置代码变量）经 AI 修复后，代码块背景 `rgb(17,21,27)`、代码文字 `rgb(215,222,232)`、keyword token `rgb(255,123,114)`；`ensureCodeReadability` 单测覆盖深/浅判定与变量不覆盖 |
| 8 | 浅色主题不被兜底影响 | PASS：暖色主题输出不含「系统自动追加」块 |

## 4. 变更记录

| 日期 | 变更 |
|---|---|
| 2026-11-10 | 新增 `/api/admin/blog/themes/ai` 与 `GenerateThemeCSS`；主题弹窗加入 AI 助手（预设 + 生成 + 修改）；提示词要求 `:scope` 前缀；完成浏览器验收与清理。 |
| 2026-11-10 | 用户反馈「深色主题代码块看不清、改多次无效」：提示词补全设计变量契约，新增 `ensureCodeReadability` 深色兜底（补代码变量 + 追加 hljs 深色调色板）并补单测。 |

## 5. 观察点（P3）

1. AI 输出的 CSS 完全依赖提示词约束，模型偶尔可能漏掉 `:scope`；保存仍有 `validateThemeCSS` 兜底（禁 `@import` 等），但缺少 `:scope` 时样式可能被内置主题覆盖。
2. 生成是同步请求（约 3–8 秒），按钮有 loading；暂不支持流式输出与撤销上一版。
3. 主题只针对亮色排版，暗色由站点自身主题变量控制。
