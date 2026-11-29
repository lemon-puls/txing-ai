import apiClient from './config'
import authService from './auth'

// 博客 API 封装（后端 OpenAPI 客户端尚未重新生成，先手工包装；
// 与 generated 客户端共用同一 apiClient，自动附带 Authorization 与 401 刷新逻辑）

const call = async (path, method, { query, body, headers, silent } = {}) => {
  const res = await apiClient.callApi(
    path, method,
    {}, query || {}, headers || {}, {}, body || null,
    [], ['application/json'], ['application/json'], Object, null,
    // 第 13 参数：silent=true 时非 401 失败不弹全局 toast（由调用方降级处理）
    // 13th arg: silent=true suppresses the global non-401 error toast
    silent ? { silent: true } : undefined
  )
  if (res && typeof res === 'object' && 'data' in res && 'response' in res) {
    return res.data ?? {}
  }
  return res
}

/**
 * 通用博客 SSE 请求（公开接口）
 * 返回 AbortController；调用方可通过 signal 中止。
 */
async function postSSE(path, payload, { headers, onMessage, onError, onComplete } = {}) {
  const controller = new AbortController()
  const allHeaders = {
    'Content-Type': 'application/json',
    Accept: 'text/event-stream',
    ...(headers || {})
  }
  // 可选登录态：超管问答跳过限流；匿名/过期 token 后端会忽略
  try {
    const token = localStorage.getItem('token')
    if (token && !allHeaders.Authorization) allHeaders.Authorization = `Bearer ${token}`
  } catch {
    // localStorage 不可用时按匿名处理
  }

  try {
    const response = await fetch(path, {
      method: 'POST',
      headers: allHeaders,
      body: JSON.stringify(payload),
      signal: controller.signal
    })
    const contentType = response.headers.get('content-type') || ''
    if (!contentType.includes('text/event-stream')) {
      // 401 = token 过期：走公共刷新流程后重试一次（仅首次请求时处理）
      if (response.status === 401 && !payload.__retried) {
        const retry = (newToken) =>
          postSSE(path, { ...payload, __retried: true }, {
            headers: { ...headers, Authorization: `Bearer ${newToken}` },
            onMessage, onError, onComplete
          })
        try {
          return await authService.handle401Error(
            { status: 401 }, path,
            apiClient.callApi.bind(apiClient, '/api/user/refresh', 'POST'),
            retry, onError
          )
        } catch (e) {
          onError?.(e)
          return controller
        }
      }
      const data = await response.json().catch(() => ({}))
      throw new Error(data.msg || `请求失败（HTTP ${response.status}）`)
    }
    if (!response.body) throw new Error('当前浏览器不支持流式响应')

    const reader = response.body.getReader()
    const decoder = new TextDecoder()
    let buffer = ''

    const handleFrame = (frame) => {
      const line = frame.split('\n').find((l) => l.startsWith('data:'))
      if (!line) return
      try {
        onMessage?.(JSON.parse(line.slice(5).trim()))
      } catch (e) {
        console.error('[blog] invalid SSE frame', e)
      }
    }

    const pump = ({ done, value }) => {
      if (done) {
        if (buffer.trim()) handleFrame(buffer.trim())
        onComplete?.()
        return
      }
      buffer += decoder.decode(value, { stream: true })
      const frames = buffer.split('\n\n')
      buffer = frames.pop() || ''
      frames.forEach(handleFrame)
      reader.read().then(pump).catch((e) => onError?.(e))
    }
    reader.read().then(pump).catch((e) => onError?.(e))
  } catch (e) {
    if (e?.name !== 'AbortError') onError?.(e)
  }
  return controller
}

/** 单篇文章阅读伴侣 */
export function askCompanion(slug, payload, { accessToken, onMessage, onError, onComplete } = {}) {
  return postSSE(`/api/blog/articles/${encodeURIComponent(slug)}/qa`, payload, {
    headers: accessToken ? { 'X-Blog-Access': accessToken } : {},
    onMessage,
    onError,
    onComplete
  })
}

/** 博客 + 知识库联合问答 */
export function askBlog(payload, options = {}) {
  return postSSE('/api/blog/ask', payload, options)
}

export default {
  // --- 公开接口 ---
  list: (params = {}, { silent = false } = {}) => call('/api/blog/articles', 'GET', { query: params, silent }),
  get: (slug, accessToken) => call(`/api/blog/articles/${encodeURIComponent(slug)}`, 'GET', {
    headers: accessToken ? { 'X-Blog-Access': accessToken } : {}
  }),
  access: (slug, password) => call(`/api/blog/articles/${encodeURIComponent(slug)}/access`, 'POST', {
    body: { password }
  }),
  recordView: (slug, accessToken) => call(`/api/blog/articles/${encodeURIComponent(slug)}/view`, 'POST', {
    headers: accessToken ? { 'X-Blog-Access': accessToken } : {}
  }),
  tags: () => call('/api/blog/tags', 'GET'),
  themes: () => call('/api/blog/themes', 'GET'),
  series: () => call('/api/blog/series', 'GET'),
  archive: () => call('/api/blog/archive', 'GET'),
  // 推荐阅读：精选优先 → 同标签/同系列 → 最新；exclude 排除当前文章
  recommendations: (params = {}, { silent = false } = {}) =>
    call('/api/blog/recommendations', 'GET', { query: params, silent }),

  // --- 技术热点（docs/hotspot_design.md 第 7 节契约） ---
  // 公开条目列表：{tab, domain, keyword, cursor(YYYY-MM-DD), limit} → {items, nextCursor, hasMore}
  getHotspotList: (params = {}, { silent = false } = {}) =>
    call('/api/blog/hotspot', 'GET', { query: params, silent }),
  // 公开元数据：enabled 领域 [{key, name}]（领域中文名以此为准，不前端硬编码）
  getHotspotMeta: ({ silent = false } = {}) =>
    call('/api/blog/hotspot/meta', 'GET', { silent }),
  // 管理端：读配置（providerKeySet:bool，绝不回传 key）
  getHotspotSettings: () => call('/api/admin/blog/hotspot/settings', 'GET'),
  // 管理端：保存配置；providerKey 非空才更新密钥（调用方决定是否携带）
  saveHotspotSettings: (data) => call('/api/admin/blog/hotspot/settings', 'PUT', { body: data }),
  // 管理端：立即生成今日（异步）→ {runId}
  runHotspotNow: () => call('/api/admin/blog/hotspot/run', 'POST'),
  // 管理端：运行记录分页（含 estCostYuan）
  listHotspotRuns: (params = {}) => call('/api/admin/blog/hotspot/runs', 'GET', { query: params }),
  // 管理端：条目分页（含已归档）{page, pageSize, domain, kind, status}
  listHotspotItems: (params = {}) => call('/api/admin/blog/hotspot/items', 'GET', { query: params }),
  // 管理端：{todayStatus, lastStatus, running}（菜单红点 / 轮询用；silent 避免布局层弹 toast）
  getHotspotStatus: ({ silent = false } = {}) =>
    call('/api/admin/blog/hotspot/status', 'GET', { silent }),

  // --- 管理端 ---
  adminList: (params = {}) => call('/api/admin/blog/articles', 'GET', { query: params }),
  adminGet: (id) => call(`/api/admin/blog/articles/${id}`, 'GET'),
  create: (data) => call('/api/admin/blog/articles', 'POST', { body: data }),
  update: (id, data) => call(`/api/admin/blog/articles/${id}`, 'PUT', { body: data }),
  remove: (id) => call(`/api/admin/blog/articles/${id}`, 'DELETE'),
  aiSummary: (title, contentMd) => call('/api/admin/blog/ai/summary', 'POST', { body: { title, contentMd } }),
  aiTags: (title, contentMd) => call('/api/admin/blog/ai/tags', 'POST', { body: { title, contentMd } }),
  aiTitles: (contentMd) => call('/api/admin/blog/ai/titles', 'POST', { body: { contentMd } }),
  aiPolish: (text) => call('/api/admin/blog/ai/polish', 'POST', { body: { text } }),
  aiRewrite: (payload) => call('/api/admin/blog/ai/rewrite', 'POST', { body: payload }),
  aiProofread: (title, contentMd) => call('/api/admin/blog/ai/proofread', 'POST', { body: { title, contentMd } }),
  aiTheme: (payload) => call('/api/admin/blog/themes/ai', 'POST', { body: payload }),
  aiImagePlan: (payload) => call('/api/admin/blog/ai/image/plan', 'POST', { body: payload }),
  aiImageGenerate: (payload) => call('/api/admin/blog/ai/image/generate', 'POST', { body: payload }),
  aiImageQuota: () => call('/api/admin/blog/ai/image/quota', 'GET'),
  aiImages: (articleId, limit = 30) => call('/api/admin/blog/ai/images', 'GET', { query: { articleId, limit } }),
  aiImageRegenerate: (id) => call(`/api/admin/blog/ai/images/${id}/regenerate`, 'POST'),
  aiDraftFromWiki: (pageIds) => call('/api/admin/blog/ai/draft-from-wiki', 'POST', { body: { pageIds } }),

  // --- 多平台同步 ---
  syncPlatforms: () => call('/api/admin/blog/sync/platforms', 'GET'),
  issueSyncAgentToken: (label) => call('/api/admin/blog/sync/agent-tokens', 'POST', { body: { label } }),
  listSyncAgentTokens: () => call('/api/admin/blog/sync/agent-tokens', 'GET'),
  revokeSyncAgentToken: (id) => call(`/api/admin/blog/sync/agent-tokens/${id}`, 'DELETE'),
  saveSyncCredential: (platform, cookie) =>
    call(`/api/admin/blog/sync/platforms/${platform}/credential`, 'PUT', { body: { cookie } }),
  deleteSyncCredential: (platform) =>
    call(`/api/admin/blog/sync/platforms/${platform}/credential`, 'DELETE'),
  verifySyncCredential: (platform, cookie) =>
    call(`/api/admin/blog/sync/platforms/${platform}/verify`, 'POST', { body: { cookie } }),
  syncSearchTags: (platform, keyword = '') =>
    call(`/api/admin/blog/sync/platforms/${platform}/tags`, 'GET', { query: { keyword } }),
  syncTaxonomy: (platform) => call(`/api/admin/blog/sync/platforms/${platform}/taxonomy`, 'GET'),
  syncPlatformArticles: (platform, params = {}) =>
    call(`/api/admin/blog/sync/platforms/${platform}/articles`, 'GET', { query: params }),
  syncPlatformDashboard: (platform, params = {}) =>
    call(`/api/admin/blog/sync/platforms/${platform}/dashboard`, 'GET', { query: params }),
  syncArticleMetrics: (payload) => call('/api/admin/blog/sync/articles/metrics', 'POST', { body: payload }),
  syncBulkPush: (payload) => call('/api/admin/blog/sync/articles/bulk', 'POST', { body: payload }),
  syncImportArticles: (platform, payload) =>
    call(`/api/admin/blog/sync/platforms/${platform}/import`, 'POST', { body: payload }),
  syncArticleStatus: (articleId) => call(`/api/admin/blog/sync/articles/${articleId}`, 'GET'),
  pushArticleSync: (articleId, platform, payload = {}) =>
    call(`/api/admin/blog/sync/articles/${articleId}/${platform}`, 'POST', { body: payload }),

  publish: (id) => call(`/api/admin/blog/articles/${id}/publish`, 'POST'),
  unpublish: (id) => call(`/api/admin/blog/articles/${id}/unpublish`, 'POST'),
  ingestWiki: (id) => call(`/api/admin/blog/articles/${id}/ingest-wiki`, 'POST'),
  byWiki: (slug) => call(`/api/blog/by-wiki/${encodeURIComponent(slug)}`, 'GET'),
  versions: (id) => call(`/api/admin/blog/articles/${id}/versions`, 'GET'),
  versionDetail: (id, versionId) => call(`/api/admin/blog/articles/${id}/versions/${versionId}`, 'GET'),
  restoreVersion: (id, versionId) => call(`/api/admin/blog/articles/${id}/versions/${versionId}/restore`, 'POST'),

  // --- 系列 ---
  adminSeries: () => call('/api/admin/blog/series', 'GET'),
  adminSeriesArticles: (id) => call(`/api/admin/blog/series/${id}/articles`, 'GET'),
  reorderSeriesArticles: (id, ids) => call(`/api/admin/blog/series/${id}/order`, 'PUT', { body: { ids } }),
  createSeries: (data) => call('/api/admin/blog/series', 'POST', { body: data }),
  updateSeries: (id, data) => call(`/api/admin/blog/series/${id}`, 'PUT', { body: data }),
  removeSeries: (id) => call(`/api/admin/blog/series/${id}`, 'DELETE'),

  // --- 统计 ---
  statsOverview: () => call('/api/admin/blog/stats/overview', 'GET'),
  statsArticles: (limit = 10) => call('/api/admin/blog/stats/articles', 'GET', { query: { limit } }),
  statsViewsTrend: (days = 30) => call('/api/admin/blog/stats/views-trend', 'GET', { query: { days } }),
  media: (params = {}) => call('/api/admin/blog/media', 'GET', { query: params }),
  questions: (params = {}) => call('/api/admin/blog/questions', 'GET', { query: params }),
  questionDraft: (payload) => call('/api/admin/blog/questions/draft', 'POST', { body: payload }),

  // --- 自定义主题 ---
  adminThemes: () => call('/api/admin/blog/themes', 'GET'),
  createTheme: (data) => call('/api/admin/blog/themes', 'POST', { body: data }),
  updateTheme: (id, data) => call(`/api/admin/blog/themes/${id}`, 'PUT', { body: data }),
  removeTheme: (id) => call(`/api/admin/blog/themes/${id}`, 'DELETE')
}
