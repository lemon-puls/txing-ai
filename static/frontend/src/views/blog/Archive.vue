<template>
  <div class="archive-page">
    <div class="archive-container">
      <header class="archive-header">
        <router-link to="/blog" class="back-link">← 博客</router-link>
        <h1>归档</h1>
        <p>按时间回看全部公开文章</p>
      </header>

      <div v-loading="loading" class="archive-body">
        <template v-if="groups.length">
          <section v-for="group in groups" :key="group.year" class="year-block">
            <div class="year-head">
              <h2>{{ group.year }}</h2>
              <span class="year-count">{{ group.total }} 篇</span>
            </div>
            <div class="months">
              <router-link
                v-for="item in group.months"
                :key="`${item.year}-${item.month}`"
                :to="`/blog?year=${item.year}&month=${item.month}`"
                class="month-chip"
              >
                <span class="month">{{ item.month }} 月</span>
                <span class="count">{{ item.count }}</span>
              </router-link>
            </div>
          </section>
        </template>
        <el-empty v-else-if="!loading" description="暂无归档" />
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import blogApi from '@/api/blog'

defineOptions({ name: 'BlogArchive' })

const archives = ref([])
const loading = ref(true)

const groups = computed(() => {
  const map = new Map()
  for (const item of archives.value) {
    if (!map.has(item.year)) map.set(item.year, { year: item.year, total: 0, months: [] })
    const group = map.get(item.year)
    group.total += item.count
    group.months.push(item)
  }
  return [...map.values()]
})

onMounted(async () => {
  try {
    const res = await blogApi.archive()
    if (res.code === 0) archives.value = res.data || []
  } catch (e) {
    console.error('[blog] load archive failed', e)
  } finally {
    loading.value = false
  }
})
</script>

<style scoped>
.archive-page {
  flex: 1;
  min-height: calc(100vh - 64px);
  padding: 64px 24px 110px;
  background-color: var(--el-bg-color);
}

.archive-container {
  max-width: 940px;
  margin: 0 auto;
}

.archive-header .back-link {
  font-size: 14px;
  color: var(--el-text-color-secondary);
  text-decoration: none;
}

.archive-header .back-link:hover {
  color: var(--el-color-primary);
}

.archive-header h1 {
  margin: 18px 0 0;
  font-size: clamp(36px, 5vw, 52px);
  letter-spacing: -0.03em;
  color: var(--el-text-color-primary);
}

.archive-header p {
  margin: 12px 0 0;
  color: var(--el-text-color-secondary);
}

.archive-body {
  min-height: 200px;
  margin-top: 48px;
}

.year-block {
  padding: 26px 0 30px;
  border-top: 1px solid var(--el-border-color-lighter);
}

.year-head {
  display: flex;
  align-items: baseline;
  gap: 14px;
}

.year-head h2 {
  margin: 0;
  font-size: 30px;
  letter-spacing: -0.02em;
  color: var(--el-text-color-primary);
}

.year-count {
  font-size: 13px;
  color: var(--el-text-color-placeholder);
}

.months {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-top: 16px;
}

.month-chip {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  padding: 8px 14px;
  border-radius: 999px;
  border: 1px solid var(--el-border-color-lighter);
  background: var(--el-bg-color);
  color: var(--el-text-color-regular);
  text-decoration: none;
  font-size: 14px;
  transition: all 0.2s ease;
}

.month-chip:hover {
  color: var(--el-color-primary);
  border-color: color-mix(in srgb, var(--el-color-primary) 45%, transparent);
  transform: translateY(-1px);
}

.month-chip .count {
  font-size: 12px;
  color: var(--el-text-color-placeholder);
}

@media (max-width: 720px) {
  .archive-page {
    padding: 40px 16px 80px;
  }
}
</style>
