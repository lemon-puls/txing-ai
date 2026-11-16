<template>
  <div class="wiki-page">
    <div class="wiki-shell">
      <header class="wiki-hero">
        <div class="hero-eyebrow">KNOWLEDGE BASE</div>
        <h1>知识库<span class="hero-dot">.</span></h1>
        <p>由博客文章持续编译而成的知识网络。</p>
      </header>

      <div class="wiki-toolbar">
        <el-input
          v-model="keyword"
          class="search-input"
          placeholder="搜索知识页…"
          clearable
          round
          @keyup.enter="load"
          @clear="load"
        >
          <template #prefix><el-icon><Search /></el-icon></template>
        </el-input>
        <router-link to="/wiki/graph" class="toolbar-link">
          <el-icon :size="13"><Connection /></el-icon> 知识图谱
        </router-link>
        <router-link to="/blog" class="toolbar-link"><ArrowIcon direction="left" :size="12" /> 返回博客</router-link>
      </div>

      <!-- 屏幕阅读器播报：搜索结果数（视觉隐藏） -->
      <p class="sr-only" role="status" aria-live="polite">{{ announceText }}</p>

      <div v-loading="loading" class="wiki-body">
        <template v-if="viewState === 'content'">
          <section v-for="group in groups" :key="group.type" class="wiki-group">
            <div class="group-head">
              <h2>{{ group.label }}</h2>
              <span class="group-count">{{ group.items.length }}</span>
            </div>
            <div class="wiki-grid">
              <router-link
                v-for="page in group.items"
                :key="page.slug"
                :to="`/wiki/${page.slug}`"
                class="wiki-card"
              >
                <div class="card-head">
                  <span class="card-type">{{ typeLabel(page.pageType) }}</span>
                  <span class="card-date">{{ formatDate(page.updateTime) }}</span>
                </div>
                <h3>{{ page.title }}</h3>
                <p v-if="page.summary">{{ page.summary }}</p>
                <span class="card-arrow"><ArrowIcon :size="13" /></span>
              </router-link>
            </div>
          </section>
        </template>

        <!-- 加载失败：不再伪装成空态 -->
        <section v-else-if="viewState === 'error'" class="wiki-empty-card">
          <div class="empty-eyebrow">CONNECTION ERROR</div>
          <h2>知识库暂时加载失败</h2>
          <p>可能是网络波动或服务暂时不可用。稍后再试一次。</p>
          <div class="empty-actions">
            <el-button type="primary" round :loading="loading" @click="load">重试</el-button>
          </div>
        </section>

        <!-- 搜索无结果：与真空态区分 -->
        <section v-else-if="viewState === 'search-empty'" class="wiki-empty-card">
          <div class="empty-eyebrow">NO MATCHES</div>
          <h2>没有找到匹配的知识页</h2>
          <p>没有与「{{ keyword.trim() }}」相关的已发布知识页。换个关键词，或查看全部知识页。</p>
          <div class="empty-actions">
            <el-button type="primary" round @click="clearSearch">查看全部知识页</el-button>
            <router-link to="/blog" class="empty-link">去读博客 <ArrowIcon :size="13" /></router-link>
          </div>
        </section>

        <!-- 真空态：读者 / 管理员（仅管理员渲染后台入口） -->
        <section v-else-if="viewState === 'empty'" class="wiki-empty-card">
          <div class="empty-eyebrow">KNOWLEDGE IN PROGRESS</div>
          <h2>知识页正在生长</h2>
          <p>知识库由博客文章汇入后自动编译而成。作者审核发布知识页后，它们会按概览、实体、概念分组出现在这里。</p>
          <div class="empty-actions">
            <router-link to="/blog" class="empty-primary">去读博客 <ArrowIcon :size="13" /></router-link>
          </div>
          <div v-if="userStore.isAdmin" class="author-entry">
            <span class="author-label">作者视角</span>
            <router-link to="/admin/blog" class="empty-link">去后台汇入文章 <ArrowIcon :size="13" /></router-link>
            <router-link to="/admin/wiki?kb=blog&tab=sources" class="empty-link">进入博客知识库 <ArrowIcon :size="13" /></router-link>
          </div>
        </section>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { Connection, Search } from '@element-plus/icons-vue'
import ArrowIcon from '@/components/common/ArrowIcon.vue'
import wikiApi from '@/api/wiki'
import { formatDate } from '@/utils/blogFormat'
import { useUserStore } from '@/stores/user'
import { applySeo, absoluteUrl, clearSeo } from '@/utils/seo'

defineOptions({ name: 'WikiHome' })

const userStore = useUserStore()

const pages = ref([])
const total = ref(0)
const loading = ref(true)
const loadedOnce = ref(false)
const loadError = ref(false)
const keyword = ref('')

// 结果数播报：首次加载不读，之后搜索才读
const announceText = ref('')
let announceReady = false
function announceResults() {
  if (!announceReady) {
    announceReady = true
    return
  }
  const kw = keyword.value.trim()
  announceText.value = kw
    ? `搜索「${kw}」，找到 ${total.value} 个知识页`
    : `共 ${total.value} 个知识页`
}

const TYPE_LABELS = { summary: '概览', entity: '实体', concept: '概念' }
const TYPE_ORDER = ['summary', 'entity', 'concept']

function typeLabel(type) {
  return TYPE_LABELS[type] || type || '页面'
}

const groups = computed(() => {
  const map = new Map()
  for (const page of pages.value) {
    const type = page.pageType || 'other'
    if (!map.has(type)) map.set(type, [])
    map.get(type).push(page)
  }
  return [...map.entries()]
    .sort((a, b) => {
      const ai = TYPE_ORDER.indexOf(a[0])
      const bi = TYPE_ORDER.indexOf(b[0])
      return (ai === -1 ? 99 : ai) - (bi === -1 ? 99 : bi)
    })
    .map(([type, items]) => ({ type, label: typeLabel(type), items }))
})

// 状态判定顺序固定：加载中 → 失败 → 搜索空 → 真空 → 有内容
const viewState = computed(() => {
  if (loading.value) return 'loading'
  if (loadError.value) return 'error'
  if (keyword.value.trim() && total.value === 0) return 'search-empty'
  if (total.value === 0) return 'empty'
  return 'content'
})

async function load() {
  loading.value = true
  try {
    const res = await wikiApi.publicList(1, 200, keyword.value.trim())
    if (res.code === 0) {
      pages.value = res.data?.list || []
      const rawTotal = res.data?.total
      total.value = rawTotal != null && Number.isFinite(Number(rawTotal))
        ? Number(rawTotal)
        : (res.data?.list?.length || 0)
      announceResults()
      loadError.value = false
    } else {
      // 接口返回失败码也按失败态渲染，不能停留在空态文案上
      pages.value = []
      total.value = 0
      loadError.value = true
    }
  } catch (e) {
    console.error('[wiki] load failed', e)
    pages.value = []
    total.value = 0
    loadError.value = true
  } finally {
    loading.value = false
    loadedOnce.value = true
  }
}

function clearSearch() {
  keyword.value = ''
  load()
}

onMounted(() => {
  applySeo({
    title: '知识库 - Txing AI',
    description: '由博客文章持续编译而成的知识网络：概览、实体与概念页。',
    canonical: absoluteUrl('/wiki'),
    type: 'website'
  })
  load()
})

onBeforeUnmount(clearSeo)
</script>

<style scoped>
.wiki-page {
  flex: 1;
  min-height: calc(100vh - 64px);
  padding: 76px 24px 120px;
  background-color: var(--el-bg-color);
  background-image:
    radial-gradient(900px 380px at 8% -10%, color-mix(in srgb, var(--el-color-primary) 6%, transparent), transparent 70%),
    linear-gradient(180deg, color-mix(in srgb, var(--el-fill-color-light) 45%, transparent), transparent 240px);
}

.wiki-shell {
  /* 与公开博客统一内容宽（顶部/导航对齐，不重构内部卡片） */
  max-width: 1120px;
  margin: 0 auto;
}

.wiki-hero {
  padding-bottom: 32px;
  border-bottom: 1px solid var(--el-border-color-lighter);
  margin-bottom: 32px;
}

.hero-eyebrow {
  font-size: 12px;
  letter-spacing: 0.24em;
  text-transform: uppercase;
  color: var(--el-text-color-placeholder);
}

.wiki-hero h1 {
  margin: 14px 0 0;
  font-size: clamp(44px, 7vw, 72px);
  line-height: 1;
  font-weight: 650;
  letter-spacing: -0.045em;
  color: var(--el-text-color-primary);
}

.hero-dot {
  color: var(--el-color-primary);
}

.wiki-hero p {
  margin: 18px 0 0;
  font-size: 16px;
  line-height: 1.7;
  color: var(--el-text-color-secondary);
}

.wiki-toolbar {
  display: flex;
  align-items: center;
  gap: 16px;
  margin-bottom: 28px;
}

.search-input {
  max-width: 360px;
}

.toolbar-link {
  position: relative;
  display: inline-flex;
  align-items: center;
  gap: 4px;
  margin-left: auto;
  font-size: 14px;
  color: var(--el-text-color-secondary);
  text-decoration: none;
}

/* 22px 高的文字链接：纵向补到 44px 命中区（P3-2） */
.toolbar-link::after {
  content: '';
  position: absolute;
  inset: -11px 0;
}

.toolbar-link:hover {
  color: var(--el-color-primary);
}

/* 多条右侧链接时只由第一条推到右边，其余紧随其后 */
.toolbar-link + .toolbar-link {
  margin-left: 0;
}

.toolbar-link:hover .arrow-icon {
  transform: translateX(-3px);
}

.wiki-body {
  min-height: 240px;
}

/* 三态共用卡片：细边框 + 圆角，不使用默认 el-empty 插画 */
.wiki-empty-card {
  max-width: 640px;
  margin: 0 auto;
  padding: 48px 32px;
  text-align: center;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 18px;
  background: var(--el-bg-color);
}

.empty-eyebrow {
  font-size: 11.5px;
  letter-spacing: 0.22em;
  text-transform: uppercase;
  color: var(--el-text-color-placeholder);
}

.wiki-empty-card h2 {
  margin: 14px 0 0;
  font-size: 24px;
  line-height: 1.35;
  letter-spacing: -0.02em;
  color: var(--el-text-color-primary);
}

.wiki-empty-card p {
  margin: 12px auto 0;
  max-width: 480px;
  font-size: 14px;
  line-height: 1.75;
  color: var(--el-text-color-secondary);
}

.empty-actions {
  display: flex;
  align-items: center;
  justify-content: center;
  flex-wrap: wrap;
  gap: 12px;
  margin-top: 26px;
}

.empty-primary {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-height: 36px;
  padding: 0 24px;
  gap: 6px;
  border-radius: 999px;
  font-size: 14px;
  color: #fff;
  background: var(--el-color-primary);
  text-decoration: none;
  transition: background 0.2s ease;
}

.empty-primary:hover {
  background: var(--el-color-primary-light-3);
}

.empty-primary:hover .arrow-icon {
  transform: translateX(3px);
}

.empty-link {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 13.5px;
  color: var(--el-text-color-secondary);
  text-decoration: none;
  transition: color 0.2s ease;
}

.empty-link:hover {
  color: var(--el-color-primary);
}

.empty-link:hover .arrow-icon {
  transform: translateX(3px);
}

.author-entry {
  display: flex;
  align-items: center;
  justify-content: center;
  flex-wrap: wrap;
  gap: 16px;
  margin-top: 28px;
  padding-top: 20px;
  border-top: 1px solid var(--el-border-color-lighter);
}

.author-label {
  font-size: 11.5px;
  letter-spacing: 0.12em;
  text-transform: uppercase;
  color: var(--el-text-color-placeholder);
}

.wiki-group {
  margin-bottom: 42px;
}

.group-head {
  display: flex;
  align-items: baseline;
  gap: 10px;
  margin-bottom: 14px;
}

.group-head h2 {
  margin: 0;
  font-size: 20px;
  letter-spacing: -0.01em;
  color: var(--el-text-color-primary);
}

.group-count {
  font-size: 12px;
  color: var(--el-text-color-placeholder);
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

.wiki-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 14px;
}

/* 只有一个词条的分组：跨两列展示，避免右侧两个空列像「没加载完」（P3-3） */
@media (min-width: 721px) {
  .wiki-grid:has(.wiki-card:only-child) .wiki-card {
    grid-column: span 2;
  }
}

.wiki-card {
  position: relative;
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 18px 20px;
  border-radius: 14px;
  border: 1px solid var(--el-border-color-lighter);
  background: var(--el-bg-color);
  text-decoration: none;
  color: inherit;
  transition: all 0.2s ease;
}

.wiki-card:hover {
  border-color: color-mix(in srgb, var(--el-color-primary) 40%, transparent);
  transform: translateY(-2px);
  box-shadow: 0 10px 26px color-mix(in srgb, var(--el-color-primary) 10%, transparent);
}

.card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.card-type {
  font-size: 11.5px;
  padding: 2px 9px;
  border-radius: 999px;
  color: var(--el-color-primary);
  background: color-mix(in srgb, var(--el-color-primary) 8%, transparent);
}

.card-date {
  font-size: 11.5px;
  color: var(--el-text-color-placeholder);
}

.wiki-card h3 {
  margin: 0;
  font-size: 17px;
  line-height: 1.45;
  color: var(--el-text-color-primary);
  transition: color 0.2s ease;
}

.wiki-card:hover h3 {
  color: var(--el-color-primary);
}

.wiki-card p {
  margin: 0;
  font-size: 13.5px;
  line-height: 1.7;
  color: var(--el-text-color-secondary);
  display: -webkit-box;
  -webkit-line-clamp: 3;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.card-arrow {
  align-self: flex-end;
  font-size: 15px;
  color: var(--el-text-color-placeholder);
  opacity: 0;
  transition: all 0.2s ease;
}

.wiki-card:hover .card-arrow {
  opacity: 1;
  color: var(--el-color-primary);
  transform: translateX(3px);
}

@media (max-width: 720px) {
  .wiki-page {
    padding: 44px 16px 80px;
  }

  .wiki-toolbar {
    flex-wrap: wrap;
  }

  .search-input {
    max-width: none;
    flex: 1 1 100%;
  }

  .toolbar-link {
    margin-left: 0;
  }

  .wiki-empty-card {
    padding: 32px 18px;
  }

  .empty-actions {
    flex-direction: column;
    align-items: stretch;
  }

  .empty-actions :deep(.el-button),
  .empty-primary {
    width: 100%;
    min-height: 40px;
  }
}
</style>
