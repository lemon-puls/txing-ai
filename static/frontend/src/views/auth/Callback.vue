<script setup>
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { CircleCloseFilled, Loading } from '@element-plus/icons-vue'
import oauthApi from '@/api/oauth'
import { useUserStore } from '@/stores/user'
import { notifyAuthResolved, showAuthDialog } from '@/utils/authPrompt'

// GitHub 授权回调落地页：拿一次性 ticket 换本地 JWT，然后跳回来源页。
// 失败时不自动弹登录框，先说明原因，用户可点「返回首页」自行重试。
// Landing page for OAuth callbacks: exchange the one-time ticket for a local
// JWT, then go back to the originating page.

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()

const status = ref('loading') // loading | error
const message = ref('')

const safePath = (p) => {
  if (!p || typeof p !== 'string') return '/'
  if (!p.startsWith('/') || p.startsWith('//')) return '/'
  return p
}

const finish = (path) => {
  router.replace(safePath(path))
}

onMounted(async () => {
  const errCode = route.query.error
  if (errCode) {
    status.value = 'error'
    message.value = String(route.query.message || 'GitHub 授权未完成，请重试')
    return
  }
  const ticket = route.query.ticket
  if (!ticket) {
    status.value = 'error'
    message.value = '登录凭据缺失，请重新发起 GitHub 登录'
    return
  }
  try {
    const res = await oauthApi.exchange(String(ticket))
    if (res && res.code === 0) {
      userStore.login(res.data)
      notifyAuthResolved()
      ElMessage.success(res.data.mode === 'bind' ? '绑定成功' : '登录成功')
      finish(res.data.redirect || '/')
      return
    }
    status.value = 'error'
    message.value = res?.msg || '登录失败，请重试'
  } catch (e) {
    status.value = 'error'
    message.value = e?.message || '登录失败，请重试'
  }
})

const backHome = () => {
  router.replace('/')
}

const retryLogin = () => {
  showAuthDialog()
  router.replace('/')
}
</script>

<template>
  <div class="oauth-callback-page">
    <div class="callback-card">
      <template v-if="status === 'loading'">
        <el-icon class="loading-icon" :size="36"><Loading /></el-icon>
        <h2>正在完成 GitHub 登录…</h2>
        <p class="hint">请稍候，马上就好</p>
      </template>
      <template v-else>
        <el-icon class="error-icon" :size="36"><CircleCloseFilled /></el-icon>
        <h2>登录未完成</h2>
        <p class="hint">{{ message }}</p>
        <div class="actions">
          <el-button @click="backHome">返回首页</el-button>
          <el-button type="primary" @click="retryLogin">重新登录</el-button>
        </div>
      </template>
    </div>
  </div>
</template>

<style scoped lang="scss">
.oauth-callback-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 24px;
  background: var(--el-bg-color-page);
}

.callback-card {
  width: 360px;
  max-width: 100%;
  padding: 32px 24px;
  border-radius: 12px;
  background: var(--el-bg-color);
  box-shadow: var(--el-box-shadow-light);
  text-align: center;

  h2 {
    margin: 12px 0 8px;
    font-size: 18px;
    color: var(--el-text-color-primary);
  }

  .hint {
    margin: 0;
    font-size: 13px;
    line-height: 1.6;
    color: var(--el-text-color-secondary);
    word-break: break-word;
  }

  .actions {
    margin-top: 20px;
    display: flex;
    gap: 12px;
    justify-content: center;
  }
}

.loading-icon {
  color: var(--el-color-primary);
  animation: spin 1s linear infinite;
}

@keyframes spin {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}

.error-icon {
  color: var(--el-color-danger);
}
</style>
