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
      <!-- 读者字号/行距挂在 .article-main 的 CSS 变量上，正文渲染容器消费（见 :deep 规则）；点击委托给图片灯箱 -->
      <article class="article-main" :style="articleMainStyle" @click="onArticleMainClick">
        <!-- 系列连载卡：有系列且公开列表拉取成功才显示；整卡可点进系列页 -->
        <router-link
          v-if="seriesCardVisible"
          :to="`/blog/series/${article.series.slug}`"
          class="series-card"
        >
          <div class="series-card-row">
            <span class="series-card-title">《{{ article.series.title }}》</span>
            <span class="series-card-more">查看系列 →</span>
          </div>
          <div class="series-card-meta">
            <span v-if="currentIndex >= 0">第 {{ currentIndex + 1 }} / {{ seriesOutline.length }} 篇</span>
            <span v-else>共 {{ seriesOutline.length }} 篇</span>
          </div>
          <div v-if="currentIndex >= 0" class="series-card-progress" aria-hidden="true">
            <span class="series-card-progress-fill" :style="{ width: seriesProgressWidth }"></span>
          </div>
        </router-link>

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
            <div class="article-actions-tools">
              <div class="theme-picker">
                <span class="theme-label">主题</span>
                <el-select v-model="theme" size="small" class="theme-select" filterable @change="onReaderThemeChange">
                  <el-option-group v-for="group in themeGroups" :key="group.label" :label="group.label">
                    <el-option v-for="item in group.options" :key="item.key" :label="item.name" :value="item.key" />
                  </el-option-group>
                </el-select>
              </div>
              <!-- 阅读设置：持久化只挂下面两个 segmented 的 change / 恢复默认，严禁 watch
                 （watch 会把默认值初始化写进偏好，系列连载 O2 事故的同款坑） -->
              <el-popover placement="bottom-end" :width="264" trigger="click" popper-class="reader-settings-pop">
                <template #reference>
                  <el-button size="small" round class="reader-settings-btn">字号</el-button>
                </template>
                <div class="reader-settings-panel">
                  <div class="reader-settings-row">
                    <span class="reader-settings-label">字号</span>
                    <el-segmented
                      v-model="readerPrefs.fs"
                      :options="readerFsOptions"
                      size="small"
                      @change="persistReadingPrefs"
                    />
                  </div>
                  <div class="reader-settings-row">
                    <span class="reader-settings-label">行距</span>
                    <el-segmented
                      v-model="readerPrefs.lh"
                      :options="readerLhOptions"
                      size="small"
                      @change="persistReadingPrefs"
                    />
                  </div>
                  <div class="reader-settings-footer">
                    <span class="reader-settings-hint">仅作用于文章正文</span>
                    <el-button link type="primary" size="small" @click="resetReadingPrefs">恢复默认</el-button>
                  </div>
                </div>
              </el-popover>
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

        <!-- 系列文末导航：当前篇不在公开列表（如密码篇）时整块不渲染；首篇无上一篇、末篇无下一篇 -->
        <nav
          v-if="seriesNavVisible"
          class="series-nav"
          :class="{ single: !prevSeriesPost || !nextSeriesPost }"
          aria-label="系列上一篇/下一篇"
        >
          <router-link v-if="prevSeriesPost" :to="`/blog/${prevSeriesPost.slug}`" class="series-nav-card">
            <span class="series-nav-direction">← 上一篇</span>
            <span class="series-nav-title">{{ prevSeriesPost.title }}</span>
            <span class="series-nav-index">第 {{ currentIndex }} / {{ seriesOutline.length }} 篇</span>
          </router-link>
          <router-link v-if="nextSeriesPost" :to="`/blog/${nextSeriesPost.slug}`" class="series-nav-card is-next">
            <span class="series-nav-direction">下一篇 →</span>
            <span class="series-nav-title">{{ nextSeriesPost.title }}</span>
            <span class="series-nav-index">第 {{ currentIndex + 2 }} / {{ seriesOutline.length }} 篇</span>
          </router-link>
        </nav>

        <footer class="article-footer">
          <div class="footer-rule"></div>
          <div class="footer-row">
            <router-link to="/blog" class="back-link">← 返回博客</router-link>
            <span class="footer-note">本文由作者以 Markdown 撰写</span>
          </div>
        </footer>
      </article>

      <!-- 右侧栏：系列目录（有系列）+ 文章目录（有 TOC），两者都无则不渲染 -->
      <aside v-if="toc.length || seriesOutline.length" class="toc-aside">
        <div v-if="seriesOutline.length" class="series-toc" :class="{ 'series-toc-divider': toc.length }">
          <div class="toc-title">系列目录</div>
          <div ref="seriesTocListRef" class="series-toc-list">
            <router-link
              v-for="(item, index) in seriesOutline"
              :key="item.slug"
              :to="`/blog/${item.slug}`"
              class="series-toc-item"
              :class="{ 'is-current': index === currentIndex }"
            >
              <span class="series-toc-index">{{ index + 1 }}</span>
              <span class="series-toc-name">{{ item.title }}</span>
            </router-link>
          </div>
        </div>
        <div v-if="toc.length" class="article-toc">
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
        </div>
      </aside>
    </div>

    <!-- ≤1024px 目录入口：右下悬浮钮 + 抽屉（系列目录在上、文章目录在下）；桌面 aside 不受影响。
         FAB 位置在 AI 助手悬浮按钮（right:28/bottom:28）上方，避免重叠 -->
    <template v-if="article && (toc.length || seriesOutline.length)">
      <button
        v-if="tocNarrow"
        type="button"
        class="toc-fab"
        :class="{ 'is-hidden': tocFabHidden }"
        aria-label="打开文章目录"
        @click="tocDrawerVisible = true"
      >
        <el-icon :size="20"><Menu /></el-icon>
      </button>

      <el-drawer
        v-model="tocDrawerVisible"
        class="blog-toc-drawer"
        direction="rtl"
        size="min(82vw, 320px)"
        :with-header="false"
        append-to-body
        @close="tocDrawerVisible = false"
      >
        <div class="blog-toc-drawer-inner">
          <div v-if="seriesOutline.length" class="drawer-series-toc" :class="{ 'has-divider': toc.length }">
            <div class="drawer-toc-title">系列目录</div>
            <div class="drawer-series-list">
              <router-link
                v-for="(item, index) in seriesOutline"
                :key="item.slug"
                :to="`/blog/${item.slug}`"
                class="drawer-series-item"
                :class="{ 'is-current': index === currentIndex }"
                @click="tocDrawerVisible = false"
              >
                <span class="drawer-series-index">{{ index + 1 }}</span>
                <span class="drawer-series-name">{{ item.title }}</span>
              </router-link>
            </div>
          </div>
          <div v-if="toc.length" class="drawer-article-toc">
            <div class="drawer-toc-title">目录</div>
            <!-- 先关抽屉再跳转：抽屉过渡会打断 scrollIntoView 的平滑定位 -->
            <button
              v-for="item in toc"
              :key="item.id"
              type="button"
              class="drawer-toc-item"
              :class="`level-${item.level}`"
              @click="jumpFromDrawer(item.id)"
            >
              {{ item.text }}
            </button>
          </div>
        </div>
      </el-drawer>
    </template>

    <!-- 自定义主题 CSS：用 @scope 限定在对应 data-theme 容器内；不支持的浏览器会安全忽略 -->
    <component :is="'style'" v-if="customThemeCss" v-html="customThemeCss"></component>

    <!-- 正文图片灯箱：事件委托在 .article-main 上，这里只负责渲染 -->
    <ImgLightbox
      v-if="article"
      :visible="lightboxVisible"
      :images="lightboxImages"
      :index="lightboxIndex"
      @close="lightboxVisible = false"
      @update:index="lightboxIndex = $event"
    />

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
import ImgLightbox from '@/components/blog/ImgLightbox.vue'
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

// --- 系列连载（纯前端组装，复用公开列表接口；本组件内用完即弃） ---
const seriesOutline = ref([])
const seriesLoadFailed = ref(false)
const seriesTocListRef = ref(null)
let seriesFetchSeq = 0

const SERIES_PAGE_SIZE = 50

const currentIndex = computed(() => {
  if (!seriesOutline.value.length) return -1
  return seriesOutline.value.findIndex((item) => item.slug === route.params.slug)
})

const seriesCardVisible = computed(
  () => Boolean(article.value?.series) && !seriesLoadFailed.value && seriesOutline.value.length > 0
)

const prevSeriesPost = computed(() => {
  const idx = currentIndex.value
  if (idx <= 0) return null
  return seriesOutline.value[idx - 1] || null
})

const nextSeriesPost = computed(() => {
  const idx = currentIndex.value
  if (idx < 0 || idx >= seriesOutline.value.length - 1) return null
  return seriesOutline.value[idx + 1] || null
})

// 密码篇等不在公开列表的场景（currentIndex === -1）整块不渲染，避免错位语义
const seriesNavVisible = computed(
  () => seriesCardVisible.value && currentIndex.value >= 0 && Boolean(prevSeriesPost.value || nextSeriesPost.value)
)

const seriesProgressWidth = computed(() => {
  if (currentIndex.value < 0 || !seriesOutline.value.length) return '0%'
  return `${Math.round(((currentIndex.value + 1) / seriesOutline.value.length) * 100)}%`
})

async function loadSeriesOutline(slug) {
  const seq = ++seriesFetchSeq
  seriesOutline.value = []
  seriesLoadFailed.value = false
  try {
    const records = []
    let total = 0
    // 公开列表 pageSize 上限 50：长系列翻页拉全；页数兜底上限防异常响应死循环
    for (let page = 1; page <= 40; page += 1) {
      const res = await blogApi.list({ page, pageSize: SERIES_PAGE_SIZE, series: slug }, { silent: true })
      if (seq !== seriesFetchSeq) return
      if (res.code !== 0) throw new Error(res.msg || '加载系列文章失败')
      const batch = res.data?.records || []
      total = res.data?.total || 0
      records.push(...batch)
      if (records.length >= total || batch.length === 0) break
    }
    if (seq !== seriesFetchSeq) return
    seriesOutline.value = records.map((item) => ({
      id: item.id,
      slug: item.slug,
      title: item.title,
      readingMinutes: item.readingMinutes,
      publishedAt: item.publishedAt
    }))
  } catch (e) {
    // 静默降级：系列卡/文末导航/系列目录全部不渲染，不影响正文阅读；日志只留一条
    if (seq !== seriesFetchSeq) return
    seriesLoadFailed.value = true
    console.error('[blog] load series outline failed', e)
  }
}

// 进入（切篇）时把当前篇滚动到系列目录可见范围；block:'nearest' 仅在不可见时滚动
watch(seriesOutline, async () => {
  if (currentIndex.value < 0) return
  await nextTick()
  const list = seriesTocListRef.value
  if (!list) return
  list.querySelector('.series-toc-item.is-current')?.scrollIntoView({ block: 'nearest' })
})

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

// 授权掘金主题用绝对 px 钉死字号（如 p{14px}、h1{30px}），读者字号档无法通过根字号生效。
// 注入前把主题里的 font-size:Npx 改写成 calc(Npx * var(--reader-text-scale, 1))：
// 标准档 scale 恒为 1 → 与历史基线逐像素一致；其它档整体缩放，标题层级不变。
// 只作用于文章页注入的主题 CSS，不影响编辑器的同主题预览（共享 blogThemes.js 不动）。
// licensed Juejin themes pin absolute px font sizes; rewrite them to scale with the
// reader's font-size preference (scale=1 at standard → pixel-identical baseline)
const scalePinnedFontSizes = (css) =>
  css.replace(
    /font-size\s*:\s*([0-9]+(?:\.[0-9]+)?)px/g,
    (_, n) => `font-size:calc(${n}px * var(--reader-text-scale, 1))`
  )

const customThemeCss = computed(() => {
  if (isJuejinTheme(theme.value)) return scalePinnedFontSizes(buildJuejinThemeCSS(theme.value))
  const custom = customThemes.value.find((t) => t.key === theme.value)
  if (!custom?.css) return ''
  return `@scope (.blog-article[data-theme="${custom.key}"]) { ${custom.css} }`
})

// 读者主题偏好是全站 key：在任一文章选择的主题带到其它文章（含系列连读切篇，不再跳变）；
// 旧版按文章存储的 blog_theme:<slug> 仅作迁移期读取兜底，不再写入
// reader theme preference is global: the chosen theme carries across articles (incl. series nav);
// legacy per-article keys are read as a migration fallback but no longer written
const READER_THEME_KEY = 'blog_theme'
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
  updateTocFabVisibility()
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
  seriesOutline.value = []
  seriesLoadFailed.value = false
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
    if (article.value.series) loadSeriesOutline(article.value.series.slug)
    const saved = localStorage.getItem(READER_THEME_KEY) || localStorage.getItem(storageKey.value)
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

// 只在读者显式换主题时持久化：watch(theme) 会把 load() 里按文章 themeKey 的
// 初始化赋值也写进全局偏好，读者访问任何文章都会污染全局选择，覆盖其它文章的作者主题
// persist only on explicit reader change: a plain watcher would also capture the
// per-article themeKey assigned in load(), contaminating the global preference
function onReaderThemeChange(value) {
  try {
    localStorage.setItem(READER_THEME_KEY, value)
  } catch {
    // localStorage 不可用时忽略
  }
}

// --- 阅读设置（字号 + 行距）：全局偏好 key `blog_reading`，全站文章生效 ---
// 持久化只挂设置控件的 change / 恢复默认按钮，绝不挂 watch：
// watch 会把默认值初始化写进偏好（默认值语义=不落盘，与 READER_THEME_KEY 同款）
const READING_KEY = 'blog_reading'
// 「标准」= 站点基线（themes.scss 的 --blog-font-size/--blog-line-height），
// 选择标准时不注入任何覆盖变量 → 默认态与历史版本逐像素一致
// "standard" = site baseline; choosing it binds NO override vars → pixel-identical default
const READING_DEFAULT = { fs: 'md', lh: 'normal' }
const READING_FS = { sm: 15, md: null, lg: 18.5, xl: 20 }
const READING_LH = { tight: 1.65, normal: null, loose: 2 }
const readerFsOptions = [
  { label: '小', value: 'sm' },
  { label: '标准', value: 'md' },
  { label: '大', value: 'lg' },
  { label: '特大', value: 'xl' }
]
const readerLhOptions = [
  { label: '紧凑', value: 'tight' },
  { label: '标准', value: 'normal' },
  { label: '宽松', value: 'loose' }
]

function readReadingPrefs() {
  try {
    const raw = localStorage.getItem(READING_KEY)
    if (!raw) return { ...READING_DEFAULT }
    const parsed = JSON.parse(raw)
    return {
      fs: parsed?.fs in READING_FS ? parsed.fs : READING_DEFAULT.fs,
      lh: parsed?.lh in READING_LH ? parsed.lh : READING_DEFAULT.lh
    }
  } catch {
    return { ...READING_DEFAULT }
  }
}

const readerPrefs = ref(readReadingPrefs())

// 仅正文渲染容器（MarkdownViewer 根节点 .blog-article）消费，不碰摘要/评论区
// 标准档（fs/lh 为 null）不绑定变量：字号行距回退 themes.scss 基线（桌面 17px/1.85、移动 16px/1.8），
// 默认态与历史版本逐像素一致；--reader-text-scale 供绝对 px 主题的 font-size 换算使用
// standard tier binds nothing: baseline from themes.scss applies untouched (no visual shift)
const articleMainStyle = computed(() => {
  const style = {}
  const fs = READING_FS[readerPrefs.value.fs]
  const lh = READING_LH[readerPrefs.value.lh]
  if (fs != null) style['--reader-fs'] = `${fs}px`
  if (lh != null) style['--reader-lh'] = `${lh}`
  if (fs != null) style['--reader-text-scale'] = `${Math.round((fs / 16) * 10000) / 10000}`
  // 掘金主题代码块另有更高优先级的本地规则（见样式区），保持同一比例避免双重缩放
  if (fs != null) style['--reader-code-scale'] = style['--reader-text-scale']
  return style
})

function persistReadingPrefs() {
  try {
    localStorage.setItem(READING_KEY, JSON.stringify({ fs: readerPrefs.value.fs, lh: readerPrefs.value.lh }))
  } catch {
    // localStorage 不可用时忽略
  }
}

// 恢复默认 = 删除偏好 key（而不是把默认值写进去），下次进入仍是「默认态」
function resetReadingPrefs() {
  readerPrefs.value = { ...READING_DEFAULT }
  try {
    localStorage.removeItem(READING_KEY)
  } catch {
    // localStorage 不可用时忽略
  }
}

// --- ≤1024px 目录抽屉 + 右下悬浮钮 ---
const tocDrawerVisible = ref(false)
const tocFabHidden = ref(false)
const tocNarrowQuery = window.matchMedia('(max-width: 1024px)')
const tocNarrow = ref(tocNarrowQuery.matches)

function syncTocNarrow(e) {
  tocNarrow.value = e.matches
  // 放大到桌面时抽屉与悬浮钮一并退场，aside 顶上
  if (!e.matches) tocDrawerVisible.value = false
}

// 点击目录项：先关抽屉（过渡会打断 scrollIntoView）再定位
async function jumpFromDrawer(id) {
  tocDrawerVisible.value = false
  await nextTick()
  jump(id)
}

// 悬浮钮与文末区块（相关推荐/系列上下篇/footer）重叠时淡出，避免遮住正文末尾
function updateTocFabVisibility() {
  if (!tocNarrow.value || !article.value) {
    tocFabHidden.value = false
    return
  }
  const fabBottom = window.innerHeight - 88
  const fabTop = fabBottom - 48
  const zones = document.querySelectorAll('.related-section, .series-nav, .article-footer')
  let hit = false
  zones.forEach((el) => {
    const rect = el.getBoundingClientRect()
    if (rect.top < fabBottom + 8 && rect.bottom > fabTop - 8) hit = true
  })
  tocFabHidden.value = hit
}

// --- 正文图片灯箱：.article-main 点击委托，命中 .blog-article img（不在链接内）才打开 ---
const lightboxVisible = ref(false)
const lightboxImages = ref([])
const lightboxIndex = ref(0)

function onArticleMainClick(e) {
  const target = e.target
  if (!(target instanceof Element)) return
  const img = target.closest('.blog-article img')
  // a > img 保持原生链接跳转语义，不弹灯箱
  if (!img || img.closest('a')) return
  const container = e.currentTarget
  if (!(container instanceof Element)) return
  const nodes = Array.from(container.querySelectorAll('.blog-article img')).filter((el) => el.getAttribute('src'))
  const idx = nodes.indexOf(img)
  if (idx < 0) return
  lightboxImages.value = nodes.map((el) => ({ src: el.currentSrc || el.src, alt: el.alt || '' }))
  lightboxIndex.value = idx
  lightboxVisible.value = true
}

watch(() => route.params.slug, () => {
  window.scrollTo({ top: 0 })
  load()
})

onMounted(() => {
  window.addEventListener('scroll', updateProgress, { passive: true })
  tocNarrowQuery.addEventListener('change', syncTocNarrow)
  loadThemes()
  load()
})

onBeforeUnmount(() => {
  window.removeEventListener('scroll', updateProgress)
  tocNarrowQuery.removeEventListener('change', syncTocNarrow)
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
  /* 读者覆盖变量由内联 style 注入；「标准」档不注入，这里不给兜底值，
     让字号/行距回退 themes.scss 基线（17px/1.85），默认态与历史版本逐像素一致 */
  /* reader override vars come from inline style only; the "standard" tier injects
     nothing so font/line-height fall back to the themes.scss baseline untouched */
}

/* 读者偏好仅作用于正文渲染容器；主题内标题/代码块都是 em 相对值，随根字号自然缩放 */
.article-main :deep(.blog-article) {
  font-size: var(--reader-fs, var(--blog-font-size, 17px));
  line-height: var(--reader-lh, var(--blog-line-height, 1.85));
}

/* 掘金主题第三方样式把代码字号钉在 12px：乘以读者字号相对基准的比例跟随缩放（默认档=12px 不变） */
.article-main :deep([data-theme^='jj-'] pre > code) {
  font-size: calc(12px * var(--reader-code-scale, 1));
}

/* 授权主题 h1 用 width:max-content 做居中装饰；长标题在窄屏会超出容器被裁切。
   fit-content + max-width:100% 保留短标题的装饰居中，长标题可换行；伪元素装饰裁到标题框内 */
/* some Juejin themes pin h1 to width:max-content (decorative underline); long titles are
   clipped on narrow screens. fit-content + max-width lets them wrap */
.article-main :deep(.blog-article[data-theme^='jj-'] h1) {
  width: fit-content;
  max-width: 100%;
  overflow: hidden;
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

/* 系列连载卡：主色淡背景必须用 color-mix（--el-color-primary-rgb 是坏值），暗色随 --el-bg-color 反转 */
.series-card {
  display: block;
  margin-bottom: 28px;
  padding: 16px 20px 14px;
  border-radius: 14px;
  background: color-mix(in srgb, var(--el-color-primary) 4%, var(--el-bg-color));
  border: 1px solid color-mix(in srgb, var(--el-color-primary) 16%, transparent);
  border-left: 3px solid var(--el-color-primary);
  text-decoration: none;
  transition: border-color 0.2s ease;
}

.series-card:hover {
  border-color: color-mix(in srgb, var(--el-color-primary) 38%, transparent);
  border-left-color: var(--el-color-primary);
}

.series-card-row {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 12px;
}

.series-card-title {
  min-width: 0;
  font-size: 15px;
  font-weight: 600;
  color: var(--el-color-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.series-card-more {
  flex-shrink: 0;
  font-size: 13px;
  color: var(--el-text-color-secondary);
  transition: color 0.2s ease;
}

.series-card:hover .series-card-more {
  color: var(--el-color-primary);
}

.series-card-meta {
  margin-top: 6px;
  font-size: 12.5px;
  color: var(--el-text-color-secondary);
}

.series-card-progress {
  margin-top: 10px;
  height: 4px;
  border-radius: 999px;
  background: color-mix(in srgb, var(--el-color-primary) 12%, transparent);
  overflow: hidden;
}

.series-card-progress-fill {
  display: block;
  height: 100%;
  border-radius: 999px;
  background: var(--el-color-primary);
  transition: width 0.3s ease;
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

/* header 右侧工具簇：主题选择器 + 阅读设置 */
.article-actions-tools {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 12px;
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

/* 文末上一篇/下一篇：整卡可点、hover 主色描边；仅剩一张卡时居中 */
.series-nav {
  display: flex;
  align-items: stretch;
  gap: 16px;
  margin-top: 36px;
}

.series-nav.single {
  justify-content: center;
}

.series-nav-card {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 14px 18px;
  border-radius: 14px;
  background: color-mix(in srgb, var(--el-color-primary) 4%, var(--el-bg-color));
  border: 1px solid var(--el-border-color-light);
  text-decoration: none;
  transition: border-color 0.2s ease;
}

.series-nav.single .series-nav-card {
  flex: 0 1 420px;
}

.series-nav-card:hover {
  border-color: var(--el-color-primary);
}

.series-nav-card.is-next {
  text-align: right;
}

.series-nav-direction {
  font-size: 12px;
  letter-spacing: 0.08em;
  color: var(--el-text-color-placeholder);
  transition: color 0.2s ease;
}

.series-nav-title {
  font-size: 15px;
  font-weight: 600;
  line-height: 1.5;
  color: var(--el-text-color-primary);
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  transition: color 0.2s ease;
}

.series-nav-card:hover .series-nav-direction,
.series-nav-card:hover .series-nav-title {
  color: var(--el-color-primary);
}

.series-nav-index {
  font-size: 12px;
  color: var(--el-text-color-placeholder);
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

/* 系列目录：堆在文章目录之上；长系列内部滚动，不把 TOC 顶出视口 */
.series-toc-divider {
  padding-bottom: 16px;
  margin-bottom: 16px;
  border-bottom: 1px solid var(--el-border-color-light);
}

.series-toc-list {
  max-height: min(420px, 45vh);
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.series-toc-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 8px;
  border-radius: 8px;
  text-decoration: none;
  transition: color 0.2s ease, background 0.2s ease;
}

.series-toc-index {
  flex-shrink: 0;
  min-width: 18px;
  font-family: 'JetBrains Mono', Consolas, monospace;
  font-size: 12px;
  color: var(--el-text-color-placeholder);
}

.series-toc-name {
  min-width: 0;
  font-size: 13px;
  line-height: 1.5;
  color: var(--el-text-color-secondary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  transition: color 0.2s ease;
}

.series-toc-item:hover .series-toc-index,
.series-toc-item:hover .series-toc-name {
  color: var(--el-color-primary);
}

.series-toc-item.is-current {
  background: color-mix(in srgb, var(--el-color-primary) 10%, transparent);
}

.series-toc-item.is-current .series-toc-index,
.series-toc-item.is-current .series-toc-name {
  color: var(--el-color-primary);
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

/* ≤1024 目录悬浮钮：主色圆钮；与文末区块重叠时淡出（is-hidden 由滚动联动） */
.toc-fab {
  position: fixed;
  right: 16px;
  /* 位于 AI 助手悬浮按钮（right:28 / bottom:28 / 高 48）上方，避免重叠 */
  bottom: 88px;
  z-index: 30;
  width: 48px;
  height: 48px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 0;
  border: none;
  border-radius: 999px;
  cursor: pointer;
  color: #fff;
  background: var(--el-color-primary);
  box-shadow: 0 10px 24px color-mix(in srgb, var(--el-color-primary) 38%, transparent);
  transition: opacity 0.2s ease, visibility 0.2s ease, transform 0.2s ease, box-shadow 0.2s ease;
}

.toc-fab:hover {
  transform: translateY(-2px);
  box-shadow: 0 14px 30px color-mix(in srgb, var(--el-color-primary) 45%, transparent);
}

.toc-fab:focus-visible {
  outline: 2px solid var(--el-color-primary);
  outline-offset: 2px;
}

.toc-fab.is-hidden {
  opacity: 0;
  visibility: hidden;
  pointer-events: none;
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

  /* 窄屏系列卡与上下篇单列堆叠，避免横向溢出 */
  .series-card {
    margin-bottom: 24px;
    padding: 14px 16px 12px;
  }

  .series-nav {
    flex-direction: column;
    gap: 12px;
    margin-top: 32px;
  }

  .series-nav-card,
  .series-nav.single .series-nav-card {
    flex: none;
    width: 100%;
  }
}

/* ==========================================================================
   暗色下掘金主题正文可读性（P1-1）
   第三方掘金主题（如 jj-channing-cyan）把正文钉死 #2b2b2b / #595959，落在
   #141414 上只有 1.30 / 2.63。这里只在文章页（.article-main）做暗色覆盖，
   不动共享 blogThemes.js / MarkdownViewer，编辑器预览保持原样。
   标题（#4dd0e1）与链接保留主题强调色（暗底对比 ~10:1）。
   ========================================================================== */
html.dark .article-main :deep(.blog-article[data-theme^='jj-']) {
  color: var(--el-text-color-regular);
}

html.dark .article-main :deep(.blog-article[data-theme^='jj-'] p),
html.dark .article-main :deep(.blog-article[data-theme^='jj-'] li),
html.dark .article-main :deep(.blog-article[data-theme^='jj-'] td),
html.dark .article-main :deep(.blog-article[data-theme^='jj-'] th),
html.dark .article-main :deep(.blog-article[data-theme^='jj-'] blockquote),
html.dark .article-main :deep(.blog-article[data-theme^='jj-'] blockquote p),
html.dark .article-main :deep(.blog-article[data-theme^='jj-'] strong),
html.dark .article-main :deep(.blog-article[data-theme^='jj-'] em) {
  color: var(--el-text-color-regular);
}

/* 表头主题是 #f6f6f6 底 + #000 字，暗色必须同时换底和字 */
html.dark .article-main :deep(.blog-article[data-theme^='jj-'] thead) {
  background: var(--el-fill-color-light);
  color: var(--el-text-color-regular);
}

html.dark .article-main :deep(.blog-article[data-theme^='jj-'] table),
html.dark .article-main :deep(.blog-article[data-theme^='jj-'] th),
html.dark .article-main :deep(.blog-article[data-theme^='jj-'] td) {
  border-color: var(--el-border-color-light);
}

/* 行内 code：主题给的是浅青底 + 青字；只覆盖非 pre 上下文，代码块交给高亮主题 */
html.dark .article-main :deep(.blog-article[data-theme^='jj-'] p code),
html.dark .article-main :deep(.blog-article[data-theme^='jj-'] li code),
html.dark .article-main :deep(.blog-article[data-theme^='jj-'] td code),
html.dark .article-main :deep(.blog-article[data-theme^='jj-'] th code),
html.dark .article-main :deep(.blog-article[data-theme^='jj-'] blockquote code),
html.dark .article-main :deep(.blog-article[data-theme^='jj-'] h1 code),
html.dark .article-main :deep(.blog-article[data-theme^='jj-'] h2 code),
html.dark .article-main :deep(.blog-article[data-theme^='jj-'] h3 code),
html.dark .article-main :deep(.blog-article[data-theme^='jj-'] h4 code) {
  background-color: var(--el-fill-color-light);
  color: var(--el-text-color-regular);
}
</style>

<!-- 抽屉/气泡 teleport 到 body，scoped 样式不可靠：统一非 scoped 前缀类
     （同 HeaderLayout .nav-drawer 模式；暗色用 html.dark & 写法） -->
<style lang="scss">
/* --- ≤1024 目录抽屉 --- */
.blog-toc-drawer {
  // 暗色下 --el-border-color-lighter 未映射（近白），局部变量兜底
  --toc-drawer-divider: var(--el-border-color-lighter);

  background: var(--el-bg-color);

  html.dark & {
    --toc-drawer-divider: var(--el-border-color-light);
  }

  .el-drawer__body {
    padding: 0;
    overflow: hidden;
  }

  .blog-toc-drawer-inner {
    height: 100%;
    overflow-y: auto;
    overscroll-behavior: contain;
    padding: 20px 18px calc(24px + env(safe-area-inset-bottom));
  }

  .drawer-toc-title {
    font-size: 12px;
    letter-spacing: 0.14em;
    text-transform: uppercase;
    color: var(--el-text-color-placeholder);
    margin-bottom: 12px;
  }

  .drawer-series-toc.has-divider {
    padding-bottom: 16px;
    margin-bottom: 16px;
    border-bottom: 1px solid var(--toc-drawer-divider);
  }

  .drawer-series-list {
    max-height: min(420px, 45vh);
    overflow-y: auto;
    display: flex;
    flex-direction: column;
    gap: 2px;
  }

  .drawer-series-item {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 7px 8px;
    border-radius: 8px;
    text-decoration: none;
    transition: color 0.2s ease, background 0.2s ease;

    .drawer-series-index {
      flex-shrink: 0;
      min-width: 18px;
      font-family: 'JetBrains Mono', Consolas, monospace;
      font-size: 12px;
      color: var(--el-text-color-placeholder);
    }

    .drawer-series-name {
      min-width: 0;
      font-size: 13px;
      line-height: 1.5;
      color: var(--el-text-color-secondary);
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
      transition: color 0.2s ease;
    }

    &:hover,
    &:focus-visible {
      .drawer-series-index,
      .drawer-series-name {
        color: var(--el-color-primary);
      }
    }

    &:focus-visible {
      outline: 2px solid var(--el-color-primary);
      outline-offset: 2px;
    }

    &.is-current {
      background: color-mix(in srgb, var(--el-color-primary) 10%, transparent);

      .drawer-series-index,
      .drawer-series-name {
        color: var(--el-color-primary);
      }
    }
  }

  .drawer-article-toc {
    min-width: 0;
  }

  .drawer-toc-item {
    display: block;
    width: 100%;
    padding: 6px 0;
    border: none;
    background: transparent;
    text-align: left;
    font-size: 13px;
    line-height: 1.5;
    color: var(--el-text-color-secondary);
    cursor: pointer;
    transition: color 0.2s ease;

    &:hover,
    &:focus-visible {
      color: var(--el-color-primary);
    }

    &:focus-visible {
      outline: none;
    }

    &.level-1 {
      display: none;
    }

    &.level-2 {
      padding-left: 0;
    }

    &.level-3 {
      padding-left: 14px;
      font-size: 12.5px;
      color: var(--el-text-color-placeholder);
    }
  }
}

/* --- 阅读设置气泡（el-popover 内容 teleport 到 body） --- */
.reader-settings-pop {
  // 本项目暗色下 --el-bg-color-overlay 未反转（EP 弹层默认底），局部变量映射到已反转的 --el-bg-color
  html.dark & {
    --el-bg-color-overlay: var(--el-bg-color);
    border-color: var(--el-border-color-light);
  }

  .reader-settings-panel {
    display: flex;
    flex-direction: column;
    gap: 14px;
  }

  .reader-settings-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
  }

  .reader-settings-label {
    flex-shrink: 0;
    font-size: 13px;
    color: var(--el-text-color-regular);
  }

  .reader-settings-footer {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    padding-top: 12px;
    border-top: 1px solid var(--el-border-color-light);
  }

  .reader-settings-hint {
    font-size: 12px;
    color: var(--el-text-color-placeholder);
  }
}
</style>
