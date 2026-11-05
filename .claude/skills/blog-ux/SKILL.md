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
- 纯 CSS 的 `<style scoped>`（无 `lang="scss"`）不能写 `//` 注释，构建报 `Unexpected '/'`；用 `/* */` 或给 style 加 `lang="scss"`。
- 行内按钮 `disabled` 时 `el-tooltip` 不触发 hover；外面包一层 `<span>` 承载 tooltip。

## 后台列表状态列模式（以知识库汇入为例）

- 状态判定只信后端（`row.ingest.state` 等），前端只做枚举 → 文案/颜色/tooltip 映射；字段缺失时降级「—」，不要本地推断，避免和后端状态机漂移。
- 状态语义与主操作成对：`pending_review` 的「去审核」不受资格限制（草稿已存在），`汇入/重试/重新汇入` 一律校验 `eligible`；不可用时保留按钮但 disabled + tooltip 原因。
- 行内动作 loading 用 `ref([])` 存 id（数组比 Set 在模板里更好用）。
- 异步编译提示：后端返回“正在编译中 / 无需重复编译 / 已完成编译”按进行中处理（info + 刷新），不要弹红色错误。
- 静默轮询：`loadList({ silent })` 不设 loading、失败不 toast；在 `finally` 里 `syncPolling()`，4s 一次、最长 15 分钟，`onBeforeUnmount` 清理；筛选卡片放手动刷新按钮，手动刷新重置轮询窗口。
- 状态列用 `white-space: nowrap` + 纵向堆叠（标签在上、操作在下），移动端不挤压。

## 后台深链与 query 同步

- 初始化从 `route.query` 取 `kb/tab/sourceId/articleTitle`；`kb` 要等 `listKBs()` 返回后按 `key` 匹配，找不到回退默认库。
- 只在用户切换库/Tab/清筛选时 `router.replace({ path, query })`；首次加载不主动改写 URL，保持地址干净。
- 依赖 KB 的筛选（`sourceId`）要等 `kbId` 就绪后再传给子组件，否则会先按默认库查一次造成空态闪烁。
- 子面板列表请求加序号守卫（`const seq = ++fetchSeq`，响应回来 `seq !== fetchSeq` 就丢弃），防止 kbId/sourceId 先后变化时旧响应覆盖新结果。
- 跳转用 router 的 query 对象传参，不要手动 `encodeURIComponent`（router 会编码，手动会二次编码）。
- 筛选态禁用“全部确认 / 批量操作”：后端批量接口通常不感知筛选条件，会作用到整个知识库。

## 自测

- 1440 桌面 + 390 移动 + 暗色
- 文章页与编辑器预览对比同一主题
- 控制台无 error，长文滚动/TOC 正常
- 后台状态列：7 态逐一核对标签/操作/tooltip；编译中页停留 >8s 看静默轮询；断网时轮询不弹 toast
