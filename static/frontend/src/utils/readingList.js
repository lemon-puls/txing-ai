// 阅读历史 + 稍后再读：只存本机 localStorage，不上报、不跨设备。
// 隐私：仅保存 slug 与标题等公开信息；清除入口在首页「我的阅读」区块。
// Reading history & read-later list, stored locally only (no network, no account).

const HISTORY_KEY = 'blog_reading_history'
const SAVED_KEY = 'blog_read_later'
const HISTORY_LIMIT = 30
const SAVED_LIMIT = 50

// localStorage 在隐私模式/禁用站点数据时会抛错，全部读写包 try/catch
function readList(key) {
  try {
    const raw = localStorage.getItem(key)
    const parsed = raw ? JSON.parse(raw) : []
    return Array.isArray(parsed) ? parsed : []
  } catch {
    return []
  }
}

function writeList(key, list) {
  try {
    localStorage.setItem(key, JSON.stringify(list))
    return true
  } catch {
    return false
  }
}

// 写入成功后广播变更：悬浮入口（角标/面板）无需轮询即可实时刷新
function notifyChange() {
  try {
    window.dispatchEvent(new CustomEvent('blog:reading-changed'))
  } catch {
    // 事件失败不影响存储结果
  }
}

/** 阅读历史（最近在读在前） */
export function listHistory() {
  return readList(HISTORY_KEY).filter((item) => item && item.slug)
}

/**
 * 记录一次阅读进度；进度相同时只刷新时间，避免滚动反复写盘
 * @param {{slug:string,title:string,progress?:number}} entry
 */
export function recordHistory({ slug, title, progress = 0 }) {
  if (!slug) return
  const list = listHistory()
  const idx = list.findIndex((item) => item.slug === slug)
  const next = {
    slug,
    title: title || (idx >= 0 ? list[idx].title : slug),
    // 进度只增不减：往回滚动不应让「继续阅读」退回开头
    progress: Math.max(Number(progress) || 0, idx >= 0 ? Number(list[idx].progress) || 0 : 0),
    updatedAt: Date.now()
  }
  if (idx >= 0) list.splice(idx, 1)
  list.unshift(next)
  writeList(HISTORY_KEY, list.slice(0, HISTORY_LIMIT))
  notifyChange()
}

export function removeHistory(slug) {
  writeList(
    HISTORY_KEY,
    listHistory().filter((item) => item.slug !== slug)
  )
  notifyChange()
}

export function clearHistory() {
  writeList(HISTORY_KEY, [])
  notifyChange()
}

/** 稍后再读列表（最近添加在前） */
export function listSaved() {
  return readList(SAVED_KEY).filter((item) => item && item.slug)
}

export function isSaved(slug) {
  return listSaved().some((item) => item.slug === slug)
}

/**
 * 切换稍后再读；返回切换后的状态
 * @returns {boolean} true = 已加入
 */
export function toggleSaved({ slug, title }) {
  if (!slug) return false
  const list = listSaved()
  const idx = list.findIndex((item) => item.slug === slug)
  if (idx >= 0) {
    list.splice(idx, 1)
    writeList(SAVED_KEY, list)
    notifyChange()
    return false
  }
  list.unshift({ slug, title: title || slug, addedAt: Date.now() })
  writeList(SAVED_KEY, list.slice(0, SAVED_LIMIT))
  notifyChange()
  return true
}

export function removeSaved(slug) {
  writeList(
    SAVED_KEY,
    listSaved().filter((item) => item.slug !== slug)
  )
  notifyChange()
}
