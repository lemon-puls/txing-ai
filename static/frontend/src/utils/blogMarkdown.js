import { marked } from 'marked'
import DOMPurify from 'dompurify'
import hljs from 'highlight.js'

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
  let current = document.createElement('span')
  current.className = 'blog-code-line'
  lines.push(current)
  let currentParent = current
  const openStack = []

  const startLine = () => {
    const line = document.createElement('span')
    line.className = 'blog-code-line'
    lines.push(line)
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
    currentParent = openStack.length ? openStack[openStack.length - 1].clone : current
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
