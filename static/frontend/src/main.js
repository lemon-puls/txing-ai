import './assets/main.css'
import './assets/styles/list-common.css'
// 公开博客视觉 tokens（作用域 .blog-public，亮/暗两套）
import './styles/blog/public.scss'
import 'virtual:svg-icons-register'

import { createApp } from 'vue'
import { createPinia } from 'pinia'
import piniaPluginPersistedstate from 'pinia-plugin-persistedstate'
import ElementPlus from 'element-plus'
import 'element-plus/dist/index.css'
// 中文 locale：否则 ElMessageBox 等内置文案回退英文（Cancel / OK）
import zhCn from 'element-plus/es/locale/lang/zh-cn'
// 官方暗色变量：补齐项目手写暗色变量遗漏的 overlay/border-lighter/mask 等，
// 修复暗色下 popover/dropdown/dialog 白底、浅色分割线问题
// (theme.js 会在 html 上内联覆盖主色与背景色，官方值只兜底缺失项)
import 'element-plus/theme-chalk/dark/css-vars.css'
import * as ElementPlusIconsVue from '@element-plus/icons-vue'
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

// 注册所有 Element Plus 图标
for (const [key, component] of Object.entries(ElementPlusIconsVue)) {
  app.component(key, component)
}

// 注册 SVG 图标组件
app.component('SvgIcon', SvgIcon)

// 注册全局指令
app.directive('permission', permission)

app.use(pinia)
app.use(router)
app.use(ElementPlus, { locale: zhCn })

app.mount('#app')

// 应用挂载完成，淡出启动加载页（元素保留，供路由懒加载复用）
// App mounted: fade out the boot splash (element kept for lazy-route reuse)
document.getElementById('app-loading')?.classList.add('is-hidden')
