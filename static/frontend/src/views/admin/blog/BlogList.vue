<template>
  <div class="page-container">
    <div class="page-header">
      <div class="header-left">
        <el-icon class="page-icon"><Document /></el-icon>
        <div>
          <h2>博客管理</h2>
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
      <el-button type="primary" round @click="applyFilter">查询</el-button>
      <el-button round @click="resetFilter">重置</el-button>
    </el-card>

    <el-card class="table-card" shadow="never">
      <el-table :data="list" v-loading="loading" style="width: 100%">
        <el-table-column label="文章" min-width="280">
          <template #default="{ row }">
            <div class="title-cell">
              <span class="title-text">{{ row.title }}</span>
              <span class="slug-text">/{{ row.slug }}</span>
            </div>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="statusType(row.status)" effect="light" round>{{ statusText(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="可见性" width="100">
          <template #default="{ row }">
            <span class="muted">{{ visibilityText(row.visibility) }}</span>
          </template>
        </el-table-column>
        <el-table-column label="系列" min-width="120">
          <template #default="{ row }">
            <span v-if="row.series" class="muted">{{ row.series.title }}</span>
            <span v-else class="muted">—</span>
          </template>
        </el-table-column>
        <el-table-column label="阅读" width="90">
          <template #default="{ row }">
            <span class="muted">{{ formatViews(row.views) }}</span>
          </template>
        </el-table-column>
        <el-table-column label="更新时间" width="140">
          <template #default="{ row }">
            <span class="muted">{{ formatDate(row.publishedAt || row.updateTime) }}</span>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="220" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="$router.push(`/admin/blog/editor/${row.id}`)">编辑</el-button>
            <el-button v-if="row.status !== 'published'" link type="success" @click="onPublish(row)">发布</el-button>
            <el-button v-else link type="warning" @click="onUnpublish(row)">下线</el-button>
            <el-button link type="danger" @click="onDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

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
import { onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Document, Search } from '@element-plus/icons-vue'
import blogApi from '@/api/blog'
import { formatDate, formatViews } from '@/utils/blogFormat'

defineOptions({ name: 'AdminBlogList' })

const list = ref([])
const total = ref(0)
const loading = ref(false)
const page = ref(1)
const pageSize = 10
const keyword = ref('')
const status = ref('')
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

async function loadList() {
  loading.value = true
  try {
    const res = await blogApi.adminList({
      page: page.value,
      pageSize,
      status: status.value || undefined,
      keyword: keyword.value.trim() || undefined
    })
    if (res.code === 0) {
      list.value = res.data?.records || []
      total.value = res.data?.total || 0
    } else {
      ElMessage.error(res.msg || '加载失败')
    }
  } catch (e) {
    console.error('[blog-admin] load failed', e)
    ElMessage.error('加载文章列表失败')
  } finally {
    loading.value = false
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

function applyFilter() {
  page.value = 1
  loadList()
}

function resetFilter() {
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
    } else {
      ElMessage.error(res.msg || '发布失败')
    }
  } catch (e) {
    ElMessage.error('发布失败')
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

onMounted(() => {
  loadList()
  loadStats()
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

.pagination-wrap {
  display: flex;
  justify-content: flex-end;
  padding-top: 18px;
}
</style>
