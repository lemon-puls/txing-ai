<template>
  <div class="tag-page blog-public">
    <div class="page-shell">
      <BlogPageHeader
        eyebrow="TAG"
        :title="`#${tagName || route.params.slug}`"
        :description="`标签「${tagName || route.params.slug}」下的公开文章`"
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
            :index="(page - 1) * pageSize + index"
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

        <div v-else-if="!loading" class="state-card">
          <div class="state-eyebrow">EMPTY TAG</div>
          <h3>该标签下还没有文章</h3>
          <p>换个标签，或回到博客首页看看最新内容。</p>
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
  min-height: 200px;
}

.pagination-wrap {
  display: flex;
  justify-content: center;
  padding-top: var(--bp-space-8);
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
  .tag-page {
    padding: 40px 16px 80px;
  }
}
</style>
