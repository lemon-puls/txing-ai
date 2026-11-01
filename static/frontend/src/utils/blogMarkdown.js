import { marked } from 'marked'
import DOMPurify from 'dompurify'
import hljs from 'highlight.js'

// 博客 Markdown 渲染：
// - GFM + 中文友好的换行
// - [[wiki:slug|文字]] / [[post:slug|文字]] / [[slug]] 双链
// - highlight.js 代码高亮
// - mermaid / 代码复制按钮在 DOM 挂载后增强
// - 输出统一经 DOMPurify 清洗

const LINK_RE = /\[\[(?:([a-z]+):)?([0-9a-z][0-9a-z-]*)(?:\|([^\]]*))?\]\]/g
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
    return `<div class="blog-code-block">${label}<pre><code class="hljs${language ? ` language-${escapeHtml(language)}` : ''}">${highlighted}</code></pre></div>`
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
    // wiki 与裸 slug 统一解析为知识库引用（公开 wiki 页面尚未开放，先渲染为 chip）
    return `<span class="blog-inline-ref blog-wiki-ref" data-slug="${slug}">${display}</span>`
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
      try {
        await navigator.clipboard.writeText(code.textContent || '')
        button.textContent = '已复制'
        setTimeout(() => { button.textContent = '复制' }, 1500)
      } catch {
        button.textContent = '复制失败'
        setTimeout(() => { button.textContent = '复制' }, 1500)
      }
    })
    block.appendChild(button)
  })
}

/** DOM 挂载后的增强：mermaid 图表与代码复制按钮 */
export async function enhanceBlogMarkdown(root) {
  if (!root) return
  addCopyButtons(root)
  await renderMermaidBlocks(root)
}
