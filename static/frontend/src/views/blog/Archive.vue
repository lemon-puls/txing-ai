<template>
  <div class="archive-page blog-public">
    <div class="page-shell">
      <BlogPageHeader
        eyebrow="ARCHIVE"
        title="归档"
        description="按时间回看全部公开文章"
        :stats="[{ value: total, label: '篇文章' }]"
      >
        <template #actions>
          <router-link to="/blog" class="header-link"><ArrowIcon direction="left" :size="12" /> 全部文章</router-link>
        </template>
      </BlogPageHeader>

      <div v-loading="loading" class="archive-body">
        <template v-if="groups.length">
          <section v-for="group in groups" :key="group.year" class="year-block">
            <div class="year-head">
              <span class="year-number">{{ group.year }}</span>
              <span class="year-count">{{ group.total }} 篇</span>
            </div>

            <div v-for="month in group.months" :key="`${group.year}-${month.month}`" class="month-block">
              <div class="month-head">
                <span class="month-label">{{ month.label }}</span>
                <span class="month-count">{{ month.items.length }} 篇</span>
              </div>
              <div class="month-list">
                <ArticleListRow
                  v-for="(item, index) in month.items"
                  :key="item.id"
                  :post="item"
                  :index="index"
                />
              </div>
            </div>
          </section>
        </template>

        <div v-else-if="!loading && loadError" class="state-card">
          <div class="state-eyebrow">CONNECTION ERROR</div>
          <h3>归档加载失败</h3>
          <p>网络波动或服务暂时不可用，稍后再试一次。</p>
          <div class="state-actions">
            <el-button type="primary" round :loading="loading" @click="load">重试</el-button>
          </div>
        </div>

        <div v-else-if="!loading" class="state-card">
          <div class="state-eyebrow">EMPTY ARCHIVE</div>
          <h3>暂无归档</h3>
          <p>公开文章发布后会按年月出现在这里。</p>
          <div class="state-actions">
            <router-link to="/blog" class="state-link">浏览博客 <ArrowIcon :size="13" /></router-link>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import blogApi from '@/api/blog'
import BlogPageHeader from '@/components/blog/BlogPageHeader.vue'
import ArticleListRow from '@/components/blog/ArticleListRow.vue'
import ArrowIcon from '@/components/common/ArrowIcon.vue'

defineOptions({ name: 'BlogArchive' })

const ARCHIVE_PAGE_SIZE = 50

const articles = ref([])
const total = ref(0)
const loading = ref(true)
const loadError = ref(false)

function parseDate(value) {
  if (!value) return null
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? null : date
}

// 按年 → 月分组；列表接口已按发布时间倒序，保持插入顺序即可
const groups = computed(() => {
  const yearMap = new Map()
  for (const item of articles.value) {
    const date = parseDate(item.publishedAt)
    if (!date) continue
    const year = date.getFullYear()
    const month = date.getMonth() + 1

    if (!yearMap.has(year)) {
      yearMap.set(year, { year, total: 0, monthMap: new Map(), months: [] })
    }
    const yearGroup = yearMap.get(year)
    if (!yearGroup.monthMap.has(month)) {
      const monthGroup = {
        month,
        label: `${String(month).padStart(2, '0')} 月`,
        items: []
      }
      yearGroup.monthMap.set(month, monthGroup)
      yearGroup.months.push(monthGroup)
    }
    yearGroup.monthMap.get(month).items.push(item)
    yearGroup.total += 1
  }

  return [...yearMap.values()]
    .sort((a, b) => b.year - a.year)
    .map((group) => ({
      year: group.year,
      total: group.total,
      months: [...group.months].sort((a, b) => b.month - a.month)
    }))
})

async function load() {
  loading.value = true
  loadError.value = false
  try {
    const records = []
    let count = 0
    // 公开列表 pageSize 上限 50：翻页拉全，页数兜底防异常响应死循环
    for (let page = 1; page <= 20; page += 1) {
      const res = await blogApi.list({ page, pageSize: ARCHIVE_PAGE_SIZE })
      if (res.code !== 0) throw new Error(res.msg || '加载归档失败')
      const batch = res.data?.records || []
      count = res.data?.total || 0
      records.push(...batch)
      if (records.length >= count || batch.length === 0) break
    }
    articles.value = records
    total.value = count
  } catch (e) {
    console.error('[blog] load archive failed', e)
    loadError.value = true
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<style scoped>
.archive-page {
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

.archive-body {
  min-height: 200px;
}

.year-block {
  padding: var(--bp-space-6) 0 var(--bp-space-8);
  border-top: 1px solid var(--bp-line);
}

.year-block:first-child {
  border-top: none;
  padding-top: 0;
}

.year-head {
  display: flex;
  align-items: baseline;
  gap: var(--bp-space-4);
}

.year-number {
  font-family: var(--bp-mono);
  font-size: clamp(40px, 5vw, 56px);
  line-height: 1;
  font-weight: 600;
  letter-spacing: -0.03em;
  color: var(--bp-text);
  font-variant-numeric: tabular-nums;
}

.year-count {
  font-family: var(--bp-mono);
  font-size: 12px;
  color: var(--bp-text-faint);
}

.month-block {
  margin-top: var(--bp-space-6);
}

.month-head {
  display: flex;
  align-items: baseline;
  gap: var(--bp-space-3);
  padding-bottom: var(--bp-space-2);
}

.month-label {
  font-family: var(--bp-mono);
  font-size: 13px;
  font-weight: 600;
  letter-spacing: 0.1em;
  text-transform: uppercase;
  color: var(--bp-text-muted);
}

.month-count {
  font-family: var(--bp-mono);
  font-size: 11px;
  color: var(--bp-text-faint);
}

.month-list {
  border-top: 1px solid var(--bp-line);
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
  .archive-page {
    padding: 40px 16px 80px;
  }

  .year-block {
    padding: var(--bp-space-4) 0 var(--bp-space-6);
  }
}
</style>
