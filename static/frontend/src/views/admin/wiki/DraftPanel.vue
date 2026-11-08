<template>
  <div class="draft-panel">
    <!-- 工具栏 -->
    <div class="panel-toolbar">
      <div class="toolbar-left">
        <span class="panel-label">
          待审核草稿
          <span v-if="total > 0" class="count-chip">{{ total > 99 ? '99+' : total }}</span>
        </span>
        <el-input
          v-model="keyword"
          placeholder="搜索标题 / slug / 摘要"
          clearable
          style="width: 220px"
          @keyup.enter="search"
          @clear="search"
        >
          <template #prefix><el-icon><Search /></el-icon></template>
        </el-input>
        <el-select v-model="pageType" clearable placeholder="全部类型" style="width: 130px" @change="search">
          <el-option v-for="(label, val) in TYPE_LABELS" :key="val" :label="label" :value="val" />
        </el-select>
      </div>
      <div class="toolbar-right">
        <el-tooltip
          :disabled="!hasSourceFilter"
          content="筛选状态下不支持全部确认，请先查看全部草稿"
          placement="top"
        >
          <span class="confirm-all-wrap">
            <el-button round type="success" :disabled="total === 0 || hasSourceFilter" @click="confirmAll">
              <el-icon><Select /></el-icon>
              <span>全部确认</span>
            </el-button>
          </span>
        </el-tooltip>
        <el-button round circle :loading="loading" @click="fetchList">
          <el-icon><Refresh /></el-icon>
        </el-button>
      </div>
    </div>

    <!-- 文章级筛选条：从博客列表「去审核」深链带入 -->
    <div v-if="hasSourceFilter" class="filter-bar">
      <el-icon class="filter-icon"><Filter /></el-icon>
      <span class="filter-text">仅看《{{ displayArticleTitle }}》本次汇入的草稿</span>
      <el-button link type="primary" @click="emit('clear-filter')">查看全部草稿</el-button>
      <el-button
        link
        class="filter-close"
        aria-label="清除筛选"
        @click="emit('clear-filter')"
      >
        <el-icon><Close /></el-icon>
      </el-button>
    </div>

    <!-- 草稿列表（展开行直接查看全文并完成审核动作，无需进编辑弹窗） -->
    <el-table :data="list" row-key="id" v-loading="loading" class="rounded-table">
      <template #empty>
        <div v-if="hasSourceFilter" class="draft-empty">
          <span>该文章本次汇入的草稿已全部处理</span>
          <el-button link type="primary" @click="emit('clear-filter')">查看全部草稿</el-button>
        </div>
        <!-- 关键词/类型筛选无结果：所有知识库通用 -->
        <WikiEmptyState
          v-else-if="hasFilter"
          title="没有符合条件的草稿"
          description="当前筛选条件下没有待审核草稿，清除筛选可查看全部。"
        >
          <template #actions>
            <el-button round @click="clearFilters">清除筛选</el-button>
          </template>
        </WikiEmptyState>
        <!-- 博客知识库专属空态 -->
        <WikiEmptyState
          v-else-if="kbScenario === 'blog'"
          title="暂无待审核草稿"
          description="汇入博客文章后，AI 生成的知识页草稿会出现在这里，等待你确认发布。"
        >
          <template #actions>
            <el-button round type="primary" plain class="to-blog-btn" @click="$router.push('/admin/blog')">
              去博客文章列表 <ArrowIcon :size="12" />
            </el-button>
          </template>
        </WikiEmptyState>
        <span v-else class="draft-empty">暂无待审核草稿</span>
      </template>
      <el-table-column type="expand">
        <template #default="{ row }">
          <div class="draft-expand">
            <div class="expand-meta">
              <el-tag :type="row.targetPageId ? 'warning' : 'success'" round effect="light">
                {{ row.targetPageId ? '更新既有页' : '新建页面' }}
              </el-tag>
              <span v-if="row.aliases && row.aliases.length" class="meta-item">
                别名：{{ row.aliases.join(' / ') }}
              </span>
              <span class="meta-item">v{{ row.version }}</span>
              <span class="meta-item">{{ formatTime(row.createTime) }}</span>
              <div class="expand-actions">
                <el-button round size="small" @click="edit(row)">编辑</el-button>
                <el-button round size="small" type="success" plain @click="confirmOne(row)">确认发布</el-button>
                <el-button round size="small" type="danger" plain @click="remove(row)">丢弃</el-button>
              </div>
            </div>
            <div class="expand-content" v-html="renderRow(row)"></div>
          </div>
        </template>
      </el-table-column>
      <el-table-column prop="slug" label="slug" width="260" show-overflow-tooltip>
        <template #default="{ row }">
          <code class="slug-code">{{ row.slug }}</code>
        </template>
      </el-table-column>
      <el-table-column prop="title" label="标题" min-width="140" show-overflow-tooltip />
      <el-table-column label="类型" width="90">
        <template #default="{ row }">
          <el-tag :type="TYPE_TAGS[row.pageType] || 'info'" round effect="light">
            {{ TYPE_LABELS[row.pageType] || row.pageType }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="summary" label="摘要" min-width="200" show-overflow-tooltip />
      <el-table-column label="变更" width="100">
        <template #default="{ row }">
          <el-tag v-if="row.targetPageId" type="warning" round effect="light">更新</el-tag>
          <el-tag v-else type="success" round effect="light">新建</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="version" label="v" width="60" />
      <el-table-column prop="createTime" label="生成时间" width="170">
        <template #default="{ row }">{{ formatTime(row.createTime) }}</template>
      </el-table-column>
    </el-table>

    <!-- 分页 -->
    <div class="panel-pagination">
      <el-pagination
        v-model:current-page="page"
        :page-size="pageSize"
        :total="total"
        layout="total, prev, pager, next"
        background
        @current-change="fetchList"
      />
    </div>

    <!-- 编辑弹窗 -->
    <PageEditDialog
      v-model:visible="editVisible"
      :page="editing"
      is-draft
      @saved="fetchList"
    />
  </div>
</template>

<script setup name="WikiDraftPanel">
import { computed, ref, onMounted, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Close, Filter, Select, Refresh, Search } from '@element-plus/icons-vue'
import ArrowIcon from '@/components/common/ArrowIcon.vue'
import { renderWikiMarkdown } from '@/utils/wikiMarkdown'
import wikiApi from '@/api/wiki'
import PageEditDialog from './PageEditDialog.vue'
import WikiEmptyState from './WikiEmptyState.vue'

// 页面类型的展示文案与标签配色（草稿/已发布两面板共用同一约定）
const TYPE_LABELS = { summary: '概览', entity: '实体', concept: '概念' }
const TYPE_TAGS = { summary: 'warning', entity: 'success', concept: 'primary' }

const props = defineProps({
  kbId: { type: Number, default: null },
  kbKey: { type: String, default: '' },
  kbScenario: { type: String, default: '' },
  // 博客列表「去审核」深链传入：只看该次汇入产出的草稿
  sourceId: { type: Number, default: null },
  articleTitle: { type: String, default: '' }
})

const emit = defineEmits(['clear-filter'])

const hasSourceFilter = computed(() => Boolean(props.sourceId))
const displayArticleTitle = computed(() => props.articleTitle || '当前文章')

const list = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = 50
const keyword = ref('')
const pageType = ref('')
const hasFilter = computed(() => Boolean(keyword.value.trim() || pageType.value))
const loading = ref(false)
const editVisible = ref(false)
const editing = ref(null)

const formatTime = (t) => (t ? String(t).replace('T', ' ').slice(0, 19) : '—')

const renderRow = (row) => {
  try {
    return renderWikiMarkdown(row.content)
  } catch {
    return row.content
  }
}

// 深链场景下 kbId/sourceId 会先后变化，丢弃过期响应避免空筛选结果覆盖正确结果
let fetchSeq = 0

const fetchList = async () => {
  if (!props.kbId) {
    loading.value = false
    list.value = []
    total.value = 0
    return
  }
  const seq = ++fetchSeq
  loading.value = true
  try {
    const response = await wikiApi.listDrafts(
      page.value,
      pageSize,
      keyword.value.trim(),
      pageType.value,
      props.kbId,
      props.sourceId || undefined
    )
    if (seq !== fetchSeq) return
    if (response.code === 0) {
      list.value = response.data.list || []
      total.value = response.data.total || 0
    } else {
      ElMessage.error(response.msg || '加载失败')
    }
  } catch (e) {
    if (seq !== fetchSeq) return
    console.error(e)
    ElMessage.error('加载草稿列表失败')
  } finally {
    if (seq === fetchSeq) loading.value = false
  }
}

const search = () => {
  page.value = 1
  fetchList()
}

const clearFilters = () => {
  keyword.value = ''
  pageType.value = ''
  search()
}

const edit = (row) => {
  editing.value = row
  editVisible.value = true
}

const confirmOne = async (row) => {
  try {
    await ElMessageBox.confirm(
      row.targetPageId
        ? `确认将「${row.title}」合并更新到已发布页 ${row.slug}？`
        : `确认发布「${row.title}」？`,
      '确认草稿', { type: 'info' }
    )
  } catch {
    return
  }
  try {
    const response = await wikiApi.confirmDraft(row.id, props.kbId)
    if (response.code === 0) {
      ElMessage.success('已发布')
      fetchList()
    } else {
      ElMessage.error(response.msg || '确认失败')
    }
  } catch (e) {
    console.error(e)
    ElMessage.error('确认失败')
  }
}

const confirmAll = async () => {
  try {
    await ElMessageBox.confirm(`确认一键发布全部 ${total.value} 条草稿？`, '全部确认', { type: 'warning' })
  } catch {
    return
  }
  try {
    const response = await wikiApi.confirmAllDrafts(props.kbId)
    if (response.code === 0) {
      ElMessage.success(`已确认 ${response.data?.confirmed ?? 0} 条`)
      fetchList()
    } else {
      ElMessage.error(response.msg || '批量确认失败')
    }
  } catch (e) {
    console.error(e)
    ElMessage.error('批量确认失败')
  }
}

const remove = async (row) => {
  try {
    await ElMessageBox.confirm(`确认丢弃草稿「${row.title}」？`, '提示', { type: 'warning' })
  } catch {
    return
  }
  try {
    const response = await wikiApi.deleteDraft(row.id, props.kbId)
    if (response.code === 0) {
      ElMessage.success('已丢弃')
      fetchList()
    } else {
      ElMessage.error(response.msg || '丢弃失败')
    }
  } catch (e) {
    console.error(e)
    ElMessage.error('丢弃失败')
  }
}

// 切库或清除文章筛选时回到第一页重新拉取（同一 tick 内合并为一次）
watch(() => [props.kbId, props.sourceId], () => {
  page.value = 1
  fetchList()
})

onMounted(fetchList)

// 供父组件在 Tab 切换时触发刷新
defineExpose({ refresh: fetchList })
</script>

<style scoped lang="scss">
.draft-panel {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.panel-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;

  .toolbar-left {
    display: flex;
    align-items: center;
    gap: 12px;
  }

  .toolbar-right {
    display: flex;
    gap: 12px;
  }

  .panel-label {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    font-size: 14px;
    font-weight: 600;
    color: var(--el-text-color-primary);

    // 内联计数 chip：替代悬浮角标（el-badge 的 sup 会压到右侧搜索框）
    .count-chip {
      min-width: 20px;
      height: 18px;
      padding: 0 6px;
      border-radius: 999px;
      background: var(--el-color-warning);
      color: #fff;
      font-size: 11.5px;
      font-weight: 600;
      line-height: 18px;
      text-align: center;
      box-sizing: border-box;
    }
  }
}

.panel-pagination {
  display: flex;
  justify-content: flex-end;
}

// 文章级筛选条（深链带入）：暗色下 primary-light-9 由 EP 暗色主题重新定义
.filter-bar {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  padding: 8px 12px;
  border-radius: 10px;
  border: 1px solid var(--el-color-primary-light-7);
  background: var(--el-color-primary-light-9);
  font-size: 13px;
  color: var(--el-text-color-primary);

  .filter-icon {
    color: var(--el-color-primary);
  }

  .filter-text {
    font-weight: 500;
  }

  .filter-close {
    margin-left: auto;
    color: var(--el-text-color-secondary);
  }
}

.draft-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
  padding: 24px 0;
  color: var(--el-text-color-secondary);
  font-size: 13px;
}

.confirm-all-wrap {
  display: inline-flex;
}

.slug-code {
  font-family: 'JetBrains Mono', Consolas, monospace;
  font-size: 12.5px;
  background: var(--el-fill-color-light);
  padding: 2px 8px;
  border-radius: 6px;
}

.draft-expand {
  padding: 4px 16px 16px 56px;

  .expand-meta {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 12px;
    margin-bottom: 12px;

    .meta-item {
      font-size: 12.5px;
      color: var(--el-text-color-secondary);
    }

    .expand-actions {
      margin-left: auto;
      display: flex;
      gap: 8px;
    }
  }

  .expand-content {
    max-height: 55vh;
    overflow-y: auto;
    padding: 16px 20px;
    border: 1px solid var(--el-border-color-lighter);
    border-radius: 12px;
    background: var(--el-fill-color-blank);
    font-size: 14px;
    line-height: 1.8;

    h1, h2, h3 { margin: 16px 0 8px; }
    h4, h5 { margin: 12px 0 6px; }
    p { margin: 8px 0; }
    ul, ol { margin: 4px 0 8px; padding-left: 20px; }
    blockquote {
      margin: 8px 0;
      padding: 4px 12px;
      border-left: 3px solid var(--el-color-primary-light-5);
      color: var(--el-text-color-secondary);
    }
    a { color: var(--el-color-primary); }
    code {
      background: var(--el-fill-color-light);
      padding: 1px 6px;
      border-radius: 6px;
      font-size: 13px;
    }
    pre {
      background: var(--el-fill-color-light);
      border-radius: 10px;
      padding: 12px;
      overflow-x: auto;
    }

    // [[slug|标题]] 互链标签（utils/wikiMarkdown 转换）
    .wiki-cite {
      display: inline-block;
      padding: 0 8px;
      margin: 0 2px;
      border-radius: 999px;
      background: var(--el-color-primary-light-9);
      color: var(--el-color-primary);
      font-size: 12.5px;
      line-height: 20px;
      white-space: nowrap;

      &::before { content: '🔗 '; font-size: 11px; }
    }
  }
}
.to-blog-btn {
  .arrow-icon { margin-left: 4px; }

  &:hover .arrow-icon { transform: translateX(3px); }
}
</style>
