<template>
  <div class="header-layout">
    <!-- 顶部导航栏 -->
    <div class="nav-header">
      <div class="nav-content">
        <div class="nav-left">
          <div class="logo">
            <span class="logo-text">Txing AI</span>
          </div>
          <div class="nav-menu">
            <router-link to="/" class="menu-item" :class="{ 'active': $route.path === '/' }">首页</router-link>
            <router-link to="/chat" class="menu-item" active-class="active">AI 对话</router-link>
            <router-link to="/assistant" class="menu-item" active-class="active">AI 助手</router-link>
            <router-link to="/websites" class="menu-item" active-class="active">网站导航</router-link>
            <router-link to="/workflow" class="menu-item" active-class="active">AI 应用市场</router-link>
            <router-link to="/blog" class="menu-item" active-class="active">博客</router-link>
            <router-link to="/wiki" class="menu-item" active-class="active">知识库</router-link>
            <!-- deprecated: 简历优化和旅游攻略入口已迁移至 AI 应用市场，隐藏旧入口 -->
            <!-- <router-link to="/resume" class="menu-item" active-class="active">简历优化</router-link> -->
            <!-- <router-link to="/travel" class="menu-item" active-class="active">旅游攻略</router-link> -->
            <router-link to="/about" class="menu-item" active-class="active">关于作者</router-link>
          </div>
        </div>
        <div class="nav-right">
          <a href="https://github.com/lemon-puls/txing-ai" target="_blank" class="github-link">
            <el-tooltip content="在 GitHub 上查看" placement="bottom">
              <el-icon class="nav-icon"><svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 24 24"><path fill="currentColor" d="M12 2A10 10 0 0 0 2 12c0 4.42 2.87 8.17 6.84 9.5c.5.08.66-.23.66-.5v-1.69c-2.77.6-3.36-1.34-3.36-1.34c-.46-1.16-1.11-1.47-1.11-1.47c-.91-.62.07-.6.07-.6c1 .07 1.53 1.03 1.53 1.03c.87 1.52 2.34 1.07 2.91.83c.09-.65.35-1.09.63-1.34c-2.22-.25-4.55-1.11-4.55-4.92c0-1.11.38-2 1.03-2.71c-.1-.25-.45-1.29.1-2.64c0 0 .84-.27 2.75 1.02c.79-.22 1.65-.33 2.5-.33c.85 0 1.71.11 2.5.33c1.91-1.29 2.75-1.02 2.75-1.02c.55 1.35.2 2.39.1 2.64c.65.71 1.03 1.6 1.03 2.71c0 3.82-2.34 4.66-4.57 4.91c.36.31.69.92.69 1.85V21c0 .27.16.59.67.5C19.14 20.16 22 16.42 22 12A10 10 0 0 0 12 2z"/></svg></el-icon>
            </el-tooltip>
          </a>
          <UserAvatar />
        </div>
      </div>
    </div>

    <!-- 页面内容 -->
    <div class="layout-content">
      <router-view />
    </div>
  </div>
</template>

<script setup>
import { defineOptions } from 'vue'
import { useRoute } from 'vue-router'
import UserAvatar from '@/components/common/UserAvatar.vue'

defineOptions({
  name: 'HeaderLayout'
})

const route = useRoute()
</script>

<style lang="scss" scoped>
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
  border-bottom: 1px solid rgba(255, 255, 255, 0.1);
  background-color: var(--el-bg-color);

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

      .logo {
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
          transition: color 0.3s ease;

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

.layout-content {
  flex: 1;
  display: flex;
  flex-direction: column;
}
</style>
