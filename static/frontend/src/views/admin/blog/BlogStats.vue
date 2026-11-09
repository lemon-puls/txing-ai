<template>
  <div class="stats-page">
    <header class="stats-head">
      <div>
        <h1 class="stats-title">博客数据</h1>
        <p class="stats-sub">阅读、发布与 AI 问答的整体情况</p>
      </div>
      <el-button round :loading="loading" @click="loadAll">刷新</el-button>
    </header>

    <div class="stat-cards">
      <div v-for="card in cards" :key="card.label" class="stat-card">
        <span class="stat-label">{{ card.label }}</span>
        <strong class="stat-value">{{ card.value }}</strong>
        <span class="stat-hint">{{ card.hint }}</span>
      </div>
    </div>

    <el-card shadow="never" class="panel">
      <template #header>
        <div class="panel-head">
          <span class="panel-title">阅读趋势</span>
          <el-radio-group v-model="range" size="small" @change="loadTrend">
            <el-radio-button :value="7">7 天</el-radio-button>
            <el-radio-button :value="30">30 天</el-radio-button>
            <el-radio-button :value="90">90 天</el-radio-button>
          </el-radio-group>
        </div>
      </template>
      <v-chart v-if="hasTrend" class="chart" :option="trendOption" autoresize />
      <el-empty v-else description="还没有阅读数据（文章被阅读后开始统计）" :image-size="90" />
    </el-card>

    <el-card shadow="never" class="panel">
      <template #header>
        <span class="panel-title">阅读排行</span>
      </template>
      <div v-if="topArticles.length" class="rank-list">
        <router-link
          v-for="(item, index) in topArticles"
          :key="item.id"
          class="rank-item"
          :to="`/admin/blog/editor/${item.id}`"
        >
          <span class="rank-no">{{ String(index + 1).padStart(2, '0') }}</span>
          <span class="rank-title">{{ item.title }}</span>
          <span class="rank-track"><i class="rank-bar" :style="{ width: barWidth(item.views) }"></i></span>
          <span class="rank-views">{{ item.views }} 阅读</span>
        </router-link>
      </div>
      <el-empty v-else description="还没有阅读数据" :image-size="90" />
    </el-card>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import { LineChart } from 'echarts/charts'
import { GridComponent, TooltipComponent } from 'echarts/components'
import VChart from 'vue-echarts'
import blogApi from '@/api/blog'
import { useThemeStore } from '@/stores/theme'

use([CanvasRenderer, LineChart, GridComponent, TooltipComponent])

defineOptions({ name: 'AdminBlogStats' })

const themeStore = useThemeStore()
const overview = ref(null)
const trend = ref([])
const topArticles = ref([])
const range = ref(30)
const loading = ref(false)

const textColor = computed(() => (themeStore.isDark ? '#a3a6ad' : '#52514e'))
const gridColor = computed(() => (themeStore.isDark ? '#2b2b2b' : '#ececec'))
const accent = '#2a78d6'

const cards = computed(() => {
  const o = overview.value || {}
  return [
    { label: '文章总数', value: o.totalArticles ?? '—', hint: `已发布 ${o.published ?? 0} · 草稿 ${o.drafts ?? 0}` },
    { label: '归档', value: o.archived ?? 0, hint: '已归档的文章' },
    { label: '总阅读', value: o.totalViews ?? 0, hint: '按访客 IP + 天去重' },
    { label: '近 7 天阅读', value: o.viewsLast7Days ?? 0, hint: '最近 7 天累计' },
    { label: 'AI 问答', value: o.qaCount ?? 0, hint: '读者提问次数' },
    { label: '当前趋势区间', value: rangeViews.value, hint: `近 ${range.value} 天阅读` }
  ]
})

const rangeViews = computed(() => trend.value.reduce((sum, item) => sum + (item.views || 0), 0))
const hasTrend = computed(() => trend.value.some((item) => item.views > 0))

const trendOption = computed(() => ({
  tooltip: { trigger: 'axis' },
  grid: { left: 8, right: 16, top: 24, bottom: 8, containLabel: true },
  xAxis: {
    type: 'category',
    boundaryGap: false,
    data: trend.value.map((item) => item.date.slice(5)),
    axisLine: { lineStyle: { color: gridColor.value } },
    axisTick: { show: false },
    axisLabel: { color: textColor.value, fontSize: 11 }
  },
  yAxis: {
    type: 'value',
    minInterval: 1,
    splitLine: { lineStyle: { color: gridColor.value } },
    axisLabel: { color: textColor.value, fontSize: 11 }
  },
  series: [
    {
      type: 'line',
      smooth: true,
      showSymbol: false,
      data: trend.value.map((item) => item.views),
      lineStyle: { width: 2, color: accent },
      itemStyle: { color: accent },
      areaStyle: {
        color: {
          type: 'linear',
          x: 0,
          y: 0,
          x2: 0,
          y2: 1,
          colorStops: [
            { offset: 0, color: 'rgba(42, 120, 214, 0.28)' },
            { offset: 1, color: 'rgba(42, 120, 214, 0.02)' }
          ]
        }
      }
    }
  ]
}))

const maxViews = computed(() => Math.max(1, ...topArticles.value.map((item) => item.views || 0)))
function barWidth(views) {
  return `${Math.max(2, Math.round(((views || 0) / maxViews.value) * 100))}%`
}

async function loadTrend() {
  const res = await blogApi.statsViewsTrend(range.value)
  if (res.code === 0) trend.value = res.data || []
}

async function loadAll() {
  loading.value = true
  try {
    const [overviewRes, , topRes] = await Promise.all([
      blogApi.statsOverview(),
      loadTrend(),
      blogApi.statsArticles(10)
    ])
    if (overviewRes.code === 0) overview.value = overviewRes.data || {}
    if (topRes.code === 0) topArticles.value = topRes.data || []
  } finally {
    loading.value = false
  }
}

onMounted(loadAll)
</script>

<style scoped>
.stats-page {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.stats-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
}

.stats-title {
  margin: 0;
  font-size: 22px;
  font-weight: 650;
  color: var(--el-text-color-primary);
}

.stats-sub {
  margin: 6px 0 0;
  font-size: 13px;
  color: var(--el-text-color-secondary);
}

.stat-cards {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
  gap: 12px;
}

.stat-card {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 16px 18px;
  border-radius: 12px;
  background: var(--el-bg-color);
  border: 1px solid var(--el-border-color-lighter);
}

.stat-label {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.stat-value {
  font-size: 26px;
  line-height: 1.1;
  font-variant-numeric: tabular-nums;
  color: var(--el-text-color-primary);
}

.stat-hint {
  font-size: 12px;
  color: var(--el-text-color-placeholder);
}

.panel {
  border-radius: 12px;
}

.panel-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.panel-title {
  font-size: 15px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.chart {
  width: 100%;
  height: 280px;
}

.rank-list {
  display: flex;
  flex-direction: column;
}

.rank-item {
  display: grid;
  grid-template-columns: 34px minmax(0, 1.4fr) minmax(120px, 2fr) 90px;
  align-items: center;
  gap: 12px;
  padding: 10px 4px;
  border-bottom: 1px solid var(--el-border-color-extra-light);
  text-decoration: none;
  color: inherit;
}

.rank-item:last-child {
  border-bottom: none;
}

.rank-item:hover .rank-title {
  color: var(--el-color-primary);
}

.rank-no {
  font-size: 12px;
  font-variant-numeric: tabular-nums;
  color: var(--el-text-color-placeholder);
}

.rank-title {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 14px;
  color: var(--el-text-color-primary);
  transition: color 0.2s ease;
}

.rank-track {
  height: 6px;
  border-radius: 999px;
  background: var(--el-fill-color-light);
  overflow: hidden;
}

.rank-bar {
  display: block;
  height: 100%;
  border-radius: 999px;
  background: linear-gradient(90deg, #2a78d6, #5ba0ea);
}

.rank-views {
  text-align: right;
  font-size: 12px;
  font-variant-numeric: tabular-nums;
  color: var(--el-text-color-secondary);
}

@media (max-width: 720px) {
  .rank-item {
    grid-template-columns: 28px minmax(0, 1fr) 72px;
  }

  .rank-track {
    display: none;
  }
}
</style>
