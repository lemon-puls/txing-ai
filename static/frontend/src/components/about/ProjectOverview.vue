<template>
  <!-- 项目总览弹窗：一屏速览全部项目，点击卡片进入完整案例 -->
  <!-- Project overview dialog: scan all projects in one view and jump into full case studies -->
  <teleport to="body">
    <transition name="po-fade">
      <div
        v-if="visible"
        class="po-overlay"
        role="dialog"
        aria-modal="true"
        aria-label="项目总览"
        @click.self="close"
      >
        <div ref="panelRef" class="po-panel" tabindex="-1">
          <header class="po-header">
            <div class="po-header-copy">
              <h2 class="po-title">项目总览</h2>
              <p class="po-subtitle">快速浏览全部项目与核心亮点，点击任意项目查看完整案例</p>
            </div>
            <div class="po-header-side">
              <div class="po-stats" aria-label="项目概览数据">
                <div v-for="s in stats" :key="s.label" class="po-stat">
                  <strong>{{ s.value }}</strong>
                  <span>{{ s.label }}</span>
                </div>
              </div>
              <button type="button" class="po-close" aria-label="关闭项目总览" @click="close">
                <el-icon><Close /></el-icon>
              </button>
            </div>
          </header>

          <section class="po-controls" aria-label="项目筛选">
            <div class="po-controls-row">
              <div class="po-segments" role="tablist" aria-label="项目类型">
                <button
                  v-for="opt in categoryOptions"
                  :key="opt.value"
                  type="button"
                  role="tab"
                  :aria-selected="category === opt.value"
                  class="po-segment"
                  :class="{ active: category === opt.value }"
                  @click="category = opt.value"
                >
                  {{ opt.label }}
                  <span class="po-segment-count">{{ countByCategory(opt.value) }}</span>
                </button>
              </div>
              <label class="po-search">
                <el-icon class="po-search-icon"><Search /></el-icon>
                <input
                  v-model="keyword"
                  type="search"
                  class="po-search-input"
                  placeholder="搜索项目、技术栈或亮点…"
                  aria-label="搜索项目"
                />
                <button
                  v-if="keyword"
                  type="button"
                  class="po-search-clear"
                  aria-label="清空搜索"
                  @click.prevent="keyword = ''"
                >
                  <el-icon><Close /></el-icon>
                </button>
              </label>
            </div>
            <div v-if="techFacets.length" class="po-tech-row">
              <span class="po-tech-label">技术栈</span>
              <div class="po-tech-chips" role="group" aria-label="按技术栈筛选">
                <button
                  type="button"
                  class="po-tech-chip"
                  :class="{ active: !activeTech }"
                  @click="activeTech = ''"
                >
                  全部
                </button>
                <button
                  v-for="t in techFacets"
                  :key="t.key"
                  type="button"
                  class="po-tech-chip"
                  :class="{ active: activeTech === t.key }"
                  @click="activeTech = activeTech === t.key ? '' : t.key"
                >
                  {{ t.label }}<em>{{ t.count }}</em>
                </button>
              </div>
            </div>
          </section>

          <div class="po-content">
            <section v-if="filteredProjects.length" class="po-grid" aria-live="polite">
              <article
                v-for="p in filteredProjects"
                :key="p.id"
                class="po-card"
                role="button"
                tabindex="0"
                :aria-label="`查看 ${p.name} 完整案例`"
                @click="selectProject(p)"
                @keydown.enter.prevent="selectProject(p)"
                @keydown.space.prevent="selectProject(p)"
              >
                <div class="po-card-thumb">
                  <el-icon class="po-thumb-icon"><component :is="p.icon" /></el-icon>
                  <img
                    v-if="coverOf(p)"
                    :src="coverOf(p)"
                    alt=""
                    loading="lazy"
                    @error="onCoverError"
                  />
                  <span class="po-card-index">{{ String(p.overviewIndex).padStart(2, '0') }}</span>
                </div>
                <div class="po-card-main">
                  <div class="po-card-meta">
                    <span class="po-card-badge">{{ p.badge }}</span>
                    <span
                      class="po-card-cat"
                      :class="p.category === 'company' ? 'is-company' : 'is-personal'"
                    >
                      <i></i>{{ p.category === 'company' ? '企业项目' : '个人作品' }}
                    </span>
                  </div>
                  <h3 class="po-card-title" :title="p.name">{{ p.name }}</h3>
                  <p class="po-card-desc" :title="p.desc">{{ p.desc }}</p>
                  <div class="po-card-foot">
                    <span
                      v-if="p.features && p.features.length"
                      class="po-card-highlight"
                      :title="p.features.map((f) => f.title).join(' / ')"
                    >
                      <i>{{ p.features[0].icon }}</i>
                      <span>{{ p.features[0].title }}</span>
                      <em v-if="p.features.length > 1">+{{ p.features.length - 1 }}</em>
                    </span>
                    <span class="po-card-go">
                      查看详情
                      <el-icon><ArrowRight /></el-icon>
                    </span>
                  </div>
                </div>
              </article>
            </section>

            <div v-else class="po-empty">
              <div class="po-empty-icon">
                <el-icon><Search /></el-icon>
              </div>
              <p class="po-empty-title">没有匹配的项目</p>
              <p class="po-empty-desc">换个关键词，或清空当前的筛选条件</p>
              <button type="button" class="po-empty-btn" @click="clearFilters">清空筛选条件</button>
            </div>
          </div>
        </div>
      </div>
    </transition>
  </teleport>
</template>

<script setup>
import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { ArrowRight, Close, Search } from '@element-plus/icons-vue'

const props = defineProps({
  visible: { type: Boolean, default: false },
  projects: { type: Array, default: () => [] }
})
const emit = defineEmits(['update:visible', 'select'])

const panelRef = ref(null)
const keyword = ref('')
const category = ref('all')
const activeTech = ref('')

const categoryOptions = [
  { value: 'all', label: '全部' },
  { value: 'company', label: '企业项目' },
  { value: 'personal', label: '个人作品' }
]

// 稳定的作品集序号：按完整列表排序编号，筛选后仍保留 01/11 的定位
// Stable portfolio index: numbered from the full list so filters keep the 01/11 position
const indexedProjects = computed(() =>
  props.projects.map((p, i) => ({ ...p, overviewIndex: i + 1 }))
)

const stats = computed(() => {
  const list = props.projects
  return [
    { value: list.length, label: '代表项目' },
    { value: list.filter((p) => (p.category || 'company') === 'company').length, label: '企业项目' },
    { value: list.filter((p) => p.category === 'personal').length, label: '个人作品' },
    { value: list.reduce((n, p) => n + (p.features?.length || 0), 0), label: '核心亮点' }
  ]
})

const countByCategory = (value) =>
  value === 'all'
    ? props.projects.length
    : props.projects.filter((p) => (p.category || 'company') === value).length

// 技术栈归并：按名称首段聚类（"Java 17" / "Java / Netty" → Java），展示名取出现最多的写法
// Tech normalization: cluster by the first segment ("Java 17" / "Java / Netty" → Java); display the most common form
const techKeyOf = (name) => {
  const raw = String(name || '').trim()
  if (!raw) return ''
  return raw.split('/')[0].trim().replace(/\s+v?\d+(\.\d+)*$/i, '') || raw
}

const projectTechKeys = computed(() => {
  const map = new Map()
  props.projects.forEach((p) => {
    const keys = new Set()
    ;(p.techStack || []).forEach((t) => {
      const key = techKeyOf(t.name)
      if (key) keys.add(key)
    })
    map.set(p.id, keys)
  })
  return map
})

const techFacets = computed(() => {
  const groups = new Map()
  props.projects.forEach((p) => {
    ;(p.techStack || []).forEach((t) => {
      const key = techKeyOf(t.name)
      if (!key) return
      const raw = String(t.name || '').trim()
      let g = groups.get(key)
      if (!g) {
        g = { key, count: 0, names: new Map() }
        groups.set(key, g)
      }
      g.count++
      g.names.set(raw, (g.names.get(raw) || 0) + 1)
    })
  })
  return [...groups.values()]
    .map((g) => {
      const [label] = [...g.names.entries()].sort(
        (a, b) => b[1] - a[1] || a[0].length - b[0].length || a[0].localeCompare(b[0])
      )[0]
      return { key: g.key, label, count: g.count }
    })
    .sort((a, b) => b.count - a.count || a.label.localeCompare(b.label, 'zh-Hans-CN'))
    .slice(0, 10)
})

const filteredProjects = computed(() => {
  const kw = keyword.value.trim().toLowerCase()
  const tech = activeTech.value
  return indexedProjects.value.filter((p) => {
    if (category.value !== 'all' && (p.category || 'company') !== category.value) return false
    if (tech && !projectTechKeys.value.get(p.id)?.has(tech)) return false
    if (!kw) return true
    const haystack = [
      p.name,
      p.desc,
      p.badge,
      ...(p.tags || []),
      ...(p.techStack || []).map((t) => t.name),
      ...(p.highlights || []),
      ...(p.features || []).flatMap((f) => [f.title, f.desc])
    ]
      .join('\n')
      .toLowerCase()
    return haystack.includes(kw)
  })
})

const coverOf = (p) => {
  const list = [...(p.coverMedia || []), ...(p.media || [])]
  return list.find((m) => (m.type || 'image') === 'image' && m.url)?.url || ''
}

// 封面加载失败（如签名过期）时隐藏图片，露出垫底图标
// Hide a failed cover (e.g. expired signature) to reveal the fallback icon
const onCoverError = (e) => {
  e.target.style.display = 'none'
}

const clearFilters = () => {
  keyword.value = ''
  category.value = 'all'
  activeTech.value = ''
}

const close = () => emit('update:visible', false)
const selectProject = (p) => {
  emit('update:visible', false)
  emit('select', p.id)
}

const onKeydown = (e) => {
  if (e.key === 'Escape') {
    e.stopPropagation()
    close()
  }
}

watch(
  () => props.visible,
  async (v) => {
    if (v) {
      clearFilters()
      document.body.style.overflow = 'hidden'
      window.addEventListener('keydown', onKeydown)
      await nextTick()
      panelRef.value?.focus()
    } else {
      window.removeEventListener('keydown', onKeydown)
      document.body.style.overflow = ''
    }
  }
)

onBeforeUnmount(() => {
  window.removeEventListener('keydown', onKeydown)
  if (props.visible) document.body.style.overflow = ''
})
</script>

<style scoped lang="scss">
// 使用 Element Plus 主题变量，与关于作者页的明暗主题和卡片风格保持一致
// Follow Element Plus theme variables so the dialog matches the about page in both themes
.po-overlay {
  position: fixed;
  inset: 0;
  z-index: 3050;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px;
  background: rgba(15, 23, 42, 0.48);
  backdrop-filter: blur(4px);
  font-family: 'Inter', -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
}

.po-panel {
  position: relative;
  display: flex;
  flex-direction: column;
  width: min(1160px, 100%);
  max-height: min(88vh, 840px);
  overflow: hidden;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 24px;
  background: var(--el-bg-color);
  box-shadow: 0 24px 70px rgba(15, 23, 42, 0.26);
  color: var(--el-text-color-primary);
  outline: none;
  animation: po-pop 0.24s cubic-bezier(0.2, 0.7, 0.2, 1) backwards;
}

.po-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px 20px;
  flex-shrink: 0;
  padding: 22px 28px 14px;
}

.po-header-copy {
  min-width: 0;
}

.po-title {
  margin: 0;
  font-size: 22px;
  font-weight: 800;
  line-height: 1.3;
  letter-spacing: -0.01em;
  background: linear-gradient(135deg, var(--el-text-color-primary), var(--el-color-primary));
  -webkit-background-clip: text;
  background-clip: text;
  -webkit-text-fill-color: transparent;
}

.po-subtitle {
  margin: 5px 0 0;
  font-size: 13px;
  line-height: 1.5;
  color: var(--el-text-color-secondary);
}

.po-header-side {
  display: flex;
  align-items: center;
  gap: 18px;
  flex-shrink: 0;
}

.po-stats {
  display: flex;
  align-items: center;
  gap: 16px;
}

.po-stat {
  position: relative;
  display: flex;
  align-items: baseline;
  gap: 4px;
  white-space: nowrap;

  & + &::before {
    content: '';
    position: absolute;
    left: -8px;
    top: 50%;
    width: 1px;
    height: 13px;
    background: var(--el-border-color-lighter);
    transform: translateY(-50%);
  }

  strong {
    font-size: 17px;
    font-weight: 700;
    line-height: 1;
    color: var(--el-color-primary);
    font-variant-numeric: tabular-nums;
  }

  span {
    font-size: 12px;
    color: var(--el-text-color-secondary);
  }
}

.po-close {
  display: grid;
  place-items: center;
  width: 34px;
  height: 34px;
  flex-shrink: 0;
  border: 1px solid var(--el-border-color);
  border-radius: 50%;
  background: var(--el-bg-color);
  color: var(--el-text-color-secondary);
  font-size: 15px;
  cursor: pointer;
  transition: color 0.2s, border-color 0.2s, background 0.2s;

  &:hover {
    color: var(--el-color-primary);
    border-color: var(--el-color-primary-light-5);
    background: var(--el-color-primary-light-9);
  }
}

.po-controls {
  flex-shrink: 0;
  padding: 0 28px 14px;
}

.po-controls-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 10px 12px;
}

.po-segments {
  display: inline-flex;
  gap: 2px;
  padding: 3px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 999px;
  background: var(--el-fill-color-lighter);
}

.po-segment {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 5px 12px;
  border: none;
  border-radius: 999px;
  background: transparent;
  color: var(--el-text-color-regular);
  font-family: inherit;
  font-size: 13px;
  font-weight: 500;
  white-space: nowrap;
  cursor: pointer;
  transition: color 0.2s, background 0.2s, box-shadow 0.2s;

  &:hover {
    color: var(--el-color-primary);
  }

  &.active {
    background: linear-gradient(135deg, var(--el-color-primary), var(--el-color-primary-light-3));
    color: #fff;
    box-shadow: 0 4px 12px rgba(43, 94, 255, 0.28);
  }
}

.po-segment-count {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 17px;
  height: 17px;
  padding: 0 4px;
  border-radius: 999px;
  background: var(--el-fill-color);
  color: var(--el-text-color-secondary);
  font-size: 11px;
  font-variant-numeric: tabular-nums;

  .po-segment.active & {
    background: rgba(255, 255, 255, 0.25);
    color: #fff;
  }
}

.po-search {
  display: flex;
  align-items: center;
  gap: 6px;
  width: 240px;
  height: 34px;
  padding: 0 10px 0 12px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 999px;
  background: var(--el-bg-color);
  transition: border-color 0.2s, box-shadow 0.2s;

  &:focus-within {
    border-color: var(--el-color-primary-light-5);
    box-shadow: 0 0 0 3px var(--el-color-primary-light-9);
  }
}

.po-search-icon {
  flex-shrink: 0;
  font-size: 14px;
  color: var(--el-text-color-placeholder);
}

.po-search-input {
  flex: 1;
  min-width: 0;
  border: none;
  outline: none;
  background: transparent;
  color: var(--el-text-color-primary);
  font-family: inherit;
  font-size: 13px;

  &::placeholder {
    color: var(--el-text-color-placeholder);
  }

  &::-webkit-search-cancel-button {
    display: none;
  }
}

.po-search-clear {
  display: grid;
  place-items: center;
  width: 18px;
  height: 18px;
  flex-shrink: 0;
  border: none;
  border-radius: 50%;
  background: var(--el-fill-color);
  color: var(--el-text-color-secondary);
  font-size: 10px;
  cursor: pointer;

  &:hover {
    background: var(--el-fill-color-dark);
  }
}

.po-tech-row {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 10px;
}

.po-tech-label {
  flex-shrink: 0;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.po-tech-chips {
  display: flex;
  gap: 6px;
  min-width: 0;
  overflow-x: auto;
  padding-bottom: 1px;
  scrollbar-width: none;

  &::-webkit-scrollbar {
    display: none;
  }
}

.po-tech-chip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  flex-shrink: 0;
  padding: 3px 9px;
  border: 1px solid transparent;
  border-radius: 999px;
  background: var(--el-fill-color-lighter);
  color: var(--el-text-color-regular);
  font-family: inherit;
  font-size: 12px;
  line-height: 1.5;
  white-space: nowrap;
  cursor: pointer;
  transition: color 0.2s, background 0.2s, border-color 0.2s;

  em {
    font-style: normal;
    font-size: 10.5px;
    color: var(--el-text-color-placeholder);
    font-variant-numeric: tabular-nums;
  }

  &:hover {
    color: var(--el-color-primary);
    background: var(--el-color-primary-light-9);
  }

  &.active {
    color: var(--el-color-primary);
    background: var(--el-color-primary-light-9);
    border-color: var(--el-color-primary-light-5);

    em {
      color: var(--el-color-primary-light-3);
    }
  }
}

.po-content {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  overscroll-behavior: contain;
  padding: 2px 28px 24px;
  scrollbar-width: thin;
  scrollbar-color: var(--el-border-color) transparent;
}

.po-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 12px;
}

.po-card {
  display: flex;
  gap: 12px;
  min-width: 0;
  padding: 10px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 14px;
  background: var(--el-fill-color-lighter);
  cursor: pointer;
  outline: none;
  transition: background 0.22s, border-color 0.22s, box-shadow 0.22s, transform 0.22s;

  &:hover,
  &:focus-visible {
    background: var(--el-bg-color);
    border-color: var(--el-color-primary-light-5);
    box-shadow: 0 8px 22px rgba(43, 94, 255, 0.12);
    transform: translateY(-2px);

    .po-card-go {
      color: var(--el-color-primary);

      .el-icon {
        transform: translateX(2px);
      }
    }
  }

  &:focus-visible {
    box-shadow: 0 0 0 3px var(--el-color-primary-light-9), 0 8px 22px rgba(43, 94, 255, 0.12);
  }
}

.po-card-thumb {
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
  align-self: stretch;
  flex-shrink: 0;
  width: 100px;
  min-height: 96px;
  overflow: hidden;
  border-radius: 10px;
  background: linear-gradient(135deg, var(--el-color-primary-light-8), var(--el-color-primary-light-9));
  color: var(--el-color-primary);

  .po-thumb-icon {
    font-size: 26px;
  }

  img {
    position: absolute;
    inset: 0;
    z-index: 1;
    width: 100%;
    height: 100%;
    object-fit: cover;
    object-position: center top;
  }
}

.po-card-index {
  position: absolute;
  left: 6px;
  bottom: 6px;
  z-index: 2;
  padding: 1px 5px;
  border-radius: 5px;
  background: rgba(15, 23, 42, 0.55);
  backdrop-filter: blur(4px);
  color: #fff;
  font-size: 10px;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
  line-height: 1.5;
}

.po-card-main {
  display: flex;
  flex: 1;
  flex-direction: column;
  justify-content: center;
  gap: 3px;
  min-width: 0;
}

.po-card-meta {
  display: flex;
  align-items: center;
  gap: 7px;
  min-width: 0;
}

.po-card-badge {
  max-width: 120px;
  overflow: hidden;
  padding: 1px 6px;
  border-radius: 5px;
  background: var(--el-color-primary-light-9);
  color: var(--el-color-primary);
  font-size: 11px;
  font-weight: 600;
  line-height: 1.6;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.po-card-cat {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  color: var(--el-text-color-secondary);
  font-size: 11px;
  white-space: nowrap;

  i {
    width: 5px;
    height: 5px;
    border-radius: 50%;
    background: var(--el-color-primary);
  }

  &.is-personal i {
    background: #8b5cf6;
  }
}

.po-card-title {
  margin: 0;
  overflow: hidden;
  color: var(--el-text-color-primary);
  font-size: 14.5px;
  font-weight: 700;
  line-height: 1.4;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.po-card-desc {
  display: -webkit-box;
  margin: 0;
  overflow: hidden;
  color: var(--el-text-color-secondary);
  font-size: 12px;
  line-height: 1.5;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
}

.po-card-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  min-width: 0;
  margin-top: 3px;
}

.po-card-highlight {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  min-width: 0;
  flex: 0 1 auto;
  padding: 1px 6px;
  border-radius: 6px;
  background: var(--el-color-primary-light-9);
  color: var(--el-color-primary);
  font-size: 11px;
  font-weight: 500;
  line-height: 1.6;

  i {
    flex-shrink: 0;
    font-style: normal;
    font-size: 11px;
    line-height: 1;
  }

  span {
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
  }

  em {
    flex-shrink: 0;
    font-style: normal;
    font-size: 10px;
    color: var(--el-color-primary-light-3);
  }
}

.po-card-go {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  flex-shrink: 0;
  color: var(--el-text-color-placeholder);
  font-size: 11.5px;
  font-weight: 500;
  white-space: nowrap;
  transition: color 0.2s;

  .el-icon {
    font-size: 12px;
    transition: transform 0.2s;
  }
}

.po-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 46px 16px 56px;
  text-align: center;
}

.po-empty-icon {
  display: grid;
  place-items: center;
  width: 48px;
  height: 48px;
  margin-bottom: 12px;
  border-radius: 50%;
  background: var(--el-fill-color-lighter);
  color: var(--el-text-color-placeholder);
  font-size: 20px;
}

.po-empty-title {
  margin: 0 0 4px;
  color: var(--el-text-color-primary);
  font-size: 15px;
  font-weight: 600;
}

.po-empty-desc {
  margin: 0 0 14px;
  color: var(--el-text-color-secondary);
  font-size: 12.5px;
}

.po-empty-btn {
  padding: 6px 16px;
  border: 1px solid var(--el-color-primary-light-5);
  border-radius: 999px;
  background: var(--el-color-primary-light-9);
  color: var(--el-color-primary);
  font-family: inherit;
  font-size: 12.5px;
  cursor: pointer;
  transition: background 0.2s, border-color 0.2s;

  &:hover {
    background: var(--el-color-primary-light-8);
    border-color: var(--el-color-primary-light-3);
  }
}

.po-overlay :focus-visible {
  outline: 2px solid var(--el-color-primary-light-3);
  outline-offset: 2px;
}

.po-overlay .po-search-input:focus-visible,
.po-overlay .po-panel:focus,
.po-overlay .po-panel:focus-visible {
  outline: none;
}

@keyframes po-pop {
  from {
    opacity: 0;
    transform: translateY(10px) scale(0.985);
  }
  to {
    opacity: 1;
    transform: translateY(0) scale(1);
  }
}

.po-fade-enter-active,
.po-fade-leave-active {
  transition: opacity 0.2s ease;
}

.po-fade-enter-from,
.po-fade-leave-to {
  opacity: 0;
}

@media (max-width: 1120px) {
  .po-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 760px) {
  .po-overlay {
    padding: 12px;
  }

  .po-panel {
    max-height: 92vh;
    border-radius: 18px;
  }

  .po-header {
    padding: 16px 16px 10px;
  }

  .po-header-copy {
    padding-right: 40px;
  }

  .po-close {
    position: absolute;
    top: 14px;
    right: 14px;
  }

  .po-header-side {
    width: 100%;
  }

  .po-stats {
    gap: 12px;
    flex-wrap: wrap;
  }

  .po-stat {
    & + &::before {
      display: none;
    }
  }

  .po-controls {
    padding: 0 16px 10px;
  }

  .po-controls-row {
    align-items: stretch;
    flex-direction: column;
    gap: 8px;
  }

  .po-segments {
    align-self: flex-start;
  }

  .po-search {
    width: 100%;
  }

  .po-content {
    padding: 2px 16px 16px;
  }

  .po-grid {
    grid-template-columns: 1fr;
    gap: 10px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .po-overlay,
  .po-overlay * {
    animation: none !important;
    transition-duration: 0.01ms !important;
  }
}
</style>
