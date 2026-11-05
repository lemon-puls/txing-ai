<template>
  <div class="detail-page">
    <div class="reading-progress" :style="{ width: `${progress}%` }"></div>

    <div v-if="loading" class="detail-container">
      <el-skeleton :rows="8" animated />
    </div>

    <div v-else-if="needsPassword" class="detail-container password-wrap">
      <el-card class="password-card" shadow="never">
        <div class="lock-icon">🔒</div>
        <h2>这篇文章需要访问密码</h2>
        <p>请输入作者提供的密码以继续阅读。</p>
        <el-input
          v-model="passwordInput"
          type="password"
          show-password
          placeholder="访问密码"
          class="password-input"
          @keyup.enter="submitPassword"
        />
        <p v-if="passwordError" class="password-error">{{ passwordError }}</p>
        <el-button type="primary" round class="unlock-btn" :loading="submitting" @click="submitPassword">
          解锁阅读
        </el-button>
      </el-card>
    </div>

    <div v-else-if="error" class="detail-container error-wrap">
      <el-empty :description="error">
        <el-button round type="primary" @click="$router.push('/blog')">返回博客</el-button>
      </el-empty>
    </div>

    <div v-else-if="article" class="detail-container">
      <article class="article-main">
        <header class="article-header">
          <div class="article-meta">
            <span>{{ formatDate(article.publishedAt) }}</span>
            <span class="dot">·</span>
            <span>{{ article.readingMinutes }} 分钟</span>
            <span class="dot">·</span>
            <span>{{ formatViews(article.views) }} 阅读</span>
            <span v-if="article.series" class="series-link">
              <router-link :to="`/blog/series/${article.series.slug}`">{{ article.series.title }}</router-link>
            </span>
          </div>
          <h1 class="article-title">{{ article.title }}</h1>
          <p v-if="article.summary" class="article-summary">{{ article.summary }}</p>
          <div class="article-actions">
            <div v-if="article.tags && article.tags.length" class="article-tags">
              <router-link
                v-for="tag in article.tags"
                :key="tag.id"
                :to="`/blog/tags/${tag.slug}`"
                class="article-tag"
              >
                #{{ tag.name }}
              </router-link>
            </div>
            <div class="theme-picker">
              <span class="theme-label">主题</span>
              <el-select v-model="theme" size="small" class="theme-select" filterable>
                <el-option-group v-for="group in themeGroups" :key="group.label" :label="group.label">
                  <el-option v-for="item in group.options" :key="item.key" :label="item.name" :value="item.key" />
                </el-option-group>
              </el-select>
            </div>
          </div>
        </header>

        <img v-if="article.coverUrl" :src="article.coverUrl" :alt="article.title" class="article-cover" />

        <MarkdownViewer :content="article.contentMd" :theme="theme" @toc="onToc" />

        <section
          v-if="hasRelated"
          class="related-section"
        >
          <div v-if="hasRelatedWiki" class="related-block">
            <div class="related-title">相关知识页</div>
            <div class="related-chips">
              <router-link
                v-for="item in article.relatedWiki"
                :key="item.slug"
                :to="`/wiki/${item.slug}`"
                class="related-chip"
                :title="item.summary"
              >
                {{ item.title }}
              </router-link>
            </div>
          </div>
          <div v-if="hasRelatedPosts" class="related-block">
            <div class="related-title">相关文章</div>
            <div class="related-posts">
              <router-link v-for="item in article.relatedPosts" :key="item.slug" :to="`/blog/${item.slug}`" class="related-post">
                {{ item.title }} <span>→</span>
              </router-link>
            </div>
          </div>
          <!-- 作者提示：仅在「相关知识页」为空且已有相关文章时追加一行，读者不可见 -->
          <p v-if="showAuthorWikiHint" class="author-related-hint">
            本文还没有关联知识页。在正文中用 [[wiki:slug]] 引用知识页即可建立关联；知识页发布后，读者也能在文末看到。
            <span class="author-related-actions">
              <router-link :to="`/admin/blog/editor/${article.id}`">去编辑</router-link>
              <router-link to="/wiki">浏览知识库 →</router-link>
            </span>
          </p>
        </section>

        <!-- 「相关文章」也为空时：仅管理员看到的作者专用区块 -->
        <section v-else-if="showAuthorWikiHint" class="related-section author-related-section">
          <div class="related-block">
            <div class="related-title">相关知识页</div>
            <p class="author-related-hint">
              本文还没有关联知识页。在正文中用 [[wiki:slug]] 引用知识页即可建立关联；知识页发布后，读者也能在文末看到。
              <span class="author-related-actions">
                <router-link :to="`/admin/blog/editor/${article.id}`">去编辑</router-link>
                <router-link to="/wiki">浏览知识库 →</router-link>
              </span>
            </p>
          </div>
        </section>

        <footer class="article-footer">
          <div class="footer-rule"></div>
          <div class="footer-row">
            <router-link to="/blog" class="back-link">← 返回博客</router-link>
            <span class="footer-note">本文由作者以 Markdown 撰写</span>
          </div>
        </footer>
      </article>

      <aside v-if="toc.length" class="toc-aside">
        <div class="toc-title">目录</div>
        <button
          v-for="item in toc"
          :key="item.id"
          type="button"
          class="toc-item"
          :class="`level-${item.level}`"
          @click="jump(item.id)"
        >
          {{ item.text }}
        </button>
      </aside>
    </div>

    <!-- 自定义主题 CSS：用 @scope 限定在对应 data-theme 容器内；不支持的浏览器会安全忽略 -->
    <component :is="'style'" v-if="customThemeCss" v-html="customThemeCss"></component>

    <AiCompanion
      v-if="article"
      :slug="article.slug"
      :title="article.title"
      :access-token="currentAccessToken"
    />
  </div>
</template>

<script setup>
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import blogApi from '@/api/blog'
import { BUILT_IN_THEMES, formatDate, formatViews } from '@/utils/blogFormat'
import { JUEJIN_THEMES, buildJuejinThemeCSS, isJuejinTheme, loadCodeThemeCSS } from '@/utils/blogThemes'
import MarkdownViewer from '@/components/blog/MarkdownViewer.vue'
import AiCompanion from '@/components/blog/AiCompanion.vue'
import { useUserStore } from '@/stores/user'

defineOptions({ name: 'BlogDetail' })

const route = useRoute()
const userStore = useUserStore()

const CODE_PASSWORD_REQUIRED = 6
const CODE_PASSWORD_INVALID = 7

const article = ref(null)
const loading = ref(true)
const error = ref('')
const toc = ref([])
const progress = ref(0)
const needsPassword = ref(false)
const passwordInput = ref('')
const passwordError = ref('')
const submitting = ref(false)
const currentAccessToken = ref('')
const customThemes = ref([])
const theme = ref('minimal')

const themeGroups = computed(() => [
  { label: '内置主题', options: BUILT_IN_THEMES },
  { label: '掘金主题', options: JUEJIN_THEMES },
  ...(customThemes.value.length
    ? [{ label: '自定义主题', options: customThemes.value.map((t) => ({ key: t.key, name: t.name })) }]
    : [])
])

// 相关知识页来自正文中的 [[wiki:slug]] 显式链接；汇入知识库不会自动建立关联
const hasRelatedWiki = computed(() => Boolean(article.value?.relatedWiki?.length))
const hasRelatedPosts = computed(() => Boolean(article.value?.relatedPosts?.length))
const hasRelated = computed(() => hasRelatedWiki.value || hasRelatedPosts.value)
// 读者不显示空关系提示，避免覆盖绝大多数文章造成噪音
const showAuthorWikiHint = computed(
  () => userStore.isAdmin && Boolean(article.value) && !hasRelatedWiki.value
)

const customThemeCss = computed(() => {
  if (isJuejinTheme(theme.value)) return buildJuejinThemeCSS(theme.value)
  const custom = customThemes.value.find((t) => t.key === theme.value)
  if (!custom?.css) return ''
  return `@scope (.blog-article[data-theme="${custom.key}"]) { ${custom.css} }`
})

const storageKey = computed(() => `blog_theme:${route.params.slug}`)
const accessStorageKey = computed(() => `blog_access:${route.params.slug}`)

// 代码高亮主题：作者在后台选择，读者切换正文主题时重新作用域注入
let codeThemeSeq = 0
async function applyArticleCodeTheme() {
  const codeKey = article.value?.codeTheme || ''
  const themeKey = theme.value || ''
  const id = 'blog-code-theme-article'
  const seq = ++codeThemeSeq
  document.getElementById(id)?.remove()
  if (!codeKey) return
  const css = await loadCodeThemeCSS(codeKey)
  if (seq !== codeThemeSeq) return
  if (!css) return
  const styleEl = document.createElement('style')
  styleEl.id = id
  // 追加到 body 末尾，保证在正文主题样式之后生效（作者选择的代码主题优先）
  styleEl.textContent = `[data-theme="${themeKey}"] {\n${css}\n}`
  document.body.appendChild(styleEl)
}

watch([theme, () => article.value?.codeTheme], () => nextTick(applyArticleCodeTheme))

function onToc(items) {
  toc.value = items
}

function jump(id) {
  document.getElementById(id)?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

function updateProgress() {
  const doc = document.documentElement
  const max = doc.scrollHeight - window.innerHeight
  progress.value = max > 0 ? Math.min(100, Math.max(0, (window.scrollY / max) * 100)) : 0
}

async function loadThemes() {
  try {
    const res = await blogApi.themes()
    if (res.code === 0) customThemes.value = res.data || []
  } catch (e) {
    console.error('[blog] load themes failed', e)
  }
}

async function load() {
  loading.value = true
  error.value = ''
  article.value = null
  toc.value = []
  needsPassword.value = false
  try {
    const accessToken = sessionStorage.getItem(accessStorageKey.value) || ''
    currentAccessToken.value = accessToken
    const res = await blogApi.get(route.params.slug, accessToken)
    if (res.code === CODE_PASSWORD_REQUIRED) {
      sessionStorage.removeItem(accessStorageKey.value)
      currentAccessToken.value = ''
      needsPassword.value = true
      document.title = '需要密码 - 博客'
      return
    }
    if (res.code !== 0) {
      error.value = res.msg || '文章不存在'
      return
    }
    article.value = res.data
    const saved = localStorage.getItem(storageKey.value)
    theme.value = saved || article.value.themeKey || 'minimal'
    document.title = `${article.value.title} - 博客`
    blogApi.recordView(route.params.slug, accessToken).catch(() => {})
  } catch (e) {
    console.error('[blog] load article failed', e)
    error.value = '加载文章失败，请稍后重试'
  } finally {
    loading.value = false
    requestAnimationFrame(updateProgress)
  }
}

async function submitPassword() {
  if (!passwordInput.value) {
    passwordError.value = '请输入访问密码'
    return
  }
  submitting.value = true
  passwordError.value = ''
  try {
    const res = await blogApi.access(route.params.slug, passwordInput.value)
    if (res.code === 0) {
      sessionStorage.setItem(accessStorageKey.value, res.data.token)
      passwordInput.value = ''
      needsPassword.value = false
      await load()
      return
    }
    if (res.code === CODE_PASSWORD_INVALID) {
      passwordError.value = '密码错误，请重试'
    } else {
      passwordError.value = res.msg || '验证失败'
    }
  } catch (e) {
    console.error('[blog] access failed', e)
    passwordError.value = '验证失败，请稍后重试'
  } finally {
    submitting.value = false
  }
}

watch(theme, (value) => {
  try {
    localStorage.setItem(storageKey.value, value)
  } catch {
    // localStorage 不可用时忽略
  }
})

watch(() => route.params.slug, () => {
  window.scrollTo({ top: 0 })
  load()
})

onMounted(() => {
  window.addEventListener('scroll', updateProgress, { passive: true })
  loadThemes()
  load()
})

onBeforeUnmount(() => {
  window.removeEventListener('scroll', updateProgress)
  document.title = 'Txing AI'
  document.getElementById('blog-code-theme-article')?.remove()
})
</script>

<style scoped>
.detail-page {
  flex: 1;
  min-height: calc(100vh - 64px);
  padding: 56px 24px 120px;
  background-color: var(--el-bg-color);
  background-image: linear-gradient(180deg, color-mix(in srgb, var(--el-fill-color-light) 35%, transparent), transparent 260px);
}

.reading-progress {
  position: fixed;
  top: 64px;
  left: 0;
  height: 2px;
  background: linear-gradient(90deg, var(--el-color-primary), color-mix(in srgb, var(--el-color-primary) 35%, transparent));
  z-index: 20;
  transition: width 0.1s linear;
}

.detail-container {
  display: flex;
  align-items: flex-start;
  justify-content: center;
  gap: 56px;
  max-width: 1120px;
  margin: 0 auto;
}

.article-main {
  width: 100%;
  max-width: 760px;
  min-width: 0;
}

.error-wrap {
  display: block;
  max-width: 760px;
}

.password-wrap {
  display: block;
  max-width: 460px;
}

.password-card {
  border-radius: 18px;
  text-align: center;
  padding: 18px 8px;
}

.lock-icon {
  font-size: 34px;
  margin-top: 6px;
}

.password-card h2 {
  margin: 12px 0 0;
  font-size: 22px;
  color: var(--el-text-color-primary);
}

.password-card p {
  margin: 10px 0 0;
  font-size: 14px;
  color: var(--el-text-color-secondary);
}

.password-input {
  margin-top: 22px;
}

.password-error {
  color: var(--el-color-danger) !important;
  font-size: 13px !important;
}

.unlock-btn {
  width: 100%;
  margin-top: 20px;
}

.article-header {
  margin-bottom: 40px;
}

.article-meta {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  font-size: 13px;
  color: var(--el-text-color-placeholder);
}

.dot {
  opacity: 0.5;
}

.series-link a {
  color: var(--el-color-primary);
  text-decoration: none;
}

.article-title {
  margin: 16px 0 0;
  font-size: clamp(32px, 5vw, 48px);
  line-height: 1.2;
  letter-spacing: -0.03em;
  color: var(--el-text-color-primary);
}

.article-summary {
  margin: 18px 0 0;
  font-size: 16px;
  line-height: 1.8;
  color: var(--el-text-color-secondary);
}

.article-actions {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  margin-top: 22px;
  flex-wrap: wrap;
}

.article-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
}

.article-tag {
  font-size: 12.5px;
  color: var(--el-text-color-placeholder);
  text-decoration: none;
  transition: color 0.2s ease;
}

.article-tag:hover {
  color: var(--el-color-primary);
}

.theme-picker {
  display: flex;
  align-items: center;
  gap: 8px;
}

.theme-label {
  font-size: 12px;
  color: var(--el-text-color-placeholder);
}

.theme-select {
  width: 150px;
}

.article-cover {
  display: block;
  width: 100%;
  max-height: 420px;
  object-fit: cover;
  border-radius: 16px;
  margin-bottom: 40px;
}

.related-section {
  margin-top: 56px;
  padding-top: 28px;
  border-top: 1px solid var(--el-border-color-lighter);
  display: flex;
  flex-direction: column;
  gap: 24px;
}

.related-title {
  font-size: 12px;
  letter-spacing: 0.14em;
  text-transform: uppercase;
  color: var(--el-text-color-placeholder);
  margin-bottom: 10px;
}

.related-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.related-chip {
  padding: 5px 12px;
  border-radius: 999px;
  font-size: 13px;
  color: var(--el-color-primary);
  background: color-mix(in srgb, var(--el-color-primary) 8%, transparent);
  border: 1px solid color-mix(in srgb, var(--el-color-primary) 18%, transparent);
  text-decoration: none;
  transition: all 0.2s ease;
}

.related-chip:hover {
  background: color-mix(in srgb, var(--el-color-primary) 15%, transparent);
}

.related-posts {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.related-post {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  width: fit-content;
  font-size: 14px;
  color: var(--el-text-color-regular);
  text-decoration: none;
  transition: color 0.2s ease;
}

.related-post:hover {
  color: var(--el-color-primary);
}

.related-post span {
  opacity: 0.5;
}

/* 作者专用提示：低干扰小号文字，只依赖 EP 语义变量 */
.author-related-hint {
  margin: 0;
  max-width: 620px;
  font-size: 12.5px;
  line-height: 1.75;
  color: var(--el-text-color-placeholder);
}

.author-related-actions {
  display: inline-flex;
  flex-wrap: wrap;
  gap: 12px;
  margin-left: 8px;
}

.author-related-actions a {
  color: var(--el-color-primary);
  text-decoration: none;
}

.author-related-actions a:hover {
  text-decoration: underline;
}

.article-footer {
  margin-top: 64px;
}

.footer-rule {
  height: 1px;
  background: var(--el-border-color-lighter);
}

.footer-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding-top: 22px;
}

.back-link {
  color: var(--el-text-color-secondary);
  text-decoration: none;
  font-size: 14px;
}

.back-link:hover {
  color: var(--el-color-primary);
}

.footer-note {
  font-size: 12px;
  color: var(--el-text-color-placeholder);
}

.toc-aside {
  position: sticky;
  top: 96px;
  width: 220px;
  flex-shrink: 0;
  padding: 4px 0 4px 20px;
  border-left: 1px solid var(--el-border-color-lighter);
}

.toc-title {
  font-size: 12px;
  letter-spacing: 0.14em;
  text-transform: uppercase;
  color: var(--el-text-color-placeholder);
  margin-bottom: 12px;
}

.toc-item {
  display: block;
  width: 100%;
  padding: 5px 0;
  border: none;
  background: transparent;
  text-align: left;
  font-size: 13px;
  line-height: 1.5;
  color: var(--el-text-color-secondary);
  cursor: pointer;
  transition: color 0.2s ease;
}

.toc-item:hover {
  color: var(--el-color-primary);
}

.toc-item.level-1 {
  display: none;
}

.toc-item.level-2 {
  padding-left: 0;
}

.toc-item.level-3 {
  padding-left: 14px;
  font-size: 12.5px;
  color: var(--el-text-color-placeholder);
}

@media (max-width: 1024px) {
  .toc-aside {
    display: none;
  }
}

@media (max-width: 720px) {
  .detail-page {
    padding: 36px 16px 90px;
  }

  .reading-progress {
    top: 56px;
  }

  .article-actions {
    align-items: flex-start;
  }
}
</style>
