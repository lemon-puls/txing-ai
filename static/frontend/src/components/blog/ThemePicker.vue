<template>
  <div class="theme-picker">
    <el-popover
      v-model:visible="open"
      placement="bottom-start"
      :width="330"
      trigger="click"
      popper-class="theme-picker-popper"
      @show="onShow"
      @hide="onHide"
    >
      <template #reference>
        <span class="tp-trigger-wrap">
          <button
            ref="triggerRef"
            type="button"
            class="tp-trigger"
            aria-haspopup="listbox"
            :aria-expanded="open ? 'true' : 'false'"
          >
          <span v-if="kind === 'article'" class="tp-swatch" :style="{ background: selected?.dot || 'transparent' }" />
          <span v-else class="tp-swatch is-code" aria-hidden="true">
            <i /><i /><i />
          </span>
          <span class="tp-label" :class="{ 'is-placeholder': !selected }" :title="selected?.name || ''">{{ selected?.name || placeholder }}</span>
            <el-icon class="tp-caret" :size="12"><ArrowDown /></el-icon>
          </button>
        </span>
      </template>

      <div class="tp-panel">
        <div v-if="kind === 'code'" class="tp-preview">
          <div ref="previewRef" class="tp-preview-box">
            <pre class="hljs"><code><span class="hljs-keyword">const</span> <span class="hljs-title function_">hello</span> <span class="hljs-operator">=</span> <span class="hljs-params">(name)</span> <span class="hljs-operator">=&gt;</span> <span class="hljs-string">`Hello, ${name}`</span><br><span class="hljs-comment">// 代码高亮预览</span></code></pre>
          </div>
          <span class="tp-preview-name">{{ previewName }}</span>
        </div>

        <el-input
          v-model="search"
          size="small"
          clearable
          placeholder="搜索主题"
          class="tp-search"
        />

        <div ref="listRef" class="tp-list" role="listbox" tabindex="0" @keydown="onKeydown">
          <template v-for="group in filteredGroups" :key="group.label || 'all'">
            <div v-if="group.label" class="tp-group-label">{{ group.label }}</div>
            <button
              v-for="option in group.options"
              :key="option.key"
              type="button"
              class="tp-option"
              :class="{ 'is-active': activeKey === option.key, 'is-selected': modelValue === option.key }"
              role="option"
              :aria-selected="modelValue === option.key ? 'true' : 'false'"
              @mouseenter="onHover(option)"
              @click="choose(option.key)"
            >
              <span
                v-if="kind === 'article'"
                class="tp-dot"
                :style="{ background: option.dot || 'var(--el-color-primary)' }"
              />
              <span class="tp-option-name">{{ option.name }}</span>
              <el-icon v-if="modelValue === option.key" class="tp-check" :size="14"><Select /></el-icon>
            </button>
          </template>

          <button
            v-if="allowEmpty"
            type="button"
            class="tp-option tp-option-empty"
            :class="{ 'is-selected': modelValue === '' }"
            @click="choose('')"
          >
            <span v-if="kind === 'article'" class="tp-dot is-empty" />
            <span class="tp-option-name">{{ emptyLabel }}</span>
            <el-icon v-if="modelValue === ''" class="tp-check" :size="14"><Select /></el-icon>
          </button>

          <p v-if="!hasOptions" class="tp-empty">没有匹配的主题</p>
        </div>
      </div>
    </el-popover>

    <component :is="'style'" v-if="previewCss" v-html="previewCss" />
  </div>
</template>

<script setup>
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { ArrowDown, Select } from '@element-plus/icons-vue'
import { loadCodeThemeCSS } from '@/utils/blogThemes'

defineOptions({ name: 'ThemePicker' })

const props = defineProps({
  modelValue: { type: String, default: '' },
  // article：正文主题（彩色圆点）；code：代码高亮（带实时代码预览）
  kind: { type: String, default: 'article' },
  groups: { type: Array, default: () => [] },
  allowEmpty: { type: Boolean, default: false },
  emptyLabel: { type: String, default: '跟随正文主题' },
  placeholder: { type: String, default: '选择主题' }
})
const emit = defineEmits(['update:modelValue', 'change'])

const open = ref(false)
const triggerRef = ref(null)
const search = ref('')
const activeKey = ref('')
const listRef = ref(null)
const previewRef = ref(null)
const previewCss = ref('')
const previewName = ref('')
let previewSeq = 0

const flatOptions = computed(() => props.groups.flatMap((group) => group.options))
const selected = computed(() => flatOptions.value.find((option) => option.key === props.modelValue))

const filteredGroups = computed(() => {
  const kw = search.value.trim().toLowerCase()
  if (!kw) return props.groups
  return props.groups
    .map((group) => ({
      label: group.label,
      options: group.options.filter(
        (option) =>
          option.name.toLowerCase().includes(kw) || option.key.toLowerCase().includes(kw)
      )
    }))
    .filter((group) => group.options.length)
})

const hasOptions = computed(() => filteredGroups.value.some((group) => group.options.length))

const visibleKeys = computed(() => filteredGroups.value.flatMap((group) => group.options.map((o) => o.key)))

function choose(key) {
  emit('update:modelValue', key)
  emit('change', key)
  open.value = false
}

function onHover(option) {
  activeKey.value = option.key
  if (props.kind === 'code') updateCodePreview(option.key, option.name)
}

function onKeydown(event) {
  const keys = visibleKeys.value
  if (!keys.length) return
  const current = keys.indexOf(activeKey.value)
  if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
    event.preventDefault()
    const delta = event.key === 'ArrowDown' ? 1 : -1
    const next = current < 0 ? 0 : (current + delta + keys.length) % keys.length
    activeKey.value = keys[next]
    const option = flatOptions.value.find((o) => o.key === keys[next])
    if (option) onHover(option)
    nextTick(() => {
      listRef.value?.querySelector('.tp-option.is-active')?.scrollIntoView({ block: 'nearest' })
    })
    return
  }
  if (event.key === 'Enter') {
    event.preventDefault()
    if (activeKey.value) choose(activeKey.value)
    return
  }
  if (event.key === 'Escape') {
    event.preventDefault()
    open.value = false
  }
}

async function updateCodePreview(key, name) {
  if (props.kind !== 'code' || !key) {
    previewCss.value = ''
    previewName.value = ''
    return
  }
  const seq = ++previewSeq
  const css = await loadCodeThemeCSS(key)
  if (seq !== previewSeq) return
  // 弹层被 teleport 到 body，作用域根不能用 .theme-picker 祖先，直接限定预览框
  previewCss.value = css ? `@scope (.tp-preview-box) {\n${css}\n}` : ''
  previewName.value = name || key
}

async function onShow() {
  search.value = ''
  activeKey.value = props.modelValue || visibleKeys.value[0] || ''
  await nextTick()
  listRef.value?.focus()
  if (props.kind === 'code') {
    const option = flatOptions.value.find((o) => o.key === props.modelValue)
    if (option) {
      updateCodePreview(option.key, option.name)
    } else {
      previewCss.value = ''
      previewName.value = props.emptyLabel
    }
  }
}

function onHide() {
  search.value = ''
  // 关闭后焦点归还触发器（EP 会给 trigger 加自己的 class，aria 需要手动补）
  triggerRef.value?.setAttribute('aria-expanded', 'false')
  triggerRef.value?.focus?.()
}

onMounted(() => {
  triggerRef.value?.setAttribute('aria-haspopup', 'listbox')
  triggerRef.value?.setAttribute('aria-expanded', 'false')
})

watch(open, (value) => {
  triggerRef.value?.setAttribute('aria-expanded', value ? 'true' : 'false')
})

watch(
  () => props.modelValue,
  (key) => {
    if (props.kind === 'code') {
      const option = flatOptions.value.find((o) => o.key === key)
      if (option) updateCodePreview(key, option.name)
      else {
        previewCss.value = ''
        previewName.value = props.emptyLabel
      }
    }
  }
)

onBeforeUnmount(() => {
  previewSeq += 1
})
</script>

<style scoped>
.theme-picker {
  width: 100%;
}

.tp-trigger-wrap {
  display: block;
  width: 100%;
}

.tp-trigger {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  padding: 5px 11px;
  border: 1px solid var(--el-border-color);
  border-radius: 8px;
  background: var(--el-bg-color);
  color: var(--el-text-color-regular);
  font-size: 14px;
  text-align: left;
  cursor: pointer;
  transition: border-color 0.2s ease, box-shadow 0.2s ease;
}

.tp-trigger:hover,
.tp-trigger[aria-expanded='true'] {
  border-color: var(--el-color-primary);
}

.tp-trigger[aria-expanded='true'] {
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--el-color-primary) 12%, transparent);
}

.tp-swatch {
  width: 14px;
  height: 14px;
  flex-shrink: 0;
  border-radius: 50%;
  border: 1px solid var(--el-border-color-lighter);
  background: var(--el-fill-color-light);
}

.tp-swatch.is-code {
  display: inline-flex;
  flex-direction: column;
  justify-content: center;
  gap: 2px;
  padding: 0 3px;
  border-radius: 4px;
}

.tp-swatch.is-code i {
  display: block;
  height: 2px;
  border-radius: 2px;
  background: var(--el-text-color-secondary);
}

.tp-swatch.is-code i:nth-child(2) {
  width: 60%;
}

.tp-label {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.tp-label.is-placeholder {
  color: var(--el-text-color-placeholder);
}

.tp-caret {
  color: var(--el-text-color-placeholder);
}

.tp-panel {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.tp-preview {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.tp-preview-box {
  border-radius: 8px;
  overflow: hidden;
  border: 1px solid var(--el-border-color-lighter);
}

.tp-preview-box pre {
  margin: 0;
  padding: 10px 12px;
  font-family: 'JetBrains Mono', Consolas, monospace;
  font-size: 11.5px;
  line-height: 1.6;
  overflow-x: auto;
}

.tp-preview-name {
  font-size: 11px;
  color: var(--el-text-color-placeholder);
  text-align: right;
}

.tp-search {
  flex-shrink: 0;
}

.tp-list {
  max-height: 260px;
  overflow-y: auto;
  outline: none;
}

.tp-list:focus-visible {
  box-shadow: 0 0 0 2px color-mix(in srgb, var(--el-color-primary) 20%, transparent);
  border-radius: 8px;
}

.tp-group-label {
  padding: 6px 8px 2px;
  font-size: 11px;
  color: var(--el-text-color-placeholder);
}

.tp-option {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  padding: 6px 8px;
  border: none;
  border-radius: 8px;
  background: transparent;
  color: var(--el-text-color-regular);
  font-size: 13px;
  text-align: left;
  cursor: pointer;
}

.tp-option.is-active {
  background: var(--el-fill-color-light);
}

.tp-option.is-selected {
  color: var(--el-color-primary);
  font-weight: 600;
}

.tp-dot {
  width: 10px;
  height: 10px;
  flex-shrink: 0;
  border-radius: 50%;
  border: 1px solid color-mix(in srgb, var(--el-text-color-primary) 12%, transparent);
}

.tp-dot.is-empty {
  background: transparent;
  border-style: dashed;
  border-color: var(--el-text-color-placeholder);
}

.tp-option-name {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.tp-option-empty {
  margin-top: 4px;
  border-top: 1px solid var(--el-border-color-extra-light);
  border-radius: 0;
}

.tp-check {
  color: var(--el-color-primary);
}

.tp-empty {
  margin: 12px 0;
  text-align: center;
  font-size: 12px;
  color: var(--el-text-color-placeholder);
}
</style>
