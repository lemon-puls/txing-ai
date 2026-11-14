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
      <!-- 概览卡 -->
      <div class="pd-cards">
        <div v-for="card in cards" :key="card.label" class="pd-card">
          <span class="pd-card-label">{{ card.label }}</span>
          <strong class="pd-card-value">{{ card.value }}</strong>
          <span class="pd-card-hint">{{ card.hint }}</span>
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
        <el-progress :percentage="coveragePercent" :stroke-width="10" :show-text="false" class="pd-progress" />
        <div v-if="data.unsyncedArticles?.length" class="pd-unsynced">
          <div class="pd-unsynced-head">未同步文章（{{ unsyncedTotal }} 篇）</div>
          <div class="pd-unsynced-list">
            <router-link
              v-for="item in data.unsyncedArticles.slice(0, 6)"
              :key="item.articleId"
              :to="`/admin/blog/editor/${item.articleId}`"
              class="pd-unsynced-item"
            >
              {{ item.title }}
            </router-link>
          </div>
          <router-link to="/admin/blog" class="pd-unsynced-more">去文章列表筛选并批量推送 →</router-link>
        </div>
        <p v-else class="pd-all-synced">已发布文章都已同步到平台 🎉</p>
      </el-card>

      <!-- 趋势 -->
      <el-card shadow="never" class="pd-panel">
        <template #header>
          <div class="pd-panel-head">
            <span class="pd-panel-title">每日新增</span>
            <span class="pd-panel-hint">平台累计值经每日快照换算（首次启用当天为基线）</span>
          </div>
        </template>
        <v-chart v-if="trendOption" class="pd-chart" :option="trendOption" autoresize />
        <el-empty v-else description="还没有快照数据，明天起会生成趋势" :image-size="72" />
      </el-card>

      <div class="pd-columns">
        <!-- 阅读 Top10 -->
        <el-card shadow="never" class="pd-panel">
          <template #header><span class="pd-panel-title">阅读 Top 10</span></template>
          <div class="pd-top-list">
            <div v-for="(item, index) in data.topArticles" :key="item.id" class="pd-top-item">
              <span class="pd-top-index" :class="{ 'is-top3': index < 3 }">{{ index + 1 }}</span>
              <a :href="item.url" target="_blank" rel="noopener" class="pd-top-title">{{ item.title }}</a>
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
import { LineChart, BarChart } from 'echarts/charts'
import { GridComponent, TooltipComponent, LegendComponent } from 'echarts/components'
import VChart from 'vue-echarts'
import { use } from 'echarts/core'
import { ElMessage } from 'element-plus'
import blogApi from '@/api/blog'

use([CanvasRenderer, LineChart, BarChart, GridComponent, TooltipComponent, LegendComponent])

defineOptions({ name: 'PlatformDashboardPanel' })

const props = defineProps({
  platforms: { type: Array, default: () => [] }
})

const PLATFORM_LABELS = { juejin: '稀土掘金' }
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

const trendOption = computed(() => {
  const points = data.value?.trend || []
  if (points.length < 1) return null
  const dates = points.map((p) => p.date.slice(5))
  return {
    grid: { left: 8, right: 12, top: 36, bottom: 4, containLabel: true },
    tooltip: { trigger: 'axis' },
    legend: { right: 0, top: 0, itemWidth: 10, itemHeight: 10, textStyle: { fontSize: 11 } },
    xAxis: { type: 'category', data: dates, axisTick: { show: false }, axisLine: { lineStyle: { color: '#e5e7eb' } } },
    yAxis: [{ type: 'value', splitLine: { lineStyle: { color: '#f1f5f9' } } }],
    series: [
      {
        name: '新增阅读',
        type: 'bar',
        data: points.map((p) => Math.max(0, p.newViews || 0)),
        barMaxWidth: 18,
        itemStyle: { color: '#3b82f6', borderRadius: [4, 4, 0, 0] }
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

.pd-cards {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: 12px;
  margin-bottom: 16px;
}

.pd-card {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 14px 16px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 14px;
  background: var(--el-bg-color);
}

.pd-card-label {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.pd-card-value {
  font-size: 24px;
  font-weight: 700;
  line-height: 1.2;
  color: var(--el-text-color-primary);
}

.pd-card-hint {
  font-size: 11px;
  color: var(--el-text-color-placeholder);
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

.pd-progress {
  margin: 4px 0 12px;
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

.pd-chart {
  height: 240px;
}

.pd-columns {
  display: grid;
  grid-template-columns: minmax(0, 1.2fr) minmax(0, 1fr);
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
  .pd-cards {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
  .pd-columns {
    grid-template-columns: minmax(0, 1fr);
  }
}

@media (max-width: 640px) {
  .pd-cards {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>
