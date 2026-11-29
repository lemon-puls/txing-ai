// 热点开源项目收藏：只存本机 localStorage，不上报、不跨设备。
// 与 readingList 同模式：读写 try/catch、变更后广播事件供悬浮入口刷新。
// Starred hotspot projects, stored locally only (no network, no account).

const STARRED_KEY = 'blog_hotspot_starred'
const STARRED_LIMIT = 100

function readList() {
  try {
    const raw = localStorage.getItem(STARRED_KEY)
    const parsed = raw ? JSON.parse(raw) : []
    return Array.isArray(parsed) ? parsed : []
  } catch {
    return []
  }
}

function writeList(list) {
  try {
    localStorage.setItem(STARRED_KEY, JSON.stringify(list))
    return true
  } catch {
    return false
  }
}

function notifyChange() {
  try {
    window.dispatchEvent(new CustomEvent('hotspot:starred-changed'))
  } catch {
    // 事件失败不影响存储结果
  }
}

function normalize(project) {
  return {
    // URL 是收藏主键（热点条目的稳定标识）
    url: String(project.url || ''),
    title: String(project.title || ''),
    cnName: String(project.cnName || ''),
    stars: Number(project.stars) || 0,
    starsToday: Number(project.starsToday) || 0,
    language: String(project.language || ''),
    tags: Array.isArray(project.tags) ? project.tags.slice(0, 3) : [],
    heat: Number(project.heat) || 0,
    articleSlug: String(project.articleSlug || ''),
    anchor: String(project.anchor || ''),
    date: String(project.date || ''),
    starredAt: Date.now()
  }
}

/** 收藏列表（最近收藏在前） */
export function listStarred() {
  return readList().filter((item) => item && item.url)
}

/** 是否已收藏 */
export function isStarred(url) {
  return readList().some((item) => item.url === url)
}

/** 收藏 / 取消收藏；返回收藏后的状态 */
export function toggleStarred(project) {
  if (!project?.url) return false
  const list = readList()
  const idx = list.findIndex((item) => item.url === project.url)
  let starred
  if (idx >= 0) {
    list.splice(idx, 1)
    starred = false
  } else {
    list.unshift(normalize(project))
    if (list.length > STARRED_LIMIT) list.length = STARRED_LIMIT
    starred = true
  }
  writeList(list)
  notifyChange()
  return starred
}

/** 取消收藏 */
export function removeStarred(url) {
  const list = readList()
  const idx = list.findIndex((item) => item.url === url)
  if (idx < 0) return
  list.splice(idx, 1)
  writeList(list)
  notifyChange()
}

/** 清空收藏 */
export function clearStarred() {
  writeList([])
  notifyChange()
}
