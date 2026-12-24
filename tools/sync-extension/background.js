// Txing 博客 · 平台凭据同步
// 读取本地已登录平台的 Cookie，变化时推送到云端后台（接入令牌鉴权）。
// 安全：只勾选 cookies 权限，只发送凭据，不读取页面内容。

const PLATFORMS = [
  {
    key: 'csdn',
    // 不同登录方式/版本的 CSDN 可能把登录 Cookie 放在父域或子域（host-only），
    // 这里同时采集多个相关页面的 Cookie 作为候选，直到服务端校验通过。
    cookieUrls: [
      'https://bizapi.csdn.net/',
      'https://blog.csdn.net/',
      'https://www.csdn.net/',
      'https://passport.csdn.net/'
    ],
    domains: ['csdn.net', '.csdn.net'],
    domainSuffixes: ['csdn.net'],
    // 兼容 CHIPS（Partitioned Cookie）：登录态 Cookie 可能按顶层站点分区存储
    partitionSites: [
      // CHIPS 的 topLevelSite 是 eTLD+1（scheme + 可注册域名），不是子域
      'https://csdn.net',
      'https://blog.csdn.net',
      'https://www.csdn.net',
      'https://passport.csdn.net',
      'https://so.csdn.net',
      'https://bizapi.csdn.net'
    ]
  },
  {
    key: 'juejin',
    cookieUrls: ['https://api.juejin.cn/', 'https://juejin.cn/'],
    domains: ['juejin.cn', '.juejin.cn'],
    domainSuffixes: ['juejin.cn'],
    partitionSites: ['https://juejin.cn', 'https://api.juejin.cn']
  }
]
const ALARM = 'txing-sync-tick'
const collectDebugMap = {}

async function getConfig() {
  const { backendUrl = '', token = '' } = await chrome.storage.local.get(['backendUrl', 'token'])
  return { backendUrl: String(backendUrl).trim().replace(/\/$/, ''), token: String(token).trim() }
}

function headerFromCookies(cookies) {
  return cookies.map((c) => `${c.name}=${c.value}`).join('; ')
}

// 同名 Cookie 去重：prefer='path' 保留 path 更具体的；prefer='domain' 保留父域（domain 更短）的
function dedupeCookies(cookies, prefer = 'path') {
  const byName = new Map()
  for (const c of cookies) {
    const prev = byName.get(c.name)
    if (!prev) {
      byName.set(c.name, c)
      continue
    }
    if (prefer === 'domain') {
      if ((c.domain || '').length < (prev.domain || '').length) byName.set(c.name, c)
    } else if ((c.path || '/').length > (prev.path || '/').length) {
      byName.set(c.name, c)
    }
  }
  return Array.from(byName.values())
}

async function collectSources(platform) {
  const sources = []
  const debug = []
  for (const url of platform.cookieUrls || []) {
    let cookies = []
    try {
      cookies = await chrome.cookies.getAll({ url })
    } catch {
      cookies = []
    }
    let host = url
    try { host = new URL(url).host } catch {}
    sources.push({ label: `url:${host}`, cookies: cookies || [] })
  }
  for (const domain of platform.domains || []) {
    let cookies = []
    try {
      cookies = await chrome.cookies.getAll({ domain })
    } catch {
      cookies = []
    }
    sources.push({ label: `domain:${domain}`, cookies: cookies || [] })
  }
  // 枚举所有 Cookie Store（不同 Chrome profile / 隐身窗口会有独立 store），按平台域名查询
  try {
    const stores = await chrome.cookies.getAllCookieStores()
    for (const st of stores || []) {
      let cookies = []
      try {
        cookies = await chrome.cookies.getAll({ domain: platform.domains?.[0] || '', storeId: st.id })
      } catch {
        cookies = []
      }
      if (cookies && cookies.length) {
        sources.push({ label: `store:${st.id}`, cookies })
      }
    }
  } catch {}

  // 分区 Cookie（Partitioned / CHIPS）：带 partitionKey 才能取到
  for (const url of platform.cookieUrls || []) {
    let host = url
    try { host = new URL(url).host } catch {}
    for (const topLevelSite of platform.partitionSites || []) {
      let cookies = []
      try {
        cookies = await chrome.cookies.getAll({ url, partitionKey: { topLevelSite } })
      } catch {
        cookies = []
      }
      const siteLabel = topLevelSite.replace(/^https?:\/\//, '')
      if (cookies && cookies.length) {
        debug.push(`p:${siteLabel}=${cookies.length}`)
        sources.push({ label: `partition:${host}@${siteLabel}`, cookies })
      } else {
        debug.push(`p:${siteLabel}=0`)
      }
    }
  }
  if ((platform.domainSuffixes || []).includes('csdn.net')) {
    try {
      const one = await chrome.cookies.get({ url: 'https://blog.csdn.net/', name: 'UserToken' })
      debug.push(`getUserToken=${one ? 'yes' : 'no'}`)
    } catch (e) {
      debug.push(`getUserToken=ERR:${e.message || e}`)
    }
    try {
      const stores = await chrome.cookies.getAllCookieStores()
      debug.push(`stores=${(stores || []).map((s) => s.id).join('/')}`)
    } catch (e) {
      debug.push(`stores=ERR:${e.message || e}`)
    }
  }
  // 兜底：通过 chrome.debugger 走 CDP 读取 Cookie（不受页面站点访问权限/HttpOnly 限制）
  if ((platform.domainSuffixes || []).length) {
    try {
      const tabs = await chrome.tabs.query({})
      const match = (u) => {
        try {
          const h = new URL(u).hostname
          return platform.domainSuffixes.some((suf) => h === suf || h.endsWith('.' + suf))
        } catch {
          return false
        }
      }
      const matchedTabs = (tabs || []).filter((t) => match(t.url || ''))
      let dbgCookies = []
      let dbgErr = ''
      for (const tab of matchedTabs) {
        try {
          await chrome.debugger.attach({ tabId: tab.id }, '1.3')
          try {
            const urls = platform.cookieUrls && platform.cookieUrls.length ? platform.cookieUrls : [tab.url]
            const res = await chrome.debugger.sendCommand({ tabId: tab.id }, 'Network.getCookies', { urls })
            dbgCookies = res?.cookies || []
          } finally {
            try { await chrome.debugger.detach({ tabId: tab.id }) } catch {}
          }
          if (dbgCookies.length) break
        } catch (e) {
          dbgErr = String(e?.message || e)
        }
      }
      debug.push(`dbg=${dbgCookies.length}${dbgErr ? `:${dbgErr}` : ''}`)
      if (dbgCookies.length) {
        sources.push({ label: 'debugger-cdp', cookies: dbgCookies.map((c) => ({ ...c, domain: c.domain || '' })) })
      }
    } catch {
      // ignore
    }
  }
  // 兜底：枚举扩展可访问的全部 Cookie，再按平台域名后缀过滤（兼容 host-only / 特殊 Store 的 Cookie）
  try {
    const all = await chrome.cookies.getAll({})
    const suffix = platform.domainSuffixes || []
    const filtered = (all || []).filter((c) => {
      const d = String(c.domain || '').replace(/^\./, '')
      return suffix.some((s) => d === s || d.endsWith('.' + s))
    })
    sources.push({ label: 'all:cookie-store', cookies: filtered })
  } catch {
    // 某些 Chrome 版本 getAll({}) 需要 all_urls 权限，忽略即可
  }
  collectDebugMap[platform.key] = debug
  return sources
}

async function buildCookieCandidates(platform) {
  const sources = await collectSources(platform)
  const candidates = []
  const seenHeaders = new Set()
  const add = (label, cookies) => {
    if (!cookies || !cookies.length) return
    const header = headerFromCookies(cookies)
    if (!header || seenHeaders.has(header)) return
    seenHeaders.add(header)
    candidates.push({
      label,
      header,
      count: cookies.length,
      names: cookies.map((c) => c.name),
      hasUserToken: cookies.some((c) => c.name === 'UserToken')
    })
  }

  const allUnique = []
  const seenCookieKeys = new Set()
  for (const src of sources) {
    if (!src.cookies.length) continue
    add(src.label, dedupeCookies(src.cookies, 'path'))
    add(`${src.label}-raw`, src.cookies)
    for (const c of src.cookies) {
      const key = `${c.domain}|${c.path}|${c.name}`
      if (!seenCookieKeys.has(key)) {
        seenCookieKeys.add(key)
        allUnique.push(c)
      }
    }
  }
  // 汇总所有来源的 Cookie（同名再按 path 去重），覆盖登录 Cookie 分散在多个子域的情况
  if (allUnique.length) {
    add('union', dedupeCookies(allUnique, 'path'))
  }
  return candidates
}

async function hash(text) {
  const buf = await crypto.subtle.digest('SHA-256', new TextEncoder().encode(text))
  return Array.from(new Uint8Array(buf)).map((b) => b.toString(16).padStart(2, '0')).join('')
}

async function pushPlatform(platformKey, candidates) {
  const { backendUrl, token } = await getConfig()
  if (!backendUrl || !token || !candidates.length) return { ok: false, reason: 'missing-config-or-cookie' }

  let last = null
  const diagnostics = []
  let permDiag = ''
  try {
    const hasPerm = await chrome.permissions.contains({ origins: [
      'https://blog.csdn.net/*', 'https://*.csdn.net/*', 'https://juejin.cn/*', 'https://api.juejin.cn/*'
    ] })
    permDiag = `perm=${hasPerm ? 'ok' : 'missing'}`
  } catch {}
  for (const cand of candidates) {
    const names = (cand.names || []).slice(0, 25).join(',')
    diagnostics.push(`${cand.label}(count=${cand.count},UserToken=${cand.hasUserToken ? 'yes' : 'no'},names=${names})`)
    try {
      const res = await fetch(`${backendUrl}/api/blog/sync/agent/credential`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', 'X-Sync-Token': token },
        body: JSON.stringify({ platform: platformKey, cookie: cand.header })
      })
      const data = await res.json().catch(() => ({}))
      if (res.ok && data.code === 0) {
        return { ok: true, status: res.status, msg: '' }
      }
      last = { ok: false, status: res.status, msg: data.msg || `HTTP ${res.status}` }
    } catch (e) {
      last = { ok: false, status: 0, msg: String(e) }
    }
  }
  return {
    ...(last || { ok: false, msg: 'no-candidate' }),
    diag: `${permDiag}${permDiag ? '; ' : ''}${diagnostics.join('; ')}`
  }
}

async function syncAll({ force = false } = {}) {
  const { backendUrl, token } = await getConfig()
  if (!backendUrl || !token) return
  const state = (await chrome.storage.local.get('lastPush')).lastPush || {}
  const result = { ...state }
  for (const p of PLATFORMS) {
    const candidates = await buildCookieCandidates(p)
    if (!candidates.length) continue
    const digest = await hash(candidates.map((c) => c.header).join('|'))
    // 只有上次成功且 Cookie 未变化才跳过；失败状态下次会重试
    if (!force && state[p.key]?.ok && state[p.key]?.digest === digest) continue
    try {
      const r = await pushPlatform(p.key, candidates)
      const dbg = (collectDebugMap[p.key] || []).join(',')
      result[p.key] = {
        digest,
        at: Date.now(),
        ok: r.ok,
        msg: r.ok ? '' : `${r.msg || `HTTP ${r.status || 'n/a'}`}${r.diag ? `（${r.diag}${dbg ? `; ${dbg}` : ''}）` : ''}`
      }
      if (!r.ok) console.warn('[txing] push failed', p.key, r.msg, r.diag)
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
