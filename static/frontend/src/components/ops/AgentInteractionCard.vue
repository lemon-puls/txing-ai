<template>
  <div class="interaction-card" :class="[`kind-${current.kind}`, statusClass]">
    <div class="card-header">
      <div class="header-left">
        <span class="card-badge">
          <el-icon :size="12">
            <component :is="current.kind === 'question' ? ChatDotRound : CircleCheck" />
          </el-icon>
          {{ current.kind === 'question' ? '需要你回答' : '操作确认' }}
        </span>
        <el-tag v-if="current.riskLevel === 'high'" type="danger" size="small" effect="dark" round>高风险</el-tag>
        <el-tag v-else-if="current.riskLevel === 'medium'" type="warning" size="small" effect="plain" round>需确认</el-tag>
      </div>
      <span class="card-id">#{{ current.id }}</span>
    </div>

    <div class="card-body">
      <div class="card-title">{{ current.title }}</div>
      <div v-if="current.description" class="card-desc">{{ current.description }}</div>

      <!-- 通用展示区块：kv / table / alert / markdown / list -->
      <template v-for="(section, sIndex) in current.sections || []" :key="sIndex">
        <div v-if="section.kind === 'alert'" class="section-block">
          <el-alert
            :title="section.text"
            :type="alertType(section.tone)"
            :closable="false"
            show-icon
          />
        </div>
        <div v-else-if="section.kind === 'kv'" class="section-block">
          <div v-if="section.title" class="section-title">{{ section.title }}</div>
          <div class="kv-grid">
            <template v-for="(item, iIndex) in section.items || []" :key="iIndex">
              <span class="kv-label">{{ item.label }}</span>
              <span class="kv-value">{{ item.value }}</span>
            </template>
          </div>
        </div>
        <div v-else-if="section.kind === 'table'" class="section-block">
          <div v-if="section.title" class="section-title">{{ section.title }}</div>
          <div class="table-wrap">
            <table class="generic-table">
              <thead>
                <tr>
                  <th v-for="col in section.columns || []" :key="col.key">{{ col.label }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="(row, rIndex) in section.rows || []" :key="rIndex">
                  <td v-for="col in section.columns || []" :key="col.key">{{ formatCell(row[col.key]) }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
        <div v-else-if="section.kind === 'markdown'" class="section-block">
          <div v-if="section.title" class="section-title">{{ section.title }}</div>
          <div class="markdown-block" v-html="renderMarkdown(section.text || '')"></div>
        </div>
        <div v-else-if="section.kind === 'list'" class="section-block">
          <div v-if="section.title" class="section-title">{{ section.title }}</div>
          <div class="list-block">
            <div v-for="(item, lIndex) in section.items || []" :key="lIndex" class="list-row">
              <div class="list-title">{{ item.label }}</div>
              <div v-if="item.value" class="list-desc">{{ item.value }}</div>
            </div>
          </div>
        </div>
        <div v-else-if="section.text" class="section-block plain-text">{{ section.text }}</div>
      </template>

      <!-- 提问选项 -->
      <div v-if="current.kind === 'question'" class="question-area">
        <div v-if="(current.options || []).length" class="option-list">
          <div
            v-for="opt in current.options"
            :key="opt.value || opt.label"
            class="option-item"
            :class="{ selected: isOptionSelected(opt) }"
            role="button"
            @click="toggleOption(opt)"
          >
            <el-checkbox v-if="current.multiSelect" :model-value="isOptionSelected(opt)" @click.stop @change="toggleOption(opt)" />
            <el-radio v-else :model-value="selectedSingle" :label="optionValue(opt)" @click.stop>
              <span />
            </el-radio>
            <div class="option-main">
              <div class="option-label">{{ opt.label }}</div>
              <div v-if="opt.description" class="option-desc">{{ opt.description }}</div>
            </div>
          </div>
        </div>
        <el-input
          v-if="current.allowCustom || !(current.options || []).length"
          v-model="customAnswer"
          type="textarea"
          :autosize="{ minRows: 2, maxRows: 5 }"
          :disabled="!isPending"
          placeholder="请输入你的回答…"
          class="custom-input"
        />
      </div>

      <!-- 确认表单字段（通用渲染，不针对具体业务写死） -->
      <div v-if="current.kind === 'confirmation' && (current.fields || []).length" class="fields-area">
        <div v-for="field in current.fields" :key="field.key" class="field-row">
          <div class="field-label">
            {{ field.label }}
            <span v-if="field.required" class="required-star">*</span>
          </div>
          <div class="field-control">
            <el-switch
              v-if="field.type === 'switch'"
              v-model="fieldValues[field.key]"
              :disabled="!isPending"
            />
            <el-select
              v-else-if="field.type === 'select'"
              v-model="fieldValues[field.key]"
              :disabled="!isPending"
              size="small"
              style="width: 100%"
            >
              <el-option
                v-for="opt in field.options || []"
                :key="opt.value || opt.label"
                :label="opt.label"
                :value="opt.value || opt.label"
              />
            </el-select>
            <el-input-number
              v-else-if="field.type === 'number'"
              v-model="fieldValues[field.key]"
              :disabled="!isPending"
              size="small"
              controls-position="right"
            />
            <el-input
              v-else-if="field.type === 'textarea'"
              v-model="fieldValues[field.key]"
              type="textarea"
              :autosize="{ minRows: 2, maxRows: 6 }"
              :disabled="!isPending"
              :placeholder="field.placeholder"
              size="small"
            />
            <el-input
              v-else
              v-model="fieldValues[field.key]"
              :type="field.type === 'secret' ? 'password' : 'text'"
              :show-password="field.type === 'secret'"
              :disabled="!isPending"
              :placeholder="field.placeholder"
              size="small"
            />
            <div v-if="field.help" class="field-help">{{ field.help }}</div>
          </div>
        </div>
      </div>

      <!-- 高风险确认文本 -->
      <div v-if="current.kind === 'confirmation' && current.riskLevel === 'high' && isPending" class="risk-confirm">
        <div class="risk-hint">
          请输入 <code>{{ current.confirmTextRequired || '确认执行' }}</code> 以确认此高风险操作
        </div>
        <el-input v-model="confirmText" size="small" :placeholder="current.confirmTextRequired || '确认执行'" />
      </div>

      <!-- 结果 / 状态 -->
      <div v-if="resultText" class="result-block" :class="statusClass">
        <div class="result-label">
          <el-icon :size="13"><component :is="resultIcon" /></el-icon>
          {{ resultLabel }}
        </div>
        <div class="result-markdown" v-html="renderMarkdown(resultText)"></div>
      </div>
      <el-alert
        v-if="localError"
        :title="localError"
        type="error"
        :closable="false"
        show-icon
        class="local-error"
      />
    </div>

    <div class="card-footer">
      <span class="footer-hint">
        <template v-if="isPending">
          {{ current.kind === 'question' ? '回答后会继续当前对话' : '确认后才会由服务端执行，当前尚未写入' }}
        </template>
        <template v-else>{{ footerResolvedText }}</template>
      </span>
      <div v-if="isPending" class="footer-actions">
        <el-button
          size="small"
          round
          :disabled="submitting"
          @click="handleCancel"
        >
          {{ current.cancelLabel || '取消' }}
        </el-button>
        <el-button
          type="primary"
          size="small"
          round
          :loading="submitting"
          :disabled="!canSubmit"
          @click="handleConfirmOrAnswer"
        >
          {{ current.confirmLabel || (current.kind === 'question' ? '提交回答' : '确认执行') }}
        </el-button>
      </div>
      <el-tag v-else :type="resultTagType" effect="plain" round size="small">{{ resultTagText }}</el-tag>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, computed, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { CircleCheck, ChatDotRound, CircleClose, WarningFilled } from '@element-plus/icons-vue'
import { defaultApi } from '@/api'
import { renderMarkdown } from '@/utils/markdown'

const props = defineProps({
  // 统一交互载荷（domain.OpsInteraction）
  interaction: { type: Object, required: true }
})
const emit = defineEmits(['resolved'])

const current = ref({ ...props.interaction })
const submitting = ref(false)
const localError = ref('')
const confirmText = ref('')
const customAnswer = ref('')
const selectedValues = ref([])

// 通用字段表单值初始化
const fieldValues = reactive({})
const initFields = (fields) => {
  for (const key of Object.keys(fieldValues)) delete fieldValues[key]
  for (const f of fields || []) {
    if (f.default !== undefined && f.default !== null) {
      fieldValues[f.key] = f.default
    } else if (f.type === 'switch') {
      fieldValues[f.key] = false
    } else if (f.type === 'number') {
      fieldValues[f.key] = 0
    } else if (f.type === 'select') {
      fieldValues[f.key] = (f.options || [])[0]?.value || (f.options || [])[0]?.label || ''
    } else {
      fieldValues[f.key] = ''
    }
  }
}
initFields(current.value.fields)
watch(() => props.interaction, (val) => {
  current.value = { ...val }
  initFields(current.value.fields)
}, { deep: true })

const isPending = computed(() => !current.value.status || current.value.status === 'pending')
const statusClass = computed(() => {
  const st = current.value.status
  if (st === 'executed' || st === 'confirmed' || st === 'answered') return 'status-success'
  if (st === 'failed') return 'status-error'
  if (st === 'cancelled') return 'status-muted'
  return ''
})
const resultText = computed(() => {
  const st = current.value.status
  if (st === 'pending' || !st) return ''
  return current.value.result || current.value.error || ''
})
const resultLabel = computed(() => {
  const map = {
    executed: '执行结果',
    confirmed: '已确认',
    answered: '你的回答',
    failed: '执行失败',
    cancelled: '已取消'
  }
  return map[current.value.status] || '结果'
})
const resultIcon = computed(() => {
  const st = current.value.status
  if (st === 'failed') return WarningFilled
  if (st === 'cancelled') return CircleClose
  return CircleCheck
})
const resultTagType = computed(() => {
  const st = current.value.status
  if (st === 'executed' || st === 'confirmed' || st === 'answered') return 'success'
  if (st === 'failed') return 'danger'
  return 'info'
})
const resultTagText = computed(() => {
  const map = { executed: '已执行', confirmed: '已确认', answered: '已回答', failed: '执行失败', cancelled: '已取消' }
  return map[current.value.status] || current.value.status || ''
})
const footerResolvedText = computed(() => {
  const st = current.value.status
  if (st === 'executed') return '服务端已执行完成'
  if (st === 'answered') return '回答已记录'
  if (st === 'failed') return '执行失败，可重新发起任务'
  if (st === 'cancelled') return '你已取消该操作'
  return ''
})

const alertType = (tone) => {
  if (tone === 'danger') return 'error'
  if (tone === 'warning') return 'warning'
  if (tone === 'success') return 'success'
  return 'info'
}
const formatCell = (v) => {
  if (v === null || v === undefined) return ''
  if (Array.isArray(v)) return v.join('、')
  if (typeof v === 'object') return JSON.stringify(v)
  return String(v)
}

// ===== 提问交互 =====
const optionValue = (opt) => String(opt.value || opt.label || '')
const isOptionSelected = (opt) => selectedValues.value.includes(optionValue(opt))
const selectedSingle = computed(() => selectedValues.value[0] || '')
const toggleOption = (opt) => {
  if (!isPending.value) return
  const v = optionValue(opt)
  if (current.value.multiSelect) {
    selectedValues.value = isOptionSelected(opt)
      ? selectedValues.value.filter(x => x !== v)
      : [...selectedValues.value, v]
  } else {
    selectedValues.value = [v]
  }
}

const buildAnswer = () => {
  const labels = (current.value.options || [])
    .filter(o => isOptionSelected(o))
    .map(o => o.label || o.value)
  const custom = customAnswer.value.trim()
  const parts = [...labels]
  if (custom) parts.push(custom)
  return parts.join('；')
}

const canSubmit = computed(() => {
  if (submitting.value) return false
  if (current.value.kind === 'question') {
    return buildAnswer().length > 0
  }
  if (current.value.riskLevel === 'high') {
    const required = current.value.confirmTextRequired || '确认执行'
    if (confirmText.value !== required) return false
  }
  for (const f of current.value.fields || []) {
    if (f.required) {
      const v = fieldValues[f.key]
      if (v === undefined || v === null || String(v).trim() === '') return false
    }
  }
  return true
})

const callRespond = async (payload) => {
  const response = await defaultApi.apiAdminOpsAgentInteractionsIdRespondPost(current.value.id, payload)
  if (response.code !== 0) {
    throw new Error(response.message || response.msg || '操作失败')
  }
  const data = response.data || {}
  if (data.interaction) {
    current.value = { ...data.interaction }
  }
  if (data.status) current.value.status = data.status
  if (data.error) {
    current.value.error = data.error
    if (!current.value.result) current.value.result = '执行失败：' + data.error
  }
  emit('resolved', current.value)
  return current.value
}

const handleConfirmOrAnswer = async () => {
  if (!canSubmit.value) return
  submitting.value = true
  localError.value = ''
  try {
    if (current.value.kind === 'question') {
      await callRespond({ decision: 'answer', answer: buildAnswer() })
      ElMessage.success('回答已提交')
      return
    }
    const values = {}
    for (const f of current.value.fields || []) {
      values[f.key] = fieldValues[f.key]
    }
    const updated = await callRespond({
      decision: 'confirm',
      values,
      confirmText: confirmText.value
    })
    if (updated.status === 'failed') {
      ElMessage.error(updated.error || '执行失败')
    } else {
      ElMessage.success('操作已执行完成')
    }
  } catch (error) {
    const msg = error?.message || error?.msg || '操作失败，请稍后重试'
    localError.value = msg
    ElMessage.error(msg)
  } finally {
    submitting.value = false
  }
}

const handleCancel = async () => {
  if (submitting.value) return
  submitting.value = true
  localError.value = ''
  try {
    const updated = await callRespond({ decision: 'cancel' })
    ElMessage.info('已取消')
    emit('resolved', updated)
  } catch (error) {
    const msg = error?.message || error?.msg || '取消失败'
    localError.value = msg
    ElMessage.error(msg)
  } finally {
    submitting.value = false
  }
}
</script>

<style lang="scss" scoped>
.interaction-card {
  margin-top: 10px;
  width: 100%;
  border: 1px solid var(--el-border-color-light);
  border-radius: 14px;
  background: var(--el-bg-color);
  overflow: hidden;
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.05);

  &.kind-question {
    border-color: var(--el-color-primary-light-5);
  }
  &.status-success {
    border-color: var(--el-color-success-light-5);
  }
  &.status-error {
    border-color: var(--el-color-danger-light-5);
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

  .header-left {
    display: flex;
    align-items: center;
    gap: 6px;
  }

  .card-badge {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    font-size: 12px;
    font-weight: 600;
    color: var(--el-color-primary);
  }

  .card-id {
    font-size: 11px;
    color: var(--el-text-color-secondary);
  }
}

.card-body {
  padding: 12px;
}

.card-title {
  font-size: 14px;
  font-weight: 700;
  color: var(--el-text-color-primary);
  line-height: 1.5;
}

.card-desc {
  margin-top: 4px;
  font-size: 13px;
  color: var(--el-text-color-regular);
  line-height: 1.6;
}

.section-block {
  margin-top: 10px;
}

.section-title {
  font-size: 12px;
  font-weight: 600;
  color: var(--el-text-color-secondary);
  margin-bottom: 5px;
}

.kv-grid {
  display: grid;
  grid-template-columns: minmax(72px, max-content) 1fr;
  gap: 5px 12px;
  font-size: 12px;
  line-height: 1.6;

  .kv-label {
    color: var(--el-text-color-secondary);
  }

  .kv-value {
    color: var(--el-text-color-primary);
    word-break: break-word;
    white-space: pre-wrap;
  }
}

.table-wrap {
  overflow-x: auto;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 8px;
}

.generic-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 12px;

  th, td {
    padding: 6px 8px;
    text-align: left;
    border-bottom: 1px solid var(--el-border-color-lighter);
    vertical-align: top;
  }

  th {
    background: var(--el-fill-color-lighter);
    color: var(--el-text-color-secondary);
    font-weight: 600;
    white-space: nowrap;
  }

  tr:last-child td {
    border-bottom: none;
  }
}

.markdown-block, .result-markdown {
  font-size: 12px;
  line-height: 1.65;
  color: var(--el-text-color-regular);
  word-break: break-word;
  max-height: 260px;
  overflow-y: auto;

  :deep(pre) {
    background: var(--el-fill-color-light);
    padding: 8px;
    border-radius: 6px;
    overflow-x: auto;
  }
  :deep(code) {
    font-family: monospace;
  }
  :deep(p) {
    margin: 4px 0;
  }
}

.list-block {
  display: flex;
  flex-direction: column;
  gap: 6px;

  .list-row {
    padding: 6px 8px;
    border-radius: 6px;
    background: var(--el-fill-color-lighter);
  }
  .list-title {
    font-size: 12px;
    font-weight: 600;
  }
  .list-desc {
    font-size: 12px;
    color: var(--el-text-color-secondary);
    margin-top: 2px;
  }
}

.question-area {
  margin-top: 12px;

  .option-list {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  .option-item {
    display: flex;
    align-items: flex-start;
    gap: 6px;
    padding: 8px 10px;
    border: 1px solid var(--el-border-color-lighter);
    border-radius: 8px;
    cursor: pointer;
    transition: all 0.15s ease;

    &:hover {
      border-color: var(--el-color-primary-light-5);
    }
    &.selected {
      border-color: var(--el-color-primary);
      background: var(--el-color-primary-light-9);
    }
  }

  .option-main {
    flex: 1;
    min-width: 0;
  }
  .option-label {
    font-size: 13px;
    color: var(--el-text-color-primary);
    line-height: 1.5;
  }
  .option-desc {
    font-size: 12px;
    color: var(--el-text-color-secondary);
    margin-top: 2px;
  }
  .custom-input {
    margin-top: 8px;
  }
}

.fields-area {
  margin-top: 12px;
  padding-top: 10px;
  border-top: 1px dashed var(--el-border-color-lighter);
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.field-row {
  display: flex;
  gap: 10px;
  align-items: flex-start;

  .field-label {
    width: 120px;
    flex-shrink: 0;
    font-size: 12px;
    color: var(--el-text-color-regular);
    line-height: 26px;
  }
  .field-control {
    flex: 1;
    min-width: 0;
  }
  .required-star {
    color: var(--el-color-danger);
  }
  .field-help {
    margin-top: 3px;
    font-size: 11px;
    color: var(--el-text-color-secondary);
    line-height: 1.5;
  }
}

.risk-confirm {
  margin-top: 10px;
  padding: 10px;
  border-radius: 8px;
  background: var(--el-color-danger-light-9);
  border: 1px solid var(--el-color-danger-light-5);

  .risk-hint {
    font-size: 12px;
    color: var(--el-color-danger);
    margin-bottom: 6px;
  }
}

.result-block {
  margin-top: 10px;
  padding: 10px;
  border-radius: 8px;
  background: var(--el-fill-color-lighter);
  border: 1px solid var(--el-border-color-lighter);

  &.status-success {
    background: var(--el-color-success-light-9);
    border-color: var(--el-color-success-light-5);
  }
  &.status-error {
    background: var(--el-color-danger-light-9);
    border-color: var(--el-color-danger-light-5);
  }

  .result-label {
    display: flex;
    align-items: center;
    gap: 4px;
    font-size: 12px;
    font-weight: 600;
    margin-bottom: 5px;
    color: var(--el-text-color-primary);
  }
}

.local-error {
  margin-top: 8px;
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
    font-size: 12px;
    color: var(--el-text-color-secondary);
    line-height: 1.4;
  }
}
</style>
