<template>
  <div class="blog-page">
    <div class="blog-container">
      <header class="blog-hero">
        <div class="hero-eyebrow">TXING AI · BLOG</div>
        <h1>博客</h1>
        <p>AI 原生写作 · 知识沉淀 · 与阅读伴侣对话</p>
      </header>

      <div class="blog-toolbar">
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
        <router-link to="/blog/archive" class="toolbar-link">归档 →</router-link>
        <a href="/api/blog/rss.xml" target="_blank" rel="noopener" class="toolbar-link">RSS</a>
      </div>

      <div v-if="year" class="active-filter">
        <span>时间：{{ year }}<template v-if="month"> 年 {{ month }} 月</template><template v-else> 年</template></span>
        <button type="button" @click="clearYear">清除</button>
      </div>

      <div v-if="tags.length" class="tag-cloud">
        <router-link
          v-for="tag in tags"
          :key="tag.slug"
          :to="`/blog/tags/${tag.slug}`"
          class="tag-pill"
        >
          {{ tag.name }}<span class="tag-count">{{ tag.articleCount }}</span>
        </router-link>
      </div>

      <section class="post-list" v-loading="loading">
        <template v-if="posts.length">
          <router-link
            v-for="post in posts"
            :key="post.id"
            :to="`/blog/${post.slug}`"
            class="post-row"
          >
            <div class="post-body">
              <div class="post-meta">
                <span>{{ formatDate(post.publishedAt) }}</span>
                <span class="dot">·</span>
                <span>{{ post.readingMinutes }} 分钟</span>
                <span v-if="post.series" class="series-badge">{{ post.series.title }}</span>
              </div>
              <h2 class="post-title">{{ post.title }}</h2>
              <p v-if="post.summary" class="post-summary">{{ post.summary }}</p>
              <div v-if="post.tags && post.tags.length" class="post-tags">
                <span v-for="tag in post.tags" :key="tag.id" class="post-tag">{{ tag.name }}</span>
              </div>
            </div>
            <div class="post-side">
              <span class="views">{{ formatViews(post.views) }} 阅读</span>
              <span class="arrow">→</span>
            </div>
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
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Search } from '@element-plus/icons-vue'
import blogApi from '@/api/blog'
import { formatDate, formatViews } from '@/utils/blogFormat'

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
  padding: 64px 24px 110px;
  background:
    radial-gradient(circle at 12% 0%, color-mix(in srgb, var(--el-color-primary) 7%, transparent), transparent 42%),
    transparent;
}

.blog-container {
  max-width: 940px;
  margin: 0 auto;
}

.blog-hero {
  margin-bottom: 44px;
}

.hero-eyebrow {
  font-size: 12px;
  letter-spacing: 0.22em;
  text-transform: uppercase;
  color: var(--el-text-color-placeholder);
}

.blog-hero h1 {
  margin: 14px 0 0;
  font-size: clamp(38px, 6vw, 60px);
  line-height: 1.05;
  letter-spacing: -0.035em;
  color: var(--el-text-color-primary);
}

.blog-hero p {
  margin: 16px 0 0;
  max-width: 560px;
  font-size: 16px;
  color: var(--el-text-color-secondary);
}

.blog-toolbar {
  display: flex;
  align-items: center;
  gap: 16px;
  margin-bottom: 18px;
}

.search-input {
  max-width: 380px;
}

.toolbar-link {
  color: var(--el-text-color-secondary);
  font-size: 14px;
  text-decoration: none;
  transition: color 0.2s ease;
}

.toolbar-link:hover {
  color: var(--el-color-primary);
}

.active-filter {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  padding: 6px 14px;
  margin-bottom: 14px;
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

.tag-cloud {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-bottom: 34px;
}

.tag-pill {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 5px 12px;
  border-radius: 999px;
  border: 1px solid var(--el-border-color-lighter);
  color: var(--el-text-color-regular);
  background: var(--el-bg-color);
  font-size: 13px;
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

.post-list {
  min-height: 220px;
}

.post-row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 28px;
  padding: 28px 4px;
  border-bottom: 1px solid var(--el-border-color-lighter);
  text-decoration: none;
  color: inherit;
  transition: transform 0.25s ease, background 0.25s ease;
}

.post-row:hover {
  transform: translateX(4px);
}

.post-body {
  min-width: 0;
}

.post-meta {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  font-size: 12.5px;
  color: var(--el-text-color-placeholder);
  letter-spacing: 0.02em;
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
  margin: 10px 0 0;
  font-size: 24px;
  line-height: 1.4;
  letter-spacing: -0.02em;
  color: var(--el-text-color-primary);
  transition: color 0.2s ease;
}

.post-row:hover .post-title {
  color: var(--el-color-primary);
}

.post-summary {
  margin: 10px 0 0;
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
  gap: 8px;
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

.post-side {
  display: flex;
  align-items: center;
  gap: 14px;
  padding-top: 6px;
  flex-shrink: 0;
  color: var(--el-text-color-placeholder);
  font-size: 12.5px;
}

.arrow {
  font-size: 18px;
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

@media (max-width: 720px) {
  .blog-page {
    padding: 40px 16px 80px;
  }

  .blog-toolbar {
    flex-direction: column;
    align-items: stretch;
  }

  .search-input {
    max-width: none;
  }

  .post-row {
    padding: 22px 0;
    gap: 12px;
  }

  .post-title {
    font-size: 20px;
  }

  .post-side {
    display: none;
  }
}
</style>
