<template>
  <div class="series-page blog-public">
    <div class="page-shell">
      <BlogPageHeader
        eyebrow="SERIES"
        :title="series?.title || route.params.slug"
        :description="series?.description || ''"
        :stats="[{ value: total, label: '篇文章' }]"
      >
        <template #actions>
          <router-link to="/blog" class="header-link"><ArrowIcon direction="left" :size="12" /> 全部文章</router-link>
        </template>
      </BlogPageHeader>

      <section v-loading="loading" class="post-list">
        <template v-if="posts.length">
          <ArticleListRow
            v-for="(post, index) in posts"
            :key="post.id"
            :post="post"
            :index="index"
          />
        </template>

        <div v-else-if="!loading" class="state-card">
          <div class="state-eyebrow">EMPTY SERIES</div>
          <h3>该系列下还没有文章</h3>
          <p>作者可能还在整理这个系列，先去读读其它文章吧。</p>
          <div class="state-actions">
            <router-link to="/blog" class="state-link">浏览全部文章 <ArrowIcon :size="13" /></router-link>
          </div>
        </div>
      </section>
    </div>
  </div>
</template>

<script setup>
import { onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import blogApi from '@/api/blog'
import BlogPageHeader from '@/components/blog/BlogPageHeader.vue'
import ArticleListRow from '@/components/blog/ArticleListRow.vue'
import ArrowIcon from '@/components/common/ArrowIcon.vue'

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
}

.page-shell {
  max-width: var(--bp-container);
  margin: 0 auto;
}

.header-link {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-family: var(--bp-mono);
  font-size: 12px;
  letter-spacing: 0.04em;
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

.post-list {
  min-height: 180px;
}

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
}

.state-card p {
  margin: 0;
  font-size: 14px;
  line-height: 1.7;
  color: var(--bp-text-muted);
}

.state-actions {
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

@media (max-width: 720px) {
  .series-page {
    padding: 40px 16px 80px;
  }
}
</style>
