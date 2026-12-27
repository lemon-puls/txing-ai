import { defineStore } from 'pinia'
import apiClient from '@/api/config'

// 客户端功能开关缓存：路由守卫在首次导航前加载，Header/欢迎页/后台共用同一份状态
// Client feature flags: loaded by the router guard before the first navigation.
let loadPromise = null

export const useSiteFeatureStore = defineStore('siteFeatures', {
  state: () => ({
    features: {},
    loaded: false
  }),
  getters: {
    isEnabled: (state) => (key) => state.features[key] !== false
  },
  actions: {
    applyFeatures(list) {
      const next = {}
      for (const item of list || []) {
        if (item?.key) next[item.key] = item.enabled !== false
      }
      this.features = next
    },
    async load(force = false) {
      if (this.loaded && !force) return
      if (!force && loadPromise) return loadPromise
      const task = (async () => {
        try {
          // 直接走 callApi 并传 silent:true：本请求失败要「静默降级为全部开放」，
          // 不能触发全局错误 toast（生成 SDK 方法无法传第 13 参，故按 api/blog.js 同样方式手调）
          // Call directly with silent:true so a failure degrades quietly instead of a global error toast
          const res = await apiClient.callApi(
            '/api/site/features', 'GET',
            {}, {}, {}, {}, null,
            [], ['application/json'], ['application/json'], Object, null,
            { silent: true }
          )
          const body = res && typeof res === 'object' && 'data' in res && 'response' in res ? res.data : res
          if (body?.code === 0) this.applyFeatures(body.data?.features)
        } catch {
          // 接口异常时默认全部开放，避免短暂故障导致整站入口消失
          // Fail open: a transient API error must not hide every entry.
        } finally {
          this.loaded = true
        }
      })()
      loadPromise = task
      try {
        await task
      } finally {
        if (loadPromise === task) loadPromise = null
      }
    }
  }
})
