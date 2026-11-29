<template>
  <div class="pd">
    <!-- 平台选择与刷新 -->
    <div class="pd-toolbar">
      <el-radio-group v-model="platform" size="small" @change="load()">
        <el-radio-button v-for="p in connectedPlatforms" :key="p.platform" :value="p.platform">
          {{ label(p.platform) }}
        </el-radio-button>
      </el-radio-group>
      <div class="pd-toolbar-right">
        <el-radio-group v-model="days" size="small" @change="load()">
          <el-radio-button :value="7">7 天</el-radio-button>
          <el-radio-button :value="30">30 天</el-radio-button>
          <el-radio-button :value="90">90 天</el-radio-button>
        </el-radio-group>
        <el-button round size="small" :loading="loading" @click="load(true)">刷新平台数据</el-button>
      </div>
    </div>

    <el-empty v-if="!connectedPlatforms.length" description="还没有连接任何平台，请先在「连接与导入」中配置" />

    <template v-else-if="data">
      <!-- 概览统计带：一条面板内分栏，避免五张同款白盒 -->
      <div class="pd-summary">
        <div v-for="(card, index) in cards" :key="card.label" class="pd-summary-item" :class="{ 'is-primary': index === 0 }">
          <span class="pd-summary-label">{{ card.label }}</span>
          <strong class="pd-summary-value">{{ card.value }}</strong>
          <span class="pd-summary-hint">{{ card.hint }}</span>
        </div>
      </div>

      <!-- 同步覆盖率 -->
      <el-card shadow="never" class="pd-panel">
        <template #header>
          <div class="pd-panel-head">
            <span class="pd-panel-title">同步覆盖率</span>
            <span class="pd-cover-text">
              本站已发布 {{ data.publishedCount }} 篇 · 已同步 {{ data.syncedCount }} 篇
              <b>{{ coveragePercent }}%</b>
            </span>
          </div>
        </template>
        <div class="pd-cover-body">
          <div class="pd-donut">
            <v-chart class="pd-donut-chart" :option="donutOption" autoresize />
            <div class="pd-donut-center">
              <strong>{{ coveragePercent }}%</strong>
              <span>覆盖率</span>
            </div>
          </div>
          <div class="pd-cover-detail">
            <div v-if="data.unsyncedArticles?.length" class="pd-unsynced">
              <div class="pd-unsynced-head">未同步文章（{{ unsyncedTotal }} 篇）</div>
              <div class="pd-unsynced-list">
                <router-link
                  v-for="item in data.unsyncedArticles.slice(0, 6)"
                  :key="item.articleId"
                  :to="`/admin/blog/editor/${item.articleId}`"
                  class="pd-unsynced-item"
                  :title="item.title"
                >
                  {{ item.title }}
                </router-link>
              </div>
              <router-link to="/admin/blog" class="pd-unsynced-more">去文章列表筛选并批量推送 →</router-link>
            </div>
            <p v-else class="pd-all-synced">已发布文章都已同步到平台 🎉</p>
          </div>
        </div>
      </el-card>

      <!-- 趋势 -->
      <el-card shadow="never" class="pd-panel">
        <template #header>
          <div class="pd-panel-head">
            <span class="pd-panel-title">每日新增</span>
            <span class="pd-panel-hint">平台累计值经每日快照换算（首次启用当天为基线）</span>
          </div>
        </template>
        <v-chart v-if="hasTrend" class="pd-chart" :option="trendOption" autoresize />
        <div v-else class="pd-baseline">
          <span class="pd-baseline-icon" aria-hidden="true">📈</span>
          <div>
            <p class="pd-baseline-title">今日已记录基线</p>
            <p class="pd-baseline-text">
              平台只提供累计值，趋势按每日快照换算。今天累计
              <b>{{ data.totalViews }}</b> 阅读，明天起这里会显示每日新增。
            </p>
          </div>
        </div>
      </el-card>

      <div class="pd-columns">
        <!-- 阅读 Top10 -->
        <el-card shadow="never" class="pd-panel">
          <template #header><span class="pd-panel-title">阅读 Top 10</span></template>
          <div class="pd-top-list">
            <div v-for="(item, index) in data.topArticles" :key="item.id" class="pd-top-item">
              <span class="pd-top-index" :class="{ 'is-top3': index < 3 }">{{ index + 1 }}</span>
              <a :href="item.url" target="_blank" rel="noopener" class="pd-top-title" :title="item.title">{{ item.title }}</a>
              <span class="pd-top-meta">
                <span class="pd-metric"><b>{{ item.views }}</b> 阅读</span>
                <span class="pd-metric">👍 {{ item.diggs }}</span>
                <span class="pd-metric">💬 {{ item.comments }}</span>
              </span>
            </div>
          </div>
          <el-empty v-if="!data.topArticles?.length" description="暂无平台文章" :image-size="64" />
        </el-card>

        <!-- 最近同步动态 -->
        <el-card shadow="never" class="pd-panel">
          <template #header><span class="pd-panel-title">最近同步动态</span></template>
          <div class="pd-recent">
            <div v-for="item in data.recent" :key="`${item.articleId}-${item.lastSyncedAt}`" class="pd-recent-item">
              <span class="pd-recent-dot" :class="`is-${item.status}`" aria-hidden="true"></span>
              <div class="pd-recent-main">
                <router-link :to="`/admin/blog/editor/${item.articleId}`" class="pd-recent-title">
                  {{ item.title || `文章 #${item.articleId}` }}
                </router-link>
                <span v-if="item.errorMsg" class="pd-recent-error">{{ item.errorMsg }}</span>
              </div>
              <span class="pd-recent-meta">
                {{ statusText(item.status) }}
                <template v-if="item.lastSyncedAt"> · {{ formatTime(item.lastSyncedAt) }}</template>
              </span>
            </div>
          </div>
          <el-empty v-if="!data.recent?.length" description="还没有同步记录" :image-size="64" />
        </el-card>
      </div>
    </template>

    <div v-else-if="loading" class="pd-loading"><el-skeleton :rows="6" animated /></div>
  </div>
</template>

<script setup>
// 平台数据看板：概览卡 + 覆盖率 + 每日新增趋势 + Top10 + 最近动态。
// 数据来自 /sync/platforms/{platform}/dashboard（服务端 6h 缓存，可手动刷新）。
import { computed, onMounted, ref, watch } from 'vue'
import { CanvasRenderer } from 'echarts/renderers'
import { LineChart, BarChart, PieChart } from 'echarts/charts'
import { GridComponent, TooltipComponent, LegendComponent } from 'echarts/components'
import VChart from 'vue-echarts'
import { use } from 'echarts/core'
import { ElMessage } from 'element-plus'
import blogApi from '@/api/blog'
import { useThemeStore } from '@/stores/theme'

use([CanvasRenderer, LineChart, BarChart, PieChart, GridComponent, TooltipComponent, LegendComponent])

defineOptions({ name: 'PlatformDashboardPanel' })

const props = defineProps({
  platforms: { type: Array, default: () => [] }
})

const themeStore = useThemeStore()
// 图表配色随亮暗切换（ECharts 不认 CSS 变量）
const chartText = computed(() => (themeStore.isDark ? '#a3a6ad' : '#6b7280'))
const chartGrid = computed(() => (themeStore.isDark ? '#2b2b2b' : '#f1f5f9'))
const chartRest = computed(() => (themeStore.isDark ? '#3a3a3a' : '#e5e7eb'))

const PLATFORM_LABELS = { juejin: '稀土掘金', csdn: 'CSDN' }
const label = (p) => PLATFORM_LABELS[p] || p

const connectedPlatforms = computed(() => props.platforms.filter((p) => p.credentialSaved))
const platform = ref('')
const days = ref(30)
const loading = ref(false)
const data = ref(null)

const coveragePercent = computed(() => {
  const total = Number(data.value?.publishedCount || 0)
  if (!total) return 0
  return Math.min(100, Math.round((Number(data.value.syncedCount || 0) / total) * 100))
})

const unsyncedTotal = computed(() => {
  const p = Number(data.value?.publishedCount || 0)
  const s = Number(data.value?.syncedCount || 0)
  return Math.max(0, p - s)
})

const cards = computed(() => {
  const d = data.value || {}
  return [
    { label: '平台文章', value: numberText(d.articleCount), hint: '账号下已发布' },
    { label: '总阅读', value: numberText(d.totalViews), hint: '累计' },
    { label: '总点赞', value: numberText(d.totalDiggs), hint: '累计' },
    { label: '总评论', value: numberText(d.totalComments), hint: '累计' },
    { label: '总收藏', value: numberText(d.totalCollects), hint: '累计' }
  ]
})

function numberText(n) {
  const v = Number(n || 0)
  if (v >= 10000) return (v / 10000).toFixed(1) + 'w'
  return String(v)
}

function formatTime(value) {
  if (!value) return ''
  const d = new Date(value)
  const pad = (n) => String(n).padStart(2, '0')
  return `${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}

const STATUS_TEXT = { draft: '已推草稿', published: '已发布', failed: '失败' }
const statusText = (s) => STATUS_TEXT[s] || s || '—'

// 只有一个点（今天基线）时画不出趋势，改为基线说明，避免整块空图
const hasTrend = computed(() => (data.value?.trend || []).length >= 2)

const donutOption = computed(() => {
  const done = Math.max(0, Number(data.value?.syncedCount || 0))
  const rest = Math.max(0, Number(data.value?.publishedCount || 0) - done)
  return {
    tooltip: { trigger: 'item' },
    series: [
      {
        type: 'pie',
        radius: ['72%', '92%'],
        avoidLabelOverlap: false,
        label: { show: false },
        data: [
          { value: done, name: '已同步', itemStyle: { color: '#3b82f6' } },
          { value: rest, name: '未同步', itemStyle: { color: chartRest.value } }
        ]
      }
    ]
  }
})

const trendOption = computed(() => {
  const points = data.value?.trend || []
  if (points.length < 1) return null
  const dates = points.map((p) => p.date.slice(5))
  return {
    grid: { left: 8, right: 12, top: 36, bottom: 4, containLabel: true },
    tooltip: { trigger: 'axis' },
    legend: { right: 0, top: 0, itemWidth: 10, itemHeight: 10, textStyle: { fontSize: 11, color: chartText.value } },
    xAxis: {
      type: 'category',
      data: dates,
      axisTick: { show: false },
      axisLabel: { color: chartText.value },
      axisLine: { lineStyle: { color: chartGrid.value } }
    },
    yAxis: [{ type: 'value', axisLabel: { color: chartText.value }, splitLine: { lineStyle: { color: chartGrid.value } } }],
    series: [
      {
        name: '新增阅读',
        type: 'bar',
        data: points.map((p) => Math.max(0, p.newViews || 0)),
        barMaxWidth: 18,
        itemStyle: {
          borderRadius: [4, 4, 0, 0],
          color: {
            type: 'linear', x: 0, y: 0, x2: 0, y2: 1,
            colorStops: [
              { offset: 0, color: '#4f8cff' },
              { offset: 1, color: '#bfd4ff' }
            ]
          }
        }
      },
      {
        name: '新增点赞',
        type: 'line',
        smooth: true,
        data: points.map((p) => Math.max(0, p.newDiggs || 0)),
        symbolSize: 5,
        itemStyle: { color: '#f59e0b' }
      }
    ]
  }
})

async function load(force = false) {
  if (!platform.value) return
  loading.value = true
  try {
    const res = await blogApi.syncPlatformDashboard(platform.value, { days: days.value, refresh: force ? 1 : undefined })
    if (res.code === 0) {
      data.value = res.data
    } else {
      ElMessage.error(res.msg || '加载平台数据失败')
    }
  } catch {
    ElMessage.error('加载平台数据失败')
  } finally {
    loading.value = false
  }
}

// 平台列表异步到达后默认选第一个已连接平台
watch(
  connectedPlatforms,
  (list) => {
    if (!platform.value && list.length) {
      platform.value = list[0].platform
      load()
    }
  },
  { immediate: true }
)

onMounted(() => {
  if (!platform.value && connectedPlatforms.value.length) {
    platform.value = connectedPlatforms.value[0].platform
    load()
  }
})
</script>

<style scoped>
.pd-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
  margin-bottom: 16px;
}

.pd-toolbar-right {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}

/* 概览统计带：单面板内分栏 */
.pd-summary {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(170px, 1fr));
  margin-bottom: 16px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 16px;
  background: linear-gradient(180deg, color-mix(in srgb, var(--el-color-primary) 4%, var(--el-bg-color)), var(--el-bg-color));
  overflow: hidden;
}

.pd-summary-item {
  display: flex;
  flex-direction: column;
  gap: 3px;
  padding: 16px 20px;
  border-right: 1px solid var(--el-border-color-lighter);
}

.pd-summary-item:last-child {
  border-right: none;
}

.pd-summary-item.is-primary .pd-summary-value {
  color: var(--el-color-primary);
}

.pd-summary-label {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.pd-summary-value {
  font-size: 26px;
  font-weight: 700;
  line-height: 1.15;
  letter-spacing: -0.02em;
  color: var(--el-text-color-primary);
}

.pd-summary-hint {
  font-size: 11px;
  color: var(--el-text-color-placeholder);
}

/* 覆盖率：环形图 + 未同步列表 */
.pd-cover-body {
  display: flex;
  align-items: center;
  gap: 28px;
  flex-wrap: wrap;
}

.pd-donut {
  position: relative;
  width: 148px;
  height: 148px;
  flex: none;
}

.pd-donut-chart {
  width: 100%;
  height: 100%;
}

.pd-donut-center {
  position: absolute;
  inset: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  pointer-events: none;
}

.pd-donut-center strong {
  font-size: 24px;
  font-weight: 700;
  color: var(--el-text-color-primary);
}

.pd-donut-center span {
  font-size: 11px;
  color: var(--el-text-color-placeholder);
}

.pd-cover-detail {
  flex: 1;
  min-width: 260px;
}

.pd-panel {
  border-radius: 14px;
  margin-bottom: 16px;
}

.pd-panel-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.pd-panel-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.pd-panel-hint {
  font-size: 11.5px;
  color: var(--el-text-color-placeholder);
}

.pd-cover-text {
  font-size: 12.5px;
  color: var(--el-text-color-secondary);
}

.pd-cover-text b {
  margin-left: 4px;
  color: var(--el-color-primary);
}

.pd-unsynced-head {
  font-size: 12px;
  color: var(--el-text-color-secondary);
  margin-bottom: 8px;
}

.pd-unsynced-list {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.pd-unsynced-item {
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  padding: 5px 10px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 999px;
  font-size: 12px;
  color: var(--el-text-color-regular);
  text-decoration: none;
}

.pd-unsynced-item:hover {
  border-color: var(--el-color-primary);
  color: var(--el-color-primary);
}

.pd-unsynced-more {
  display: inline-block;
  margin-top: 10px;
  font-size: 12px;
  color: var(--el-color-primary);
  text-decoration: none;
}

.pd-all-synced {
  margin: 4px 0 0;
  font-size: 12.5px;
  color: var(--el-text-color-secondary);
}


.pd-baseline {
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 22px 18px;
  border: 1px dashed var(--el-border-color-lighter);
  border-radius: 12px;
}

.pd-baseline-icon {
  font-size: 26px;
  line-height: 1;
}

.pd-baseline-title {
  margin: 0 0 4px;
  font-size: 13px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.pd-baseline-text {
  margin: 0;
  font-size: 12px;
  line-height: 1.6;
  color: var(--el-text-color-secondary);
}

.pd-baseline-text b {
  color: var(--el-text-color-primary);
}

.pd-chart {
  height: 240px;
}

.pd-columns {
  display: grid;
  grid-template-columns: minmax(0, 1.15fr) minmax(0, 1fr);
  gap: 16px;
}

.pd-top-list {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.pd-top-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 7px 4px;
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.pd-top-item:last-child {
  border-bottom: none;
}

.pd-top-index {
  width: 20px;
  flex: none;
  font-family: 'JetBrains Mono', Consolas, monospace;
  font-size: 12px;
  color: var(--el-text-color-placeholder);
  text-align: center;
}

.pd-top-index.is-top3 {
  color: var(--el-color-primary);
  font-weight: 700;
}

.pd-top-title {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 13px;
  color: var(--el-text-color-primary);
  text-decoration: none;
}

.pd-top-title:hover {
  color: var(--el-color-primary);
}

.pd-top-meta {
  flex: none;
  display: flex;
  gap: 10px;
  font-size: 11.5px;
  color: var(--el-text-color-secondary);
}

.pd-metric b {
  color: var(--el-text-color-primary);
}

.pd-recent {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.pd-recent-item {
  display: flex;
  align-items: flex-start;
  gap: 8px;
}

.pd-recent-dot {
  width: 8px;
  height: 8px;
  margin-top: 5px;
  border-radius: 50%;
  background: var(--el-color-info);
  flex: none;
}

.pd-recent-dot.is-draft {
  background: var(--el-color-primary);
}

.pd-recent-dot.is-published {
  background: var(--el-color-success);
}

.pd-recent-dot.is-failed {
  background: var(--el-color-danger);
}

.pd-recent-main {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.pd-recent-title {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 12.5px;
  color: var(--el-text-color-primary);
  text-decoration: none;
}

.pd-recent-title:hover {
  color: var(--el-color-primary);
}

.pd-recent-error {
  font-size: 11.5px;
  color: var(--el-color-danger);
}

.pd-recent-meta {
  flex: none;
  font-size: 11px;
  color: var(--el-text-color-placeholder);
  white-space: nowrap;
}

.pd-loading {
  padding: 8px 4px;
}

@media (max-width: 1100px) {
  .pd-summary {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
  .pd-summary-item:nth-child(3n) {
    border-right: none;
  }
  .pd-summary-item:nth-child(n + 4) {
    border-top: 1px solid var(--el-border-color-lighter);
  }
  .pd-columns {
    grid-template-columns: minmax(0, 1fr);
  }
}

@media (max-width: 640px) {
  .pd-summary {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
  .pd-summary-item {
    padding: 12px 14px;
  }
  .pd-summary-item:nth-child(2n) {
    border-right: none;
  }
  .pd-summary-item:nth-child(n + 3) {
    border-top: 1px solid var(--el-border-color-lighter);
  }
  .pd-summary-item:nth-child(3) {
    border-top: none;
  }
  .pd-donut {
    width: 120px;
    height: 120px;
  }
}
</style>
