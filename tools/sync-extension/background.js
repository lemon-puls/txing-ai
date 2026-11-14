// Txing 博客 · 平台凭据同步
// 读取本地已登录平台的 Cookie，变化时推送到云端后台（接入令牌鉴权）。
// 安全：只勾选 cookies 权限，只发送凭据，不读取页面内容。

const PLATFORMS = [
  { key: 'csdn', domain: '.csdn.net' },
  { key: 'juejin', domain: '.juejin.cn' }
]
const ALARM = 'txing-sync-tick'
const MIN_INTERVAL_MS = 30 * 60 * 1000

async function getConfig() {
  const { backendUrl = '', token = '' } = await chrome.storage.local.get(['backendUrl', 'token'])
  return { backendUrl: String(backendUrl).trim().replace(/\/$/, ''), token: String(token).trim() }
}

async function buildCookieHeader(domain) {
  const cookies = await chrome.cookies.getAll({ domain })
  if (!cookies || !cookies.length) return ''
  return cookies.map((c) => `${c.name}=${c.value}`).join('; ')
}

async function hash(text) {
  const buf = await crypto.subtle.digest('SHA-256', new TextEncoder().encode(text))
  return Array.from(new Uint8Array(buf)).map((b) => b.toString(16).padStart(2, '0')).join('')
}

async function pushPlatform(platformKey, cookie) {
  const { backendUrl, token } = await getConfig()
  if (!backendUrl || !token || !cookie) return { ok: false, reason: 'missing-config-or-cookie' }
  const res = await fetch(`${backendUrl}/api/blog/sync/agent/credential`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', 'X-Sync-Token': token },
    body: JSON.stringify({ platform: platformKey, cookie })
  })
  const data = await res.json().catch(() => ({}))
  return { ok: res.ok && data.code === 0, status: res.status, msg: data.msg || '' }
}

async function syncAll({ force = false } = {}) {
  const { backendUrl, token } = await getConfig()
  if (!backendUrl || !token) return
  const state = (await chrome.storage.local.get('lastPush')).lastPush || {}
  const result = { ...state }
  for (const p of PLATFORMS) {
    const cookie = await buildCookieHeader(p.domain)
    if (!cookie) continue
    const digest = await hash(cookie)
    if (!force && state[p.key]?.digest === digest) continue
    try {
      const r = await pushPlatform(p.key, cookie)
      result[p.key] = {
        digest,
        at: Date.now(),
        ok: r.ok,
        msg: r.ok ? '' : r.msg || `HTTP ${r.status || 'n/a'}`
      }
      if (!r.ok) console.warn('[txing] push failed', p.key, r.msg)
    } catch (e) {
      result[p.key] = { digest: state[p.key]?.digest || '', at: Date.now(), ok: false, msg: String(e) }
    }
  }
  await chrome.storage.local.set({ lastPush: result })
}

chrome.runtime.onInstalled.addListener(() => {
  chrome.alarms.create(ALARM, { periodInMinutes: 30 })
  syncAll({ force: true })
})

chrome.runtime.onStartup.addListener(() => {
  chrome.alarms.create(ALARM, { periodInMinutes: 30 })
  syncAll()
})

chrome.alarms.onAlarm.addListener((alarm) => {
  if (alarm.name === ALARM) syncAll({ force: true })
})

// Cookie 变化即时同步（防抖 10 秒，避免登录过程中频繁请求）
let debounceTimer = null
chrome.cookies.onChanged.addListener(() => {
  clearTimeout(debounceTimer)
  debounceTimer = setTimeout(() => syncAll(), 10 * 1000)
})

chrome.runtime.onMessage.addListener((msg, _sender, sendResponse) => {
  if (msg?.type === 'sync-now') {
    syncAll({ force: true }).then(() => sendResponse({ ok: true }))
    return true
  }
  if (msg?.type === 'status') {
    chrome.storage.local.get(['lastPush', 'backendUrl', 'token']).then((s) =>
      sendResponse({
        configured: Boolean(s.backendUrl && s.token),
        lastPush: s.lastPush || {}
      })
    )
    return true
  }
  return false
})
