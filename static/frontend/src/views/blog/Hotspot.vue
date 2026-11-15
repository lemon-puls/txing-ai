<template>
  <div class="hotspot-page blog-public">
    <HotspotStarredDock />
    <div class="page-shell">
      <BlogPageHeader
        eyebrow="HOTSPOT"
        title="技术热点"
        description="每天由 AI 通过联网搜索收集的技术新闻与热点开源项目，附原文与日报解读"
        :stats="[{ value: items.length, label: '条热点' }]"
      >
        <template #actions>
          <div class="header-links">
            <router-link to="/blog" class="header-link">
              <ArrowIcon direction="left" :size="12" /> 博客
            </router-link>
            <router-link to="/blog/archive" class="header-link">归档</router-link>
            <router-link to="/wiki" class="header-link">知识库</router-link>
          </div>
        </template>
      </BlogPageHeader>

      <!-- 筛选条：Tab（新闻/项目）+ 领域 chips + 关键词搜索 -->
      <section class="filter-bar" aria-label="热点筛选">
        <div class="filter-tabs" role="tablist" aria-label="热点类型">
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

        <div class="filter-search">
          <el-input
            v-model="keyword"
            class="search-input"
            placeholder="搜索热点标题或摘要…"
            clearable
            @keyup.enter="applySearch"
            @clear="applySearch"
          >
            <template #prefix>
              <el-icon><Search /></el-icon>
            </template>
          </el-input>
          <el-button round size="small" class="search-btn" @click="applySearch">搜索</el-button>
        </div>
      </section>

      <!-- 领域 chips：单选，再点一次或点「全部」清空（不选 = 全部领域） -->
      <!-- 项目分类 chips：仅「热点开源项目」Tab 展示（AI 自动打标签） -->
      <transition name="hs-collapse">
        <div
          v-if="activeTab === 'project' && projectTags.length"
          class="filter-panel project-tag-panel"
          role="group"
          aria-label="按项目分类筛选"
        >
          <button
            type="button"
            class="filter-chip"
            :class="{ 'is-active': !activeTag }"
            :aria-pressed="!activeTag ? 'true' : 'false'"
            @click="setTag('')"
          >
            <span class="chip-name">全部分类</span>
          </button>
          <button
            v-for="tg in projectTags"
            :key="tg"
            type="button"
            class="filter-chip"
            :class="{ 'is-active': activeTag === tg }"
            :aria-pressed="activeTag === tg ? 'true' : 'false'"
            @click="setTag(tg)"
          >
            <span class="chip-name">{{ tg }}</span>
          </button>
        </div>
      </transition>

      <transition name="hs-collapse">
        <div v-if="domains.length" class="filter-panel" role="group" aria-label="按领域筛选">
          <button
            type="button"
            class="filter-chip"
            :class="{ 'is-active': !activeDomain }"
            :aria-pressed="!activeDomain ? 'true' : 'false'"
            @click="setDomain('')"
          >
            <span class="chip-name">全部领域</span>
          </button>
          <button
            v-for="d in domains"
            :key="d.key"
            type="button"
            class="filter-chip"
            :class="{ 'is-active': activeDomain === d.key }"
            :aria-pressed="activeDomain === d.key ? 'true' : 'false'"
            @click="setDomain(d.key)"
          >
            <span class="chip-name">{{ d.name }}</span>
          </button>
        </div>
      </transition>

      <!-- 屏幕阅读器播报 -->
      <p class="sr-only" role="status" aria-live="polite">{{ announceText }}</p>

      <!-- 首屏 skeleton -->
      <div v-if="loading" class="hotspot-body" aria-hidden="true">
        <el-skeleton :rows="3" animated class="hs-skeleton" />
        <el-skeleton :rows="3" animated class="hs-skeleton" />
        <el-skeleton :rows="3" animated class="hs-skeleton" />
      </div>

      <div v-else class="hotspot-body">
        <!-- 按日期分组小节：接口已按 first_seen 日期 desc、组内 heat desc 返回，保持插入顺序 -->
        <template v-if="groups.length">
          <section v-for="group in groups" :key="group.date" class="date-block" :aria-label="group.label">
            <div class="date-head">
              <span class="date-label">{{ group.label }}</span>
              <span class="date-count">{{ group.list.length }} 条</span>
            </div>
            <div class="date-list">
              <article v-for="item in group.list" :key="item.id" class="hs-card">
                <div class="hs-tags">
                  <span v-if="domainName(item)" class="hs-tag hs-tag-domain">{{ domainName(item) }}</span>
                  <span v-for="tg in item.tags || []" :key="tg" class="hs-tag hs-tag-cat">{{ tg }}</span>
                  <span class="hs-tag hs-tag-ai">AI 生成</span>
                  <span v-if="item.recurring" class="hs-tag hs-tag-recurring">持续关注</span>
                  <span class="hs-heat">热度 {{ item.heat }}</span>
                </div>

                <h3 class="hs-title" :title="displayTitle(item)">
                  <a
                    v-if="item.articleSlug"
                    :href="detailHref(item)"
                    class="hs-title-link"
                    @click.prevent="goDetail(item)"
                  >{{ displayTitle(item) }}</a>
                  <template v-else>{{ displayTitle(item) }}</template>
                </h3>

                <!-- GitHub 仓库关键信息：一眼看清体量、增速、创建时间与语言 -->
                <div v-if="repoMeta(item)" class="hs-repo-meta">{{ repoMeta(item) }}</div>

                <p v-if="item.summary" class="hs-summary" :title="item.summary">{{ item.summary }}</p>

                <div class="hs-foot">
                  <span class="hs-site" :title="item.siteName">
                    <img
                      v-if="item.siteIcon && !iconFailed[item.id]"
                      :src="item.siteIcon"
                      alt=""
                      class="hs-favicon"
                      @error="onIconError(item)"
                    />
                    <span v-else class="hs-favicon-fallback" aria-hidden="true">{{ siteInitial(item) }}</span>
                    <span class="hs-site-name">{{ item.siteName || '未知来源' }}</span>
                  </span>
                  <span class="hs-date">{{ item.date }}</span>
                  <span class="hs-actions">
                    <button
                      v-if="item.kind === 'project'"
                      type="button"
                      class="hs-star"
                      :class="{ 'is-starred': starredMap[item.url] }"
                      :aria-label="starredMap[item.url] ? `取消收藏 ${displayTitle(item)}` : `收藏 ${displayTitle(item)}`"
                      :title="starredMap[item.url] ? '取消收藏' : '收藏项目'"
                      @click="toggleStar(item)"
                    >
                      {{ starredMap[item.url] ? '★ 已收藏' : '☆ 收藏' }}
                    </button>
                    <button v-if="item.articleSlug" type="button" class="hs-detail" @click="goDetail(item)">
                      详情
                    </button>
                    <a :href="item.url" target="_blank" rel="noopener nofollow" class="hs-origin">原文 ↗</a>
                  </span>
                </div>
              </article>
            </div>
          </section>

          <!-- 无限滚动哨兵：公开布局真实滚动容器是 window/document -->
          <div ref="sentinelRef" class="hs-sentinel" aria-hidden="true"></div>
          <div v-if="loadingMore" class="hs-loading-more">
            <el-icon class="is-loading"><Loading /></el-icon>
            正在加载更多…
          </div>
        </template>

        <div v-else-if="loadError" class="state-card">
          <div class="state-eyebrow">CONNECTION ERROR</div>
          <h3>热点加载失败</h3>
          <p>网络波动或服务暂时不可用，稍后再试一次。</p>
          <div class="state-actions">
            <el-button type="primary" round :loading="loading" @click="reload">重试</el-button>
          </div>
        </div>

        <div v-else class="state-card">
          <div class="state-eyebrow">{{ appliedKeyword.trim() ? 'NO MATCHES' : 'EMPTY HOTSPOT' }}</div>
          <h3>{{ appliedKeyword.trim() ? `没有找到包含「${appliedKeyword.trim()}」的热点` : '暂无热点' }}</h3>
          <p>
            {{ appliedKeyword.trim() ? '换个关键词，或清除筛选后再看看。' : '每日热点生成后会自动出现在这里。' }}
          </p>
          <div class="state-actions">
            <el-button v-if="hasFilter" round @click="clearFilters">清除筛选</el-button>
            <router-link to="/blog" class="state-link">先去逛逛博客 <ArrowIcon :size="13" /></router-link>
          </div>
        </div>
      </div>
    </div>

  </div>
</template>

<script setup>
import { computed, nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Loading, Search } from '@element-plus/icons-vue'
import blogApi from '@/api/blog'
import BlogPageHeader from '@/components/blog/BlogPageHeader.vue'
import HotspotStarredDock from '@/components/blog/HotspotStarredDock.vue'
import { isStarred, toggleStarred } from '@/utils/hotspotStarred'
import ArrowIcon from '@/components/common/ArrowIcon.vue'
import { applySeo, absoluteUrl, clearSeo } from '@/utils/seo'

defineOptions({ name: 'BlogHotspot' })

const router = useRouter()

const tabs = [
  { key: 'news', label: '技术新闻' },
  { key: 'project', label: '热点开源项目' }
]

const PAGE_SIZE = 20

const activeTab = ref('news')
const activeDomain = ref('')
const activeTag = ref('')
const projectTags = ref([])
const keyword = ref('')
const appliedKeyword = ref('')
const domains = ref([])
const items = ref([])
const cursor = ref('')
const hasMore = ref(false)
const loading = ref(true)
const loadingMore = ref(false)
const loadError = ref(false)
const iconFailed = ref({})

const sentinelRef = ref(null)
let observer = null
// 哨兵在 v-if 内：首屏挂载时不存在，且切筛选会随 v-if 重建，需在每次数据到位后重新绑定
// the sentinel lives inside v-if: absent at mount and re-created per filter switch → rebind after each load
let observedSentinel = null
let fetchSeq = 0

const hasFilter = computed(() =>
  Boolean(activeDomain.value || activeTag.value || appliedKeyword.value.trim())
)

const announceText = computed(() => {
  if (loading.value) return ''
  if (loadError.value) return '热点加载失败'
  return `共 ${items.value.length} 条热点`
})

// 领域 key → 中文名：只信 meta 接口，缺失时回退显示 key（不硬编码默认映射）
const domainMap = computed(() => {
  const map = {}
  for (const d of domains.value) map[d.key] = d.name
  return map
})

function domainName(item) {
  if (!item?.domain) return ''
  return domainMap.value[item.domain] || item.domain
}

function siteInitial(item) {
  return String(item?.siteName || '?').trim().charAt(0).toUpperCase() || '?'
}

function onIconError(item) {
  iconFailed.value = { ...iconFailed.value, [item.id]: true }
}

// 日期分组标题：今天/昨天相对化，跨年带年份
function dateLabel(dateStr) {
  if (!dateStr) return '未知日期'
  const date = new Date(`${dateStr}T00:00:00`)
  if (Number.isNaN(date.getTime())) return dateStr
  const today = new Date()
  today.setHours(0, 0, 0, 0)
  const diff = Math.round((today.getTime() - date.getTime()) / 86400000)
  const weekday = ['周日', '周一', '周二', '周三', '周四', '周五', '周六'][date.getDay()]
  const base = `${date.getMonth() + 1} 月 ${date.getDate()} 日 · ${weekday}`
  const yearPrefix = date.getFullYear() === today.getFullYear() ? '' : `${date.getFullYear()} 年 `
  if (diff === 0) return `今天 · ${base}`
  if (diff === 1) return `昨天 · ${base}`
  return `${yearPrefix}${base}`
}

// 按日期分组；接口顺序即组间/组内顺序，保持插入序即可
const groups = computed(() => {
  const map = new Map()
  for (const item of items.value) {
    const key = item.date || 'unknown'
    if (!map.has(key)) {
      map.set(key, { date: key, label: dateLabel(item.date), list: [] })
    }
    map.get(key).list.push(item)
  }
  return [...map.values()]
})

// 项目类：中文名 · owner/repo；新闻保持原标题
function displayTitle(item) {
  if (item.cnName && item.kind === 'project') return `${item.cnName} · ${item.title}`
  return item.title
}

function formatStars(n) {
  if (!n) return ''
  return n >= 1000 ? `${(n / 1000).toFixed(1)}k` : String(n)
}

// 仓库指标：stars · 今日增速 · 创建时间 · 语言
function repoMeta(item) {
  if (item.kind !== 'project') return ''
  const parts = []
  if (item.stars) parts.push(`★ ${formatStars(item.stars)}`)
  if (item.starsToday) parts.push(`今日 +${item.starsToday}`)
  if (item.repoCreatedAt) parts.push(`创建于 ${String(item.repoCreatedAt).slice(0, 7)}`)
  if (item.language) parts.push(item.language)
  return parts.join(' · ')
}

// 收藏状态：url -> true；监听变更事件同步（收藏面板删除时也要更新列表按钮）
const starredMap = ref({})

function refreshStarred() {
  const map = {}
  for (const item of items.value) {
    if (isStarred(item.url)) map[item.url] = true
  }
  starredMap.value = map
}

function toggleStar(item) {
  const now = toggleStarred(item)
  starredMap.value = { ...starredMap.value, [item.url]: now }
}

function listParams() {
  return {
    tab: activeTab.value,
    domain: activeDomain.value || undefined,
    tag: activeTag.value || undefined,
    keyword: appliedKeyword.value.trim() || undefined,
    cursor: cursor.value || undefined,
    limit: PAGE_SIZE
  }
}

async function loadFirst() {
  const seq = ++fetchSeq
  loading.value = true
  loadError.value = false
  cursor.value = ''
  hasMore.value = false
  try {
    const res = await blogApi.getHotspotList(listParams(), { silent: true })
    if (seq !== fetchSeq) return
    if (res.code !== 0) throw new Error(res.msg || '加载热点失败')
    items.value = res.data?.items || []
    cursor.value = res.data?.nextCursor || ''
    hasMore.value = Boolean(res.data?.hasMore) && Boolean(cursor.value)
    refreshStarred()
  } catch (e) {
    console.error('[blog-hotspot] load list failed', e)
    if (seq !== fetchSeq) return
    loadError.value = true
  } finally {
    if (seq === fetchSeq) {
      loading.value = false
      ensureSentinelObserved()
      maybeLoadMoreOnVisible()
    }
  }
}

async function loadMore() {
  if (loading.value || loadingMore.value || !hasMore.value || loadError.value) return
  const seq = ++fetchSeq
  loadingMore.value = true
  try {
    const res = await blogApi.getHotspotList(listParams(), { silent: true })
    if (seq !== fetchSeq) return
    if (res.code !== 0) throw new Error(res.msg || '加载更多失败')
    const batch = res.data?.items || []
    // 游标防重：nextCursor 原样追加（同日多条正常），仅防整批重复
    const seen = new Set(items.value.map((it) => `${it.id}`))
    items.value.push(...batch.filter((it) => !seen.has(`${it.id}`)))
    cursor.value = res.data?.nextCursor || ''
    hasMore.value = Boolean(res.data?.hasMore) && Boolean(cursor.value)
    refreshStarred()
  } catch (e) {
    console.error('[blog-hotspot] load more failed', e)
    // 追加页失败静默：保留已有内容，停止自动加载（用户刷新可重试）
    hasMore.value = false
  } finally {
    if (seq === fetchSeq) {
      loadingMore.value = false
      ensureSentinelObserved()
      maybeLoadMoreOnVisible()
    }
  }
}

// 首屏/追加后哨兵可能仍在视口内：继续加载避免用户必须再滚一下
function maybeLoadMoreOnVisible() {
  if (!hasMore.value || loadingMore.value || loading.value) return
  const el = sentinelRef.value
  if (!el) return
  const rect = el.getBoundingClientRect()
  if (rect.top < window.innerHeight + 160) loadMore()
}

// 数据渲染后把（可能是新建的）哨兵绑到观察器上；元素换了才重新 observe
async function ensureSentinelObserved() {
  await nextTick()
  const el = sentinelRef.value
  if (!el || !observer) return
  if (observedSentinel === el) return
  observer.disconnect()
  observer.observe(el)
  observedSentinel = el
}

function resetAndReload() {
  items.value = []
  iconFailed.value = {}
  loadFirst()
}

function setTab(key) {
  if (activeTab.value === key) return
  activeTab.value = key
  activeTag.value = ''
  resetAndReload()
}

function setTag(tag) {
  const next = activeTag.value === tag ? '' : tag
  if (next === activeTag.value) return
  activeTag.value = next
  resetAndReload()
}

function setDomain(key) {
  if (activeDomain.value === key) return
  activeDomain.value = key
  resetAndReload()
}

function applySearch() {
  const next = keyword.value.trim()
  if (next === appliedKeyword.value.trim()) return
  appliedKeyword.value = next
  resetAndReload()
}

function clearFilters() {
  activeDomain.value = ''
  keyword.value = ''
  appliedKeyword.value = ''
  resetAndReload()
}

function reload() {
  resetAndReload()
}

function detailHref(item) {
  if (!item.articleSlug) return item.url || '#'
  const anchor = item.anchor || `hotspot-${item.id}`
  return `/blog/${item.articleSlug}#${anchor}`
}

function goDetail(item) {
  if (!item.articleSlug) return
  router.push(detailHref(item))
}

async function loadMeta() {
  try {
    const res = await blogApi.getHotspotMeta({ silent: true })
    if (res.code === 0) {
      domains.value = res.data?.domains || []
      projectTags.value = res.data?.projectTags || []
    }
  } catch (e) {
    // 领域 chips 属增强筛选：失败静默隐藏，不阻塞列表
    console.error('[blog-hotspot] load meta failed', e)
  }
}

function onStarredChanged() {
  refreshStarred()
}

onMounted(() => {
  window.addEventListener('hotspot:starred-changed', onStarredChanged)
  applySeo({
    title: '技术热点 - Txing AI',
    description: 'AI 每日收集的技术新闻与热点开源项目，附日报解读与原文链接。',
    canonical: absoluteUrl('/hotspot'),
    type: 'website'
  })
  loadMeta()
  loadFirst()
  observer = new IntersectionObserver(
    (entries) => {
      if (entries.some((entry) => entry.isIntersecting)) loadMore()
    },
    { rootMargin: '160px 0px' }
  )
})

onBeforeUnmount(() => {
  window.removeEventListener('hotspot:starred-changed', onStarredChanged)
  observer?.disconnect()
  observer = null
  observedSentinel = null
  fetchSeq += 1
  clearSeo()
})
</script>

<style scoped>
.hotspot-page {
  flex: 1;
  min-height: calc(100vh - 64px);
  padding: 64px 24px 110px;
}

.page-shell {
  max-width: var(--bp-container);
  margin: 0 auto;
}

.header-links {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--bp-space-6);
  font-family: var(--bp-mono);
  font-size: 12px;
  letter-spacing: 0.04em;
}

.header-link {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  color: var(--bp-text-muted);
  text-decoration: none;
  transition: color var(--bp-ease);
}

.header-link:hover {
  color: var(--bp-accent-text);
}

.header-link:hover .arrow-icon {
  transform: translateX(-3px);
}

/* --- 筛选条 --- */
.filter-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: var(--bp-space-4);
  padding-bottom: var(--bp-space-4);
  border-bottom: 1px solid var(--bp-line);
}

.filter-tabs {
  display: flex;
  gap: var(--bp-space-2);
}

.filter-pill {
  padding: 7px 16px;
  border: 1px solid var(--bp-line);
  border-radius: var(--bp-radius-pill);
  background: transparent;
  color: var(--bp-text-muted);
  font-size: 13.5px;
  cursor: pointer;
  transition: color var(--bp-ease), border-color var(--bp-ease), background var(--bp-ease);
}

.filter-pill:hover {
  color: var(--bp-text);
  border-color: var(--bp-line-strong);
}

.filter-pill.is-active {
  border-color: var(--bp-accent-line);
  background: var(--bp-accent-soft);
  color: var(--bp-accent-text);
  font-weight: 600;
}

.filter-search {
  display: flex;
  align-items: center;
  gap: var(--bp-space-2);
  min-width: 0;
}

.search-input {
  width: min(280px, 100%);
}

.search-btn {
  flex-shrink: 0;
}

/* --- 领域 chips --- */
.project-tag-panel {
  padding-top: var(--bp-space-2);
}

.filter-panel {
  display: flex;
  flex-wrap: wrap;
  gap: var(--bp-space-2);
  padding-top: var(--bp-space-4);
}

.filter-chip {
  display: inline-flex;
  align-items: center;
  padding: 4px 12px;
  border: 1px solid var(--bp-line);
  border-radius: var(--bp-radius-pill);
  background: transparent;
  color: var(--bp-text-muted);
  font-size: 12.5px;
  cursor: pointer;
  transition: color var(--bp-ease), border-color var(--bp-ease), background var(--bp-ease);
}

.filter-chip:hover {
  color: var(--bp-text);
  border-color: var(--bp-line-strong);
}

.filter-chip.is-active {
  border-color: var(--bp-accent-line);
  background: var(--bp-accent-soft);
  color: var(--bp-accent-text);
  font-weight: 600;
}

.hs-collapse-enter-active,
.hs-collapse-leave-active {
  transition: opacity var(--bp-ease), transform var(--bp-ease);
}

.hs-collapse-enter-from,
.hs-collapse-leave-to {
  opacity: 0;
  transform: translateY(-4px);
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

/* --- 日期分组 --- */
.hotspot-body {
  margin-top: var(--bp-space-8);
}

.hs-skeleton {
  padding: var(--bp-space-6);
  border: 1px solid var(--bp-line);
  border-radius: var(--bp-radius-card);
  background: var(--bp-surface);
}

.hs-skeleton + .hs-skeleton {
  margin-top: var(--bp-space-4);
}

.date-block {
  padding: var(--bp-space-6) 0;
}

.date-block + .date-block {
  border-top: 1px solid var(--bp-line);
}

.date-head {
  display: flex;
  align-items: baseline;
  gap: var(--bp-space-3);
  margin-bottom: var(--bp-space-4);
}

.date-label {
  font-family: var(--bp-mono);
  font-size: 15px;
  font-weight: 600;
  letter-spacing: 0.04em;
  color: var(--bp-text);
}

.date-count {
  font-family: var(--bp-mono);
  font-size: 11.5px;
  color: var(--bp-text-faint);
}

.date-list {
  display: flex;
  flex-direction: column;
  gap: var(--bp-space-3);
}

/* --- 条目卡 --- */
.hs-card {
  padding: var(--bp-space-4) var(--bp-space-6);
  border: 1px solid var(--bp-line);
  border-radius: var(--bp-radius-card);
  background: var(--bp-surface);
  transition: border-color var(--bp-ease), box-shadow var(--bp-ease);
}

.hs-card:hover {
  border-color: var(--bp-accent-line);
  box-shadow: var(--bp-shadow-hover);
}

.hs-tags {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--bp-space-2);
}

.hs-tag {
  padding: 2px 9px;
  border-radius: var(--bp-radius-pill);
  font-size: 11px;
  letter-spacing: 0.02em;
}

.hs-tag-domain {
  border: 1px solid var(--bp-line);
  color: var(--bp-text-secondary);
  background: var(--bp-surface-soft);
}

.hs-tag-cat {
  border: 1px solid var(--bp-line-strong, var(--bp-line));
  background: transparent;
  color: var(--bp-text-secondary);
}

.hs-repo-meta {
  margin-top: 6px;
  font-size: 12.5px;
  color: var(--bp-text-muted);
  letter-spacing: 0.01em;
}

.hs-tag-ai {
  border: 1px solid var(--bp-accent-line);
  background: var(--bp-accent-soft);
  color: var(--bp-accent-text);
}

.hs-tag-recurring {
  border: 1px solid color-mix(in srgb, var(--el-color-warning) 40%, transparent);
  background: color-mix(in srgb, var(--el-color-warning) 12%, transparent);
  color: var(--el-color-warning-dark-2, var(--el-color-warning));
}

.hs-heat {
  margin-left: auto;
  font-family: var(--bp-mono);
  font-size: 12px;
  font-variant-numeric: tabular-nums;
  color: var(--bp-text-faint);
  white-space: nowrap;
}

.hs-title-link {
  color: inherit;
  text-decoration: none;
}

.hs-title-link:hover,
.hs-title-link:focus-visible {
  color: var(--bp-accent-text);
  text-decoration: underline;
  text-underline-offset: 3px;
}

.hs-title {
  margin: var(--bp-space-3) 0 0;
  font-size: 16.5px;
  line-height: 1.45;
  font-weight: 650;
  color: var(--bp-text);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.hs-summary {
  margin: var(--bp-space-2) 0 0;
  font-size: 13.5px;
  line-height: 1.7;
  color: var(--bp-text-muted);
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.hs-foot {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--bp-space-3);
  margin-top: var(--bp-space-3);
}

.hs-site {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
  max-width: 46%;
}

.hs-favicon {
  width: 16px;
  height: 16px;
  border-radius: 4px;
  flex-shrink: 0;
}

.hs-favicon-fallback {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 16px;
  height: 16px;
  border-radius: 4px;
  background: var(--bp-surface-soft);
  border: 1px solid var(--bp-line);
  font-size: 10px;
  color: var(--bp-text-faint);
  flex-shrink: 0;
}

.hs-site-name {
  font-size: 12.5px;
  color: var(--bp-text-muted);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.hs-date {
  font-family: var(--bp-mono);
  font-size: 12px;
  color: var(--bp-text-faint);
  white-space: nowrap;
}

.hs-actions {
  display: inline-flex;
  align-items: center;
  gap: var(--bp-space-2);
  margin-left: auto;
}

.hs-detail {
  padding: 4px 12px;
  border: 1px solid var(--bp-accent-line);
  border-radius: var(--bp-radius-pill);
  background: var(--bp-accent-soft);
  color: var(--bp-accent-text);
  font-size: 12.5px;
  cursor: pointer;
  transition: background var(--bp-ease), color var(--bp-ease);
}

.hs-detail:hover {
  background: color-mix(in srgb, var(--el-color-primary) 16%, transparent);
}

.hs-detail:focus-visible,
.hs-origin:focus-visible,
.filter-pill:focus-visible,
.filter-chip:focus-visible {
  outline: 2px solid var(--bp-accent-line);
  outline-offset: 2px;
}

.hs-star {
  border: none;
  background: none;
  padding: 0;
  font-size: 12.5px;
  color: var(--bp-text-muted);
  cursor: pointer;
}

.hs-star:hover {
  color: var(--bp-accent-text);
}

.hs-star.is-starred {
  color: #e6a23c;
  font-weight: 600;
}

.hs-origin {
  font-size: 12.5px;
  color: var(--bp-text-muted);
  text-decoration: none;
  transition: color var(--bp-ease);
}

.hs-origin:hover {
  color: var(--bp-accent-text);
}

/* --- 无限滚动 --- */
.hs-sentinel {
  height: 1px;
}

.hs-loading-more {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: var(--bp-space-2);
  padding: var(--bp-space-6) 0;
  font-size: 13px;
  color: var(--bp-text-muted);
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
  color: var(--bp-text);
  overflow-wrap: anywhere;
}

.state-card p {
  margin: 0;
  font-size: 14px;
  line-height: 1.7;
  color: var(--bp-text-muted);
}

.state-actions {
  display: flex;
  align-items: center;
  gap: var(--bp-space-4);
  margin-top: var(--bp-space-3);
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

/* --- 响应式 --- */
@media (max-width: 720px) {
  .hotspot-page {
    padding: 40px 16px 80px;
  }

  .filter-bar {
    flex-direction: column;
    align-items: stretch;
  }

  .search-input {
    width: 100%;
    flex: 1;
  }

  .hs-card {
    padding: var(--bp-space-4);
  }

  .hs-title-link {
  color: inherit;
  text-decoration: none;
}

.hs-title-link:hover,
.hs-title-link:focus-visible {
  color: var(--bp-accent-text);
  text-decoration: underline;
  text-underline-offset: 3px;
}

.hs-title {
    white-space: normal;
    display: -webkit-box;
    -webkit-line-clamp: 2;
    -webkit-box-orient: vertical;
  }

  .hs-site {
    max-width: 60%;
  }

  .hs-actions {
    margin-left: 0;
  }

  .hs-foot {
    gap: var(--bp-space-2);
  }
}
</style>
