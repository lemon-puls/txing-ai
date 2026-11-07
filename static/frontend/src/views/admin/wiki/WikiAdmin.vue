<template>
  <div class="wiki-admin">
    <el-card class="wiki-card" shadow="never">
      <template #header>
        <div class="card-header">
          <div class="header-title">
            <el-icon class="title-icon"><Collection /></el-icon>
            <span>知识库管理</span>
          </div>
          <div class="header-actions">
            <el-select v-model="kbId" size="small" class="kb-select" placeholder="选择知识库" @change="handleKbChange">
              <el-option
                v-for="kb in kbs"
                :key="kb.id"
                :label="`${kb.name}${kb.visibility === 'public' ? ' · 公开' : ' · 私有'}`"
                :value="kb.id"
              />
            </el-select>
            <el-button size="small" round @click="kbDialogVisible = true">新建知识库</el-button>
          </div>
        </div>
      </template>

      <el-tabs v-model="activeTab" class="wiki-tabs" @tab-change="handleTabChange">
        <el-tab-pane name="sources">
          <template #label>
            <span class="tab-label"><el-icon><Files /></el-icon> 源管理</span>
          </template>
          <SourcePanel ref="sourceRef" :kb-id="kbId" :kb-key="currentKb?.key || ''" :kb-scenario="currentKb?.scenario || ''" />
        </el-tab-pane>
        <el-tab-pane name="drafts">
          <template #label>
            <span class="tab-label"><el-icon><EditPen /></el-icon> 草稿审核</span>
          </template>
          <DraftPanel
            ref="draftRef"
            :kb-id="kbId"
            :kb-key="currentKb?.key || ''"
            :kb-scenario="currentKb?.scenario || ''"
            :source-id="kbId ? sourceFilter : null"
            :article-title="kbId ? articleTitleFilter : ''"
            @clear-filter="clearDraftFilter"
          />
        </el-tab-pane>
        <el-tab-pane name="pages">
          <template #label>
            <span class="tab-label"><el-icon><Reading /></el-icon> 已发布页</span>
          </template>
          <PagePanel ref="pageRef" :kb-id="kbId" :kb-key="currentKb?.key || ''" :kb-scenario="currentKb?.scenario || ''" />
        </el-tab-pane>
        <el-tab-pane name="graph">
          <template #label>
            <span class="tab-label"><el-icon><Share /></el-icon> 知识图谱</span>
          </template>
          <GraphPanel ref="graphRef" :kb-id="kbId" :kb-key="currentKb?.key || ''" :kb-scenario="currentKb?.scenario || ''" />
        </el-tab-pane>
      </el-tabs>
    </el-card>

    <!-- 窄屏弹窗宽度用 min()，避免 390px 视口被 520px 固定宽度撑破 -->
    <!-- min() keeps the dialog inside a 390px viewport -->
    <el-dialog v-model="kbDialogVisible" title="新建知识库" width="min(520px, 92vw)" align-center>
      <el-form :model="kbForm" label-width="90px" class="kb-form">
        <el-form-item label="标识 key" required>
          <el-input v-model="kbForm.key" placeholder="小写字母/数字/连字符，如 blog" maxlength="64" />
        </el-form-item>
        <el-form-item label="名称" required>
          <el-input v-model="kbForm.name" placeholder="如：博客知识库" maxlength="128" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="kbForm.description" type="textarea" :rows="3" maxlength="512" />
        </el-form-item>
        <el-form-item label="可见性">
          <el-radio-group v-model="kbForm.visibility">
            <el-radio label="private">私有（仅后台/内部问答）</el-radio>
            <el-radio label="public">公开（前台可浏览）</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="场景">
          <el-select v-model="kbForm.scenario" class="full">
            <el-option label="个人" value="personal" />
            <el-option label="博客" value="blog" />
            <el-option label="自定义" value="custom" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button round @click="kbDialogVisible = false">取消</el-button>
        <el-button type="primary" round :loading="kbSaving" @click="createKB">创建</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup name="WikiAdmin">
import { computed, nextTick, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Collection, Files, EditPen, Reading, Share } from '@element-plus/icons-vue'
import wikiApi from '@/api/wiki'
import SourcePanel from './SourcePanel.vue'
import DraftPanel from './DraftPanel.vue'
import PagePanel from './PagePanel.vue'
import GraphPanel from './GraphPanel.vue'

const route = useRoute()
const router = useRouter()

// 深链：/admin/wiki?kb=blog&tab=drafts&sourceId=128&articleTitle=xxx
// sourceId 仅在 drafts Tab 生效，用于只看某篇文章本次汇入产出的草稿
const VALID_TABS = ['sources', 'drafts', 'pages', 'graph']
const queryTab = VALID_TABS.includes(String(route.query.tab)) ? String(route.query.tab) : 'sources'
const activeTab = ref(queryTab)

function parseSourceId(value) {
  const id = Number(value)
  return Number.isInteger(id) && id > 0 ? id : null
}

const sourceFilter = ref(queryTab === 'drafts' ? parseSourceId(route.query.sourceId) : null)
const articleTitleFilter = ref(
  queryTab === 'drafts' ? String(route.query.articleTitle || '').slice(0, 60) : ''
)

const kbs = ref([])
const kbId = ref(null)
const currentKb = computed(() => kbs.value.find((kb) => kb.id === kbId.value) || null)
const kbDialogVisible = ref(false)
const kbSaving = ref(false)
const kbForm = reactive({
  key: '',
  name: '',
  description: '',
  visibility: 'private',
  scenario: 'custom'
})
const sourceRef = ref(null)
const draftRef = ref(null)
const pageRef = ref(null)
const graphRef = ref(null)
// 已挂载过的 Tab：首次进入由面板 onMounted 拉取，再进入时手动刷新，
// 保证 ingest 产出草稿、确认发布后跨 Tab 立即可见
const visited = new Set(['sources'])

const refreshers = {
  sources: () => sourceRef.value?.refresh(),
  drafts: () => draftRef.value?.refresh(),
  pages: () => pageRef.value?.refresh(),
  graph: () => graphRef.value?.refresh()
}

// 把当前库/ Tab 同步到地址栏；离开 drafts 或切换库时清掉文章级筛选，避免串库
function syncQuery() {
  const kb = kbs.value.find((item) => item.id === kbId.value)
  const query = { ...route.query }
  if (kb?.key) query.kb = kb.key
  else delete query.kb
  query.tab = activeTab.value
  delete query.sourceId
  delete query.articleTitle
  delete query.articleId
  router.replace({ path: route.path, query })
}

function clearDraftFilter({ sync = true } = {}) {
  sourceFilter.value = null
  articleTitleFilter.value = ''
  if (sync) syncQuery()
}

function handleKbChange() {
  // 切库后旧的 sourceId 属于另一个库，必须清掉
  clearDraftFilter({ sync: false })
  syncQuery()
}

async function loadKBs(preferredId) {
  try {
    const res = await wikiApi.listKBs()
    if (res.code !== 0) {
      ElMessage.error(res.msg || '加载知识库失败')
      return
    }
    kbs.value = res.data || []
    const exists = kbs.value.some((kb) => kb.id === kbId.value)
    const requestedKey = typeof route.query.kb === 'string' ? route.query.kb : ''
    const requestedKb = requestedKey ? kbs.value.find((kb) => kb.key === requestedKey) : null
    if (preferredId) {
      kbId.value = preferredId
    } else if (!exists) {
      const personal = kbs.value.find((kb) => kb.scenario === 'personal') || kbs.value[0]
      kbId.value = requestedKb?.id || personal?.id || null
    }
    // 深链指向的知识库不存在时，回退默认库并去掉文章筛选，避免跨库误筛
    if (sourceFilter.value && !requestedKb) {
      clearDraftFilter()
    }
  } catch (e) {
    console.error('[wiki-admin] load kbs failed', e)
    ElMessage.error('加载知识库失败')
  }
}

async function createKB() {
  if (!kbForm.key.trim() || !kbForm.name.trim()) {
    ElMessage.warning('请填写标识 key 与名称')
    return
  }
  kbSaving.value = true
  try {
    const res = await wikiApi.createKB({
      key: kbForm.key.trim(),
      name: kbForm.name.trim(),
      description: kbForm.description,
      visibility: kbForm.visibility,
      scenario: kbForm.scenario
    })
    if (res.code === 0) {
      ElMessage.success('知识库已创建')
      kbDialogVisible.value = false
      Object.assign(kbForm, { key: '', name: '', description: '', visibility: 'private', scenario: 'custom' })
      await loadKBs(res.data?.id)
    } else {
      ElMessage.error(res.msg || '创建失败')
    }
  } catch (e) {
    console.error('[wiki-admin] create kb failed', e)
    ElMessage.error('创建失败')
  } finally {
    kbSaving.value = false
  }
}

const handleTabChange = (name) => {
  if (name !== 'drafts') {
    clearDraftFilter({ sync: false })
  }
  syncQuery()
  if (visited.has(name)) {
    nextTick(() => refreshers[name]?.())
  } else {
    visited.add(name)
  }
}

// 前进/后退或外部只改 query 时，同步库/Tab/筛选（内部 replace 后值一致则短路）
watch(
  () => route.query,
  (q) => {
    const tab = VALID_TABS.includes(String(q.tab)) ? String(q.tab) : 'sources'
    const requestedKey = typeof q.kb === 'string' ? q.kb : ''
    const requestedKb = requestedKey ? kbs.value.find((kb) => kb.key === requestedKey) : null
    const nextKbId = requestedKb?.id ?? kbId.value
    const nextSource = tab === 'drafts' ? parseSourceId(q.sourceId) : null
    const nextTitle = tab === 'drafts' ? String(q.articleTitle || '').slice(0, 60) : ''
    const changed =
      tab !== activeTab.value ||
      nextKbId !== kbId.value ||
      nextSource !== sourceFilter.value ||
      nextTitle !== articleTitleFilter.value
    if (!changed) return
    activeTab.value = tab
    if (nextKbId != null) kbId.value = nextKbId
    sourceFilter.value = nextSource
    articleTitleFilter.value = nextTitle
    visited.add(tab)
    nextTick(() => refreshers[tab]?.())
  },
  { deep: true }
)

onMounted(() => loadKBs())
</script>

<style scoped lang="scss">
.wiki-admin {
  min-width: 0;

  .wiki-card {
    border-radius: 18px;
    border: 1px solid var(--el-border-color-lighter);
    min-width: 0;

    /* 表格与 Tab 内容不参与撑宽父容器 */
    /* tables/tab content must not stretch the card beyond the viewport */
    :deep(.el-card__body) {
      min-width: 0;
    }

    :deep(.el-tabs),
    :deep(.el-tabs__content) {
      min-width: 0;
    }

    :deep(.el-table) {
      max-width: 100%;
    }
  }

  .card-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    flex-wrap: wrap;
    gap: 8px;

    .header-title {
      display: flex;
      align-items: center;
      gap: 8px;
      font-size: 17px;
      font-weight: 700;
      color: var(--el-text-color-primary);

      .title-icon {
        color: var(--el-color-primary);
        font-size: 20px;
      }
    }

    .header-desc {
      font-size: 13px;
      color: var(--el-text-color-secondary);
    }

    .header-actions {
      display: flex;
      align-items: center;
      gap: 8px;
    }

    .kb-select {
      width: 220px;
    }
  }

  .wiki-tabs {
    :deep(.el-tabs__item) {
      font-size: 15px;
    }

    .tab-label {
      display: inline-flex;
      align-items: center;
      gap: 6px;
      white-space: nowrap;
    }
  }
}

/* ---------- 窄屏（≤768px）：header 两行、知识库选择器占满、Tab 横向滚动 ---------- */
@media (max-width: 768px) {
  /* 新建知识库弹窗：标签置顶、单选纵向排列，避免 390px 下弹窗内横向滚动
     new-KB dialog: stacked labels/radios so a 390px dialog never scrolls sideways */
  .kb-form {
    /* EP 2.9 的 form-item 是 flex，需显式改回块级，标签才会置顶 */
    /* EP 2.9 lays form items out as flex; switch to block so labels stack above inputs */
    :deep(.el-form-item) {
      display: block;
    }

    :deep(.el-form-item__label) {
      float: none;
      display: block;
      width: auto !important;
      padding: 0 0 4px;
      text-align: left;
      line-height: 1.4;
    }

    :deep(.el-form-item__content) {
      margin-left: 0 !important;
    }

    :deep(.el-radio-group) {
      display: flex;
      flex-direction: column;
      align-items: flex-start;
      gap: 8px;
    }

    :deep(.el-radio) {
      height: auto;
      margin-right: 0;
      white-space: normal;
      align-items: flex-start;
    }

    :deep(.el-radio__label) {
      white-space: normal;
      line-height: 1.5;
    }
  }

  .wiki-admin {
    .wiki-card :deep(.el-card__header) {
      padding: 14px;
    }

    .wiki-card :deep(.el-card__body) {
      padding: 12px;
    }

    .card-header {
      flex-direction: column;
      align-items: stretch;
      gap: 10px;
    }

    .card-header .header-actions {
      display: grid;
      grid-template-columns: 1fr;
      gap: 8px;
      width: 100%;
    }

    .card-header .kb-select {
      width: 100%;
    }

    /* Tab 自身横向滚动，不撑破卡片、不产生页面横向滚动 */
    /* tabs scroll horizontally inside the card */
    .wiki-tabs {
      /* 窄屏隐藏 Tab 图标，让 4 个中文标签在 390 下都能完整显示 */
      /* hide tab icons on narrow screens so all four labels fit at 390 */
      .tab-label .el-icon {
        display: none;
      }

      :deep(.el-tabs__nav-scroll) {
        overflow-x: auto;
        scrollbar-width: none;
      }

      :deep(.el-tabs__nav-scroll)::-webkit-scrollbar {
        display: none;
      }

      :deep(.el-tabs__nav-prev),
      :deep(.el-tabs__nav-next) {
        display: none;
      }

      :deep(.el-tabs__item) {
        padding: 0 10px;
        font-size: 14px;
      }
    }

    /* 子面板工具栏换行、表格在卡片内滚动 */
    :deep(.panel-toolbar) {
      flex-wrap: wrap;
      gap: 8px;
    }

    :deep(.panel-toolbar .toolbar-left),
    :deep(.panel-toolbar .toolbar-right) {
      flex-wrap: wrap;
      width: 100%;
      margin-left: 0;
    }

    :deep(.panel-pagination) {
      justify-content: center;
    }

    /* 图谱容器随视口收缩，保持可用高度 */
    /* graph container shrinks with the viewport */
    :deep(.graph-chart) {
      max-width: 100%;
      height: min(560px, 62vh);
      min-height: 320px;
    }
  }
}
</style>
