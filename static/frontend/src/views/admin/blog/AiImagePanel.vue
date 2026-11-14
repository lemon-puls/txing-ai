<template>
  <el-drawer
    v-model="visible"
    direction="rtl"
    size="min(94vw, 480px)"
    :with-header="false"
    append-to-body
    class="ai-image-drawer"
    @open="onOpen"
  >
    <div class="aip">
      <header class="aip-head">
        <div class="aip-head-main">
          <span class="aip-logo" aria-hidden="true"><el-icon :size="18"><MagicStick /></el-icon></span>
          <div class="aip-head-text">
            <div class="aip-title">AI 配图</div>
            <div class="aip-sub">示意图走 Mermaid · 插画走生图模型</div>
          </div>
        </div>
        <button type="button" class="aip-close" aria-label="关闭" @click="visible = false">
          <el-icon :size="14"><Close /></el-icon>
        </button>
      </header>

      <p v-if="quota && !quota.configured" class="aip-notice">
        还没有可用的生图模型。请到「模型管理」添加 capability=image 的模型，并在「渠道设置」里绑定生图渠道。
      </p>

      <template v-else>
        <section class="aip-config">
          <div class="aip-config-head">
            <span class="aip-config-label">配图风格</span>
            <span class="aip-quota-chip">
              今日 {{ quota?.used ?? 0 }} / {{ quota?.limit ?? 20 }}
              <template v-if="quota?.unlimited"> · 不限</template>
            </span>
          </div>
          <el-input
            v-model="styleValue"
            maxlength="120"
            placeholder="留空按正文主题映射"
            @change="emitStyle"
          />
        </section>

        <!-- 编辑器选中任意内容时：只为这段内容配图 -->
        <div v-if="selectionText" class="aip-selection">
          <div class="aip-selection-meta">
            <span class="aip-selection-tag">已选中 {{ selectionCount }} 字</span>
            <el-button link size="small" class="aip-clear" @click="selectionText = ''">清除</el-button>
          </div>
          <p class="aip-selection-text">{{ selectionPreview }}</p>
          <el-button
            type="primary"
            round
            size="large"
            class="aip-primary"
            :loading="planLoading"
            :disabled="busy"
            @click="generateSelectionPlan"
          >
            <el-icon class="aip-primary-icon"><MagicStick /></el-icon>
            为选中内容配图
          </el-button>
        </div>

        <section class="aip-actions">
          <el-button
            :type="selectionText ? 'default' : 'primary'"
            round
            size="large"
            class="aip-primary"
            :loading="planLoading"
            :disabled="busy"
            @click="generatePlan()"
          >
            <el-icon class="aip-primary-icon"><MagicStick /></el-icon>
            生成全文配图计划
          </el-button>
          <div class="aip-or"><span>或按小节</span></div>
          <div class="aip-single">
            <el-select v-model="singleSection" placeholder="选择小节" class="aip-section">
              <el-option
                v-for="(item, idx) in headings"
                :key="`${idx}-${item.level}-${item.text}`"
                :label="item.text"
                :value="item.text"
              >
                <span
                  class="aip-section-opt"
                  :style="{ paddingLeft: `${(item.level - headingMinLevel) * 14}px` }"
                >
                  <span class="aip-section-mark" aria-hidden="true">H{{ item.level }}</span>
                  <span class="aip-section-name" :title="item.text">{{ item.text }}</span>
                </span>
              </el-option>
            </el-select>
            <el-button round :disabled="!singleSection || busy" :loading="planLoading" @click="generatePlan(singleSection)">
              只配这一节
            </el-button>
          </div>
        </section>

        <p v-if="error" class="aip-error">{{ error }}</p>
        <p v-if="skipped.length" class="aip-skipped">
          已跳过 {{ skipped.length }} 处（已有图片或示意图）：{{ skipped.join('、') }}
        </p>

        <div v-if="items.length" class="aip-plan">
          <div class="aip-plan-head">
            计划 {{ items.length }} 项 · 已选 {{ selectedCount }}
          </div>

          <div
            v-for="(item, index) in items"
            :key="`${item.sectionHeading}-${index}`"
            class="aip-item"
            :class="{ 'is-done': item.done, 'is-failed': item.failed }"
          >
            <el-checkbox v-model="item.selected" :disabled="item.done || busy" />
            <div class="aip-item-main">
              <div class="aip-item-title">
                <span class="aip-kind" :class="item.kind">
                  {{ item.kind === 'diagram' ? '示意图' : '插画' }}
                </span>
                <span class="aip-heading">{{ item.scope === 'selection' ? '选中内容' : item.sectionHeading }}</span>
              </div>
              <p class="aip-intent">{{ item.intent }}</p>
              <p class="aip-anchor">
                {{ item.anchorFallback ? '插入位置：该小节开头（引文未匹配，请确认）' : `插入位置：「${item.anchorQuote}」之后` }}
              </p>

              <details class="aip-details">
                <summary>编辑提示词{{ item.kind === 'diagram' ? ' / Mermaid' : '' }}</summary>
                <el-input
                  v-if="item.kind === 'illustration'"
                  v-model="item.prompt"
                  type="textarea"
                  :rows="3"
                  maxlength="2000"
                  class="aip-textarea"
                />
                <el-input
                  v-else
                  v-model="item.mermaid"
                  type="textarea"
                  :rows="6"
                  maxlength="5000"
                  class="aip-textarea is-mono"
                />
                <el-input v-model="item.alt" size="small" maxlength="200" placeholder="图片 alt 文案" />
                <div v-if="item.kind === 'diagram'" class="aip-mermaid-preview">
                  <el-button size="small" round @click="previewMermaid(item)">预览示意图</el-button>
                  <span v-if="item.previewError" class="aip-item-error">{{ item.previewError }}</span>
                  <div v-if="item.previewSvg" class="aip-mermaid-svg" v-html="item.previewSvg" />
                </div>
              </details>

              <div class="aip-item-actions">
                <el-button
                  size="small"
                  round
                  :loading="item.loading"
                  :disabled="busy && !item.loading"
                  @click="generateOne(item)"
                >
                  {{ item.done ? '再生成一张' : '生成并插入' }}
                </el-button>
                <el-button
                  v-if="item.done && item.recordId"
                  size="small"
                  round
                  :disabled="busy"
                  @click="regenerate(item)"
                >
                  重新生成并替换
                </el-button>
                <el-button
                  v-if="item.done && item.url"
                  size="small"
                  round
                  :disabled="busy"
                  @click="emit('set-cover', { url: item.url, alt: item.alt })"
                >
                  设为封面
                </el-button>
                <span v-if="item.done" class="aip-ok">已插入</span>
                <span v-if="item.failed" class="aip-item-error">{{ item.errorText || '生成失败' }}</span>
              </div>
            </div>
          </div>

          <div class="aip-batch">
            <el-button type="primary" round :loading="busy" :disabled="!selectedCount" @click="runSelected">
              生成选中 {{ selectedCount }} 项
            </el-button>
            <el-button v-if="busy" round @click="cancelFlag = true">停止</el-button>
          </div>
        </div>

        <div v-else class="aip-blank">
          <span class="aip-blank-icon" aria-hidden="true"><el-icon :size="22"><MagicStick /></el-icon></span>
          <p class="aip-blank-title">还没有配图计划</p>
          <p class="aip-blank-hint">先生成一份计划，再逐项挑选生成并插入正文</p>
        </div>
      </template>
    </div>
  </el-drawer>
</template>

<script setup>
import { computed, ref } from 'vue'
import { ElMessage } from 'element-plus'
import blogApi from '@/api/blog'

defineOptions({ name: 'AiImagePanel' })

const props = defineProps({
  articleId: { type: Number, default: 0 },
  title: { type: String, default: '' },
  content: { type: String, default: '' },
  themeKey: { type: String, default: 'minimal' },
  style: { type: String, default: '' },
  // 编辑器当前选中的任意内容：{ text }；用于「为选中内容配图」
  selection: { type: Object, default: null }
})
const emit = defineEmits(['update:style', 'insert', 'replace', 'set-cover'])

const visible = defineModel({ type: Boolean, default: false })

const DEFAULT_STYLE_BY_THEME = {
  minimal: '极简线稿，黑白灰，留白充足',
  editorial: '杂志插画，暖色纸感，颗粒质感',
  technical: '科技蓝图，蓝灰主色，几何线条',
  warm: '水彩插画，暖色调，柔和笔触'
}

const quota = ref(null)
const planLoading = ref(false)
const busy = ref(false)
const cancelFlag = ref(false)
const error = ref('')
const skipped = ref([])
const items = ref([])
const singleSection = ref('')
const styleValue = ref('')
const selectionText = ref('')

const selectedCount = computed(() => items.value.filter((item) => item.selected && !item.done).length)
const selectionCount = computed(() => [...selectionText.value].length)
const selectionPreview = computed(() => {
  const chars = [...selectionText.value]
  return chars.length > 160 ? `${chars.slice(0, 160).join('')}…` : selectionText.value
})

const headings = computed(() => {
  const result = []
  const lines = String(props.content || '').split('\n')
  let inFence = false
  for (const line of lines) {
    const trimmed = line.trim()
    if (trimmed.startsWith('```')) {
      inFence = !inFence
      continue
    }
    if (inFence) continue
    // 记录标题级别，下拉里按层级缩进展示
    const match = /^(#{1,3})\s+(.+?)\s*#*\s*$/.exec(line)
    if (match) result.push({ level: match[1].length, text: match[2].trim() })
  }
  return result
})

// 以文档中最高的标题级别为缩进基准（0 缩进）
const headingMinLevel = computed(() => {
  if (!headings.value.length) return 1
  return Math.min(...headings.value.map((item) => item.level))
})

function defaultStyle() {
  const theme = String(props.themeKey || '')
  if (DEFAULT_STYLE_BY_THEME[theme]) return DEFAULT_STYLE_BY_THEME[theme]
  if (theme.startsWith('jj-')) return '扁平插画，清爽配色，现代简约'
  return '科技扁平插画，蓝灰主色，简洁留白'
}

function emitStyle() {
  emit('update:style', styleValue.value.trim())
}

async function onOpen() {
  error.value = ''
  styleValue.value = props.style || defaultStyle()
  // 每次打开都重新读取编辑器选区（关闭期间选区可能已变化）
  selectionText.value = String(props.selection?.text || '').trim()
  try {
    const res = await blogApi.aiImageQuota()
    if (res.code === 0) quota.value = res.data || null
  } catch (e) {
    console.error('[ai-image] quota failed', e)
  }
}

async function refreshQuota() {
  try {
    const res = await blogApi.aiImageQuota()
    if (res.code === 0) quota.value = res.data || null
  } catch {
    // 忽略
  }
}

function buildItem(raw) {
  return {
    ...raw,
    selected: true,
    done: false,
    failed: false,
    loading: false,
    recordId: 0,
    url: ''
  }
}

async function generatePlan(onlySection, selection) {
  if (!props.articleId) {
    ElMessage.warning('请先保存文章（草稿）再使用 AI 配图')
    return
  }
  const selected = String(selection || '').trim()
  planLoading.value = true
  error.value = ''
  try {
    const res = await blogApi.aiImagePlan({
      articleId: props.articleId,
      title: props.title,
      contentMd: props.content,
      style: styleValue.value.trim() || defaultStyle(),
      onlySection: onlySection || '',
      selection: selected
    })
    if (res.code !== 0) {
      error.value = res.msg || '生成配图计划失败'
      return
    }
    const data = res.data || {}
    const planned = (data.items || []).map(buildItem)
    if (onlySection || selected) {
      items.value = [...planned, ...items.value]
    } else {
      items.value = planned
    }
    skipped.value = data.skipped || []
    if (!planned.length) {
      ElMessage.info(selected ? '没有为选中内容生成配图，请重试' : '这篇文章暂时没有合适的配图位置')
    }
  } catch (e) {
    console.error('[ai-image] plan failed', e)
    error.value = '生成配图计划失败'
  } finally {
    planLoading.value = false
  }
}

function generateSelectionPlan() {
  return generatePlan('', selectionText.value)
}

let mermaidModule = null
async function getMermaid() {
  if (!mermaidModule) {
    mermaidModule = (await import('mermaid')).default
    mermaidModule.initialize({ startOnLoad: false, securityLevel: 'strict' })
  }
  return mermaidModule
}

async function previewMermaid(item) {
  item.previewError = ''
  try {
    const mermaid = await getMermaid()
    const { svg } = await mermaid.render(`aip-preview-${Date.now()}`, item.mermaid)
    item.previewSvg = svg
  } catch (e) {
    item.previewSvg = ''
    item.previewError = `Mermaid 语法错误：${String(e?.message || e).slice(0, 100)}`
  }
}

async function generateOne(item, options = {}) {
  // 批量生成时 busy 已为 true，不能据此拦截；只有单张入口在忙碌时忽略
  if (!options.fromBatch && busy.value && !item.loading) return
  item.loading = true
  item.failed = false
  item.errorText = ''
  try {
    if (item.kind === 'diagram') {
      try {
        const mermaid = await getMermaid()
        await mermaid.parse(item.mermaid)
      } catch (e) {
        item.failed = true
        item.errorText = `Mermaid 语法错误：${String(e?.message || e).slice(0, 80)}`
        return false
      }
    }
    const payload = {
      articleId: props.articleId,
      kind: item.kind,
      sectionAnchor: item.sectionHeading,
      anchorQuote: item.anchorQuote,
      intent: item.intent,
      prompt: item.prompt,
      mermaidSource: item.kind === 'diagram' ? item.mermaid : '',
      alt: item.alt,
      style: styleValue.value.trim() || defaultStyle(),
      size: item.kind === 'illustration' ? '1536x864' : ''
    }
    const res = await blogApi.aiImageGenerate(payload)
    if (res.code !== 0) {
      item.failed = true
      item.errorText = res.msg || '生成失败'
      return false
    }
    const data = res.data || {}
    item.done = true
    item.recordId = data.id || 0
    item.url = data.url || ''
    emit('insert', { item, result: data })
    refreshQuota()
    return true
  } catch (e) {
    console.error('[ai-image] generate failed', e)
    item.failed = true
    item.errorText = '生成失败'
    return false
  } finally {
    item.loading = false
  }
}

async function runSelected() {
  if (busy.value) return
  busy.value = true
  cancelFlag.value = false
  try {
    for (const item of items.value) {
      if (cancelFlag.value) break
      if (!item.selected || item.done) continue
      await generateOne(item, { fromBatch: true })
    }
  } finally {
    busy.value = false
  }
}

async function regenerate(item) {
  if (!item.recordId) return
  item.loading = true
  try {
    const res = await blogApi.aiImageRegenerate(item.recordId)
    if (res.code !== 0) {
      ElMessage.error(res.msg || '重新生成失败')
      return
    }
    const data = res.data || {}
    if (data.url) {
      emit('replace', { item, oldUrl: item.url, result: data })
      item.url = data.url
      item.recordId = data.id || item.recordId
    }
    refreshQuota()
  } catch (e) {
    console.error('[ai-image] regenerate failed', e)
    ElMessage.error('重新生成失败')
  } finally {
    item.loading = false
  }
}
</script>

<style scoped>
/* 抽屉内容区：去掉 EP 默认 body 内边距，避免双层留白 */
.ai-image-drawer :deep(.el-drawer__body) {
  padding: 0;
  display: flex;
}

.aip {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 14px;
  min-width: 0;
  height: 100%;
  padding: 20px 20px 24px;
  overflow-y: auto;
  background: var(--el-bg-color);
}

.aip-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.aip-head-main {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}

.aip-logo {
  display: grid;
  flex: none;
  place-items: center;
  width: 36px;
  height: 36px;
  border-radius: 11px;
  background: color-mix(in srgb, var(--el-color-primary) 12%, transparent);
  color: var(--el-color-primary);
}

.aip-head-text {
  min-width: 0;
}

.aip-title {
  font-size: 17px;
  font-weight: 700;
  line-height: 1.3;
  letter-spacing: 0.01em;
  color: var(--el-text-color-primary);
}

.aip-sub {
  margin-top: 2px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.aip-close {
  display: grid;
  flex: none;
  place-items: center;
  width: 30px;
  height: 30px;
  padding: 0;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 9px;
  background: var(--el-bg-color);
  color: var(--el-text-color-secondary);
  cursor: pointer;
  transition: color 0.15s, border-color 0.15s, background-color 0.15s;
}

.aip-close:hover {
  border-color: color-mix(in srgb, var(--el-color-primary) 35%, transparent);
  background: color-mix(in srgb, var(--el-color-primary) 6%, var(--el-bg-color));
  color: var(--el-color-primary);
}

.aip-notice {
  margin: 0;
  padding: 12px 14px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 12px;
  background: var(--el-fill-color-lighter);
  font-size: 12.5px;
  line-height: 1.7;
  color: var(--el-text-color-secondary);
}

/* 风格 + 额度：一张浅底配置卡，把零散说明收在一起 */
.aip-config {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 12px;
  border: 1px solid var(--el-border-color-extra-light);
  border-radius: 14px;
  background: var(--el-fill-color-lighter);
}

.aip-config-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.aip-config-label {
  font-size: 12px;
  font-weight: 600;
  letter-spacing: 0.02em;
  color: var(--el-text-color-regular);
}

.aip-quota-chip {
  padding: 2px 9px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 999px;
  background: var(--el-bg-color);
  font-size: 11.5px;
  font-variant-numeric: tabular-nums;
  color: var(--el-text-color-secondary);
}

.aip-config :deep(.el-input__wrapper) {
  background: var(--el-bg-color);
  box-shadow: 0 0 0 1px var(--el-border-color-lighter) inset;
}

.aip-config :deep(.el-input__wrapper:hover) {
  box-shadow: 0 0 0 1px var(--el-border-color) inset;
}

.aip-config :deep(.el-input__wrapper.is-focus) {
  box-shadow: 0 0 0 1px var(--el-color-primary) inset;
}

.aip-actions {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.aip-primary {
  width: 100%;
  height: 40px;
  font-weight: 600;
}

.aip-primary + .aip-primary {
  margin-left: 0;
}

.aip-primary-icon {
  margin-right: 2px;
  font-size: 16px;
}

.aip-or {
  display: flex;
  align-items: center;
  gap: 10px;
  font-size: 11.5px;
  color: var(--el-text-color-placeholder);
}

.aip-or::before,
.aip-or::after {
  content: '';
  flex: 1;
  height: 1px;
  background: var(--el-border-color-lighter);
}

.aip-selection {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 12px;
  border: 1px solid color-mix(in srgb, var(--el-color-primary) 24%, var(--el-border-color-lighter));
  border-radius: 14px;
  background: color-mix(in srgb, var(--el-color-primary) 5%, var(--el-bg-color));
}

.aip-selection-meta {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.aip-selection-tag {
  padding: 1px 8px;
  border-radius: 999px;
  background: color-mix(in srgb, var(--el-color-primary) 12%, transparent);
  font-size: 11.5px;
  font-weight: 600;
  color: var(--el-color-primary);
}

.aip-clear {
  color: var(--el-text-color-secondary);
}

.aip-selection-text {
  margin: 0;
  padding-left: 9px;
  max-height: 96px;
  overflow-y: auto;
  border-left: 2px solid color-mix(in srgb, var(--el-color-primary) 30%, transparent);
  font-size: 12px;
  line-height: 1.65;
  color: var(--el-text-color-regular);
  white-space: pre-wrap;
  word-break: break-word;
}

.aip-single {
  display: flex;
  align-items: center;
  gap: 8px;
}

.aip-section {
  flex: 1;
  min-width: 0;
}

/* 小节下拉：按标题级别缩进 + H 级别标记 */
.aip-section-opt {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}

.aip-section-mark {
  flex: none;
  min-width: 18px;
  font-size: 10px;
  font-weight: 600;
  color: var(--el-text-color-placeholder);
}

.aip-section-name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.aip-error {
  margin: 0;
  font-size: 12.5px;
  color: var(--el-color-danger);
}

.aip-skipped {
  margin: 0;
  font-size: 12px;
  line-height: 1.6;
  color: var(--el-text-color-placeholder);
}

.aip-blank {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 4px;
  padding: 30px 16px;
  border: 1px dashed var(--el-border-color);
  border-radius: 14px;
  text-align: center;
}

.aip-blank-icon {
  display: grid;
  place-items: center;
  width: 44px;
  height: 44px;
  margin-bottom: 6px;
  border-radius: 14px;
  background: color-mix(in srgb, var(--el-color-primary) 10%, transparent);
  color: var(--el-color-primary);
}

.aip-blank-title {
  margin: 0;
  font-size: 13.5px;
  font-weight: 600;
  color: var(--el-text-color-regular);
}

.aip-blank-hint {
  margin: 0;
  font-size: 12px;
  line-height: 1.6;
  color: var(--el-text-color-placeholder);
}

.aip-plan {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.aip-plan-head {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: var(--el-text-color-placeholder);
}

.aip-item {
  display: flex;
  gap: 10px;
  padding: 12px;
  border: 1px solid var(--el-border-color-extra-light);
  border-radius: 12px;
  background: var(--el-bg-color);
  transition: border-color 0.15s;
}

.aip-item:hover {
  border-color: var(--el-border-color-lighter);
}

.aip-item.is-done {
  border-color: color-mix(in srgb, var(--el-color-success) 40%, transparent);
}

.aip-item.is-failed {
  border-color: color-mix(in srgb, var(--el-color-danger) 45%, transparent);
}

.aip-item-main {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.aip-item-title {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.aip-kind {
  padding: 1px 8px;
  border-radius: 999px;
  font-size: 11px;
  background: var(--el-fill-color-light);
  color: var(--el-text-color-secondary);
}

.aip-kind.diagram {
  background: color-mix(in srgb, var(--el-color-primary) 12%, transparent);
  color: var(--el-color-primary);
}

.aip-heading {
  font-size: 13px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.aip-intent {
  margin: 0;
  font-size: 12.5px;
  color: var(--el-text-color-secondary);
}

.aip-anchor {
  margin: 0;
  font-size: 11.5px;
  color: var(--el-text-color-placeholder);
}

.aip-details {
  margin-top: 2px;
}

.aip-details summary {
  cursor: pointer;
  font-size: 12px;
  color: var(--el-color-primary);
}

.aip-textarea {
  margin: 6px 0;
}

.aip-textarea.is-mono :deep(.el-textarea__inner) {
  font-family: 'JetBrains Mono', Consolas, monospace;
  font-size: 12px;
}

.aip-mermaid-preview {
  display: flex;
  flex-direction: column;
  gap: 6px;
  margin: 6px 0;
}

.aip-mermaid-svg {
  overflow-x: auto;
  padding: 6px;
  border: 1px solid var(--el-border-color-extra-light);
  border-radius: 8px;
  background: var(--el-bg-color);
}

.aip-mermaid-svg :deep(svg) {
  max-width: 100%;
  height: auto;
}

.aip-item-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  margin-top: 4px;
}

.aip-ok {
  font-size: 12px;
  color: var(--el-color-success);
}

.aip-item-error {
  font-size: 12px;
  color: var(--el-color-danger);
}

.aip-batch {
  display: flex;
  gap: 8px;
  padding-top: 4px;
}
</style>
