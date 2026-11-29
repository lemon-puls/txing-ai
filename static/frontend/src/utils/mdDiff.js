// Markdown 文本 diff 纯函数（无 DOM / 无 Vue 依赖）
// 由 MarkdownInput 的词级 diff 抽出，供 AI 改写审阅与版本对比复用。
// Pure Markdown diff helpers — extracted from MarkdownInput's word-level diff and
// shared by the AI rewrite review and the version-history comparison.

import { diffArrays } from 'diff'

// ==================== 词级 token 化 ====================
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
export function tokenizeInline(text) {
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

// ==================== fenced code block 扫描 ====================
// fenced code block 扫描（``` / ~~~，最多 3 个前导空格）
// fenced code block scanner (``` / ~~~, up to 3 leading spaces)
const FENCE_RE = /^ {0,3}(`{3,}|~{3,})(.*)$/

export function fenceInfo(line) {
  const m = FENCE_RE.exec(line)
  return m ? { char: m[1][0], len: m[1].length, rest: m[2] } : null
}

export function nextFenceState(state, line) {
  const info = fenceInfo(line)
  if (!state) return info ? { char: info.char, len: info.len } : null
  // 闭合围栏：同字符、长度不少于开启围栏、其后只有空白
  // closing fence: same char, at least as long, nothing but whitespace after it
  if (info && info.char === state.char && info.len >= state.len && !info.rest.trim()) return null
  return state
}

// 返回每一行是否属于 fenced code block（含围栏行本身）
// per-line flags; fence lines themselves count as code
export function computeFenceLines(lines, initialState = null) {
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
export function fenceStateBeforeLine(lines, lineIndex) {
  let state = null
  for (let i = 0; i < lineIndex; i++) state = nextFenceState(state, lines[i])
  return state
}

// ==================== 行级 diff（AI 改写审阅沿用） ====================
// 行级 LCS diff：返回 [{t:'eq'|'del'|'add', l:行文本}]；过大时返回 null 走整块回退
// line-level LCS used by the AI rewrite review; null means "fall back to one big block"
export function diffLines(a, b) {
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

// ==================== 词级 diff 公共核心 ====================
// 词级阈值（与 AI 改写保持一致；版本对比可覆盖 maxEditLength）
// word-level thresholds shared with the AI rewrite flow
const INLINE_MAX_BLOCK = 4000
const INLINE_MAX_EDIT = 4000
const INLINE_MIN_COMMON_RATIO = 0.2

export const WORD_DIFF_BUDGET = 120000
export const WORD_DIFF_LINE_MAX = 2000
export const VERSION_DIFF_MAX_EDIT = 6000
export const VERSION_WORD_MAX_EDIT = 2000
export const LARGE_DOC_LINES = 1500
export const COMPACT_CONTEXT_LINES = 4

// 返回 diffArrays 的 token change 列表；预算/病态输入/相似度过低时返回 null
// token changes or null when over budget / pathological / too dissimilar
function wordTokenChanges(oldBlock, newBlock, {
  maxBlock = INLINE_MAX_BLOCK,
  maxEditLength = INLINE_MAX_EDIT,
  minCommonRatio = INLINE_MIN_COMMON_RATIO
} = {}) {
  if (!oldBlock || !newBlock) return null
  if (oldBlock.length + newBlock.length > maxBlock) return null

  const oldTokens = tokenizeInline(oldBlock)
  const newTokens = tokenizeInline(newBlock)
  if (!oldTokens.length || !newTokens.length) return null

  let changes
  try {
    // 病态输入返回 undefined；绝不能让它打断整次改写
    // pathological inputs return undefined — never let that break the flow
    changes = diffArrays(oldTokens, newTokens, { maxEditLength })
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
  if (common / Math.max(oldBlock.length, newBlock.length) < minCommonRatio) return null
  return changes
}

// change 段两端可能是空白：只高亮真正的词元部分
// change segments may carry leading/trailing whitespace — highlight only the token part
export function trimWhitespaceRange(text) {
  let start = 0
  let end = text.length
  while (start < end && /\s/.test(text[start])) start++
  while (end > start && /\s/.test(text[end - 1])) end--
  return start < end ? [start, end] : null
}

// 为 AI 改写单个 hunk 计算行内高亮区间（绝对偏移基于合并文本）。返回 null 表示退化行级。
// inline ranges for one AI rewrite hunk (absolute offsets in the combined text).
export function computeInlineRanges(hunk, ctx) {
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

  // 代码块内只做行级；选区起点已在 fence 内时按“无法判定”放行
  // fenced code is line-level only; if the selection starts inside a fence, allow inline
  if (!ctx.startInsideFence && ctx.origFenceLines) {
    const delLines = delOps.map((op) => op.origLine)
    const allKnown = delLines.length === delOps.length && delLines.every((n) => typeof n === 'number')
    if (allKnown && delLines.every((n) => ctx.origFenceLines[n])) return null
  }

  const changes = wordTokenChanges(oldBlock, newBlock)
  if (!changes) return null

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

// ==================== 版本对比：行模型 + 词级片段 ====================
function pushSegment(list, text, changed) {
  if (!text) return
  const last = list[list.length - 1]
  if (last && last.changed === changed) last.text += text
  else list.push({ text, changed })
}

// 混合 token（如 " 词"）拆成 空白(未变) + 词元(变) + 空白(未变)
// mixed tokens keep whitespace visually unchanged; only the word part is highlighted
function pushChangedToken(list, token) {
  const match = /^(\s*)([\s\S]*?)(\s*)$/.exec(token)
  if (!match) {
    pushSegment(list, token, true)
    return
  }
  pushSegment(list, match[1], false)
  pushSegment(list, match[2], true)
  pushSegment(list, match[3], false)
}

/**
 * 单行/短文本的词级片段（标题、摘要、配对的行）。
 * 返回 { old: [{text, changed}], new: [...] }；无法可靠计算时返回 null（调用方退化行级）。
 */
export function inlineDiffSegments(oldText, newText, options = {}) {
  const changes = wordTokenChanges(oldText, newText, options)
  if (!changes) return null

  const oldSegments = []
  const newSegments = []
  for (const change of changes) {
    if (change.added) {
      for (const token of change.value) pushChangedToken(newSegments, token)
    } else if (change.removed) {
      for (const token of change.value) pushChangedToken(oldSegments, token)
    } else {
      const text = change.value.join('')
      pushSegment(oldSegments, text, false)
      pushSegment(newSegments, text, false)
    }
  }
  if (!oldSegments.length && !newSegments.length) return null
  return { old: oldSegments, new: newSegments }
}

/**
 * 归一化 Markdown：\r\n? → \n，split('\n')，并丢掉最多一个末尾空行。
 * 这样“末尾是否多一个换行”不会产生无意义的最后一行红绿。
 */
export function normalizeMarkdownLines(text) {
  const normalized = String(text ?? '').replace(/\r\n?/g, '\n')
  const lines = normalized.split('\n')
  // 末尾换行会多出一个空元素；最多丢掉一个，保留作者真实写下的空行
  if (lines.length && lines[lines.length - 1] === '') lines.pop()
  return lines
}

function makeRow(kind, oldLineNo, newLineNo, text, segments = null) {
  return { kind, oldLineNo, newLineNo, text, segments }
}

/**
 * 构建“旧 → 新”的统一 diff 行模型。
 *
 * 返回 {
 *   tooLarge,           // diffArrays 放弃（差异过大）→ 调用方展示两个全文折叠块
 *   rows,               // [{ kind:'eq'|'del'|'add', oldLineNo, newLineNo, text, segments }]
 *   groups,             // [{ startRow, endRow }] 连续变化块，供“上一处/下一处”
 *   stats,              // { changes, added, removed }
 *   wordLevelSimplified,// 词级预算耗尽，后续统一降级行级
 *   oldLines, newLines
 * }
 */
export function buildVersionDiff(oldText, newText, {
  maxEditLength = VERSION_DIFF_MAX_EDIT,
  wordMaxEditLength = VERSION_WORD_MAX_EDIT,
  wordBudget = WORD_DIFF_BUDGET,
  lineMaxLength = WORD_DIFF_LINE_MAX
} = {}) {
  const oldLines = normalizeMarkdownLines(oldText)
  const newLines = normalizeMarkdownLines(newText)
  const oldFence = computeFenceLines(oldLines)
  const newFence = computeFenceLines(newLines)

  let ops
  try {
    ops = diffArrays(oldLines, newLines, { maxEditLength })
  } catch {
    ops = undefined
  }
  if (!ops) {
    return {
      tooLarge: true,
      rows: [],
      groups: [],
      stats: { changes: 0, added: 0, removed: 0 },
      wordLevelSimplified: false,
      oldLines,
      newLines
    }
  }

  const rows = []
  const groups = []
  let oldNo = 1
  let newNo = 1
  let wordUnits = 0
  let wordLevelSimplified = false
  let added = 0
  let removed = 0

  let i = 0
  while (i < ops.length) {
    const op = ops[i]
    if (!op.added && !op.removed) {
      for (const line of op.value) {
        rows.push(makeRow('eq', oldNo++, newNo++, line))
      }
      i++
      continue
    }

    // 连续的非 eq ops 组成一个变化块
    // contiguous non-eq ops form one change group
    const startRow = rows.length
    const removedLines = []
    const addedLines = []
    while (i < ops.length && (ops[i].added || ops[i].removed)) {
      const change = ops[i]
      if (change.removed) {
        for (const line of change.value) {
          removedLines.push({ text: line, no: oldNo, code: !!oldFence[oldNo - 1] })
          oldNo++
        }
      }
      if (change.added) {
        for (const line of change.value) {
          addedLines.push({ text: line, no: newNo, code: !!newFence[newNo - 1] })
          newNo++
        }
      }
      i++
    }

    // 同一变化块内按顺序配对第 k 个删除行与第 k 个新增行；配对后相邻呈现
    // pair k-th removed with k-th added inside the group and render them adjacently
    const pairCount = Math.min(removedLines.length, addedLines.length)
    for (let k = 0; k < pairCount; k++) {
      const oldLine = removedLines[k]
      const newLine = addedLines[k]
      let oldSegments = null
      let newSegments = null

      const units = oldLine.text.length + newLine.text.length
      const eligible =
        !oldLine.code &&
        !newLine.code &&
        oldLine.text.length <= lineMaxLength &&
        newLine.text.length <= lineMaxLength

      if (eligible) {
        if (wordUnits + units > wordBudget) {
          // 预算耗尽后统一降级，并在统计条提示
          // once the budget is exhausted, degrade uniformly (and tell the user)
          wordLevelSimplified = true
        } else {
          wordUnits += units
          const segments = inlineDiffSegments(oldLine.text, newLine.text, {
            maxEditLength: wordMaxEditLength
          })
          if (segments) {
            oldSegments = segments.old
            newSegments = segments.new
          }
        }
      }

      rows.push(makeRow('del', oldLine.no, null, oldLine.text, oldSegments))
      rows.push(makeRow('add', null, newLine.no, newLine.text, newSegments))
      removed++
      added++
    }
    for (let k = pairCount; k < removedLines.length; k++) {
      rows.push(makeRow('del', removedLines[k].no, null, removedLines[k].text))
      removed++
    }
    for (let k = pairCount; k < addedLines.length; k++) {
      rows.push(makeRow('add', null, addedLines[k].no, addedLines[k].text))
      added++
    }

    groups.push({ startRow, endRow: rows.length - 1 })
  }

  return {
    tooLarge: false,
    rows,
    groups,
    stats: { changes: groups.length, added, removed },
    wordLevelSimplified,
    oldLines,
    newLines
  }
}
