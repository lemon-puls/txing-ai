<template>
  <div class="tag-page">
    <div class="tag-container">
      <header class="tag-header">
        <router-link to="/blog" class="back-link">← 博客</router-link>
        <div class="tag-title-row">
          <span class="hash">#</span>
          <h1>{{ tagName || route.params.slug }}</h1>
        </div>
        <p>{{ total }} 篇文章</p>
      </header>

      <section v-loading="loading" class="post-list">
        <template v-if="posts.length">
          <router-link v-for="post in posts" :key="post.id" :to="`/blog/${post.slug}`" class="post-row">
            <div class="post-body">
              <div class="post-meta">
                <span>{{ formatDate(post.publishedAt) }}</span>
                <span class="dot">·</span>
                <span>{{ post.readingMinutes }} 分钟</span>
              </div>
              <h2>{{ post.title }}</h2>
              <p v-if="post.summary">{{ post.summary }}</p>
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
        <el-empty v-else-if="!loading" description="该标签下还没有文章" />
      </section>
    </div>
  </div>
</template>

<script setup>
import { onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import blogApi from '@/api/blog'
import { formatDate } from '@/utils/blogFormat'

defineOptions({ name: 'BlogTag' })

const route = useRoute()
const posts = ref([])
const total = ref(0)
const loading = ref(true)
const page = ref(1)
const pageSize = 10
const tagName = ref('')

async function loadTagName() {
  try {
    const res = await blogApi.tags()
    if (res.code === 0) {
      const matched = (res.data || []).find((t) => t.slug === route.params.slug)
      tagName.value = matched?.name || ''
    }
  } catch (e) {
    console.error('[blog] load tag failed', e)
  }
}

async function loadPosts() {
  loading.value = true
  try {
    const res = await blogApi.list({ page: page.value, pageSize, tag: route.params.slug })
    if (res.code === 0) {
      posts.value = res.data?.records || []
      total.value = res.data?.total || 0
    }
  } catch (e) {
    console.error('[blog] load tag posts failed', e)
  } finally {
    loading.value = false
  }
}

function onPageChange(next) {
  page.value = next
  loadPosts()
  window.scrollTo({ top: 0, behavior: 'smooth' })
}

watch(() => route.params.slug, () => {
  page.value = 1
  loadTagName()
  loadPosts()
})

onMounted(() => {
  loadTagName()
  loadPosts()
})
</script>

<style scoped>
.tag-page {
  flex: 1;
  min-height: calc(100vh - 64px);
  padding: 64px 24px 110px;
  background-color: var(--el-bg-color);
}

.tag-container {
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

.tag-title-row {
  display: flex;
  align-items: baseline;
  gap: 4px;
  margin-top: 18px;
}

.hash {
  font-size: 28px;
  color: var(--el-color-primary);
  opacity: 0.7;
}

.tag-header h1 {
  margin: 0;
  font-size: clamp(34px, 5vw, 48px);
  letter-spacing: -0.03em;
  color: var(--el-text-color-primary);
}

.tag-header p {
  margin: 10px 0 0;
  color: var(--el-text-color-placeholder);
  font-size: 14px;
}

.post-list {
  min-height: 200px;
  margin-top: 40px;
}

.post-row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 24px;
  padding: 24px 4px;
  border-bottom: 1px solid var(--el-border-color-lighter);
  text-decoration: none;
  color: inherit;
  transition: transform 0.25s ease;
}

.post-row:hover {
  transform: translateX(4px);
}

.post-meta {
  display: flex;
  gap: 8px;
  font-size: 12.5px;
  color: var(--el-text-color-placeholder);
}

.post-body h2 {
  margin: 8px 0 0;
  font-size: 21px;
  line-height: 1.45;
  color: var(--el-text-color-primary);
  transition: color 0.2s ease;
}

.post-row:hover h2 {
  color: var(--el-color-primary);
}

.post-body p {
  margin: 8px 0 0;
  font-size: 14px;
  line-height: 1.7;
  color: var(--el-text-color-secondary);
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.arrow {
  flex-shrink: 0;
  color: var(--el-text-color-placeholder);
  opacity: 0;
  transition: all 0.25s ease;
}

.post-row:hover .arrow {
  opacity: 1;
  color: var(--el-color-primary);
  transform: translateX(3px);
}

.pagination-wrap {
  display: flex;
  justify-content: center;
  padding-top: 36px;
}

@media (max-width: 720px) {
  .tag-page {
    padding: 40px 16px 80px;
  }
}
</style>
