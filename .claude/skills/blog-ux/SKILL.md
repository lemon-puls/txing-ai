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
- `--el-border-color-lighter` 在本项目暗色下**没有映射**（仍是 `#ebeef5` 近白）：亮色用它，暗色块内改成 `var(--el-border-color-light)`（theme.js 已设 `#363637`）。全局样式块用 `html.dark &` 或 `html.dark .xxx` 均可，但不要 `:global(.dark)`。
- 公开站布局（`HeaderLayout`）必须在 setup 阶段调 `themeStore.initTheme()`：`/blog`、`/wiki`、`/about` 没有页面级初始化，直达/刷新时 `html.dark` 有类但 EP 变量仍是亮色。放在 setup 而非 `onMounted`，首帧即深色；`index.html` 的内联 splash 已按 `html.dark` 变暗，路由 chunk 未到位时也不会白闪。

## 公开站响应式导航（HeaderLayout）

- 导航项只留一份 `navItems`，桌面与抽屉都 `v-for`；当前项用 `isNavActive(item)` 计算（精确项比 `path`，其余比 `path === to || path.startsWith(to + '/')`），同时绑 `:class="{ active }"` 与 `:aria-current="'page'"`。
- 断点 `≤960px`：桌面 `.nav-menu` 隐藏、汉堡显示；抽屉用 `el-drawer direction="rtl" bar size="min(84vw, 320px)" :with-header="false" append-to-body`。**必须 append-to-body**：头部有 `backdrop-filter`，会为 fixed 后代创建包含块，否则抽屉被困在 64px 头部内。
- 抽屉样式放**非 scoped** `<style>`，以 `.nav-drawer` 前缀限定（EP teleport 到 body）；抽屉内头部/导航项也写在这个块里，不依赖 scoped 属性。
- EP 抽屉的 `v-model` 只有离场动画结束（`afterLeave`）才回写；仅靠 `v-model` 时，Esc/遮罩关闭后 `aria-expanded` 和汉堡图标会滞后甚至卡在“打开”。加 `@close="drawerVisible = false"` 在离场开始就同步父状态，焦点恢复仍由 EP focus trap 负责（关闭后回到触发按钮）。
- 关闭路径全量：汉堡、遮罩、Esc、点击导航项、`watch(route.path)`、`matchMedia('(min-width: 961px)')` 放大。路由监听兜住同布局复用；点击项要额外手动关，因为同路由不触发 watch。
- 触屏 tooltip：`matchMedia('(hover: hover)')` 控制 `el-tooltip :disabled`，避免触屏出现悬浮层。
- 桌面新增图标按钮会占用右侧空间：8 项 + logo + GitHub + 头像在 961px 处只剩 ~45px 余量，主题按钮 36px + gap 24px 后仍可放下；改动右组数量后务必在 961px 实测 `scrollWidth === clientWidth`。

## 后台移动端（AdminLayout / BlogList / BlogEditor / WikiAdmin）

- 断点约定：后台导航与编辑器 `≤960px`，博客列表卡片化 `≤768px`（961 恢复 220px 侧栏与桌面平铺按钮）。`matchMedia` 只在 `onMounted` 注册 `change`、`onBeforeUnmount` 移除，并在挂载时立即读一次 `matches`；后台可能 keep-alive，不能只读一次。
- 菜单抽成模块级数组 `menuItems = [{ path, title, icon }]`（icon 直接存组件对象，不用 `ref`/`reactive`），侧栏与抽屉都 `v-for`；抽屉 `@select` / `watch(route.path)` / `watch(isMobile)` 三路关闭。
- 抽屉 `append-to-body` 后 scoped 样式不生效：加一个独立的非 scoped `<style>`，全部选择器以 `.admin-nav-drawer` 前缀限定。选中态用 `color-mix(in srgb, var(--el-color-primary) 14%, transparent)`；暗色用 `html.dark .admin-nav-drawer { ... }`。
- 列表卡片与表格必须共用同一套状态函数（`ingestState/ingestLabel/ingestTagType/ingestAction/ingestHint`），只复制模板结构，不复制状态机。整卡 `role="button" tabindex="0"` + Enter/Space 进编辑器；内部按钮容器 `@click.stop`，否则点发布/删除会误进编辑页。
- 编辑器侧栏抽屉：`.editor-side` 在 `@media (max-width:960px)` 变 `position: fixed; right:0; width:min(88vw,380px); transform:translateX(100%)`，`is-open` 归零；同时用 `visibility:hidden` + `transition: transform .26s, visibility .26s` 防止关闭后仍可 Tab 聚焦，配 `:inert="isMobile && !sideOpen"`。遮罩单独一个 fixed div（z-index 比抽屉小 1），不要用 `backdrop-filter`。
- 编辑器固定底部条 z-index 要低于 EP 弹窗（2000+）：建议底栏 1900、遮罩 1999、抽屉 2000；从抽屉里打开 `el-dialog`（生成初稿/标题候选）前先 `closeSide()`，否则弹窗被 fixed 抽屉盖住。
- body 滚动锁：进入时保存 `document.body.style.overflow` 原值、关闭时写回原值（不要写空串），并在 `onBeforeUnmount` 再复位一次（卸载后 watcher 不再运行）。
- 桌面回归：桌面按钮组用 `v-if="!isMobile"` 整体保留，窄屏走独立 `v-else` 分支（设置图标 + 更多 `el-dropdown`）；`rewritePending` 守卫在桌面 `:disabled` 和窄屏 dropdown item `:disabled` 都要保留。
- 弹窗宽度用 `width="min(520px, 92vw)"`。EP 2.9 的 `.el-form-item` 是 `display:flex`，只给 label 设 `display:block` 不会换行：窄屏要 `:deep(.el-form-item){display:block}` + label 宽度 auto，并把 `.el-radio-group` 改纵向、radio 文案 `white-space:normal`，否则 390px 弹窗内会出现横向滚动条。
- 兜底检查不要只看 `documentElement.scrollWidth`：`.main` 自身 `overflow-y:auto` 会隐式获得 `overflow-x:auto`，内部超宽会变成内容区横向滚动（典型：`/admin/models` 的 `repeat(auto-fill, minmax(400px,1fr))`）。逐页同时断言 `.main.scrollWidth <= .main.clientWidth + 1`。
- 自测：`cdp("Emulation.setDeviceMetricsOverride", width=390, height=844, deviceScaleFactor=1, mobile=True)` 可无刷新切换视口，用来验证 `matchMedia` 的响应式；每次截图前 `activate_tab(current_tab())`。宽度 961 时 CDP 可能回报 `innerWidth=962`，只要 `scrollWidth === clientWidth` 即可。
- **纯 CSS `<style scoped>`（无 `lang="scss"`）里嵌套 `:deep()` 编译成 `.parent [data-v] .child`，命中不了作为子组件根元素的 `el-button`**。症状：底部条按钮 `flex` 仍是 `0 1 auto`、卡片操作间距多出 EP 默认 12px `margin-left`。修法：把 `:deep()` 规则移到嵌套之外（`.mobile-save-bar :deep(.el-button) {}` 编译为 `.mobile-save-bar[data-v] .el-button`）；或该文件用 SCSS。改完用 `grep` 构建产物确认选择器形态。
- 编辑器 `loadOptions()` 用 `Promise.all`，任一接口错名（历史 bug：`blogApi.themes` 不存在，正确是 `adminThemes()`）会让系列/标签/自定义主题**全部为空**且只留一条 console.error。移动端验收先装 `console.error`/`unhandledrejection` 监听再 reload，确认无 `[blog-editor] load options failed`；公开文章页的 `blogApi.themes()` 走公开接口 `GET /api/blog/themes`（已补）。
- body 滚动锁用独立 `bodyLocked` 标记，不要用 `if (!isMobile.value) return` 守卫关闭分支：390 开着抽屉切回 961 时 `isMobile` 先变 false，守卫会漏掉解锁，桌面 body 永久 `overflow:hidden`。验收固定加一步「390 开抽屉 → 961 → `body.style.overflow` 为空」。
- 后台所有 `el-dialog` 固定宽度都改 `width="min(Npx, 92vw)"`（本轮统一 22 处）。主题编辑类弹窗（900px）光改外壳不够：窄屏还要 `.dialog-body{min-width:0}` + `.dialog-body > *{min-width:0}`（否则 `1fr` 轨道的 min-content 把 359px 弹窗撑到 426px）+ 预览区 `overflow-x:auto`、`.el-dialog__body` padding 收 12px。
- 系列下拉 `v-model` 为 0 且 options 为空时，EP 会直接显示原文「0」；显式加 `<el-option label="不归属系列" :value="0" />`，保证空列表下文案正确。
- 复验顺序：`pnpm build` → 浏览器 reload（先注入 console 监听）→ 量按钮 `flex`/`margin-left`、body 滚动锁、`.el-main.scrollWidth` → 截图入库 `admin-mobile-fix-*.png`。
- 窄屏正文默认单栏：`MarkdownInput` 的 `defaultMode` 传 `isMobile ? 'tab' : 'split'`；bytemd 的 `mode` 只有 `split|tab|auto`，`'editor'` 是审查期间的运行时约定（非 split 且非 tab 时会渲染工具栏 编辑/预览 两个 tab）。切 mode 后 CM 宽度变，需 `nextTick` + 双 rAF + `refresh()`（已有 `scheduleEditorRefresh`）。AI 改写审阅前记录的 `previousMode` 必须保留 `'tab'`（原实现只认 `split`，会退化回 `editor`）。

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

## 空态三态与作者引导模式

- 列表页不要只判 `list.length === 0`：同时保存接口返回的 `total`，按「加载中 → 失败 → 搜索空（有关键词且 total=0）→ 真空（无关键词且 total=0）→ 有内容」固定顺序出状态。接口失败写入 `loadError` 并渲染错误块（含重试），**不要**只弹 toast 后继续显示空态文案。
- 首屏 `loading=true` 时状态返回 loading，天然避免空态闪一下；重试按钮复用 `loading` 做防重复点击。
- 公开页作者入口：`userStore.isAdmin`（`user-info` 已由 pinia persistedstate 持久化到 `user-store`）为真才 `v-if` 渲染；验收时断言匿名 DOM 的 `outerHTML` 不含 `/admin/`。
- 文章详情「相关文章/知识页」为空：读者不渲染任何提示，仅管理员显示小号提示；文案必须与实现一致（关联只来自正文 `[[wiki:slug]]`，不能写“汇入后自动出现”）。
- 公共空态样式只用 EP 语义变量（`--el-bg-color`、`--el-text-color-*`、`--el-border-color-lighter`、`--el-color-primary`），移动端 `≤720px` 按钮纵向全宽且 `min-height:40px`；卡片式空态（细边框 + 18px 圆角）比默认 `el-empty` 插画更贴合博客列表。
- 知识图谱页（`views/wiki/Graph.vue`）：echarts 画布内读不到 CSS 变量，亮/暗配色按 `themeStore.isDark` 写死两套并在其 watch 里 `setOption` 重绘；图例只留 echarts 内置一份（页面再加 HTML 图例会重复，实测踩过）；`<768px` 用 `matchMedia` 降级为按引用数排序的列表（`v-if` 切换销毁画布，避免 0 尺寸 init），操作提示文案按 `isMobile` 显隐；`v-for` 的 HTML 图例 `v-if` 删除时要连 CSS 一起删，防孤立样式块（Vite 会报 CSS 语法错，见 Hotspot.vue 教训）。

## AI 面板按知识库状态自适应

- `AiCompanion` global 模式首次打开抽屉时探测一次 `wikiApi.publicList(1, 1)` 取 `data.total`，组件生命周期缓存；失败静默并保留 `null`（未知）按“有知识库”处理，避免误降级文案。
- `total===0` 才切换欢迎语/建议/底部提示；文案统一用「知识库 / 博客知识库」，不要写「个人知识库」（多库隔离后问答检索的是公开博客库）。
- 探测放在 `watch(open)` 里而不是 `onMounted`，避免文章页从不打开面板也发请求。

## 后台知识库面板空态

- 父级 `WikiAdmin` 计算 `currentKb = kbs.find(kb => kb.id === kbId)`，向下传 `kb-key`（深链）与 `kb-scenario`（判定）；只有 `scenario==='blog'` 换博客专属文案，个人/自定义库保持原文案。
- 空态分支优先级：文章级 sourceId 筛选 → 关键词/类型筛选（所有库通用，必须提供「清除筛选」）→ 博客专属空态 → 原默认文案。否则筛选无结果会被误读成“整个库为空”。
- 深链用 `router.push({ path, query })` 构造（router 负责编码），`kb` 为空时不要拼出 `?kb=`。
- 表格空态用 `#empty` slot；四个面板可抽一个 `views/admin/wiki/WikiEmptyState.vue`（props: title/description + actions slot）复用，避免四份样式漂移。

## 编辑器 AI 改写审阅（行内 diff + 键盘 + 撤销 + 保存守卫）

- diff 文本必须按“行用单个 `\n` 连接、末行不补换行”生成；给每行追加 `\n` 会凭空多一个换行（选区不以换行结尾时尤其明显）。把每个 diff 行在合并文本中的 `start/end` 记下来，hunk 用连续非 eq 行分组，接受/拒绝时按偏移整段 `replaceRange`。
- 空行是空字符串，不能用 `target === ''` 判断“整行删除”；要用 `kept.length === 0`。为 0 时连带吃掉相邻一个分隔换行（有后继吃后面，否则吃前面），否则删空行会残留空行、保留空行会被误删。
- 处理一个 hunk 后，后面 hunk 的 ops 偏移要统一加 `delta = target.length - (regionEnd - regionStart)`；按文档顺序批量处理时这套偏移维护才是可靠的（不要按 marker 重算整篇）。
- 当前块高亮用 CM5 `addLineClass(line, 'background', cls)`（返回 line handle，`removeLineClass` 传 handle），样式 `.CodeMirror-linebackground.xxx { background: color-mix(...); border-left: 3px solid var(--el-color-primary) }`；编辑前先清掉所有 handle，避免行删除后 handle 失效。
- 撤销/恢复选区锚点用 `editor.setBookmark(from)`：默认 `insertLeft=false` 时插入文本不会把书签推走；区域末尾用“起点书签 + regionLength”算，不要再建第二个书签。撤销入口监听 CM `change`，`origin` 属于 `+aiRewrite*` 才放行，其他手动编辑立即失效。
- window capture 快捷键守卫要放行 CodeMirror 自己的隐藏 `textarea`（`target.closest('.CodeMirror, .bytemd')` 先返回 false），再拦截外部 input/textarea/contenteditable 与 `.el-dialog/.el-overlay/.el-popper`；`e.isComposing || e.keyCode === 229` 必须提前返回；`e.code === 'KeyY'/'KeyN'` 比 `e.key` 稳（Alt 组合在不同布局会变形）。
- 宿主取消弹窗要用请求序号（或 AbortController）作废旧响应；`rewriteLoading` 只覆盖网络阶段，进入审阅立刻复位，否则整段审阅期间按钮一直转圈。
- 父组件 `onBeforeUnmount` 早于子组件：先 `editorRef.value?.rejectPendingRewrite()`，再 `saveLocalDraft()`。bytemd 的 change 是同步 dispatch，所以 reject 后父子 v-model 已同步，localStorage 不会拿到红绿合并正文。30s 自动保存在 pending 期间直接 return。
- 保存/发布/导出采用“自动拒绝”而非阻断：`rejectPendingRewrite()` 返回被拒绝的剩余 hunk 数，宿主提示「已自动拒绝 N 处…」后继续原操作；用 `suppressRewriteResultToast` 标志抑制 `apply()` 的通用结果 Toast。保存先跑标题/密码校验再自动拒绝，避免校验失败却丢弃未审阅的改写。
- 一级撤销的有效期用 `setTimeout` + CM change 监听双保险；全部拒绝不留撤销入口（原文已恢复），只有“至少接受过一处”才显示。
- diff 红绿底色用 `color-mix(in srgb, var(--el-color-danger) 14%, transparent)` / success 16%；暗色在非 scoped 样式里 `html.dark .blog-rewrite-old { ... 22% }`。接受/拒绝按钮固定色用 `#15803d` / `#dc2626`（白字对比度 ≥4.5:1），不要再用 `#16a34a`/`#ef4444`。

## 编辑器 AI 改写 · 词级 diff（行分组 + 行内词元）

- 行级 LCS/hunk/接受拒绝模型**不要动**。词级只是给同一 hunk 的连续 del/add 区块补内联 marker：`oldBlock = combined.slice(delOps[0].start, lastDel.end)`，`newBlock` 同理；先校验 del/add 各自连续（`prev.end + 1 === next.start`），不连续就放弃内联，避免截到别的行。
- 分词用模块级单例 `new Intl.Segmenter('zh', { granularity: 'word' })`，每个 `segment` 原样成 token；保险起见 `tokens.join('') === text`，不等或浏览器不支持时 `Array.from(text)` 码点兜底。纯空白 token 参与 diff 对齐但不出高亮；mixed 段（如 `" 词"`）用首尾 `\s` 裁剪，只标词元。
- 只用 `diffArrays(oldTokens, newTokens, { maxEditLength: 4000 })`；返回 `undefined` 视为病态输入，静默退化行级。不要用 `diffWords`：change 对象重建两侧文本不保证等长，marker 偏移会漂移。
- 退化预算（命中任一即保持行级）：`oldBlock.length + newBlock.length > 4000`；`common / Math.max(oldLen,newLen) < 0.2`；hunk 的所有 del 行都在 fenced code block 内。fence 判定：选区起点行之前的文档状态为初值，再沿 `orig.split('\n')` 逐行推进；起点本身在 fence 内时按“无法判定”放行（无害）。围栏行本身算代码。
- 内联 marker 必须单独存 `hunk.inlineMarkers`，在 `applyHunkResolution` / `finishPending` / 卸载统一 `clear()`；只清 `.blog-rewrite-old/new` 会留下孤儿 span。
- hover 选择器要同时匹配 `.blog-rewrite-old, .blog-rewrite-new, .blog-rewrite-old-inline, .blog-rewrite-new-inline`；CM5 对重叠 marker 的 span 嵌套顺序不保证，`hunkContainsPos` 也要把 inline marker 纳入。
- 视觉两级：行底 10%/12%（暗色 16%/18%），内联 28%/30%（暗色 34%/36%）；old 用 `line-through`、new 用 `underline`（`text-decoration-color` 55%），不单靠颜色。
- 审阅隐藏预览：bytemd **没有** `mode="editor"`；任何非 `split`/`auto` 的 mode 都会进入 tab 模式（编辑区单栏、左工具栏消失、预览容器 `display:none`）。用 `:mode="editorMode"`，进入改写时存 `.bytemd` 是否含 `bytemd-split`，置为 `'editor'`，收尾还原。
- `.bytemd-preview` 容器始终在 DOM（只是 display:none），判断“是否真的在预览 tab”要看 `getComputedStyle(preview).display !== 'none'`，然后点第一个 `.bytemd-toolbar-tab` 切回“写”。审阅期间再用 CSS 隐藏 `.bytemd-toolbar-tab` 与 `.bytemd-preview` 兜底。
- 恢复分栏别立即切：bytemd 预览有 300ms debounce，立刻切回会闪一下旧的**合并文本**（两版正文）。延迟 ~400ms（等 debounce 落定）再切回 `split`；延迟回调里若 `pendingRewrite` 已重新建立则放弃，避免覆盖新一轮单栏布局。卸载时清 timer。
- 切 mode 会改变宽度：`nextTick` + 双 `requestAnimationFrame` 后 `CodeMirror.refresh()`，再 `setActiveHunk(current, { scroll:true })` 重定位当前块与小窗；否则几何仍是旧的。
- 自测 harness：mock 后端放在 Vite 代理目标端口（如 8098），`VITE_PROXY_TARGET` 指过去；页面里用 `document.querySelector('.CodeMirror').CodeMirror.setValue/setSelection` 造数据、点工具栏 `textContent.trim()==='AI'`、填 `.el-dialog textarea`（原生 setter + `input` 事件）、点「生成改写」。断言 `.blog-rewrite-old-inline/new-inline` 的 `textContent`、`.bytemd-preview` 的 computed display、`split` class、状态条计数。性能用 `MutationObserver` 等 `.ai-rewrite-bar` 出现并算 `performance.now()` 差值。
- **测试 harness 坑**：pending 未收尾时不要 `cm.setValue()` 替换正文（绕过宿主的 `rejectPendingRewrite()`），旧 hunk 的偏移会作用到新文本上，产生错乱文档；每次造数据前先点「拒绝全部」。真实宿主替换正文/保存前也必须先自动拒绝（`BlogEditor` 已如此）。
- 暗色/亮色验证：给 `html` 加 `dark` class 即可让 `html.dark .blog-rewrite-*-inline` 的百分比规则命中；内联 span 的计算样式应分别看到 alpha 0.28/0.30（亮）与 0.34/0.36（暗）。

## 版本历史弹窗（统一 diff + A/B 对比 + 恢复）

- diff 纯函数统一放 `utils/mdDiff.js`：`tokenizeInline`（Intl.Segmenter 单例 + 码点兜底）、`fenceInfo/nextFenceState/computeFenceLines/fenceStateBeforeLine`、`trimWhitespaceRange`、`diffLines`（AI 改写沿用）、`computeInlineRanges`（AI 改写沿用）、`inlineDiffSegments`（标题/摘要/配对行）、`buildVersionDiff`（版本对比）。`MarkdownInput.vue` 只保留 CodeMirror 交互，行为零变化。
- `buildVersionDiff` 的流水线：归一化 `\r\n?` + 丢掉**最多一个**末尾空行（`'a\n\n'` 仍保留一个真实空行）→ `diffArrays(oldLines, newLines, { maxEditLength: 6000 })`（undefined = 差异过大，渲染两个 `<details>` 全文）→ 连续非 eq 为一个 group → group 内第 k 个 del 与第 k 个 add 配对、**del 紧接 add** 呈现 → 多出的行按原顺序追加。`groups.length` 即「N 处改动」，行号按各自侧推进。
- 词级高亮只在配对的单行之间算：任一侧在 fenced code、行长 > 2000、全文预算 > 120k code unit、`diffArrays` 返回 undefined、公共字符占比 < 20% 任一命中就退化行级；预算耗尽置 `wordLevelSimplified` 并在统计条提示「已简化词级高亮」。代码块行级可用 `computeFenceLines(整篇)` 的行标记判断，不要只看当前行。
- 大文档（rows > 1500）默认只渲染「改动 ±4 行」，用 `displayRows` 插入 gap 项；「下一处」目标被折叠时先 `showAll=true` 再 `nextTick` 滚动。滚动只看 diff 容器：`container.scrollTo({ top: row.offsetTop - clientHeight/3 })`，并给行容器 `position: relative`。
- 弹窗 `append-to-body` + 非 scoped 样式，所有选择器加唯一前缀（`.vhd-`）；`.el-dialog__body { padding: 0 }`，内容区固定高度（`min(70vh, calc(100vh - 220px))`），≤900px 用 `fullscreen` 并隐藏左列，两个下拉用 `grid` 均分，避免横向溢出。**同一前缀下的嵌套确认弹窗要单独恢复 body/footer 的 padding**（主弹窗清零的规则会一起命中它）。
- 恢复语义必须写全：恢复标题/摘要/正文；不恢复标签/封面/主题/slug/可见性；已发布立即生效；自动快照来自**服务器当前内容**，未保存修改不会进快照。dirty 时用自定义三选一（先保存再恢复 / 放弃 / 取消），不要用 `ElMessageBox`；“先保存”直接把父组件 `save(false)` 改为返回 `boolean`。
- 恢复中给主弹窗加 `:before-close`（`restoring` 时吞掉 close），否则 Esc/X 可在请求途中关闭。恢复成功由子组件关闭弹窗并 `emit('restored', { version })`，父组件负责 `rejectPendingRewrite()`、`loadArticle()`、清 dirty、清本地草稿、Toast。
- 详情按 `versionId` 缓存于 `Map`，切换 A/B 不重复请求；`Promise.all([A,B])` 前 `const seq = ++diffSeq`，过期响应直接丢弃；关闭/恢复成功清缓存。`watch(modelValue)` 若组件可能初始即打开，要给 `{ immediate: true }`。
- 入口守卫：`rewritePending` 时按钮 `disabled`，外面包 `<span>` 承载 tooltip；弹窗内恢复按钮同样禁用并提示先处理改写。
- **bytemd 挂载会回传一次同值 `update:modelValue`**：宿主若写 `@update:model-value="markDirty"`，打开文章就会永远显示「未保存」，版本弹窗也会把当前稿标成「含未保存修改」、恢复永远走三选一。dirty 必须是**基线快照比对**（`snapshotOfForm()` + `syncBaseline()`），并在加载、保存成功、新建页初始化时重置基线；不要用裸布尔标记。
- 本项目的主题变量把 `--el-color-primary-light-9` / `--el-fill-color-blank` 固定成浅色（未随暗色反转）。teleport 到 body 的弹窗里，凡是用这两个变量的选中行、翻页/图标按钮，暗色下会“白底白字”；必须补 `html.dark` 覆盖（选中行 `color-mix(primary 18%, transparent)`、按钮 `--el-fill-color-light` + `--el-border-color-light`）。暗色验收要覆盖选中态和所有自绘按钮，不只是正文。

## 文章详情系列连载 UI（Detail.vue）

- 数据组装模式：详情页复用 `blogApi.list({ page, pageSize: 50, series })` 翻页拉全（`for` 循环 + `records.length >= total || batch.length === 0` 双停条件 + 页数上限兜底），配 `const seq = ++fetchSeq` 请求序号守卫，路由切篇时旧响应直接丢弃；`currentIndex` 按 `slug === route.params.slug` 匹配（不用 id）。
- `currentIndex === -1`（密码篇/私密篇不在公开列表）时只隐藏文末 prev/next 整块；系列卡降级为「共 M 篇」（不写第 ? / M），系列目录照常显示。
- 系列接口失败静默降级：`seriesLoadFailed` 标志让三块 UI 全不渲染，`console.error` 只留一条；文章正文不受影响。全局 toast 抑制走调用级 `silent`：`blogApi.list(params, { silent: true })` → `call()` 第 13 参 `{silent:true}` → `config.js` catch 里给 error 打 `__silent` → `auth.js` 非 401 分支跳过 `ElMessage.error`。注意 superagent 错误是包装对象（无 `.message`），`__silent` 打在顶层对象上，判断也读顶层。
- **读者主题偏好持久化只挂选择器 `@change`，绝不能挂 `watch(theme)`**：`load()` 按文章 themeKey 初始化赋值会触发 watcher，把作者主题写进读者全局偏好——读者访问任何文章都会污染全局选择、覆盖其它文章的作者主题（实测复现）。全局 key `blog_theme`（显式选择才写）+ 旧版 `blog_theme:<slug>` 只读兜底一个版本。
- 暗色自绘面层配方：卡片底 `color-mix(in srgb, var(--el-color-primary) 4%, var(--el-bg-color))`（`--el-bg-color` 暗色反转到 #141414，整卡随之变暗）；描边用 `var(--el-border-color-light)`（theme.js 暗色已设 #363637）或 primary 透明 color-mix，**不要** `--el-border-color-lighter`（暗色不反转，近白）。
- prev/next 双卡：仅剩一张卡时容器加 `justify-content: center` + 卡 `flex: 0 1 420px`；≤720px 媒体查询里统一 `flex: none; width: 100%`——column 方向上 `flex-basis 420px` 会解释成高度，必须覆盖。
- 桌面双目录堆叠：aside 的 `v-if` 从 `toc.length` 改成 `toc.length || seriesOutline.length`；系列目录容器 `max-height: min(420px, 45vh)` 内滚，当前篇 `color-mix(primary 10%, transparent)` 高亮，进篇后 `nextTick` + `scrollIntoView({ block: 'nearest' })`（watch 数据源即可，天然只在每篇首次渲染触发）。
- 测试数据直造：SQL 插 `blog_series` 一行 + 改 `blog_articles.series_id/series_order` 即成系列成员（比后台 API 快，不用登录态）；验证完按 `id + slug` 双条件硬删恢复原状。公开列表排序 `series_order ASC, published_at ASC`。
- 模拟列表接口失败：CDP `cdp("Network.enable")` + `cdp("Network.setBlockedURLs", urls=["*series=*"])`，reload 验证降级后 `setBlockedURLs urls=[]` 解除；比临时 mock 后端轻。
- `capture_screenshot()` 返回的是**临时文件路径字符串**（不是 base64），用 `shutil.copyfile(src, dst)` 落库到 evidence；截图前 `activate_tab(current_tab())`。
- 跨 reload 的 console 钩子：`goto_url` 后再装的监听会随导航丢失，用 `cdp("Page.addScriptToEvaluateOnNewDocument", source=...)` 注入 `console.error`/`unhandledrejection` 收集器，之后任意 reload 都生效。

## 暗色可读性（主题正文 / 主色浅阶 / 语义按钮 / 表格 hover）

- **primary-light-N 必须按当前模式生成**：`stores/theme.js` 里抽 `applyPrimaryScale(el, color)`，`isDark ? mix(color,'#141414',w) : mix(color,'#ffffff',w)`，`applyTheme()` 与 `setPrimaryColor()` 都走它。只改一处会在“换主色后再切亮暗”时留下旧混合基色。验证：切主色 → 切暗 → 切亮 → 切暗，逐次读 `getComputedStyle(documentElement).getPropertyValue('--el-color-primary-light-9')`（亮 #f0f9eb / 暗 #1c2518 对 #67C23A）。
- **plain 按钮文字不要被 `.el-button` 全局色吃掉**：dark.scss 的 `.el-button { color: ... }` 用 `:not(.el-button--primary):not(.el-button--success):not(.el-button--warning):not(.el-button--danger):not(.el-button--info)` 限定默认按钮；typed 按钮交给 EP 保留语义色（danger plain 仍 `#f56c6c`）。
- **plain primary 禁用态要单独给中性色**：暗色 light-9 深底上，EP 默认禁用文字用 light-5，几乎不可见（知识库「已编译」）。补 `.el-button--primary.is-plain.is-disabled { color: var(--el-text-color-secondary); background: var(--el-fill-color-light) }`。暗色 plain primary 启用态文字用 `--el-color-primary`（#409EFF on #18222b ≈ 5.8:1）。
- **暗色表格 hover 权重坑**：`.el-table .el-table__cell` 的暗色背景覆盖 (0,4,0) 压过 EP 的 `tr:hover > td`，补 `.el-table__body tr.hover-row > td.el-table__cell, .el-table__body tr:hover > td.el-table__cell { background-color: var(--el-table-row-hover-bg-color) }`。实测 #141414 → #262727（亮色仍是 #f5f7fa）。
- **掘金主题正文暗色只在 Detail.vue 覆盖**：`html.dark .article-main :deep(.blog-article[data-theme^='jj-'])`，p/li/td/th/blockquote/strong/em → `--el-text-color-regular`；thead 换 `--el-fill-color-light` 底；表格边框 `--el-border-color-light`；标题/链接保留主题色（channing #4dd0e1 对 #141414 = 10.02:1）。行内 code 必须按 `p code, li code...` 限定，直接写 `code` 会连 `pre > code` 一起覆盖、毁掉代码块高亮。
- **ECharts canvas 不解析 CSS 变量**：仪表盘图表文字/网格/饼图描边用 `computed(() => themeStore.isDark ? '#a3a6ad' : '#52514e')` 之类的 JS 色值，放 computed 选项里随主题重算。
- **scoped 页面自绘色板保亮色像素不变**：在根容器定义 `--dash-title: #1f1f1f` 等原始亮色值，再写 `html.dark .dashboard-container { --dash-title: var(--el-text-color-primary); ... }`；既保证亮色与改前逐像素一致，又让暗色走 EP 变量。
- **ElMessageBox 是英文**：`main.js` 需 `import zhCn from 'element-plus/es/locale/lang/zh-cn'` + `app.use(ElementPlus, { locale: zhCn })`，否则内置按钮是 Cancel/OK。
- 自测对比度脚本：`getComputedStyle` 取色后按 WCAG 公式算；半透明底先用 `composite = fg*a + bg*(1-a)` 合成再算（否则 rgba(77,208,225,.15) 会得出假低值）。后台登录态可直接读 `document.querySelector('#app').__vue_app__.config.globalProperties.$pinia._s.get('theme')` 调 store 方法验证重算。

## 文章详情移动阅读（TOC 抽屉 / 阅读设置 / 图片灯箱）

- 三件套全部挂在 `Detail.vue` + `components/blog/ImgLightbox.vue`，不改共享 `MarkdownViewer`/`themes.scss`/`blogThemes.js`。桌面 aside 与移动抽屉是两份结构：抽屉内容样式放**非 scoped** `<style lang="scss">`，前缀 `.blog-toc-drawer`（EP teleport 后 scoped 失效），暗色分隔线用局部变量 `--toc-drawer-divider`（`html.dark &` 换 `--el-border-color-light`）。
- 右下悬浮钮的坐标冲突：`AiCompanion` 的触发器固定在 `right:28/bottom:28/z-40`，同角 new FAB 必须上移（TOC 钮用 `bottom:88px`）。新增任何 fixed 角标前先 grep `position: fixed` 的既有组件。
- FAB 遮文末问题：滚动联动里用 `getBoundingClientRect` 检测 `.related-section/.series-nav/.article-footer` 与按钮区域相交，命中加 `.is-hidden`（opacity+visibility 过渡淡出）。比"距底部阈值"准：短文/长文都能盖住 footer 的场景都覆盖。
- 阅读设置应用模式：字号/行距绑定在 `.article-main` 的 CSS 变量（`--reader-fs/--reader-lh`），消费规则 `.article-main :deep(.blog-article)`（ specificity 0-2-0 胜主题的 0-1-0）。主题内 h1-h4/code 全是 em 相对值，改根字号自动跟随，无需动 themes.scss。
- **掘金主题把 `pre>code` 钉死 12px**（第三方包样式，`[data-theme="jj-x"] pre > code` 优先级压过 `:where` 基础规则）：不要改 blogThemes.js（编辑器预览共用），在 Detail.vue 里 `font-size: calc(12px * var(--reader-code-scale, 1))`，JS 端给 `--reader-code-scale = fs/16`——默认档比例=1，视觉与基线逐像素一致，非默认档跟随缩放。这是"第三方钉死 px 但要跟随缩放"的通用解法。
- **授权掘金主题把段落/标题字号也钉死 px**（如 `p{14px}`、`h1{30px}`）：只改根字号对这些元素完全无效（QA P2-1）。通用解法：注入主题 CSS 前正则改写 `font-size:Npx` → `calc(Npx * var(--reader-text-scale, 1))`，标准档不注入变量（`var()` 兜底 1 → 与基线逐像素一致），其它档整体缩放（特大 14→17.5、h1 24→30）。只改 `Detail.vue` 的注入副本，共享 `blogThemes.js` 与编辑器预览不动；自定义主题不换算（尊重作者原样）。
- 授权主题 `h1{width:max-content}` 做装饰下划线，长标题在窄屏超出容器被裁切（QA P2-2，`.blog-article` 内部 785/358）。修法：`.article-main :deep(.blog-article[data-theme^='jj-'] h1){ width:fit-content; max-width:100%; overflow:hidden }`，短标题保留居中装饰、长标题换行、伪元素裁到框内。
- 偏好持久化纪律（同主题偏好的 O2 教训）：默认值**不落盘**（key 不存在=默认态）、写 key 只挂控件 `@change`、恢复默认用 `removeItem` 而非写默认值、全组件禁止 watch 偏好 ref。读取时对 JSON 与枚举值双重容错（坏值回落默认）。
- 灯箱不用 EP 弹层（自绘 fixed + z-index 3000）， Teleport 到 body 后 scoped 样式**仍然生效**（data-v 属性在自绘模板元素上），只有 EP 内部结构才需要前缀类。滚动锁保存/复位原值 + `onBeforeUnmount` 兜底；打开时 `closeBtn.focus()` + window keydown（Esc/左右箭头），端点 no-op。
- 灯箱事件委托：`.article-main` 上一个 `@click`，`target.closest('.blog-article img')` 且 `!img.closest('a')` 才开；列表从 `e.currentTarget` 内收集（`el.currentSrc || el.src`），用节点 indexOf 定位起点，天然排除封面图与 `a>img`。合成 click 派发在 `a>img` 上会触发真实导航（Chrome 对不可信 click 也走 anchor 默认行为）——验证守卫时注意 tab 会被带跑。
- `el-popover` 自定义内容暗色：EP 弹层底色变量 `--el-bg-color-overlay` 在本项目暗色**未反转**（测得纯白底），修法是 `html.dark .<popper-class> { --el-bg-color-overlay: var(--el-bg-color); }`（局部变量映射，箭头颜色跟随），比逐条覆盖 background 干净。
- `el-segmented`（EP 2.9 可用）做档位选择器：选项 `[{label,value}]`、label 短中文时 264px popper 宽度足够；`v-model` + `@change="persist"` 组合即"显式才落盘"。
- 移动断点抽屉复用 HeaderLayout 模式：`matchMedia('(max-width: 1024px)')` + change 监听（放大自动关抽屉）+ `@close` 同步状态 + Esc/遮罩自带的关闭路径；`onMounted` 注册 `onBeforeUnmount` 移除。
- 截图验证遮罩类 UI 别靠目测：用 PIL 采样角/边像素 RGB（rgba(0,0,0,.86) 盖白底 = rgb(36,36,36)），headless 合成时偶发截图缺层，目测误判。
- 测试图片用 data URI 直接 UPDATE 进 `content_md`（python zlib 手搓 PNG → base64 → SQL），零外网依赖、验证完按备份还原；注意 `SELECT INTO DUMPFILE` 被 secure-file-priv 禁，备份走公开 API curl。

## 复制链接按钮（文章页顶栏）

- `Detail.vue` 顶栏图标胶囊复用 `.reader-pill-btn` + 固定 `width`（桌面 32 / ≤720 36），只覆盖 `padding: 0; justify-content: center`；成功/失败态用 class 换色，文案走 `title`/`aria-label`，不弹 toast。
- 亮色语义色要深一档：`--share-ok: #15803d` / `--share-fail: #b91c1c`（EP 默认 success/danger 在浅底 <3:1）；暗色再 `html.dark .reader-share-btn { --share-ok: var(--el-color-success); --share-fail: var(--el-color-danger) }`（scoped 里顶层 `html.dark .xxx` 可用）。
- 复制链路 `navigator.clipboard.writeText` → 不可用/reject 回退 `textarea + execCommand`；回退用 `try/catch/finally { ta?.remove() }`，卸载时 `shareSeq += 1` 作废在途结果并清复位 timer。

## 侧边阅读进度小书虫（ReadingBuddy）

- `components/blog/ReadingBuddy.vue`：props `progress`（0–100）纯展示，复用 Detail 的 `updateProgress`。根节点 `pointer-events:none` + `aria-hidden="true"`，SVG 无 `tabindex`，实测 Tab 不新增焦点。
- 纯 CSS 动画，不注册 timer：摇摆 2.4s；眨眼用一个 4.2s 长周期 keyframe（前 90% 保持 `scaleY(1)`，93–96% 压到 0.12）实现“每 ~4s 眨一次”。SVG 子部件动画加 `transform-box: fill-box; transform-origin: center`。
- **SVG 定位与动画必须分层**：CSS `transform` 会覆盖 SVG 的 `transform` 属性，同一元素上不能既写 `transform="translate(...)"` 又跑 keyframes。外层 `<g>` 静态定位，动画加在内层 `<path>`/`<g>`。
- 暗色：根节点定义 `--rb-*` 局部变量，`html.dark .reading-buddy` 覆盖身体/眼睛/轨道/描边。轨道点线在暗色用 `color-mix(--el-text-color-secondary 50%, transparent)`；`--el-border-color-light` 混在 #0a0a0a 上几乎看不见。
- 固定层 z-index 必须低于顶栏：本项目 `HeaderLayout .nav-header` 是 z=10，所以用 9（spec 建议的 15 会压过顶栏）。TOC FAB / AI FAB 是 30/40，抽屉 overlay 2000+。
- **窄屏净空要按正文实际左缘算**：正文左缘就是页面 padding（≤720 为 16px，721–768 为 24px，`.blog-article` 本身无 padding），22px 吉祥物居中在轨道上必然压字。窄屏把轨道 `left` 收到 8–9px 并整体 `scale(.85)`（721–820 用 .82）。身体 ink 只占 viewBox 中间约 51%，实际离正文还有 1–2px；验收用 `.blog-article p` 的 `getBoundingClientRect().left` 对比 `.rb-worm` 盒，不要只看轨道盒。
- **桌面 TOC 侧栏断点也要收窄轨道**：`Detail.vue` 的 TOC aside 在 `>1024px` 出现，正文从居中变左对齐，1025–1100 时首字 x 仅 24–49px；默认 `left: clamp(10px, 3vw, 36px)`（约 31–33px）会让 22px 虫体压首字与封面左缘。加 `@media (min-width:1025px) and (max-width:1100px) { left:8px; transform:scale(.82); transform-origin:left top }`（与 721–820 同策略）；1101+ 正文重新居中，默认布局不变。只改窄屏断点会漏掉这一整段真实视口宽度。
- 位置精度断言：`(worm中心 - rail顶)/rail高*100` 必须等于 `scrollY/max*100`（本次 390/768/1024/1440 误差 ≤0.01%）；`fill` 高度同比例。文章滚动高度 ≤ 视口时 `max=0` → progress 固定 0%，组件停在起点不闪烁。
- reduced-motion 用 CDP `Emulation.setEmulatedMedia(features=[{name:'prefers-reduced-motion',value:'reduce'}])`；除 keyframes 外，`.rb-worm/.rb-rail-fill/.rb-glow` 的 transition 也要置 none。完成态保留静态花/笑脸，星星保持 opacity 0。
- 完成态只由 `progress>=99.5` 加 `.is-done` 触发一次性开花/星星动画（`animation: ... both`），回到 100% 以下移除 class 即复位；不要用 JS 计时器驱动渲染。
- 证据命名 `reading-buddy-<宽>-<亮/暗>-<0/50/100>.png`，另附局部放大图便于检查眼睛/腮红/花。

## 阅读端体验修复（H1 去重 / TOC 粘性高亮 / 封面兜底）

- **`#app` 不要写任何 `overflow`**：`auto/hidden/clip/scroll` 都会让 `#app` 成为 sticky 的 scrollport，而真正滚动发生在 document 上 → 文章页 `.toc-aside { position: sticky; top: 96px }` 永远不粘（实测 scrollY 400/800/1200 时 y=-280/-680/-1080）。改成 `visible` 后同一组位移测得 96/96/96。回归范围：博客列表/长短文/归档/标签/系列、wiki 列表与详情、about、404、chat、assistant、workflow；断言 `scrollY` 能到 `scrollHeight-innerHeight`、`scrollWidth===clientWidth`、`#app` computed overflow 为 visible。后台不受影响（`AdminLayout .main` 自己 `overflow-y:auto`）。
- **正文首行 H1 去重只做展示层**：`utils/blogMarkdown.js` 的 `stripLeadingArticleTitle(markdown, title)` 跳过 BOM/空行后，仅当首个非空行是单级 ATX `#` 且「去行内标记 + 空白折叠 + 小写」后与 `article.title` 相等（或满足下方高相似规则）时，删该行+其后最多一个空行；`##`、无空格 `#标题`、带 `#` 结尾但不带空格的写法都不删。归一化要先去图片/链接/HTML，再去 `* _ ~ \`` 与反斜杠转义；行尾闭合 `###` 用 `(?:[ \t]+#+)?` 吃掉。`Detail.vue` 用 computed 传给 `MarkdownViewer`，密码解锁后同一 computed 自动生效；wiki 等其它入口不动。
- **首行 H1 去重 = 精确匹配 or 高相似改写**：Docker 文 title 与正文 H1 是同一标题的改写（冒号/后缀差异），只做精确匹配会留下 2 个 H1。判定扩展为：归一化后相等，**或**双方长度均 ≥ 6 且字符 bigram Dice ≥ 0.7（该例实测 0.83）。短标题（「前言」「写在前面」）只精确匹配，避免误删；`##`、无空格 `#标题`、非首行、正文后续 H1 仍不动。Dice 分母用 `(lenA-1)+(lenB-1)`（bigram 总数），多重集交集取 `min(count)`；不要引入依赖。
- **纯函数级验证不启动浏览器**：在 `static/frontend` 下写临时 `.mjs`，用 Vite 的 `createServer({ middlewareMode:true, configFile:false })` + `server.ssrLoadModule('/src/utils/blogMarkdown.js')` 直接 import 真实模块（`import.meta.env` 才有值），跑断言后 `server.close()`；脚本必须放在 frontend 目录内（否则解析不到 `vite`），跑完即删。验证「正文逐字不变」时用真实 API 内容断言 `输出 === 源.slice(被删H1行长度+2)`，比肉眼比对可靠。
- **TOC 当前章节高亮**：`IntersectionObserver(rootMargin: '-88px 0px -70% 0px')` 只当触发器，回调里做一次纯几何计算（取最后一个 `getBoundingClientRect().top <= 96` 的标题）；同时复用既有 passive scroll 的 `updateProgress` 调同一函数，避免 IO 在后台/快速跳转时滞后 1 节。`scrollTo(bottom)` 时在 scroll handler 里强制最后一项（`max > 8 && scrollY >= max - 2`，短文/不可滚动页不触发）。初始赋值第一项；桌面 aside 与移动抽屉共用 `activeHeadingId`，绑定 `.is-active` + `aria-current="location"`；视觉用文字色 + 左侧 2px 标记（`::before`, `position:relative`），不靠颜色单通道。
- **观察器生命周期**：切篇时 `toc.value=[]`、`activeHeadingId=''`、`disconnect()`；`onBeforeUnmount` 再断一次。验证方法：在 `Page.addScriptToEvaluateOnNewDocument` 包一层 IntersectionObserver 统计 `created/disconnected`，用 SPA 点击（列表→文章→面包屑返回）而不是 `goto_url`（整页刷新会重置统计）；离开详情后 `created === disconnected`。
- **锚点偏移**：只给文章页 `.article-main :deep(.blog-article h1/h2/h3)` 加 `scroll-margin-top: 88px`；点击目录后标题 `getBoundingClientRect().top` 应为 88（验收区间 64–152）。不要加到 themes.scss（编辑器预览无需要）。
- **封面失败兜底**：`@error` 置 `coverFailed`，失败时 `v-if` 移掉 `<img>`、容器保留原比例并渲染 `.ac-cover-fallback`（`position:absolute; inset:0`，主色渐变 `color-mix` + `<el-icon><Picture/></el-icon>`）；封面 `alt=""`（标题已在相邻文本）。卡片比例由 variant 的 `aspect-ratio` 决定，所以 404 前后容器高度逐像素不变（实测首页 hero 440、标准卡 169/200，阻断前后完全一致）。详情头图用 `article-cover-wrap` 包一层，占位 `aspect-ratio:1200/630; max-height:400px`，与本地 1200×630 封面高度 378/379px 仅差 1px。article 变化时 watch `[id, coverUrl]` 重置失败态。
- **封面兜底验证不写库**：`Network.enable` + `Network.setBlockedURLs(urls=["*covers*","*static.ai.txing.vip*"])` 后 reload，断言卡片 `.ac-cover-fallback` 存在、`img` 数量 0、`alt` 为 null、卡片高度与阻断前相同；`urls=[]` 恢复。比 Fetch 拦截简单且不会卡住 load。
- **小书虫状态守卫**：`<ReadingBuddy v-if="article" …>`；Detail `load()` 一开始就 `article=null`，所以 loading/error/needsPassword 自然不渲染。验证密码态用 `Fetch.enable` 把详情接口 fulfill 成 `{"code":6,...}`（循环 `drain_events()` 处理 `Fetch.requestPaused`）；错误态用 `Network.setBlockedURLs` 阻断文章接口；两者都应看到 `.reading-buddy` 数量 0，正常文章为 1。
- 证据命名 `reading-polish-{h1-after,toc-sticky,toc-sticky-dark,cover-fallback,mobile-drawer,regression}-<宽>-<亮/暗>[-<scrollY>].png`。

## 自测（浏览器链路）

- WSL 自带 headless Chromium 缺 `libnspr4.so`，不要用 `p.chromium.launch()`；用 Windows Chrome CDP：`BU_CDP_URL=http://localhost:9223 browser-use`，首次 `new_tab()`，后续 `goto_url()` + `time.sleep`。
- dev server 需 `pnpm dev --host 0.0.0.0 --port <port> --strictPort`，Windows Chrome 可经 localhost 访问 WSL。
- 空态数据用临时 mock 后端（`VITE_PROXY_TARGET=http://localhost:8099`）比浏览器拦截更稳；mock 暴露 `/api/__mode/<state>` 切换「有内容/真空/搜索空/500」，搜索空态由 keyword 参数决定。
- 暗色：仅给 `html` 加 `dark` class 不会生效（主题变量在 `stores/theme.js applyTheme` 里内联设置）。验证时模拟 class + `--el-bg-color/#141414` 等内联变量，或从已调用 `initTheme()` 的页面切换后再进目标页。
- 共享 Chrome（9223）有多个并行会话，`new_tab` 后 target 会被别的会话抢走，`js` 会跑到别人的 tab（典型症状：点击导航后 `location.pathname` 变成 `/preview.html`、`querySelector` 为 null）。**`BU_CDP_URL` 不能切换已存在的 daemon**：必须换 `BU_NAME`，例如 `BU_NAME=navtest BU_CDP_URL=http://localhost:9224`，并用独立 headless Chrome：
  `"/mnt/c/Program Files/Google/Chrome/Application/chrome.exe" --headless=new --remote-debugging-port=9224 --user-data-dir="C:\\Temp\\bu-nav-5177" about:blank &`
- 移动端点汉堡/遮罩用 JS 触发即可，但 `el-overlay` 的关闭依赖 `useSameTarget`，合成测试必须依次派发 `mousedown` → `mouseup` → `click`，只派发 `click` 不会关闭。Esc 用 `document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', ... }))`。
- 抽屉断言清单：`aria-expanded` 随开合变化、`#mobile-nav` 8 项、当前项 `aria-current="page"`、`body.el-popup-parent--hidden` 滚动锁、关闭后 `document.activeElement === .nav-toggle`、`scrollWidth === clientWidth`（320/375/390/960/961/1440）。
- 后台（隐藏 tab）的 `setTimeout` 会被 Chrome 节流：80ms 的 popup 重定位、8s 的撤销过期在未激活的 tab 里会延后甚至“看起来不生效”。做此类计时断言前先 `activate_tab(current_tab())`，并留足余量（撤销过期等 10s）。
- **隐藏 tab 里 CSS transition 不推进、程序化 scroll 不派发真实 scroll 事件**：`window.scrollTo()` 后 `scrollY` 已是新值、inline style 也已更新，但 `getBoundingClientRect()` 仍停在旧位置（transition 冻结），滚动监听也不会跑。做位置/遮挡断言前先 `activate_tab(current_tab())`；每次 `scrollTo` 后等一帧再手动 `window.dispatchEvent(new Event('scroll'))`（同一句里 scroll 后立刻派发，监听读到的还是旧 scrollY）。
- 组件级独立 preview（不登录后台）：在 frontend 根目录临时加 `xxx-preview.html` + `src/xxx-preview.js`，`createApp` 里只挂目标组件并用 mock 数据。**入口必须先 `import '@/api/index.js'` 再 import 组件**：只引 `@/api/blog` 时会走 `api/config.js → api/index.js → api/config.js` 循环，触发 `Cannot access 'apiClient' before initialization`（真实应用由 router/store 的加载顺序侥幸避开）。组件若初始 `modelValue=true`，加载逻辑的 watcher 必须 `{ immediate: true }`。
- 独立 preview 的后端用普通 Node HTTP server 放在代理目标端口（`VITE_PROXY_TARGET=http://localhost:8099`），按路径返回 `{code,msg,data}` 即可；比浏览器拦截稳，且能随时用 `kill` 模拟列表/详情失败与重试。
- 弹窗离场过渡在未激活 tab 会卡在 `dialog-fade-leave-active`；断言“弹窗已关闭”前先 `activate_tab(current_tab())`，或直接判断 `.el-overlay` 的 `display`。
- **隐藏 tab 下 `js()` 能跑，但可信输入可能不生效**（`click_at_xy` / `Input.dispatchKeyEvent` 全部无反应，DOM 坐标与焦点都正常）：先 `cdp("Emulation.setFocusEmulationEnabled", enabled=True)` 把 `visibilityState` 变成 visible；仍不行就用 `cdp("Runtime.evaluate", expression="<el>.click()", userGesture=True)`（剪贴板写入需要用户激活）。
- 剪贴板断言：先 `cdp("Browser.grantPermissions", origin="http://127.0.0.1:5174", permissions=["clipboardReadWrite","clipboardSanitizedWrite"])`，再在点击后立刻 `navigator.clipboard.readText()`；共享 Chrome 的剪贴板会被并行会话覆盖，必要时 hook `navigator.clipboard.writeText` 记录入参。
- 短计时（如 1.6s 复位）在后台 tab 会被整秒节流，别用 wall-clock 卡点；wrap `setTimeout/clearTimeout` 只统计目标毫秒数，用 clear/set 次数验证“连续点击重置计时器”。

## 阅读控件可视化（主题面板 / 阅读设置 / BlogArrow）

- **el-tooltip 不能包 el-popover 的 `#reference`**（两层 popper 互抢事件：popover 打不开）。直接把原生 button 作为 reference；hover 提示用原生 `title`。另外 EP 的 popper trigger 会托管 aria 属性——`role=tooltip` 时 `aria-expanded` 被 removeAttribute，模板里自绑 `:aria-expanded` 是无效代码，开合态用 class（`is-open`）表达。
- EP popover 的 `width` prop 走 `addUnit`：传 `'min(304px, calc(100vw - 32px))'` 这类字符串有效（数字才加 px）。窄屏防贴边 = `:placement="isNarrow ? 'bottom-start' : 'bottom-end'"` + 响应式 width（复用已有 matchMedia ref，不要新建）；`bottom-end` 在移动端会把弹层推到 x=0 贴左边缘。
- 主题色圆点取色：`blogThemes.js` 导出 `getThemeDotColor(key, extraCss)`——hex 正则 + 饱和度过滤（max-min<40 或亮度过高/过低跳过）+ Map memoize；内置主题静态映射，minimal 直接给 `'var(--el-color-primary)'`（CSS 变量可以做 `--dot-c` 再被 color-mix 消费出同色细环/光环，弹层 teleport 到 body 也解析得到）。掘金包 import 只在 blogThemes.js，不要扩散到其它 chunk。
- **memoize 别缓存“数据未到时的回落值”**：自定义主题的 css 来自异步 API，首屏 `getThemeDotColor(key)` 只能拿到回落灰并被 Map 缓存 → API 返回后永远灰点（触发胶囊在首屏就渲染，必然踩中）。修法：命中缓存但值为回落灰且本次带了 `extraCss` 时重算；带 css 仍提不出颜色则不写缓存。通用规则：缓存 key 要包含输入维度，或只缓存“确定结果”。
- `components/common/ArrowIcon.vue`（原 `BlogArrow.vue`）：子组件根 svg 会同时带自身与父级两个 data-v 属性，父级**顶层**规则 `.x:hover .arrow-icon { transform: translateX(3px) }` 能命中（嵌套 :deep 依旧不行）；左箭头用内层 `<g class="arrow-icon-flip">` scaleX(-1) 翻转，与父级打在根元素上的 hover 平移互不覆盖。
- **文本箭头换图标要“不像字符”**：不要用「横线 + 箭头头」（`M4 12h15` + `M13 6...`），12px 下与 `→` 几乎同形，会被直接判定“没换”。用无横线 chevron 单路径 `M9 18l6-6-6-6`（viewBox 24、stroke 2、圆头圆角），一眼可辨。默认 14、链接内 12–13。
- 通用组件改名/迁移时，父级 scoped 里所有 `.旧根类名` 的 hover 选择器必须同步改（本次 6 个博客文件 `.blog-arrow` → `.arrow-icon`）；grep 旧类名确认无残留，否则 hover 位移静默失效。
- **后台 tab 冻结 CSS transition 的截图坑（升级版）**：共享 Chrome 隐藏 tab 不产帧 → EP popper enter/leave 卡在 `*-enter-active`（display:block 不退）、截图拍到半透明面板、hover transform 停在 matrix(0,0,0,1,0,0)。断言/截图前 `activate_tab` + 轮询 computed `opacity`/className 直到稳定；还不行就重发一次 `Emulation.setDeviceMetricsOverride` 强制新帧。`js()` 里跑 rAF 链的 promise 会 5s 超时——rAF 在后台根本不调度，别用它泵帧。
- 弹层内 `el-input` 暗色白底：`.blog-theme-pop` 的 `html.dark &` 里把 `--el-fill-color-blank: var(--el-fill-color-light)`（theme.js 暗色已设 #262727），比逐条覆盖 input 样式干净。
- **多 worktree 端口归属不要信记忆**：先 `ls -l /proc/<vite-pid>/cwd` 确认（本次 5173 属 feat-about_me_opt，feat-blog 实为 5174 且带 `VITE_PROXY_TARGET=8083`）。导航后若 URL 变 `#/`、渲染的是 welcome 页，就是打错 worktree 了。
- **popover 触发器的 ARIA 交给 EP**：`ElPopperTrigger` 会按 tooltip 注入的 `role` 生成 `aria-haspopup/aria-expanded/aria-controls`；popover 默认 `role=tooltip` 时这三个值均为 undefined，模板里自绑会被移除。给 `<el-popover role="dialog">`（值必须在 `roleTypes` 内）即可获得 `haspopup=dialog + expanded`，内容根也带 `role=dialog`。不要再手写 aria-haspopup。
- **弹层贴边**：EP 的 `preventOverflow` 默认 `padding:0`，窄屏 `bottom-start` 时面板可以严丝合缝压到视口边（390 下 right=390，圆角被裁）。给 `:popper-options` 传 `{ modifiers: [{ name:'preventOverflow', options:{ padding:{ top:0,right:16,bottom:0,left:16 } } }] }`；EP 会把它 append 到内置 modifier 后，Popper 按 name 合并，不影响 offset/arrow。
- **打开态统一**：popover 用 `v-model:visible` + 触发器 `:class="{ 'is-open': visible }"`，不要只给主题按钮加；否则同类控件反馈不一致（QA P2-3）。
- **亮色弹层小字对比度**：EP `--el-text-color-secondary`(#909399)≈3.08:1、`--el-text-color-placeholder`(#a8abb2)≈2.3:1 不达 AA。弹层内 `html:not(.dark) & { --el-text-color-secondary: #6b7280; --el-text-color-placeholder: #6b7280 }`（≈4.83:1）局部压深即可，暗色 EP 值已达标不要动。

## 公开博客视觉系统（科技极简 + 推荐阅读）



- tokens 统一在 `src/styles/blog/public.scss`，全局 import 一次，作用域 `.blog-public`；暗色写在 `html.dark .blog-public`（普通全局 CSS，别写 `:global`）。页面根节点加 `class="blog-public"`，共享组件只消费 `--bp-*`，不要回退页面级 `--bg-primary`。
- 轻量文本强调色：`--bp-accent-text: color-mix(in srgb, var(--el-color-primary) 70%, #0a0a0a)`（亮色），暗色覆盖回主色。主色 `#409EFF` 在白底只有 ~2.9:1，小字号标签/链接必须用该变量；淡文字 `--bp-text-faint` 亮色取 `#6b7280`、暗色取 `#8b909a`，否则 11–12px 元信息不达 4.5:1。
- 亮/暗底色建议直接断言 `getComputedStyle(document.querySelector('.blog-public')).backgroundColor`（#fafafa / #0a0a0a）。切换主题后颜色有 200ms transition，**共享/隐藏 tab 会严重节流**；截图前 `activate_tab(current_tab())` 并轮询 `html.dark` + 计算色到位，否则会截到上一主题的过渡中间色。
- EP `el-drawer`/`el-popover` teleport 到 body，**继承不到 `.blog-public` 的 tokens**；抽屉/气泡内需要局部变量（如 `--toc-drawer-accent`、`--toc-drawer-divider`），暗色用 `html.dark &` 覆盖。分隔线用随亮暗反转的 `--el-border-color-light`，不要 `--el-border-color-lighter`。
- 卡片网格数量不固定时用 `repeat(auto-fit, minmax(280px, 1fr))`：1 篇整行、2 篇对半、3 篇三等分，避免少量文章留下空洞。无封面卡加 `align-self:start; height:auto`，否则等高网格会在卡内留出一大块空白（要的是卡与卡之间的留白）。
- 精选区数据：`blogApi.list({ featured: 1, pageSize: 3 })`；后端 VO 的 `featured` 是 `omitempty`，false 时字段不存在，判断用 `post.featured === true/1`。精选不足 3 篇用同页最新文章按 id 去重补位；无精选退化为最新 3 篇；搜索/时间筛选/翻页时隐藏精选区。
- 推荐阅读 `GET /api/blog/recommendations?exclude=<slug>&limit=3`：前端仍要再过滤一次 `item.slug !== exclude`；失败 `silent:true` + 空数组直接隐藏整块，避免接口未就绪时弹 toast。
- 后台「推荐」开关：`form.featured` 必须同时进入 `snapshotOfForm()` 与保存 payload；验证 dirty 基线用「开→关」应回到无“未保存”。后台列表表格与移动卡片都要 `el-tag 推荐`，字段来自 `row.featured`。
- 归档页按年月分组可直接翻页拉公开列表（pageSize 50、页数上限），年份用大号等宽数字；不再依赖 `/api/blog/archive` 聚合（聚合接口只给月份计数）。
- 自测 mock 数据可走 CDP Fetch：`Fetch.enable(patterns=[...])` → 页面导航后用 `drain_events()` 过滤 `Fetch.requestPaused`，按 URL 选择 `Fetch.fulfillRequest`（body 需 base64）或 `Fetch.continueRequest`。适合验证精选/无精选、无封面卡、分页与空态，不必起 mock 后端。
- 已知后端行为：公开列表 `keyword` 走 MySQL ngram FULLTEXT，无意义关键词也可能命中（`zzzz-no-match` 返回全量），前端空态需用年份筛选或 mock 验证；不要据此改前端搜索逻辑。

## 阅读交互补漏（搜索chip / 弹层键盘焦点 / FAB避让）

- **列表页搜索状态 chip（P2-3 模式）**：显示条件 = `keyword.trim()` 非空 && 输入行不可见（`matchMedia('(max-width: 720px)')`，与 `.filter-search` 折叠断点同源抽 ref + change 监听）。桌面输入框常驻可见时永不渲染 chip（否则与输入框重复展示同一关键词）。清除 = 清 keyword + `searchOpen=false` + `page=1; loadPosts()` + `route.query.keyword` 存在才 `router.push` 删键（保留 year/month，与 clearYear 同法）+ `nextTick` 后焦点回搜索按钮（`offsetParent === null` 时兜底聚焦输入框）。单 `<button>` 承载「搜索：{kw} ×」，Enter/Space 原生激活；长关键词 `text-overflow: ellipsis` 防溢出。现有搜索语义（applySearch 不写 URL）保持不变，chip 只负责清除深链场景的 `?keyword=`。
- **EP popover 键盘焦点（P2-6 通用解法）**：EP popover（click 触发）不管理焦点——tooltip/popover 源码无 escape 逻辑，且离场 `onTransitionLeave` 会把焦点丢给 body。需自实现三件：① watch(visible) open→`nextTick` 后 `querySelector(popper-class)` 内目标 `focus({preventScroll:true})`；close→若 `activeElement` 仍在 popper 内则触发器 `focus()`（watch 默认 pre-flush 在 DOM patch 前跑，v-show 还没隐藏，时机正好，不会与 EP 的 body 兜底打架）；② window keydown 绑 Esc（焦点在面板内或触发器上才关，双面板各自判定）；③ 面板根容器 `tabindex="-1"` 兜底。既有 `role="dialog"`/`aria-haspopup/expanded/controls` 由 EP 托管不要手写。
- **触屏焦点门控**：把焦点移进弹层输入框会在触屏弹软键盘盖住面板——用 `(hover: hover) and (pointer: fine)` 门控，非精确指针改聚焦第一个选项按钮（按钮不弹键盘），无选项时聚焦容器。CDP `Emulation.setEmulatedMedia` 的 features 在共享 Chrome 上不生效（返回成功但 matchMedia 不变），验证时用 `Page.addScriptToEvaluateOnNewDocument` 包一层 matchMedia 对目标 query 强制 false，reload 后走真实点击路径验证。
- **radio 档位键盘**：roving tabindex（选中档 0、其余 -1）+ 组容器 `@keydown`：↑↓←→ 循环移动并**选中**、Home/End 到端点；选中后 `nextTick` 再 `querySelector('.is-active').focus()`（类名更新是异步 patch）。焦点移入面板后 Tab 自然继续（非模态 disclosure，无 trap，桌面 shift+Tab 需 CDP 真实带修饰键的 keyDown 序列）。
- **CDP 键盘验证坑**：`Input.dispatchKeyEvent` 参数不齐时**事件到达但不激活**（hook document keydown/click 对照事件流定位）：Enter 对原生 button 在此环境不合成 click；Space 必须 `key=" "` 且带 `text=" "` 才触发；Shift+Tab 要 Shift keyDown → Tab down/up → Shift keyUp 分开发。一切键盘/几何断言前先 `activate_tab`；隐藏 tab 里 scrollTo 后 scrollY 是新值但 gBCR 冻结在旧滚动位（新旧混读会得出假相交/假相离），滚动扫描加新鲜度守卫：`hero元素rect.top + scrollY ≈ 常量`，不满足就 activate 后重测。
- **fixed FAB 与全宽文本「重叠为 0」（P2-7 唯一可行解）**：文本流全宽时收缩成图标态仍相交（48px 圆 × 全宽摘要 ~2000px²），「收缩为紧凑态」方案实测不达标；唯一达标 = 滚动方向避让：下滚（delta>0 且过顶阈值且内容带宽够到 FAB）整体滑出视口，idle ≥400ms 或上滚时**遮挡判定通过才恢复**。三个关键实现点：① 隐藏态判遮挡不能读 gBCR（矩形已移出 → 恒无重叠 → 恢复循环抖动），要缓存可见时的 right/bottom 偏移 + 尺寸重建「驻留位矩形」；② 严格 rect 求交=0 需要 display:none 兜底（内容盒延伸到视口外，滑出视口的矩形仍可能与下方盒子的视口外部分相交），过渡 240ms 后定时器 300ms 置 `is-fab-gone{display:none}`；显示时同帧移除两个类（瞬时出现，不做两段式入场，避免隐藏 tab 定时器节流把恢复卡在中间态）；③ 遮挡对象只取可见文本与既有控件（`.ar-title/.ar-summary/.ar-foot/.bp-pagination` + 6px 呼吸边距），`.blog-shell` 右缘 vs FAB 左缘探测让宽屏（1440）自然不参与避让。副作用：页底若与分页近距（实测 4px 间隙 < 边距）FAB 会隐藏——保护既有控件优先于「页底常显」，上滚或间隙位即恢复。
- 证据命名 `reading-interactions-{chip,chip-focus,chip-open,fab-visible,fab-hiding,fab-hidden,fab-restored,aa-panel-focus,aa-panel-dark}-<宽>-<亮/暗>.png`。

## 自测

- 1440 桌面 + 390 移动 + 暗色
- 文章页与编辑器预览对比同一主题
- 控制台无 error，长文滚动/TOC 正常
- 后台状态列：7 态逐一核对标签/操作/tooltip；编译中页停留 >8s 看静默轮询；断网时轮询不弹 toast
- **hover 断言优先 `CSS.forcePseudoState`**：`DOM.enable` + `CSS.enable` 后用 `DOM.querySelector` 取 nodeId，再 `CSS.forcePseudoState(nodeId, ["hover"])`。共享 Chrome 切 tab 后 `Input.dispatchMouseEvent` 常命中不了（`:hover` false），隐藏 tab 下 transition 还会冻结；截图前仍要 `activate_tab`。
- **后台空态/待审核态不写库触发**：从目标元素 `__vueParentComponent` 向上找带 `setupState.list` / `versions` / `data` 的组件，临时 `list=[]; loading=false` 或 `row.ingest.state='pending_review'` 即可渲染真实模板；版本弹窗可向 `detailCache` 注入旧 title/summary 再 `loadDiff()` 造出 meta diff。导航即恢复，无需还原数据库。
- `capture_screenshot` 同一脚本内连续调用偶发 60s IPC 超时；拆成单次调用重试即可，页面状态不受影响。

## 全局 UI 规则（每轮开发自查）

### 截断文本必须可查看全文
- 凡动态文本使用 `text-overflow: ellipsis`、`white-space: nowrap` 或 `-webkit-line-clamp` 截断（标题、文件名、系列名、章节名、标签、列表项），**必须**补 `:title="完整文本"`（组件内可用原生 `title`）或 `el-tooltip`。
- 典型位置：编辑器系列排序项、文章列表卡片标题、版本历史标题、图片库文件名、AI 配图小节名、数据看板排行/未同步清单、阅读器系列目录/主题名。
- 反例：只有视觉省略号、悬停无任何提示（老板已反馈「系列内顺序标题看不全」）。
- 验收方式：DevTools 里对截断元素逐项 `getAttribute('title')` 非空；纯图形/装饰性文本可豁免。
- 该规则适用于全站（不止博客模块），新页面/新组件评审时按此检查。

### 多平台页面：顶部切换，单平台视图
- 同一类资源有多个平台（掘金/CSDN…）时，页面顶部用「平台切换器」一次只渲染一个平台的详情；不要把各平台卡片平铺堆叠（老板反馈：显示所有平台太乱）。
- 平台切换器用**官方 logo 图片**（`src/assets/logos/`）＋名称＋连接状态点，不要用「稀土/CSDN」文字徽标代替头像。
- 平台相关状态必须按平台隔离（`importStates[platform]` 之类），切换平台不能串台。

### 长列表：滚动到底自动加载
- 列表超过一屏时用滚动到底自动加载（监听真实滚动容器，后台是 `.main` 而不是 window），不要放「加载更多」手动按钮。
- 加载完要判断哨兵是否仍在视口内并继续加载，避免用户必须再滚一下才触发。

### 批量/破坏性操作必须二次确认
- 「全量同步」「批量删除」「批量发布」等操作必须 `ElMessageBox.confirm`，文案写清范围、上限和跳过规则（例如「最多 400 篇，已导入自动跳过」）。

### 导入类页面：默认收起
- 导入/批量面板默认只显示一个「导入文章」按钮，点击后才展开列表卡片；展开后提供「收起」。

### 云端部署 + 本地登录：凭据用浏览器扩展推送
- 后台在云端、作者在本地浏览器登录平台时，不能用「服务器无头登录」（WAF/验证码；CSDN 实测无头 403），也不要存账号密码。
- 正解：Chrome 扩展在本地读 Cookie（`chrome.cookies`，含 HttpOnly）→ HTTPS POST 到云端 → 用**独立接入令牌**鉴权（只允许写凭据、可吊销、库中仅存 SHA-256）。
- 扩展权限最小化：`cookies` + 平台域名 host 权限；服务器域名用 `optional_host_permissions` 在保存设置时由用户手势授权。
- 同步触发：Cookie 变化即时（防抖）+ 30 分钟 alarm 兜底；只推送摘要变化的平台。
- 服务端配套：每日校验凭据，失败写 `last_verify_error` 并在后台显示「凭据失效」提示。
- 参考实现：`tools/sync-extension/` + `/api/blog/sync/agent/credential`。

### 多平台列表页（文章管理）
- 筛选用「每个平台三态（任意/已同步/未同步）」的组合条件（AND），支持「全部已同步 / 全部未同步 / CSDN 已同步且掘金未同步」等；后端参数 `syncFilters=csdn:synced,juejin:unsynced`，用 `EXISTS/NOT EXISTS`，不要用 `NOT IN (子查询)`。
- 平台列：宽屏每平台一列（108px），≤1399px 合并为单个「同步」列并堆叠各平台状态（每行 平台名+标签），同时收起系列/阅读/更新时间，保证 1250 不横向裁切。
- 固定「操作」列会盖住溢出的内容：加列前先做总宽预算（文章 220 + 状态 88 + 可见性 84 + 知识库 128 + 系列 88 + 平台列/同步列 + 阅读 72 + 更新时间 104 + 操作 172 ≤ 容器宽）。
- 批量推送支持**同时选多个平台**（多选下拉），逐平台执行并汇总结果；按钮文案写「批量推送到 N 个平台草稿箱」。
- 多选下拉**不要用 `collapse-tags` 折叠成 +N**：已选平台数量少，必须全部显示（宽度按平台名预留，如 210px）；多到放不下时再考虑换行/折叠。

### 技术热点页（/hotspot）与后台热点管理
- 公开页：两个 Tab（技术新闻 / 热点开源项目）+ 领域 chips + 按日期分组 + 滚动加载；条目卡「详情」跳 `/blog/<slug>#hotspot-<id>`、「原文 ↗」外链 `rel="noopener nofollow"`。
- 详情锚点：等 Markdown 渲染完成后再 `scrollIntoView`，否则锚点还不存在；AI 日报显示「AI 生成 · 每日热点」与作者「AI 助手」。
- 后台热点管理单页三分区（设置 / 运行记录 / 条目），菜单红点由 `GET /api/admin/blog/hotspot/status` 的 today/last failed/partial 驱动。
- 设置保存时 API Key 用 password 输入且留空表示保持不变，页面只显示「已配置」，绝不回显明文。

### 热点开源项目卡片
- 标题格式：`中文名 · owner/repo`（无中文名时退回 owner/repo），截断必须有 title。
- 指标行：`★ 6.6k · 今日 +1220 · 创建于 2026-01 · TypeScript`，缺字段自动省略。
- 分类标签展示在卡片 tag 行；仅「热点开源项目」Tab 显示分类 chips，切换 Tab 时清空分类筛选。
- 卡片标题与「详情」按钮都可跳日报锚点；标题用 `<a href>` + `@click.prevent` 保留新标签打开/可复制链接的能力。
- 文章详情里项目介绍后跟「能做什么：」示例列表，Markdown 渲染即可，不要塞进卡片。

### 独立前台页的布局与浮动组件
- 新增公开页（如 /hotspot）必须像 /blog、/wiki 一样把路由包在 `HeaderLayout` 下，否则会丢失全站顶部导航；路由 path 保持一级（`/hotspot`），用 `children: [{path:''}]` 承载页面。
- 博客首页的 `AiCompanion`（问博客 FAB）是页面级组件，复制页面时不要一起带过来；热点/知识库等独立页默认不显示。
- 复制页头时检查「归档 / 知识库 / RSS」等博客专属链接：与页面无关的要删掉，只留合理的返回入口（如热点页保留「← 博客」）。

### AI 阅读伴侣：工具过程与抽屉拖拽
- SSE 工具事件（tool_call/tool_result）要在回答气泡里渲染成步骤行（联网搜索 / 抓取网页 / 检索博客…），运行中脉冲、完成变绿、失败变红；底部 hint 同步显示「正在…」，不要让用户只看到长时间空白。
- 抽屉左侧拖拽调宽：手柄 10px，pointerdown + window pointermove/up，宽度 clamp 320–min(900, 视口-80)，持久化 localStorage；双击恢复默认 420；移动端隐藏手柄并 100% 宽。
- Element Plus drawer 的宽度有过渡动画，拖拽后立即测量仍是旧值，验证时等 transition 结束或读取 inline style。

### AI 对话流式渲染与抽屉拖拽（2026-11-15 修复）
- **Vue 响应式陷阱**：`messages.push(assistant)` 后若继续改原始 `assistant` 对象，Vue 不会更新；必须使用 `messages.value[messages.value.length-1]` 返回的响应式代理，否则内容只在结束时（streaming 等 ref 变化）整体渲染一次，看起来“没有流式”。
- 网络 SSE 块常一次 300+ 字，直接渲染会一段段跳；用揭示队列匀速吐出（积压越多步长越大，30ms/步），视觉上才是连续打字机。
- 自动滚动只在用户接近底部时执行，用户上翻历史时不要抢滚动。
- 抽屉拖拽：pointermove 里**只直接改 drawer DOM 的 width**（requestAnimationFrame 节流），不要每帧改 Vue ref；拖动时给 body 加 class 禁用抽屉 width transition；pointerup 后再同步一次 ref/localStorage；setPointerCapture 用 try/catch。
- Element Plus drawer 宽度有过渡，拖拽后立即测宽度会读到旧值；验证时等约 300ms 或读 inline style。

### SSE 失败要立刻收尾
- 限流/网络/服务端错误时：清空 pending 状态、隐藏「停止」、移除空的「…」回答气泡，错误文案留在输入框上方；否则用户会看到一直卡着的消息框。
- 不要只设置 errorText 就结束，`streaming`、`assistant.pending`、工具状态和揭示队列都要复位/取消。
- SSE 客户端需从 localStorage 带 `Authorization`，后台/超管豁免依赖这个头。

### 划词提问的选择范围
- 选区过短（<8 字）或过长会被静默隐藏；原上限 500 字经常挡掉跨段选择，现放宽到 8–2000 字。
- 追问引用只截取前 1200 字作为上下文，避免整篇正文塞给模型；quote chip 显示截断后的内容。
- 按钮在 mouseup 后下一帧才渲染，自动化测试要等一拍再查询/点击。

### AI 对话本地持久化
- key：`blog-ai-history:v1:article:<slug>` / `blog-ai-history:v1:global`，每篇文章/全站问答互不串；最多 30 条消息，sessionId 一起保存。
- 持久化时机：发送时先存用户问题，完成/失败/停止/卸载时再存最终内容；空 assistant 消息过滤，历史不以 assistant 开头。
- 切换文章时先保存旧 key 再加载新 key；同一组件切换 slug 必须 watch props，而不是只依赖 onMounted。
- 换设备/清浏览器数据会丢失，这是本地方案的预期边界。

### 热点收藏（2026-11-15）
- 收藏只针对开源项目卡片（kind=project），新闻不显示收藏按钮；存储 `blog_hotspot_starred`，上限 100，模式与 readingList 一致（try/catch + CustomEvent 广播）。
- 左侧悬浮 dock：有收藏才出现，徽标=数量；面板含中文名、star、语言、标签、发现日期与「日报/原文/移除」操作。
- 卡片按钮「☆ 收藏 / ★ 已收藏」，已收藏为警示色；toggle 后同步 starredMap，面板删除时通过事件刷新列表按钮。

### AI 对话生图模式（2026-11-18）
- 入口不新增开关：`currentModel.capability === 'image'` 即生图模式；模型下拉与当前模型 chip 用「生图」徽标区分，切模型即切模式。
- 输入区：生图 placeholder + 比例分段（1:1/4:3/3:4/16:9/9:16）+「优化提示词」+ 今日额度；生图模式隐藏联网、@ 应用、上传、拖拽、高级参数。
- 占位卡与图片卡必须共用同一比例盒（`aspect-ratio` + 固定宽度上限），生成完成时不产生布局跳动；图片 `contain`，点击复用页面内 el-image-viewer。
- WS 生图不是文本流：`images`/`imageStatus` 是完整快照，**有值才覆盖**，不能像 content 一样累加；worker 必须在 stream/chat/resume 三条路径都透传，resume 快照要合并图片字段。
- 首次消息会从 `tmp-*` 切到真实会话 ID：必须同步迁移 typingMap / streamingMessageMap / lastMessageMap / messageLoadingMap，否则首条生图的停止按钮、占位卡会和真实会话脱钩。
- 生成中刷新依赖 resume：本地 `localStorage` 只记录「提示词哈希 → 比例」，不要存原始提示词；快照无比例时用它还原。
- 失败/停止卡片保留「重试」；重试复用同一消息占位（`reuseMessage`），不要追加重复气泡；「再生成一张」发送 `regenerate:true`，不新增用户气泡。
- 历史图片只存 COS key，URL 由会话详情现签；渲染空 content 的 assistant 要过滤空气泡，但保留有 `generatedImages`/`imageStatus` 的图片消息。
- 下载用 fetch→blob→a[download] 强制文件名，CDN 未开 CORS 时回退 `window.open`；比例标签、图片卡在 390px 必须换行且无横向溢出。

### 生图/聊天视觉升级（2026-11-18）
- 统一视觉令牌：`$ai-gradient: linear-gradient(135deg, var(--el-color-primary), #7c5cff 58%, #22d3ee 120%)` + `color-mix` 派生软背景/边框/阴影；不要用 `--el-color-primary-rgb`（坏值）拼 rgba。
- 生图空状态 Hero + 灵感卡只在「生图模式 + 没有用户消息 + 不在生成」显示；新会话通用欢迎语在这时隐藏，避免和 Hero 重复。
- 模型下拉按 capability 分组（图像生成 / 对话模型），生图模型用短名 + 渐变徽标；用 `v-model:visible` 控制 popover，`selectModel` 里立即收起。
- 生成结果卡不要套 assistant 气泡：`.message-main.has-image-result .message-content` 透明无边框，图片独立圆角卡 + hover 玻璃操作 + 元信息 + 胶囊按钮。
- 暗色覆盖要排除主操作/选中态：`html.dark .image-action-btn:not(.image-action-primary):not(.image-action-ghost)`、`html.dark .ratio-chip:not(.active)`，否则渐变会被通用暗色背景盖掉。
- 圆角输入框/渐变发送按钮等外壳样式加在 `.chat-input .textarea-wrapper` 级别，生图模式的更高优先级规则继续覆盖；不要只作用于生图模式，否则文本会话仍显古板。

### 第三方登录 UI（2026-11-18）
- 登录弹窗先探测 `/api/auth/providers` 再决定是否渲染 GitHub 区（分隔线/按钮/提示一起 v-if），未配置时不留空壳。
- 亮色用 GitHub 品牌深色按钮、暗色反转浅色；**Element Plus 暗色用 `:root.dark .el-button:not(...)` 高特异性写死 color**，组件里单独写 `color` 会被压掉（出现浅底浅字），必须同时覆盖 `--el-button-*` 变量并对 color 用 `!important`。
- 回调落地页 `/auth/callback` 独立全屏：loading → 成功直接回跳；失败展示后端原因 +「返回首页 / 重新登录」，不要自动再弹登录框。
- 绑定入口在个人中心「第三方账号」卡片：先 POST 换授权 URL 再整页跳转；解绑二次确认并提示「解绑前需先设置登录密码」。
- 无密码账号的改密弹窗：隐藏原密码项、标题改「设置登录密码」、加 el-alert 说明；改密请求字段必须是 `new_password` / `old_password`（生成模型用 snake_case，之前传 camelCase 一直是坏的）。
- 生成模型类会丢弃未进 spec 的字段（如 hasPassword）：这类字段走 `apiClient.callApi(..., Object, ...)` 原始 JSON 调用，或重新生成客户端。
- 验收：1250px 宽度无横向滚动；暗色/亮色各截一次登录弹窗与绑定卡片。
