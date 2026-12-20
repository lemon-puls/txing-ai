<script setup>
import { ref, watch, computed } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import {
  User,
  Lock,
  Message,
  Key
} from '@element-plus/icons-vue'
import { defaultApi } from "@/api/index.js";
import accountApi from '@/api/account'
import oauthApi from '@/api/oauth'
import { useUserStore } from '@/stores/user'

// 获取 user store
const userStore = useUserStore()
const route = useRoute()

// 弹窗显示状态
const props = defineProps({
  modelValue: {
    type: Boolean,
    default: false
  }
})

const emit = defineEmits(['update:modelValue', 'login-success'])

// 表单数据
const form = ref({
  username: '',
  email: '',
  password: '',
  confirmPassword: '',
  captcha: '',
  code: '',
  newPassword: '',
  confirmNewPassword: ''
})

// 登录表单校验规则
const loginRules = {
  username: [
    { required: true, message: '请输入用户名', trigger: 'blur' },
    { min: 3, max: 20, message: '长度在 3 到 20 个字符', trigger: 'blur' }
  ],
  password: [
    { required: true, message: '请输入密码', trigger: 'blur' },
    { min: 6, max: 20, message: '长度在 6 到 20 个字符', trigger: 'blur' }
  ],
  captcha: [
    { required: true, message: '请输入验证码', trigger: 'blur' },
    { len: 4, message: '验证码长度为 4 位', trigger: 'blur' }
  ]
}

// 注册表单校验规则
const registerRules = {
  username: [
    { required: true, message: '请输入用户名', trigger: 'blur' },
    { min: 3, max: 20, message: '长度在 3 到 20 个字符', trigger: 'blur' }
  ],
  email: [
    { required: true, message: '请输入邮箱地址', trigger: 'blur' },
    { type: 'email', message: '请输入正确的邮箱地址', trigger: 'blur' }
  ],
  password: [
    { required: true, message: '请输入密码', trigger: 'blur' },
    { min: 6, max: 20, message: '长度在 6 到 20 个字符', trigger: 'blur' }
  ],
  confirmPassword: [
    { required: true, message: '请再次输入密码', trigger: 'blur' },
    {
      validator: (rule, value, callback) => {
        if (value !== form.value.password) {
          callback(new Error('两次输入密码不一致'))
        } else {
          callback()
        }
      },
      trigger: 'blur'
    }
  ],
  captcha: [
    { required: true, message: '请输入验证码', trigger: 'blur' },
    { len: 4, message: '验证码长度为 4 位', trigger: 'blur' }
  ]
}

// 找回密码表单校验规则
const forgotRules = {
  email: [
    { required: true, message: '请输入邮箱地址', trigger: 'blur' },
    { type: 'email', message: '请输入正确的邮箱地址', trigger: 'blur' }
  ],
  captcha: [
    { required: true, message: '请输入验证码', trigger: 'blur' },
    { len: 4, message: '验证码长度为 4 位', trigger: 'blur' }
  ],
  code: [
    { required: true, message: '请输入邮箱验证码', trigger: 'blur' },
    { pattern: /^\d{6}$/, message: '邮箱验证码为 6 位数字', trigger: 'blur' }
  ],
  newPassword: [
    { required: true, message: '请输入新密码', trigger: 'blur' },
    { min: 6, max: 32, message: '长度在 6 到 32 个字符', trigger: 'blur' }
  ],
  confirmNewPassword: [
    { required: true, message: '请再次输入新密码', trigger: 'blur' },
    {
      validator: (rule, value, callback) => {
        if (value !== form.value.newPassword) {
          callback(new Error('两次输入密码不一致'))
        } else {
          callback()
        }
      },
      trigger: 'blur'
    }
  ]
}

// 计算当前使用的校验规则
const rules = computed(() => {
  if (activeTab.value === 'login') return loginRules
  if (activeTab.value === 'forgot') return forgotRules
  return registerRules
})

// 表单引用
const formRef = ref(null)

// 加载状态
const loading = ref(false)

// 找回密码：发送验证码状态与倒计时
const codeSending = ref(false)
const codeCooldown = ref(0)
let codeCooldownTimer = null

// 记住我选项
const rememberMe = ref(false)

// 当前激活标签页
const activeTab = ref('login')

// 验证码相关数据
const captchaImage = ref('')
const captchaId = ref('')

// 第三方登录：可用性由后端配置决定（未配置 client_id/secret 时不展示入口）
const githubEnabled = ref(false)
const githubLoading = ref(false)
let providersLoaded = false

const loadProviders = async () => {
  if (providersLoaded) return
  try {
    const res = await oauthApi.providers()
    if (res && res.code === 0) {
      githubEnabled.value = !!res.data?.github
      providersLoaded = true
    }
  } catch (e) {
    // 探测失败按不可用处理，不影响账号密码登录
    console.warn('第三方登录可用性探测失败', e)
  }
}

// 跳转 GitHub 授权：整页跳转，回来时落在 /auth/callback
const loginWithGithub = () => {
  githubLoading.value = true
  const current = route.fullPath
  const redirect = current && !current.startsWith('/auth/callback') ? current : '/'
  window.location.href = oauthApi.githubLoginUrl(redirect)
}

// 获取验证码
const getCaptcha = async () => {
  try {
    const res = await defaultApi.apiCaptchaGet()
    if (res.code === 0) {
      captchaImage.value = res.data.image
      captchaId.value = res.data.id
    } else {
      ElMessage.error(res.msg || '获取验证码失败')
    }
  } catch (error) {
    console.error('获取验证码失败:', error)
    ElMessage.error('获取验证码失败')
  }
}

// 监听弹窗显示状态，显示时获取验证码
watch(() => props.modelValue, (newVal) => {
  if (newVal) {
    getCaptcha()
    resetForm()
    loadProviders()
  }
})

// 重置表单
const resetForm = () => {
  if (formRef.value) {
    formRef.value.resetFields()
  }
  form.value = {
    username: '',
    email: '',
    password: '',
    confirmPassword: '',
    captcha: '',
    code: '',
    newPassword: '',
    confirmNewPassword: ''
  }
}

// 关闭弹窗
const closeDialog = () => {
  emit('update:modelValue', false)
  resetForm()
}

// 发送找回密码邮箱验证码
const startCodeCooldown = () => {
  codeCooldown.value = 60
  clearInterval(codeCooldownTimer)
  codeCooldownTimer = setInterval(() => {
    codeCooldown.value -= 1
    if (codeCooldown.value <= 0) {
      clearInterval(codeCooldownTimer)
      codeCooldownTimer = null
    }
  }, 1000)
}

const sendResetCode = async () => {
  if (!formRef.value || codeSending.value || codeCooldown.value > 0) return
  try {
    await formRef.value.validateField(['email', 'captcha'])
  } catch {
    return
  }
  codeSending.value = true
  try {
    const res = await accountApi.forgotPassword({
      email: form.value.email,
      captchaId: captchaId.value,
      captcha: form.value.captcha
    })
    if (res.code === 0) {
      ElMessage.success(res.msg || '验证码已发送，请查收邮件')
      startCodeCooldown()
      // 图形验证码已被消费，刷新并清空，方便 60s 后或出错时重新发送
      form.value.captcha = ''
      getCaptcha()
    } else {
      ElMessage.error(res.msg || '验证码发送失败')
      getCaptcha()
    }
  } catch (error) {
    console.error('发送验证码失败:', error)
    ElMessage.error(error?.message || '验证码发送失败')
  } finally {
    codeSending.value = false
  }
}

// 提交处理
const handleSubmit = async () => {
  if (!formRef.value) return

  try {
    if (activeTab.value === 'forgot') {
      // 找回密码：只校验重置所需字段（图形验证码在发送验证码时校验）
      await formRef.value.validateField(['email', 'code', 'newPassword', 'confirmNewPassword'])
      loading.value = true
      const res = await accountApi.resetPassword({
        email: form.value.email,
        code: form.value.code,
        new_password: form.value.newPassword
      })
      if (res.code === 0) {
        ElMessage.success('密码重置成功，请使用新密码登录')
        activeTab.value = 'login'
        resetForm()
        getCaptcha()
      } else {
        ElMessage.error(res.msg || '密码重置失败')
      }
      return
    }

    // 登录/注册表单验证
    await formRef.value.validate()
    loading.value = true

    if (activeTab.value === 'login') {
      // 登录请求
      const loginData = {
        username: form.value.username,
        password: form.value.password,
        captchaId: captchaId.value,
        captcha: form.value.captcha,
        rememberMe: rememberMe.value
      }

      const res = await defaultApi.apiUserLoginPost(loginData)
      if (res.code === 0) {
        // 保存用户信息和 token
        userStore.login(res.data)
        ElMessage.success('登录成功')
        emit('login-success', res.data)
        closeDialog()
      } else {
        ElMessage.error(res.msg || '登录失败')
        getCaptcha() // 刷新验证码
      }
    } else {
      // 注册请求
      const registerData = {
        username: form.value.username,
        email: form.value.email,
        password: form.value.password,
        captchaId: captchaId.value,
        captcha: form.value.captcha
      }

      const res = await defaultApi.apiUserRegisterPost(registerData)
      if (res.code === 0) {
        ElMessage.success('注册成功，请登录')
        activeTab.value = 'login'
        resetForm()
        getCaptcha()
      } else {
        ElMessage.error(res.msg || '注册失败')
        getCaptcha() // 刷新验证码
      }
    }
  } catch (error) {
    console.error('表单提交失败:', error)
    // 表单校验失败时 error 为字段对象集合，不弹全局错误
    if (error?.message) {
      ElMessage.error(error.message)
    }
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <!-- 使用 Teleport 将弹窗内容传送到 body 元素上 -->
  <Teleport to="body">
    <!-- 外层淡出过渡：backdrop-filter 的遮罩层必须以 opacity 动画正常释放，
         直接 v-show→display:none 瞬拆会触发 Chromium 合成器残留（模糊层不消失，
         后续页面像蒙了一层灰）。见仓库记忆 webgl-overlay-gotchas 同类问题 -->
    <!-- Outer fade: a backdrop-filter layer must be released via an opacity
         transition; tearing it down with display:none leaves a stale blur
         layer over whatever page renders next (Chromium compositor bug) -->
    <Transition name="auth-fade">
      <div class="auth-wrapper" v-show="modelValue">
        <!-- 玻璃拟态背景 -->
        <div class="auth-backdrop" @click.self="closeDialog"></div>

        <!-- 弹窗主体 -->
        <Transition name="zoom">
          <div class="auth-dialog" v-show="modelValue">
            <!-- Logo 区域 -->
            <div class="logo-container">
            <div class="logo-text">
              <span class="gradient-text">Txing</span>
              <span class="ai-text">AI</span>
            </div>
            <div class="slogan">智能助手，助你远航</div>
          </div>

          <!-- 标签页切换 -->
          <el-tabs v-model="activeTab" class="modern-tabs">
            <el-tab-pane label="登录" name="login">
              <!-- 登录表单 -->
              <el-form
                ref="formRef"
                :model="form"
                :rules="rules"
                @submit.prevent="handleSubmit"
                class="modern-form"
              >
                <el-form-item prop="username">
                  <el-input
                    v-model="form.username"
                    placeholder="用户名"
                    :prefix-icon="User"
                  />
                </el-form-item>

                <el-form-item prop="password">
                  <el-input
                    v-model="form.password"
                    type="password"
                    placeholder="密码"
                    show-password
                    :prefix-icon="Lock"
                  />
                </el-form-item>

                <div class="captcha-group">
                  <el-form-item prop="captcha" style="margin-bottom: 0; flex: 1;">
                    <el-input
                      v-model="form.captcha"
                      placeholder="验证码"
                      :prefix-icon="Key"
                    />
                  </el-form-item>
                  <img
                    :src="captchaImage"
                    class="captcha-image"
                    alt="验证码"
                    @click="getCaptcha"
                    title="点击刷新验证码"
                  />
                </div>

                <div class="form-footer">
                  <el-checkbox v-model="rememberMe">记住我</el-checkbox>
                  <el-button type="text" class="forget-btn" @click="activeTab = 'forgot'">忘记密码？</el-button>
                </div>
              </el-form>
            </el-tab-pane>

            <el-tab-pane label="注册" name="register">
              <!-- 注册表单 -->
              <el-form
                ref="formRef"
                :model="form"
                :rules="rules"
                @submit.prevent="handleSubmit"
                class="modern-form"
              >
                <el-form-item prop="username">
                  <el-input
                    v-model="form.username"
                    placeholder="用户名"
                    :prefix-icon="User"
                  />
                </el-form-item>

                <el-form-item prop="email">
                  <el-input
                    v-model="form.email"
                    placeholder="邮箱"
                    :prefix-icon="Message"
                  />
                </el-form-item>

                <el-form-item prop="password">
                  <el-input
                    v-model="form.password"
                    type="password"
                    placeholder="密码"
                    show-password
                    :prefix-icon="Lock"
                  />
                </el-form-item>

                <el-form-item prop="confirmPassword">
                  <el-input
                    v-model="form.confirmPassword"
                    type="password"
                    placeholder="确认密码"
                    show-password
                    :prefix-icon="Lock"
                  />
                </el-form-item>

                <div class="captcha-group">
                  <el-form-item prop="captcha" style="margin-bottom: 0; flex: 1;">
                    <el-input
                      v-model="form.captcha"
                      placeholder="验证码"
                      :prefix-icon="Key"
                    />
                  </el-form-item>
                  <img
                    :src="captchaImage"
                    class="captcha-image"
                    alt="验证码"
                    @click="getCaptcha"
                    title="点击刷新验证码"
                  />
                </div>
              </el-form>
            </el-tab-pane>

            <el-tab-pane label="找回密码" name="forgot">
              <!-- 找回密码表单 -->
              <el-form
                ref="formRef"
                :model="form"
                :rules="rules"
                @submit.prevent="handleSubmit"
                class="modern-form"
              >
                <el-form-item prop="email">
                  <el-input
                    v-model="form.email"
                    placeholder="注册邮箱"
                    :prefix-icon="Message"
                    autocomplete="email"
                  />
                </el-form-item>

                <div class="captcha-group">
                  <el-form-item prop="captcha" style="margin-bottom: 0; flex: 1;">
                    <el-input
                      v-model="form.captcha"
                      placeholder="图形验证码"
                      :prefix-icon="Key"
                    />
                  </el-form-item>
                  <img
                    :src="captchaImage"
                    class="captcha-image"
                    alt="验证码"
                    @click="getCaptcha"
                    title="点击刷新验证码"
                  />
                </div>

                <div class="code-group">
                  <el-form-item prop="code" style="margin-bottom: 0; flex: 1;">
                    <el-input
                      v-model="form.code"
                      placeholder="邮箱验证码"
                      :prefix-icon="Message"
                      maxlength="6"
                      autocomplete="one-time-code"
                    />
                  </el-form-item>
                  <el-button
                    class="send-code-btn"
                    :loading="codeSending"
                    :disabled="codeCooldown > 0"
                    @click="sendResetCode"
                  >
                    {{ codeCooldown > 0 ? `${codeCooldown}s 后重发` : '发送验证码' }}
                  </el-button>
                </div>

                <el-form-item prop="newPassword">
                  <el-input
                    v-model="form.newPassword"
                    type="password"
                    placeholder="新密码"
                    show-password
                    :prefix-icon="Lock"
                    autocomplete="new-password"
                  />
                </el-form-item>

                <el-form-item prop="confirmNewPassword">
                  <el-input
                    v-model="form.confirmNewPassword"
                    type="password"
                    placeholder="确认新密码"
                    show-password
                    :prefix-icon="Lock"
                    autocomplete="new-password"
                  />
                </el-form-item>
              </el-form>
            </el-tab-pane>
          </el-tabs>

          <!-- 操作按钮 -->
          <div class="dialog-footer">
            <el-button
              type="primary"
              @click="handleSubmit"
              class="submit-button"
              :loading="loading"
            >
              {{ activeTab === 'login' ? '登 录' : activeTab === 'forgot' ? '重置密码' : '注 册' }}
            </el-button>
          </div>

          <!-- 第三方登录入口：后端未配置 OAuth 时不展示 -->
          <template v-if="githubEnabled && activeTab !== 'forgot'">
            <div class="oauth-divider"><span>或</span></div>
            <el-button
              class="github-login-btn"
              :loading="githubLoading"
              @click="loginWithGithub"
            >
              <svg v-if="!githubLoading" class="github-icon" viewBox="0 0 24 24" width="18" height="18" aria-hidden="true">
                <path fill="currentColor" d="M12 2A10 10 0 0 0 2 12c0 4.42 2.87 8.17 6.84 9.5.5.08.66-.23.66-.5v-1.69c-2.77.6-3.36-1.34-3.36-1.34-.46-1.16-1.11-1.47-1.11-1.47-.91-.62.07-.6.07-.6 1 .07 1.53 1.03 1.53 1.03.87 1.52 2.34 1.07 2.91.83.09-.65.35-1.09.63-1.34-2.22-.25-4.55-1.11-4.55-4.92 0-1.11.38-2 1.03-2.71-.1-.25-.45-1.29.1-2.64 0 0 .84-.27 2.75 1.02a9.5 9.5 0 0 1 5 0c1.91-1.29 2.75-1.02 2.75-1.02.55 1.35.2 2.39.1 2.64.65.71 1.03 1.6 1.03 2.71 0 3.82-2.34 4.66-4.57 4.91.36.31.69.92.69 1.85V21c0 .27.16.59.67.5C19.14 20.16 22 16.42 22 12A10 10 0 0 0 12 2z"/>
              </svg>
              <span>使用 GitHub 登录</span>
            </el-button>
            <p class="oauth-hint">GitHub 访问异常时，请使用账号密码登录</p>
          </template>
          </div>
        </Transition>
      </div>
    </Transition>
  </Teleport>
</template>

<style lang="scss">
.auth-wrapper {
  position: fixed;
  top: 0;
  left: 0;
  width: 100vw;
  height: 100vh;
  display: flex;
  justify-content: center;
  align-items: center;
  z-index: 1000;
}

.auth-backdrop {
  position: fixed;
  top: 0;
  left: 0;
  width: 100vw;
  height: 100vh;
  background-color: rgba(0, 0, 0, 0.65);
  backdrop-filter: blur(5px);
  z-index: -1;
}

.auth-dialog {
  width: 400px;
  max-width: 90%;
  max-height: 90vh;
  overflow-y: auto;
  background: var(--el-bg-color);
  border-radius: 12px;
  box-shadow: 0 8px 30px rgba(0, 0, 0, 0.15);
  padding: 24px;
  position: relative;
  z-index: 2;
}

/* 炫酷的弹窗动画 */
.zoom-enter-active,
.zoom-leave-active {
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
}
.zoom-enter-from,
.zoom-leave-to {
  opacity: 0;
  transform: scale(0.9);
}

/* 遮罩层淡入淡出：给 backdrop-filter 的合成层一个正常的释放动画，
   防止 display:none 瞬拆后模糊层残留在后续页面上（Chromium 合成器 bug） */
/* Fade the backdrop so the backdrop-filter compositor layer is released
   gracefully instead of leaving a stale blur over the next page */
.auth-fade-enter-active,
.auth-fade-leave-active {
  transition: opacity 0.28s ease;
}
.auth-fade-enter-from,
.auth-fade-leave-to {
  opacity: 0;
}

.logo-container {
  text-align: center;
  margin-bottom: 24px;
  position: relative;
}

.logo-text {
  font-size: 36px;
  font-weight: bold;
  margin-bottom: 8px;

  .gradient-text {
    background: linear-gradient(135deg, #5BE49B, #00A7E1);
    -webkit-background-clip: text;
    -webkit-text-fill-color: transparent;
  }

  .ai-text {
    color: #333;
    margin-left: 4px;
  }
}

.slogan {
  font-size: 14px;
  color: #666;
}

.modern-tabs {
  :deep(.el-tabs__nav-wrap::after) {
    display: none;
  }

  :deep(.el-tabs__active-bar) {
    height: 3px;
    border-radius: 3px;
    background: linear-gradient(90deg, #5BE49B, #00A7E1);
  }

  :deep(.el-tabs__item) {
    font-size: 16px;
    color: #666;

    &.is-active {
      color: #00A7E1;
      font-weight: 600;
    }
  }
}

.modern-form {
  margin-top: 24px;

  :deep(.el-input__wrapper) {
    border-radius: 12px;
    box-shadow: 0 2px 8px rgba(0, 0, 0, 0.05);
    padding: 8px 16px;
  }

  :deep(.el-input__prefix-icon) {
    font-size: 18px;
    color: #999;
  }
}

.captcha-group {
  display: flex;
  gap: 12px;
  margin-bottom: 16px;

  .el-input {
    flex: 1;
  }
}

.code-group {
  display: flex;
  gap: 12px;
  margin-bottom: 16px;

  .el-input {
    flex: 1;
  }

  .send-code-btn {
    flex-shrink: 0;
    min-width: 112px;
    border-radius: 12px;
  }
}

.captcha-image {
  height: 40px;
  border-radius: 12px;
  cursor: pointer;
  transition: transform 0.3s;

  &:hover {
    transform: scale(1.05);
    opacity: 0.8;
  }
}

.form-footer {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin: 16px 0;
}

.forget-btn {
  color: #00A7E1;

  &:hover {
    color: #5BE49B;
  }
}

.submit-button {
  width: 100%;
  height: 44px;
  border-radius: 12px;
  font-size: 16px;
  font-weight: 600;
  letter-spacing: 2px;
  background: linear-gradient(135deg, #5BE49B, #00A7E1);
  border: none;

  &:hover {
    transform: translateY(-1px);
    box-shadow: 0 4px 12px rgba(0, 167, 225, 0.3);
  }
}

/* 第三方登录：分隔线 + GitHub 按钮 */
.oauth-divider {
  display: flex;
  align-items: center;
  gap: 12px;
  margin: 18px 0 14px;
  color: var(--el-text-color-secondary);
  font-size: 12px;

  &::before,
  &::after {
    content: '';
    flex: 1;
    height: 1px;
    background: var(--el-border-color-lighter);
  }
}

.github-login-btn {
  /* 直接覆盖 Element Plus 的按钮配色变量：暗色主题下 EP 会用自己的
     --el-button-text-color 压过 color，单写 color 会出现浅底浅字 */
  /* Override EP's button CSS vars: in dark mode EP's own text color wins over
     a plain `color` declaration, which produced light text on a light button */
  --el-button-text-color: #ffffff;
  --el-button-bg-color: #24292f;
  --el-button-border-color: #24292f;
  --el-button-hover-text-color: #ffffff;
  --el-button-hover-bg-color: #32383f;
  --el-button-hover-border-color: #32383f;
  --el-button-active-text-color: #ffffff;
  --el-button-active-bg-color: #32383f;
  --el-button-active-border-color: #32383f;

  width: 100%;
  height: 40px;
  border-radius: 12px;
  font-size: 14px;
  font-weight: 500;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  /* EP 暗色主题用高特异性规则（:root.dark .el-button:not(...)）写死 color，
     这里必须 !important 才能覆盖，否则出现浅底浅字 */
  /* EP's dark rules win on specificity; !important is required here */
  color: #ffffff !important;
  background: #24292f;
  border: 1px solid #24292f;

  &:hover,
  &:focus {
    color: #ffffff !important;
    background: #32383f;
    border-color: #32383f;
  }

  .github-icon {
    flex: 0 0 auto;
  }
}

/* 暗色主题下反转为浅色按钮，保证与深色卡片有足够对比 */
html.dark .github-login-btn {
  --el-button-text-color: #24292f;
  --el-button-bg-color: #f6f8fa;
  --el-button-border-color: #f6f8fa;
  --el-button-hover-text-color: #24292f;
  --el-button-hover-bg-color: #ffffff;
  --el-button-hover-border-color: #ffffff;
  --el-button-active-text-color: #24292f;
  --el-button-active-bg-color: #ffffff;
  --el-button-active-border-color: #ffffff;

  color: #24292f !important;
  background: #f6f8fa;
  border-color: #f6f8fa;

  &:hover,
  &:focus {
    color: #24292f !important;
    background: #ffffff;
    border-color: #ffffff;
  }
}

.oauth-hint {
  margin: 10px 0 0;
  text-align: center;
  font-size: 12px;
  line-height: 1.5;
  color: var(--el-text-color-secondary);
}

/* 全局样式，确保弹窗层级和位置 */
.auth-dialog {
  .el-dialog {
    margin-top: 15vh !important;
  }

  .el-overlay {
    position: fixed;
    top: 0;
    right: 0;
    bottom: 0;
    left: 0;
    z-index: 2000 !important;
    background-color: rgba(0, 0, 0, 0.5);
    overflow: auto;
  }
}
</style>
