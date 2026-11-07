<template>
  <!-- 全屏时 Teleport 到 body：el-drawer 常驻 transform（rtl translateX）会把 position:fixed
       的包含块劫持为抽屉盒子，导致全屏浮层坐标错乱甚至飞出视口，必须脱离 transform 祖先 -->
  <!-- teleport to body while fullscreen: el-drawer keeps a transform which hijacks the
       fixed-position containing block and throws the fullscreen layer off-viewport -->
  <Teleport to="body" :disabled="!fullscreen">
    <div
      ref="rootRef"
      class="markdown-input"
      :class="{ 'is-fullscreen': fullscreen, 'is-rewriting': rewritePending }"
      :style="{ '--mi-height': editorHeight }"
    >
      <Editor
        :value="modelValue"
        :plugins="plugins"
        :locale="zhLocale"
        :placeholder="placeholder"
        :upload-images="uploadImages"
        :mode="editorMode"
        @change="(v) => emit('update:modelValue', v)"
      />
      <!-- AI 改写行内 diff 的全局操作条：固定在编辑器右下角，不会被裁剪；
           悬停某个改动块时会在其右侧出现单独的接受/拒绝小窗 -->
      <!-- Global bar docked bottom-right; hovering a hunk shows its own accept/reject popover -->
      <div v-if="rewritePending" class="ai-rewrite-bar">
        <div class="ai-rewrite-bar-main">
          <span class="ai-rewrite-bar-label">
            AI 改写预览
            <span class="ai-rewrite-bar-count">
              剩余 {{ rewriteSummary.remaining }} 处 · 第 {{ rewriteSummary.index }} / {{ rewriteSummary.total }}
            </span>
          </span>
          <span class="ai-rewrite-nav">
            <button type="button" class="ai-rewrite-nav-btn" :disabled="!rewriteNav.prev" title="上一处（Alt+↑）" @click="goPrev">↑ 上一处</button>
            <button type="button" class="ai-rewrite-nav-btn" :disabled="!rewriteNav.next" title="下一处（Alt+↓）" @click="goNext">↓ 下一处</button>
          </span>
          <span class="ai-rewrite-actions">
            <button type="button" class="ai-rewrite-btn is-reject" @click="resolveAll(false)">拒绝全部</button>
            <button type="button" class="ai-rewrite-btn is-accept" @click="resolveAll(true)">接受全部</button>
          </span>
        </div>
        <div class="ai-rewrite-bar-hint">
          <kbd>Alt</kbd>+<kbd>Y</kbd> 接受 · <kbd>Alt</kbd>+<kbd>N</kbd> 拒绝 · <kbd>Alt</kbd>+<kbd>↑</kbd>/<kbd>↓</kbd> 定位 · 红=原文 绿=改写 · 深色=改动词 · 预览已收起
        </div>
      </div>
      <!-- 一级撤销：至少接受过一处后保留 8 秒或到下一次手动编辑 -->
      <!-- one-step undo after at least one accepted hunk, valid 8s or until manual edit -->
      <div v-if="undoVisible && undoSummary && !rewritePending" class="ai-rewrite-bar ai-rewrite-undo">
        <div class="ai-rewrite-bar-main">
          <span class="ai-rewrite-bar-label">
            AI 改写已应用
            <span class="ai-rewrite-bar-count">接受 {{ undoSummary.accepted }} 处 · 拒绝 {{ undoSummary.rejected }} 处</span>
          </span>
          <button type="button" class="ai-rewrite-undo-btn" @click="performUndo">撤销本次改写</button>
        </div>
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
import { diffArrays } from 'diff'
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
const emit = defineEmits(['update:modelValue', 'rewrite-pending'])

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
// accepted/rejected individually by keyboard (Alt+Y/N, Alt+Up/Down) or via a popover;
// the docked bar shows progress and resolves all remaining hunks at once.

const rewritePending = ref(false)
// pendingRewrite = {
//   editor, hunks:[{ status, ops, hasPreceding, hasFollowing, oldMarkers, newMarkers }],
//   popup, onMouseOver, activeHunk, activeLineClasses, acceptedCount, rejectedCount,
//   regionLength, baseIndex, startBookmark, orig, resolve
// }
let pendingRewrite = null
const rewriteSummary = ref({ remaining: 0, index: 0, total: 0 })
const rewriteNav = ref({ prev: false, next: false })
const undoVisible = ref(false)
const undoSummary = ref(null)
let undoState = null

// 审阅期间强制单栏源码视图（隐藏预览、编辑区全宽），收尾恢复进入前的布局
// during review force editor-only layout; restore the pre-review layout afterwards
const editorMode = ref('split')
// bytemd 预览有 300ms debounce；立即切回分栏会短暂渲染旧的合并文本。
// 等预览值落定后再恢复分栏，避免“两版正文”闪一下。
// bytemd debounces preview updates (~300ms); switching back to split immediately would
// briefly render the stale combined text, so wait for the preview value to settle.
const PREVIEW_SETTLE_MS = 400
let restoreModeTimer = null

const UNDO_TIMEOUT = 8000
// 改写自身产生的编辑不使一级撤销失效
// edits produced by the rewrite pipeline must not invalidate the one-step undo
const REWRITE_ORIGINS = new Set(['+aiRewrite', '+aiRewriteResolve', '+aiRewriteUndo'])
const ACTIVE_LINE_CLASS = 'blog-rewrite-active-line'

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

// ==================== 词级内联 diff（Intl.Segmenter 词元 + jsdiff diffArrays） ====================
// Word-level inline diff for one hunk's contiguous old/new blocks. Anything beyond budget,
// inside fenced code, or too dissimilar degrades to the existing line-level presentation.

const INLINE_MAX_BLOCK = 4000
const INLINE_MAX_EDIT = 4000
const INLINE_MIN_COMMON_RATIO = 0.2

// 模块级单例：Intl.Segmenter 构造有开销，且切分规则全局一致
// module-level singleton: Segmenter construction is costly and must stay consistent
let wordSegmenter = null
try {
  if (typeof Intl !== 'undefined' && typeof Intl.Segmenter === 'function') {
    wordSegmenter = new Intl.Segmenter('zh', { granularity: 'word' })
  }
} catch {
  wordSegmenter = null
}

// segment 原样成为 token，拼接必须严格等于原文；缺失时按 Unicode 码点兜底
// every segment becomes a token verbatim; join must equal the source exactly.
// fall back to Unicode code points when Intl.Segmenter is unavailable.
function tokenizeInline(text) {
  if (!text) return []
  if (wordSegmenter) {
    const tokens = []
    let joined = ''
    for (const part of wordSegmenter.segment(text)) {
      tokens.push(part.segment)
      joined += part.segment
    }
    if (joined === text) return tokens
  }
  return Array.from(text)
}

// fenced code block 扫描（``` / ~~~，最多 3 个前导空格）
// fenced code block scanner (``` / ~~~, up to 3 leading spaces)
const FENCE_RE = /^ {0,3}(`{3,}|~{3,})(.*)$/

function fenceInfo(line) {
  const m = FENCE_RE.exec(line)
  return m ? { char: m[1][0], len: m[1].length, rest: m[2] } : null
}

function nextFenceState(state, line) {
  const info = fenceInfo(line)
  if (!state) return info ? { char: info.char, len: info.len } : null
  // 闭合围栏：同字符、长度不少于开启围栏、其后只有空白
  // closing fence: same char, at least as long, nothing but whitespace after it
  if (info && info.char === state.char && info.len >= state.len && !info.rest.trim()) return null
  return state
}

// 返回每一行是否属于 fenced code block（含围栏行本身）
// per-line flags; fence lines themselves count as code
function computeFenceLines(lines, initialState = null) {
  let state = initialState
  const flags = []
  for (const line of lines) {
    const info = fenceInfo(line)
    if (state) {
      flags.push(true)
      if (info && info.char === state.char && info.len >= state.len && !info.rest.trim()) state = null
    } else if (info) {
      flags.push(true)
      state = { char: info.char, len: info.len }
    } else {
      flags.push(false)
    }
  }
  return flags
}

// 选区起点行之前的 fence 状态；非 null 表示起点已在代码块内（无法可靠判定）
// fence state before the selection's first line; non-null means the selection starts
// inside a fence, where fence detection for the selection is unreliable
function fenceStateBeforeLine(lines, lineIndex) {
  let state = null
  for (let i = 0; i < lineIndex; i++) state = nextFenceState(state, lines[i])
  return state
}

// change 段两端可能是空白：只高亮真正的词元部分
// change segments may carry leading/trailing whitespace — highlight only the token part
function trimWhitespaceRange(text) {
  let start = 0
  let end = text.length
  while (start < end && /\s/.test(text[start])) start++
  while (end > start && /\s/.test(text[end - 1])) end--
  return start < end ? [start, end] : null
}

// 为单个 hunk 计算行内高亮区间（绝对偏移基于合并文本）。返回 null 表示退化行级。
// compute inline ranges for one hunk (offsets relative to the combined text).
// null means "keep line-level only".
function computeInlineRanges(hunk, ctx) {
  const delOps = hunk.ops.filter((op) => op.t === 'del')
  const addOps = hunk.ops.filter((op) => op.t === 'add')
  // 纯新增 / 纯删除 hunk 没有“改动词”
  // pure add / pure delete hunks have no changed word
  if (!delOps.length || !addOps.length) return null

  // 只有连续区段才能安全截取（正常情况下同一 hunk 内 del/add 各自连续）
  // only contiguous runs can be sliced safely; bail out otherwise
  for (let i = 1; i < delOps.length; i++) {
    if (delOps[i - 1].end + 1 !== delOps[i].start) return null
  }
  for (let i = 1; i < addOps.length; i++) {
    if (addOps[i - 1].end + 1 !== addOps[i].start) return null
  }

  const oldStart = delOps[0].start
  const oldEnd = delOps[delOps.length - 1].end
  const newStart = addOps[0].start
  const newEnd = addOps[addOps.length - 1].end
  const oldBlock = ctx.combined.slice(oldStart, oldEnd)
  const newBlock = ctx.combined.slice(newStart, newEnd)
  if (!oldBlock || !newBlock) return null

  // 预算：两侧合计超过 4000 code unit 直接走行级
  // budget: combined blocks over 4000 UTF-16 code units fall back to line-level
  if (oldBlock.length + newBlock.length > INLINE_MAX_BLOCK) return null

  // 代码块内只做行级；选区起点已在 fence 内时按“无法判定”放行
  // fenced code is line-level only; if the selection starts inside a fence, allow inline
  if (!ctx.startInsideFence && ctx.origFenceLines) {
    const delLines = delOps.map((op) => op.origLine)
    const allKnown = delLines.length === delOps.length && delLines.every((n) => typeof n === 'number')
    if (allKnown && delLines.every((n) => ctx.origFenceLines[n])) return null
  }

  const oldTokens = tokenizeInline(oldBlock)
  const newTokens = tokenizeInline(newBlock)
  if (!oldTokens.length || !newTokens.length) return null

  let changes
  try {
    // 病态输入返回 undefined；绝不能让它打断整次改写
    // pathological inputs return undefined — never let that break the rewrite flow
    changes = diffArrays(oldTokens, newTokens, { maxEditLength: INLINE_MAX_EDIT })
  } catch {
    return null
  }
  if (!changes) return null

  // 两侧公共字符占比过低（几乎重写）时，内联高亮只会更吵
  // if the two sides share too few characters the inline pass is just noise
  let common = 0
  for (const change of changes) {
    if (!change.added && !change.removed) common += change.value.join('').length
  }
  if (common / Math.max(oldBlock.length, newBlock.length) < INLINE_MIN_COMMON_RATIO) return null

  const ranges = { old: [], new: [] }
  let oldCursor = 0
  let newCursor = 0
  for (const change of changes) {
    const text = change.value.join('')
    if (change.added) {
      const range = trimWhitespaceRange(text)
      if (range) ranges.new.push({ from: newStart + newCursor + range[0], to: newStart + newCursor + range[1] })
      newCursor += text.length
    } else if (change.removed) {
      const range = trimWhitespaceRange(text)
      if (range) ranges.old.push({ from: oldStart + oldCursor + range[0], to: oldStart + oldCursor + range[1] })
      oldCursor += text.length
    } else {
      oldCursor += text.length
      newCursor += text.length
    }
  }
  if (!ranges.old.length && !ranges.new.length) return null
  return ranges
}

function hideHunkPopup() {
  const p = pendingRewrite
  if (p?.popup) p.popup.style.display = 'none'
}

// 状态条 / 导航按钮的状态（pendingRewrite 是非响应对象，这里手动同步）
// keep the status bar in sync (pendingRewrite itself is a plain non-reactive object)
function syncRewriteUi() {
  const p = pendingRewrite
  if (!p) {
    rewriteSummary.value = { remaining: 0, index: 0, total: 0 }
    rewriteNav.value = { prev: false, next: false }
    return
  }
  const remaining = p.hunks.filter((h) => h.status === 'pending')
  const activeIdx = p.activeHunk ? p.hunks.indexOf(p.activeHunk) : -1
  rewriteSummary.value = {
    remaining: remaining.length,
    index: activeIdx >= 0 ? activeIdx + 1 : 0,
    total: p.hunks.length
  }
  const pos = remaining.indexOf(p.activeHunk)
  rewriteNav.value = {
    prev: pos > 0,
    next: pos >= 0 && pos < remaining.length - 1
  }
}

function clearActiveLineClasses(p = pendingRewrite) {
  if (!p) return
  for (const handle of p.activeLineClasses) {
    try { p.editor.removeLineClass(handle, 'background', ACTIVE_LINE_CLASS) } catch {}
  }
  p.activeLineClasses = []
}

// 当前改动块的文本范围：优先用行内标记，空行 hunk 回退到 op 偏移
// text range of a hunk: markers first, fall back to op offsets for empty-line hunks
function hunkDisplayRange(hunk) {
  const p = pendingRewrite
  if (!p) return null
  let from = null
  let to = null
  for (const m of [...hunk.oldMarkers, ...hunk.newMarkers]) {
    let r = null
    try { r = m.find() } catch { r = null }
    if (!r) continue
    if (!from || posCmp(r.from, from) < 0) from = r.from
    if (!to || posCmp(r.to, to) > 0) to = r.to
  }
  if (from && to) return { from, to }
  if (!hunk.ops.length) return null
  try {
    const startPos = p.startBookmark?.find() || p.editor.posFromIndex(p.baseIndex)
    const base = p.editor.indexFromPos(startPos)
    return {
      from: p.editor.posFromIndex(base + hunk.ops[0].start),
      to: p.editor.posFromIndex(base + hunk.ops[hunk.ops.length - 1].end)
    }
  } catch {
    return null
  }
}

function hunkContainsPos(hunk, pos) {
  const p = pendingRewrite
  if (!p) return false
  for (const m of [...hunk.oldMarkers, ...hunk.newMarkers, ...hunk.inlineMarkers]) {
    let r = null
    try { r = m.find() } catch { r = null }
    if (r && posCmp(pos, r.from) >= 0 && posCmp(pos, r.to) <= 0) return true
  }
  const range = hunkDisplayRange(hunk)
  return !!range && posCmp(pos, range.from) >= 0 && posCmp(pos, range.to) <= 0
}

// 行级 + 词级标记一起清掉（CodeMirror 的 markText 返回不同 span，不能只清一层）
// clear line-level and word-level markers together
function clearHunkMarkers(hunk) {
  for (const m of [...hunk.oldMarkers, ...hunk.newMarkers, ...hunk.inlineMarkers]) {
    try { m.clear() } catch {}
  }
  hunk.oldMarkers = []
  hunk.newMarkers = []
  hunk.inlineMarkers = []
}

// 悬浮小窗定位到 hunk 末端右侧
function showHunkPopup(hunk) {
  const p = pendingRewrite
  if (!p || !hunk || hunk.status !== 'pending') return
  const range = hunkDisplayRange(hunk)
  if (!range) return
  let coords
  try { coords = p.editor.charCoords(range.to, 'window') } catch { return }
  const popup = p.popup
  const label = popup.querySelector('.ai-rewrite-pop-label')
  if (label) label.textContent = `第 ${p.hunks.indexOf(hunk) + 1} / ${p.hunks.length} 处`
  popup.style.display = 'flex'
  const maxLeft = window.innerWidth - popup.offsetWidth - 12
  popup.style.left = Math.max(8, Math.min(coords.right + 8, maxLeft)) + 'px'
  popup.style.top = Math.max(8, coords.top - 2) + 'px'
  popup.__hunk = hunk
}

// 把某个 hunk 设为“当前改动块”：行背景 + 左侧主色竖线，滚动后重新定位小窗
// make a hunk current: line background + left primary bar; re-show popover after scrolling
function setActiveHunk(hunk, { scroll = true } = {}) {
  const p = pendingRewrite
  if (!p || !hunk || hunk.status !== 'pending') return

  clearActiveLineClasses(p)
  p.activeHunk = hunk

  const range = hunkDisplayRange(hunk)
  if (range) {
    for (let line = range.from.line; line <= range.to.line; line++) {
      try {
        const handle = p.editor.addLineClass(line, 'background', ACTIVE_LINE_CLASS)
        if (handle) p.activeLineClasses.push(handle)
      } catch {}
    }
  }

  syncRewriteUi()

  if (scroll) {
    if (range) {
      try { p.editor.scrollIntoView(range, 80) } catch {}
    }
    // 滚动会触发 hideHunkPopup，滚动结束后再显示小窗
    // scrolling hides the popover; show it again after the scroll settles
    clearTimeout(p.popupTimer)
    p.popupTimer = setTimeout(() => {
      if (pendingRewrite === p) showHunkPopup(hunk)
    }, 80)
  } else {
    showHunkPopup(hunk)
  }
}

// 切 mode 会改变编辑区宽度：必须等布局落定（nextTick + 双 rAF）后 refresh，
// 否则 CodeMirror 仍用旧几何，当前块定位与滚动都会偏。
// switching mode changes the pane width; refresh after layout settles (nextTick + 2 rAF),
// otherwise CodeMirror keeps stale geometry and the active-hunk scroll lands wrong.
function forceWriteTabIfPreview() {
  const root = rootRef.value?.querySelector('.bytemd')
  if (!root || root.classList.contains('bytemd-split')) return
  // 非分栏模式仍可能停留在“预览” tab：编辑区会是 display:none，必须先切回“写”。
  // 注意 bytemd 的 .bytemd-preview 容器始终在 DOM 里，要靠 display 判断是否真的在预览。
  // tab mode may still be on the preview tab, which hides the editor entirely.
  // The .bytemd-preview container always exists; its computed display tells the truth.
  const preview = root.querySelector('.bytemd-preview')
  if (!preview || getComputedStyle(preview).display === 'none') return
  root.querySelector('.bytemd-toolbar-tab')?.click()
}

function scheduleEditorRefresh(afterRefresh) {
  nextTick(() => {
    forceWriteTabIfPreview()
    requestAnimationFrame(() => {
      requestAnimationFrame(() => {
        const cm = rootRef.value?.querySelector('.CodeMirror')?.CodeMirror
        if (!cm) return
        cm.refresh()
        afterRefresh?.(cm)
      })
    })
  })
}

// 上一个 / 下一个：端点不环绕
// previous / next hunk; no wrap-around at either end
function moveActive(delta) {
  const p = pendingRewrite
  if (!p) return
  const remaining = p.hunks.filter((h) => h.status === 'pending')
  if (!remaining.length) return
  const pos = remaining.indexOf(p.activeHunk)
  const nextPos = pos === -1 ? (delta > 0 ? 0 : remaining.length - 1) : pos + delta
  if (nextPos < 0 || nextPos >= remaining.length) return
  if (nextPos === pos) return
  setActiveHunk(remaining[nextPos])
}

function goPrev() {
  moveActive(-1)
}

function goNext() {
  moveActive(1)
}

// 处理单个 hunk：接受=删红留绿；拒绝=删绿留红
// resolve one hunk: accept removes the red/original lines, reject removes the green/rewritten ones
function applyHunkResolution(hunk, accept) {
  const p = pendingRewrite
  if (!p || !hunk || hunk.status !== 'pending') return false

  clearActiveLineClasses(p)
  clearHunkMarkers(hunk)

  const kept = hunk.ops.filter((op) => op.t === (accept ? 'add' : 'del'))
  const target = kept.map((op) => op.l).join('\n')
  let regionStart = hunk.ops[0].start
  let regionEnd = hunk.ops[hunk.ops.length - 1].end
  // 没有保留任何行 → 整行删除：吃掉相邻的一个分隔换行，避免留下空行
  // no kept line → delete the whole line, consuming one adjacent separator newline
  if (!kept.length) {
    if (hunk.hasFollowing) regionEnd += 1
    else if (hunk.hasPreceding) regionStart -= 1
  }

  const startPos = p.startBookmark?.find() || p.editor.posFromIndex(p.baseIndex)
  const base = p.editor.indexFromPos(startPos)
  const fromPos = p.editor.posFromIndex(base + regionStart)
  const toPos = p.editor.posFromIndex(base + regionEnd)
  p.editor.replaceRange(target, fromPos, toPos, '+aiRewriteResolve')

  // 维护后续 hunk 的相对偏移，避免每次重新计算整篇文档
  // shift later hunks' offsets so they stay valid after this edit
  const delta = target.length - (regionEnd - regionStart)
  p.regionLength += delta
  for (const other of p.hunks) {
    if (other === hunk || other.status !== 'pending') continue
    if (other.ops[0].start >= regionEnd) {
      for (const op of other.ops) {
        op.start += delta
        op.end += delta
      }
    }
  }

  hunk.status = accept ? 'accepted' : 'rejected'
  if (accept) p.acceptedCount++
  else p.rejectedCount++
  return true
}

function resolveHunk(hunk, accept) {
  const p = pendingRewrite
  if (!p || !hunk || hunk.status !== 'pending') return
  const prevIndex = p.hunks.indexOf(hunk)
  if (!applyHunkResolution(hunk, accept)) return
  hideHunkPopup()

  if (!p.hunks.some((h) => h.status === 'pending')) {
    finishPending()
    return
  }

  // 自动前进到原顺序中的下一处剩余块；后面没有了就退到前面最近的一处
  // advance to the next remaining hunk, otherwise fall back to the nearest previous one
  let next = null
  for (let i = prevIndex + 1; i < p.hunks.length; i++) {
    if (p.hunks[i].status === 'pending') { next = p.hunks[i]; break }
  }
  if (!next) {
    for (let i = prevIndex - 1; i >= 0; i--) {
      if (p.hunks[i].status === 'pending') { next = p.hunks[i]; break }
    }
  }
  if (next) setActiveHunk(next)
  else finishPending()
}

// 全局：全部接受 / 全部拒绝（只作用于剩余块）
// resolve all remaining hunks at once
function resolveAll(accept) {
  const p = pendingRewrite
  if (!p) return
  const targets = p.hunks.filter((h) => h.status === 'pending')
  if (!targets.length) {
    finishPending()
    return
  }
  for (const h of targets) applyHunkResolution(h, accept)
  hideHunkPopup()
  finishPending()
}

// 一级撤销：8 秒或下一次手动编辑前有效
function clearUndoState() {
  const info = undoState
  undoState = null
  undoVisible.value = false
  undoSummary.value = null
  if (!info) return
  clearTimeout(info.timer)
  try { info.editor.off('change', info.onChange) } catch {}
  try { info.startBookmark?.clear() } catch {}
}

function activateUndo(p) {
  clearUndoState()
  const info = {
    editor: p.editor,
    startBookmark: p.startBookmark,
    finalLength: p.regionLength,
    orig: p.orig,
    accepted: p.acceptedCount,
    rejected: p.rejectedCount,
    timer: null,
    onChange: null
  }
  info.onChange = (cm, change) => {
    // 非改写来源的手动编辑 → 撤销入口立即失效
    if (REWRITE_ORIGINS.has(change.origin)) return
    clearUndoState()
  }
  p.editor.on('change', info.onChange)
  undoState = info
  undoSummary.value = { accepted: p.acceptedCount, rejected: p.rejectedCount }
  undoVisible.value = true
  info.timer = setTimeout(clearUndoState, UNDO_TIMEOUT)
}

function performUndo() {
  const info = undoState
  if (!info) return
  const from = info.startBookmark?.find()
  if (!from) {
    clearUndoState()
    return
  }
  let to = null
  try {
    to = info.editor.posFromIndex(info.editor.indexFromPos(from) + info.finalLength)
  } catch {
    to = null
  }
  const orig = info.orig
  clearUndoState()
  if (!to) return
  try {
    info.editor.replaceRange(orig, from, to, '+aiRewriteUndo')
    const end = info.editor.posFromIndex(info.editor.indexFromPos(from) + orig.length)
    info.editor.setSelection(from, end)
    info.editor.scrollIntoView({ from, to: end }, 40)
  } catch (e) {
    console.error('[MarkdownInput] undo rewrite failed', e)
  }
}

// 收尾：清理标记/监听，恢复选区，按需要挂起一级撤销，并解析 apply() Promise
// finish: clean up, restore selection, arm one-step undo, resolve the apply() promise
function finishPending() {
  const p = pendingRewrite
  if (!p) return
  pendingRewrite = null
  rewritePending.value = false
  emit('rewrite-pending', false)

  clearTimeout(p.popupTimer)
  clearActiveLineClasses(p)
  try { p.editor.off('scroll', hideHunkPopup) } catch {}
  try { p.editor.getWrapperElement().removeEventListener('mouseover', p.onMouseOver) } catch {}
  try { p.popup.remove() } catch {}
  for (const h of p.hunks) clearHunkMarkers(h)

  // 收尾恢复进入审阅前的布局（split / 单栏），随后重新测量编辑区
  // restore the pre-review layout, then re-measure after the mode switch
  const restoreMode = p.previousMode === 'split' ? 'split' : 'editor'
  const restoreLayout = () => {
    editorMode.value = restoreMode
    // 布局恢复后刷新几何，并把视口带回处理后的正文
    // after the layout restore, refresh geometry and bring the resolved text back into view
    scheduleEditorRefresh((cm) => {
      try {
        const sel = cm.listSelections?.()[0]
        if (sel) cm.scrollIntoView(sel, 40)
      } catch {}
    })
  }
  clearTimeout(restoreModeTimer)
  if (restoreMode === 'split') {
    restoreModeTimer = setTimeout(() => {
      // 等待期间又进入了新的审阅 → 不要覆盖新的单栏布局
      // a new review started while waiting — do not override its editor-only layout
      if (pendingRewrite) return
      restoreLayout()
    }, PREVIEW_SETTLE_MS)
  } else {
    restoreLayout()
  }

  const startPos = p.startBookmark?.find() || null
  let endPos = null
  if (startPos) {
    try { endPos = p.editor.posFromIndex(p.editor.indexFromPos(startPos) + p.regionLength) } catch { endPos = null }
  }
  if (startPos && endPos) {
    try {
      p.editor.setSelection(startPos, endPos)
      p.editor.scrollIntoView({ from: startPos, to: endPos }, 40)
    } catch {}
  }

  if (p.acceptedCount > 0 && startPos) {
    activateUndo(p)
  } else {
    try { p.startBookmark?.clear() } catch {}
  }

  rewriteSummary.value = { remaining: 0, index: 0, total: p.hunks.length }
  rewriteNav.value = { prev: false, next: false }
  p.resolve?.({
    mode: p.acceptedCount > 0 ? 'accepted' : 'rejected',
    accepted: p.acceptedCount,
    rejected: p.rejectedCount
  })
}

function showInlineDiff(ctx, nextText) {
  // 已有未处理改写时绝不静默丢弃；宿主会阻止再次打开弹窗
  // never silently discard an in-flight rewrite; the host blocks opening a new dialog
  if (pendingRewrite) {
    return Promise.resolve({ mode: 'rejected', accepted: 0, rejected: 0 })
  }
  clearUndoState()

  const editor = ctx.editor
  const sel = editor.listSelections()[0]
  const ordered = posCmp(sel.anchor, sel.head) <= 0 ? [sel.anchor, sel.head] : [sel.head, sel.anchor]
  const [from, to] = ordered
  const orig = editor.getRange(from, to)
  const nextStr = String(nextText ?? '')

  // AI 返回与原文一致：不进入预览、不插入任何字符（也避免多一个换行）
  // identical result → no preview, no insertion, no stray newline
  if (nextStr === orig) {
    try { editor.setSelection(from, to) } catch {}
    return Promise.resolve({ mode: 'rejected', accepted: 0, rejected: 0, noop: true })
  }

  const opsResult = diffLines(orig.split('\n'), nextStr.split('\n'))
  // 给每个 del 行标注它在 orig.split('\n') 中的行号，供 fenced code 判定使用
  // tag each del op with its line index in orig, used by the fence scan
  let origLine = 0
  let nextLine = 0
  const annotate = (entry) => {
    if (entry.t === 'del') entry.origLine = origLine++
    else if (entry.t === 'add') entry.nextLine = nextLine++
    else {
      entry.origLine = origLine++
      entry.nextLine = nextLine++
    }
    return entry
  }
  const entries = opsResult
    ? opsResult.map((op) => annotate({ t: op.t, l: op.l }))
    : [
        // 超长文本回退：整块红 + 整块绿（仍按整段替换，结果精确）
        { t: 'del', l: orig, origLine: 0 },
        { t: 'add', l: nextStr, nextLine: 0 }
      ]

  // 审阅期间隐藏预览：记录进入前布局，切到单栏源码（收尾恢复）
  // hide the preview during review: remember the pre-review layout, switch to editor-only
  const bytemdEl = rootRef.value?.querySelector('.bytemd') || null
  const previousMode = bytemdEl?.classList.contains('bytemd-split') ? 'split' : 'editor'

  // 在覆盖原文之前读取文档，判定选区起点是否已在 fenced code block 内
  // read the document before replacing it to know whether the selection starts inside a fence
  const origLines = orig.split('\n')
  const selectionStartLine = from.line
  const startInsideFence = !!fenceStateBeforeLine(editor.getValue().split('\n'), selectionStartLine)
  const origFenceLines = startInsideFence ? null : computeFenceLines(origLines)

  // 计算每个 diff 行在合并文本中的偏移；行间用单个换行连接，末行不额外补换行
  // offsets in the combined text: lines joined by a single newline, no trailing newline
  let combined = ''
  entries.forEach((entry, index) => {
    entry.start = combined.length
    combined += entry.l
    entry.end = combined.length
    if (index < entries.length - 1) combined += '\n'
  })

  // 连续的非 eq 行组成一个 hunk；eq 行打断分组
  const hunkBuild = []
  let current = null
  entries.forEach((entry, index) => {
    if (entry.t === 'eq') {
      current = null
      return
    }
    if (!current) {
      current = { ops: [], hasPreceding: index > 0, hasFollowing: index < entries.length - 1 }
      hunkBuild.push(current)
    }
    current.ops.push(entry)
    current.hasFollowing = index < entries.length - 1
  })

  if (!hunkBuild.length) {
    try { editor.setSelection(from, to) } catch {}
    return Promise.resolve({ mode: 'rejected', accepted: 0, rejected: 0, noop: true })
  }

  editorMode.value = 'editor'
  editor.replaceRange(combined, from, to, '+aiRewrite')
  const baseIndex = editor.indexFromPos(from)
  const toPos = (offset) => editor.posFromIndex(baseIndex + offset)
  // 选区起点书签：后续编辑自动跟随，撤销/恢复选区都以它为准
  // bookmark at the region start: tracks edits and anchors undo/selection restore
  const startBookmark = editor.setBookmark(from)

  const hunks = hunkBuild.map((h, index) => ({
    id: index,
    status: 'pending',
    ops: h.ops,
    hasPreceding: h.hasPreceding,
    hasFollowing: h.hasFollowing,
    oldMarkers: [],
    newMarkers: [],
    inlineMarkers: []
  }))

  // 词级高亮的上下文：合并文本 + fenced 状态；同一批修改只计算一次
  // word-level context: combined text + fence state, computed once per rewrite
  const inlineCtx = { combined, origFenceLines, startInsideFence }

  // 只给非空行建标记（空行没有可染色文本，但仍参与 hunk）
  // only mark non-empty line runs; empty lines still belong to the hunk
  for (const hunk of hunks) {
    let runType = null
    let runStart = 0
    let runEnd = 0
    const flush = () => {
      if (!runType) return
      if (runStart !== runEnd) {
        try {
          const marker = editor.markText(toPos(runStart), toPos(runEnd), {
            className: runType === 'del' ? 'blog-rewrite-old' : 'blog-rewrite-new'
          })
          ;(runType === 'del' ? hunk.oldMarkers : hunk.newMarkers).push(marker)
        } catch {}
      }
      runType = null
    }
    for (const op of hunk.ops) {
      if (op.t !== runType) {
        flush()
        runType = op.t
        runStart = op.start
      }
      runEnd = op.end
    }
    flush()

    // 行内词级高亮：只覆盖实际改动的词元；预算/代码块/病态输入命中时保持行级
    // word-level highlights over the actually changed tokens; otherwise stay line-level
    const ranges = computeInlineRanges(hunk, inlineCtx)
    if (!ranges) continue
    const addInlineMarkers = (list, className) => {
      for (const range of list) {
        try {
          const marker = editor.markText(toPos(range.from), toPos(range.to), { className })
          hunk.inlineMarkers.push(marker)
        } catch {}
      }
    }
    addInlineMarkers(ranges.old, 'blog-rewrite-old-inline')
    addInlineMarkers(ranges.new, 'blog-rewrite-new-inline')
  }

  // 悬浮小窗（单例，hover / 当前块变化时复用）
  const popup = document.createElement('div')
  popup.className = 'ai-rewrite-pop'
  popup.innerHTML =
    '<span class="ai-rewrite-pop-label">此处改写</span>' +
    '<button type="button" class="is-reject">拒绝</button>' +
    '<button type="button" class="is-accept">接受</button>'
  popup.querySelector('.is-accept').addEventListener('click', () => resolveHunk(popup.__hunk, true))
  popup.querySelector('.is-reject').addEventListener('click', () => resolveHunk(popup.__hunk, false))
  document.body.appendChild(popup)

  // hover 命中任一标记区间 → 它成为当前块并弹出小窗
  const onMouseOver = (e) => {
    const target = e.target
    if (!(target instanceof Element)) return
    // 内联 span 可能与行级 span 嵌套顺序不确定，选择器直接覆盖两层类名
    // inline spans may nest unpredictably inside line spans — match both levels directly
    if (
      !target.closest(
        '.blog-rewrite-new, .blog-rewrite-old, .blog-rewrite-new-inline, .blog-rewrite-old-inline'
      )
    ) {
      hideHunkPopup()
      return
    }
    const pos = editor.coordsChar({ left: e.clientX, top: e.clientY }, 'window')
    const p = pendingRewrite
    if (!p) return
    const hunk = p.hunks.find((h) => h.status === 'pending' && hunkContainsPos(h, pos))
    if (!hunk) {
      hideHunkPopup()
      return
    }
    if (p.activeHunk !== hunk) setActiveHunk(hunk, { scroll: false })
    else showHunkPopup(hunk)
  }
  editor.getWrapperElement().addEventListener('mouseover', onMouseOver)
  editor.on('scroll', hideHunkPopup)

  const state = {
    editor,
    hunks,
    popup,
    onMouseOver,
    activeHunk: null,
    activeLineClasses: [],
    acceptedCount: 0,
    rejectedCount: 0,
    regionLength: combined.length,
    baseIndex,
    startBookmark,
    popupTimer: null,
    orig,
    previousMode,
    resolve: null
  }

  pendingRewrite = state
  rewritePending.value = true
  emit('rewrite-pending', true)

  syncRewriteUi()
  setActiveHunk(hunks[0], { scroll: true })
  // 单栏布局落定后重新测量，并把当前块重新定位到正确位置
  // after the editor-only layout settles, re-measure and re-anchor the active hunk
  scheduleEditorRefresh(() => {
    if (pendingRewrite !== state) return
    setActiveHunk(state.activeHunk || hunks[0], { scroll: true })
  })

  return new Promise((resolve) => {
    state.resolve = resolve
  })
}

// 供宿主在离开编辑器 / 替换正文前调用：按“拒绝”收尾，幂等
// 返回本次被拒绝的剩余 hunk 数，宿主可用于提示
// host-facing cleanup: reject all remaining hunks, idempotent; returns the rejected count
function rejectPendingRewrite() {
  if (!pendingRewrite) return 0
  const count = pendingRewrite.hunks.filter((h) => h.status === 'pending').length
  resolveAll(false)
  return count
}

defineExpose({ rejectPendingRewrite })

onBeforeUnmount(() => {
  clearTimeout(restoreModeTimer)
  if (pendingRewrite) rejectPendingRewrite()
  clearUndoState()
})

// 选区改写动作：宿主页面收到 { text, apply(nextText) }；
// apply 返回 Promise<{ mode:'accepted'|'rejected', accepted, rejected, noop? }>，结果以行内 diff 呈现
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

// 改写快捷键守卫：IME 组词、非编辑区的输入框/弹窗、带其他修饰键时都不拦截
// rewrite-shortcut guards: never steal keys during IME composition, inside foreign
// form fields / dialogs, or when other modifiers are held
const FORM_FIELD_SELECTOR = 'input, textarea, select, [contenteditable="true"], [contenteditable=""]'

function isBlockedRewriteKeyTarget(target) {
  if (!(target instanceof Element)) return false
  // CodeMirror 自己的隐藏 textarea 属于编辑区，必须放行
  // CodeMirror's hidden textarea belongs to the editor — allow it
  if (target.closest('.CodeMirror, .bytemd')) return false
  if (target.closest('.el-dialog, .el-overlay, .el-message-box, .el-popper, .el-select__popper')) return true
  if (target.closest(FORM_FIELD_SELECTOR)) return true
  return target.isContentEditable === true
}

function rewriteShortcutFor(e) {
  const code = e.code || ''
  if (code === 'KeyY') return 'accept'
  if (code === 'KeyN') return 'reject'
  if (code === 'ArrowUp') return 'prev'
  if (code === 'ArrowDown') return 'next'
  const key = String(e.key || '').toLowerCase()
  if (key === 'y') return 'accept'
  if (key === 'n') return 'reject'
  if (e.key === 'ArrowUp') return 'prev'
  if (e.key === 'ArrowDown') return 'next'
  return null
}

// 在 capture 阶段拦截：焦点在 CodeMirror 内时 CM5 会对按键 stopPropagation，冒泡阶段收不到；
// 同时阻断继续传播，避免 Esc 触发 el-drawer 关闭、Alt+↑↓ 被浏览器/编辑器抢走
// capture-phase: CM5 stops propagation for consumed keys; also keeps el-drawer from
// closing on Esc and prevents the browser/editor from stealing Alt+Up/Down
const onKeydown = (e) => {
  if (e.key === 'Escape' && fullscreen.value && editorRootEl) {
    e.stopImmediatePropagation()
    const btn = [...editorRootEl.querySelectorAll('.bytemd-tippy.bytemd-tippy-right')].find((i) =>
      i.innerHTML.includes(OFFSCREEN_PATH)
    )
    btn?.click()
    return
  }

  if (!rewritePending.value || !pendingRewrite) return
  if (!e.altKey || e.ctrlKey || e.metaKey || e.shiftKey) return
  if (e.isComposing || e.keyCode === 229) return
  if (isBlockedRewriteKeyTarget(e.target)) return

  const action = rewriteShortcutFor(e)
  if (!action) return

  e.preventDefault()
  e.stopPropagation()
  e.stopImmediatePropagation()

  const p = pendingRewrite
  if (!p) return
  if (action === 'accept') {
    if (p.activeHunk) resolveHunk(p.activeHunk, true)
  } else if (action === 'reject') {
    if (p.activeHunk) resolveHunk(p.activeHunk, false)
  } else if (action === 'prev') {
    moveActive(-1)
  } else if (action === 'next') {
    moveActive(1)
  }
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

  // 审阅期间强制单栏源码视图：隐藏写/预览切换与预览面板，避免把合并文本渲染成两版正文
  // during review force editor-only: hide the write/preview tabs and the preview pane,
  // which would otherwise render both versions of the combined text
  &.is-rewriting {
    :deep(.bytemd-toolbar-tab) {
      display: none;
    }

    :deep(.bytemd-preview) {
      display: none !important;
    }
  }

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

// AI 改写状态条：固定在编辑器容器右下角（不受 CodeMirror 滚动裁剪）
// rewrite status bar docked bottom-right of the editor container
.ai-rewrite-bar {
  position: absolute;
  right: 18px;
  bottom: 44px;
  z-index: 30;
  display: flex;
  flex-direction: column;
  gap: 6px;
  max-width: calc(100% - 36px);
  padding: 8px 12px;
  background: var(--el-bg-color);
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 12px;
  box-shadow: var(--el-box-shadow-light);
}

.ai-rewrite-bar-main {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.ai-rewrite-bar-label {
  font-size: 12px;
  color: var(--el-text-color-secondary);
  white-space: nowrap;
}

.ai-rewrite-bar-count {
  margin-left: 6px;
  padding: 1px 8px;
  border-radius: 999px;
  font-size: 11px;
  color: var(--el-text-color-regular);
  background: color-mix(in srgb, var(--el-color-primary) 12%, transparent);
  white-space: nowrap;
}

.ai-rewrite-nav {
  display: inline-flex;
  gap: 4px;
}

.ai-rewrite-nav-btn {
  padding: 2px 10px;
  font-size: 11px;
  line-height: 1.6;
  color: var(--el-text-color-regular);
  background: var(--el-fill-color-light);
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 999px;
  cursor: pointer;
  white-space: nowrap;

  &:hover:not(:disabled) {
    color: var(--el-color-primary);
    border-color: color-mix(in srgb, var(--el-color-primary) 45%, transparent);
  }

  &:disabled {
    opacity: 0.45;
    cursor: not-allowed;
  }
}

.ai-rewrite-actions {
  display: inline-flex;
  gap: 6px;
  margin-left: auto;
}

.ai-rewrite-btn {
  padding: 3px 14px;
  font-size: 12px;
  font-weight: 500;
  line-height: 1.6;
  color: #fff;
  border: none;
  border-radius: 999px;
  cursor: pointer;
  white-space: nowrap;

  // 固定色值取深一档，白字对比度 ≥ 4.5:1（亮/暗主题都达标）
  // darker fixed shades keep white text at >= 4.5:1 contrast in both themes
  &.is-accept {
    background: #15803d;

    &:hover {
      background: #166534;
    }
  }

  &.is-reject {
    background: #dc2626;

    &:hover {
      background: #b91c1c;
    }
  }
}

.ai-rewrite-bar-hint {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 3px;
  font-size: 11px;
  color: var(--el-text-color-placeholder);

  kbd {
    display: inline-block;
    padding: 0 4px;
    font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
    font-size: 11px;
    line-height: 16px;
    color: var(--el-text-color-regular);
    background: var(--el-fill-color);
    border: 1px solid var(--el-border-color-lighter);
    border-bottom-width: 2px;
    border-radius: 4px;
  }
}

.ai-rewrite-undo-btn {
  padding: 3px 12px;
  font-size: 12px;
  color: var(--el-color-primary);
  background: color-mix(in srgb, var(--el-color-primary) 10%, transparent);
  border: 1px solid color-mix(in srgb, var(--el-color-primary) 45%, transparent);
  border-radius: 999px;
  cursor: pointer;
  white-space: nowrap;

  &:hover {
    background: color-mix(in srgb, var(--el-color-primary) 18%, transparent);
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

/* 两级视觉层级：整行浅底表示“这一行属于改动”，行内深色词元表示“具体改了什么”。
   行背景刻意调浅，给内联 span 让出对比空间；删除线/下划线保证不单靠颜色表达。
   two levels: a light line tint means "this line changed", a deeper inline tint marks the
   exact tokens. The line tint is intentionally lighter so inline spans can stand out;
   strike-through / underline keep the meaning readable without relying on color. */
.blog-rewrite-old {
  background: color-mix(in srgb, var(--el-color-danger) 10%, transparent);
}

.blog-rewrite-new {
  background: color-mix(in srgb, var(--el-color-success) 12%, transparent);
}

.blog-rewrite-old-inline {
  background: color-mix(in srgb, var(--el-color-danger) 28%, transparent);
  text-decoration: line-through;
  text-decoration-color: color-mix(in srgb, var(--el-color-danger) 55%, transparent);
  text-decoration-thickness: 1px;
}

.blog-rewrite-new-inline {
  background: color-mix(in srgb, var(--el-color-success) 30%, transparent);
  text-decoration: underline;
  text-decoration-color: color-mix(in srgb, var(--el-color-success) 55%, transparent);
  text-decoration-thickness: 1px;
  text-underline-offset: 2px;
}

/* 当前改动块：行背景 + 左侧 3px 主色竖线（与红绿语义区分，不单靠颜色表达） */
/* current hunk: line background + 3px primary bar on the left */
.CodeMirror-linebackground.blog-rewrite-active-line {
  background: color-mix(in srgb, var(--el-color-primary) 10%, transparent);
  border-left: 3px solid var(--el-color-primary);
}

html.dark .blog-rewrite-old {
  background: color-mix(in srgb, var(--el-color-danger) 16%, transparent);
}

html.dark .blog-rewrite-new {
  background: color-mix(in srgb, var(--el-color-success) 18%, transparent);
}

html.dark .blog-rewrite-old-inline {
  background: color-mix(in srgb, var(--el-color-danger) 34%, transparent);
}

html.dark .blog-rewrite-new-inline {
  background: color-mix(in srgb, var(--el-color-success) 36%, transparent);
}

html.dark .CodeMirror-linebackground.blog-rewrite-active-line {
  background: color-mix(in srgb, var(--el-color-primary) 16%, transparent);
}

/* 预览代码块标题栏 */
.bytemd-preview pre {
  position: relative;
}

/* 悬停某个改动块时出现的单独接受/拒绝小窗（JS 创建，无 scoped 属性） */
.ai-rewrite-pop {
  position: fixed;
  /* 全屏编辑器 z-index 3000；小窗必须在它之上 */
  /* the fullscreen editor sits at z-index 3000 — the popover must stay above it */
  z-index: 3002;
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
  background: #15803d;
}

.ai-rewrite-pop button.is-accept:hover {
  background: #166534;
}

.ai-rewrite-pop button.is-reject {
  background: #dc2626;
}

.ai-rewrite-pop button.is-reject:hover {
  background: #b91c1c;
}
</style>
