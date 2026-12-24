<template>
  <el-container class="layout-container">
    <!-- 侧边栏（沉浸式页面隐藏；窄屏收起进抽屉） -->
    <!-- sidebar: hidden on immersive pages and replaced by the drawer on narrow screens -->
    <el-aside v-if="!isImmersive && !isMobile" :width="isCollapse ? '64px' : '220px'" class="aside">
      <!-- Logo -->
      <div class="logo" :class="{ 'is-collapse': isCollapse }">
        <div class="logo-content">
          <el-icon class="logo-icon"><Monitor /></el-icon>
          <span class="logo-text" v-show="!isCollapse">Txing Admin</span>
        </div>
      </div>

      <!-- 导航菜单 -->
      <el-scrollbar>
        <el-menu
          class="menu"
          :collapse="isCollapse"
          :collapse-transition="false"
          :router="true"
          :default-active="activeMenu"
        >
          <AdminMenuItems :items="menuItems" :badge="alertBadgePaths" />
        </el-menu>
      </el-scrollbar>
    </el-aside>

    <!-- 窄屏导航抽屉：teleport 到 body，内容与侧栏共用同一份菜单数据 -->
    <!-- narrow-screen nav drawer: teleported, shares the exact same menu data with the sidebar -->
    <el-drawer
      v-model="drawerVisible"
      direction="ltr"
      size="240px"
      :with-header="false"
      append-to-body
      class="admin-nav-drawer"
      @close="drawerVisible = false"
    >
      <div class="drawer-logo">
        <el-icon class="logo-icon"><Monitor /></el-icon>
        <span class="logo-text">Txing Admin</span>
      </div>
      <el-scrollbar class="drawer-scroll">
        <el-menu
          class="drawer-menu"
          :router="true"
          :default-active="activeMenu"
          @select="closeDrawer"
        >
          <AdminMenuItems :items="menuItems" :badge="alertBadgePaths" />
        </el-menu>
      </el-scrollbar>
    </el-drawer>

    <!-- 主体区域 -->
    <el-container class="main-container">
      <!-- 顶部导航（沉浸式页面隐藏） -->
      <el-header v-if="!isImmersive" height="60px" class="header">
        <div class="header-left">
          <el-icon
            class="toggle-sidebar"
            role="button"
            tabindex="0"
            :aria-label="isMobile ? '打开导航菜单' : (isCollapse ? '展开侧栏' : '收起侧栏')"
            :aria-expanded="isMobile ? drawerVisible : undefined"
            @click="toggleSidebar"
            @keydown.enter.prevent="toggleSidebar"
            @keydown.space.prevent="toggleSidebar"
          >
            <Expand v-if="isMobile || isCollapse" />
            <Fold v-else />
          </el-icon>
          <el-breadcrumb separator="/">
            <!-- 窄屏只保留当前页标题，节省横向空间 -->
            <!-- narrow screens only show the current page in the breadcrumb -->
            <el-breadcrumb-item v-if="!isMobile" :to="{ path: '/dashboard' }">首页</el-breadcrumb-item>
            <el-breadcrumb-item>{{ currentRoute.meta.title }}</el-breadcrumb-item>
          </el-breadcrumb>
        </div>

        <div class="header-right">
          <!-- 全局搜索（窄屏隐藏） -->
          <div v-if="!isMobile" class="search-box">
            <el-input
              v-model="searchKeyword"
              placeholder="搜索..."
              :prefix-icon="Search"
              clearable
            />
          </div>

          <!-- 快捷操作 -->
          <div class="quick-actions">
            <el-tooltip content="返回主页" placement="bottom">
              <el-icon class="action-icon" @click="goToHome"><HomeFilled /></el-icon>
            </el-tooltip>
            <!-- 全屏（窄屏隐藏，手机浏览器无实际意义） -->
            <el-tooltip v-if="!isMobile" content="全屏" placement="bottom">
              <el-icon class="action-icon" @click="toggleFullscreen"><FullScreen /></el-icon>
            </el-tooltip>
            <el-tooltip content="主题设置" placement="bottom">
              <el-icon class="action-icon" @click="showThemeDrawer = true"><Setting /></el-icon>
            </el-tooltip>
          </div>

          <!-- 用户信息：触屏用 click 触发，避免 hover 下拉在手机上无法唤起 -->
          <!-- user menu: click on touch devices, hover on desktop -->
          <el-dropdown :trigger="isMobile ? 'click' : 'hover'" @command="handleCommand">
            <div class="user-info">
              <el-avatar :size="32" :src="userAvatar" class="user-avatar">
                {{ userInfo?.userName?.charAt(0)?.toUpperCase() }}
              </el-avatar>
              <div class="user-detail" v-show="!isCollapse && !isMobile">
                <span class="username">{{ userInfo?.userName || '管理员' }}</span>
                <span class="user-role">超级管理员</span>
              </div>
              <el-icon class="el-icon--right"><CaretBottom /></el-icon>
            </div>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="profile">
                  <el-icon><User /></el-icon>
                  <span>个人信息</span>
                </el-dropdown-item>
                <el-dropdown-item command="settings">
                  <el-icon><Setting /></el-icon>
                  <span>系统设置</span>
                </el-dropdown-item>
                <el-dropdown-item divided command="logout">
                  <el-icon><SwitchButton /></el-icon>
                  <span>退出登录</span>
                </el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </el-header>

      <!-- 内容区域 -->
      <el-main class="main" :class="{ 'main--immersive': isImmersive, 'main--mobile': isMobile }">
        <router-view v-slot="{ Component }">
          <transition name="fade-transform" mode="out-in">
            <component :is="Component" />
          </transition>
        </router-view>
      </el-main>
    </el-container>

    <!-- 主题设置抽屉 -->
    <ThemeDrawer v-model="showThemeDrawer" />
  </el-container>
</template>

<script setup>
import { ref, computed, onBeforeUnmount, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useThemeStore } from '@/stores/theme'
import {
  User,
  Fold,
  Link,
  Expand,
  CaretBottom,
  Monitor,
  DataBoard,
  Connection,
  Cpu,
  Setting,
  Search,
  FullScreen,
  SwitchButton,
  HomeFilled,
  Share,
  UserFilled,
  MagicStick,
  Collection,
  Document,
  TrendCharts,
  Brush,
  AlarmClock,
  Switch
} from '@element-plus/icons-vue'
import ThemeDrawer from '@/components/common/ThemeDrawer.vue'
import AdminMenuItems from '@/components/admin/AdminMenuItems.vue'
import blogApi from '@/api/blog'
import { useUserStore } from '@/stores/user'
const route = useRoute()
const router = useRouter()
const userStore = useUserStore()
// 沉浸式页面（meta.fullscreen=true）：隐藏侧边栏/顶栏，内容区铺满
const isImmersive = computed(() => route.meta.fullscreen === true)
const themeStore = useThemeStore()
const isCollapse = ref(false)
const searchKeyword = ref('')
const showThemeDrawer = ref(false)

// 菜单唯一数据源：侧栏与窄屏抽屉复用，避免两套手写菜单漂移
// single menu data source shared by the sidebar and the mobile drawer
const menuItems = [
  { path: '/admin', title: '控制台', icon: DataBoard },
  { path: '/admin/users', title: '用户管理', icon: User },
  { path: '/admin/channels', title: '渠道设置', icon: Connection },
  { path: '/admin/models', title: '模型管理', icon: Cpu },
  { path: '/admin/preset', title: 'AI 助手管理', icon: Cpu },
  { path: '/admin/workflow', title: '工作流管理', icon: Share },
  { path: '/admin/websites', title: '网站导航管理', icon: Cpu },
  { path: '/admin/about', title: '关于我页面', icon: UserFilled },
  { path: '/admin/site-features', title: '客户端功能', icon: Switch },
  { path: '/admin/wiki', title: '知识库管理', icon: Collection },
  {
    path: 'blog',
    title: '博客',
    icon: Document,
    children: [
      { path: '/admin/blog', title: '文章管理', icon: Document },
      { path: '/admin/blog/series', title: '系列管理', icon: Collection },
      { path: '/admin/blog/themes', title: '主题管理', icon: Brush },
      { path: '/admin/blog/stats', title: '数据统计', icon: TrendCharts },
      { path: '/admin/blog/hotspot', title: '热点管理', icon: AlarmClock },
      { path: '/admin/blog/sync', title: '同步平台', icon: Link }
    ]
  },
  { path: '/admin/ops-assistant', title: '运营助手', icon: MagicStick },
  { path: '/admin/ops-skills', title: 'Skills 管理', icon: Collection }
]

// 断点 ≤960px：侧栏收起，顶栏汉堡打开抽屉导航
// breakpoint ≤960px: sidebar is replaced by the hamburger + drawer navigation
const isMobile = ref(false)
const drawerVisible = ref(false)
let mobileMq = null

function onMobileMqChange(event) {
  isMobile.value = event.matches
}

function closeDrawer() {
  drawerVisible.value = false
}

// 获取用户信息
const userInfo = computed(() => {
  const userStr = localStorage.getItem('user')
  return userStr ? JSON.parse(userStr) : null
})

// 用户头像
const userAvatar = computed(() => {
  return userInfo.value?.avatar || ''
})

// 当前激活的菜单
const activeMenu = computed(() => {
  const path = route.path
  // 编辑页与新建页归到「文章管理」下，保持父级菜单展开与高亮
  if (path.startsWith('/admin/blog/editor')) return '/admin/blog'
  return path
})

// 热点任务红点：今日/上次运行 failed 或 partial 时提醒去「热点管理」处理；
// 挂载时拉一次，离开热点管理页时刷新一次（处理完后红点即时消失）
const hotspotAlert = ref(false)
const alertBadgePaths = computed(() => (hotspotAlert.value ? ['/admin/blog/hotspot'] : []))

const isBadHotspotStatus = (status) => status === 'failed' || status === 'partial'

async function loadHotspotAlert() {
  try {
    const res = await blogApi.getHotspotStatus({ silent: true })
    if (res.code === 0) {
      const data = res.data || {}
      hotspotAlert.value = isBadHotspotStatus(data.todayStatus) || isBadHotspotStatus(data.lastStatus)
    }
  } catch {
    // 红点属增强提醒：失败静默，不打扰后台使用
  }
}

watch(() => route.path, (path, prevPath) => {
  if (prevPath === '/admin/blog/hotspot' && path !== prevPath) loadHotspotAlert()
})

// 当前路由信息
const currentRoute = computed(() => route)

// 切换侧边栏：桌面端折叠/展开，窄屏打开抽屉
// desktop collapses the sidebar, narrow screens open the drawer
const toggleSidebar = () => {
  if (isMobile.value) {
    drawerVisible.value = !drawerVisible.value
    return
  }
  isCollapse.value = !isCollapse.value
}

// 切换全屏
const toggleFullscreen = () => {
  if (!document.fullscreenElement) {
    document.documentElement.requestFullscreen()
  } else {
    document.exitFullscreen()
  }
}

// 初始化主题 + 断点监听（onMounted 注册、卸载移除，并立即读一次）
// init theme and register the breakpoint listener on mount, remove on unmount
onMounted(() => {
  themeStore.initTheme()
  mobileMq = window.matchMedia('(max-width: 960px)')
  isMobile.value = mobileMq.matches
  mobileMq.addEventListener('change', onMobileMqChange)
  // 后台统一圆角按钮：给 body 打标记，连 teleport 到 body 的弹窗按钮也能命中
  document.body.classList.add('admin-shell')
  loadHotspotAlert()
})

onBeforeUnmount(() => {
  mobileMq?.removeEventListener('change', onMobileMqChange)
  document.body.classList.remove('admin-shell')
})

// 断点回到桌面、或路由变化时关闭抽屉，避免遮罩残留
// close the drawer when resizing back to desktop or navigating away
watch(isMobile, (mobile) => {
  if (!mobile) drawerVisible.value = false
})

watch(() => route.path, () => {
  drawerVisible.value = false
})

// 处理下拉菜单命令
const handleCommand = async (command) => {
  switch (command) {
    case 'profile':
      router.push('/profile')
      break
    case 'settings':
      router.push('/system')
      break
    case 'logout':
      try {
        await ElMessageBox.confirm('确认退出登录吗？', '提示', {
          confirmButtonText: '确认',
          cancelButtonText: '取消',
          type: 'warning'
        })
        userStore.logout()
        ElMessage.success('已退出登录')
        // 站内没有独立的 /login 页面（登录是弹窗），退出后回首页
        router.push('/')
      } catch {
        // 取消退出
      }
      break
  }
}

// 返回主页
const goToHome = () => {
  router.push('/')
}
</script>

<style lang="scss" scoped>
.layout-container {
  height: 100vh;
  width: 100vw;
  background: var(--el-bg-color);
  overflow: hidden;
}

.aside {
  background: var(--el-menu-bg-color);
  transition: all 0.4s cubic-bezier(0.4, 0, 0.2, 1);
  position: relative;
  z-index: 10;
  box-shadow: 2px 0 12px rgba(0, 0, 0, 0.12);
  border-right: none;
  border-radius: 0 24px 24px 0;
  overflow: hidden;

  .logo {
    height: 70px;
    padding: 0 24px;
    overflow: hidden;
    cursor: pointer;
    transition: all 0.4s cubic-bezier(0.4, 0, 0.2, 1);
    background: var(--el-menu-bg-color);
    border-bottom: 1px solid rgba(255,255,255,0.08);
    backdrop-filter: blur(8px);

    &.is-collapse {
      padding: 0 16px;
    }

    .logo-content {
      height: 100%;
      display: flex;
      align-items: center;
      justify-content: flex-start;
      gap: 16px;
    }

    .logo-icon {
      font-size: 28px;
      color: var(--el-color-primary);
      filter: drop-shadow(0 0 8px var(--el-color-primary-light-5));
      transition: all 0.4s;

      &:hover {
        transform: rotate(360deg);
      }
    }

    .logo-text {
      font-size: 20px;
      font-weight: 600;
      background: linear-gradient(135deg, var(--el-color-primary), #409EFF 70%);
      -webkit-background-clip: text;
      -webkit-text-fill-color: transparent;
      letter-spacing: 1px;
    }
  }

  .menu {
    border: none;
    padding: 16px;

    :deep(.el-menu-item) {
      height: 56px;
      line-height: 56px;
      margin: 8px 0;
      border-radius: 12px;
      font-size: 15px;
      transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);

      .el-menu-tooltip__trigger {
        justify-content: center;
      }

      &.is-active {
        //background: var(--el-color-primary-light-9);
        color: var(--el-color-primary);
        transform: translateX(4px);

        &::before {
          content: '';
          position: absolute;
          left: -16px;
          top: 50%;
          transform: translateY(-50%);
          height: 24px;
          width: 4px;
          background: var(--el-color-primary);
          border-radius: 0 4px 4px 0;
          box-shadow: 0 0 8px var(--el-color-primary);
          animation: glow 1.5s ease-in-out infinite alternate;
        }

        .el-icon {
          animation: iconFloat 3s ease-in-out infinite;
        }
      }

      &:hover {
        background: var(--el-color-primary-light-9);
        transform: translateX(4px);
      }

      .el-icon {
        font-size: 20px;
        transition: all 0.3s;
      }
    }

    /* 子菜单：父项与普通菜单项同高，子项更紧凑 */
    :deep(.el-sub-menu) {
      margin: 8px 0;

      .el-sub-menu__title {
        height: 56px;
        line-height: 56px;
        border-radius: 12px;
        font-size: 15px;
        color: var(--el-text-color-regular);
        transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);

        .el-icon {
          font-size: 20px;
        }

        &:hover {
          background: var(--el-color-primary-light-9);
        }
      }

      &.is-active > .el-sub-menu__title {
        color: var(--el-color-primary);
      }

      .el-menu-item {
        height: 44px;
        line-height: 44px;
        margin: 4px 0;
        padding-left: 46px !important;
        font-size: 14px;
        border-radius: 10px;

        &.is-active {
          transform: none;

          &::before {
            display: none;
          }
        }

        .el-icon {
          font-size: 16px;
        }
      }
    }
  }
}

.main-container {
  background: var(--el-bg-color-page);
  position: relative;
  overflow: hidden;
}

.header {
  background: var(--el-bg-color);
  border-bottom: 1px solid var(--el-border-color-light);
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 20px;
  box-shadow: 0 1px 4px rgba(0,0,0,0.05);

  .header-left {
    display: flex;
    align-items: center;
    gap: 20px;

    .toggle-sidebar {
      font-size: 20px;
      cursor: pointer;
      color: var(--el-text-color-secondary);
      transition: all 0.3s;

      &:hover {
        color: var(--el-color-primary);
        transform: rotate(180deg);
      }
    }
  }

  .header-right {
    display: flex;
    align-items: center;
    gap: 24px;

    .search-box {
      width: 240px;

      :deep(.el-input__wrapper) {
        border-radius: 20px;
        box-shadow: 0 0 0 1px var(--el-border-color-light);

        &:hover, &:focus-within {
          box-shadow: 0 0 0 1px var(--el-color-primary);
        }
      }
    }

    .quick-actions {
      display: flex;
      align-items: center;
      gap: 16px;

      .action-icon {
        font-size: 20px;
        color: var(--el-text-color-secondary);
        cursor: pointer;
        transition: all 0.3s;

        &:hover {
          color: var(--el-color-primary);
          transform: translateY(-2px);
        }
      }

      .action-badge {
        :deep(.el-badge__content) {
          box-shadow: 0 0 0 1px var(--el-bg-color);
        }
      }
    }

    .user-info {
      display: flex;
      align-items: center;
      gap: 12px;
      cursor: pointer;
      padding: 4px 8px;
      border-radius: 6px;
      transition: all 0.3s;
      outline: none !important;

      &:hover {
        background: var(--el-fill-color-light);
      }

      .user-avatar {
        border: 2px solid var(--el-color-primary-light-5);
        background: var(--el-color-primary-light-9);
        color: var(--el-color-primary);
        font-weight: bold;
      }

      .user-detail {
        display: flex;
        flex-direction: column;
        line-height: 1.2;

        .username {
          font-size: 14px;
          color: var(--el-text-color-primary);
          font-weight: 500;
        }

        .user-role {
          font-size: 12px;
          color: var(--el-text-color-secondary);
        }
      }

      .el-icon--right {
        font-size: 12px;
        color: var(--el-text-color-secondary);
      }
    }
  }
}

.main {
  padding: 20px;
  background: var(--el-bg-color-page);
  height: calc(100vh - 60px);
  overflow-y: auto;

  &::-webkit-scrollbar {
    width: 6px;
    height: 6px;
  }

  &::-webkit-scrollbar-thumb {
    background: var(--el-scrollbar-bg-color);
    border-radius: 3px;
  }

  // 沉浸式页面：无 padding、铺满视口
  &.main--immersive {
    padding: 0;
    height: 100vh;
    overflow: hidden;
  }
}

// 窄屏：顶栏与内容区收窄，保证 390px 下不横向溢出
// narrow screens: tighter header/content paddings so 390px never overflows
@media (max-width: 960px) {
  .header {
    padding: 0 12px;
    gap: 8px;

    .header-left {
      gap: 12px;
      min-width: 0;

      :deep(.el-breadcrumb) {
        min-width: 0;
      }

      :deep(.el-breadcrumb__inner) {
        display: block;
        max-width: 52vw;
        overflow: hidden;
        white-space: nowrap;
        text-overflow: ellipsis;
      }
    }

    .header-right {
      gap: 10px;
      flex-shrink: 0;
    }

    .quick-actions {
      gap: 10px;
    }

    .user-info {
      gap: 6px;
      padding: 4px;
    }
  }

  .main {
    padding: 12px;
  }

  .main.main--immersive {
    padding: 0;
  }
}

// 路由过渡动画
.fade-transform-enter-active,
.fade-transform-leave-active {
  transition: all 0.3s;
}

.fade-transform-enter-from {
  opacity: 0;
  transform: translateX(-30px);
}

.fade-transform-leave-to {
  opacity: 0;
  transform: translateX(30px);
}

// 添加动画关键帧
@keyframes glow {
  from {
    box-shadow: 0 0 4px var(--el-color-primary);
  }
  to {
    box-shadow: 0 0 12px var(--el-color-primary);
  }
}

@keyframes iconFloat {
  0%, 100% {
    transform: translateY(0);
  }
  50% {
    transform: translateY(-4px);
  }
}

@keyframes pulse {
  0% {
    transform: scale(0.95);
    box-shadow: 0 0 0 0 rgba(var(--el-color-danger-rgb), 0.7);
  }

  70% {
    transform: scale(1);
    box-shadow: 0 0 0 6px rgba(var(--el-color-danger-rgb), 0);
  }

  100% {
    transform: scale(0.95);
    box-shadow: 0 0 0 0 rgba(var(--el-color-danger-rgb), 0);
  }
}

// 暗色主题样式覆盖
:root.dark {
  --el-color-primary-light-3: var(--el-color-primary);
  --el-color-primary-light-5: var(--el-color-primary);
  --el-color-primary-light-7: var(--el-color-primary);
  --el-color-primary-light-8: var(--el-color-primary);
  --el-color-primary-light-9: rgba(var(--el-color-primary-rgb), 0.2);

  .aside {
    background: var(--el-menu-bg-color);
    box-shadow: 2px 0 12px rgba(0, 0, 0, 0.2);
  }

  .header {
    background: var(--el-bg-color);
    border-color: var(--el-border-color-light);
    box-shadow: 0 1px 4px rgba(0, 0, 0, 0.1);
  }

  .el-card {
    background: var(--el-bg-color);
    border-color: var(--el-border-color-light);

    .el-card__header {
      border-color: var(--el-border-color-light);
    }
  }

  .el-table {
    --el-table-border-color: var(--el-border-color-light);
    --el-table-header-bg-color: var(--el-fill-color-light);
    --el-table-row-hover-bg-color: var(--el-fill-color-light);

    th.el-table__cell {
      background: var(--el-fill-color-light);
    }
  }
}
</style>

<!-- 抽屉被 teleport 到 body，必须用非 scoped 样式；选择器以 .admin-nav-drawer 前缀限定 -->
<!-- the drawer is teleported to body → non-scoped styles scoped by the .admin-nav-drawer prefix -->
<style lang="scss">
.admin-nav-drawer {
  .el-drawer__body {
    display: flex;
    flex-direction: column;
    padding: 0;
    background: var(--el-menu-bg-color);
  }

  .drawer-logo {
    display: flex;
    align-items: center;
    gap: 12px;
    height: 70px;
    padding: 0 20px;
    flex-shrink: 0;
    border-bottom: 1px solid var(--el-border-color-light);

    .logo-icon {
      font-size: 26px;
      color: var(--el-color-primary);
    }

    .logo-text {
      font-size: 18px;
      font-weight: 600;
      color: var(--el-text-color-primary);
      letter-spacing: 1px;
    }
  }

  .drawer-scroll {
    flex: 1;
    min-height: 0;
  }

  .drawer-menu {
    border: none;
    padding: 12px;
    background: transparent;

    .el-sub-menu {
      .el-sub-menu__title {
        height: 52px;
        line-height: 52px;
        margin: 4px 0;
        padding: 0 14px;
        border-radius: 12px;
        font-size: 15px;
        color: var(--el-text-color-regular);
        transition: background 0.2s ease, color 0.2s ease;

        .el-icon {
          font-size: 19px;
        }

        &:hover {
          color: var(--el-color-primary);
          background: var(--el-fill-color-light);
        }
      }

      .el-menu-item {
        height: 44px;
        line-height: 44px;
        padding-left: 36px;
        font-size: 14px;
      }
    }

    .el-menu-item {
      height: 52px;
      line-height: 52px;
      margin: 4px 0;
      border-radius: 12px;
      font-size: 15px;
      color: var(--el-text-color-regular);
      transition: background 0.2s ease, color 0.2s ease;

      .el-icon {
        font-size: 19px;
      }

      // 选中态用 color-mix：--el-color-primary-light-9 在本项目暗色下不会反转
      // selected state via color-mix: primary-light-9 does not invert in this project's dark theme
      &.is-active {
        color: var(--el-color-primary);
        background: color-mix(in srgb, var(--el-color-primary) 14%, transparent);
        font-weight: 600;
      }

      &:hover {
        color: var(--el-color-primary);
        background: var(--el-fill-color-light);
      }
    }
  }
}

html.dark .admin-nav-drawer {
  .el-drawer__body {
    background: var(--el-bg-color);
  }

  .drawer-logo {
    border-bottom-color: var(--el-border-color-light);
  }
}

// 后台窄屏兜底：任何页面根节点都不撑破内容区，表格在自身容器内横向滚动
// narrow-screen safety net: page roots never exceed the content area; tables scroll inside themselves
@media (max-width: 960px) {
  .main {
    > * {
      min-width: 0;
      max-width: 100%;
    }

    .page-container {
      padding: 0;
    }

    .el-card,
    .el-card__body {
      min-width: 0;
      max-width: 100%;
    }

    .el-table {
      max-width: 100%;
    }
  }
}
</style>

<!-- 后台统一的「圆角可爱」按钮：只作用于后台，文字链接/圆形图标按钮保持原样 -->
<!-- unified pill buttons for the admin shell; text links and circle icon buttons are excluded -->
<style lang="scss">
body.admin-shell {
  .el-button:not(.is-link):not(.is-text):not(.is-circle) {
    border-radius: 999px;
    transition: transform 0.18s ease, box-shadow 0.18s ease, background-color 0.18s ease,
      border-color 0.18s ease;
  }

  .el-button:not(.is-link):not(.is-text):not(.is-circle):not(.is-disabled):hover {
    transform: translateY(-1px);
    box-shadow: 0 6px 16px rgba(15, 23, 42, 0.1);
  }

  .el-button:not(.is-link):not(.is-text):not(.is-circle):not(.is-disabled):active {
    transform: translateY(0) scale(0.97);
    box-shadow: 0 2px 6px rgba(15, 23, 42, 0.08);
  }

  /* 主按钮的阴影略强，作为页面主操作更“弹”出来 */
  .el-button--primary:not(.is-link):not(.is-text):not(.is-circle):not(.is-disabled) {
    box-shadow: 0 4px 12px color-mix(in srgb, var(--el-color-primary) 28%, transparent);
  }

  .el-button--primary:not(.is-link):not(.is-text):not(.is-circle):not(.is-disabled):hover {
    box-shadow: 0 8px 20px color-mix(in srgb, var(--el-color-primary) 34%, transparent);
  }
}

/* 暗色下阴影收敛，避免发灰 */
html.dark body.admin-shell .el-button:not(.is-link):not(.is-text):not(.is-circle):not(.is-disabled):hover {
  box-shadow: 0 6px 16px rgba(0, 0, 0, 0.45);
}
</style>
