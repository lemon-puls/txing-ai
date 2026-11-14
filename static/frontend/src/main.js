import './assets/main.css'
import './assets/styles/list-common.css'
// 公开博客视觉 tokens（作用域 .blog-public，亮/暗两套）
import './styles/blog/public.scss'
import 'virtual:svg-icons-register'

import { createApp } from 'vue'
import { createPinia } from 'pinia'
import piniaPluginPersistedstate from 'pinia-plugin-persistedstate'
// EP 组件改为构建期按需（vite.config Components + ElementPlusResolver），这里不再全量
// app.use(ElementPlus)；全局副作用拆解：
//   - v-loading 指令 → 本文件手动注册（ElLoadingDirective）
//   - locale（中文文案）→ App.vue 的 <el-config-provider :locale>
// 全量样式仍在此引入，兜底脚本侧 ElMessage / ElMessageBox / ElNotification 的样式
import 'element-plus/dist/index.css'
// 官方暗色变量：补齐项目手写暗色变量遗漏的 overlay/border-lighter/mask 等，
// 修复暗色下 popover/dropdown/dialog 白底、浅色分割线问题
// (theme.js 会在 html 上内联覆盖主色与背景色，官方值只兜底缺失项)
import 'element-plus/theme-chalk/dark/css-vars.css'
import { ElLoadingDirective } from 'element-plus'
// 按需注册图标（全站引用清单，替代原 import * 全量注册，为首屏 entry 瘦身）
import { elementIcons } from './plugins/element-icons'
import SvgIcon from '@/components/common/SvgIcon.vue'
import { permission } from './directives/permission'
import { loadAnalyticsScript } from '@/utils/analytics'

import App from './App.vue'
import router from './router'

// 加载分析脚本
loadAnalyticsScript()

const app = createApp(App)
const pinia = createPinia()
pinia.use(piniaPluginPersistedstate)

// 按需注册 Element Plus 图标（清单见 plugins/element-icons.js）
for (const [key, component] of Object.entries(elementIcons)) {
  app.component(key, component)
}

// 注册 SVG 图标组件
app.component('SvgIcon', SvgIcon)

// 注册全局指令
app.directive('permission', permission)
// v-loading（原由 app.use(ElementPlus) 附带注册）
app.directive('loading', ElLoadingDirective)

app.use(pinia)
app.use(router)

app.mount('#app')

// 应用挂载完成，淡出启动加载页（元素保留，供路由懒加载复用）
// App mounted: fade out the boot splash (element kept for lazy-route reuse)
document.getElementById('app-loading')?.classList.add('is-hidden')
