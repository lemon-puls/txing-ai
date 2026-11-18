import apiClient from './config'

// 第三方登录 API 封装（后端为手写路由，未生成 OpenAPI 客户端，复用同一 apiClient
// 以获得 Authorization 与 401 自动刷新能力）

const call = async (path, method, { query, body } = {}) => {
  const res = await apiClient.callApi(
    path, method,
    {}, query || {}, {}, {}, body || null,
    [], ['application/json'], ['application/json'], Object, null
  )
  if (res && typeof res === 'object' && 'data' in res && 'response' in res) {
    return res.data ?? {}
  }
  return res
}

export default {
  // 各第三方登录是否可用
  providers: () => call('/api/auth/providers', 'GET'),
  // 用回调发放的一次性 ticket 换本地 JWT
  exchange: (ticket) => call('/api/auth/exchange', 'POST', { body: { ticket } }),
  // 当前用户的第三方绑定列表
  bindings: () => call('/api/auth/bindings', 'GET'),
  unbind: (provider) => call(`/api/auth/bindings/${encodeURIComponent(provider)}`, 'DELETE'),
  // 发起绑定：先换授权地址（整页跳转带不了 Authorization 头）
  bindStart: () => call('/api/auth/github/bind', 'POST'),
  // 发起登录（整页跳转，后端 302 到 GitHub）
  githubLoginUrl: (redirect) => `/api/auth/github/login?redirect=${encodeURIComponent(redirect || '/')}`
}
