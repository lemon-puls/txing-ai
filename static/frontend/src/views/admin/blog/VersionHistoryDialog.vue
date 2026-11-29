<template>
  <el-dialog
    v-model="visible"
    class="vhd-dialog"
    :width="isFullscreen ? undefined : 'min(1180px, 94vw)'"
    :fullscreen="isFullscreen"
    top="4vh"
    append-to-body
    destroy-on-close
    :close-on-click-modal="false"
    :before-close="onMainBeforeClose"
    @closed="onClosed"
  >
    <template #header>
      <div class="vhd-header">
        <div class="vhd-header-title">版本历史</div>
        <div class="vhd-header-sub">发布或恢复前会自动留存快照；草稿编辑不会生成历史。</div>
      </div>
    </template>

    <div class="vhd-body" :class="{ 'is-narrow': isFullscreen }">
      <!-- 左侧版本列表：整行点击 = 设为“旧版本”进行对比 -->
      <aside v-if="!isFullscreen" class="vhd-list" aria-label="版本列表">
        <div class="vhd-list-head">版本</div>
        <div v-if="listLoading" class="vhd-list-loading">
          <el-skeleton :rows="6" animated />
        </div>
        <div v-else-if="listError" class="vhd-list-state">
          <p>版本列表加载失败</p>
          <p class="vhd-state-desc">{{ listError }}</p>
          <el-button size="small" round @click="loadVersions">重试</el-button>
        </div>
        <div v-else-if="!versions.length" class="vhd-list-state">
          <p>{{ emptyState.title }}</p>
          <p class="vhd-state-desc">{{ emptyState.desc }}</p>
        </div>
        <div v-else class="vhd-version-items">
          <button
            v-for="(item, index) in versions"
            :key="item.id"
            type="button"
            class="vhd-version-item"
            :class="{ 'is-active': oldKey === item.id }"
            :aria-pressed="oldKey === item.id"
            @click="selectOld(item)"
          >
            <span class="vhd-version-top">
              <span class="vhd-version-no">v{{ item.version }}</span>
              <span class="vhd-version-time">{{ formatDate(item.createTime, true) }}</span>
            </span>
            <span class="vhd-version-title" :title="item.title">{{ item.title || '（无标题）' }}</span>
            <span v-if="index === 0" class="vhd-version-latest">最新快照</span>
          </button>
        </div>
      </aside>

      <section class="vhd-main">
        <div class="vhd-toolbar">
          <el-select
            v-model="oldKey"
            class="vhd-select"
            :disabled="selectDisabled"
            placeholder="旧版本"
            aria-label="旧版本"
          >
            <el-option :label="currentLabel" value="current" />
            <el-option
              v-for="item in versions"
              :key="`old-${item.id}`"
              :label="versionLabel(item)"
              :value="item.id"
            />
          </el-select>
          <el-button
            class="vhd-swap"
            circle
            :disabled="selectDisabled"
            title="交换新旧版本"
            aria-label="交换新旧版本"
            @click="swapSides"
          >
            ⇄
          </el-button>
          <el-select
            v-model="newKey"
            class="vhd-select"
            :disabled="selectDisabled"
            placeholder="新版本"
            aria-label="新版本"
          >
            <el-option :label="currentLabel" value="current" />
            <el-option
              v-for="item in versions"
              :key="`new-${item.id}`"
              :label="versionLabel(item)"
              :value="item.id"
            />
          </el-select>
        </div>

        <div v-if="currentHint" class="vhd-current-hint">
          <span class="vhd-dirty-dot" aria-hidden="true" />
          当前稿含未保存修改（取编辑器内存中的内容，不是服务器副本）
        </div>

        <div v-if="metaDiff.title || metaDiff.summary" class="vhd-meta">
          <div v-if="metaDiff.title" class="vhd-meta-row">
            <span class="vhd-meta-label">标题</span>
            <div class="vhd-meta-values">
              <span class="vhd-meta-old">
                <template v-if="segmentsText(metaDiff.title.old)">
                  <span
                    v-for="(seg, i) in metaDiff.title.old"
                    :key="`to-${i}`"
                    :class="{ 'vhd-tok-del': seg.changed }"
                  >{{ seg.text }}</span>
                </template>
                <em v-else class="vhd-empty-value">（空）</em>
              </span>
              <span class="vhd-meta-arrow" aria-hidden="true"><ArrowIcon :size="12" /></span>
              <span class="vhd-meta-new">
                <template v-if="segmentsText(metaDiff.title.new)">
                  <span
                    v-for="(seg, i) in metaDiff.title.new"
                    :key="`tn-${i}`"
                    :class="{ 'vhd-tok-add': seg.changed }"
                  >{{ seg.text }}</span>
                </template>
                <em v-else class="vhd-empty-value">（空）</em>
              </span>
            </div>
          </div>
          <div v-if="metaDiff.summary" class="vhd-meta-row">
            <span class="vhd-meta-label">摘要</span>
            <div class="vhd-meta-values">
              <span class="vhd-meta-old">
                <template v-if="segmentsText(metaDiff.summary.old)">
                  <span
                    v-for="(seg, i) in metaDiff.summary.old"
                    :key="`so-${i}`"
                    :class="{ 'vhd-tok-del': seg.changed }"
                  >{{ seg.text }}</span>
                </template>
                <em v-else class="vhd-empty-value">（空）</em>
              </span>
              <span class="vhd-meta-arrow" aria-hidden="true"><ArrowIcon :size="12" /></span>
              <span class="vhd-meta-new">
                <template v-if="segmentsText(metaDiff.summary.new)">
                  <span
                    v-for="(seg, i) in metaDiff.summary.new"
                    :key="`sn-${i}`"
                    :class="{ 'vhd-tok-add': seg.changed }"
                  >{{ seg.text }}</span>
                </template>
                <em v-else class="vhd-empty-value">（空）</em>
              </span>
            </div>
          </div>
        </div>

        <div class="vhd-stats">
          <template v-if="diffResult">
            <span v-if="diffResult.tooLarge" class="vhd-stat-text">无法逐行对比</span>
            <span v-else-if="diffResult.stats.changes" class="vhd-stat-text">
              正文 {{ diffResult.stats.changes }} 处改动 ·
              <em class="is-add">+{{ diffResult.stats.added }} 行</em>
              /
              <em class="is-del">−{{ diffResult.stats.removed }} 行</em>
            </span>
            <span v-else class="vhd-stat-text">正文无变化</span>
            <span v-if="diffResult.wordLevelSimplified" class="vhd-stat-note">已简化词级高亮</span>
          </template>
          <span class="vhd-stats-spacer" />
          <el-checkbox v-if="isLargeDoc" v-model="showAll" size="small">
            显示全文（{{ diffResult.rows.length }} 行）
          </el-checkbox>
          <div v-if="changeGroups.length" class="vhd-nav">
            <button
              type="button"
              class="vhd-nav-btn"
              title="上一处（Alt+↑）"
              aria-label="上一处改动"
              @click="goChange(-1)"
            >↑</button>
            <span class="vhd-nav-count">{{ navLabel }}</span>
            <button
              type="button"
              class="vhd-nav-btn"
              title="下一处（Alt+↓）"
              aria-label="下一处改动"
              @click="goChange(1)"
            >↓</button>
          </div>
        </div>

        <div
          ref="diffBody"
          class="vhd-diff"
          tabindex="0"
          role="region"
          aria-label="版本内容差异"
        >
          <div v-if="listError" class="vhd-state">
            <p>版本列表加载失败</p>
            <p class="vhd-state-desc">{{ listError }}</p>
            <el-button size="small" round @click="loadVersions">重试</el-button>
          </div>
          <div v-else-if="!listLoading && !versions.length" class="vhd-state">
            <p>{{ emptyState.title }}</p>
            <p class="vhd-state-desc">{{ emptyState.desc }}</p>
          </div>
          <div v-else-if="diffLoading" class="vhd-skeleton">
            <el-skeleton :rows="8" animated />
          </div>
          <div v-else-if="detailError" class="vhd-state">
            <p>版本内容加载失败</p>
            <p class="vhd-state-desc">{{ detailError }}</p>
            <el-button size="small" round @click="loadDiff">重试</el-button>
          </div>
          <div v-else-if="diffResult && diffResult.tooLarge" class="vhd-state vhd-fallback">
            <p>两份内容差异过大，无法逐行对比</p>
            <details class="vhd-fallback-block">
              <summary>查看旧版本全文（{{ diffResult.oldLines.length }} 行）</summary>
              <pre>{{ diffResult.oldLines.join('\n') }}</pre>
            </details>
            <details class="vhd-fallback-block">
              <summary>查看新版本全文（{{ diffResult.newLines.length }} 行）</summary>
              <pre>{{ diffResult.newLines.join('\n') }}</pre>
            </details>
          </div>
          <div v-else-if="equalState" class="vhd-state">
            <p>{{ equalMessage }}</p>
          </div>
          <div v-else-if="diffResult && !diffResult.stats.changes" class="vhd-state">
            <p>正文无变化</p>
            <p class="vhd-state-desc">标题或摘要发生了变化（见上方）。</p>
          </div>
          <div v-else-if="diffResult" class="vhd-rows">
            <template v-for="item in displayRows" :key="item.key || item.index">
              <div v-if="item.kind === 'gap'" class="vhd-gap">
                … 已折叠 {{ item.count }} 行未改动内容 …
              </div>
              <div
                v-else
                :data-row-index="item.index"
                class="vhd-row"
                :class="`is-${item.kind}`"
              >
                <span class="vhd-gutter" aria-hidden="true">{{ item.oldLineNo ?? '' }}</span>
                <span class="vhd-gutter" aria-hidden="true">{{ item.newLineNo ?? '' }}</span>
                <span class="vhd-mark" aria-hidden="true">{{ item.kind === 'del' ? '−' : item.kind === 'add' ? '+' : ' ' }}</span>
                <span class="vhd-text">
                  <template v-if="item.segments && item.segments.length">
                    <span
                      v-for="(seg, si) in item.segments"
                      :key="si"
                      :class="{
                        'vhd-tok-del': item.kind === 'del' && seg.changed,
                        'vhd-tok-add': item.kind === 'add' && seg.changed
                      }"
                    >{{ seg.text }}</span>
                  </template>
                  <template v-else>{{ item.text }}</template>
                </span>
              </div>
            </template>
          </div>
        </div>
      </section>
    </div>

    <template #footer>
      <div class="vhd-footer">
        <span class="vhd-footer-hint">{{ footerHint }}</span>
        <el-button round :disabled="restoring" @click="closeDialog">关闭</el-button>
        <el-tooltip :disabled="canRestore || restoring" :content="restoreDisabledReason" placement="top">
          <span class="vhd-restore-wrap">
            <el-button
              type="primary"
              round
              :disabled="!canRestore"
              :loading="restoring"
              @click="openRestore"
            >
              {{ restoreTarget ? `恢复到 v${restoreTarget.version}` : '恢复' }}
            </el-button>
          </span>
        </el-tooltip>
      </div>
    </template>
  </el-dialog>

  <!-- 恢复确认：dirty 时三选一（自定义弹窗，不用 ElMessageBox） -->
  <el-dialog
    v-model="restoreConfirmVisible"
    class="vhd-dialog vhd-restore-dialog"
    :title="restoreTarget ? `恢复到 v${restoreTarget.version}` : '确认恢复'"
    width="min(560px, 92vw)"
    append-to-body
    :close-on-click-modal="false"
    :close-on-press-escape="!restoring"
    :show-close="!restoring"
    :before-close="onRestoreBeforeClose"
  >
    <div v-if="restoreTarget" class="vhd-restore-body">
      <p>
        将把<strong>标题、摘要、正文</strong>恢复到 v{{ restoreTarget.version }}（{{ formatDate(restoreTarget.createTime, true) }}）。
      </p>
      <p>恢复前，服务器上的当前内容会自动存为一份新快照，可在版本列表中找回。</p>
      <p>标签、封面、主题、slug、可见性不会改变。</p>
      <p v-if="isPublished" class="vhd-restore-warn">
        该文章当前已发布，恢复后读者会<strong>立即</strong>看到这一版内容。
      </p>

      <template v-if="restoreDirtyMode">
        <p class="vhd-restore-dirty-note">编辑器里有未保存的修改。请选择处理方式：</p>
        <div class="vhd-restore-options">
          <button
            type="button"
            class="vhd-restore-option is-recommended"
            :disabled="restoring"
            @click="doRestore('save')"
          >
            <span class="vhd-option-title">先保存当前稿再恢复 <em>推荐</em></span>
            <span class="vhd-option-desc">保存成功后才会恢复；保存失败则中止，不改动当前内容。</span>
          </button>
          <button
            type="button"
            class="vhd-restore-option is-danger"
            :disabled="restoring"
            @click="doRestore('discard')"
          >
            <span class="vhd-option-title">放弃修改并恢复</span>
            <span class="vhd-option-desc">未保存的修改不会进入快照，将永久丢失。</span>
          </button>
          <button
            type="button"
            class="vhd-restore-option is-cancel"
            :disabled="restoring"
            @click="restoreConfirmVisible = false"
          >取消</button>
        </div>
        <p class="vhd-restore-footnote">
          注意：自动快照保存的是服务器上的当前内容；未保存的修改不会被备份。
        </p>
      </template>

      <p v-if="restoring" class="vhd-restoring" role="status">正在恢复…</p>
    </div>

    <template v-if="!restoreDirtyMode" #footer>
      <el-button round :disabled="restoring" @click="restoreConfirmVisible = false">取消</el-button>
      <el-button type="primary" round :loading="restoring" @click="doRestore('plain')">确认恢复</el-button>
    </template>
  </el-dialog>
</template>

<script setup>
// 版本历史：左侧版本列表 + 右侧统一 diff（旧 → 新），恢复只在看过差异后可达。
// Version history: version list on the left, unified old→new diff on the right.
// Restore is only reachable after the diff has been rendered.

import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import ArrowIcon from '@/components/common/ArrowIcon.vue'
import blogApi from '@/api/blog'
import { formatDate } from '@/utils/blogFormat'
import {
  buildVersionDiff,
  inlineDiffSegments,
  LARGE_DOC_LINES,
  COMPACT_CONTEXT_LINES,
  VERSION_WORD_MAX_EDIT
} from '@/utils/mdDiff'

const props = defineProps({
  modelValue: { type: Boolean, default: false },
  articleId: { type: Number, default: 0 },
  // 当前稿（编辑器内存值）：{ title, summary, contentMd }
  article: { type: Object, default: () => ({}) },
  dirty: { type: Boolean, default: false },
  articleStatus: { type: String, default: '' },
  rewritePending: { type: Boolean, default: false },
  // 父组件的 save(false)；返回 true 表示保存成功
  saveCurrent: { type: Function, default: null }
})
const emit = defineEmits(['update:modelValue', 'restored'])

const visible = computed({
  get: () => props.modelValue,
  set: (value) => emit('update:modelValue', value)
})

// ==================== 弹窗尺寸 ====================
const isFullscreen = ref(false)
let narrowQuery = null
function syncNarrow(event) {
  isFullscreen.value = event?.matches ?? !!narrowQuery?.matches
}

// ==================== 列表 ====================
const versions = ref([])
const listLoading = ref(false)
const listError = ref('')

const oldKey = ref(null)
const newKey = ref(null)
const selectDisabled = computed(() => listLoading.value || !versions.value.length)

const currentLabel = computed(() => (props.dirty ? '当前稿 · 含未保存修改' : '当前稿 · 已保存'))
const currentHint = computed(
  () => props.dirty && (oldKey.value === 'current' || newKey.value === 'current')
)

function versionLabel(item) {
  return `v${item.version} · ${formatDate(item.createTime, true)}`
}

const emptyState = computed(() =>
  props.articleStatus === 'published'
    ? { title: '这篇文章还没有留存快照', desc: '下次发布后就会开始留存。' }
    : { title: '还没有版本快照', desc: '发布文章后会自动留存每一版。' }
)

// ==================== 详情 / diff ====================
const detailCache = new Map()
const diffResult = ref(null)
const diffLoading = ref(false)
const detailError = ref('')
const metaDiff = ref({ title: null, summary: null })
// 请求序号：快速切换时丢弃过期响应
// request sequence: stale detail responses must never overwrite the current selection
let diffSeq = 0

const currentSnapshot = computed(() => ({
  title: props.article?.title || '',
  summary: props.article?.summary || '',
  contentMd: props.article?.contentMd || ''
}))

async function fetchSide(key) {
  if (key === 'current') return currentSnapshot.value
  if (detailCache.has(key)) return detailCache.get(key)
  const res = await blogApi.versionDetail(props.articleId, key)
  if (!res || res.code !== 0) throw new Error(res?.msg || '加载版本详情失败')
  const detail = res.data || {}
  detailCache.set(key, detail)
  return detail
}

function metaSegments(oldText, newText) {
  if ((oldText || '') === (newText || '')) return null
  return (
    inlineDiffSegments(oldText || '', newText || '', {
      maxEditLength: VERSION_WORD_MAX_EDIT
    }) || {
      old: [{ text: oldText || '', changed: true }],
      new: [{ text: newText || '', changed: true }]
    }
  )
}

async function loadDiff() {
  if (!props.modelValue) return
  if (oldKey.value == null || newKey.value == null) return
  if (!versions.value.length) return

  const seq = ++diffSeq
  diffLoading.value = true
  detailError.value = ''
  diffResult.value = null
  metaDiff.value = { title: null, summary: null }
  showAll.value = false
  currentChange.value = -1

  try {
    const [a, b] = await Promise.all([fetchSide(oldKey.value), fetchSide(newKey.value)])
    if (seq !== diffSeq) return

    const sameKey = oldKey.value === newKey.value
    metaDiff.value = {
      title: sameKey ? null : metaSegments(a.title, b.title),
      summary: sameKey ? null : metaSegments(a.summary, b.summary)
    }

    if (sameKey) {
      diffResult.value = {
        tooLarge: false,
        rows: [],
        groups: [],
        stats: { changes: 0, added: 0, removed: 0 },
        wordLevelSimplified: false,
        oldLines: [],
        newLines: []
      }
      return
    }

    // 先让 skeleton 落一帧，再同步计算大文档 diff
    // paint the skeleton first, then compute the (possibly large) diff synchronously
    await nextTick()
    if (seq !== diffSeq) return
    diffResult.value = buildVersionDiff(a.contentMd || '', b.contentMd || '')
  } catch (e) {
    if (seq !== diffSeq) return
    detailError.value = e?.message || '加载版本详情失败'
  } finally {
    if (seq === diffSeq) diffLoading.value = false
  }
}

// ==================== 选择 ====================
function selectOld(item) {
  if (selectDisabled.value) return
  oldKey.value = item.id
}

function swapSides() {
  if (selectDisabled.value) return
  const previousOld = oldKey.value
  oldKey.value = newKey.value
  newKey.value = previousOld
}

const restoreTarget = computed(() => {
  if (oldKey.value === 'current' || oldKey.value == null) return null
  return versions.value.find((item) => item.id === oldKey.value) || null
})

// ==================== 展示模型 ====================
const equalState = computed(() => {
  const result = diffResult.value
  if (!result || result.tooLarge) return false
  return result.stats.changes === 0 && !metaDiff.value.title && !metaDiff.value.summary
})

const equalMessage = computed(() => {
  if (oldKey.value === 'current' || newKey.value === 'current') return '当前稿与此版本内容一致'
  return '两个版本内容一致'
})

const changeGroups = computed(() => diffResult.value?.groups || [])
const isLargeDoc = computed(() => (diffResult.value?.rows.length || 0) > LARGE_DOC_LINES)
const showAll = ref(false)
// 大文档默认只展示改动及其前后 4 行
// large documents default to changes ±4 context lines
const compactActive = computed(() => isLargeDoc.value && !showAll.value)

const displayRows = computed(() => {
  const rows = diffResult.value?.rows || []
  if (!rows.length) return []
  if (!compactActive.value) return rows.map((row, index) => ({ ...row, index }))

  const keep = new Array(rows.length).fill(false)
  rows.forEach((row, index) => {
    if (row.kind === 'eq') return
    const from = Math.max(0, index - COMPACT_CONTEXT_LINES)
    const to = Math.min(rows.length - 1, index + COMPACT_CONTEXT_LINES)
    for (let i = from; i <= to; i++) keep[i] = true
  })

  const output = []
  let gap = 0
  rows.forEach((row, index) => {
    if (keep[index]) {
      if (gap) {
        output.push({ kind: 'gap', count: gap, key: `gap-${index}` })
        gap = 0
      }
      output.push({ ...row, index })
    } else {
      gap++
    }
  })
  if (gap) output.push({ kind: 'gap', count: gap, key: 'gap-end' })
  return output
})

function segmentsText(segments) {
  return (segments || []).map((segment) => segment.text).join('')
}

// ==================== 跳转到改动 ====================
const diffBody = ref(null)
const currentChange = ref(-1)
const navLabel = computed(() => {
  const total = changeGroups.value.length
  if (!total) return '0/0'
  return `${currentChange.value >= 0 ? currentChange.value + 1 : 0}/${total}`
})

function goChange(delta) {
  const total = changeGroups.value.length
  if (!total) return
  let next
  if (currentChange.value < 0) {
    next = delta > 0 ? 0 : total - 1
  } else {
    next = (currentChange.value + delta + total) % total
  }
  scrollToChange(next)
}

async function scrollToChange(index) {
  const group = changeGroups.value[index]
  if (!group) return
  currentChange.value = index

  // 目标行被折叠时先展开全文，再滚动
  // reveal the full document when the target row is currently folded away
  if (compactActive.value && !displayRows.value.some((item) => item.kind !== 'gap' && item.index === group.startRow)) {
    showAll.value = true
  }

  await nextTick()
  const container = diffBody.value
  const row = container?.querySelector(`[data-row-index="${group.startRow}"]`)
  if (!container || !row) return
  container.scrollTo({
    top: Math.max(0, row.offsetTop - container.clientHeight / 3),
    behavior: 'smooth'
  })
}

function onKeydown(event) {
  if (!props.modelValue) return
  if (!event.altKey || event.isComposing) return
  if (event.key !== 'ArrowUp' && event.key !== 'ArrowDown') return
  const active = document.activeElement
  if (
    active?.closest?.('input, textarea, [contenteditable="true"], .el-select, .el-input, .el-dialog__headerbtn')
  ) {
    return
  }
  event.preventDefault()
  goChange(event.key === 'ArrowDown' ? 1 : -1)
}

// ==================== 恢复 ====================
const restoreConfirmVisible = ref(false)
const restoring = ref(false)
// 打开确认框时锁定 dirty 分支，避免“先保存”成功后中途切换成普通确认布局
// freeze the dirty branch when the confirm opens so a successful save cannot
// swap the option list for the plain footer mid-flight
const restoreDirtyMode = ref(false)
const isPublished = computed(() => props.articleStatus === 'published')

const canRestore = computed(
  () =>
    !!restoreTarget.value &&
    !diffLoading.value &&
    !detailError.value &&
    !listError.value &&
    !!diffResult.value &&
    !props.rewritePending &&
    !restoring.value
)

const restoreDisabledReason = computed(() => {
  if (props.rewritePending) return '请先处理完 AI 改写（Alt+Y / Alt+N）'
  if (!restoreTarget.value) return '先在左侧选择要恢复的版本'
  if (diffLoading.value) return '正在加载版本内容'
  if (detailError.value) return '版本内容加载失败，请先重试'
  if (listError.value) return '版本列表加载失败，请先重试'
  return '请先查看版本差异'
})

const footerHint = computed(() => {
  if (props.rewritePending) return '请先处理完 AI 改写（Alt+Y / Alt+N）'
  if (!restoreTarget.value) return '先在左侧选择要恢复的版本'
  return ''
})

function openRestore() {
  if (!canRestore.value) return
  restoreDirtyMode.value = props.dirty
  restoreConfirmVisible.value = true
}

function onRestoreBeforeClose(done) {
  if (restoring.value) return
  done()
}

async function doRestore(mode) {
  if (restoring.value) return
  const target = restoreTarget.value
  if (!target) return

  restoring.value = true
  try {
    if (mode === 'save') {
      if (typeof props.saveCurrent !== 'function') {
        ElMessage.error('当前无法保存，已取消恢复')
        return
      }
      let saved = false
      try {
        saved = await props.saveCurrent()
      } catch {
        saved = false
      }
      if (!saved) {
        ElMessage.warning('保存失败，已取消恢复')
        return
      }
    }

    const res = await blogApi.restoreVersion(props.articleId, target.id)
    if (!res || res.code !== 0) {
      ElMessage.error(res?.msg || '恢复失败')
      return
    }

    detailCache.clear()
    restoreConfirmVisible.value = false
    visible.value = false
    emit('restored', { version: target })
  } catch (e) {
    console.error('[version-history] restore failed', e)
    ElMessage.error('恢复失败')
  } finally {
    restoring.value = false
  }
}

// ==================== 生命周期 ====================
async function loadVersions() {
  listLoading.value = true
  listError.value = ''
  try {
    const res = await blogApi.versions(props.articleId)
    if (!res || res.code !== 0) throw new Error(res?.msg || '加载版本失败')
    versions.value = res.data || []
    if (!versions.value.length) {
      oldKey.value = 'current'
      newKey.value = 'current'
      diffLoading.value = false
      return
    }
    // 默认：最新快照 → 当前稿
    oldKey.value = versions.value[0].id
    newKey.value = 'current'
  } catch (e) {
    listError.value = e?.message || '加载版本失败'
    versions.value = []
    oldKey.value = null
    newKey.value = null
    diffLoading.value = false
  } finally {
    listLoading.value = false
  }
}

function handleOpen() {
  restoreConfirmVisible.value = false
  restoring.value = false
  restoreDirtyMode.value = false
  detailCache.clear()
  diffSeq++
  versions.value = []
  diffResult.value = null
  metaDiff.value = { title: null, summary: null }
  detailError.value = ''
  listError.value = ''
  showAll.value = false
  currentChange.value = -1
  oldKey.value = null
  newKey.value = null
  listLoading.value = true
  diffLoading.value = true
  loadVersions()
}

function closeDialog() {
  if (restoring.value) return
  visible.value = false
}

// 恢复进行中不允许通过右上角 X / Esc 关闭
// block close-by-X/Esc while a restore request is in flight
function onMainBeforeClose(done) {
  if (restoring.value) return
  done()
}

function onClosed() {
  if (props.modelValue) return
  diffSeq++
  detailCache.clear()
  restoreConfirmVisible.value = false
  restoring.value = false
}

watch(
  () => props.modelValue,
  (value) => {
    if (value) handleOpen()
  },
  { immediate: true }
)

watch([oldKey, newKey], () => {
  loadDiff()
})

onMounted(() => {
  narrowQuery = window.matchMedia('(max-width: 900px)')
  syncNarrow(narrowQuery)
  narrowQuery.addEventListener?.('change', syncNarrow)
  window.addEventListener('keydown', onKeydown)
})

onBeforeUnmount(() => {
  narrowQuery?.removeEventListener?.('change', syncNarrow)
  window.removeEventListener('keydown', onKeydown)
  diffSeq++
})
</script>

<style>
/* 弹窗 teleport 到 body，样式必须非 scoped；统一以 vhd- 前缀限定作用域。
   The dialog is teleported to body, so these rules live in a non-scoped block
   and are namespaced with the vhd- prefix. */

.vhd-dialog.el-dialog {
  border-radius: 14px;
  overflow: hidden;
  padding-bottom: 0;
}

.vhd-dialog .el-dialog__header {
  margin-right: 0;
  padding: 16px 20px 10px;
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.vhd-dialog .el-dialog__body {
  padding: 0;
}

.vhd-dialog .el-dialog__footer {
  padding: 0;
  border-top: 1px solid var(--el-border-color-lighter);
}

.vhd-header-title {
  font-size: 16px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.vhd-header-sub {
  margin-top: 4px;
  font-size: 12px;
  line-height: 1.5;
  color: var(--el-text-color-secondary);
}

.vhd-body {
  display: flex;
  height: min(70vh, calc(100vh - 220px));
  min-height: 360px;
  background: var(--el-bg-color);
}

.vhd-body.is-narrow {
  height: calc(100vh - 132px);
  min-height: 0;
}

.vhd-dialog.is-fullscreen .el-dialog__body {
  overflow: hidden;
}

/* ---------- 左侧版本列表 ---------- */
.vhd-list {
  width: 272px;
  flex: 0 0 272px;
  min-width: 0;
  overflow-y: auto;
  border-right: 1px solid var(--el-border-color-light);
  background: var(--el-bg-color);
}

.vhd-list-head {
  position: sticky;
  top: 0;
  z-index: 1;
  padding: 10px 14px 8px;
  font-size: 12px;
  letter-spacing: 0.08em;
  color: var(--el-text-color-secondary);
  background: var(--el-bg-color);
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.vhd-list-loading {
  padding: 14px;
}

.vhd-version-items {
  display: flex;
  flex-direction: column;
  padding: 6px 0 12px;
}

.vhd-version-item {
  position: relative;
  display: flex;
  flex-direction: column;
  gap: 2px;
  width: 100%;
  padding: 8px 12px 8px 14px;
  border: 0;
  border-left: 2px solid transparent;
  background: transparent;
  color: inherit;
  text-align: left;
  cursor: pointer;
}

.vhd-version-item:hover {
  background: var(--el-fill-color-light);
}

.vhd-version-item.is-active {
  border-left-color: var(--el-color-primary);
  background: var(--el-color-primary-light-9);
}

.vhd-version-item:focus-visible {
  outline: 2px solid var(--el-color-primary);
  outline-offset: -2px;
}

.vhd-version-top {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 8px;
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 12px;
  color: var(--el-text-color-regular);
}

.vhd-version-no {
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.vhd-version-time {
  font-size: 11px;
  color: var(--el-text-color-placeholder);
}

.vhd-version-title {
  overflow: hidden;
  font-size: 12.5px;
  line-height: 1.55;
  color: var(--el-text-color-regular);
  text-overflow: ellipsis;
  white-space: nowrap;
}

.vhd-version-latest {
  align-self: flex-start;
  margin-top: 2px;
  font-size: 11px;
  color: var(--el-color-primary);
}

/* ---------- 右侧对比区 ---------- */
.vhd-main {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-width: 0;
}

.vhd-toolbar {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto minmax(0, 1fr);
  gap: 8px;
  align-items: center;
  padding: 10px 14px;
  background: var(--el-bg-color);
  border-bottom: 1px solid var(--el-border-color-light);
}

.vhd-toolbar .vhd-select {
  width: 100%;
  min-width: 0;
}

.vhd-swap {
  font-size: 15px;
  line-height: 1;
}

.vhd-current-hint {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 6px 14px;
  font-size: 12px;
  color: var(--el-color-warning-dark-2);
  background: color-mix(in srgb, var(--el-color-warning) 8%, transparent);
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.vhd-dirty-dot {
  width: 7px;
  height: 7px;
  flex: 0 0 7px;
  border-radius: 50%;
  background: var(--el-color-warning);
}

.vhd-meta {
  padding: 8px 14px;
  font-size: 13px;
  line-height: 1.65;
  background: var(--el-bg-color);
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.vhd-meta-row {
  display: flex;
  gap: 10px;
  align-items: baseline;
}

.vhd-meta-row + .vhd-meta-row {
  margin-top: 4px;
}

.vhd-meta-label {
  flex: 0 0 36px;
  color: var(--el-text-color-secondary);
}

.vhd-meta-values {
  min-width: 0;
  overflow-wrap: anywhere;
  white-space: pre-wrap;
}

.vhd-meta-old {
  color: var(--el-text-color-regular);
}

.vhd-meta-new {
  color: var(--el-text-color-primary);
}

.vhd-meta-arrow {
  margin: 0 6px;
  color: var(--el-text-color-placeholder);
}

.vhd-empty-value {
  font-style: normal;
  color: var(--el-text-color-placeholder);
}

.vhd-stats {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 10px;
  padding: 7px 14px;
  font-size: 12.5px;
  color: var(--el-text-color-regular);
  background: var(--el-bg-color);
  border-bottom: 1px solid var(--el-border-color-light);
}

.vhd-stat-text .is-add {
  font-style: normal;
  color: var(--el-color-success);
}

.vhd-stat-text .is-del {
  font-style: normal;
  color: var(--el-color-danger);
}

.vhd-stat-note {
  font-size: 11.5px;
  color: var(--el-text-color-placeholder);
}

.vhd-stats-spacer {
  flex: 1;
}

.vhd-nav {
  display: inline-flex;
  align-items: center;
  gap: 2px;
}

.vhd-nav-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  padding: 0;
  font-size: 13px;
  color: var(--el-text-color-regular);
  background: var(--el-fill-color-blank);
  border: 1px solid var(--el-border-color);
  border-radius: 6px;
  cursor: pointer;
}

.vhd-nav-btn:hover {
  color: var(--el-color-primary);
  border-color: color-mix(in srgb, var(--el-color-primary) 45%, transparent);
}

.vhd-nav-btn:focus-visible {
  outline: 2px solid var(--el-color-primary);
  outline-offset: 1px;
}

.vhd-nav-count {
  min-width: 36px;
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 11.5px;
  text-align: center;
  color: var(--el-text-color-secondary);
}

.vhd-diff {
  flex: 1;
  min-height: 0;
  overflow: auto;
  background: var(--el-bg-color);
}

.vhd-diff:focus-visible {
  outline: 2px solid color-mix(in srgb, var(--el-color-primary) 45%, transparent);
  outline-offset: -2px;
}

.vhd-rows {
  position: relative;
  padding: 4px 0 24px;
}

.vhd-row {
  display: flex;
  align-items: flex-start;
  min-height: 23px;
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, "PingFang SC", monospace;
  font-size: 13px;
  line-height: 1.7;
}

.vhd-row.is-del {
  background: color-mix(in srgb, var(--el-color-danger) 10%, transparent);
  box-shadow: inset 3px 0 0 color-mix(in srgb, var(--el-color-danger) 40%, transparent);
}

.vhd-row.is-add {
  background: color-mix(in srgb, var(--el-color-success) 12%, transparent);
  box-shadow: inset 3px 0 0 color-mix(in srgb, var(--el-color-success) 40%, transparent);
}

.vhd-gutter {
  flex: 0 0 44px;
  padding-right: 8px;
  font-size: 11.5px;
  line-height: 22px;
  text-align: right;
  color: var(--el-text-color-placeholder);
  user-select: none;
}

.vhd-gutter:first-child {
  padding-left: 6px;
}

.vhd-mark {
  flex: 0 0 18px;
  font-size: 12px;
  line-height: 22px;
  text-align: center;
  color: var(--el-text-color-secondary);
  user-select: none;
}

.vhd-text {
  flex: 1;
  min-width: 0;
  padding-right: 14px;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  color: var(--el-text-color-primary);
}

.vhd-tok-del {
  background: color-mix(in srgb, var(--el-color-danger) 26%, transparent);
  text-decoration: line-through;
}

.vhd-tok-add {
  background: color-mix(in srgb, var(--el-color-success) 28%, transparent);
  text-decoration: underline;
}

.vhd-gap {
  padding: 3px 14px 3px 96px;
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 11.5px;
  color: var(--el-text-color-placeholder);
  background: var(--el-fill-color-lighter);
  border-top: 1px dashed var(--el-border-color-lighter);
  border-bottom: 1px dashed var(--el-border-color-lighter);
}

.vhd-state {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 6px;
  padding: 48px 20px;
  text-align: center;
  color: var(--el-text-color-regular);
}

.vhd-state p {
  margin: 0;
  font-size: 14px;
}

.vhd-state .vhd-state-desc {
  font-size: 12.5px;
  color: var(--el-text-color-placeholder);
}

.vhd-skeleton {
  padding: 16px;
}

.vhd-fallback {
  align-items: stretch;
  text-align: left;
}

.vhd-fallback-block {
  margin-top: 10px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 8px;
  background: var(--el-fill-color-blank);
}

.vhd-fallback-block summary {
  padding: 8px 12px;
  font-size: 12.5px;
  color: var(--el-text-color-regular);
  cursor: pointer;
}

.vhd-fallback-block pre {
  max-height: 40vh;
  margin: 0;
  padding: 10px 12px;
  overflow: auto;
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 12px;
  line-height: 1.7;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
  color: var(--el-text-color-primary);
  border-top: 1px solid var(--el-border-color-lighter);
}

/* ---------- 底部 ---------- */
.vhd-footer {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px;
  padding: 12px 20px;
}

.vhd-footer-hint {
  flex: 1;
  min-width: 0;
  font-size: 12px;
  color: var(--el-text-color-placeholder);
}

.vhd-restore-wrap {
  display: inline-flex;
}

/* ---------- 恢复确认 ---------- */
/* 主弹窗把 body/footer 的 padding 清零了，确认弹窗需要恢复内边距 */
.vhd-restore-dialog .el-dialog__body {
  padding: 20px;
}

.vhd-restore-dialog .el-dialog__footer {
  padding: 12px 20px;
}

.vhd-restore-body {
  display: flex;
  flex-direction: column;
  gap: 8px;
  font-size: 13.5px;
  line-height: 1.7;
  color: var(--el-text-color-regular);
}

.vhd-restore-body p {
  margin: 0;
}

.vhd-restore-warn {
  padding: 8px 10px;
  border-radius: 8px;
  color: var(--el-color-warning-dark-2);
  background: color-mix(in srgb, var(--el-color-warning) 10%, transparent);
}

.vhd-restore-dirty-note {
  margin-top: 6px;
  color: var(--el-text-color-primary);
}

.vhd-restore-options {
  display: flex;
  flex-direction: column;
  gap: 8px;
  margin-top: 4px;
}

.vhd-restore-option {
  display: flex;
  flex-direction: column;
  gap: 2px;
  width: 100%;
  padding: 10px 12px;
  text-align: left;
  background: var(--el-bg-color);
  border: 1px solid var(--el-border-color);
  border-radius: 10px;
  cursor: pointer;
}

.vhd-restore-option:hover:not(:disabled) {
  border-color: color-mix(in srgb, var(--el-color-primary) 45%, transparent);
  background: color-mix(in srgb, var(--el-color-primary) 4%, var(--el-bg-color));
}

.vhd-restore-option:focus-visible {
  outline: 2px solid var(--el-color-primary);
  outline-offset: 1px;
}

.vhd-restore-option:disabled {
  cursor: not-allowed;
  opacity: 0.6;
}

.vhd-restore-option.is-danger:hover:not(:disabled) {
  border-color: color-mix(in srgb, var(--el-color-danger) 55%, transparent);
  background: color-mix(in srgb, var(--el-color-danger) 6%, var(--el-bg-color));
}

.vhd-option-title {
  font-size: 13.5px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.vhd-option-title em {
  margin-left: 4px;
  font-style: normal;
  font-size: 11px;
  color: var(--el-color-primary);
}

.vhd-option-desc {
  font-size: 12px;
  line-height: 1.6;
  color: var(--el-text-color-secondary);
}

.vhd-restore-option.is-cancel {
  align-items: center;
  font-size: 13px;
  color: var(--el-text-color-regular);
}

.vhd-restore-footnote {
  font-size: 12px;
  color: var(--el-text-color-placeholder);
}

.vhd-restoring {
  font-size: 12.5px;
  color: var(--el-color-primary);
}

/* ---------- 暗色（EP 语义变量已适配，仅调 alpha） ---------- */
/* 本项目的主题变量把 --el-color-primary-light-9 / --el-fill-color-blank 固定成浅色，
   暗色下选中项与翻页按钮会出现“白底白字”，这里显式换成低透明度主色/浅填充。 */
/* this app pins light-9 / fill-color-blank to light values, so dark mode needs
   explicit low-alpha fills or the selected row and nav buttons go white-on-white */
html.dark .vhd-version-item.is-active {
  background: color-mix(in srgb, var(--el-color-primary) 18%, transparent);
}

html.dark .vhd-nav-btn {
  color: var(--el-text-color-regular);
  background: var(--el-fill-color-light);
  border-color: var(--el-border-color-light);
}

html.dark .vhd-row.is-del {
  background: color-mix(in srgb, var(--el-color-danger) 16%, transparent);
}

html.dark .vhd-row.is-add {
  background: color-mix(in srgb, var(--el-color-success) 18%, transparent);
}

html.dark .vhd-tok-del {
  background: color-mix(in srgb, var(--el-color-danger) 34%, transparent);
}

html.dark .vhd-tok-add {
  background: color-mix(in srgb, var(--el-color-success) 36%, transparent);
}

/* ---------- ≤900px 全屏：隐藏左列，选择器全宽 ---------- */
@media (max-width: 900px) {
  .vhd-dialog.el-dialog {
    border-radius: 0;
  }

  .vhd-gutter {
    flex-basis: 34px;
    padding-right: 5px;
  }

  .vhd-gutter:first-child {
    padding-left: 4px;
  }

  .vhd-mark {
    flex-basis: 14px;
  }

  .vhd-footer {
    padding: 10px 14px;
  }

  .vhd-footer-hint {
    flex-basis: 100%;
  }

  .vhd-meta-label {
    flex-basis: 30px;
  }
}
</style>
