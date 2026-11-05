---
name: blog-ux
description: 博客前端实现经验包。做博客页面、编辑器、主题、代码块、AI 面板时使用，记录模式、命令与踩坑。
---

# 博客前端经验包

## 复用清单

- 正文渲染：`components/blog/MarkdownViewer.vue` + `utils/blogMarkdown.js`
- 编辑器：`components/common/MarkdownInput.vue`（bytemd + gfm/breaks + 主题预览 + 粘贴上传）
- AI 面板：`components/blog/AiCompanion.vue`（article/global 两种模式）
- 主题：`utils/blogThemes.js`（内置 + 掘金 + 自定义）、`styles/blog/themes.scss`

## 命令

```bash
cd static/frontend
pnpm build       # 必须通过
pnpm dev         # 端口冲突时 Vite 会自动换端口
```

## 踩坑

- 新组件用 `md-body`，不要用 `.markdown-body`（全局 github-markdown-css 污染）。
- 暗色：`html.dark &`，不要 `:global(.dark)`。
- 透明色用 `color-mix`，`--el-color-primary-rgb` 是坏值。
- bytemd `viewerEffect` 不能 async。
- 主题样式切换要清理旧 `style[data-blog-theme]`，否则旧主题 pseudo 元素残留。
- 代码块行号/语言标签在文章页与预览必须同一套 DOM 与 CSS。
- 文章页 jj 主题下让 `.blog-code-block` 透明，避免双层边框。
- 预览的 `pre` 不要用 `background` 简写覆盖主题 `background-image`（会吃掉网格）。

## 自测

- 1440 桌面 + 390 移动 + 暗色
- 文章页与编辑器预览对比同一主题
- 控制台无 error，长文滚动/TOC 正常
