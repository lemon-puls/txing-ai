// 搜索结果高亮：把文本按关键词切成 [普通片段, 命中片段] 列表，
// 供模板用 <mark> 渲染。关键词按空白拆词，大小写不敏感。

export function parseSearchTerms(keyword) {
  if (!keyword) return []
  const seen = new Set()
  const terms = []
  for (const raw of String(keyword).trim().split(/\s+/)) {
    const term = raw.trim()
    if (!term) continue
    const key = term.toLowerCase()
    if (seen.has(key)) continue
    seen.add(key)
    terms.push(term)
  }
  return terms
}

export function splitHighlight(text, terms) {
  const source = String(text || '')
  if (!source) return []
  if (!terms || !terms.length) return [{ text: source, hit: false }]

  const lower = source.toLowerCase()
  const ranges = []
  for (const term of terms) {
    const needle = term.toLowerCase()
    if (!needle) continue
    let from = 0
    while (from <= lower.length) {
      const at = lower.indexOf(needle, from)
      if (at < 0) break
      ranges.push([at, at + needle.length])
      from = at + needle.length
    }
  }
  if (!ranges.length) return [{ text: source, hit: false }]

  ranges.sort((a, b) => a[0] - b[0])
  const merged = []
  for (const range of ranges) {
    const last = merged[merged.length - 1]
    if (last && range[0] <= last[1]) {
      last[1] = Math.max(last[1], range[1])
    } else {
      merged.push([range[0], range[1]])
    }
  }

  const segments = []
  let cursor = 0
  for (const [start, end] of merged) {
    if (start > cursor) segments.push({ text: source.slice(cursor, start), hit: false })
    segments.push({ text: source.slice(start, end), hit: true })
    cursor = end
  }
  if (cursor < source.length) segments.push({ text: source.slice(cursor), hit: false })
  return segments
}
