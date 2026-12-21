<template>
  <div class="proposal-card">
    <div class="card-header">
      <span class="card-badge">
        <el-icon :size="12"><MagicStick /></el-icon>
        文章发布并汇入知识库提案
      </span>
      <span class="card-count">{{ articles.length }} 篇</span>
    </div>

    <el-alert
      v-if="proposalStatus === 'duplicate'"
      :title="proposalMessage || '该提案已处理，请勿重复执行'"
      type="warning"
      :closable="false"
      show-icon
      class="card-alert"
    />
    <el-alert
      v-else-if="proposalMessage && proposalStatus !== 'ok'"
      :title="proposalMessage"
      type="info"
      :closable="false"
      show-icon
      class="card-alert"
    />

    <div class="card-body">
      <div class="summary-line">{{ proposal.summary || proposal.title }}</div>

      <div class="article-list">
        <div
          v-for="article in articles"
          :key="article.id"
          class="article-item"
          :class="{ unselected: !selected[article.id], failed: rowState(article.id).tone === 'error' }"
        >
          <el-checkbox
            v-model="selected[article.id]"
            :disabled="submitting || confirmed"
            class="article-check"
          />
          <div class="article-main">
            <div class="article-title">
              <span class="article-id">#{{ article.id }}</span>
              <span class="article-name">{{ article.title }}</span>
            </div>
            <div class="article-tags">
              <el-tag size="small" effect="plain" :type="statusTagType(article.status)">
                {{ STATUS_LABELS[article.status] || article.status }}
              </el-tag>
              <el-tag size="small" effect="plain" :type="article.visibility === 'public' ? 'success' : 'warning'">
                {{ article.visibility === 'public' ? '公开' : article.visibility }}
              </el-tag>
              <el-tag v-if="article.willPublish" size="small" effect="plain" type="primary">将发布</el-tag>
              <el-tag v-else size="small" effect="plain" type="success">已发布</el-tag>
              <el-tag v-if="article.willEnableIngest" size="small" effect="plain">开启汇入</el-tag>
              <el-tag size="small" effect="plain" type="warning">汇入知识库</el-tag>
            </div>
            <div
              v-if="rowState(article.id).phase"
              class="article-progress"
              :class="rowState(article.id).tone"
            >
              <span v-if="submitting && !rowState(article.id).done" class="progress-dot"></span>
              <span class="progress-text">{{ rowState(article.id).phase }}</span>
              <span v-if="rowState(article.id).error" class="progress-error">
                {{ rowState(article.id).error }}
              </span>
            </div>
          </div>
        </div>
      </div>

      <div class="option-row">
        <el-switch v-model="confirmDrafts" :disabled="submitting || confirmed" size="small" />
        <span class="option-text">编译完成后自动确认知识页草稿（直接发布到博客知识库）</span>
      </div>
      <div v-if="stage" class="stage-line">{{ stage }}</div>
    </div>

    <div class="card-footer">
      <span class="footer-hint">
        <el-icon :size="12"><CircleCheck /></el-icon>
        {{ footerHint }}
      </span>
      <el-button
        v-if="confirmed"
        type="success"
        size="small"
        round
        class="confirmed-btn"
        disabled
      >
        <el-icon class="btn-icon"><Check /></el-icon>
        已执行
      </el-button>
      <el-button
        v-else
        type="primary"
        size="small"
        round
        class="confirm-btn"
        :loading="submitting"
        :disabled="!canSubmit"
        @click="handleConfirm"
      >
        {{ submitting ? '执行中…' : '确认执行' }}
      </el-button>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onBeforeUnmount } from 'vue'
import { ElMessage } from 'element-plus'
import { MagicStick, CircleCheck, Check } from '@element-plus/icons-vue'
import { defaultApi } from '@/api'

const STATUS_LABELS = {
  draft: '草稿',
  published: '已发布',
  archived: '已下线'
}

const props = defineProps({
  // 结构化提案 { type, name, title, summary, articleIds, articles, publish, enableIngest, ingest, confirmDrafts }
  proposal: { type: Object, required: true },
  // preview 工具给出的校验状态：ok | duplicate | confirmed
  proposalStatus: { type: String, default: 'ok' },
  proposalMessage: { type: String, default: '' },
  // 提案已确认执行（历史回放时禁用按钮，防止重复提交）
  confirmed: { type: Boolean, default: false }
})

const emit = defineEmits(['confirmed'])

const articles = computed(() => props.proposal.articles || [])
const selected = reactive({})
const rowStates = reactive({})
const confirmDrafts = ref(!!props.proposal.confirmDrafts)
const submitting = ref(false)
const stage = ref('')

let disposed = false
onBeforeUnmount(() => {
  disposed = true
})

for (const article of articles.value) {
  selected[article.id] = true
  rowStates[article.id] = {
    phase: props.confirmed ? '已执行' : '待确认',
    tone: props.confirmed ? 'success' : '',
    done: !!props.confirmed,
    error: ''
  }
}

const rowState = (id) => rowStates[id] || { phase: '', tone: '', done: false, error: '' }
const setRow = (id, state) => {
  rowStates[id] = { phase: '', tone: '', done: false, error: '', ...state }
}
const statusTagType = (status) => {
  if (status === 'published') return 'success'
  if (status === 'archived') return 'warning'
  return 'info'
}

const selectedIds = computed(() => articles.value.filter(a => selected[a.id]).map(a => a.id))
const canSubmit = computed(() => !submitting.value && !props.confirmed && selectedIds.value.length > 0)
const footerHint = computed(() => {
  if (props.confirmed) return '该提案已执行完成'
  if (submitting.value) return '正在执行：发布文章 → 等待知识库编译 → 确认草稿'
  return '确认后才会执行发布、汇入知识库并编译'
})

const sleep = (ms) => new Promise(resolve => setTimeout(resolve, ms))

const handleConfirm = async () => {
  if (!canSubmit.value) return
  const ids = selectedIds.value.slice()
  submitting.value = true
  stage.value = '正在执行发布与提交编译…'
  for (const id of ids) {
    setRow(id, { phase: '等待执行', tone: '', done: false, error: '' })
  }

  try {
    // 第一步：开启 allow_ingest、发布未发布文章、登记来源并触发异步编译
    const execRes = await defaultApi.apiAdminOpsBlogPublishIngestPost({ articleIds: ids })
    if (execRes.code !== 0) {
      throw new Error(execRes.message || execRes.msg || '执行失败')
    }
    const execResults = execRes.data?.results || []
    const failedIds = new Set()
    const pendingIds = []
    for (const item of execResults) {
      if (item.error) {
        setRow(item.articleId, { phase: '执行失败', tone: 'error', done: true, error: item.error })
        failedIds.add(item.articleId)
        continue
      }
      const phase = item.skipped
        ? '已发布，内容未变化（沿用已有来源）'
        : (item.publishedNow ? '已发布，等待知识库编译' : '已发布，等待知识库编译')
      setRow(item.articleId, { phase, tone: 'running', done: false, error: '' })
      pendingIds.push(item.articleId)
    }
    for (const id of ids) {
      if (!execResults.some(r => r.articleId === id)) {
        setRow(id, { phase: '执行失败', tone: 'error', done: true, error: '未返回执行结果' })
        failedIds.add(id)
      }
    }

    // 第二步：轮询知识库编译状态
    if (pendingIds.length) {
      stage.value = '等待知识库编译…'
      let finalItems = []
      for (let attempt = 0; attempt < 180; attempt++) {
        if (disposed) return
        const statusRes = await defaultApi.apiAdminOpsBlogPublishIngestStatusPost({ articleIds: pendingIds })
        if (statusRes.code !== 0) {
          throw new Error(statusRes.message || statusRes.msg || '查询编译状态失败')
        }
        const items = statusRes.data?.results || []
        finalItems = items
        for (const it of items) {
          if (!rowStates[it.articleId]) continue
          let phase = ''
          let tone = 'running'
          if (it.sourceStatus === 'ingested') {
            phase = it.draftCount > 0
              ? `编译完成，生成 ${it.draftCount} 个草稿`
              : (it.publishedPageCount > 0 ? '已汇入知识库' : '编译完成')
            tone = 'success'
          } else if (it.sourceStatus === 'failed') {
            phase = `编译失败${it.errorMsg ? '：' + it.errorMsg : ''}`
            tone = 'error'
          } else if (it.sourceStatus === 'ingesting') {
            phase = '知识库编译中…'
          } else if (it.sourceStatus === 'pending') {
            phase = '排队等待编译…'
          } else if (it.sourceStatus === 'none') {
            phase = '尚未提交编译'
            tone = 'error'
          } else {
            phase = it.sourceStatus || '处理中'
          }
          setRow(it.articleId, {
            phase,
            tone,
            done: !!it.done,
            error: it.errorMsg || ''
          })
        }
        const allDone = items.length === pendingIds.length && items.every(it => it.done)
        if (allDone) break
        if (attempt === 179) {
          throw new Error('等待知识库编译超时，请稍后到知识库后台查看草稿')
        }
        await sleep(2000)
      }
      for (const it of finalItems) {
        if (it.failed) failedIds.add(it.articleId)
      }
    }

    if (failedIds.size > 0) {
      stage.value = '部分文章执行失败'
      ElMessage.error(`有 ${failedIds.size} 篇文章处理失败，请查看卡片中的失败原因后重试`)
      return
    }

    // 第三步：按需确认这些文章生成的知识页草稿
    if (confirmDrafts.value && pendingIds.length) {
      stage.value = '确认知识页草稿…'
      const confirmRes = await defaultApi.apiAdminOpsBlogPublishIngestConfirmDraftsPost({ articleIds: pendingIds })
      if (confirmRes.code !== 0) {
        throw new Error(confirmRes.message || confirmRes.msg || '确认草稿失败')
      }
      const confirmItems = confirmRes.data?.results || []
      const confirmFailed = []
      for (const r of confirmItems) {
        const prev = rowState(r.articleId)
        if (r.error) {
          setRow(r.articleId, { ...prev, phase: '确认草稿失败', tone: 'error', done: true, error: r.error })
          confirmFailed.push(r.articleId)
        } else {
          const phase = r.confirmed > 0 ? `已确认 ${r.confirmed} 个知识页草稿` : '已汇入知识库'
          setRow(r.articleId, { phase, tone: 'success', done: true, error: '' })
        }
      }
      if (confirmFailed.length > 0) {
        stage.value = '部分草稿确认失败'
        ElMessage.error(`有 ${confirmFailed.length} 篇文章的知识页草稿确认失败`)
        return
      }
    } else {
      // 未自动确认：保留草稿待人工审核提示
      for (const id of pendingIds) {
        const prev = rowState(id)
        if (prev.tone === 'success' && prev.phase.includes('草稿')) {
          setRow(id, { ...prev, phase: `${prev.phase}，待人工审核` })
        }
      }
    }

    stage.value = '执行完成'
    emit('confirmed')
  } catch (error) {
    console.error('运营助手批量发布汇入失败:', error)
    stage.value = '执行失败'
    ElMessage.error(error?.message || '执行失败，请稍后重试')
  } finally {
    submitting.value = false
  }
}
</script>

<style lang="scss" scoped>
.proposal-card {
  margin-top: 10px;
  width: 100%;
  border: 1px solid var(--el-border-color-light);
  border-radius: 14px;
  background: var(--el-bg-color);
  overflow: hidden;
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.05);
  transition: box-shadow 0.2s ease;

  &:hover {
    box-shadow: 0 6px 20px rgba(0, 0, 0, 0.08);
  }
}

.card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 9px 12px;
  background: linear-gradient(135deg, var(--el-color-primary-light-9), var(--el-color-primary-light-8));
  border-bottom: 1px solid var(--el-color-primary-light-8);

  .card-badge {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    font-size: 12px;
    font-weight: 600;
    color: var(--el-color-primary);
  }

  .card-count {
    font-size: 12px;
    color: var(--el-text-color-secondary);
    flex-shrink: 0;
  }
}

.card-alert {
  margin: 10px 12px 0;
}

.card-body {
  padding: 12px;
}

.summary-line {
  font-size: 13px;
  line-height: 1.6;
  color: var(--el-text-color-regular);
  margin-bottom: 10px;
}

.article-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
  max-height: 320px;
  overflow-y: auto;
}

.article-item {
  display: flex;
  align-items: flex-start;
  gap: 8px;
  padding: 8px 10px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 10px;
  background: var(--el-fill-color-lighter);
  transition: opacity 0.2s ease, border-color 0.2s ease;

  &.unselected {
    opacity: 0.55;
  }

  &.failed {
    border-color: var(--el-color-danger-light-5);
  }
}

.article-check {
  flex-shrink: 0;
  height: 20px;
}

.article-main {
  min-width: 0;
  flex: 1;
}

.article-title {
  display: flex;
  align-items: baseline;
  gap: 6px;
  font-size: 13px;
  font-weight: 600;
  color: var(--el-text-color-primary);
  line-height: 1.5;

  .article-id {
    color: var(--el-text-color-secondary);
    font-weight: 400;
    flex-shrink: 0;
  }

  .article-name {
    overflow: hidden;
    text-overflow: ellipsis;
    display: -webkit-box;
    -webkit-line-clamp: 2;
    -webkit-box-orient: vertical;
  }
}

.article-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  margin-top: 5px;
}

.article-progress {
  display: flex;
  align-items: flex-start;
  gap: 5px;
  margin-top: 6px;
  font-size: 12px;
  line-height: 1.5;
  color: var(--el-text-color-secondary);

  &.running {
    color: var(--el-color-primary);
  }

  &.success {
    color: var(--el-color-success);
  }

  &.error {
    color: var(--el-color-danger);
  }

  .progress-dot {
    width: 6px;
    height: 6px;
    margin-top: 4px;
    border-radius: 50%;
    background: currentColor;
    animation: pulse 1s ease-in-out infinite;
    flex-shrink: 0;
  }

  .progress-error {
    word-break: break-word;
  }
}

@keyframes pulse {
  0%, 100% { opacity: 0.3; }
  50% { opacity: 1; }
}

.option-row {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 10px;
  padding-top: 10px;
  border-top: 1px dashed var(--el-border-color-lighter);

  .option-text {
    font-size: 12px;
    color: var(--el-text-color-regular);
    line-height: 1.5;
  }
}

.stage-line {
  margin-top: 6px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.card-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 9px 12px;
  border-top: 1px solid var(--el-border-color-lighter);
  background: var(--el-fill-color-lighter);

  .footer-hint {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    font-size: 12px;
    color: var(--el-text-color-secondary);
    line-height: 1.4;
  }

  .btn-icon {
    margin-right: 4px;
  }
}
</style>
