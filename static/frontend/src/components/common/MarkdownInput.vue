<template>
  <!-- 全屏时 Teleport 到 body：el-drawer 常驻 transform（rtl translateX）会把 position:fixed
       的包含块劫持为抽屉盒子，导致全屏浮层坐标错乱甚至飞出视口，必须脱离 transform 祖先 -->
  <!-- teleport to body while fullscreen: el-drawer keeps a transform which hijacks the
       fixed-position containing block and throws the fullscreen layer off-viewport -->
  <Teleport to="body" :disabled="!fullscreen">
    <div ref="rootRef" class="markdown-input" :class="{ 'is-fullscreen': fullscreen }" :style="{ '--mi-height': editorHeight }">
      <Editor
        :value="modelValue"
        :plugins="plugins"
        :locale="zhLocale"
        :placeholder="placeholder"
        :upload-images="uploadImages"
        mode="split"
        @change="(v) => emit('update:modelValue', v)"
      />
      <!-- AI 改写行内 diff 的全局操作条：固定在编辑器右下角，不会被裁剪；
           悬停某个改动块时会在其右侧出现单独的接受/拒绝小窗 -->
      <!-- Global bar docked bottom-right; hovering a hunk shows its own accept/reject popover -->
      <div v-if="rewritePending" class="ai-rewrite-bar">
        <span class="ai-rewrite-bar-label">AI 改写预览<span class="ai-rewrite-bar-legend">红=原文 绿=改写</span></span>
        <button type="button" class="ai-rewrite-btn is-reject" @click="resolveAll(false)">全部拒绝</button>
        <button type="button" class="ai-rewrite-btn is-accept" @click="resolveAll(true)">全部接受</button>
      </div>
      <!-- 全屏时右下角操作提示 -->
      <!-- floating hint while in fullscreen -->
      <Transition name="el-fade-in">
        <span v-if="fullscreen" class="mi-fullscreen-tip">Esc 退出全屏</span>
      </Transition>
    </div>
  </Teleport>
</template>

<script setup>
// Markdown 编辑器（bytemd）：分屏实时预览 + 工具栏 + 内置全屏 + mermaid 实时图表
// Markdown editor (bytemd): split-pane live preview + toolbar + built-in fullscreen + live mermaid
import { ref, computed, watch, nextTick, onMounted, onBeforeUnmount } from 'vue'
import { Editor } from '@bytemd/vue-next'
import gfm from '@bytemd/plugin-gfm'
import breaks from '@bytemd/plugin-breaks'
import 'bytemd/dist/index.css'
import 'github-markdown-css/github-markdown.css'
import '@/styles/blog/themes.scss'
import hljs from 'highlight.js'
import { addCodeLineNumbers } from '@/utils/blogMarkdown'
import { isBuiltInTheme, isJuejinTheme, ensureJuejinThemeStyle, clearJuejinThemeStyles, loadCodeThemeCSS } from '@/utils/blogThemes'

const props = defineProps({
  modelValue: { type: String, default: '' },
  rows: { type: Number, default: 8 },
  placeholder: { type: String, default: '' },
  // 选区改写回调：{ empty: true } 或 { text, replace(nextText) }
  // Selection-rewrite callback: either { empty: true } or { text, replace(nextText) }
  aiRewriteHandler: { type: Function, default: null },
  // 预览区主题：内置主题 key / jj-* 掘金主题 / custom-* 自定义主题
  previewTheme: { type: String, default: '' },
  // 自定义主题 CSS（custom-* 时使用）
  previewCss: { type: String, default: '' },
  // 代码高亮样式（highlight.js style key，空=跟随正文主题）
  previewCodeTheme: { type: String, default: '' },
  // 图片上传：由宿主提供。bytemd 会用它接管工具栏上传、粘贴与拖拽
  // (files: File[]) => Promise<{url, alt?, title?}[]>
  uploadImages: { type: Function, default: null }
})
const emit = defineEmits(['update:modelValue'])

const rootRef = ref(null)

// ==================== mermaid 实时预览（复用前台 mermaid v12，同一动态 chunk） ====================
// live mermaid preview reuses the front page's mermaid v12 (same dynamic chunk)
let mermaidLoading = null
const loadMermaid = () => {
  if (!mermaidLoading) {
    mermaidLoading = import('mermaid').then(({ default: mermaid }) => {
      // 初始化参数与前台 views/about/index.vue loadMermaid 完全一致，保证所见即所得
      // same initialize options as the front page for WYSIWYG consistency
      mermaid.initialize({
        startOnLoad: false,
        securityLevel: 'strict',
        theme: 'base',
        themeVariables: {
          primaryColor: '#eef4ff',
          primaryBorderColor: '#6366f1',
          primaryTextColor: '#1f2937',
          lineColor: '#94a3b8',
          fontSize: '13px'
        }
      })
      return mermaid
    })
  }
  return mermaidLoading
}

// 同源码的渲染结果缓存，输入过程中避免重复解析（FIFO 上限 50 条）
// cache rendered SVG by source to avoid re-parsing while typing
const mermaidCache = new Map()
let mermaidSeq = 0

const mermaidPreview = () => ({
  // ⚠️ 绝不能用 async 函数：bytemd 会把 viewerEffect 的任何非 null 返回值当清理函数、
  // 在下一次预览更新时于 svelte flush 内调用；async 返回 Promise → TypeError →
  // flush 中断 → 页面上所有 bytemd 编辑器的预览/状态栏/工具栏永久冻结。
  // never declare viewerEffect as async: bytemd treats any non-null return value as a
  // cleanup fn and invokes it inside the next svelte flush; a leaked Promise throws a
  // TypeError that kills the flush and freezes every bytemd editor on the page
  viewerEffect: ({ markdownBody }) => {
    // 桥接 github-markdown-css（bytemd 预览容器不带该 class）
    // bridge github-markdown-css onto the preview container
    markdownBody.classList.add('markdown-body')
    const nodes = [...markdownBody.querySelectorAll('pre > code.language-mermaid')]
    if (!nodes.length) return
    // 异步逻辑收进内部函数，Promise 不外泄（返回 undefined = 无清理函数）
    // keep the promise inside — returning undefined means "no cleanup fn"
    renderMermaidCharts(markdownBody, nodes)
  }
})

async function renderMermaidCharts(markdownBody, nodes) {
  try {
    const mermaid = await loadMermaid()
    for (const el of nodes) {
      const pre = el.parentElement
      if (!pre || pre.dataset.mermaidDone === '1') continue
      const source = el.textContent || ''
      if (mermaidCache.has(source)) {
        pre.dataset.mermaidDone = '1'
        const holder = document.createElement('div')
        holder.className = 'mermaid-chart'
        holder.innerHTML = mermaidCache.get(source)
        pre.replaceWith(holder)
        continue
      }
      try {
        const { svg } = await mermaid.render(`admin-mmd-${Date.now()}-${mermaidSeq++}`, source)
        if (mermaidCache.size >= 50) mermaidCache.delete(mermaidCache.keys().next().value)
        mermaidCache.set(source, svg)
        pre.dataset.mermaidDone = '1'
        const holder = document.createElement('div')
        holder.className = 'mermaid-chart'
        holder.innerHTML = svg
        pre.replaceWith(holder)
      } catch (e) {
        // 语法错误：保留源码块展示，不阻塞其他块
        // keep the source block visible on syntax errors
        console.error('[MarkdownInput] mermaid render failed:', e?.message || e, e?.str || '')
      }
    }
  } catch {
    // mermaid 加载失败时预览退化为源码展示
    // degrade to source view if mermaid fails to load
  }
}

// ==================== 选区改写行内 diff（Trae/Cursor 式，行级 + 按块确认） ====================
// Inline rewrite diff at line granularity. Hunks (contiguous changed regions) can be
// accepted/rejected individually via a hover popover; the docked bar resolves all at once.

const rewritePending = ref(false)
// pendingRewrite = { editor, hunks:[{oldMarkers,newMarkers,seps}], popup, onMouseOver, activeHunk, acceptedCount, resolve }
let pendingRewrite = null

// 位置比较（CM5 的 cmpPos 在构造器上，实例不可用）
const posCmp = (a, b) => a.line - b.line || a.ch - b.ch

// 行级 LCS diff：返回 [{t:'eq'|'del'|'add', l:行文本}]；过大时返回 null 走整块回退
function diffLines(a, b) {
  const n = a.length
  const m = b.length
  if (n * m > 1000000) return null
  const dp = Array.from({ length: n + 1 }, () => new Uint16Array(m + 1))
  for (let i = n - 1; i >= 0; i--) {
    for (let j = m - 1; j >= 0; j--) {
      dp[i][j] = a[i] === b[j] ? dp[i + 1][j + 1] + 1 : Math.max(dp[i + 1][j], dp[i][j + 1])
    }
  }
  const ops = []
  let i = 0
  let j = 0
  while (i < n && j < m) {
    if (a[i] === b[j]) {
      ops.push({ t: 'eq', l: a[i] })
      i++
      j++
    } else if (dp[i + 1][j] >= dp[i][j + 1]) {
      ops.push({ t: 'del', l: a[i] })
      i++
    } else {
      ops.push({ t: 'add', l: b[j] })
      j++
    }
  }
  while (i < n) ops.push({ t: 'del', l: a[i++] })
  while (j < m) ops.push({ t: 'add', l: b[j++] })
  return ops
}

// 按索引降序删除区间，避免位置漂移
function deleteRanges(editor, ranges) {
  const sorted = [...ranges].sort((a, b) => editor.indexFromPos(b.from) - editor.indexFromPos(a.from))
  for (const r of sorted) {
    editor.replaceRange('', r.from, r.to, '+aiRewriteResolve')
  }
}

function hideHunkPopup() {
  const p = pendingRewrite
  if (p?.popup) p.popup.style.display = 'none'
}

// 悬浮小窗定位到 hunk 末端右侧
function showHunkPopup(hunk) {
  const p = pendingRewrite
  if (!p) return
  const markers = hunk.newMarkers.length ? hunk.newMarkers : hunk.oldMarkers
  const range = markers[markers.length - 1].find()
  if (!range) return
  const coords = p.editor.charCoords(range.to, 'window')
  const popup = p.popup
  popup.style.display = 'flex'
  const maxLeft = window.innerWidth - popup.offsetWidth - 12
  popup.style.left = Math.max(8, Math.min(coords.right + 8, maxLeft)) + 'px'
  popup.style.top = Math.max(8, coords.top - 2) + 'px'
  popup.__hunk = hunk
}

// 单独处理一个 hunk：接受删红色原文，拒绝删绿色改写
function resolveHunk(hunk, accept) {
  const p = pendingRewrite
  if (!p || !p.hunks.includes(hunk)) return
  const editor = p.editor
  try {
    const targets = accept ? hunk.oldMarkers : hunk.newMarkers
    const ranges = targets.map((m) => m.find()).filter(Boolean)
    deleteRanges(editor, [...ranges, ...hunk.seps])
  } catch (e) {
    console.error('[MarkdownInput] resolve hunk failed', e)
  }
  ;[...hunk.oldMarkers, ...hunk.newMarkers].forEach((m) => {
    try { m.clear() } catch {}
  })
  p.hunks = p.hunks.filter((h) => h !== hunk)
  if (p.activeHunk === hunk) hideHunkPopup()
  if (accept) p.acceptedCount++
  if (!p.hunks.length) finishPending(p.acceptedCount > 0 || accept)
}

// 全局：全部接受 / 全部拒绝
function resolveAll(accept) {
  const p = pendingRewrite
  if (!p) return
  const editor = p.editor
  try {
    const targets = accept
      ? p.hunks.flatMap((h) => h.oldMarkers)
      : p.hunks.flatMap((h) => h.newMarkers)
    const ranges = targets.map((m) => m.find()).filter(Boolean)
    const seps = p.hunks.flatMap((h) => h.seps)
    deleteRanges(editor, [...ranges, ...seps])
  } catch (e) {
    console.error('[MarkdownInput] resolve all failed', e)
  }
  finishPending(accept || p.acceptedCount > 0)
}

// 收尾：清理标记与监听；accept 表示整体视作「已应用」
function finishPending(accept) {
  const p = pendingRewrite
  pendingRewrite = null
  rewritePending.value = false
  if (!p) return
  try {
    p.editor.off('scroll', hideHunkPopup)
    p.editor.getWrapperElement().removeEventListener('mouseover', p.onMouseOver)
    p.popup.remove()
  } catch {}
  p.hunks.flatMap((h) => [...h.oldMarkers, ...h.newMarkers]).forEach((m) => {
    try { m.clear() } catch {}
  })
  p.resolve?.(accept ? 'accepted' : 'rejected')
}

function showInlineDiff(ctx, nextText) {
  const editor = ctx.editor
  // 已有待处理的改写：先按拒绝收尾，避免叠加
  finishPending(false)

  const sel = editor.listSelections()[0]
  const ordered = posCmp(sel.anchor, sel.head) <= 0 ? [sel.anchor, sel.head] : [sel.head, sel.anchor]
  const [from, to] = ordered
  const orig = editor.getRange(from, to)

  // 行级 diff → 连续同类型合并为 run
  const ops = diffLines(orig.split('\n'), String(nextText ?? '').split('\n'))
  const runs = []
  const pushRun = (type, text) => {
    const last = runs[runs.length - 1]
    if (last && last.type === type) last.text += text
    else runs.push({ type, text })
  }
  if (ops) {
    for (const op of ops) pushRun(op.t, op.l + '\n')
  } else {
    // 超长文本回退：整块红 + 整块绿
    pushRun('del', orig.endsWith('\n') ? orig : orig + '\n')
    pushRun('add', String(nextText ?? ''))
  }

  // 组装替换文本并按改动块（hunk）分组：eq 行打断分组；add 行前的合成换行归属当前 hunk
  let combined = ''
  const hunkBuild = []
  let current = null
  for (const run of runs) {
    if (run.type === 'eq') {
      current = null
      combined += run.text
      continue
    }
    if (!current) {
      current = { segs: [], seps: [] }
      hunkBuild.push(current)
    }
    if (run.type === 'add') {
      if (combined.length && !combined.endsWith('\n')) {
        current.seps.push({ start: combined.length, end: combined.length + 1 })
        combined += '\n'
      }
      current.segs.push({ type: 'new', start: combined.length, end: combined.length + run.text.length })
    } else {
      current.segs.push({ type: 'old', start: combined.length, end: combined.length + run.text.length })
    }
    combined += run.text
  }

  editor.replaceRange(combined, from, to, '+aiRewrite')
  const base = editor.indexFromPos(from)
  const toPos = (off) => editor.posFromIndex(base + off)

  const hunks = hunkBuild.map((h) => ({
    oldMarkers: h.segs
      .filter((s) => s.type === 'old')
      .map((s) => editor.markText(toPos(s.start), toPos(s.end), { className: 'blog-rewrite-old' })),
    newMarkers: h.segs
      .filter((s) => s.type === 'new')
      .map((s) => editor.markText(toPos(s.start), toPos(s.end), { className: 'blog-rewrite-new' })),
    seps: h.seps.map((s) => ({ from: toPos(s.start), to: toPos(s.end) }))
  }))

  // 悬浮小窗（单例，hover 时复用）
  const popup = document.createElement('div')
  popup.className = 'ai-rewrite-pop'
  popup.innerHTML =
    '<span class="ai-rewrite-pop-label">此处改写</span>' +
    '<button type="button" class="is-reject">拒绝</button>' +
    '<button type="button" class="is-accept">接受</button>'
  popup.querySelector('.is-accept').addEventListener('click', () => resolveHunk(popup.__hunk, true))
  popup.querySelector('.is-reject').addEventListener('click', () => resolveHunk(popup.__hunk, false))
  document.body.appendChild(popup)

  // hover 命中任一标记区间 → 弹出该 hunk 的小窗
  const onMouseOver = (e) => {
    const t = e.target
    if (!(t instanceof Element) || !t.closest('.blog-rewrite-new, .blog-rewrite-old')) return
    const pos = editor.coordsChar({ left: e.clientX, top: e.clientY }, 'window')
    const hunk = hunks.find((h) =>
      [...h.oldMarkers, ...h.newMarkers].some((m) => {
        const r = m.find()
        return r && posCmp(pos, r.from) >= 0 && posCmp(pos, r.to) <= 0
      })
    )
    if (hunk) showHunkPopup(hunk)
    else hideHunkPopup()
  }
  editor.getWrapperElement().addEventListener('mouseover', onMouseOver)
  editor.on('scroll', hideHunkPopup)

  const firstSeg = hunkBuild[0]?.segs[0]
  if (firstSeg) editor.scrollIntoView({ from: toPos(firstSeg.start), to: toPos(firstSeg.end) })
  else editor.scrollIntoView({ from, to })

  return new Promise((resolve) => {
    pendingRewrite = { editor, hunks, popup, onMouseOver, activeHunk: null, acceptedCount: 0, resolve }
    rewritePending.value = true
  })
}

onBeforeUnmount(() => finishPending(false))

// 选区改写动作：宿主页面收到 { text, apply(nextText) }；
// apply 返回 Promise<'accepted'|'rejected'>，结果以行内 diff 呈现
const aiRewritePlugin = () => ({
  actions: [
    {
      title: 'AI 改写',
      // 工具栏图标：直接显示「AI」字样，避免纯图标不易发现
      icon: '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="16" height="16"><text x="12" y="16.5" text-anchor="middle" font-size="10" font-family="-apple-system,BlinkMacSystemFont,Arial,sans-serif" font-weight="700" fill="currentColor">AI</text></svg>',
      // 注意：bytemd 的 action 是 { title, icon, handler }，click 必须放在 handler 内
      handler: {
        type: 'action',
        click: (ctx) => {
          if (!props.aiRewriteHandler) return
          const text = ctx.editor.getSelection()
          if (!text || !text.trim()) {
            props.aiRewriteHandler({ empty: true })
            return
          }
          props.aiRewriteHandler({
            text,
            apply: (nextText) => showInlineDiff(ctx, String(nextText ?? ''))
          })
        }
      }
    }
  ]
})

// ==================== 预览区主题（与前台文章页同一套主题） ====================
function applyCustomPreviewCss() {
  const key = props.previewTheme || ''
  let styleEl = document.getElementById('blog-preview-custom-theme')
  if (!key.startsWith('custom-') || !props.previewCss) {
    if (styleEl) styleEl.remove()
    return
  }
  if (!styleEl) {
    styleEl = document.createElement('style')
    styleEl.id = 'blog-preview-custom-theme'
    document.head.appendChild(styleEl)
  }
  styleEl.textContent = `@scope (.blog-article[data-theme="${key}"]) { ${props.previewCss} }`
}

let codeThemeSeq = 0
let lastCodeTheme = ''
let lastCodeScope = ''

// 代码高亮样式按作用域注入，异步加载；切换时移除旧样式
async function applyCodeTheme(scope) {
  const key = props.previewCodeTheme || ''
  const id = `blog-code-theme:${scope}`
  if (!key) {
    document.getElementById(id)?.remove()
    lastCodeTheme = ''
    lastCodeScope = ''
    return
  }
  // 相同主题与作用域且样式已存在时跳过，避免每次预览刷新都重建
  if (key === lastCodeTheme && scope === lastCodeScope && document.getElementById(id)) return
  lastCodeTheme = key
  lastCodeScope = scope
  const seq = ++codeThemeSeq
  document.getElementById(id)?.remove()
  const css = await loadCodeThemeCSS(key)
  if (seq !== codeThemeSeq || lastCodeTheme !== key || lastCodeScope !== scope) return
  if (!css) return
  const styleEl = document.createElement('style')
  styleEl.id = id
  styleEl.textContent = `${scope} {\n${css}\n}`
  document.head.appendChild(styleEl)
}

function applyPreviewThemeTo(el) {
  if (!el) return
  const key = props.previewTheme || ''
  el.dataset.theme = key
  el.classList.remove('blog-article', 'md-body')
  el.classList.remove(...Array.from(el.classList).filter((c) => c.startsWith('blog-theme-')))

  if (isBuiltInTheme(key)) {
    el.classList.add('blog-article', 'md-body', `blog-theme-${key}`)
  } else if (key.startsWith('custom-')) {
    el.classList.add('blog-article', 'md-body')
  } else if (isJuejinTheme(key)) {
    ensureJuejinThemeStyle(key)
  } else {
    clearJuejinThemeStyles()
  }
  applyCustomPreviewCss()
  applyCodeTheme(`[data-theme="${key}"]`)
}

function applyPreviewThemeAll() {
  document.querySelectorAll('.bytemd-preview .markdown-body').forEach(applyPreviewThemeTo)
}

const previewThemePlugin = () => ({
  viewerEffect: ({ markdownBody }) => {
    // bytemd 每次重新渲染都会给出新的预览根节点，始终同步主题
    applyPreviewThemeTo(markdownBody)
  }
})

// bytemd 自身不做语法高亮；这里用 highlight.js 给预览代码块补上 hljs 类与 token，
// 代码高亮主题（.hljs / .hljs-* 作用域样式）才能在预览里生效。
const previewHighlightPlugin = () => ({
  viewerEffect: ({ markdownBody }) => {
    markdownBody.querySelectorAll('pre code').forEach((el) => {
      if (el.classList.contains('hljs')) return
      try {
        hljs.highlightElement(el)
        addCodeLineNumbers(el)
      } catch (e) {
        // 未知语言等场景忽略，保留纯文本
      }
    })
  }
})

// 给预览代码块补语言标签，与前台文章页的 .blog-code-lang 保持一致
// 代码块标题栏：左侧折叠三角 + 右侧语言标签（与文章页渲染器结构一致）
const previewCodeHeaderPlugin = () => ({
  viewerEffect: ({ markdownBody }) => {
    markdownBody.querySelectorAll('pre').forEach((pre) => {
      const code = pre.querySelector('code')
      if (!code) return
      if (!pre.querySelector('.blog-code-header')) {
        const langClass = [...code.classList].find((c) => c.startsWith('language-'))
        const lang = langClass ? langClass.replace('language-', '') : ''
        if (lang === 'mermaid') return
        const header = document.createElement('span')
        header.className = 'blog-code-header'
        header.innerHTML =
          '<span class="blog-code-toggle" role="button" tabindex="0" aria-label="折叠代码"></span>' +
          (lang ? `<span class="blog-code-lang">${lang}</span>` : '')
        pre.insertBefore(header, code)
      }
      const toggle = pre.querySelector('.blog-code-toggle')
      if (toggle && toggle.dataset.bound !== '1') {
        toggle.dataset.bound = '1'
        const toggleFn = (e) => {
          e?.stopPropagation?.()
          pre.classList.toggle('is-collapsed')
        }
        toggle.addEventListener('click', toggleFn)
        toggle.addEventListener('keydown', (e) => {
          if (e.key === 'Enter' || e.key === ' ') {
            e.preventDefault()
            toggleFn(e)
          }
        })
      }
    })
  }
})

const plugins = [
  gfm({ locale: { strike: '删除线', strikeText: '删除文本', task: '任务列表', taskText: '任务' } }),
  breaks(),
  mermaidPreview(),
  previewThemePlugin(),
  previewHighlightPlugin(),
  previewCodeHeaderPlugin(),
  ...(props.aiRewriteHandler ? [aiRewritePlugin()] : [])
]

watch(
  () => [props.previewTheme, props.previewCss, props.previewCodeTheme],
  () => nextTick(applyPreviewThemeAll)
)

onMounted(() => {
  nextTick(applyPreviewThemeAll)
})

// ==================== 全屏（以 bytemd 内置按钮为唯一真值源） ====================
// bytemd 1.22 的全屏按钮只切自身 .bytemd-fullscreen class、不对外发事件（vue-next 包装层也只转发 change），
// 因此这里用 MutationObserver 跟随 class 显示 Esc 提示；Esc 退出 = 反向点击工具栏上的「退出全屏」图标。
// bytemd's fullscreen button only toggles its own .bytemd-fullscreen class and emits no event,
// so we mirror the class via MutationObserver for the Esc hint; Esc exits by clicking that icon back.
const fullscreen = ref(false)
let classObserver = null
let editorRootEl = null

// 全屏时编辑器被 Teleport 出 el-drawer，EP focus-trap 在 document 层监听 focusin/focusout，
// 会把「焦点逃出抽屉」当成逃逸立刻抢回抽屉内（focusin 同步抢回 + focusout setTimeout(0) 抢回），
// 导致进入全屏后无法打字。window capture 阶段早于 document 层监听，这里把源自/落入编辑器
// 子树的焦点事件对 trap「隐身」（聚焦本身发生在事件派发前，屏蔽事件不影响聚焦结果）。
// while fullscreen the editor teleports out of the el-drawer; EP's focus-trap listens at
// document level and treats the escaped focus as an escape, yanking it back (sync on
// focusin + setTimeout(0) on focusout), which blocks typing. Window capture runs before
// document-level listeners, so we hide focus events touching our subtree from the trap —
// focusing already happened before dispatch, so hiding the event keeps focus where it is.
const blindFocusTrap = (e) => {
  if (!fullscreen.value || !rootRef.value) return
  const related = e.relatedTarget
  if (rootRef.value.contains(e.target) || (related && rootRef.value.contains(related))) {
    e.stopPropagation()
  }
}

// 退出全屏态的 OffScreen 图标 svg 路径特征（bytemd 1.22 内置图标，用于精确定位按钮）
// distinctive path of the OffScreen icon (built-in icon in bytemd 1.22)
const OFFSCREEN_PATH = 'M33 6v9h9M15 6v9H6M15 42v-9H6M33 42v-9h8.9'

// 在 capture 阶段拦截：焦点在 CodeMirror 内时 CM5 会对 Esc stopPropagation，冒泡阶段收不到；
// 同时阻断继续传播，避免 Esc 连带触发 el-drawer 关闭
// capture-phase: CM5 stops propagation for consumed keys; also keeps el-drawer from closing
const onKeydown = (e) => {
  if (e.key !== 'Escape' || !fullscreen.value || !editorRootEl) return
  e.stopImmediatePropagation()
  const btn = [...editorRootEl.querySelectorAll('.bytemd-tippy.bytemd-tippy-right')].find((i) =>
    i.innerHTML.includes(OFFSCREEN_PATH)
  )
  btn?.click()
}

onMounted(() => {
  window.addEventListener('keydown', onKeydown, true)
  window.addEventListener('focusin', blindFocusTrap, true)
  window.addEventListener('focusout', blindFocusTrap, true)
  editorRootEl = rootRef.value?.querySelector('.bytemd') || null
  if (editorRootEl) {
    classObserver = new MutationObserver(() => {
      fullscreen.value = editorRootEl.classList.contains('bytemd-fullscreen')
    })
    classObserver.observe(editorRootEl, { attributes: true, attributeFilter: ['class'] })
  }
  // CM5 在挂载时测量几何；编辑器若在隐藏容器中初始化（如 el-drawer 开启动画早期），
  // 测量结果全为 0，首屏左栏空白、点击后才重算渲染。等布局稳定后强制 refresh。
  // CM5 measures geometry on mount; initialized inside a hidden container (early
  // el-drawer opening phase) the measurements are 0 and the edit pane stays blank
  // until a click forces recalculation. Refresh once the layout has settled.
  nextTick(() => {
    requestAnimationFrame(() => {
      requestAnimationFrame(() => {
        rootRef.value?.querySelectorAll('.CodeMirror').forEach((el) => el.CodeMirror?.refresh())
      })
    })
  })
})
onBeforeUnmount(() => {
  window.removeEventListener('keydown', onKeydown, true)
  window.removeEventListener('focusin', blindFocusTrap, true)
  window.removeEventListener('focusout', blindFocusTrap, true)
  classObserver?.disconnect()
})

// Teleport 进出 body 会搬移 DOM：CM5 的几何缓存随之失效需 refresh()；
// 进入全屏时 DOM 搬移会把焦点丢到 body，主动还给编辑器以便继续输入
// teleport moves the DOM: CM5 caches geometry so refresh() is required;
// the move also blurs the editor — hand focus back so typing can continue
watch(fullscreen, async (on) => {
  await nextTick()
  rootRef.value?.querySelectorAll('.CodeMirror').forEach((el) => {
    const cm = el.CodeMirror
    if (!cm) return
    cm.refresh()
    if (on) cm.focus()
  })
})

// ==================== 中文 locale ====================
// 注意：bytemd 的 locale 是整体替换不合并，缺键会导致对应按钮 title 为空，必须给全 49 键
// bytemd replaces the locale wholesale (no merge) — all keys must be provided
const zhLocale = {
  bold: '粗体',
  boldText: '粗体文本',
  cheatsheet: 'Markdown 速查',
  closeHelp: '关闭帮助',
  closeToc: '关闭目录',
  code: '代码',
  codeBlock: '代码块',
  codeLang: '语言',
  codeText: '代码',
  exitFullscreen: '退出全屏',
  exitPreviewOnly: '退出仅预览',
  exitWriteOnly: '退出仅编辑',
  fullscreen: '全屏',
  h1: '一级标题',
  h2: '二级标题',
  h3: '三级标题',
  h4: '四级标题',
  h5: '五级标题',
  h6: '六级标题',
  headingText: '标题',
  help: '帮助',
  hr: '分隔线',
  image: '图片',
  imageAlt: '替代文本',
  imageTitle: '标题',
  italic: '斜体',
  italicText: '斜体文本',
  limited: '已达最大字符数限制',
  lines: '行数',
  link: '链接',
  linkText: '链接文本',
  ol: '有序列表',
  olItem: '列表项',
  preview: '预览',
  previewOnly: '仅预览',
  quote: '引用',
  quotedText: '引用文本',
  shortcuts: '快捷键',
  source: '源码',
  sync: '同步滚动',
  toc: '目录',
  top: '回到顶部',
  ul: '无序列表',
  ulItem: '列表项',
  words: '字数',
  write: '编辑',
  writeOnly: '仅编辑'
}

// rows 换算编辑器高度（工具栏 + 代码行）；全屏时由样式接管为 100%
// map rows to editor height; fullscreen overrides it to 100%
const editorHeight = computed(() => `${Math.max(240, props.rows * 28 + 52)}px`)
</script>

<style lang="scss" scoped>
.markdown-input {
  position: relative;
  width: 100%;

  :deep(.bytemd) {
    height: var(--mi-height);
    border-radius: 8px;
    font-family: inherit;

    // bytemd 内部用 .bytemd-body{height:calc(100% - 58px)} 的魔数分配高度，但 toolbar(41px)+status(25px)
    // 实际占 66px，状态栏会被挤出容器（点击「同步滚动/回到顶部」失效）。改 flex 布局摆脱魔数。
    // bytemd hardcodes calc(100% - 58px) for the body while toolbar+status actually take 66px,
    // which pushes the status bar out of the container — flex layout removes the magic number.
    display: flex;
    flex-direction: column;

    .bytemd-toolbar {
      flex-shrink: 0;
    }

    .bytemd-body {
      flex: 1;
      height: auto !important;
      min-height: 0;
    }

    .bytemd-status {
      flex-shrink: 0;
    }

    // ---- 全屏：bytemd 内置按钮切 .bytemd-fullscreen（默认 inset:0 直角贴边），改为圆角浮层盖过 el-drawer ----
    // fullscreen: restyle the built-in state class into a rounded floating layer above el-drawer
    &.bytemd-fullscreen {
      inset: 16px;
      z-index: 3000;
      height: auto !important;
      border-radius: 12px;
      box-shadow: var(--el-box-shadow-dark);
      background: var(--el-bg-color);
      overflow: hidden;
    }

    // ---- 暗色适配：bytemd 1.22 样式为硬编码浅色，跟随主题变量覆盖主要面板 ----
    // dark theme: override bytemd's hardcoded light colors with theme tokens
    border-color: var(--el-border-color-light);
    background: var(--el-bg-color);
    color: var(--el-text-color-regular);

    .bytemd-toolbar {
      background: var(--el-bg-color);
      border-bottom-color: var(--el-border-color-lighter);

      .bytemd-toolbar-icon {
        color: var(--el-text-color-regular);

        &:hover {
          background: var(--el-fill-color);
        }

        &.bytemd-tips-right {
          border-left-color: var(--el-border-color-lighter);
        }
      }
    }

    .bytemd-status {
      background: var(--el-bg-color);
      border-top-color: var(--el-border-color-lighter);
      color: var(--el-text-color-secondary);
    }

    .bytemd-split {
      border-left-color: var(--el-border-color-lighter);
    }

    .bytemd-sidebar {
      background: var(--el-bg-color);
      border-color: var(--el-border-color-light);

      li.active {
        background: var(--el-fill-color);
      }
    }

    .bytemd-dropdown {
      background: var(--el-bg-color);
      border-color: var(--el-border-color-light);
      box-shadow: var(--el-box-shadow-light);

      .bytemd-dropdown-item:hover {
        background: var(--el-fill-color);
      }
    }

    // CodeMirror 5 编辑区跟随主题（selection/cursor 高亮保持默认）
    // CodeMirror 5 pane follows the theme tokens
    .CodeMirror {
      background: var(--el-bg-color);
      color: var(--el-text-color-regular);

      .CodeMirror-gutters {
        background: var(--el-fill-color-light);
        border-right-color: var(--el-border-color-lighter);
      }

      .CodeMirror-cursor {
        border-left-color: var(--el-color-primary);
      }

      .CodeMirror-placeholder {
        color: var(--el-text-color-placeholder);
      }
    }

    // 预览区
    .bytemd-preview {
      background: var(--el-bg-color);
      padding: 12px 20px;
      font-size: 13px;

      // github-markdown-css 用 prefers-color-scheme 媒体查询切换深浅色变量：
      // 系统深色时预览区会强制黑底，与后台主题脱节。这里把它的色彩变量改绑到 el 主题变量，
      // 让预览跟随后台明暗主题（选择器带 :deep 前缀，优先级高于媒体查询内的 .markdown-body）
      // github-markdown-css flips to dark via prefers-color-scheme which desyncs from the
      // admin theme; rebind its tokens to Element Plus variables so the preview follows the theme
      .markdown-body {
        --fgColor-default: var(--el-text-color-primary);
        --fgColor-muted: var(--el-text-color-secondary);
        --fgColor-accent: var(--el-color-primary);
        --bgColor-default: transparent;
        // 外层 pre 不再用灰色底，交给主题的 pre/code 背景与边框
        --bgColor-muted: transparent;
        --bgColor-inset: var(--el-fill-color);
        --bgColor-neutral-muted: var(--el-fill-color);
        --bgColor-attention-muted: var(--el-color-warning-light-9);
        --borderColor-default: var(--el-border-color);
        --borderColor-muted: var(--el-border-color-lighter);
        --borderColor-accent-emphasis: var(--el-color-primary);
        // 不覆盖 background/color：主题（如掘金青葱的网格背景）需要自己控制；
        // 仅在未选择主题时回退到后台文本色。
        // Do not override background/color here — themes own them (e.g. the grid
        // background from Juejin themes); only fall back when no theme is selected.
        &[data-theme=''] {
          color: var(--el-text-color-primary);
        }
      }
    }

    // mermaid 图表容器（与前台 .mermaid-chart 一致的留白）
    .mermaid-chart {
      padding: 8px 0;
      overflow-x: auto;

      svg {
        max-width: 100%;
        height: auto;
      }
    }
  }
}

.mi-fullscreen-tip {
  position: absolute;
  right: 14px;
  bottom: 10px;
  z-index: 10;
  padding: 3px 12px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
  background: var(--el-fill-color);
  border-radius: 999px;
  pointer-events: none;
}

// 全屏时编辑器本体已 fixed 悬浮，提示跟随视口右下角
// while fullscreen the editor is fixed — anchor the hint to the viewport corner
.markdown-input.is-fullscreen .mi-fullscreen-tip {
  position: fixed;
  right: 30px;
  bottom: 26px;
  z-index: 3001;
  background: var(--el-bg-color);
  box-shadow: var(--el-box-shadow-light);
}

// AI 改写接受/拒绝悬浮条：固定在编辑器容器右下角（不受 CodeMirror 滚动裁剪）
.ai-rewrite-bar {
  position: absolute;
  right: 18px;
  bottom: 44px;
  z-index: 30;
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 14px;
  background: var(--el-bg-color);
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 12px;
  box-shadow: var(--el-box-shadow-light);
}

.ai-rewrite-bar-label {
  font-size: 12px;
  color: var(--el-text-color-secondary);
  white-space: nowrap;
}

.ai-rewrite-bar-legend {
  margin-left: 8px;
  padding: 1px 8px;
  border-radius: 999px;
  font-size: 11px;
  color: var(--el-text-color-placeholder);
  background: var(--el-fill-color);
}

.ai-rewrite-btn {
  padding: 3px 14px;
  font-size: 12px;
  line-height: 1.6;
  color: #fff;
  border: none;
  border-radius: 999px;
  cursor: pointer;
  white-space: nowrap;

  &.is-accept {
    background: #16a34a;

    &:hover {
      background: #15803d;
    }
  }

  &.is-reject {
    background: #ef4444;

    &:hover {
      background: #dc2626;
    }
  }
}

// 全屏时悬浮条也跟随视口
.markdown-input.is-fullscreen .ai-rewrite-bar {
  position: fixed;
  right: 30px;
  bottom: 64px;
  z-index: 3001;
}
</style>

<!-- 行内 diff 标记：注入的 span 没有 scoped 属性，必须用非 scoped 样式 -->
<!-- Inline diff markers are injected without scoped attrs; keep these styles unscoped -->
<style>
.markdown-input {
  position: relative;
}

.blog-rewrite-old {
  background: rgba(239, 68, 68, 0.16);
}

.blog-rewrite-new {
  background: rgba(34, 197, 94, 0.18);
}

/* 预览代码块标题栏 */
.bytemd-preview pre {
  position: relative;
}

/* 悬停某个改动块时出现的单独接受/拒绝小窗（JS 创建，无 scoped 属性） */
.ai-rewrite-pop {
  position: fixed;
  z-index: 60;
  display: none;
  align-items: center;
  gap: 8px;
  padding: 6px 10px;
  background: var(--el-bg-color);
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 10px;
  box-shadow: var(--el-box-shadow-light);
}

.ai-rewrite-pop-label {
  font-size: 11px;
  color: var(--el-text-color-placeholder);
  white-space: nowrap;
}

.ai-rewrite-pop button {
  padding: 2px 12px;
  font-size: 12px;
  line-height: 1.6;
  color: #fff;
  border: none;
  border-radius: 999px;
  cursor: pointer;
  white-space: nowrap;
}

.ai-rewrite-pop button.is-accept {
  background: #16a34a;
}

.ai-rewrite-pop button.is-accept:hover {
  background: #15803d;
}

.ai-rewrite-pop button.is-reject {
  background: #ef4444;
}

.ai-rewrite-pop button.is-reject:hover {
  background: #dc2626;
}
</style>
