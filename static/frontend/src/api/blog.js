import apiClient from './config'

// 博客 API 封装（后端 OpenAPI 客户端尚未重新生成，先手工包装；
// 与 generated 客户端共用同一 apiClient，自动附带 Authorization 与 401 刷新逻辑）

const call = async (path, method, { query, body, headers } = {}) => {
  const res = await apiClient.callApi(
    path, method,
    {}, query || {}, headers || {}, {}, body || null,
    [], ['application/json'], ['application/json'], Object, null
  )
  if (res && typeof res === 'object' && 'data' in res && 'response' in res) {
    return res.data ?? {}
  }
  return res
}

export default {
  // --- 公开接口 ---
  list: (params = {}) => call('/api/blog/articles', 'GET', { query: params }),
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
  series: () => call('/api/blog/series', 'GET'),
  archive: () => call('/api/blog/archive', 'GET'),

  // --- 管理端 ---
  adminList: (params = {}) => call('/api/admin/blog/articles', 'GET', { query: params }),
  adminGet: (id) => call(`/api/admin/blog/articles/${id}`, 'GET'),
  create: (data) => call('/api/admin/blog/articles', 'POST', { body: data }),
  update: (id, data) => call(`/api/admin/blog/articles/${id}`, 'PUT', { body: data }),
  remove: (id) => call(`/api/admin/blog/articles/${id}`, 'DELETE'),
  publish: (id) => call(`/api/admin/blog/articles/${id}/publish`, 'POST'),
  unpublish: (id) => call(`/api/admin/blog/articles/${id}/unpublish`, 'POST'),
  versions: (id) => call(`/api/admin/blog/articles/${id}/versions`, 'GET'),
  restoreVersion: (id, versionId) => call(`/api/admin/blog/articles/${id}/versions/${versionId}/restore`, 'POST'),

  // --- 系列 ---
  adminSeries: () => call('/api/admin/blog/series', 'GET'),
  createSeries: (data) => call('/api/admin/blog/series', 'POST', { body: data }),
  updateSeries: (id, data) => call(`/api/admin/blog/series/${id}`, 'PUT', { body: data }),
  removeSeries: (id) => call(`/api/admin/blog/series/${id}`, 'DELETE'),

  // --- 自定义主题 ---
  adminThemes: () => call('/api/admin/blog/themes', 'GET'),
  createTheme: (data) => call('/api/admin/blog/themes', 'POST', { body: data }),
  updateTheme: (id, data) => call(`/api/admin/blog/themes/${id}`, 'PUT', { body: data }),
  removeTheme: (id) => call(`/api/admin/blog/themes/${id}`, 'DELETE')
}
