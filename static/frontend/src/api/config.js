import ApiClient from './generated/src/ApiClient.js'
import { defaultApi } from "@/api/index.js"
import authService from './auth.js'

const apiClient = new ApiClient()
// 批量 Agent 写操作（如批量发布并汇入知识库、等待编译并确认草稿）可能超过默认 60s；
// 统一放宽到 5 分钟，避免后端成功但前端提前 Abort 误报失败。
apiClient.timeout = 300000

// 根据环境设置基础路径
// if (import.meta.env.MODE === 'development') {
//   // 开发环境，使用代理
//   apiClient.basePath = ''
// } else {
//   // 生产环境，使用相对路径
//   apiClient.basePath = ''
// }

apiClient.basePath = ''

// 设置默认请求头
apiClient.defaultHeaders = {
  'Content-Type': 'application/json'
}

// 重写callApi方法来处理响应
const originalCallApi = apiClient.callApi
apiClient.callApi = async function (...args) {
  const [path] = args

  // 如果不是刷新token的请求，添加token到请求头
  if (!path.includes('/user/refresh')) {
    const authHeaders = authService.getAuthHeaders()
    if (authHeaders.Authorization) {
      this.defaultHeaders['Authorization'] = authHeaders.Authorization
    }
  }

  try {
    const response = await originalCallApi.apply(this, args)
    return response
  } catch (error) {
    // 调用方可通过第 13 个参数传 { silent: true }：非 401 失败不弹全局 toast，
    // 由调用方自行降级（见 auth.js 的 __silent 判断）
    // callers may pass a 13th arg { silent: true } to suppress the global non-401 toast
    const callOpts = args[12]
    if (callOpts?.silent && error && typeof error === 'object') {
      error.__silent = true
    }
    // 使用公共模块处理401错误
    return await authService.handle401Error(
      error, 
      path, 
      defaultApi.apiUserRefreshPost,
      (newToken) => {
        this.defaultHeaders['Authorization'] = `Bearer ${newToken}`
        return originalCallApi.apply(this, args)
      },
      null // 添加onError参数
    )
  }
}

export default apiClient
