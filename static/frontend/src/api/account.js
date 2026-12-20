import apiClient from './config'

// 账号相关的手工封装：部分字段（如 hasPassword）不在旧版 OpenAPI 模型里，
// 走原始 JSON 调用避免被生成的模型类丢弃。
// Hand-written account API: some fields (e.g. hasPassword) are missing from the
// generated OpenAPI models, so use a raw JSON call to avoid model filtering.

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
  userInfo: () => call('/api/user/info', 'GET'),
  // 忘记密码：发送邮箱验证码
  forgotPassword: (data) => call('/api/user/forgot-password', 'POST', { body: data }),
  // 凭邮箱验证码重置密码
  resetPassword: (data) => call('/api/user/reset-password', 'POST', { body: data })
}
