<template>
  <div class="header-layout">
    <!-- 键盘用户：跳过整条导航直达正文 -->
    <a class="skip-link" href="#main-content">跳到正文</a>
    <!-- 顶部导航栏 -->
    <div class="nav-header">
      <div class="nav-content">
        <div class="nav-left">
          <div class="logo">
            <span class="logo-text">Txing AI</span>
          </div>
          <nav class="nav-menu" aria-label="主导航">
            <router-link
              v-for="item in navItems"
              :key="item.to"
              :to="item.to"
              class="menu-item"
              :class="{ active: isNavActive(item) }"
              :aria-current="isNavActive(item) ? 'page' : undefined"
            >
              {{ item.label }}
            </router-link>
          </nav>
        </div>
        <div class="nav-right">
          <!-- 紧凑明暗切换：桌面与移动同一位置，只切明暗并持久化 -->
          <button
            type="button"
            class="icon-btn theme-toggle"
            :aria-label="themeStore.isDark ? '切换到浅色模式' : '切换到深色模式'"
            @click="themeStore.toggleTheme()"
          >
            <el-icon :size="20">
              <Sunny v-if="themeStore.isDark" />
              <Moon v-else />
            </el-icon>
          </button>
          <a
            href="https://github.com/lemon-puls/txing-ai"
            target="_blank"
            rel="noopener noreferrer"
            class="github-link"
            aria-label="在 GitHub 上查看"
          >
            <el-tooltip content="在 GitHub 上查看" placement="bottom" :disabled="!canHover">
              <el-icon class="nav-icon"><svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 24 24"><path fill="currentColor" d="M12 2A10 10 0 0 0 2 12c0 4.42 2.87 8.17 6.84 9.5c.5.08.66-.23.66-.5v-1.69c-2.77.6-3.36-1.34-3.36-1.34c-.46-1.16-1.11-1.47-1.11-1.47c-.91-.62.07-.6.07-.6c1 .07 1.53 1.03 1.53 1.03c.87 1.52 2.34 1.07 2.91.83c.09-.65.35-1.09.63-1.34c-2.22-.25-4.55-1.11-4.55-4.92c0-1.11.38-2 1.03-2.71c-.1-.25-.45-1.29.1-2.64c0 0 .84-.27 2.75 1.02c.79-.22 1.65-.33 2.5-.33c.85 0 1.71.11 2.5.33c1.91-1.29 2.75-1.02 2.75-1.02c.55 1.35.2 2.39.1 2.64c.65.71 1.03 1.6 1.03 2.71c0 3.82-2.34 4.66-4.57 4.91c.36.31.69.92.69 1.85V21c0 .27.16.59.67.5C19.14 20.16 22 16.42 22 12A10 10 0 0 0 12 2z"/></svg></el-icon>
            </el-tooltip>
          </a>
          <UserAvatar />
          <!-- 移动端汉堡：≤960px 显示 -->
          <button
            type="button"
            class="icon-btn nav-toggle"
            :aria-label="drawerVisible ? '关闭导航菜单' : '打开导航菜单'"
            :aria-expanded="drawerVisible ? 'true' : 'false'"
            aria-controls="mobile-nav"
            @click="drawerVisible = !drawerVisible"
          >
            <el-icon :size="22">
              <Close v-if="drawerVisible" />
              <Menu v-else />
            </el-icon>
          </button>
        </div>
      </div>
    </div>

    <!-- 移动端导航抽屉：teleport 到 body，避免被头部 backdrop-filter 的包含块限制 -->
    <el-drawer
      v-model="drawerVisible"
      class="nav-drawer"
      direction="rtl"
      size="min(84vw, 320px)"
      :with-header="false"
      title="导航菜单"
      append-to-body
      @close="drawerVisible = false"
    >
      <div class="nav-drawer-inner">
        <div class="nav-drawer-head">
          <span class="nav-drawer-brand">Txing AI</span>
          <button
            type="button"
            class="nav-drawer-close"
            aria-label="关闭导航菜单"
            @click="drawerVisible = false"
          >
            <el-icon :size="20"><Close /></el-icon>
          </button>
        </div>
        <nav id="mobile-nav" class="nav-drawer-nav" aria-label="主导航">
          <router-link
            v-for="item in navItems"
            :key="item.to"
            :to="item.to"
            class="nav-drawer-item"
            :class="{ active: isNavActive(item) }"
            :aria-current="isNavActive(item) ? 'page' : undefined"
            @click="drawerVisible = false"
          >
            {{ item.label }}
          </router-link>
        </nav>
      </div>
    </el-drawer>

    <!-- 页面内容：公开站主内容区用 <main> landmark，读屏可直接跳到正文 -->
    <main id="main-content" class="layout-content" tabindex="-1">
      <router-view />
    </main>
  </div>
</template>

<script setup>
import { computed, defineOptions, onBeforeUnmount, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import UserAvatar from '@/components/common/UserAvatar.vue'
import { useThemeStore } from '@/stores/theme'
import { useSiteFeatureStore } from '@/stores/siteFeatures'

defineOptions({
  name: 'HeaderLayout'
})

const route = useRoute()
const themeStore = useThemeStore()
const siteFeatures = useSiteFeatureStore()

// 公开站（/blog、/wiki、/about 等）没有页面级 initTheme，会在直达/刷新时丢失深色变量。
// 在 setup 阶段同步初始化，首帧前应用已保存的主题。
// Public pages have no page-level initTheme; run it during setup so stored dark mode applies before first paint.
themeStore.initTheme()

// 导航项单一数据源：桌面与移动抽屉共用，避免两份菜单漂移
// Single source of truth for desktop + mobile drawer navigation
const allNavItems = [
  { label: '首页', to: '/', exact: true },
  { label: 'AI 对话', to: '/chat', feature: 'chat' },
  { label: 'AI 助手', to: '/assistant', feature: 'assistant' },
  { label: '网站导航', to: '/websites', feature: 'websites' },
  { label: 'AI 应用市场', to: '/workflow', feature: 'workflow' },
  { label: '博客', to: '/blog', feature: 'blog' },
  { label: '热点', to: '/hotspot', feature: 'hotspot' },
  { label: '知识库', to: '/wiki', feature: 'wiki' },
  { label: '关于作者', to: '/about', feature: 'about' }
]
// 后台关闭的功能不在前台导航露出
const navItems = computed(() =>
  allNavItems.filter((item) => !item.feature || siteFeatures.isEnabled(item.feature))
)

// 当前项：精确项比对 path；其余同时覆盖子路由
// （/blog/archive、/blog/:slug、/wiki/:slug、/workflow/:id/execute）
const isNavActive = (item) => {
  if (item.exact) return route.path === item.to
  return route.path === item.to || route.path.startsWith(`${item.to}/`)
}

// 移动端抽屉显隐
const drawerVisible = ref(false)

// 路由变化后自动关闭，避免 HeaderLayout 复用或站内跳转后抽屉残留
// Close the drawer on route change (covers same-layout navigation)
watch(() => route.path, () => {
  drawerVisible.value = false
})

// 视口放大到桌面断点（>960px）时关闭抽屉并移除监听
const desktopQuery = window.matchMedia('(min-width: 961px)')
const handleDesktopChange = (event) => {
  if (event.matches) drawerVisible.value = false
}
desktopQuery.addEventListener('change', handleDesktopChange)

// tooltip 只在支持 hover 的设备启用，触屏不出现悬浮层
const canHover = ref(false)
const hoverQuery = window.matchMedia('(hover: hover)')
const syncCanHover = () => {
  canHover.value = hoverQuery.matches
}
syncCanHover()
hoverQuery.addEventListener('change', syncCanHover)

onBeforeUnmount(() => {
  desktopQuery.removeEventListener('change', handleDesktopChange)
  hoverQuery.removeEventListener('change', syncCanHover)
})
</script>

<style lang="scss" scoped>
/* 跳过导航链接：平时移出视口，键盘聚焦时滑入 */
.skip-link {
  position: fixed;
  left: 12px;
  top: -64px;
  z-index: 3000;
  padding: 10px 16px;
  border-radius: 10px;
  background: var(--el-color-primary);
  color: #fff;
  font-size: 14px;
  text-decoration: none;
  box-shadow: 0 6px 20px rgba(15, 23, 42, 0.18);
  transition: top 0.15s ease;
}

.skip-link:focus,
.skip-link:focus-visible {
  top: 12px;
  outline: 2px solid #fff;
  outline-offset: 2px;
}

/* main 只在被 skip link 聚焦时接收焦点，不显示常驻焦点框 */
.layout-content:focus {
  outline: none;
}

.header-layout {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
}

.nav-header {
  position: relative;
  z-index: 10;
  height: 64px;
  backdrop-filter: blur(10px);
  border-bottom: 1px solid var(--el-border-color-lighter);
  background-color: var(--el-bg-color);

  // 暗色下 --el-border-color-lighter 未映射（仍是亮色近白），用已映射的 light 变量
  // In dark mode --el-border-color-lighter is not remapped (stays near-white)
  html.dark & {
    border-bottom-color: var(--el-border-color-light);
  }

  .nav-content {
    max-width: 1200px;
    height: 100%;
    margin: 0 auto;
    padding: 0 24px;
    display: flex;
    justify-content: space-between;
    align-items: center;

    .nav-left {
      display: flex;
      align-items: center;
      gap: 40px;
      min-width: 0;

      .logo {
        flex-shrink: 0;

        .logo-text {
          font-size: 24px;
          font-weight: bold;
          background: linear-gradient(45deg, var(--el-color-primary), var(--el-color-primary-light-3));
          -webkit-background-clip: text;
          -webkit-text-fill-color: transparent;
          background-clip: text;
        }
      }

      .nav-menu {
        display: flex;
        align-items: center;
        gap: 24px;

        .menu-item {
          font-size: 16px;
          color: var(--el-text-color-regular);
          text-decoration: none;
          padding: 6px 0;
          position: relative;
          white-space: nowrap;
          transition: color 0.3s ease;

          /* 扩大点按区域到 45px，不改变视觉尺寸（P3-2） */
          &::before {
            content: '';
            position: absolute;
            inset: -7px 0;
          }

          &:hover, &.active {
            color: var(--el-color-primary);
          }

          &.active:after {
            content: '';
            position: absolute;
            bottom: 0;
            left: 0;
            width: 100%;
            height: 2px;
            background-color: var(--el-color-primary);
            border-radius: 2px;
          }
        }
      }
    }

    .nav-right {
      display: flex;
      align-items: center;
      gap: 24px;
      flex-shrink: 0;

      .github-link {
        display: flex;
        align-items: center;
        color: var(--el-text-color-regular);
        transition: color 0.3s ease;

        &:hover {
          color: var(--el-color-primary);
        }

        .nav-icon {
          font-size: 24px;
        }
      }
    }
  }
}

// 头部紧凑图标按钮（主题切换 / 汉堡）
.icon-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 36px;
  padding: 0;
  border: none;
  border-radius: 10px;
  background: transparent;
  color: var(--el-text-color-regular);
  cursor: pointer;
  transition: background-color 0.18s ease, color 0.18s ease;

  &:hover {
    color: var(--el-color-primary);
    // --el-color-primary-rgb 是坏值，透明染色必须用 color-mix
    background: color-mix(in srgb, var(--el-color-primary) 10%, transparent);
  }

  &:focus-visible {
    outline: 2px solid var(--el-color-primary);
    outline-offset: 2px;
  }
}

// 桌面端隐藏汉堡
.icon-btn.nav-toggle {
  display: none;
}

.layout-content {
  flex: 1;
  display: flex;
  flex-direction: column;
}

// ===== 移动端：≤960px 隐藏横排导航，显示汉堡 =====
@media (max-width: 960px) {
  .nav-header {
    .nav-content {
      padding: 0 16px;

      .nav-left {
        gap: 0;

        .logo .logo-text {
          font-size: 20px;
        }

        .nav-menu {
          display: none;
        }
      }

      .nav-right {
        gap: 12px;
      }
    }
  }

  .icon-btn.nav-toggle {
    display: inline-flex;
  }

  .icon-btn {
    width: 40px;
    height: 40px;
  }
}
</style>

<!-- 抽屉被 teleport 到 body，scoped 样式不可靠：统一用非 scoped 的 .nav-drawer 前缀 -->
<!-- The drawer teleports to <body>, so scoped styles are unreliable: global block scoped by .nav-drawer -->
<style lang="scss">
.nav-drawer {
  // 暗色下 --el-border-color-lighter 未映射，抽屉内局部变量兜底
  // --el-border-color-lighter is not remapped in dark mode; local fallback
  --nav-drawer-divider: var(--el-border-color-lighter);

  background: var(--el-bg-color);
  color: var(--el-text-color-primary);

  html.dark & {
    --nav-drawer-divider: var(--el-border-color-light);
  }

  .el-drawer__body {
    padding: 0;
    overflow: hidden;
  }

  .nav-drawer-inner {
    display: flex;
    flex-direction: column;
    height: 100%;
  }

  .nav-drawer-head {
    flex: 0 0 auto;
    height: 64px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0 12px 0 20px;
    border-bottom: 1px solid var(--nav-drawer-divider);
  }

  .nav-drawer-brand {
    font-size: 20px;
    font-weight: bold;
    background: linear-gradient(45deg, var(--el-color-primary), var(--el-color-primary-light-3));
    -webkit-background-clip: text;
    -webkit-text-fill-color: transparent;
    background-clip: text;
  }

  .nav-drawer-close {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 40px;
    height: 40px;
    padding: 0;
    border: none;
    border-radius: 10px;
    background: transparent;
    color: var(--el-text-color-regular);
    cursor: pointer;
    transition: background-color 0.18s ease, color 0.18s ease;

    &:hover {
      color: var(--el-color-primary);
      background: color-mix(in srgb, var(--el-color-primary) 10%, transparent);
    }

    &:focus-visible {
      outline: 2px solid var(--el-color-primary);
      outline-offset: 2px;
    }
  }

  .nav-drawer-nav {
    flex: 1 1 auto;
    overflow-y: auto;
    overscroll-behavior: contain;
    display: flex;
    flex-direction: column;
    gap: 4px;
    padding: 12px 12px calc(12px + env(safe-area-inset-bottom));
  }

  .nav-drawer-item {
    position: relative;
    display: flex;
    align-items: center;
    min-height: 48px;
    padding: 0 14px;
    border-radius: 10px;
    font-size: 15px;
    color: var(--el-text-color-regular);
    text-decoration: none;
    transition: background-color 0.18s ease, color 0.18s ease;

    &:hover,
    &:focus-visible {
      color: var(--el-color-primary);
      background: color-mix(in srgb, var(--el-color-primary) 9%, transparent);
    }

    &:focus-visible {
      outline: 2px solid var(--el-color-primary);
      outline-offset: 2px;
    }

    &.active {
      color: var(--el-color-primary);
      font-weight: 500;
      background: color-mix(in srgb, var(--el-color-primary) 9%, transparent);

      // 左侧 3px 主色竖条，用伪元素不占布局
      &::before {
        content: '';
        position: absolute;
        left: 0;
        top: 50%;
        width: 3px;
        height: 22px;
        transform: translateY(-50%);
        border-radius: 0 3px 3px 0;
        background: var(--el-color-primary);
      }
    }
  }
}
</style>
