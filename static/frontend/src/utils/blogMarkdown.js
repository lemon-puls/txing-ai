import { marked } from 'marked'
import DOMPurify from 'dompurify'
// lib/common：35 个常用语言（go/js/ts/sql/bash/yaml…），较全量包省 ~250KB gzip；
// 未收录语言走 getLanguage 守卫降级纯文本，highlightAuto 同样受支持
import hljs from 'highlight.js/lib/common'

// 博客 Markdown 渲染：
// - GFM + 中文友好的换行
// - [[wiki:slug|文字]] / [[post:slug|文字]] / [[slug]] 双链
// - highlight.js 代码高亮
// - mermaid / 代码复制按钮在 DOM 挂载后增强
// - 输出统一经 DOMPurify 清洗

// 兼容编译器为表格安全转义过的竖线：[[slug\|文字]]
const LINK_RE = /\[\[(?:([a-z]+):)?([0-9a-z][0-9a-z-]*)(?:\\?\|([^\]]*))?\]\]/g
// 生产环境 SPA base 为 /dash/，站内链接需要带上 base
const ROUTER_BASE = (import.meta.env.BASE_URL || '/').replace(/\/$/, '')

let headingSeq = 0

const escapeHtml = (text) =>
  String(text)
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')

function headingId(text) {
  const base = String(text || '')
    .trim()
    .toLowerCase()
    .replace(/[^\p{L}\p{N}\s-]/gu, '')
    .replace(/\s+/g, '-')
  headingSeq += 1
  return `h-${headingSeq}-${base || 'section'}`
}

const renderer = {
  code({ text, lang }) {
    const language = (lang || '').split(/\s+/)[0]
    if (language === 'mermaid') {
      return `<pre class="blog-mermaid"><code class="language-mermaid">${escapeHtml(text)}</code></pre>`
    }
    let highlighted
    if (language && hljs.getLanguage(language)) {
      highlighted = hljs.highlight(text, { language }).value
    } else {
      highlighted = hljs.highlightAuto(text).value
    }
    const label = language ? `<span class="blog-code-lang">${escapeHtml(language)}</span>` : ''
    // 代码块标题栏：左侧折叠三角 + 右侧语言标签（与掘金主题结构一致）
    return `<div class="blog-code-block"><pre><span class="blog-code-header"><span class="blog-code-toggle" role="button" tabindex="0" aria-label="折叠代码"></span>${label}</span><code class="hljs${language ? ` language-${escapeHtml(language)}` : ''}">${highlighted}</code></pre></div>`
  },
  heading({ tokens, depth }) {
    const text = this.parser.parseInline(tokens)
    const id = headingId(text.replace(/<[^>]+>/g, ''))
    return `<h${depth} id="${id}">${text}</h${depth}>`
  },
  link({ href, title, tokens }) {
    const text = this.parser.parseInline(tokens)
    const external = /^https?:\/\//i.test(href || '')
    const attrs = external ? ' target="_blank" rel="noopener noreferrer"' : ''
    return `<a href="${escapeHtml(href || '')}"${attrs}${title ? ` title="${escapeHtml(title)}"` : ''}>${text}</a>`
  },
  image({ href, title, text }) {
    return `<img src="${escapeHtml(href || '')}" alt="${escapeHtml(text || '')}" loading="lazy"${title ? ` title="${escapeHtml(title)}"` : ''} />`
  }
}

marked.use({ gfm: true, breaks: true, renderer })

// 归一化标题文本：去掉行内 Markdown 标记（强调/行内代码/链接/图片/HTML），
// 折叠空白并忽略大小写，仅用于「正文首行 H1 是否与文章标题重复」的比较
// normalize heading text for the "leading H1 duplicates the article title" check only
function normalizeTitleText(text) {
  return String(text || '')
    .replace(/!\[([^\]]*)\]\([^)]*\)/g, '$1')
    .replace(/\[([^\]]*)\]\([^)]*\)/g, '$1')
    .replace(/<[^>]*>/g, '')
    .replace(/[`*_~]+/g, '')
    .replace(/\\(.)/g, '$1')
    .replace(/\s+/g, ' ')
    .trim()
    .toLowerCase()
}

// 字符 bigram Dice 系数：统计相邻字符二元组（多重集）的重合度，用于容忍
// 「同一标题的轻微改写」（如 Docker 篇：title「…并启用管理界面与延时队列插件」、
// 正文 H1「…：管理界面与延时队列插件一步到位」）。归一化后实测约 0.83；
// 真正不同的标题（如「前言」/「写在前面」对长标题）为 0，因此阈值取 0.7。
// Character-bigram Dice coefficient (multiset overlap) of two normalized headings.
function bigramDice(a, b) {
  if (!a || !b) return 0
  if (a.length < 2 || b.length < 2) return a === b ? 1 : 0
  const countBigrams = (text) => {
    const counts = new Map()
    for (let i = 0; i < text.length - 1; i++) {
      const gram = text.slice(i, i + 2)
      counts.set(gram, (counts.get(gram) || 0) + 1)
    }
    return counts
  }
  const left = countBigrams(a)
  const right = countBigrams(b)
  let overlap = 0
  for (const [gram, count] of left) {
    const other = right.get(gram)
    if (other) overlap += Math.min(count, other)
  }
  return (2 * overlap) / (a.length - 1 + (b.length - 1))
}

// 相似标题判定仅用于「正文首个 H1 与 title」这一处比较，且双方归一化后
// 都至少 6 个字符才启用；短标题（如「前言」「写在前面」）只做精确匹配，避免误删。
const SIMILAR_TITLE_MIN_LENGTH = 6
const SIMILAR_TITLE_DICE = 0.7

/** 首个 H1 是否与文章标题重复：精确相等，或（长标题）高相似改写 */
function isDuplicateTitle(heading, target) {
  if (heading === target) return true
  if (heading.length < SIMILAR_TITLE_MIN_LENGTH || target.length < SIMILAR_TITLE_MIN_LENGTH) {
    return false
  }
  return bigramDice(heading, target) >= SIMILAR_TITLE_DICE
}

/**
 * 去掉正文开头与文章标题重复（或高相似改写）的一级标题（展示归一化，不改原文/数据库）。
 * 跳过 BOM 与空行后，仅当首个非空行是 ATX `# 标题` 且归一化文本等于 title、
 * 或双方都是长标题且字符 bigram Dice ≥ 0.7 时，移除该行及其后最多一个空行；
 * 其余内容逐字保留。
 * Only strips the leading duplicate/near-duplicate H1 (plus one following blank line);
 * body stays byte-identical.
 *
 * @param {string} markdown
 * @param {string} title
 * @returns {string}
 */
export function stripLeadingArticleTitle(markdown, title) {
  const source = String(markdown ?? '')
  const target = normalizeTitleText(title)
  if (!source || !target) return source

  // 跳过 BOM 与空行，定位首个非空行（保留原始索引，便于精确切片）
  let i = source.charCodeAt(0) === 0xfeff ? 1 : 0
  while (i < source.length) {
    const lineEnd = source.indexOf('\n', i)
    const end = lineEnd === -1 ? source.length : lineEnd
    if (source.slice(i, end).replace(/\r$/, '').trim() !== '') break
    i = lineEnd === -1 ? source.length : lineEnd + 1
  }
  if (i >= source.length) return source

  const lineEnd = source.indexOf('\n', i)
  const end = lineEnd === -1 ? source.length : lineEnd
  const firstLine = source.slice(i, end).replace(/\r$/, '')
  // 只认一级 ATX 标题（`##` 与无空格的 `#标题` 都不算）
  const heading = /^ {0,3}#(?:[ \t]+(.*?)(?:[ \t]+#+)?)?[ \t]*$/.exec(firstLine)
  if (!heading) return source
  const headingText = heading[1] || ''
  if (!isDuplicateTitle(normalizeTitleText(headingText), target)) return source

  // 移除标题行 + 其后最多一个空行
  let removeEnd = lineEnd === -1 ? source.length : lineEnd + 1
  if (removeEnd < source.length) {
    const nextEnd = source.indexOf('\n', removeEnd)
    const nextLine = (nextEnd === -1 ? source.slice(removeEnd) : source.slice(removeEnd, nextEnd)).replace(/\r$/, '')
    if (nextLine.trim() === '') {
      removeEnd = nextEnd === -1 ? source.length : nextEnd + 1
    }
  }
  return source.slice(0, i) + source.slice(removeEnd)
}

/** 将 [[...]] 双链转换为内联 HTML，供 marked 解析 */
function expandLinks(markdown) {
  return String(markdown || '').replace(LINK_RE, (_, type, slug, label) => {
    const display = (label || slug).trim()
    if (type === 'post') {
      return `<a class="blog-inline-ref" href="${ROUTER_BASE}/blog/${slug}">${display}</a>`
    }
    // wiki 与裸 slug 统一解析为公开知识库页面链接
    return `<a class="blog-inline-ref" href="${ROUTER_BASE}/wiki/${slug}">${display}</a>`
  })
}

/** 渲染 Markdown 为可安全插入的 HTML */
export function renderBlogMarkdown(markdown) {
  headingSeq = 0
  const html = marked.parse(expandLinks(markdown), { async: false })
  return DOMPurify.sanitize(html, {
    USE_PROFILES: { html: true },
    ADD_ATTR: ['target', 'rel', 'loading']
  })
}

/** 从已渲染 DOM 中提取目录（h1–h3） */
export function buildToc(root) {
  if (!root) return []
  return [...root.querySelectorAll('h1[id], h2[id], h3[id]')].map((el) => ({
    id: el.id,
    text: el.textContent || '',
    level: Number(el.tagName.slice(1))
  }))
}

/** 渲染 mermaid 图表（动态加载，失败时保留源码） */
let mermaidLoading = null
const loadMermaid = () => {
  if (!mermaidLoading) {
    mermaidLoading = import('mermaid').then(({ default: mermaid }) => {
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

async function renderMermaidBlocks(root) {
  const nodes = [...root.querySelectorAll('pre.blog-mermaid > code.language-mermaid')]
  if (!nodes.length) return
  try {
    const mermaid = await loadMermaid()
    for (const code of nodes) {
      const pre = code.parentElement
      if (!pre) continue
      try {
        const { svg } = await mermaid.render(`blog-mmd-${Date.now()}-${Math.random().toString(36).slice(2, 8)}`, code.textContent || '')
        const holder = document.createElement('div')
        holder.className = 'blog-mermaid-chart'
        holder.innerHTML = svg
        pre.replaceWith(holder)
      } catch (e) {
        console.error('[blogMarkdown] mermaid render failed:', e?.message || e)
      }
    }
  } catch {
    // mermaid 加载失败时保留源码块
  }
}

// 给代码块按行包裹 span，供 CSS counter/attr 显示行号；兼容跨行的 hljs span
export function addCodeLineNumbers(codeEl) {
  if (!codeEl || codeEl.querySelector('.blog-code-line')) return

  const lines = []
  const current = document.createElement('span')
  current.className = 'blog-code-line'
  lines.push(current)
  let currentParent = current
  // currentLine 必须随换行更新：行内 span 结束后要回到「当前行」而不是第一行，
  // 否则 `<span>SET</span> GLOBAL ...` 这类高亮片段会把后续文本全部挤回第一行（SQL 代码块踩过）
  let currentLine = current
  const openStack = []

  const startLine = () => {
    const line = document.createElement('span')
    line.className = 'blog-code-line'
    lines.push(line)
    currentLine = line
    let parent = line
    for (const item of openStack) {
      const clone = item.orig.cloneNode(false)
      parent.appendChild(clone)
      item.clone = clone
      parent = clone
    }
    return parent
  }

  const walk = (node) => {
    if (node.nodeType === Node.TEXT_NODE) {
      const parts = node.nodeValue.split('\n')
      for (let i = 0; i < parts.length; i++) {
        if (i > 0) currentParent = startLine()
        if (parts[i]) currentParent.appendChild(document.createTextNode(parts[i]))
      }
      return
    }
    if (node.nodeType !== Node.ELEMENT_NODE) return
    const clone = node.cloneNode(false)
    currentParent.appendChild(clone)
    openStack.push({ orig: node, clone })
    for (const child of [...node.childNodes]) walk(child)
    openStack.pop()
    currentParent = openStack.length ? openStack[openStack.length - 1].clone : currentLine
  }

  for (const child of [...codeEl.childNodes]) walk(child)

  // 代码块末尾通常带一个换行，避免多出一行空行号
  if (lines.length > 1 && lines[lines.length - 1].textContent === '') {
    lines.pop()
  }

  codeEl.innerHTML = ''
  lines.forEach((line, index) => {
    line.dataset.line = String(index + 1)
    codeEl.appendChild(line)
  })
}

function addCopyButtons(root) {
  root.querySelectorAll('.blog-code-block').forEach((block) => {
    if (block.querySelector('.blog-copy-btn')) return
    const button = document.createElement('button')
    button.type = 'button'
    button.className = 'blog-copy-btn'
    button.textContent = '复制'
    button.addEventListener('click', async () => {
      const code = block.querySelector('code')
      if (!code) return
      // 行号包裹后 textContent 会混入行号，复制时只取代码行
      const lineEls = code.querySelectorAll('.blog-code-line')
      const text = lineEls.length
        ? [...lineEls].map((line) => line.textContent).join('\n')
        : code.textContent || ''
      try {
        await navigator.clipboard.writeText(text)
        button.textContent = '已复制'
        setTimeout(() => { button.textContent = '复制' }, 1500)
      } catch {
        button.textContent = '复制失败'
        setTimeout(() => { button.textContent = '复制' }, 1500)
      }
    })
    // 优先放进标题栏，避免遮住语言标签
    const header = block.querySelector('.blog-code-header')
    ;(header || block).appendChild(button)
  })
}

// 绑定代码块折叠/展开
function bindCodeToggles(root) {
  root.querySelectorAll('.blog-code-toggle').forEach((toggle) => {
    if (toggle.dataset.bound === '1') return
    toggle.dataset.bound = '1'
    const toggleFn = (e) => {
      e?.stopPropagation?.()
      toggle.closest('pre')?.classList.toggle('is-collapsed')
    }
    toggle.addEventListener('click', toggleFn)
    toggle.addEventListener('keydown', (e) => {
      if (e.key === 'Enter' || e.key === ' ') {
        e.preventDefault()
        toggleFn(e)
      }
    })
  })
}

/** DOM 挂载后的增强：mermaid 图表与代码复制按钮 */
export async function enhanceBlogMarkdown(root) {
  if (!root) return
  root.querySelectorAll('.blog-code-block code').forEach(addCodeLineNumbers)
  addCopyButtons(root)
  bindCodeToggles(root)
  await renderMermaidBlocks(root)
}
