import { fileURLToPath } from 'node:url'
import path from 'path'

import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import vueJsx from '@vitejs/plugin-vue-jsx'
import vueDevTools from 'vite-plugin-vue-devtools'
import { createSvgIconsPlugin } from 'vite-plugin-svg-icons'
import Components from 'unplugin-vue-components/vite'
import { ElementPlusResolver } from 'unplugin-vue-components/resolvers'

const __dirname = path.dirname(fileURLToPath(import.meta.url))

// https://vite.dev/config/
export default defineConfig(({ mode }) => ({
  base: mode === 'production' ? '/dash/' : '/',
  plugins: [
    vue(),
    vueJsx(),
    vueDevTools(),
    // Element Plus 组件按需：模板里的 el-* 在构建期解析成显式导入并摇树掉未用组件。
    // importStyle:false 保留 main.js 的全量 CSS（脚本侧 ElMessage/ElMessageBox 的样式
    // 由此覆盖，避免逐个补 style 导入）；全局副作用已拆到 main.js（loading 指令）与
    // App.vue（el-config-provider locale）。
    Components({
      resolvers: [ElementPlusResolver({ importStyle: false })]
    }),
    createSvgIconsPlugin({
      // 指定需要缓存的图标文件夹
      iconDirs: [path.resolve(__dirname, 'src/assets/icons')],
      // 指定symbolId格式
      symbolId: 'icon-[name]'
    })
  ],
  resolve: {
    alias: {
      '@': path.resolve(__dirname, './src')
    },
  },
  build: {
    rollupOptions: {
      output: {
        // vendor 分组：vue 生态被所有页面共享，独立成 chunk 稳定其哈希（缓存友好）。
        // 注意刻意不把 element-plus 合成单 chunk：单 chunk 会让公开页也下载完整 EP；
        // 交给 Rollup 按引用图自动切共享子集，公开路由只加载它实际用到的组件模块。
        // echarts 同理只被统计页引用，分组只为稳定 chunk 身份（哈希不随页面改动漂移）。
        manualChunks(id) {
          if (!id.includes('node_modules')) return undefined
          if (
            id.includes('node_modules/@vue/') ||
            id.includes('node_modules/vue/') ||
            id.includes('vue-router') ||
            id.includes('node_modules/pinia') ||
            id.includes('vue-demi')
          ) {
            return 'vue-vendor'
          }
          if (id.includes('/echarts/') || id.includes('zrender') || id.includes('vue-echarts')) return 'echarts'
          return undefined
        }
      }
    }
  },
  server: {
    // WSL2 下 /mnt/d（drvfs）的 inotify 不可靠，文件变更常不触发 HMR；
    // 用轮询监听保证热更新生效（ignored 限制范围，控制 CPU 开销）
    // inotify is unreliable on /mnt/d (drvfs) under WSL2 — poll for changes so HMR fires
    watch: {
      usePolling: true,
      interval: 500,
      ignored: ['**/node_modules/**', '**/dist/**', '**/.git/**']
    },
    proxy: {
      '/api': {
        // 多 worktree 并行开发时后端端口不同，可用环境变量覆盖（默认 8081）
        target: process.env.VITE_PROXY_TARGET || 'http://localhost:8083',
        changeOrigin: true,
        ws: true,
        rewrite: (path) => path,
        configure: (proxy) => {
          proxy.on('proxyReq', (proxyReq) => {
            proxyReq.removeHeader('Origin')
            proxyReq.removeHeader('Referer')
            proxyReq.removeHeader('User-Agent')
          })
        }
      }
    }
  }
}))
