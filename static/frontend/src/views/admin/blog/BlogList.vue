<template>
  <div class="page-container">
    <div class="page-header">
      <div class="header-left">
        <el-icon class="page-icon"><Document /></el-icon>
        <div>
          <h2>文章管理</h2>
          <p>Markdown 文章、系列与主题管理</p>
        </div>
      </div>
      <div class="header-actions">
        <el-button rounded @click="$router.push('/admin/blog/series')">系列管理</el-button>
        <el-button rounded @click="$router.push('/admin/blog/themes')">主题管理</el-button>
        <el-button type="primary" rounded @click="$router.push('/admin/blog/editor')">新建文章</el-button>
      </div>
    </div>

    <div class="stats-row">
      <div class="stat-card">
        <span class="stat-label">已发布</span>
        <strong class="stat-value">{{ stats.published }}</strong>
      </div>
      <div class="stat-card">
        <span class="stat-label">草稿</span>
        <strong class="stat-value">{{ stats.drafts }}</strong>
      </div>
      <div class="stat-card">
        <span class="stat-label">总阅读</span>
        <strong class="stat-value">{{ stats.totalViews }}</strong>
      </div>
      <div class="stat-card">
        <span class="stat-label">近 7 日阅读</span>
        <strong class="stat-value">{{ stats.viewsLast7Days }}</strong>
      </div>
      <div class="stat-card">
        <span class="stat-label">AI 问答</span>
        <strong class="stat-value">{{ stats.qaCount }}</strong>
      </div>
    </div>

    <el-card class="filter-card" shadow="never">
      <el-input
        v-model="keyword"
        placeholder="搜索标题或 slug"
        clearable
        round
        class="filter-input"
        @keyup.enter="applyFilter"
        @clear="applyFilter"
      >
        <template #prefix><el-icon><Search /></el-icon></template>
      </el-input>
      <el-select v-model="status" placeholder="全部状态" clearable class="status-select" @change="applyFilter">
        <el-option label="草稿" value="draft" />
        <el-option label="已发布" value="published" />
        <el-option label="已归档" value="archived" />
      </el-select>
      <!-- 多平台组合筛选：每个平台可选 任意 / 已同步 / 未同步，条件之间为 AND -->
      <el-popover
        v-if="syncPlatforms.length"
        v-model:visible="syncFilterVisible"
        placement="bottom-start"
        :width="280"
        trigger="click"
        popper-class="sync-filter-pop"
      >
        <template #reference>
          <el-button round class="sync-filter-btn" :class="{ 'is-active': syncFilterSummary !== '平台同步' }">
            {{ syncFilterSummary }}
            <el-icon class="sync-filter-chevron" :size="12"><ArrowDown /></el-icon>
          </el-button>
        </template>
        <div class="sync-filter-panel">
          <div v-for="p in syncPlatforms" :key="p.platform" class="sync-filter-row">
            <span class="sync-filter-name">{{ platformName(p.platform) }}</span>
            <el-radio-group
              v-model="syncFilters[p.platform]"
              size="small"
              @change="applyFilter"
            >
              <el-radio-button value="any">任意</el-radio-button>
              <el-radio-button value="synced">已同步</el-radio-button>
              <el-radio-button value="unsynced">未同步</el-radio-button>
            </el-radio-group>
          </div>
          <div class="sync-filter-foot">
            <el-button link size="small" @click="setAllSyncFilter('synced')">全部已同步</el-button>
            <el-button link size="small" @click="setAllSyncFilter('unsynced')">全部未同步</el-button>
            <el-button link size="small" @click="setAllSyncFilter('any')">重置</el-button>
          </div>
        </div>
      </el-popover>
      <el-button type="primary" round @click="applyFilter">查询</el-button>
      <el-button round @click="resetFilter">重置</el-button>
      <el-tooltip content="刷新列表与知识库状态" placement="top">
        <el-button circle :loading="loading" aria-label="刷新列表" @click="manualRefresh">
          <el-icon><Refresh /></el-icon>
        </el-button>
      </el-tooltip>
    </el-card>

    <!-- 批量操作条：勾选后出现，避免常驻占位 -->
    <div v-if="selectedIds.length" class="bulk-bar">
      <span class="bulk-count">已选 {{ selectedIds.length }} 篇</span>
      <el-select
        v-if="syncPlatforms.length"
        v-model="bulkPlatforms"
        size="small"
        multiple
        class="bulk-platform-select"
        placeholder="选择平台"
      >
        <el-option v-for="p in syncPlatforms" :key="p.platform" :label="platformName(p.platform)" :value="p.platform" />
      </el-select>
      <el-button
        type="primary"
        round
        size="small"
        :loading="bulkPushing"
        :disabled="!bulkPlatforms.length"
        @click="bulkPush"
      >
        批量推送到 {{ bulkPlatforms.length }} 个平台草稿箱
      </el-button>
      <el-button round size="small" @click="clearSelection">取消</el-button>
    </div>

    <el-card class="table-card" shadow="never">
      <el-table
        v-if="!isNarrow"
        :data="list"
        v-loading="loading"
        style="width: 100%"
        @selection-change="onSelectionChange"
      >
        <el-table-column type="selection" width="42" :selectable="() => true" />
        <el-table-column label="文章" min-width="220">
          <template #default="{ row }">
            <div class="title-cell">
              <span class="title-line">
                <span class="title-text">{{ row.title }}</span>
                <el-tag v-if="row.featured" size="small" effect="plain" round class="featured-tag">推荐</el-tag>
              </span>
              <span class="slug-text">/{{ row.slug }}</span>
            </div>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="88">
          <template #default="{ row }">
            <el-tag :type="statusType(row.status)" effect="light" round>{{ statusText(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="可见性" width="84">
          <template #default="{ row }">
            <span class="muted">{{ visibilityText(row.visibility) }}</span>
          </template>
        </el-table-column>
        <el-table-column label="知识库" width="128">
          <template #default="{ row }">
            <div v-if="row.ingest" class="ingest-cell">
              <el-tooltip
                :disabled="!ingestHint(row.ingest)"
                :content="ingestHint(row.ingest)"
                :popper-style="{ maxWidth: '320px', wordBreak: 'break-all' }"
                placement="top"
              >
                <el-tag
                  v-if="ingestState(row.ingest) === 'compiling'"
                  type="info"
                  effect="light"
                  round
                  class="ingest-tag"
                >
                  <el-icon class="is-loading"><Loading /></el-icon>
                  <span>编译中</span>
                </el-tag>
                <el-tag
                  v-else-if="ingestState(row.ingest) !== 'not_eligible'"
                  :type="ingestTagType(row.ingest)"
                  effect="light"
                  round
                  class="ingest-tag"
                >{{ ingestLabel(row.ingest) }}</el-tag>
                <span v-else class="ingest-na">—</span>
              </el-tooltip>

              <el-tooltip
                v-if="ingestAction(row.ingest)"
                :disabled="!ingestActionHint(row.ingest)"
                :content="ingestActionHint(row.ingest)"
                placement="top"
              >
                <span class="ingest-action-wrap">
                  <el-button
                    v-if="ingestAction(row.ingest).key === 'review'"
                    link
                    type="primary"
                    class="ingest-action"
                    @click="goReview(row)"
                  >去审核 <ArrowIcon :size="12" /></el-button>
                  <el-button
                    v-else
                    link
                    :type="ingestAction(row.ingest).type"
                    class="ingest-action"
                    :loading="ingestLoadingIds.includes(row.id)"
                    :disabled="!row.ingest.eligible"
                    @click="onIngest(row)"
                  >{{ ingestAction(row.ingest).label }}</el-button>
                </span>
              </el-tooltip>
            </div>
            <span v-else class="muted">—</span>
          </template>
        </el-table-column>
        <el-table-column v-if="!compactTable" label="系列" min-width="88">
          <template #default="{ row }">
            <span v-if="row.series" class="muted">{{ row.series.title }}</span>
            <span v-else class="muted">—</span>
          </template>
        </el-table-column>
        <el-table-column
          v-for="p in compactTable ? [] : syncPlatforms"
          :key="p.platform"
          :label="platformName(p.platform)"
          width="108"
        >
          <template #default="{ row }">
            <el-tooltip
              :disabled="!syncOf(row.id, p.platform)"
              :content="syncTooltip(row.id, p.platform)"
              placement="top"
            >
              <div v-if="syncOf(row.id, p.platform)" class="sync-cell">
                <el-tag size="small" round effect="plain" :type="syncTagType(row.id, p.platform)">
                  {{ syncStateText(row.id, p.platform) }}
                </el-tag>
                <span v-if="syncOf(row.id, p.platform).views" class="sync-cell-metrics">
                  {{ syncOf(row.id, p.platform).views }} 阅读
                </span>
              </div>
              <span v-else class="muted">未同步</span>
            </el-tooltip>
          </template>
        </el-table-column>
        <el-table-column v-if="compactTable && syncPlatforms.length" label="同步" width="146">
          <template #default="{ row }">
            <div class="sync-compact">
              <span v-for="p in syncPlatforms" :key="p.platform" class="sync-compact-row">
                <span class="sync-compact-name">{{ platformName(p.platform) }}</span>
                <el-tooltip
                  :disabled="!syncOf(row.id, p.platform)"
                  :content="syncTooltip(row.id, p.platform)"
                  placement="top"
                >
                  <el-tag
                    v-if="syncOf(row.id, p.platform)"
                    size="small"
                    round
                    effect="plain"
                    :type="syncTagType(row.id, p.platform)"
                  >
                    {{ syncStateText(row.id, p.platform) }}
                  </el-tag>
                  <span v-else class="muted">未同步</span>
                </el-tooltip>
              </span>
            </div>
          </template>
        </el-table-column>
        <el-table-column v-if="!compactTable" label="阅读" width="72">
          <template #default="{ row }">
            <span class="muted">{{ formatViews(row.views) }}</span>
          </template>
        </el-table-column>
        <el-table-column v-if="!compactTable" label="更新时间" width="104">
          <template #default="{ row }">
            <span class="muted">{{ formatDate(row.publishedAt || row.updateTime) }}</span>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="172" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="$router.push(`/admin/blog/editor/${row.id}`)">编辑</el-button>
            <el-button v-if="row.status !== 'published'" link type="success" @click="onPublish(row)">发布</el-button>
            <el-button v-else link type="warning" @click="onUnpublish(row)">下线</el-button>
            <el-button link type="danger" @click="onDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <!-- 窄屏卡片列表：与表格共用同一份 list 与同一套 ingest* 状态函数 -->
      <!-- narrow-screen cards: same list data and the same ingest* state helpers as the table -->
      <div v-else class="post-cards" v-loading="loading">
        <article
          v-for="row in list"
          :key="row.id"
          class="post-card"
          role="button"
          tabindex="0"
          @click="openEditor(row)"
          @keydown.enter.prevent="openEditor(row)"
          @keydown.space.prevent="openEditor(row)"
        >
          <div class="post-card-head">
            <h3 class="post-card-title" :title="row.title">{{ row.title }}</h3>
            <span class="post-card-tags">
              <el-tag v-if="row.featured" size="small" effect="plain" round class="featured-tag">推荐</el-tag>
              <el-tag :type="statusType(row.status)" effect="light" round size="small">{{ statusText(row.status) }}</el-tag>
            </span>
          </div>

          <div class="post-card-meta">
            <span class="slug-text">/{{ row.slug }}</span>
            <span class="muted">{{ visibilityText(row.visibility) }}</span>
            <span v-if="row.series" class="muted">系列：{{ row.series.title }}</span>
          </div>

          <div v-if="row.ingest" class="post-card-ingest">
            <el-tooltip
              :disabled="!ingestHint(row.ingest)"
              :content="ingestHint(row.ingest)"
              :popper-style="{ maxWidth: '320px', wordBreak: 'break-all' }"
              placement="top"
            >
              <el-tag
                v-if="ingestState(row.ingest) === 'compiling'"
                type="info"
                effect="light"
                round
                class="ingest-tag"
              >
                <el-icon class="is-loading"><Loading /></el-icon>
                <span>编译中</span>
              </el-tag>
              <el-tag
                v-else-if="ingestState(row.ingest) !== 'not_eligible'"
                :type="ingestTagType(row.ingest)"
                effect="light"
                round
                class="ingest-tag"
              >{{ ingestLabel(row.ingest) }}</el-tag>
              <span v-else class="ingest-na">—</span>
            </el-tooltip>

            <el-tooltip
              v-if="ingestAction(row.ingest)"
              :disabled="!ingestActionHint(row.ingest)"
              :content="ingestActionHint(row.ingest)"
              placement="top"
            >
              <span class="ingest-action-wrap">
                <el-button
                  v-if="ingestAction(row.ingest).key === 'review'"
                  link
                  type="primary"
                  class="ingest-action"
                  @click.stop="goReview(row)"
                >去审核 <ArrowIcon :size="12" /></el-button>
                <el-button
                  v-else
                  link
                  :type="ingestAction(row.ingest).type"
                  class="ingest-action"
                  :loading="ingestLoadingIds.includes(row.id)"
                  :disabled="!row.ingest.eligible"
                  @click.stop="onIngest(row)"
                >{{ ingestAction(row.ingest).label }}</el-button>
              </span>
            </el-tooltip>
          </div>

          <div class="post-card-foot">
            <span class="muted">{{ formatDate(row.publishedAt || row.updateTime) }}</span>
            <span class="muted">{{ formatViews(row.views) }} 阅读</span>
          </div>

          <div class="post-card-actions" @click.stop>
            <el-button size="small" round @click="openEditor(row)">编辑</el-button>
            <el-button v-if="row.status !== 'published'" size="small" round type="success" plain @click="onPublish(row)">发布</el-button>
            <el-button v-else size="small" round type="warning" plain @click="onUnpublish(row)">下线</el-button>
            <el-button size="small" round type="danger" plain @click="onDelete(row)">删除</el-button>
          </div>
        </article>
      </div>

      <el-empty v-if="!loading && !list.length" description="还没有文章" />

      <div class="pagination-wrap">
        <el-pagination
          background
          layout="total, prev, pager, next"
          :total="total"
          :page-size="pageSize"
          :current-page="page"
          @current-change="onPageChange"
        />
      </div>
    </el-card>
  </div>
</template>

<script setup>
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { ArrowDown, Document, Loading, Refresh, Search } from '@element-plus/icons-vue'
import ArrowIcon from '@/components/common/ArrowIcon.vue'
import blogApi from '@/api/blog'
import { formatDate, formatViews } from '@/utils/blogFormat'

defineOptions({ name: 'AdminBlogList' })

const router = useRouter()

// 断点 ≤768px：表格改为卡片列表（其余页面仍用表格 + 横向滚动）
// breakpoint ≤768px: render cards instead of the 7-column table
const isNarrow = ref(false)
// 列数较多：≤1399 时合并同步列并收起次要列，保证 1250 不被裁切
const compactTableQuery = window.matchMedia('(max-width: 1399px)')
const compactTable = ref(compactTableQuery.matches)
let narrowMq = null

function onNarrowMqChange(event) {
  isNarrow.value = event.matches
}

function openEditor(row) {
  router.push(`/admin/blog/editor/${row.id}`)
}

// --- 知识库汇入状态 ---
// 后端在管理端列表的 records[].ingest 上返回状态；缺失时（旧后端）降级展示「—」
const INGEST_REASON_TEXT = {
  not_published: '文章发布后可汇入',
  not_public: '仅公开文章可汇入',
  ingest_disabled: '请在编辑器的发布设置中开启「允许汇入博客知识库」'
}
const ingestLoadingIds = ref([])

// 编译中静默轮询：4 秒一次，最长 15 分钟；手动刷新会重置窗口
const POLL_INTERVAL = 4000
const POLL_MAX_MS = 15 * 60 * 1000
let pollTimer = null
let pollDeadline = 0
let pollStopped = false
let silentInFlight = false
let unmounted = false

const ingestState = (ingest) => ingest?.state || 'not_eligible'

function ingestLabel(ingest) {
  switch (ingestState(ingest)) {
    case 'not_ingested':
      return '未汇入'
    case 'compiling':
      return '编译中'
    case 'failed':
      return '失败'
    case 'pending_review':
      return `待审核 ${ingest?.draftCount ?? 0}`
    case 'outdated':
      return '内容有更新'
    case 'stored':
      return '已入库'
    default:
      return ''
  }
}

function ingestTagType(ingest) {
  switch (ingestState(ingest)) {
    case 'failed':
      return 'danger'
    case 'pending_review':
    case 'outdated':
      return 'warning'
    case 'stored':
      return 'success'
    default:
      return 'info'
  }
}

// 标签 tooltip：失败给完整错误、不可汇入给具体原因
function ingestHint(ingest) {
  if (!ingest) return ''
  if (ingest.state === 'failed') return ingest.errorMsg || '编译失败，可重新提交'
  if (ingest.state === 'not_eligible') return INGEST_REASON_TEXT[ingest.reason] || '当前文章不满足汇入条件'
  return ''
}

// 行内主操作：去审核不受资格限制（草稿已存在，作者至少能审核或丢弃）
function ingestAction(ingest) {
  switch (ingestState(ingest)) {
    case 'not_ingested':
      return { key: 'ingest', label: '汇入', type: 'primary' }
    case 'failed':
      return { key: 'ingest', label: '重试', type: 'danger' }
    case 'outdated':
      return { key: 'ingest', label: '重新汇入', type: 'primary' }
    case 'pending_review':
      return { key: 'review', label: '去审核', type: 'primary' }
    default:
      return null
  }
}

function ingestActionHint(ingest) {
  const action = ingestAction(ingest)
  if (!action || action.key !== 'ingest' || ingest?.eligible) return ''
  return INGEST_REASON_TEXT[ingest?.reason] || '当前文章不满足汇入条件'
}

function stopPolling() {
  if (pollTimer) {
    clearInterval(pollTimer)
    pollTimer = null
  }
}

function syncPolling() {
  // 卸载后不允许在途请求的 finally 重新拉起轮询
  if (unmounted) return
  const hasCompiling = list.value.some((row) => row?.ingest?.state === 'compiling')
  if (!hasCompiling) {
    stopPolling()
    pollStopped = false
    pollDeadline = 0
    return
  }
  if (pollStopped || pollTimer) return
  if (!pollDeadline) pollDeadline = Date.now() + POLL_MAX_MS
  pollTimer = setInterval(() => {
    if (Date.now() >= pollDeadline) {
      // 长时间挂后台不再轮询，保留手动刷新入口
      pollStopped = true
      stopPolling()
      return
    }
    loadList({ silent: true })
  }, POLL_INTERVAL)
}

function manualRefresh() {
  pollStopped = false
  pollDeadline = 0
  loadList()
}

function goReview(row) {
  const ingest = row.ingest || {}
  const title = String(row.title || '').slice(0, 60)
  router.push({
    path: '/admin/wiki',
    query: {
      kb: ingest.wikiKbKey || 'blog',
      tab: 'drafts',
      ...(ingest.sourceId ? { sourceId: String(ingest.sourceId) } : {}),
      articleId: String(row.id),
      ...(title ? { articleTitle: title } : {})
    }
  })
}

const isInProgressMessage = (msg) => /正在编译|无需重复编译|已完成编译/.test(msg || '')

async function onIngest(row) {
  const action = ingestAction(row.ingest)
  if (!action || action.key !== 'ingest' || !row.ingest?.eligible) return
  if (ingestLoadingIds.value.includes(row.id)) return

  const isRetry = row.ingest.state === 'failed'
  const title = row.title || '该文章'
  try {
    await ElMessageBox.confirm(
      isRetry
        ? `重新提交《${title}》的知识库编译？`
        : `将《${title}》汇入博客知识库？AI 会把它整理成知识页草稿，可能需要几分钟，完成后需要你审核发布。`,
      isRetry ? '重新提交编译' : '汇入知识库',
      {
        type: 'warning',
        confirmButtonText: isRetry ? '重新提交' : '汇入',
        cancelButtonText: '取消'
      }
    )
  } catch {
    return
  }

  ingestLoadingIds.value = [...ingestLoadingIds.value, row.id]
  try {
    const res = await blogApi.ingestWiki(row.id)
    if (res.code === 0) {
      if (res.data?.skipped) {
        ElMessage.info(res.data?.message || '内容未变化，无需重复汇入')
        await loadList()
      } else {
        // 立即置为编译中，避免等下一次轮询才有反馈
        row.ingest = {
          ...row.ingest,
          state: 'compiling',
          sourceStatus: 'pending',
          sourceId: res.data?.sourceId ?? row.ingest.sourceId,
          errorMsg: '',
          draftCount: 0
        }
        ElMessage.success('已提交编译，完成后这里会出现「去审核」')
        pollStopped = false
        pollDeadline = Date.now() + POLL_MAX_MS
        syncPolling()
        loadList({ silent: true })
      }
    } else {
      const msg = res.msg || '汇入失败'
      if (isInProgressMessage(msg)) {
        // 并发/重复提交：按“进行中”处理，不弹红色错误
        ElMessage.info(msg)
        await loadList()
      } else {
        ElMessage.error(msg)
      }
    }
  } catch (e) {
    console.error('[blog-admin] ingest failed', e)
    ElMessage.error('汇入失败')
  } finally {
    ingestLoadingIds.value = ingestLoadingIds.value.filter((id) => id !== row.id)
  }
}

const list = ref([])
const total = ref(0)
const loading = ref(false)
const page = ref(1)
const pageSize = 10
const keyword = ref('')
const status = ref('')
// 第三方平台同步：平台列 / 未同步筛选 / 批量推送
const syncPlatforms = ref([]) // 已连接平台
// 组合筛选：platform -> any|synced|unsynced（条件之间为 AND）
const syncFilters = reactive({})
const syncFilterVisible = ref(false)
const bulkPlatforms = ref([])
const syncMaps = ref({}) // platform -> { articleId: metrics }

const syncFilterSummary = computed(() => {
  const parts = syncPlatforms.value
    .filter((p) => syncFilters[p.platform] === 'synced' || syncFilters[p.platform] === 'unsynced')
    .map((p) => `${platformName(p.platform)}${syncFilters[p.platform] === 'synced' ? '已同步' : '未同步'}`)
  return parts.length ? parts.join(' · ') : '平台同步'
})

function setAllSyncFilter(state, { reload = true } = {}) {
  for (const p of syncPlatforms.value) syncFilters[p.platform] = state
  if (reload) applyFilter()
}
const selectedIds = ref([])
const bulkPushing = ref(false)
const stats = ref({
  published: 0,
  drafts: 0,
  totalViews: 0,
  viewsLast7Days: 0,
  qaCount: 0
})

function statusText(value) {
  return { draft: '草稿', published: '已发布', archived: '已归档' }[value] || value
}

function statusType(value) {
  return { draft: 'info', published: 'success', archived: 'warning' }[value] || 'info'
}

function visibilityText(value) {
  return { public: '公开', private: '仅自己', password: '密码' }[value] || value || '—'
}

async function loadList({ silent = false } = {}) {
  // 静默轮询：不显示遮罩、不打扰用户；失败也不弹 toast
  if (silent) {
    if (silentInFlight) return
    silentInFlight = true
  } else {
    loading.value = true
  }
  try {
    const res = await blogApi.adminList({
      page: page.value,
      pageSize,
      status: status.value || undefined,
      keyword: keyword.value.trim() || undefined,
      syncFilters: syncFilterParam.value || undefined
    })
    if (res.code === 0) {
      list.value = res.data?.records || []
      total.value = res.data?.total || 0
      selectedIds.value = []
      loadPlatformMetrics()
    } else if (!silent) {
      ElMessage.error(res.msg || '加载失败')
    }
  } catch (e) {
    console.error('[blog-admin] load failed', e)
    if (!silent) ElMessage.error('加载文章列表失败')
  } finally {
    if (silent) silentInFlight = false
    else loading.value = false
    syncPolling()
  }
}

async function loadStats() {
  try {
    const res = await blogApi.statsOverview()
    if (res.code === 0 && res.data) {
      stats.value = { ...stats.value, ...res.data }
    }
  } catch (e) {
    console.error('[blog-admin] load stats failed', e)
  }
}

// ---- 平台同步状态与批量推送 ----
const PLATFORM_NAMES = { juejin: '稀土掘金', csdn: 'CSDN' }
const platformName = (p) => PLATFORM_NAMES[p] || p || '平台'

async function loadSyncPlatform() {
  try {
    const res = await blogApi.syncPlatforms()
    if (res.code !== 0) return
    syncPlatforms.value = (res.data || []).filter((p) => p.credentialSaved && p.enabled)
    for (const p of syncPlatforms.value) {
      if (!syncFilters[p.platform]) syncFilters[p.platform] = 'any'
    }
    if (!bulkPlatforms.value.length) {
      bulkPlatforms.value = syncPlatforms.value.map((p) => p.platform)
    }
  } catch {
    // 同步是可选能力，失败不打扰
  }
}

// 组合筛选参数：csdn:synced,juejin:unsynced（只带非「任意」的平台）
const syncFilterParam = computed(() =>
  syncPlatforms.value
    .filter((p) => syncFilters[p.platform] === 'synced' || syncFilters[p.platform] === 'unsynced')
    .map((p) => `${p.platform}:${syncFilters[p.platform]}`)
    .join(',')
)

async function loadPlatformMetrics() {
  if (!syncPlatforms.value.length || !list.value.length) {
    syncMaps.value = {}
    return
  }
  const ids = list.value.map((row) => row.id)
  const next = {}
  for (const p of syncPlatforms.value) {
    try {
      const res = await blogApi.syncArticleMetrics({ platform: p.platform, articleIds: ids })
      const map = {}
      if (res.code === 0) {
        for (const item of res.data || []) {
          if (item.status || item.postId || item.draftId || item.views) map[item.articleId] = item
        }
      }
      next[p.platform] = map
    } catch {
      next[p.platform] = {}
    }
  }
  syncMaps.value = next
}

// 取某篇文章在某平台的同步数据；空对象视为未同步
const syncOf = (id, platform) => syncMaps.value[platform]?.[id] || null

function syncStateText(id, platform) {
  const m = syncOf(id, platform)
  if (!m) return '未同步'
  if (m.status === 'failed') return '同步失败'
  if (m.status === 'published' || m.views > 0) return '已发布'
  return '已推草稿'
}

function syncTagType(id, platform) {
  const m = syncOf(id, platform)
  if (!m) return 'info'
  if (m.status === 'failed') return 'danger'
  if (m.status === 'published' || m.views > 0) return 'success'
  return 'primary'
}

function syncTooltip(id, platform) {
  const m = syncOf(id, platform)
  if (!m) return ''
  if (m.errorMsg) return m.errorMsg
  return `阅读 ${m.views || 0} · 点赞 ${m.diggs || 0} · 评论 ${m.comments || 0} · 收藏 ${m.collects || 0}`
}

function onSelectionChange(rows) {
  selectedIds.value = rows.map((row) => row.id)
}

function clearSelection() {
  selectedIds.value = []
}

async function bulkPush() {
  if (!selectedIds.value.length || !bulkPlatforms.value.length) return
  const targets = [...bulkPlatforms.value]
  const ids = [...selectedIds.value]
  bulkPushing.value = true
  try {
    const results = []
    let okCount = 0
    for (const platform of targets) {
      try {
        const res = await blogApi.syncBulkPush({ platform, articleIds: ids, mode: 'draft' })
        if (res.code === 0) {
          const r = res.data || {}
          okCount++
          results.push(`${platformName(platform)} 成功 ${r.pushed || 0} 篇${r.failed ? `，失败 ${r.failed} 篇` : ''}`)
        } else {
          results.push(`${platformName(platform)} 失败（${res.msg || '未知原因'}）`)
        }
      } catch {
        results.push(`${platformName(platform)} 失败（网络异常）`)
      }
    }
    if (okCount) {
      ElMessage.success(`批量推送完成：${results.join('；')}`)
      selectedIds.value = []
      await loadList()
    } else {
      ElMessage.error(`批量推送失败：${results.join('；')}`)
    }
  } finally {
    bulkPushing.value = false
  }
}

function applyFilter() {
  page.value = 1
  loadList()
}

function resetFilter() {
  setAllSyncFilter('any', { reload: false })
  keyword.value = ''
  status.value = ''
  page.value = 1
  loadList()
}

function onPageChange(next) {
  page.value = next
  loadList()
}

async function onPublish(row) {
  try {
    const res = await blogApi.publish(row.id)
    if (res.code === 0) {
      ElMessage.success('已发布')
      loadList()
      askIngestAfterPublish(row)
    } else {
      ElMessage.error(res.msg || '发布失败')
    }
  } catch (e) {
    ElMessage.error('发布失败')
  }
}

// 发布成功后询问是否立即汇入知识库编译（公开 + 开启汇入的文章才询问）
async function askIngestAfterPublish(row) {
  if (!row.allowIngest || row.visibility !== 'public') return
  try {
    await ElMessageBox.confirm(
      '是否立即把《' + row.title + '》汇入博客知识库？AI 会编译出知识页草稿，完成后需要你审核发布。',
      '立即汇入知识库？',
      { confirmButtonText: '立即汇入', cancelButtonText: '暂不', type: 'info' }
    )
  } catch {
    return
  }
  try {
    const res = await blogApi.ingestWiki(row.id)
    if (res.code === 0) {
      if (res.data?.skipped) ElMessage.info(res.data?.message || '内容未变化，知识库已是最新')
      else ElMessage.success('已提交知识库编译，完成后到知识库后台审核草稿')
    } else {
      ElMessage.warning(res.msg || '汇入失败')
    }
  } catch {
    ElMessage.error('汇入失败')
  }
}

async function onUnpublish(row) {
  try {
    await ElMessageBox.confirm(`确定下线《${row.title}》？下线后公开页面将不可访问。`, '确认下线', {
      type: 'warning',
      confirmButtonText: '下线',
      cancelButtonText: '取消'
    })
  } catch {
    return
  }
  try {
    const res = await blogApi.unpublish(row.id)
    if (res.code === 0) {
      ElMessage.success('已下线')
      loadList()
    } else {
      ElMessage.error(res.msg || '下线失败')
    }
  } catch (e) {
    ElMessage.error('下线失败')
  }
}

async function onDelete(row) {
  try {
    await ElMessageBox.confirm(`确定删除《${row.title}》？该操作不可撤销。`, '确认删除', {
      type: 'warning',
      confirmButtonText: '删除',
      cancelButtonText: '取消'
    })
  } catch {
    return
  }
  try {
    const res = await blogApi.remove(row.id)
    if (res.code === 0) {
      ElMessage.success('已删除')
      loadList()
    } else {
      ElMessage.error(res.msg || '删除失败')
    }
  } catch (e) {
    ElMessage.error('删除失败')
  }
}

function onCompactTableMqChange(e) {
  compactTable.value = e.matches
}

onMounted(() => {
  compactTableQuery.addEventListener('change', onCompactTableMqChange)
  // 后台页面可能被 keep-alive 缓存：用响应式 ref + change 监听，不能只在挂载时读一次
  // admin pages may be kept alive → reactive ref + change listener instead of a one-off read
  narrowMq = window.matchMedia('(max-width: 768px)')
  isNarrow.value = narrowMq.matches
  narrowMq.addEventListener('change', onNarrowMqChange)
  loadSyncPlatform()
  loadList()
  loadStats()
})

onBeforeUnmount(() => {
  compactTableQuery.removeEventListener('change', onCompactTableMqChange)
  narrowMq?.removeEventListener('change', onNarrowMqChange)
  unmounted = true
  stopPolling()
})
</script>

<style scoped>
.page-container {
  padding: 24px;
}

.page-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 20px;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 12px;
}

.page-icon {
  font-size: 32px;
  color: var(--el-color-primary);
}

.header-left h2 {
  margin: 0;
  font-size: 22px;
  color: var(--el-text-color-primary);
}

.header-left p {
  margin: 4px 0 0;
  color: var(--el-text-color-secondary);
  font-size: 13px;
}

.header-actions {
  display: flex;
  gap: 8px;
}

.stats-row {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(140px, 1fr));
  gap: 12px;
  margin-bottom: 16px;
}

.stat-card {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 16px 18px;
  border-radius: 14px;
  border: 1px solid var(--el-border-color-lighter);
  background: var(--el-bg-color);
}

.stat-label {
  font-size: 12px;
  color: var(--el-text-color-placeholder);
}

.stat-value {
  font-size: 24px;
  font-weight: 650;
  letter-spacing: -0.02em;
  color: var(--el-text-color-primary);
}

.filter-card {
  border-radius: 14px;
  margin-bottom: 16px;
}

.filter-card :deep(.el-card__body) {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}

.filter-input {
  width: 260px;
}

.status-select {
  width: 140px;
}

.table-card {
  border-radius: 14px;
  box-shadow: 0 6px 24px rgba(0, 0, 0, 0.04);
}

.title-cell {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.title-line {
  display: inline-flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 4px 8px;
  min-width: 0;
}

.featured-tag {
  flex-shrink: 0;
  --el-tag-border-color: color-mix(in srgb, var(--el-color-primary) 45%, transparent);
  /* 亮色下主色小字对比度不足，压深文本色；暗色恢复主色 */
  --el-tag-text-color: color-mix(in srgb, var(--el-color-primary) 70%, #0a0a0a);
  --el-tag-bg-color: color-mix(in srgb, var(--el-color-primary) 8%, transparent);
}

html.dark .featured-tag {
  --el-tag-text-color: var(--el-color-primary);
}

.post-card-tags {
  display: inline-flex;
  align-items: center;
  flex-wrap: wrap;
  justify-content: flex-end;
  gap: 6px;
  flex-shrink: 0;
}

.title-text {
  color: var(--el-text-color-primary);
  font-weight: 500;
}

.slug-text {
  font-size: 12px;
  color: var(--el-text-color-placeholder);
  font-family: 'JetBrains Mono', Consolas, monospace;
}

.muted {
  color: var(--el-text-color-secondary);
  font-size: 13px;
}

/* 知识库列：状态与主操作同一行，避免两行堆叠撑高行、看起来像折行 */
.ingest-cell {
  display: flex;
  align-items: center;
  gap: 10px;
  white-space: nowrap;
}

.ingest-tag {
  white-space: nowrap;
}

.ingest-tag :deep(.el-icon) {
  margin-right: 3px;
  vertical-align: -1px;
}

.ingest-tag :deep(.el-tag__content) {
  display: inline-flex;
  align-items: center;
}

.ingest-na {
  color: var(--el-text-color-placeholder);
  font-size: 13px;
  line-height: 24px;
}

.ingest-action-wrap {
  display: inline-flex;
  align-items: center;
}

.ingest-action {
  padding: 0;
  height: 22px;
  font-size: 12.5px;
}

.ingest-action .arrow-icon {
  margin-left: 4px;
}

.ingest-action:hover .arrow-icon {
  transform: translateX(3px);
}


/* ---- 平台同步列与批量操作条 ---- */
.bulk-bar {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
  margin-bottom: 12px;
  padding: 10px 14px;
  border: 1px solid color-mix(in srgb, var(--el-color-primary) 30%, transparent);
  border-radius: 12px;
  background: color-mix(in srgb, var(--el-color-primary) 6%, transparent);
}

.bulk-platform-select {
  /* 完整展示所有已选平台，不用 +N 折叠 */
  width: 210px;
}

.bulk-platform-select :deep(.el-select__tags) {
  flex-wrap: nowrap;
  gap: 4px;
}

.bulk-platform-select :deep(.el-tag) {
  max-width: none;
}

.bulk-count {
  font-size: 13px;
  color: var(--el-color-primary);
  font-weight: 600;
}

.sync-filter-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.sync-filter-btn.is-active {
  border-color: color-mix(in srgb, var(--el-color-primary) 45%, var(--el-border-color));
  color: var(--el-color-primary);
}

.sync-filter-chevron {
  color: var(--el-text-color-placeholder);
}

.sync-filter-panel {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.sync-filter-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.sync-filter-name {
  font-size: 12.5px;
  color: var(--el-text-color-regular);
}

.sync-filter-foot {
  display: flex;
  gap: 12px;
  padding-top: 8px;
  border-top: 1px solid var(--el-border-color-lighter);
}

.sync-compact {
  display: flex;
  flex-direction: column;
  gap: 3px;
}

.sync-compact-row {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.sync-compact-name {
  min-width: 26px;
  font-size: 11.5px;
  color: var(--el-text-color-placeholder);
}

.sync-cell {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 3px;
}

.sync-cell-metrics {
  font-family: 'JetBrains Mono', Consolas, monospace;
  font-size: 11px;
  color: var(--el-text-color-placeholder);
}

.pagination-wrap {
  display: flex;
  justify-content: flex-end;
  padding-top: 18px;
}

/* ---------- 窄屏卡片列表（≤768px） ---------- */
.post-cards {
  display: flex;
  flex-direction: column;
  gap: 12px;
  /* 空列表时保留高度，v-loading 才有可见的加载区域 */
  min-height: 80px;
}

.post-card {
  padding: 14px;
  border: 1px solid var(--el-border-color-light);
  border-radius: 14px;
  background: var(--el-bg-color);
  cursor: pointer;
  transition: border-color 0.2s ease, background 0.2s ease;

  &:hover {
    border-color: color-mix(in srgb, var(--el-color-primary) 45%, var(--el-border-color-light));
    background: color-mix(in srgb, var(--el-color-primary) 3%, var(--el-bg-color));
  }

  &:focus-visible {
    outline: 2px solid var(--el-color-primary);
    outline-offset: 2px;
  }
}

.post-card-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 10px;
}

.post-card-title {
  flex: 1;
  min-width: 0;
  margin: 0;
  font-size: 15px;
  font-weight: 600;
  line-height: 1.45;
  color: var(--el-text-color-primary);
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  word-break: break-word;
}

.post-card-head :deep(.el-tag) {
  flex-shrink: 0;
}

.post-card-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 4px 12px;
  margin-top: 8px;
  min-width: 0;

  .slug-text {
    word-break: break-all;
  }
}

.post-card-ingest {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px 10px;
  margin-top: 10px;
}

.post-card-foot {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 4px 12px;
  margin-top: 10px;
}

.post-card-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 12px;
}

/* 同 BlogEditor：纯 CSS scoped 中嵌套的 :deep() 不生效，必须写在外层 */
/* same as BlogEditor: nested :deep() in pure-CSS scoped styles does not match */
.post-card-actions :deep(.el-button) {
  margin-left: 0;
}

@media (max-width: 768px) {
  .page-container {
    /* 内容区内边距由 AdminLayout 统一提供，避免 24 + 12 双重留白 */
    padding: 0;
  }

  .page-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 12px;
  }

  .header-actions {
    width: 100%;
    flex-wrap: wrap;
  }

  .stats-row {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .stat-card:last-child {
    grid-column: 1 / -1;
  }

  .filter-card :deep(.el-card__body) {
    padding: 14px;
    gap: 8px;
  }

  /* 搜索框独占一行，状态与按钮自然换行 */
  .filter-input,
  .status-select {
    width: 100%;
  }

  .table-card :deep(.el-card__body) {
    padding: 12px;
  }

  .pagination-wrap {
    justify-content: center;
  }
}
</style>
