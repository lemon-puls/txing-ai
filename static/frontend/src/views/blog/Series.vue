<template>
  <div class="series-page">
    <div class="series-container">
      <header class="series-header">
        <router-link to="/blog" class="back-link">← 博客</router-link>
        <div class="series-label">SERIES</div>
        <h1>{{ series?.title || route.params.slug }}</h1>
        <p v-if="series?.description">{{ series.description }}</p>
        <span class="series-count">{{ total }} 篇 · 按推荐顺序阅读</span>
      </header>

      <section v-loading="loading" class="series-list">
        <template v-if="posts.length">
          <router-link
            v-for="(post, index) in posts"
            :key="post.id"
            :to="`/blog/${post.slug}`"
            class="series-item"
          >
            <span class="series-index">{{ String(index + 1).padStart(2, '0') }}</span>
            <div class="series-body">
              <h2>{{ post.title }}</h2>
              <p v-if="post.summary">{{ post.summary }}</p>
              <div class="series-meta">
                <span>{{ formatDate(post.publishedAt) }}</span>
                <span class="dot">·</span>
                <span>{{ post.readingMinutes }} 分钟</span>
              </div>
            </div>
            <span class="arrow">→</span>
          </router-link>
        </template>
        <el-empty v-else-if="!loading" description="该系列下还没有文章" />
      </section>
    </div>
  </div>
</template>

<script setup>
import { onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import blogApi from '@/api/blog'
import { formatDate } from '@/utils/blogFormat'

defineOptions({ name: 'BlogSeries' })

const route = useRoute()
const series = ref(null)
const posts = ref([])
const total = ref(0)
const loading = ref(true)

async function loadSeries() {
  try {
    const res = await blogApi.series()
    if (res.code === 0) {
      series.value = (res.data || []).find((s) => s.slug === route.params.slug) || null
    }
  } catch (e) {
    console.error('[blog] load series failed', e)
  }
}

async function loadPosts() {
  loading.value = true
  try {
    const res = await blogApi.list({ page: 1, pageSize: 50, series: route.params.slug })
    if (res.code === 0) {
      posts.value = res.data?.records || []
      total.value = res.data?.total || 0
    }
  } catch (e) {
    console.error('[blog] load series posts failed', e)
  } finally {
    loading.value = false
  }
}

watch(() => route.params.slug, () => {
  loadSeries()
  loadPosts()
})

onMounted(() => {
  loadSeries()
  loadPosts()
})
</script>

<style scoped>
.series-page {
  flex: 1;
  min-height: calc(100vh - 64px);
  padding: 64px 24px 110px;
  background-color: var(--el-bg-color);
}

.series-container {
  max-width: 940px;
  margin: 0 auto;
}

.back-link {
  font-size: 14px;
  color: var(--el-text-color-secondary);
  text-decoration: none;
}

.back-link:hover {
  color: var(--el-color-primary);
}

.series-label {
  margin-top: 22px;
  font-size: 11px;
  letter-spacing: 0.22em;
  color: var(--el-text-color-placeholder);
}

.series-header h1 {
  margin: 8px 0 0;
  font-size: clamp(34px, 5vw, 50px);
  line-height: 1.15;
  letter-spacing: -0.03em;
  color: var(--el-text-color-primary);
}

.series-header p {
  margin: 14px 0 0;
  max-width: 620px;
  font-size: 15.5px;
  line-height: 1.8;
  color: var(--el-text-color-secondary);
}

.series-count {
  display: inline-block;
  margin-top: 14px;
  font-size: 13px;
  color: var(--el-text-color-placeholder);
}

.series-list {
  margin-top: 44px;
  min-height: 180px;
}

.series-item {
  display: flex;
  align-items: flex-start;
  gap: 20px;
  padding: 24px 4px;
  border-bottom: 1px solid var(--el-border-color-lighter);
  text-decoration: none;
  color: inherit;
  transition: transform 0.25s ease;
}

.series-item:hover {
  transform: translateX(4px);
}

.series-index {
  padding-top: 4px;
  font-family: 'JetBrains Mono', Consolas, monospace;
  font-size: 13px;
  color: var(--el-color-primary);
  opacity: 0.7;
}

.series-body {
  flex: 1;
  min-width: 0;
}

.series-body h2 {
  margin: 0;
  font-size: 21px;
  line-height: 1.45;
  color: var(--el-text-color-primary);
  transition: color 0.2s ease;
}

.series-item:hover h2 {
  color: var(--el-color-primary);
}

.series-body p {
  margin: 8px 0 0;
  font-size: 14px;
  line-height: 1.7;
  color: var(--el-text-color-secondary);
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.series-meta {
  display: flex;
  gap: 8px;
  margin-top: 10px;
  font-size: 12.5px;
  color: var(--el-text-color-placeholder);
}

.arrow {
  padding-top: 4px;
  color: var(--el-text-color-placeholder);
  opacity: 0;
  transition: all 0.25s ease;
}

.series-item:hover .arrow {
  opacity: 1;
  color: var(--el-color-primary);
  transform: translateX(3px);
}

@media (max-width: 720px) {
  .series-page {
    padding: 40px 16px 80px;
  }
}
</style>
