import apiClient from './config'

// LLM Wiki 知识库 API 封装
// 后端尚未生成 OpenAPI 客户端，这里手工包装（与 generated 客户端共用同一 apiClient，
// 自动附带 Authorization 与 401 刷新逻辑）

const call = async (path, method, { query, body } = {}) => {
  // returnType 必须传 Object：ApiClient.deserialize 对 null 直接返回 null；
  // 传 Object 时 convertToType 原样返回解析后的响应体
  const res = await apiClient.callApi(
    path, method,
    {}, query || {}, {}, {}, body || null,
    [], ['application/json'], ['application/json'], Object, null
  )
  // 兼容两种 callApi 返回形态：{data, response} 包装（当前生成版本）或直接返回响应体
  if (res && typeof res === 'object' && 'data' in res && 'response' in res) {
    return res.data ?? {}
  }
  return res
}

const kbQuery = (kbId) => (kbId ? { kbId } : {})

export default {
  // --- 知识库管理 ---
  listKBs: () => call('/api/admin/wiki/kbs', 'GET'),
  createKB: (data) => call('/api/admin/wiki/kbs', 'POST', { body: data }),
  updateKB: (id, data) => call(`/api/admin/wiki/kbs/${id}`, 'PUT', { body: data }),

  // --- 公开知识库浏览 ---
  publicList: (page = 1, pageSize = 100, keyword = '', pageType = '') =>
    call('/api/wiki/pages', 'GET', {
      query: { page, pageSize, keyword: keyword || undefined, pageType: pageType || undefined }
    }),
  publicGet: (slug) =>
    call(`/api/wiki/pages/${encodeURIComponent(slug)}`, 'GET'),

  // 公开知识图谱（服务端限定公开知识库，悬空节点已过滤）
  publicGraph: () => call('/api/wiki/graph', 'GET'),

  // --- 源管理 ---
  createMDSource: (title, content, kbId) =>
    call('/api/admin/wiki/sources/md', 'POST', { query: kbQuery(kbId), body: { title, content } }),
  createURLSource: (title, url, kbId) =>
    call('/api/admin/wiki/sources/url', 'POST', { query: kbQuery(kbId), body: { title, url } }),
  listSources: (page = 1, pageSize = 20, kbId) =>
    call('/api/admin/wiki/sources/list', 'GET', { query: { page, pageSize, ...kbQuery(kbId) } }),
  deleteSource: (id, kbId) =>
    call(`/api/admin/wiki/sources/${id}`, 'DELETE', { query: kbQuery(kbId) }),
  triggerIngest: (id, kbId) =>
    call(`/api/admin/wiki/sources/${id}/ingest`, 'POST', { query: kbQuery(kbId) }),

  // --- 草稿审核 ---
  // sourceId：只看 source_refs 包含该 source 的草稿（博客列表「去审核」深链）
  listDrafts: (page = 1, pageSize = 50, keyword = '', pageType = '', kbId, sourceId) =>
    call('/api/admin/wiki/drafts/list', 'GET', {
      query: {
        page,
        pageSize,
        keyword: keyword || undefined,
        pageType: pageType || undefined,
        ...kbQuery(kbId),
        ...(sourceId ? { sourceId } : {})
      }
    }),
  updateDraft: (id, data, kbId) =>
    call(`/api/admin/wiki/drafts/${id}`, 'PUT', { query: kbQuery(kbId), body: data }),
  confirmDraft: (id, kbId) =>
    call(`/api/admin/wiki/drafts/${id}/confirm`, 'POST', { query: kbQuery(kbId) }),
  confirmAllDrafts: (kbId) =>
    call('/api/admin/wiki/drafts/confirm_all', 'POST', { query: kbQuery(kbId) }),
  deleteDraft: (id, kbId) =>
    call(`/api/admin/wiki/drafts/${id}`, 'DELETE', { query: kbQuery(kbId) }),

  // --- 已发布页管理 ---
  listPublished: (page = 1, pageSize = 20, keyword = '', pageType = '', kbId) =>
    call('/api/admin/wiki/pages/list', 'GET', {
      query: { page, pageSize, keyword: keyword || undefined, pageType: pageType || undefined, ...kbQuery(kbId) }
    }),
  getPublished: (id, kbId) =>
    call(`/api/admin/wiki/pages/${id}`, 'GET', { query: kbQuery(kbId) }),
  updatePublished: (id, data, kbId) =>
    call(`/api/admin/wiki/pages/${id}`, 'PUT', { query: kbQuery(kbId), body: data }),
  offlinePage: (id, kbId) =>
    call(`/api/admin/wiki/pages/${id}/offline`, 'POST', { query: kbQuery(kbId) }),

  // --- 知识图谱 ---
  graph: (kbId) =>
    call('/api/admin/wiki/graph', 'GET', { query: kbQuery(kbId) }),

  // --- 导出（带鉴权头拉取 zip 二进制） ---
  async exportAll(kbId) {
    const authHeaders = (await import('./auth')).default.getAuthHeaders()
    const qs = kbId ? `?kbId=${encodeURIComponent(kbId)}` : ''
    const response = await fetch(`/api/admin/wiki/export${qs}`, { headers: authHeaders })
    if (!response.ok) throw new Error(`导出失败（HTTP ${response.status}）`)
    const blob = await response.blob()
    const disposition = response.headers.get('Content-Disposition') || ''
    const match = disposition.match(/filename="([^"]+)"/)
    return { blob, filename: match ? match[1] : 'wiki_export.zip' }
  }
}
