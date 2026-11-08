// 轻量 <head> 管理：description / canonical / Open Graph / JSON-LD。
// 说明：SPA 由客户端注入，主要服务会执行 JS 的搜索引擎；社交平台的分享卡片
// 需要服务端渲染，这里注入的 og:* 对它们不可见。

const MARK = 'data-seo-owner'

function metaEl(attr, key) {
  return document.head.querySelector(`meta[${attr}="${key}"]`)
}

function upsertMeta(attr, key, content) {
  if (!content) return
  let el = metaEl(attr, key)
  if (!el) {
    el = document.createElement('meta')
    el.setAttribute(attr, key)
    el.setAttribute(MARK, '')
    document.head.appendChild(el)
  }
  el.setAttribute('content', content)
}

function upsertLink(rel, href) {
  if (!href) return
  let el = document.head.querySelector(`link[rel="${rel}"]`)
  if (!el) {
    el = document.createElement('link')
    el.setAttribute('rel', rel)
    el.setAttribute(MARK, '')
    document.head.appendChild(el)
  }
  el.setAttribute('href', href)
}

function upsertJsonLd(data) {
  const existing = document.getElementById('seo-jsonld')
  if (!data) {
    existing?.remove()
    return
  }
  const el = existing || document.createElement('script')
  if (!existing) {
    el.type = 'application/ld+json'
    el.id = 'seo-jsonld'
    el.setAttribute(MARK, '')
    document.head.appendChild(el)
  }
  el.textContent = JSON.stringify(data)
}

export function applySeo({ title, description, canonical, image, type = 'website', jsonLd } = {}) {
  if (title) document.title = title
  if (description) upsertMeta('name', 'description', description)
  if (canonical) upsertLink('canonical', canonical)
  if (title) upsertMeta('property', 'og:title', title)
  if (description) upsertMeta('property', 'og:description', description)
  if (image) upsertMeta('property', 'og:image', absoluteUrl(image))
  upsertMeta('property', 'og:type', type)
  if (canonical) upsertMeta('property', 'og:url', canonical)
  upsertJsonLd(jsonLd)
}

// 清除本工具注入的标签；页面卸载时调用，避免带到没有 SEO 的页面
export function clearSeo() {
  document.querySelectorAll(`[${MARK}]`).forEach((el) => el.remove())
  document.getElementById('seo-jsonld')?.remove()
}

export function absoluteUrl(path) {
  if (!path) return ''
  if (path.startsWith('http')) return path
  return `${window.location.origin}${path}`
}

// 文章结构化数据（BlogPosting / Article）
export function articleJsonLd({
  type = 'BlogPosting',
  title,
  description,
  image,
  publishedAt,
  updatedAt,
  url
}) {
  const data = {
    '@context': 'https://schema.org',
    '@type': type,
    headline: title,
    url,
    mainEntityOfPage: { '@type': 'WebPage', '@id': url },
    author: { '@type': 'Person', name: 'Txing AI' },
    publisher: { '@type': 'Organization', name: 'Txing AI' }
  }
  if (description) data.description = description
  if (image) data.image = [image.startsWith('http') ? image : absoluteUrl(image)]
  if (publishedAt) data.datePublished = publishedAt
  if (updatedAt) data.dateModified = updatedAt
  return data
}
