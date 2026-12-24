import {createRouter, createWebHistory} from 'vue-router'
import {ElMessage} from "element-plus";
import {hasRole} from "@/utils/auth.js";
import { useUserStore } from '@/stores/user'
import { useSiteFeatureStore } from '@/stores/siteFeatures'

// 旧 hash 链接兼容：/dash/#/about -> /dash/about
// Legacy hash URL redirect; keep old bookmarks working after switching to history mode.
if (window.location.hash.startsWith('#/')) {
  const legacyPath = window.location.hash.slice(1)
  const base = import.meta.env.BASE_URL.replace(/\/$/, '')
  window.history.replaceState(null, '', `${base}${legacyPath}`)
}

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/',
      component: () => import('@/layouts/BlankLayout.vue'),
      children: [
        {
          path: '', // 默认路由为欢迎页
          name: 'welcome',
          component: () => import('@/views/welcome-page.vue'),
          meta: {
            title: '欢迎',
            icon: 'home'
          }
        },
        {
          path: 'assistant',
          name: 'assistant',
          component: () => import('@/layouts/HeaderLayout.vue'),
          meta: { feature: 'assistant' },
          children: [
            {
              path: '',
              component: () => import('@/views/assistant/index.vue'),
              meta: {
                title: '首页',
                icon: 'home'
              }
            }
          ]
        },
        {
          path: 'chat',
          name: 'chat',
          component: () => import('@/views/chat/index.vue'),
          meta: {
            title: '智能对话',
            icon: 'chat',
            feature: 'chat'
          }
        },
        {
          path: 'test',
          name: 'test',
          component: () => import('@/views/test/index.vue'),
          meta: {
            title: '智能对话',
            icon: 'chat'
          }
        },
        {
          path: '/profile',
          name: 'Profile',
          component: () => import('@/views/profile/index.vue'),
          meta: {
            title: '个人中心'
          }
        },
        {
          path: 'websites',
          name: 'WebsitesPage',
          component: () => import('@/layouts/HeaderLayout.vue'),
          meta: { feature: 'websites' },
          children: [
            {
              path: '',
              component: () => import('@/views/websites/index.vue'),
              meta: {
                title: '网站导航',
                icon: 'link'
              }
            }
          ]
        },
        // @deprecated 旧简历优化入口，功能已迁移至 AI 应用市场（workflow），保留路由以兼容书签/链接
        // {
        //   path: 'resume',
        //   name: 'resume',
        //   component: () => import('@/layouts/HeaderLayout.vue'),
        //   children: [
        //     {
        //       component: () => import('@/views/resume/index.vue'),
        //       path: '',
        //       meta: {
        //         title: 'AI简历优化',
        //         icon: 'document'
        //       }
        //     }
        //   ]
        // },
        // @deprecated 旧旅游攻略入口，功能已迁移至 AI 应用市场（workflow），保留路由以兼容书签/链接
        // {
        //   path: 'travel',
        //   name: 'travel',
        //   component: () => import('@/layouts/HeaderLayout.vue'),
        //   children: [
        //     {
        //       component: () => import('@/views/travel/index.vue'),
        //       path: '',
        //       meta: {
        //         title: 'AI旅游攻略',
        //         icon: 'document'
        //       }
        //     }
        //   ]
        // },
        {
          path: 'about',
          name: 'about',
          component: () => import('@/layouts/HeaderLayout.vue'),
          meta: { feature: 'about' },
          children: [
            {
              component: () => import('@/views/about/index.vue'),
              path: '',
              meta: {
                title: '关于作者',
                icon: 'user'
              }
            }
          ]
        },
        {
          path: 'workflow',
          name: 'workflowMarket',
          component: () => import('@/layouts/HeaderLayout.vue'),
          meta: { feature: 'workflow' },
          children: [
            {
              path: '',
              component: () => import('@/views/workflow/Market.vue'),
              meta: {
                title: 'AI 应用市场',
                icon: 'Share'
              }
            }
          ]
        },
        {
          path: 'workflow/:id/execute',
          name: 'workflowExecute',
          component: () => import('@/views/workflow/Execute.vue'),
          meta: {
            title: 'AI 应用',
            icon: 'Share',
            feature: 'workflow'
          }
        },
        {
          path: 'wiki',
          component: () => import('@/layouts/HeaderLayout.vue'),
          meta: { feature: 'wiki' },
          children: [
            {
              path: '',
              name: 'WikiHome',
              component: () => import('@/views/wiki/index.vue'),
              meta: { title: '知识库' }
            },
            {
              path: 'graph',
              name: 'WikiGraph',
              component: () => import('@/views/wiki/Graph.vue'),
              meta: { title: '知识图谱' }
            },
            {
              path: ':slug',
              name: 'WikiPage',
              component: () => import('@/views/wiki/Detail.vue'),
              meta: { title: '知识库' }
            }
          ]
        },
        {
          path: 'hotspot',
          component: () => import('@/layouts/HeaderLayout.vue'),
          meta: { feature: 'hotspot' },
          children: [
            {
              path: '',
              name: 'BlogHotspot',
              component: () => import('@/views/blog/Hotspot.vue'),
              meta: {
                title: '技术热点'
              }
            }
          ]
        },
        {
          path: 'blog',
          component: () => import('@/layouts/HeaderLayout.vue'),
          meta: { feature: 'blog' },
          children: [
            {
              path: '',
              name: 'BlogList',
              component: () => import('@/views/blog/index.vue'),
              meta: {
                title: '博客',
                icon: 'Document'
              }
            },
            {
              path: 'archive',
              name: 'BlogArchive',
              component: () => import('@/views/blog/Archive.vue'),
              meta: {
                title: '博客归档'
              }
            },
            {
              path: 'series/:slug',
              name: 'BlogSeries',
              component: () => import('@/views/blog/Series.vue'),
              meta: {
                title: '博客系列'
              }
            },
            {
              path: 'tags/:slug',
              name: 'BlogTag',
              component: () => import('@/views/blog/Tag.vue'),
              meta: {
                title: '博客标签'
              }
            },
            {
              path: ':slug',
              name: 'BlogDetail',
              component: () => import('@/views/blog/Detail.vue'),
              meta: {
                title: '博客文章'
              }
            }
          ]
        }
      ]
    },
    {
      path: '/admin',
      component: () => import('@/layouts/AdminLayout.vue'),
      meta: {
        roles: ['admin']  // 需要 admin 角色
      },
      children: [
        {
          path: '',
          name: 'dashboard',
          component: () => import('@/views/admin/dashboard/index.vue'),
          meta: {
            title: '控制台',
            icon: 'DataLine',
            roles: ['admin']
          }
        },
        {
          path: 'ops-assistant',
          name: 'OpsAssistant',
          component: () => import('@/views/admin/ops/OpsAssistant.vue'),
          meta: {
            title: '运营助手',
            icon: 'MagicStick',
            roles: ['admin']
          }
        },
        {
          path: 'ops-skills',
          name: 'OpsSkillsManage',
          component: () => import('@/views/admin/ops/SkillsManage.vue'),
          meta: {
            title: 'Skills 管理',
            icon: 'Collection',
            roles: ['admin']
          }
        },
        {
          path: 'users',
          name: 'users',
          component: () => import('@/views/admin/user/UserList.vue'),
          meta: {
            title: '用户管理',
            icon: 'user',
            roles: ['admin']
          }
        },
        {
          path: 'models',
          name: 'models',
          component: () => import('@/views/admin/model/ModelList.vue'),
          meta: {
            title: '模型管理',
            icon: 'cpu',
            roles: ['admin']
          }
        },
        {
          path: 'channels',
          name: 'channels',
          component: () => import('@/views/admin/channel/ChannelList.vue'),
          meta: {
            title: '渠道管理',
            icon: 'Connection',
            roles: ['admin']
          }
        },
        {
          path: 'preset',
          name: 'PresetList',
          component: () => import('@/views/admin/preset/PresetList.vue'),
          meta: {
            title: 'AI 助手管理',
            icon: 'MagicStick', // Robot 并非 Element Plus 图标，原值渲染为空
            roles: ['admin']
          }
        },
        {
          path: 'workflow',
          name: 'WorkflowList',
          component: () => import('@/views/admin/workflow/WorkflowList.vue'),
          meta: {
            title: '工作流管理',
            icon: 'Share',
            roles: ['admin']
          }
        },
        {
          path: 'workflow/editor/:id?',
          name: 'WorkflowEditor',
          component: () => import('@/views/admin/workflow/WorkflowEditor.vue'),
          meta: {
            title: '工作流编辑',
            roles: ['admin'],
            fullscreen: true // 沉浸式编辑：隐藏后台侧边栏与顶栏
          }
        },
        {
          path: 'workflow/templates',
          name: 'TemplateMarket',
          component: () => import('@/views/admin/workflow/TemplateMarket.vue'),
          meta: {
            title: '模板市场',
            roles: ['admin']
          }
        },
        {
          path: 'websites',
          name: 'AdminWebsites',
          component: () => import('@/views/admin/websites/WebsiteList.vue'),
          meta: {
            title: '网站导航管理',
            icon: 'Link',
            roles: ['admin']
          }
        },
        {
          path: 'about',
          name: 'AdminAbout',
          component: () => import('@/views/admin/about/AboutMeAdmin.vue'),
          meta: {
            title: '关于我页面',
            icon: 'UserFilled',
            roles: ['admin']
          }
        },
        {
          path: 'site-features',
          name: 'AdminSiteFeatures',
          component: () => import('@/views/admin/site/FeatureSettings.vue'),
          meta: {
            title: '客户端功能',
            icon: 'Switch',
            roles: ['admin']
          }
        },
        {
          path: 'wiki',
          name: 'AdminWiki',
          component: () => import('@/views/admin/wiki/WikiAdmin.vue'),
          meta: {
            title: '知识库管理',
            icon: 'Collection',
            roles: ['admin']
          }
        },
        {
          path: 'blog',
          name: 'AdminBlog',
          component: () => import('@/views/admin/blog/BlogList.vue'),
          meta: {
            title: '文章管理',
            icon: 'Document',
            roles: ['admin']
          }
        },
        {
          path: 'blog/editor/:id?',
          name: 'AdminBlogEditor',
          component: () => import('@/views/admin/blog/BlogEditor.vue'),
          meta: {
            title: '博客编辑',
            roles: ['admin'],
            fullscreen: true // 沉浸式编辑：隐藏后台侧边栏与顶栏
          }
        },
        {
          path: 'blog/stats',
          name: 'AdminBlogStats',
          component: () => import('@/views/admin/blog/BlogStats.vue'),
          meta: {
            title: '数据统计',
            roles: ['admin']
          }
        },
        {
          path: 'blog/hotspot',
          name: 'AdminBlogHotspot',
          component: () => import('@/views/admin/blog/BlogHotspot.vue'),
          meta: {
            title: '热点管理',
            icon: 'AlarmClock',
            roles: ['admin']
          }
        },
        {
          path: 'blog/sync',
          name: 'AdminBlogSync',
          component: () => import('@/views/admin/blog/BlogSyncSettings.vue'),
          meta: {
            title: '同步平台',
            icon: 'Link',
            roles: ['admin']
          }
        },
        {
          path: 'blog/series',
          name: 'AdminBlogSeries',
          component: () => import('@/views/admin/blog/BlogSeries.vue'),
          meta: {
            title: '系列管理',
            roles: ['admin']
          }
        },
        {
          path: 'blog/themes',
          name: 'AdminBlogThemes',
          component: () => import('@/views/admin/blog/BlogThemes.vue'),
          meta: {
            title: '主题管理',
            roles: ['admin']
          }
        }
      ]
    },
    {
      // 兼容旧链接/书签：站内没有独立登录页（登录是弹窗），回到首页由页面自行唤起
      path: '/login',
      redirect: '/',
      meta: {
        title: '登录'
      }
    },
    {
      // 第三方登录回调落地页（GitHub OAuth）：全屏独立布局
      path: '/auth/callback',
      name: 'OAuthCallback',
      component: () => import('@/views/auth/Callback.vue'),
      meta: {
        title: '登录中'
      }
    },
    {
      path: '/403',
      name: 'Forbidden',
      component: () => import('@/views/error/403.vue'),
      meta: {
        title: '访问被拒绝'
      }
    },
    // 404 兜底：未匹配路径不再渲染永久空白页 / catch-all: unmatched paths no longer render a blank page forever
    {
      path: '/:pathMatch(.*)*',
      name: 'NotFound',
      component: () => import('@/views/error/404.vue'),
      meta: {
        title: '页面不存在'
      }
    }
  ],
})



// 路由懒加载期间的友好加载页：超 150ms 才显示，避免快速导航闪现
// Friendly loading splash for lazy chunks: shown only after 150ms so fast navigations don't flash it
let routeLoadingTimer = null
const showAppLoading = () => document.getElementById('app-loading')?.classList.remove('is-hidden')
const hideAppLoading = () => {
  clearTimeout(routeLoadingTimer)
  document.getElementById('app-loading')?.classList.add('is-hidden')
}

// 全局路由守卫
router.beforeEach(async (to, from, next) => {
  routeLoadingTimer = setTimeout(showAppLoading, 150)
  const userStore = useUserStore()
  const isLoggedIn = userStore.isLoggedIn

  // 客户端功能开关：先加载再判定，关闭的功能隐藏导航且直接访问回首页
  // Client feature flags: load before route check; disabled pages redirect home.
  const siteFeatureStore = useSiteFeatureStore()
  await siteFeatureStore.load()
  const requiredFeature = to.meta.feature
  if (requiredFeature && !siteFeatureStore.isEnabled(requiredFeature)) {
    ElMessage({
      message: '该功能暂未开放',
      type: 'warning',
      duration: 2000
    })
    next('/')
    return
  }

  // 检查路由是否需要角色权限
  // Check if route requires role permission
  const requiredRoles = to.matched.map(record => record.meta.roles).filter(Boolean)[0]

  if (requiredRoles) {
    // 如果需要角色权限但用户未登录，重定向到登录页
    // If role permission is required but user is not logged in, redirect to login page
    if (!isLoggedIn) {
      ElMessage({
        message: '请先登录',
        type: 'warning',
        duration: 2000
      })
      // Go back to home page
      next(`/`)
      return
    }

    // 检查用户是否具有所需角色
    // Check if user has required roles
    if (!hasRole(userStore.userRoles, requiredRoles)) {
      ElMessage({
        message: '您没有权限访问该页面',
        type: 'warning',
        duration: 2000
      })
      next('/403')
      return
    }
  }

  // 其他情况放行
  // Allow access in other cases
  next()
})

// 路由就绪/出错都要收起加载页 / hide the splash once the route resolves or errors
router.afterEach(hideAppLoading)
router.onError(hideAppLoading)

export default router
