<template>
  <div class="hotspot-admin">
    <header class="page-head">
      <div>
        <h1 class="page-title">热点管理</h1>
        <p class="page-desc">每天定时用 AI 联网搜索技术热点，自动生成「技术热点日报」文章与前台热点页数据。</p>
      </div>
      <div class="head-actions">
        <el-button round :loading="refreshing" @click="refreshAll">刷新</el-button>
        <el-button type="primary" round :loading="runPolling" @click="runNow">立即生成今日</el-button>
      </div>
    </header>

    <!-- 今日状态条：todayStatus / lastStatus / running -->
    <div v-if="statusLoaded" class="status-strip">
      <span class="status-item">
        <span class="status-label">今日</span>
        <el-tag :type="statusTagType(status.todayStatus)" size="small" effect="light">
          {{ statusLabel(status.todayStatus) }}
        </el-tag>
      </span>
      <span class="status-item">
        <span class="status-label">上次</span>
        <el-tag :type="statusTagType(status.lastStatus)" size="small" effect="light">
          {{ statusLabel(status.lastStatus) }}
        </el-tag>
      </span>
      <span v-if="status.running" class="status-running">
        <el-icon class="is-loading"><Loading /></el-icon>
        任务运行中，页面每 5 秒自动刷新…
      </span>
    </div>

    <!-- a. 设置表单 -->
    <el-card v-loading="settingsLoading" shadow="never" class="panel">
      <template #header>
        <div class="panel-head">
          <div>
            <span class="panel-title">采集与发布设置</span>
            <p class="panel-sub">凭据加密保存在服务器，不会回传明文；API Key 留空表示保持不变。</p>
          </div>
          <el-switch
            v-model="form.enabled"
            active-text="启用"
            inline-prompt
          />
        </div>
      </template>

      <el-form label-position="top" class="settings-form">
        <div class="form-grid">
          <el-form-item label="每日执行时间">
            <el-time-picker
              v-model="form.scheduleTime"
              value-format="HH:mm"
              format="HH:mm"
              placeholder="08:00"
              class="w-full"
            />
          </el-form-item>
          <el-form-item label="时区">
            <el-input v-model="form.timezone" placeholder="Asia/Shanghai" />
          </el-form-item>
          <el-form-item label="每日条数上限">
            <el-input-number v-model="form.maxItems" :min="1" :max="50" class="w-full" />
          </el-form-item>
          <el-form-item label="最低热度（低于丢弃）">
            <el-input-number v-model="form.minHeat" :min="0" :max="100" class="w-full" />
          </el-form-item>
          <el-form-item label="条目保留天数（过后归档）">
            <el-input-number v-model="form.retainDays" :min="1" :max="365" class="w-full" />
          </el-form-item>
        </div>

        <div class="form-grid">
          <el-form-item label="Search 调用上限">
            <el-input-number v-model="form.maxSearchCalls" :min="1" :max="100" class="w-full" />
          </el-form-item>
          <el-form-item label="Fetch 调用上限">
            <el-input-number v-model="form.maxFetchCalls" :min="1" :max="200" class="w-full" />
          </el-form-item>
          <el-form-item label="模型 Token 上限">
            <el-input-number v-model="form.maxModelTokens" :min="1000" :max="2000000" :step="10000" class="w-full" />
          </el-form-item>
        </div>

        <div class="form-grid">
          <el-form-item label="搜索供应商">
            <el-select v-model="form.provider" class="w-full">
              <el-option label="DeepSeek 联网搜索" value="deepseek" />
              <el-option label="内置模拟数据（不联网、不计费）" value="mock" />
            </el-select>
          </el-form-item>
          <el-form-item label="Base URL">
            <el-input v-model="form.providerBaseUrl" placeholder="https://api.deepseek.com" />
          </el-form-item>
          <el-form-item label="API Key">
            <div class="key-row">
              <el-input
                v-model="form.providerKey"
                type="password"
                show-password
                autocomplete="new-password"
                placeholder="已配置则留空保持不变"
              />
              <el-tag v-if="providerKeySet" type="success" size="small" effect="plain">已配置</el-tag>
            </div>
          </el-form-item>
          <el-form-item label="写作模型">
            <el-input v-model="form.writerModel" placeholder="留空使用默认 QA 模型" />
          </el-form-item>
        </div>

        <!-- 领域编辑器：名称 + 启用 + 查询模板（每行一条，支持 {date} / site: / lang: / after:） -->
        <el-form-item>
          <template #label>
            <span class="domains-label">
              领域与查询模板
              <span class="domains-hint">查询模板每行一条，支持 {date}、site:、-site:、lang:、after: 语法</span>
            </span>
          </template>
          <div class="domains-editor">
            <div v-for="(d, index) in form.domains" :key="d.__uid" class="domain-row">
              <el-input
                v-model="d.name"
                placeholder="领域名称，如：AI 工程"
                class="domain-name"
              />
              <el-switch v-model="d.enabled" active-text="启用" inline-prompt />
              <el-input
                v-model="d.queriesText"
                type="textarea"
                :rows="2"
                placeholder="每行一条查询模板"
                class="domain-queries"
              />
              <el-button text type="danger" @click="removeDomain(index)">删除</el-button>
            </div>
            <el-button round @click="addDomain">添加领域</el-button>
          </div>
        </el-form-item>

        <el-form-item label="全局排除站点（每行一个域名，拼接为 -site: 追加到每条查询）">
          <el-input
            v-model="form.excludeSitesText"
            type="textarea"
            :rows="3"
            placeholder="example.com&#10;another-site.cn"
          />
        </el-form-item>

        <div class="form-foot">
          <el-button type="primary" round :loading="saving" @click="saveSettings">保存设置</el-button>
        </div>
      </el-form>
    </el-card>

    <!-- b. 运行记录 -->
    <el-card shadow="never" class="panel">
      <template #header>
        <div class="panel-head">
          <span class="panel-title">运行记录</span>
          <el-button round size="small" :loading="runsLoading" @click="loadRuns()">刷新记录</el-button>
        </div>
      </template>
      <el-table v-loading="runsLoading" :data="runs" size="default" class="rounded-table">
        <el-table-column prop="runDate" label="日期" width="100" />
        <el-table-column label="状态" width="104">
          <template #default="{ row }">
            <el-tag :type="statusTagType(row.status)" size="small" effect="light">
              <span class="status-tag-inner">
                <el-icon v-if="row.status === 'running'" class="is-loading"><Loading /></el-icon>
                {{ statusLabel(row.status) }}
              </span>
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="触发" width="82">
          <template #default="{ row }">{{ triggerLabel(row.trigger) }}</template>
        </el-table-column>
        <el-table-column label="条数" width="64" align="right">
          <template #default="{ row }">{{ row.itemCount ?? '—' }}</template>
        </el-table-column>
        <el-table-column label="Search / Fetch" width="112" align="center">
          <template #default="{ row }">{{ row.searchCalls ?? '—' }} / {{ row.fetchCalls ?? '—' }}</template>
        </el-table-column>
        <el-table-column label="Token" width="90" align="right">
          <template #default="{ row }">{{ formatNumber(row.modelTokens) }}</template>
        </el-table-column>
        <el-table-column label="估算成本" width="92" align="right">
          <template #default="{ row }">
            <span :title="costTitle(row.estCostYuan)">{{ formatCost(row.estCostYuan) }}</span>
          </template>
        </el-table-column>
        <el-table-column label="耗时" width="92" align="right">
          <template #default="{ row }">{{ formatDuration(row.durationMs) }}</template>
        </el-table-column>
        <el-table-column prop="error" label="错误" min-width="140" show-overflow-tooltip>
          <template #default="{ row }">{{ row.error || '—' }}</template>
        </el-table-column>
        <el-table-column label="文章" width="92">
          <template #default="{ row }">
            <router-link v-if="row.articleId" :to="`/admin/blog/editor/${row.articleId}`" class="table-link">
              打开日报
            </router-link>
            <span v-else>—</span>
          </template>
        </el-table-column>
        <template #empty>
          <el-empty description="还没有运行记录（保存设置并启用后，每天定时生成）" :image-size="80" />
        </template>
      </el-table>
      <div v-if="runsTotal > runsPageSize" class="pagination-wrap">
        <el-pagination
          v-model:current-page="runsPage"
          layout="total, prev, pager, next"
          :total="runsTotal"
          :page-size="runsPageSize"
          @current-change="loadRuns()"
        />
      </div>
    </el-card>

    <!-- c. 条目表 -->
    <el-card shadow="never" class="panel">
      <template #header>
        <div class="panel-head">
          <span class="panel-title">热点条目（含已归档）</span>
          <div class="item-filters">
            <el-select v-model="itemFilters.domain" placeholder="全部领域" clearable class="filter-select" @change="onItemsFilterChange">
              <el-option v-for="d in form.domains" :key="d.key || d.name" :label="d.name" :value="d.key" />
            </el-select>
            <el-select v-model="itemFilters.kind" placeholder="全部类型" clearable class="filter-select" @change="onItemsFilterChange">
              <el-option label="新闻" value="news" />
              <el-option label="项目" value="project" />
            </el-select>
            <el-select v-model="itemFilters.status" placeholder="全部状态" clearable class="filter-select" @change="onItemsFilterChange">
              <el-option label="展示中" value="active" />
              <el-option label="已归档" value="archived" />
            </el-select>
          </div>
        </div>
      </template>
      <el-table v-loading="itemsLoading" :data="hotspotItems" size="default" class="rounded-table">
        <el-table-column label="标题" min-width="220" show-overflow-tooltip>
          <template #default="{ row }">
            {{ row.cnName && row.kind === 'project' ? `${row.cnName} · ${row.title}` : row.title }}
          </template>
        </el-table-column>
        <el-table-column label="领域" width="100">
          <template #default="{ row }">{{ domainName(row.domain) }}</template>
        </el-table-column>
        <el-table-column label="类型" width="72">
          <template #default="{ row }">{{ kindLabel(row.kind) }}</template>
        </el-table-column>
        <el-table-column label="分类" width="150" show-overflow-tooltip>
          <template #default="{ row }">
            {{ (row.tags || []).join('、') || '—' }}
          </template>
        </el-table-column>
        <el-table-column label="仓库" width="170">
          <template #default="{ row }">
            <span v-if="row.kind === 'project'" class="repo-cell">
              <span v-if="row.stars">★ {{ formatStars(row.stars) }}</span>
              <span v-if="row.starsToday">今日 +{{ row.starsToday }}</span>
              <span v-if="row.repoCreatedAt">{{ String(row.repoCreatedAt).slice(0, 7) }}</span>
            </span>
            <span v-else>—</span>
          </template>
        </el-table-column>
        <el-table-column label="热度" width="64" align="right">
          <template #default="{ row }">{{ row.heat ?? '—' }}</template>
        </el-table-column>
        <el-table-column prop="siteName" label="站点" width="140" show-overflow-tooltip />
        <el-table-column label="首次 / 最近出现" width="160">
          <template #default="{ row }">
            <div class="seen-cell">
              <span :title="`首次：${formatDateTime(row.firstSeenAt)}`">{{ formatDate(row.firstSeenAt) }}</span>
              <span :title="`最近：${formatDateTime(row.lastSeenAt)}`">{{ formatDate(row.lastSeenAt) }}</span>
            </div>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="84">
          <template #default="{ row }">
            <el-tag :type="row.status === 'active' ? 'success' : 'info'" size="small" effect="light">
              {{ row.status === 'active' ? '展示中' : '已归档' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="120" fixed="right">
          <template #default="{ row }">
            <span class="row-actions">
              <router-link v-if="row.articleId" :to="`/admin/blog/editor/${row.articleId}`" class="table-link">
                日报
              </router-link>
              <a :href="row.url" target="_blank" rel="noopener nofollow" class="table-link">原文</a>
            </span>
          </template>
        </el-table-column>
        <template #empty>
          <el-empty description="还没有热点条目（生成一次日报后出现）" :image-size="80" />
        </template>
      </el-table>
      <div v-if="itemsTotal > itemsPageSize" class="pagination-wrap">
        <el-pagination
          v-model:current-page="itemsPage"
          layout="total, prev, pager, next"
          :total="itemsTotal"
          :page-size="itemsPageSize"
          @current-change="loadItems()"
        />
      </div>
    </el-card>
  </div>
</template>

<script setup>
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Loading } from '@element-plus/icons-vue'
import blogApi from '@/api/blog'
import { formatDate } from '@/utils/blogFormat'

defineOptions({ name: 'AdminBlogHotspot' })

// --- 设置表单 ---
const settingsLoading = ref(false)
const saving = ref(false)
const providerKeySet = ref(false)
const form = reactive({
  enabled: true,
  scheduleTime: '08:00',
  timezone: 'Asia/Shanghai',
  maxItems: 15,
  minHeat: 60,
  retainDays: 90,
  maxSearchCalls: 20,
  maxFetchCalls: 30,
  maxModelTokens: 120000,
  provider: 'deepseek',
  providerBaseUrl: 'https://api.deepseek.com',
  providerKey: '',
  writerModel: '',
  domains: [],
  excludeSitesText: ''
})

// 表格行复用 key（新增行无后端 key）
let domainUid = 0
function makeDomainRow(seed = {}) {
  domainUid += 1
  return {
    __uid: `dom-${domainUid}`,
    key: seed.key || '',
    name: seed.name || '',
    enabled: seed.enabled !== false,
    queriesText: (seed.queries || []).join('\n')
  }
}

const status = reactive({ todayStatus: '', lastStatus: '', running: false })
const statusLoaded = ref(false)

const refreshing = ref(false)

// --- 运行记录 ---
const runs = ref([])
const runsLoading = ref(false)
const runsPage = ref(1)
const runsPageSize = 10
const runsTotal = ref(0)

// --- 条目表 ---
const hotspotItems = ref([])
const itemsLoading = ref(false)
const itemsPage = ref(1)
const itemsPageSize = 10
const itemsTotal = ref(0)
const itemFilters = reactive({ domain: '', kind: '', status: '' })

// 领域 key → 中文名：只信配置/meta，缺失时回退显示 key（不硬编码默认映射）
const domainNameMap = computed(() => {
  const map = {}
  for (const d of form.domains) {
    if (d.key) map[d.key] = d.name || d.key
  }
  return map
})

function domainName(key) {
  if (!key) return '—'
  return domainNameMap.value[key] || key
}

function statusLabel(value) {
  const map = { running: '运行中', success: '成功', partial: '部分成功', failed: '失败' }
  return map[value] || (value ? value : '—')
}

function statusTagType(value) {
  const map = { running: 'primary', success: 'success', partial: 'warning', failed: 'danger' }
  return map[value] || 'info'
}

function triggerLabel(value) {
  const map = { schedule: '计划任务', manual: '手动', retry: '自动重试' }
  return map[value] || (value || '—')
}

function kindLabel(value) {
  const map = { news: '新闻', project: '项目' }
  return map[value] || (value || '—')
}

function formatNumber(value) {
  const n = Number(value)
  if (!Number.isFinite(n)) return '—'
  return n.toLocaleString('zh-CN')
}

function formatCost(value) {
  const n = Number(value)
  if (!Number.isFinite(n)) return '—'
  return `¥${n.toFixed(2)}`
}

function costTitle(value) {
  const n = Number(value)
  return Number.isFinite(n) ? `估算成本：${n} 元` : ''
}

function formatDuration(ms) {
  const n = Number(ms)
  if (!Number.isFinite(n) || n <= 0) return '—'
  if (n < 60000) return `${Math.round(n / 1000)} 秒`
  const minutes = Math.floor(n / 60000)
  const seconds = Math.round((n % 60000) / 1000)
  return seconds ? `${minutes} 分 ${seconds} 秒` : `${minutes} 分`
}

function formatDateTime(value) {
  return formatDate(value, true) || '—'
}

// --- 设置：加载 / 保存 ---
async function loadSettings() {
  settingsLoading.value = true
  try {
    const res = await blogApi.getHotspotSettings()
    if (res.code === 0) {
      const data = res.data || {}
      form.enabled = data.enabled !== false
      form.scheduleTime = data.scheduleTime || '08:00'
      form.timezone = data.timezone || 'Asia/Shanghai'
      form.maxItems = data.maxItems ?? 15
      form.minHeat = data.minHeat ?? 60
      form.retainDays = data.retainDays ?? 90
      form.maxSearchCalls = data.maxSearchCalls ?? 20
      form.maxFetchCalls = data.maxFetchCalls ?? 30
      form.maxModelTokens = data.maxModelTokens ?? 120000
      form.provider = data.provider || 'deepseek'
      form.providerBaseUrl = data.providerBaseUrl || ''
      form.writerModel = data.writerModel || ''
      form.domains = (data.domains || []).map((d) => makeDomainRow(d))
      form.excludeSitesText = (data.excludeSites || []).join('\n')
      providerKeySet.value = Boolean(data.providerKeySet)
      form.providerKey = ''
    } else {
      ElMessage.error(res.msg || '加载热点设置失败')
    }
  } catch (e) {
    console.error('[blog-hotspot] load settings failed', e)
    ElMessage.error('加载热点设置失败')
  } finally {
    settingsLoading.value = false
  }
}

function splitLines(text) {
  return String(text || '')
    .split('\n')
    .map((line) => line.trim())
    .filter(Boolean)
}

function buildSettingsPayload() {
  const domains = []
  for (const row of form.domains) {
    const name = row.name.trim()
    const queries = splitLines(row.queriesText)
    if (!name && !queries.length) continue // 整行空白：跳过
    if (!name) {
      ElMessage.warning('每个领域都需要填写名称')
      return null
    }
    domains.push({
      key: row.key || `dom-${Date.now().toString(36)}-${domains.length}`,
      name,
      enabled: row.enabled,
      queries
    })
  }
  const payload = {
    enabled: form.enabled,
    scheduleTime: form.scheduleTime || '08:00',
    timezone: form.timezone.trim() || 'Asia/Shanghai',
    maxItems: form.maxItems,
    minHeat: form.minHeat,
    retainDays: form.retainDays,
    maxSearchCalls: form.maxSearchCalls,
    maxFetchCalls: form.maxFetchCalls,
    maxModelTokens: form.maxModelTokens,
    provider: form.provider,
    providerBaseUrl: form.providerBaseUrl.trim(),
    writerModel: form.writerModel.trim(),
    domains,
    excludeSites: splitLines(form.excludeSitesText)
  }
  // providerKey 非空才更新密钥（契约：绝不回传，留空保持不变）
  const key = form.providerKey.trim()
  if (key) payload.providerKey = key
  return payload
}

async function saveSettings() {
  const payload = buildSettingsPayload()
  if (!payload) return
  saving.value = true
  try {
    const res = await blogApi.saveHotspotSettings(payload)
    if (res.code === 0) {
      ElMessage.success('热点设置已保存')
      form.providerKey = ''
      loadSettings()
    } else {
      ElMessage.error(res.msg || '保存失败')
    }
  } catch (e) {
    console.error('[blog-hotspot] save settings failed', e)
    ElMessage.error('保存热点设置失败')
  } finally {
    saving.value = false
  }
}

function addDomain() {
  form.domains.push(makeDomainRow())
}

function removeDomain(index) {
  form.domains.splice(index, 1)
}

// --- 运行记录 / 条目 ---
async function loadRuns() {
  runsLoading.value = true
  try {
    const res = await blogApi.listHotspotRuns({ page: runsPage.value, pageSize: runsPageSize })
    if (res.code === 0) {
      const data = res.data || {}
      runs.value = data.records || data.items || []
      runsTotal.value = data.total || 0
    } else {
      ElMessage.error(res.msg || '加载运行记录失败')
    }
  } catch (e) {
    console.error('[blog-hotspot] load runs failed', e)
    ElMessage.error('加载运行记录失败')
  } finally {
    runsLoading.value = false
  }
}

async function loadItems() {
  itemsLoading.value = true
  try {
    const res = await blogApi.listHotspotItems({
      page: itemsPage.value,
      pageSize: itemsPageSize,
      domain: itemFilters.domain || undefined,
      kind: itemFilters.kind || undefined,
      status: itemFilters.status || undefined
    })
    if (res.code === 0) {
      const data = res.data || {}
      hotspotItems.value = data.records || data.items || []
      itemsTotal.value = data.total || 0
    } else {
      ElMessage.error(res.msg || '加载热点条目失败')
    }
  } catch (e) {
    console.error('[blog-hotspot] load items failed', e)
    ElMessage.error('加载热点条目失败')
  } finally {
    itemsLoading.value = false
  }
}

async function loadStatus({ silent = false } = {}) {
  try {
    const res = await blogApi.getHotspotStatus({ silent: true })
    if (res.code === 0) {
      const data = res.data || {}
      status.todayStatus = data.todayStatus || ''
      status.lastStatus = data.lastStatus || ''
      status.running = Boolean(data.running)
      statusLoaded.value = true
      return { ...data }
    }
    if (!silent) ElMessage.error(res.msg || '加载状态失败')
  } catch (e) {
    console.error('[blog-hotspot] load status failed', e)
    if (!silent) ElMessage.error('加载状态失败')
  }
  return null
}

// 筛选变化自动重查回第一页
function onItemsFilterChange() {
  itemsPage.value = 1
  loadItems()
}

async function refreshAll() {
  refreshing.value = true
  try {
    await Promise.all([loadSettings(), loadRuns(), loadItems(), loadStatus()])
  } finally {
    refreshing.value = false
    // 打开页面时任务已在跑：自动接管轮询
    if (status.running && !runPolling.value) startPolling()
  }
}

// --- 立即生成今日（异步 + 轮询）---
const runPolling = ref(false)
let pollTimer = null
const POLL_INTERVAL_MS = 5000
const POLL_MAX_MS = 10 * 60 * 1000

async function runNow() {
  try {
    await ElMessageBox.confirm(
      '将立即用 AI 采集并生成今天的技术热点日报（异步执行）。运行期间会产生搜索与模型调用费用，确认开始？',
      '立即生成今日热点',
      { confirmButtonText: '开始生成', cancelButtonText: '取消', type: 'warning' }
    )
  } catch {
    return // 用户取消
  }
  try {
    const res = await blogApi.runHotspotNow()
    if (res.code !== 0) {
      ElMessage.error(res.msg || '触发失败（可能已有任务在运行）')
      return
    }
    ElMessage.success('已开始生成，页面将自动刷新进度')
    loadRuns()
    startPolling()
  } catch (e) {
    console.error('[blog-hotspot] run now failed', e)
    ElMessage.error('触发生成失败')
  }
}

function startPolling() {
  stopPolling()
  runPolling.value = true
  const startedAt = Date.now()
  const tick = async () => {
    let stillRunning = true
    let latest = null
    try {
      latest = await loadStatus({ silent: true })
      if (latest) stillRunning = Boolean(latest.running)
      await loadRuns()
    } catch {
      // 网络抖动：继续下一轮
    }
    if (!stillRunning) {
      runPolling.value = false
      loadItems()
      const finalStatus = latest?.todayStatus
      if (finalStatus === 'success') ElMessage.success('今日热点已生成')
      else if (finalStatus === 'partial') ElMessage.warning('今日热点部分生成（达到调用上限被截断），可查看运行记录')
      else if (finalStatus === 'failed') ElMessage.error('今日热点生成失败，请查看运行记录中的错误信息')
      return
    }
    if (Date.now() - startedAt >= POLL_MAX_MS) {
      runPolling.value = false
      ElMessage.warning('已等待 10 分钟仍未结束，请稍后手动刷新查看结果')
      return
    }
    pollTimer = setTimeout(tick, POLL_INTERVAL_MS)
  }
  tick()
}

function stopPolling() {
  if (pollTimer) {
    clearTimeout(pollTimer)
    pollTimer = null
  }
  runPolling.value = false
}

onMounted(() => {
  refreshAll()
})

onBeforeUnmount(stopPolling)
</script>

<style scoped>
.hotspot-admin {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.page-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
}

.page-title {
  margin: 0;
  font-size: 22px;
  font-weight: 650;
  color: var(--el-text-color-primary);
}

.page-desc {
  margin: 6px 0 0;
  font-size: 13px;
  color: var(--el-text-color-secondary);
}

.head-actions {
  display: flex;
  align-items: center;
  gap: 4px;
  flex-shrink: 0;
}

/* 今日状态条 */
.status-strip {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 20px;
  padding: 10px 16px;
  border-radius: 12px;
  background: var(--el-bg-color);
  border: 1px solid var(--el-border-color-lighter);
}

.status-item {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}

.status-label {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.status-running {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 12.5px;
  color: var(--el-color-primary);
}

.status-tag-inner {
  display: inline-flex;
  align-items: center;
  gap: 4px;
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

.panel-sub {
  margin: 4px 0 0;
  font-size: 12px;
  color: var(--el-text-color-placeholder);
}

/* 设置表单 */
.w-full {
  width: 100%;
}

.form-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 0 16px;
}

.key-row {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
}

.domains-label {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.domains-hint {
  font-size: 11.5px;
  font-weight: 400;
  color: var(--el-text-color-placeholder);
}

.domains-editor {
  width: 100%;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.domain-row {
  display: grid;
  grid-template-columns: 200px auto minmax(0, 1fr) auto;
  align-items: flex-start;
  gap: 10px;
  padding: 10px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 10px;
  background: var(--el-fill-color-extra-light);
}

.domain-row :deep(.el-switch) {
  margin-top: 4px;
}

.domain-row :deep(.el-button) {
  margin-top: 2px;
}

.form-foot {
  display: flex;
  justify-content: flex-end;
}

/* 运行记录 / 条目表 */
.rounded-table {
  width: 100%;
  border-radius: 10px;
}

.table-link {
  color: var(--el-color-primary);
  text-decoration: none;
  font-size: 13px;
}

.table-link:hover {
  text-decoration: underline;
}

.row-actions {
  display: inline-flex;
  align-items: center;
  gap: 10px;
}

.repo-cell {
  display: inline-flex;
  flex-wrap: wrap;
  gap: 6px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.seen-cell {
  display: flex;
  flex-direction: column;
  gap: 2px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
  font-variant-numeric: tabular-nums;
}

.item-filters {
  display: flex;
  align-items: center;
  gap: 8px;
}

.filter-select {
  width: 128px;
}

.pagination-wrap {
  display: flex;
  justify-content: flex-end;
  padding-top: 12px;
}

@media (max-width: 960px) {
  .page-head {
    flex-direction: column;
    align-items: stretch;
  }

  .head-actions {
    justify-content: flex-start;
  }

  .form-grid {
    grid-template-columns: 1fr;
  }

  .domain-row {
    grid-template-columns: 1fr;
  }

  .panel-head {
    flex-wrap: wrap;
  }

  .item-filters {
    width: 100%;
  }

  .filter-select {
    flex: 1;
    min-width: 0;
  }
}
</style>
