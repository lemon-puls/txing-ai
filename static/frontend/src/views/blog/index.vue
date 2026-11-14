<template>
  <div class="blog-page blog-public">
    <div class="blog-shell">
      <BlogPageHeader
        eyebrow="TXING AI · BLOG"
        title="Blog"
        dense
        glow
        description="记录工程实践、产品设计与日常思考"
        :stats="heroStats"
      >
        <template #actions>
          <div class="hero-links">
            <router-link to="/blog/archive">归档</router-link>
            <a href="/api/blog/rss.xml" target="_blank" rel="noopener">RSS</a>
            <router-link to="/wiki" class="is-strong">知识库 <ArrowIcon :size="12" /></router-link>
          </div>
        </template>
      </BlogPageHeader>

      <!-- 筛选条：全部 / 系列 / 标签 + 搜索（移动端折叠为搜索按钮） -->
      <section class="filter-bar" aria-label="文章筛选">
        <div class="filter-tabs" role="tablist" aria-label="内容分类" @keydown="onTabsKeydown">
          <button
            v-for="tab in tabs"
            :key="tab.key"
            type="button"
            class="filter-pill"
            :class="{ 'is-active': activeTab === tab.key }"
            role="tab"
            :aria-selected="activeTab === tab.key ? 'true' : 'false'"
            @click="setTab(tab.key)"
          >
            {{ tab.label }}
          </button>
        </div>

        <div class="filter-search" :class="{ 'is-open': searchOpen }">
          <el-input
            ref="searchInputRef"
            v-model="keyword"
            class="search-input"
            placeholder="搜索标题、摘要或正文…"
            clearable
            @keyup.enter="applySearch"
            @clear="applySearch"
          >
            <template #prefix>
              <el-icon><Search /></el-icon>
            </template>
          </el-input>
        </div>

        <!-- 搜索状态 chip：窄屏输入框收起时提示当前关键词并提供清除入口（P2-3）；
             桌面输入框常驻可见，不重复渲染 -->
        <button
          v-if="searchChipVisible"
          type="button"
          class="search-chip"
          :aria-label="`清除搜索：${keyword.trim()}`"
          @click="clearSearch"
        >
          <span class="search-chip-text">搜索：<strong>{{ keyword.trim() }}</strong></span>
          <el-icon :size="12" aria-hidden="true"><Close /></el-icon>
        </button>

        <button
          ref="searchToggleRef"
          type="button"
          class="search-toggle"
          :aria-label="searchOpen ? '收起搜索' : '展开搜索'"
          :aria-expanded="searchOpen ? 'true' : 'false'"
          @click="toggleSearch"
        >
          <el-icon :size="18"><Search /></el-icon>
        </button>
      </section>

      <!-- 屏幕阅读器播报：搜索/筛选结果数（视觉隐藏） -->
      <p class="sr-only" role="status" aria-live="polite">{{ announceText }}</p>

      <transition name="bp-collapse">
        <div v-if="activeTab === 'series'" class="filter-panel">
          <template v-if="seriesList.length">
            <router-link
              v-for="item in seriesList"
              :key="item.id || item.slug"
              :to="`/blog/series/${item.slug}`"
              class="filter-chip"
            >
              <span class="chip-name">{{ item.title }}</span>
              <span v-if="item.articleCount" class="chip-count">{{ item.articleCount }}</span>
            </router-link>
          </template>
          <p v-else class="filter-empty">还没有系列，文章会以单篇形式发布。</p>
        </div>
      </transition>

      <transition name="bp-collapse">
        <div v-if="activeTab === 'tags'" class="filter-panel">
          <template v-if="tags.length">
            <router-link
              v-for="tag in tags"
              :key="tag.slug"
              :to="`/blog/tags/${tag.slug}`"
              class="filter-chip"
            >
              <span class="chip-name">#{{ tag.name }}</span>
              <span v-if="tag.articleCount" class="chip-count">{{ tag.articleCount }}</span>
            </router-link>
          </template>
          <p v-else class="filter-empty">还没有标签。</p>
        </div>
      </transition>

      <div v-if="year" class="active-filter">
        <span>
          时间：{{ year }}<template v-if="month"> 年 {{ month }} 月</template><template v-else> 年</template>
        </span>
        <button type="button" @click="clearYear">清除</button>
      </div>

      <!-- 搜索即问答：问句式关键词直接给 AI 回答，下面仍保留结果列表 -->
      <section v-if="aiQuestion" class="ask-card" aria-label="AI 回答">
        <div class="ask-head">
          <span class="ask-eyebrow">AI 回答</span>
          <span class="ask-question">{{ aiQuestion }}</span>
          <button
            v-if="aiState === 'loading' || aiState === 'streaming'"
            type="button"
            class="ask-action"
            @click="cancelAsk"
          >
            停止
          </button>
          <button v-else type="button" class="ask-action" @click="runAsk(aiQuestion)">重新回答</button>
        </div>
        <div v-if="aiError" class="ask-error">{{ aiError }}</div>
        <div v-else class="ask-body">
          <MarkdownViewer v-if="aiAnswer" :content="aiAnswerDisplay" theme="minimal" />
          <p v-else class="ask-loading">正在检索站内文章与知识库…</p>
        </div>
        <div v-if="aiCitations.length" class="ask-citations">
          <span class="ask-cite-label">引用</span>
          <router-link
            v-for="cite in aiCitations"
            :key="`${cite.type}:${cite.slug}`"
            class="ask-cite"
            :to="cite.type === 'wiki' ? `/wiki/${cite.slug}` : `/blog/${cite.slug}`"
          >
            {{ cite.title }}
          </router-link>
        </div>
        <p class="ask-hint">回答基于站内文章与知识库；需要继续追问可打开右下角「问博客」。</p>
      </section>

      <!-- 精选区：编辑精选优先，不足用最新文章补位；无精选时最新 3 篇三等分卡 -->
      <section v-if="displayPicks.length" class="featured-section" aria-labelledby="featured-title">
        <div class="section-head">
          <h2 id="featured-title" class="section-title">
            {{ hasEditorPicks ? '精选' : '最新' }}
            <span class="section-en">{{ hasEditorPicks ? 'FEATURED' : 'LATEST' }}</span>
          </h2>
          <button type="button" class="section-link" @click="scrollToPosts">全部文章 <ArrowIcon :size="12" /></button>
        </div>

        <div
          v-if="hasEditorPicks"
          class="featured-grid"
          :class="{ 'is-single': displayPicks.length === 1 }"
        >
          <ArticleCard
            :article="displayPicks[0]"
            variant="hero"
            :label="pickLabel(displayPicks[0])"
            show-views
            class="featured-hero"
          />
          <div v-if="sidePicks.length" class="featured-side">
            <!-- 侧列三张横向卡：缩略图 160px、标题两行 + 一行摘要 + 元信息，不是只有标题的窄条 -->
            <ArticleCard
              v-for="(item, index) in sidePicks"
              :key="item.id || item.slug"
              :article="item"
              variant="row"
              :index="index + 1"
              :label="pickLabel(item)"
            />
          </div>
        </div>

        <div v-else class="featured-grid is-grid">
          <ArticleCard
            v-for="(item, index) in displayPicks"
            :key="item.id || item.slug"
            :article="item"
            :variant="displayPicks.length === 1 ? 'hero' : 'card'"
            :index="index"
            label="最新"
          />
        </div>

      </section>

      <!-- 我的阅读：本机阅读历史（继续阅读）与稍后再读，只存 localStorage，清空仅影响当前浏览器 -->
      <section
        v-if="continueReading.length || readLaterList.length"
        class="my-reading"
        aria-labelledby="my-reading-title"
      >
        <div class="section-head">
          <h2 id="my-reading-title" class="section-title">
            我的阅读
            <span class="section-en">MY READING</span>
          </h2>
          <button
            v-if="continueReading.length"
            type="button"
            class="section-link"
            @click="clearReadingHistory"
          >
            清除历史
          </button>
        </div>

        <div v-if="continueReading.length" class="my-reading-block">
          <div class="my-reading-label">继续阅读</div>
          <div class="continue-grid">
            <div v-for="item in continueReading" :key="item.slug" class="continue-card">
              <router-link :to="`/blog/${item.slug}`" class="continue-main">
                <span class="continue-title">{{ item.title }}</span>
                <span class="continue-progress" aria-hidden="true">
                  <span class="continue-progress-fill" :style="{ width: `${item.progress}%` }"></span>
                </span>
                <span class="continue-meta">{{ item.progress >= 95 ? '已读完' : `读到 ${Math.max(1, Math.round(item.progress))}%` }}</span>
              </router-link>
              <button
                type="button"
                class="continue-remove"
                :aria-label="`从阅读历史移除《${item.title}》`"
                @click="removeFromHistory(item.slug)"
              >
                <el-icon :size="12"><Close /></el-icon>
              </button>
            </div>
          </div>
        </div>

        <div v-if="readLaterList.length" class="my-reading-block">
          <div class="my-reading-label">稍后再读</div>
          <div class="saved-chips">
            <span v-for="item in readLaterList" :key="item.slug" class="saved-chip">
              <router-link :to="`/blog/${item.slug}`" class="saved-chip-link">{{ item.title }}</router-link>
              <button
                type="button"
                class="saved-chip-remove"
                :aria-label="`从稍后再读移除《${item.title}》`"
                @click="removeFromReadLater(item.slug)"
              >
                <el-icon :size="11"><Close /></el-icon>
              </button>
            </span>
          </div>
        </div>
      </section>

      <!-- 全部文章：统一列表行 + 极简分页 -->
      <section
        v-if="!aiQuestion || posts.length || loading"
        id="all-posts"
        class="all-posts"
        aria-labelledby="all-posts-title"
      >
        <div class="section-head">
          <h2 id="all-posts-title" class="section-title">
            全部文章
            <span class="section-en">ALL POSTS</span>
          </h2>
          <!-- Hero 恒显示站点总量；筛选结果数在这里体现，避免两处数字语义混淆 -->
          <span class="section-count">
            {{ total }} 篇<template v-if="isFilteredEmpty && siteTotal"> / 全站 {{ siteTotal }} 篇</template>
          </span>
        </div>

        <div v-loading="loading" class="post-list">
          <template v-if="posts.length">
            <ArticleListRow
              v-for="(post, index) in posts"
              :key="post.id"
              :post="post"
              :index="(page - 1) * pageSize + index"
              :keyword="keyword"
            />

            <div v-if="total > pageSize" class="pagination-wrap">
              <el-pagination
                class="bp-pagination"
                layout="prev, pager, next"
                :total="total"
                :page-size="pageSize"
                :current-page="page"
                :pager-count="5"
                @current-change="onPageChange"
              />
            </div>
          </template>

          <div v-else-if="!loading && loadError" class="state-card">
            <div class="state-eyebrow">CONNECTION ERROR</div>
            <h3>文章列表加载失败</h3>
            <p>网络波动或服务暂时不可用，稍后再试一次。</p>
            <div class="state-actions">
              <el-button type="primary" round :loading="loading" @click="loadPosts">重试</el-button>
            </div>
          </div>

          <div v-else-if="!loading && isFilteredEmpty && !aiQuestion" class="state-card">
            <div class="state-eyebrow">NO MATCHES</div>
            <h3>{{ keyword.trim() ? `没有找到包含「${keyword.trim()}」的文章` : '没有找到匹配的文章' }}</h3>
            <p>换个关键词，或清除时间筛选后再看看。</p>
            <p v-if="siteTotal" class="state-hint">全站共 {{ siteTotal }} 篇文章，清除筛选后即可浏览。</p>
            <div class="state-actions">
              <el-button round @click="resetFilters">清除筛选</el-button>
              <router-link to="/blog/archive" class="state-link">浏览归档 <ArrowIcon :size="13" /></router-link>
            </div>
          </div>

          <div v-else-if="!loading" class="state-card">
            <div class="state-eyebrow">EMPTY BLOG</div>
            <h3>还没有公开文章</h3>
            <p v-if="isAdmin">博客已经可以写作了。去后台新建第一篇文章，发布后会出现在这里。</p>
            <p v-else>作者还在整理第一批内容，敬请期待。</p>
            <div class="state-actions">
              <router-link v-if="isAdmin" to="/admin/blog/editor" class="state-btn">写第一篇文章</router-link>
              <router-link to="/wiki" class="state-link">先逛逛知识库 <ArrowIcon :size="13" /></router-link>
            </div>
          </div>
        </div>
      </section>
    </div>

    <AiCompanion mode="global" />
  </div>
</template>

<script setup>
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Close, Search } from '@element-plus/icons-vue'
import blogApi, { askBlog } from '@/api/blog'
import { useUserStore } from '@/stores/user'
import BlogPageHeader from '@/components/blog/BlogPageHeader.vue'
import ArticleCard from '@/components/blog/ArticleCard.vue'
import MarkdownViewer from '@/components/blog/MarkdownViewer.vue'
import ArticleListRow from '@/components/blog/ArticleListRow.vue'
import AiCompanion from '@/components/blog/AiCompanion.vue'
import ArrowIcon from '@/components/common/ArrowIcon.vue'
import { applySeo, absoluteUrl, clearSeo } from '@/utils/seo'
import { clearHistory, listHistory, listSaved, removeHistory, removeSaved } from '@/utils/readingList'

defineOptions({ name: 'BlogList' })

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()
const isAdmin = computed(() => Boolean(userStore.isAdmin))

const posts = ref([])
const featuredRaw = ref([])
// 我的阅读（本机）：继续阅读只看有进度的历史；稍后再读单独一块
const continueReading = ref([])
const readLaterList = ref([])
const tags = ref([])
const seriesList = ref([])
const loading = ref(false)
const loadError = ref(false)
const total = ref(0)
// 站点总量（不受筛选影响）：Hero 是站点自我介绍，不能跟着筛选变成「0 篇文章」
const siteTotal = ref(0)
const page = ref(1)
const pageSize = 10
const keyword = ref('')
const searchOpen = ref(false)
const searchInputRef = ref(null)
const searchToggleRef = ref(null)
const activeTab = ref('all')

// 窄屏（≤720，与筛选条折叠断点一致）输入框默认收起，搜索状态需要 chip 提示；
// 桌面输入框常驻可见，chip 不渲染避免重复展示同一关键词
const narrowQuery = window.matchMedia('(max-width: 720px)')
const isNarrow = ref(narrowQuery.matches)
function syncNarrow(e) {
  isNarrow.value = e.matches
}
const searchChipVisible = computed(() => Boolean(keyword.value.trim()) && isNarrow.value)

// 结果数播报：首次加载不播（避免页面一进来就读），之后搜索/筛选/翻页才读
const announceText = ref('')
let announceReady = false

// --- 搜索即问答：问句式关键词直接调用联合问答，关键词仍走列表 ---
const aiQuestion = ref('')
const aiAnswer = ref('')
const aiError = ref('')
const aiState = ref('idle') // idle | loading | streaming | done | error
let askController = null

// 模型偶尔把「## 结论」接在句子后面，补一个换行让 Markdown 正常渲染
const aiAnswerDisplay = computed(() => aiAnswer.value.replace(/([^\n])(#{1,6} )/g, '$1\n\n$2'))

const CITE_RE = /\[\[(post|wiki):([^\]|]+)\|([^\]]+)\]\]/g
const aiCitations = computed(() => {
  const seen = new Set()
  const out = []
  let match
  CITE_RE.lastIndex = 0
  while ((match = CITE_RE.exec(aiAnswer.value))) {
    const key = `${match[1]}:${match[2]}`
    if (seen.has(key)) continue
    seen.add(key)
    out.push({ type: match[1], slug: match[2], title: match[3] })
  }
  return out
})

const QUESTION_HINT_RE = /(如何|怎么|怎样|为什么|什么是|有哪些|哪个|哪篇|是否|能不能|可不可以|多少|谁|吗|呢)/
function isQuestionText(text) {
  const value = String(text || '').trim()
  if (!value) return false
  if (/[?？]$/.test(value)) return true
  return value.length >= 6 && QUESTION_HINT_RE.test(value)
}

function cancelAsk() {
  if (askController) {
    try {
      askController.abort()
    } catch {
      // 忽略
    }
    askController = null
  }
  if (aiState.value === 'loading' || aiState.value === 'streaming') aiState.value = 'idle'
}

function resetAsk() {
  cancelAsk()
  aiQuestion.value = ''
  aiAnswer.value = ''
  aiError.value = ''
  aiState.value = 'idle'
}

async function runAsk(question) {
  cancelAsk()
  aiQuestion.value = question
  aiAnswer.value = ''
  aiError.value = ''
  aiState.value = 'loading'
  const payload = {
    sessionId: `search-${Date.now()}-${Math.random().toString(36).slice(2, 8)}`,
    question,
    history: []
  }
  askController = await askBlog(payload, {
    onMessage: (frame) => {
      if (frame.type === 'content') {
        aiAnswer.value += frame.content || ''
        aiState.value = 'streaming'
      } else if (frame.type === 'error') {
        aiError.value = frame.error || '回答失败'
        aiState.value = 'error'
      }
    },
    onError: (e) => {
      if (e?.name === 'AbortError') return
      aiError.value = e?.message || '网络异常，请稍后重试'
      aiState.value = 'error'
    },
    onComplete: () => {
      askController = null
      if (aiState.value === 'error') return
      if (aiAnswer.value) {
        aiState.value = 'done'
      } else {
        aiError.value = '本次没有生成回答，请重试或换个问法'
        aiState.value = 'error'
      }
    }
  })
}
function announceResults() {
  if (!announceReady) {
    announceReady = true
    return
  }
  const parts = []
  if (keyword.value.trim()) parts.push(`搜索「${keyword.value.trim()}」`)
  if (year.value) parts.push(`${year.value} 年`)
  if (page.value > 1) parts.push(`第 ${page.value} 页`)
  const prefix = parts.length ? parts.join('，') + '，' : ''
  announceText.value = `${prefix}找到 ${total.value} 篇文章`
}

// 精选展示上限：桌面 4（1 hero + 3），窄屏 3；与 featured 标记数量解耦
const compactQuery = window.matchMedia('(max-width: 960px)')
const isCompact = ref(compactQuery.matches)
function syncCompact(e) {
  isCompact.value = e.matches
}

const tabs = [
  { key: 'all', label: '全部' },
  { key: 'series', label: '系列' },
  { key: 'tags', label: '标签' }
]

const year = computed(() => Number(route.query.year) || 0)
const month = computed(() => Number(route.query.month) || 0)
const isFilteredEmpty = computed(() => Boolean(keyword.value.trim()) || year.value > 0)

const heroStats = computed(() => [
  { value: siteTotal.value, label: '篇文章' },
  { value: seriesList.value.length, label: '系列' },
  { value: tags.value.length, label: '标签' }
])

function isFeatured(post) {
  return post?.featured === true || post?.featured === 1 || post?.featured === 'true'
}

// 编辑精选与自动补位文章混排时分别标注，避免补位文章被误读成「精选」
// label fillers separately from editor picks so auto-filled posts aren't read as featured
function pickLabel(item) {
  return isFeatured(item) ? '精选' : '最新'
}

// 精选区展示上限：1 张 hero + 3 张侧卡（窄屏 1 + 2），与 featured 标记数量解耦
// featured capacity: 1 hero + 3 side cards on desktop, 1 + 2 on compact screens
const FEATURED_CAP_DESKTOP = 4
const FEATURED_CAP_COMPACT = 3
const featuredCap = computed(() =>
  isCompact.value ? FEATURED_CAP_COMPACT : FEATURED_CAP_DESKTOP
)

const editorPicks = computed(() => featuredRaw.value.filter(isFeatured))

const displayPicks = computed(() => {
  // 搜索 / 时间筛选 / 翻页时隐藏精选区，避免与结果集错位
  if (isFilteredEmpty.value || page.value !== 1) return []
  const picks = editorPicks.value.slice(0, featuredCap.value)
  // 精选不足 3 篇时用最新文章补位，保证首行排版完整
  if (picks.length >= 3) return picks
  const pickIds = new Set(picks.map((item) => item.id))
  const fillers = posts.value.filter((item) => !pickIds.has(item.id))
  return [...picks, ...fillers].slice(0, 3)
})

const hasEditorPicks = computed(
  () => editorPicks.value.length > 0 && displayPicks.value.length > 0
)
const sidePicks = computed(() => displayPicks.value.slice(1))

async function loadTags() {
  try {
    const res = await blogApi.tags()
    if (res.code === 0) tags.value = res.data || []
  } catch (e) {
    console.error('[blog] load tags failed', e)
  }
}

// 系列统计用于 Hero；失败静默（筛选面板保持空态提示）
async function loadSeries() {
  try {
    const res = await blogApi.series()
    if (res.code === 0) seriesList.value = res.data || []
  } catch (e) {
    console.error('[blog] load series failed', e)
  }
}

async function loadFeatured() {
  try {
    const res = await blogApi.list(
      { page: 1, pageSize: FEATURED_CAP_DESKTOP, featured: 1 },
      { silent: true }
    )
    if (res.code === 0) featuredRaw.value = res.data?.records || []
  } catch (e) {
    // 接口尚未提供 featured 参数时静默退化到最新文章
    featuredRaw.value = []
    console.warn('[blog] featured list unavailable', e)
  }
}

// --- 我的阅读（本机 localStorage）：继续阅读 + 稍后再读 ---
function loadReadingLists() {
  continueReading.value = listHistory()
    .filter((item) => Number(item.progress) > 0)
    .slice(0, 4)
  readLaterList.value = listSaved().slice(0, 8)
}

function removeFromHistory(slug) {
  removeHistory(slug)
  loadReadingLists()
}

function removeFromReadLater(slug) {
  removeSaved(slug)
  loadReadingLists()
}

function clearReadingHistory() {
  clearHistory()
  loadReadingLists()
}

async function loadPosts() {
  loading.value = true
  loadError.value = false
  try {
    const res = await blogApi.list({
      page: page.value,
      pageSize,
      keyword: keyword.value.trim() || undefined,
      year: year.value || undefined,
      month: month.value || undefined
    })
    if (res.code === 0) {
      posts.value = res.data?.records || []
      total.value = res.data?.total || 0
      announceResults()
      syncSiteTotal()
    } else {
      loadError.value = true
    }
  } catch (e) {
    console.error('[blog] load posts failed', e)
    loadError.value = true
  } finally {
    loading.value = false
  }
}

// Hero 统计恒为站点总量：无筛选时直接复用列表 total，筛选/深链时补一次轻量全量请求
function syncSiteTotal() {
  if (!isFilteredEmpty.value) {
    siteTotal.value = total.value
  } else if (!siteTotal.value) {
    loadSiteTotal()
  }
}

let siteTotalLoading = false
async function loadSiteTotal() {
  if (siteTotalLoading) return
  siteTotalLoading = true
  try {
    const res = await blogApi.list({ page: 1, pageSize: 1 }, { silent: true })
    if (res.code === 0) siteTotal.value = res.data?.total || 0
  } catch (e) {
    console.warn('[blog] site total unavailable', e)
  } finally {
    siteTotalLoading = false
  }
}

function applySearch() {
  page.value = 1
  loadPosts()
  const kw = keyword.value.trim()
  if (kw && isQuestionText(kw)) {
    runAsk(kw)
  } else {
    resetAsk()
  }
}

function onPageChange(next) {
  page.value = next
  loadPosts()
  window.scrollTo({ top: 0, behavior: 'smooth' })
}

function clearYear() {
  const query = { ...route.query }
  delete query.year
  delete query.month
  router.push({ path: '/blog', query })
}

function resetFilters() {
  resetAsk()
  keyword.value = ''
  const hadDateFilter = year.value > 0
  const query = { ...route.query }
  delete query.year
  delete query.month
  delete query.keyword
  if (hadDateFilter) {
    router.push({ path: '/blog', query })
  } else {
    page.value = 1
    loadPosts()
  }
}

function setTab(key) {
  activeTab.value = activeTab.value === key ? 'all' : key
}

// 标签页按 ARIA tabs 惯例支持方向键/Home/End，避免只能 Tab 逐个穿过
function onTabsKeydown(event) {
  const keys = ['ArrowRight', 'ArrowLeft', 'Home', 'End']
  if (!keys.includes(event.key)) return
  event.preventDefault()
  const current = Math.max(0, tabs.findIndex((tab) => tab.key === activeTab.value))
  let next = current
  if (event.key === 'ArrowRight') next = (current + 1) % tabs.length
  if (event.key === 'ArrowLeft') next = (current - 1 + tabs.length) % tabs.length
  if (event.key === 'Home') next = 0
  if (event.key === 'End') next = tabs.length - 1
  activeTab.value = tabs[next].key
  nextTick(() => {
    document.querySelectorAll('.filter-pill')[next]?.focus?.()
  })
}

async function toggleSearch() {
  searchOpen.value = !searchOpen.value
  if (searchOpen.value) {
    await nextTick()
    searchInputRef.value?.focus?.()
  }
}

// chip 清除：回到全量结果并同步移除 URL 中的 keyword（深链场景），焦点回搜索按钮；
// 与 clearYear/resetFilters 的 URL 语义一致：只删自己的 query 键，保留其余筛选
async function clearSearch() {
  resetAsk()
  keyword.value = ''
  searchOpen.value = false
  page.value = 1
  loadPosts()
  if (route.query.keyword) {
    const query = { ...route.query }
    delete query.keyword
    router.push({ path: '/blog', query })
  }
  await nextTick()
  const toggle = searchToggleRef.value
  // 窄屏搜索按钮常在；兜底：按钮不可聚焦（display:none）时回搜索输入框
  if (toggle && toggle.offsetParent !== null) {
    toggle.focus()
  } else {
    searchInputRef.value?.focus?.()
  }
}

function scrollToPosts() {
  document.getElementById('all-posts')?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

watch([year, month], () => {
  resetAsk()
  page.value = 1
  loadPosts()
})

onMounted(() => {
  loadReadingLists()
  applySeo({
    title: '博客 - Txing AI',
    description: '记录工程实践、产品设计与日常思考的博客：AI 工程、知识管理与设计系统。',
    canonical: absoluteUrl('/blog'),
    type: 'website'
  })
  keyword.value = String(route.query.keyword || '')
  narrowQuery.addEventListener('change', syncNarrow)
  compactQuery.addEventListener('change', syncCompact)
  loadTags()
  loadFeatured()
  loadPosts()
  if (keyword.value.trim() && isQuestionText(keyword.value)) runAsk(keyword.value.trim())
  // 系列数只用于 Hero 统计：放到空闲时加载，首屏请求数只多 featured 一个
  // series count is hero-stat only → load when idle so first paint adds a single request
  const loadSeriesIdle = () => loadSeries()
  if (typeof window.requestIdleCallback === 'function') {
    window.requestIdleCallback(loadSeriesIdle, { timeout: 2000 })
  } else {
    setTimeout(loadSeriesIdle, 1200)
  }
})

onBeforeUnmount(() => {
  cancelAsk()
  clearSeo()
  narrowQuery.removeEventListener('change', syncNarrow)
  compactQuery.removeEventListener('change', syncCompact)
})
</script>

<style scoped>
.blog-page {
  flex: 1;
  min-height: calc(100vh - 64px);
  padding: 76px 24px 120px;
  background-image: linear-gradient(
    180deg,
    color-mix(in srgb, var(--bp-text) 2%, transparent),
    transparent 240px
  );
}

.blog-shell {
  max-width: var(--bp-container);
  margin: 0 auto;
}

/* --- Hero 右链接 --- */
.hero-links {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--bp-space-6);
  font-family: var(--bp-mono);
  font-size: 12px;
  letter-spacing: 0.04em;
}

.hero-links a {
  color: var(--bp-text-muted);
  text-decoration: none;
  transition: color var(--bp-ease);
}

.hero-links a:hover {
  color: var(--bp-accent-text);
}

.hero-links a.is-strong {
  color: var(--bp-accent-text);
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.hero-links a:hover .arrow-icon {
  transform: translateX(3px);
}

/* --- 筛选条 --- */
.filter-bar {
  display: flex;
  align-items: center;
  gap: var(--bp-space-4);
  padding-bottom: var(--bp-space-4);
  border-bottom: 1px solid var(--bp-line);
}

.ask-card {
  margin-top: var(--bp-space-8);
  padding: var(--bp-space-6);
  border: 1px solid var(--bp-line);
  border-radius: var(--bp-radius-card);
  background: var(--bp-surface);
}

.ask-head {
  display: flex;
  align-items: baseline;
  gap: var(--bp-space-3);
  flex-wrap: wrap;
  margin-bottom: var(--bp-space-3);
}

.ask-eyebrow {
  font-family: var(--bp-mono);
  font-size: 11px;
  letter-spacing: 0.08em;
  color: var(--bp-accent-text);
}

.ask-question {
  flex: 1;
  min-width: 0;
  font-size: 14px;
  font-weight: 600;
  color: var(--bp-text);
}

.ask-action {
  border: none;
  background: transparent;
  color: var(--bp-text-muted);
  font-size: 12px;
  cursor: pointer;
}

.ask-action:hover {
  color: var(--bp-accent-text);
}

.ask-body :deep(.article-main),
.ask-body :deep(.blog-article) {
  font-size: 14.5px;
}

.ask-loading {
  margin: 0;
  font-size: 13px;
  color: var(--bp-text-muted);
}

.ask-error {
  font-size: 13px;
  color: var(--el-color-danger);
}

.ask-citations {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--bp-space-2);
  margin-top: var(--bp-space-4);
}

.ask-cite-label {
  font-family: var(--bp-mono);
  font-size: 10.5px;
  letter-spacing: 0.08em;
  color: var(--bp-text-faint);
}

.ask-cite {
  padding: 3px 10px;
  border: 1px solid var(--bp-accent-line);
  border-radius: 999px;
  background: var(--bp-accent-soft);
  color: var(--bp-accent-text);
  font-size: 12px;
  text-decoration: none;
}

.ask-cite:hover {
  background: color-mix(in srgb, var(--bp-accent) 16%, transparent);
}

.ask-hint {
  margin: var(--bp-space-3) 0 0;
  font-size: 12px;
  color: var(--bp-text-faint);
}

.sr-only {
  position: absolute;
  width: 1px;
  height: 1px;
  margin: -1px;
  padding: 0;
  overflow: hidden;
  clip: rect(0 0 0 0);
  white-space: nowrap;
  border: 0;
}

.filter-tabs {
  display: flex;
  align-items: center;
  gap: var(--bp-space-2);
  flex-shrink: 0;
}

.filter-pill {
  position: relative;
  padding: 6px 14px;
  border: 1px solid transparent;
  border-radius: var(--bp-radius-pill);
  background: transparent;
  color: var(--bp-text-muted);
  font-family: var(--bp-sans);
  font-size: 13px;
  font-weight: 500;
  cursor: pointer;
  transition: background var(--bp-ease), color var(--bp-ease), border-color var(--bp-ease);
}

/* 触屏点按高度补到 44px：伪元素扩命中区，视觉尺寸不变（P3-2） */
.filter-pill::after,
.search-chip::after {
  content: '';
  position: absolute;
  inset: -7px 0;
}

.filter-pill:hover {
  color: var(--bp-text);
  background: color-mix(in srgb, var(--bp-text) 5%, transparent);
}

.filter-pill.is-active {
  color: var(--bp-accent-text);
  border-color: var(--bp-accent-line);
  background: var(--bp-accent-soft);
}

/* 搜索关键词 chip：激活筛选语义（同 is-active 胶囊族），单击整体即清除 */
.search-chip {
  position: relative;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
  max-width: 100%;
  min-height: 31px;
  padding: 6px 12px;
  border: 1px solid var(--bp-accent-line);
  border-radius: var(--bp-radius-pill);
  background: var(--bp-accent-soft);
  color: var(--bp-accent-text);
  font-family: var(--bp-sans);
  font-size: 12.5px;
  cursor: pointer;
  transition: background var(--bp-ease), color var(--bp-ease), border-color var(--bp-ease);
}

.search-chip-text {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.search-chip-text strong {
  font-weight: 600;
}

.search-chip .el-icon {
  flex-shrink: 0;
  opacity: 0.8;
}

.search-chip:hover {
  border-color: var(--bp-accent-text);
  background: color-mix(in srgb, var(--bp-accent-text) 12%, transparent);
}

.search-chip:hover .el-icon {
  opacity: 1;
}

.filter-search {
  flex: 1;
  display: flex;
  justify-content: flex-end;
  min-width: 0;
}

.search-input {
  width: 100%;
  max-width: 320px;
}

.search-input :deep(.el-input__wrapper) {
  border-radius: var(--bp-radius-pill);
  background: var(--bp-surface);
  box-shadow: 0 0 0 1px var(--bp-line) inset;
}

.search-input :deep(.el-input__wrapper.is-focus) {
  box-shadow: 0 0 0 1px var(--bp-accent-line) inset;
}

.search-toggle {
  position: relative;
  display: none;
  flex-shrink: 0;
  width: 36px;
  height: 36px;
  align-items: center;
  justify-content: center;
  border: 1px solid var(--bp-line);
  border-radius: 999px;
  background: var(--bp-surface);
  color: var(--bp-text-muted);
  cursor: pointer;
  transition: color var(--bp-ease), border-color var(--bp-ease);
}

.search-toggle::after {
  content: '';
  position: absolute;
  inset: -4px;
}

.search-toggle:hover {
  color: var(--bp-accent-text);
  border-color: var(--bp-accent-line);
}

.filter-panel {
  display: flex;
  flex-wrap: wrap;
  gap: var(--bp-space-2);
  padding: var(--bp-space-4) 0;
  border-bottom: 1px solid var(--bp-line);
}

.filter-chip {
  position: relative;
  display: inline-flex;
  align-items: center;
  gap: var(--bp-space-2);
  padding: 6px 12px;
  border: 1px solid var(--bp-line);
  border-radius: var(--bp-radius-pill);
  background: var(--bp-surface);
  color: var(--bp-text-secondary);
  font-size: 12.5px;
  text-decoration: none;
  transition: transform var(--bp-ease), border-color var(--bp-ease), color var(--bp-ease);
}

.filter-chip::after {
  content: '';
  position: absolute;
  inset: -5px 0;
}

.filter-chip:hover {
  transform: translateY(-2px);
  border-color: var(--bp-accent-line);
  color: var(--bp-accent-text);
}

.chip-count {
  font-family: var(--bp-mono);
  font-size: 10.5px;
  color: var(--bp-text-faint);
}

.filter-empty {
  margin: 0;
  font-size: 13px;
  color: var(--bp-text-muted);
}

.bp-collapse-enter-active,
.bp-collapse-leave-active {
  transition: opacity var(--bp-ease), transform var(--bp-ease);
}

.bp-collapse-enter-from,
.bp-collapse-leave-to {
  opacity: 0;
  transform: translateY(-4px);
}

.active-filter {
  display: inline-flex;
  align-items: center;
  gap: var(--bp-space-3);
  padding: 6px 14px;
  margin-top: var(--bp-space-4);
  border-radius: var(--bp-radius-pill);
  background: var(--bp-accent-soft);
  color: var(--bp-accent-text);
  font-size: 13px;
}

.active-filter button {
  border: none;
  background: transparent;
  color: var(--bp-text-muted);
  cursor: pointer;
  font-size: 13px;
}

/* --- 区块头 --- */
.featured-section {
  margin-top: var(--bp-space-16);
}

.section-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: var(--bp-space-4);
  padding-bottom: var(--bp-space-4);
  margin-bottom: var(--bp-space-6);
  border-bottom: 1px solid var(--bp-line);
}

.section-title {
  display: flex;
  align-items: baseline;
  gap: var(--bp-space-3);
  margin: 0;
  font-size: 20px;
  font-weight: 650;
  letter-spacing: -0.015em;
  color: var(--bp-text);
}

.section-en {
  font-family: var(--bp-mono);
  font-size: 11px;
  font-weight: 500;
  letter-spacing: 0.12em;
  color: var(--bp-text-faint);
}

.section-link {
  position: relative;
  display: inline-flex;
  align-items: center;
  gap: 4px;
  border: none;
  background: transparent;
  padding: 0;
  color: var(--bp-text-muted);
  font-family: var(--bp-mono);
  font-size: 12px;
  letter-spacing: 0.04em;
  cursor: pointer;
  transition: color var(--bp-ease);
}

/* 我的阅读：本机数据，视觉上比正式区块轻一档 */
.my-reading {
  margin-top: var(--bp-space-16);
}

.my-reading-block + .my-reading-block {
  margin-top: var(--bp-space-6);
}

.my-reading-label {
  margin-bottom: var(--bp-space-3);
  font-family: var(--bp-mono);
  font-size: 11px;
  letter-spacing: 0.12em;
  color: var(--bp-text-faint);
}

.continue-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: var(--bp-space-3);
}

.continue-card {
  position: relative;
  display: flex;
  align-items: stretch;
  border: 1px solid var(--bp-line);
  border-radius: 12px;
  background: var(--bp-surface);
  transition: border-color var(--bp-ease), transform var(--bp-ease);
}

.continue-card:hover {
  border-color: color-mix(in srgb, var(--el-color-primary) 35%, var(--bp-line));
}

.continue-main {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 12px 12px 10px;
  text-decoration: none;
  color: inherit;
}

.continue-title {
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  font-size: 13.5px;
  line-height: 1.45;
  color: var(--bp-text);
}

.continue-progress {
  display: block;
  height: 3px;
  border-radius: 2px;
  background: color-mix(in srgb, var(--bp-text-faint) 22%, transparent);
  overflow: hidden;
}

.continue-progress-fill {
  display: block;
  height: 100%;
  border-radius: inherit;
  background: var(--el-color-primary);
}

.continue-meta {
  font-family: var(--bp-mono);
  font-size: 11px;
  color: var(--bp-text-faint);
}

.continue-remove,
.saved-chip-remove {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  border: none;
  background: transparent;
  color: var(--bp-text-faint);
  cursor: pointer;
  transition: color var(--bp-ease);
}

.continue-remove {
  position: absolute;
  top: 6px;
  right: 6px;
  width: 22px;
  height: 22px;
  border-radius: 6px;
  opacity: 0;
}

.continue-card:hover .continue-remove,
.continue-remove:focus-visible {
  opacity: 1;
}

.continue-remove:hover,
.saved-chip-remove:hover {
  color: var(--el-color-danger);
}

/* 触摸端没有 hover：移除按钮常显，命中区补到 32px */
@media (hover: none) {
  .continue-remove {
    opacity: 1;
  }
}

.saved-chips {
  display: flex;
  flex-wrap: wrap;
  gap: var(--bp-space-2);
}

.saved-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  max-width: 100%;
  padding: 6px 10px;
  border: 1px solid var(--bp-line);
  border-radius: 999px;
  background: var(--bp-surface);
}

.saved-chip-link {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  max-width: 240px;
  font-size: 12.5px;
  text-decoration: none;
  color: var(--bp-text-muted);
  transition: color var(--bp-ease);
}

.saved-chip:hover .saved-chip-link {
  color: var(--bp-accent-text);
}

.saved-chip-remove {
  width: 18px;
  height: 18px;
  border-radius: 50%;
}

@media (max-width: 1024px) {
  .continue-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 640px) {
  .continue-grid {
    grid-template-columns: minmax(0, 1fr);
  }
  .continue-remove {
    opacity: 1;
    width: 28px;
    height: 28px;
  }
  .saved-chip-link {
    max-width: 180px;
  }
}

/* 14px 高的文字链接：纵向补到 44px 命中区 */
.section-link::after {
  content: '';
  position: absolute;
  inset: -15px 0;
}

.section-link:hover {
  color: var(--bp-accent-text);
}

.section-link:hover .arrow-icon {
  transform: translateX(3px);
}

.section-count {
  font-family: var(--bp-mono);
  font-size: 12px;
  color: var(--bp-text-faint);
}

/* --- 精选网格：1 大（7 列）+ 1–2 小（5 列）；无精选时三等分 --- */
.featured-grid {
  display: grid;
  grid-template-columns: repeat(12, minmax(0, 1fr));
  gap: var(--bp-space-6);
  align-items: stretch;
}

.featured-grid.is-grid {
  /* auto-fit：1 篇时整行、2 篇时各半、3 篇时三等分，避免少量文章留下空洞 */
  grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
}

/* 版式：hero 7 列 + 右侧 5 列竖排三张横向卡（原版布局） */
.featured-hero {
  grid-column: span 7;
}

.featured-side {
  grid-column: span 5;
  display: grid;
  /* 三行等高：内容长短不一时卡片底边仍然对齐，不留参差 */
  grid-auto-rows: 1fr;
  gap: var(--bp-space-4);
  min-width: 0;
}

/* 侧排卡：缩略图 160px + 标题两行 + 一行摘要，留白给足，避免「窄条」观感 */
.featured-side :deep(.article-card.is-row .ac-cover) {
  flex-basis: 160px;
  min-height: 150px;
}

.featured-side :deep(.article-card.is-row .ac-body) {
  padding: var(--bp-space-4) var(--bp-space-6);
  justify-content: center;
}

.featured-side :deep(.article-card.is-row .ac-title) {
  font-size: 18px;
}

.featured-side :deep(.article-card.is-row .ac-summary) {
  -webkit-line-clamp: 1;
}

/* 侧排卡不再显示标签：三行高度一致，元信息也不会折到第二行 */
.featured-side :deep(.article-card .ac-tags) {
  display: none;
}

.featured-grid.is-single .featured-hero {
  grid-column: span 12;
}

/* --- 全部文章 --- */
.all-posts {
  margin-top: var(--bp-space-16);
  scroll-margin-top: 88px;
}

.post-list {
  min-height: 240px;
}

.pagination-wrap {
  display: flex;
  justify-content: center;
  padding-top: var(--bp-space-8);
}

/* --- 空态 / 错误态 --- */
.state-card {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: var(--bp-space-2);
  padding: var(--bp-space-8);
  border: 1px solid var(--bp-line);
  border-radius: var(--bp-radius-card);
  background: var(--bp-surface);
}

.state-eyebrow {
  font-family: var(--bp-mono);
  font-size: 11px;
  letter-spacing: 0.14em;
  color: var(--bp-text-faint);
}

.state-card h3 {
  margin: var(--bp-space-2) 0 0;
  font-size: 20px;
  font-weight: 650;
  letter-spacing: -0.015em;
  color: var(--bp-text);
}

.state-card p {
  margin: 0;
  max-width: 520px;
  font-size: 14px;
  line-height: 1.7;
  color: var(--bp-text-muted);
}

.state-card .state-hint {
  font-family: var(--bp-mono);
  font-size: 12.5px;
  color: var(--bp-text-faint);
}

.state-actions {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--bp-space-4);
  margin-top: var(--bp-space-4);
}

.state-link {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 13px;
  color: var(--bp-text-muted);
  text-decoration: none;
}

.state-link:hover {
  color: var(--bp-accent-text);
}

.state-link:hover .arrow-icon {
  transform: translateX(3px);
}

.state-btn {
  display: inline-flex;
  align-items: center;
  padding: 8px 18px;
  border-radius: var(--bp-radius-pill);
  background: var(--bp-accent-text);
  color: #fff;
  font-size: 13px;
  text-decoration: none;
  transition: transform var(--bp-ease), opacity var(--bp-ease);
}

.state-btn:hover {
  transform: translateY(-2px);
  opacity: 0.92;
}

@media (max-width: 960px) {
  .featured-grid {
    grid-template-columns: minmax(0, 1fr);
  }

  .featured-hero,
  .featured-side,
  .featured-grid.is-single .featured-hero {
    grid-column: span 1;
  }

  .featured-grid.is-grid {
    grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
  }
}

@media (max-width: 720px) {
  .blog-page {
    padding: 44px 16px 80px;
  }

  .filter-bar {
    flex-wrap: wrap;
    gap: var(--bp-space-2);
  }

  .filter-search {
    display: none;
    flex: 1 1 100%;
    order: 3;
  }

  .filter-search.is-open {
    display: flex;
  }

  .filter-search .search-input {
    max-width: none;
  }

  .search-toggle {
    display: inline-flex;
    margin-left: auto;
  }

  .featured-section,
  .all-posts {
    margin-top: var(--bp-space-12);
  }

  .featured-grid.is-grid {
    grid-template-columns: minmax(0, 1fr);
  }

  .featured-side {
    gap: var(--bp-space-4);
  }

  .state-card {
    padding: var(--bp-space-6);
  }

  .state-actions {
    width: 100%;
    flex-direction: column;
    align-items: stretch;
  }

  .state-btn {
    justify-content: center;
    min-height: 40px;
  }
}

/* 自定义焦点环：筛选胶囊/搜索按钮/区块链接在键盘导航下可见 */
/* visible focus ring for filter pills, search toggle and section links */
.filter-pill:focus-visible,
.search-toggle:focus-visible,
.search-chip:focus-visible,
.section-link:focus-visible {
  outline: 2px solid var(--bp-accent);
  outline-offset: 2px;
  border-radius: var(--bp-radius-pill);
}
</style>
