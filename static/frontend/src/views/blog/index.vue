<template>
  <div class="blog-page">
    <div class="blog-shell">
      <header class="blog-hero">
        <div class="hero-eyebrow">TXING AI · BLOG</div>
        <h1>博客<span class="hero-dot">.</span></h1>
        <p>AI 原生写作 · 知识沉淀 · 与阅读伴侣对话</p>
      </header>

      <div class="blog-layout">
        <main class="blog-main">
          <div class="list-head">
            <el-input
              v-model="keyword"
              class="search-input"
              placeholder="搜索标题、摘要或正文…"
              clearable
              round
              @keyup.enter="applySearch"
              @clear="applySearch"
            >
              <template #prefix>
                <el-icon><Search /></el-icon>
              </template>
            </el-input>
            <span class="post-count">{{ total }} 篇</span>
          </div>

          <div v-if="year" class="active-filter">
            <span>时间：{{ year }}<template v-if="month"> 年 {{ month }} 月</template><template v-else> 年</template></span>
            <button type="button" @click="clearYear">清除</button>
          </div>

          <section class="post-list" v-loading="loading">
            <template v-if="posts.length">
              <router-link
                v-for="post in posts"
                :key="post.id"
                :to="`/blog/${post.slug}`"
                class="post-row"
              >
                <div class="post-date">
                  <span class="day">{{ dateParts(post.publishedAt).day }}</span>
                  <span class="ym">{{ dateParts(post.publishedAt).ym }}</span>
                </div>

                <div class="post-body">
                  <div class="post-meta">
                    <span v-if="post.series" class="series-badge">{{ post.series.title }}</span>
                    <span>{{ post.readingMinutes }} 分钟阅读</span>
                    <span class="dot">·</span>
                    <span>{{ formatViews(post.views) }} 次浏览</span>
                  </div>
                  <h2 class="post-title">{{ post.title }}</h2>
                  <p v-if="post.summary" class="post-summary">{{ post.summary }}</p>
                  <div v-if="post.tags && post.tags.length" class="post-tags">
                    <span v-for="tag in post.tags" :key="tag.id" class="post-tag">{{ tag.name }}</span>
                  </div>
                </div>

                <span class="arrow">→</span>
              </router-link>

              <div class="pagination-wrap">
                <el-pagination
                  background
                  layout="prev, pager, next"
                  :total="total"
                  :page-size="pageSize"
                  :current-page="page"
                  @current-change="onPageChange"
                />
              </div>
            </template>
            <el-empty v-else-if="!loading" description="还没有文章，敬请期待" />
          </section>
        </main>

        <aside class="blog-aside">
          <div class="aside-card">
            <div class="aside-title">关于这个博客</div>
            <p class="aside-text">
              记录 AI 工程实践、个人知识库构建与产品思考。文章以 Markdown 撰写，
              每篇都配有基于本文内容的 AI 阅读伴侣。
            </p>
          </div>

          <div v-if="tags.length" class="aside-card">
            <div class="aside-title">标签</div>
            <div class="tag-cloud">
              <router-link
                v-for="tag in tags"
                :key="tag.slug"
                :to="`/blog/tags/${tag.slug}`"
                class="tag-pill"
              >
                {{ tag.name }}<span class="tag-count">{{ tag.articleCount }}</span>
              </router-link>
            </div>
          </div>

          <div class="aside-card aside-links">
            <router-link to="/wiki">知识库 <span>→</span></router-link>
            <router-link to="/blog/archive">归档 <span>→</span></router-link>
            <a href="/api/blog/rss.xml" target="_blank" rel="noopener">RSS 订阅 <span>→</span></a>
          </div>
        </aside>
      </div>
    </div>

    <AiCompanion mode="global" />
  </div>
</template>

<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Search } from '@element-plus/icons-vue'
import blogApi from '@/api/blog'
import { formatViews } from '@/utils/blogFormat'
import AiCompanion from '@/components/blog/AiCompanion.vue'

defineOptions({ name: 'BlogList' })

const route = useRoute()
const router = useRouter()

const posts = ref([])
const tags = ref([])
const loading = ref(false)
const total = ref(0)
const page = ref(1)
const pageSize = 10
const keyword = ref('')

const year = computed(() => Number(route.query.year) || 0)
const month = computed(() => Number(route.query.month) || 0)

function dateParts(value) {
  if (!value) return { day: '—', ym: '' }
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) {
    const text = String(value)
    return { day: text.slice(8, 10) || '—', ym: text.slice(0, 7) }
  }
  return {
    day: String(date.getDate()).padStart(2, '0'),
    ym: `${date.getFullYear()}.${String(date.getMonth() + 1).padStart(2, '0')}`
  }
}

async function loadTags() {
  try {
    const res = await blogApi.tags()
    if (res.code === 0) tags.value = res.data || []
  } catch (e) {
    console.error('[blog] load tags failed', e)
  }
}

async function loadPosts() {
  loading.value = true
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
    } else {
      ElMessage.error(res.msg || '加载文章失败')
    }
  } catch (e) {
    console.error('[blog] load posts failed', e)
    ElMessage.error('加载文章失败')
  } finally {
    loading.value = false
  }
}

function applySearch() {
  page.value = 1
  loadPosts()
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

watch([year, month], () => {
  page.value = 1
  loadPosts()
})

onMounted(() => {
  keyword.value = String(route.query.keyword || '')
  loadTags()
  loadPosts()
})
</script>

<style scoped>
.blog-page {
  flex: 1;
  min-height: calc(100vh - 64px);
  padding: 76px 24px 120px;
  background-color: var(--el-bg-color);
  background-image:
    radial-gradient(900px 380px at 8% -10%, color-mix(in srgb, var(--el-color-primary) 6%, transparent), transparent 70%),
    linear-gradient(180deg, color-mix(in srgb, var(--el-fill-color-light) 45%, transparent), transparent 240px);
}

.blog-shell {
  max-width: 1080px;
  margin: 0 auto;
}

.blog-hero {
  padding-bottom: 34px;
  border-bottom: 1px solid var(--el-border-color-lighter);
  margin-bottom: 44px;
}

.hero-eyebrow {
  font-size: 12px;
  letter-spacing: 0.24em;
  text-transform: uppercase;
  color: var(--el-text-color-placeholder);
}

.blog-hero h1 {
  margin: 14px 0 0;
  font-size: clamp(44px, 7vw, 76px);
  line-height: 1;
  font-weight: 650;
  letter-spacing: -0.045em;
  color: var(--el-text-color-primary);
}

.hero-dot {
  color: var(--el-color-primary);
}

.blog-hero p {
  margin: 18px 0 0;
  max-width: 560px;
  font-size: 16px;
  line-height: 1.7;
  color: var(--el-text-color-secondary);
}

.blog-layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 272px;
  gap: 64px;
  align-items: start;
}

.blog-main {
  min-width: 0;
}

.list-head {
  display: flex;
  align-items: center;
  gap: 16px;
  margin-bottom: 8px;
}

.search-input {
  max-width: 360px;
}

.post-count {
  margin-left: auto;
  font-size: 13px;
  color: var(--el-text-color-placeholder);
  white-space: nowrap;
}

.active-filter {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  padding: 6px 14px;
  margin: 10px 0 4px;
  border-radius: 999px;
  font-size: 13px;
  background: color-mix(in srgb, var(--el-color-primary) 8%, transparent);
  color: var(--el-color-primary);
}

.active-filter button {
  border: none;
  background: transparent;
  color: var(--el-text-color-secondary);
  cursor: pointer;
  font-size: 13px;
}

.post-list {
  min-height: 240px;
}

.post-row {
  display: grid;
  grid-template-columns: 58px minmax(0, 1fr) 22px;
  gap: 22px;
  align-items: start;
  padding: 26px 6px 28px;
  border-bottom: 1px solid var(--el-border-color-lighter);
  text-decoration: none;
  color: inherit;
  transition: background 0.25s ease, padding 0.25s ease;
}

.post-row:hover {
  background: color-mix(in srgb, var(--el-color-primary) 3%, transparent);
  border-radius: 12px;
  padding-left: 14px;
  padding-right: 14px;
}

.post-date {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding-top: 3px;
}

.post-date .day {
  font-size: 22px;
  font-weight: 650;
  letter-spacing: -0.02em;
  color: var(--el-text-color-primary);
  font-variant-numeric: tabular-nums;
}

.post-date .ym {
  font-size: 11.5px;
  letter-spacing: 0.04em;
  color: var(--el-text-color-placeholder);
  font-variant-numeric: tabular-nums;
}

.post-meta {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  font-size: 12.5px;
  color: var(--el-text-color-placeholder);
}

.dot {
  opacity: 0.5;
}

.series-badge {
  padding: 2px 9px;
  border-radius: 999px;
  font-size: 11.5px;
  color: var(--el-color-primary);
  background: color-mix(in srgb, var(--el-color-primary) 9%, transparent);
}

.post-title {
  margin: 8px 0 0;
  font-size: 23px;
  line-height: 1.4;
  font-weight: 620;
  letter-spacing: -0.02em;
  color: var(--el-text-color-primary);
  transition: color 0.2s ease;
}

.post-row:hover .post-title {
  color: var(--el-color-primary);
}

.post-summary {
  margin: 9px 0 0;
  font-size: 14.5px;
  line-height: 1.75;
  color: var(--el-text-color-secondary);
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.post-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-top: 12px;
}

.post-tag {
  font-size: 12px;
  color: var(--el-text-color-placeholder);
}

.post-tag::before {
  content: '#';
  margin-right: 2px;
  opacity: 0.7;
}

.arrow {
  padding-top: 6px;
  font-size: 17px;
  color: var(--el-text-color-placeholder);
  opacity: 0;
  transform: translateX(-4px);
  transition: all 0.25s ease;
}

.post-row:hover .arrow {
  opacity: 1;
  transform: translateX(0);
  color: var(--el-color-primary);
}

.pagination-wrap {
  display: flex;
  justify-content: center;
  padding-top: 36px;
}

.blog-aside {
  position: sticky;
  top: 96px;
  display: flex;
  flex-direction: column;
}

.aside-card {
  padding: 20px 0;
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.aside-card:first-child {
  padding-top: 4px;
}

.aside-title {
  margin-bottom: 12px;
  font-size: 12px;
  letter-spacing: 0.16em;
  text-transform: uppercase;
  color: var(--el-text-color-placeholder);
}

.aside-text {
  margin: 0;
  font-size: 13.5px;
  line-height: 1.85;
  color: var(--el-text-color-secondary);
}

.tag-cloud {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.tag-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 5px 11px;
  border-radius: 999px;
  border: 1px solid var(--el-border-color-lighter);
  background: var(--el-bg-color);
  color: var(--el-text-color-regular);
  font-size: 12.5px;
  text-decoration: none;
  transition: all 0.2s ease;
}

.tag-pill:hover {
  color: var(--el-color-primary);
  border-color: color-mix(in srgb, var(--el-color-primary) 45%, transparent);
  transform: translateY(-1px);
}

.tag-count {
  font-size: 11px;
  color: var(--el-text-color-placeholder);
}

.aside-links {
  display: flex;
  flex-direction: column;
  gap: 10px;
  border-bottom: none;
}

.aside-links a {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 13.5px;
  color: var(--el-text-color-secondary);
  text-decoration: none;
  transition: color 0.2s ease;
}

.aside-links a:hover {
  color: var(--el-color-primary);
}

.aside-links a span {
  opacity: 0.6;
}

@media (max-width: 960px) {
  .blog-layout {
    grid-template-columns: minmax(0, 1fr);
    gap: 40px;
  }

  .blog-aside {
    position: static;
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
    gap: 0 28px;
  }
}

@media (max-width: 720px) {
  .blog-page {
    padding: 44px 16px 80px;
  }

  .blog-hero {
    margin-bottom: 30px;
  }

  .list-head {
    flex-wrap: wrap;
  }

  .search-input {
    max-width: none;
    flex: 1 1 100%;
  }

  .post-count {
    margin-left: 0;
  }

  .post-row {
    grid-template-columns: 44px minmax(0, 1fr);
    gap: 14px;
    padding: 22px 0;
  }

  .post-row:hover {
    padding-left: 0;
    padding-right: 0;
    background: transparent;
  }

  .post-date .day {
    font-size: 19px;
  }

  .post-title {
    font-size: 19px;
  }

  .arrow {
    display: none;
  }
}
</style>
