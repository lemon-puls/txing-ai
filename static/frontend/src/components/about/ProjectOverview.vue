<template>
  <!-- 项目总览：teleport 到 body 的全屏“作品集速览”，供面试官一屏纵览并直达详情 -->
  <!-- Project overview: full-screen portfolio brief teleported to body; scan all projects and jump into details -->
  <teleport to="body">
    <transition name="po-fade">
      <div
        v-if="visible"
        ref="overlayRef"
        class="po-overlay"
        role="dialog"
        aria-modal="true"
        aria-label="项目总览"
        tabindex="-1"
      >
        <div class="po-bg" aria-hidden="true">
          <span class="po-bg-grid"></span>
          <span class="po-bg-orb po-bg-orb--1"></span>
          <span class="po-bg-orb po-bg-orb--2"></span>
        </div>

        <header class="po-topbar">
          <div class="po-topbar-inner">
            <div class="po-brand">
              <span class="po-brand-mark">
                <el-icon><Grid /></el-icon>
              </span>
              <span class="po-brand-name">PORTFOLIO</span>
              <span class="po-brand-divider"></span>
              <span class="po-brand-sub">项目总览</span>
            </div>
            <div class="po-top-actions">
              <span class="po-key-hint"><kbd>Esc</kbd> 退出总览</span>
              <button type="button" class="po-close" aria-label="关闭项目总览" @click="close">
                <el-icon><Close /></el-icon>
              </button>
            </div>
          </div>
        </header>

        <div class="po-scroll">
          <div class="po-shell">
            <section class="po-hero">
              <div class="po-hero-copy">
                <p class="po-eyebrow">
                  <span class="po-eyebrow-dot"></span>
                  SELECTED WORKS · {{ projects.length }} PROJECTS
                </p>
                <h2 class="po-title">项目<span class="po-title-accent">总览</span></h2>
                <p class="po-subtitle">一屏纵览技术版图与代表作品，点击任意项目直达完整架构、亮点设计与实景图集</p>
              </div>
              <div class="po-stats" aria-label="项目概览数据">
                <div v-for="s in stats" :key="s.label" class="po-stat">
                  <span class="po-stat-value">{{ s.value }}</span>
                  <span class="po-stat-label">{{ s.label }}</span>
                </div>
              </div>
            </section>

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

            <section v-if="filteredProjects.length" class="po-grid" aria-live="polite">
              <article
                v-for="(p, i) in filteredProjects"
                :key="p.id"
                class="po-card"
                :style="{ '--i': i }"
                @pointermove="onCardMove"
              >
                <div class="po-card-media" :style="{ background: coverFallback(p) }">
                  <img
                    v-if="coverOf(p)"
                    :src="coverOf(p)"
                    alt=""
                    loading="lazy"
                    @error="onCoverError"
                  />
                  <div class="po-card-media-shade"></div>
                  <span class="po-card-badge">{{ p.badge }}</span>
                  <span class="po-card-index">{{ String(p.overviewIndex).padStart(2, '0') }}</span>
                  <span class="po-card-cat" :class="p.category === 'company' ? 'is-company' : 'is-personal'">
                    <i></i>{{ p.category === 'company' ? '企业项目' : '个人作品' }}
                  </span>
                </div>
                <div class="po-card-body">
                  <h3 class="po-card-title" :title="p.name">{{ p.name }}</h3>
                  <p class="po-card-desc" :title="p.desc">{{ p.desc }}</p>
                  <div v-if="p.features && p.features.length" class="po-card-features">
                    <div class="po-card-section-label">
                      <span>核心设计亮点</span>
                      <em>{{ p.features.length }} 项</em>
                    </div>
                    <div class="po-feature-pills">
                      <span v-for="f in p.features.slice(0, 3)" :key="f.title" class="po-feature-pill">
                        <i>{{ f.icon }}</i>
                        <span class="po-feature-text">{{ f.title }}</span>
                      </span>
                      <span v-if="p.features.length > 3" class="po-feature-more">
                        +{{ p.features.length - 3 }}
                      </span>
                    </div>
                  </div>
                  <div v-if="p.tags && p.tags.length" class="po-card-tags">
                    <span v-for="tag in p.tags.slice(0, 3)" :key="tag"># {{ tag }}</span>
                    <span v-if="p.tags.length > 3" class="po-tag-more">+{{ p.tags.length - 3 }}</span>
                  </div>
                  <div class="po-card-footer">
                    <button type="button" class="po-open-btn" @click="selectProject(p)">
                      <span>查看完整案例</span>
                      <el-icon><ArrowRight /></el-icon>
                    </button>
                    <a
                      v-if="p.link"
                      :href="p.link"
                      target="_blank"
                      rel="noopener noreferrer"
                      class="po-link"
                      title="打开项目链接"
                      @click.stop
                    >
                      <span>项目链接</span>
                      <el-icon><TopRight /></el-icon>
                    </a>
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
import { ArrowRight, Close, Grid, Search, TopRight } from '@element-plus/icons-vue'

const props = defineProps({
  visible: { type: Boolean, default: false },
  projects: { type: Array, default: () => [] }
})
const emit = defineEmits(['update:visible', 'select'])

const overlayRef = ref(null)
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
    { value: list.reduce((n, p) => n + (p.features?.length || 0), 0), label: '核心设计亮点' }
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

const FALLBACK_GRADIENTS = [
  'linear-gradient(135deg, #1d4ed8 0%, #4c1d95 100%)',
  'linear-gradient(135deg, #0e7490 0%, #1e3a8a 100%)',
  'linear-gradient(135deg, #4338ca 0%, #0f172a 100%)',
  'linear-gradient(135deg, #7c3aed 0%, #1e1b4b 100%)',
  'linear-gradient(135deg, #0369a1 0%, #312e81 100%)',
  'linear-gradient(135deg, #155e75 0%, #3b0764 100%)'
]
const coverFallback = (p) =>
  FALLBACK_GRADIENTS[((Number(p.gradient) || 1) - 1) % FALLBACK_GRADIENTS.length] ||
  FALLBACK_GRADIENTS[0]

const coverOf = (p) => {
  const list = [...(p.coverMedia || []), ...(p.media || [])]
  return list.find((m) => (m.type || 'image') === 'image' && m.url)?.url || ''
}

// 封面加载失败（如签名过期）时隐藏图片，露出垫底渐变
// Hide a failed cover (e.g. expired signature) to reveal the fallback gradient
const onCoverError = (e) => {
  e.target.style.display = 'none'
}

// 卡片跟随光标的柔光高光（CSS 变量由指针位置驱动）
// Soft spotlight following the pointer on each card (CSS vars driven by pointer position)
const onCardMove = (e) => {
  const el = e.currentTarget
  const rect = el.getBoundingClientRect()
  el.style.setProperty('--mx', `${e.clientX - rect.left}px`)
  el.style.setProperty('--my', `${e.clientY - rect.top}px`)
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
      overlayRef.value?.focus()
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
// 固定深色配色：与关于页星空主题呼应，明暗模式下都保持同一套“作品集”观感
// Fixed dark palette echoing the about page's starfield, consistent in both themes
.po-overlay {
  position: fixed;
  inset: 0;
  z-index: 3050;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  background: #050814;
  color: #e2e8f0;
  font-family: 'Inter', -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
  outline: none;
}

.po-bg {
  position: absolute;
  inset: 0;
  overflow: hidden;
  pointer-events: none;

  &::before {
    content: '';
    position: absolute;
    inset: 0;
    background:
      radial-gradient(900px 520px at 12% -8%, rgba(56, 189, 248, 0.17), transparent 62%),
      radial-gradient(880px 500px at 88% -4%, rgba(139, 92, 246, 0.2), transparent 62%),
      radial-gradient(900px 700px at 50% 112%, rgba(59, 130, 246, 0.12), transparent 60%);
  }
}

.po-bg-grid {
  position: absolute;
  inset: 0;
  background-image:
    linear-gradient(rgba(148, 163, 184, 0.06) 1px, transparent 1px),
    linear-gradient(90deg, rgba(148, 163, 184, 0.06) 1px, transparent 1px);
  background-size: 64px 64px;
  -webkit-mask-image: radial-gradient(ellipse 85% 62% at 50% 0%, #000 18%, transparent 78%);
  mask-image: radial-gradient(ellipse 85% 62% at 50% 0%, #000 18%, transparent 78%);
}

.po-bg-orb {
  position: absolute;
  border-radius: 50%;
  filter: blur(90px);
  opacity: 0.32;

  &--1 {
    width: 420px;
    height: 420px;
    left: -120px;
    top: 16%;
    background: #2563eb;
    animation: po-drift 18s ease-in-out infinite alternate;
  }

  &--2 {
    width: 380px;
    height: 380px;
    right: -110px;
    top: 44%;
    background: #7c3aed;
    animation: po-drift 22s ease-in-out infinite alternate-reverse;
  }
}

.po-topbar {
  position: relative;
  z-index: 3;
  flex-shrink: 0;
  border-bottom: 1px solid rgba(148, 163, 184, 0.12);
  background: rgba(5, 8, 22, 0.6);
  backdrop-filter: blur(16px);

  .po-topbar-inner {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    max-width: 1240px;
    height: 60px;
    margin: 0 auto;
    padding: 0 32px;
  }

  .po-brand {
    display: flex;
    align-items: center;
    gap: 10px;
    min-width: 0;
  }

  .po-brand-mark {
    display: grid;
    place-items: center;
    width: 28px;
    height: 28px;
    border-radius: 9px;
    background: linear-gradient(135deg, #6366f1, #22d3ee);
    box-shadow: 0 4px 14px rgba(99, 102, 241, 0.4);
    color: #fff;
    font-size: 15px;
    flex-shrink: 0;
  }

  .po-brand-name {
    font-size: 12px;
    font-weight: 700;
    letter-spacing: 0.22em;
    color: #cbd5e1;
  }

  .po-brand-divider {
    width: 1px;
    height: 14px;
    background: rgba(148, 163, 184, 0.3);
  }

  .po-brand-sub {
    font-size: 12px;
    color: rgba(148, 163, 184, 0.78);
    white-space: nowrap;
  }

  .po-top-actions {
    display: flex;
    align-items: center;
    gap: 14px;
    flex-shrink: 0;
  }

  .po-key-hint {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    font-size: 12px;
    color: rgba(148, 163, 184, 0.62);

    kbd {
      padding: 1px 6px;
      border: 1px solid rgba(148, 163, 184, 0.28);
      border-radius: 6px;
      background: rgba(148, 163, 184, 0.08);
      color: #cbd5e1;
      font-family: 'SFMono-Regular', Consolas, 'Liberation Mono', Menlo, monospace;
      font-size: 11px;
      line-height: 1.5;
    }
  }

  .po-close {
    display: grid;
    place-items: center;
    width: 36px;
    height: 36px;
    border: 1px solid rgba(148, 163, 184, 0.2);
    border-radius: 50%;
    background: rgba(148, 163, 184, 0.08);
    color: #e2e8f0;
    font-size: 16px;
    cursor: pointer;
    transition: background 0.25s, border-color 0.25s, transform 0.35s;

    &:hover {
      background: rgba(129, 140, 248, 0.24);
      border-color: rgba(129, 140, 248, 0.55);
      transform: rotate(90deg);
    }
  }
}

.po-scroll {
  position: relative;
  z-index: 2;
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  overscroll-behavior: contain;
  scrollbar-width: thin;
  scrollbar-color: rgba(129, 140, 248, 0.38) transparent;

  &::-webkit-scrollbar {
    width: 8px;
  }

  &::-webkit-scrollbar-thumb {
    border-radius: 999px;
    background: rgba(129, 140, 248, 0.32);
  }

  &::-webkit-scrollbar-track {
    background: transparent;
  }
}

.po-shell {
  max-width: 1240px;
  margin: 0 auto;
  padding: 0 32px 44px;
}

.po-hero {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 32px;
  padding: 38px 0 26px;
  animation: po-rise 0.5s cubic-bezier(0.2, 0.7, 0.2, 1) backwards;
}

.po-hero-copy {
  min-width: 0;
}

.po-eyebrow {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  margin: 0 0 14px;
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.2em;
  color: rgba(165, 180, 252, 0.85);
}

.po-eyebrow-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: #22d3ee;
  box-shadow: 0 0 12px #22d3ee;
}

.po-title {
  margin: 0 0 12px;
  font-size: clamp(34px, 4vw, 52px);
  font-weight: 900;
  line-height: 1.08;
  letter-spacing: -0.02em;
  color: #f8fafc;
}

.po-title-accent {
  background: linear-gradient(110deg, #93c5fd 0%, #a5b4fc 45%, #67e8f9 100%);
  -webkit-background-clip: text;
  background-clip: text;
  -webkit-text-fill-color: transparent;
}

.po-subtitle {
  max-width: 560px;
  margin: 0;
  font-size: 15px;
  line-height: 1.7;
  color: rgba(203, 213, 225, 0.72);
}

.po-stats {
  display: grid;
  grid-template-columns: repeat(4, minmax(96px, 1fr));
  gap: 10px;
  flex-shrink: 0;
}

.po-stat {
  display: flex;
  flex-direction: column;
  gap: 4px;
  padding: 14px 18px;
  border: 1px solid rgba(148, 163, 184, 0.14);
  border-radius: 14px;
  background: linear-gradient(180deg, rgba(30, 41, 59, 0.55), rgba(15, 23, 42, 0.5));
  backdrop-filter: blur(10px);
}

.po-stat-value {
  font-size: 28px;
  font-weight: 800;
  line-height: 1.1;
  font-variant-numeric: tabular-nums;
  background: linear-gradient(180deg, #ffffff, #a5b4fc);
  -webkit-background-clip: text;
  background-clip: text;
  -webkit-text-fill-color: transparent;
}

.po-stat-label {
  font-size: 11.5px;
  letter-spacing: 0.04em;
  color: rgba(148, 163, 184, 0.85);
  white-space: nowrap;
}

.po-controls {
  position: sticky;
  top: 0;
  z-index: 5;
  margin: 0 -8px 22px;
  padding: 12px 8px 18px;
  background: linear-gradient(180deg, rgba(5, 8, 22, 0.98) 0%, rgba(5, 8, 22, 0.95) 86%, rgba(5, 8, 22, 0) 100%);
  backdrop-filter: blur(16px);
  animation: po-rise 0.5s 0.06s cubic-bezier(0.2, 0.7, 0.2, 1) backwards;
}

.po-controls-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px 14px;
}

.po-segments {
  display: inline-flex;
  gap: 2px;
  padding: 4px;
  border: 1px solid rgba(148, 163, 184, 0.16);
  border-radius: 999px;
  background: rgba(15, 23, 42, 0.7);
}

.po-segment {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 7px 14px;
  border: none;
  border-radius: 999px;
  background: transparent;
  color: rgba(203, 213, 225, 0.75);
  font-family: inherit;
  font-size: 13px;
  font-weight: 500;
  white-space: nowrap;
  cursor: pointer;
  transition: color 0.25s, background 0.25s, box-shadow 0.25s;

  &:hover {
    color: #fff;
  }

  &.active {
    background: linear-gradient(135deg, rgba(99, 102, 241, 0.92), rgba(56, 189, 248, 0.8));
    color: #fff;
    box-shadow: 0 4px 16px rgba(79, 70, 229, 0.35);
  }
}

.po-segment-count {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 18px;
  height: 18px;
  padding: 0 5px;
  border-radius: 999px;
  background: rgba(148, 163, 184, 0.16);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
  transition: background 0.25s;
}

.po-segment.active .po-segment-count {
  background: rgba(255, 255, 255, 0.22);
}

.po-search {
  display: flex;
  align-items: center;
  gap: 8px;
  width: min(320px, 100%);
  height: 38px;
  padding: 0 10px 0 12px;
  border: 1px solid rgba(148, 163, 184, 0.16);
  border-radius: 12px;
  background: rgba(15, 23, 42, 0.7);
  transition: border-color 0.2s, box-shadow 0.2s;

  &:focus-within {
    border-color: rgba(129, 140, 248, 0.6);
    box-shadow: 0 0 0 3px rgba(99, 102, 241, 0.15);
  }
}

.po-search-icon {
  flex-shrink: 0;
  font-size: 15px;
  color: rgba(148, 163, 184, 0.75);
}

.po-search-input {
  flex: 1;
  min-width: 0;
  border: none;
  outline: none;
  background: transparent;
  color: #e2e8f0;
  font-family: inherit;
  font-size: 13px;

  &::placeholder {
    color: rgba(148, 163, 184, 0.55);
  }

  &::-webkit-search-cancel-button {
    display: none;
  }
}

.po-search-clear {
  display: grid;
  place-items: center;
  width: 20px;
  height: 20px;
  border: none;
  border-radius: 50%;
  background: rgba(148, 163, 184, 0.15);
  color: #cbd5e1;
  font-size: 11px;
  cursor: pointer;
  flex-shrink: 0;

  &:hover {
    background: rgba(148, 163, 184, 0.28);
  }
}

.po-tech-row {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-top: 11px;
}

.po-tech-label {
  flex-shrink: 0;
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.12em;
  color: rgba(148, 163, 184, 0.65);
}

.po-tech-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  min-width: 0;
}

.po-tech-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 4px 10px;
  border: 1px solid rgba(148, 163, 184, 0.16);
  border-radius: 999px;
  background: rgba(148, 163, 184, 0.06);
  color: rgba(203, 213, 225, 0.8);
  font-family: inherit;
  font-size: 12px;
  line-height: 1.4;
  white-space: nowrap;
  cursor: pointer;
  transition: color 0.2s, border-color 0.2s, background 0.2s;

  em {
    font-style: normal;
    font-size: 10.5px;
    font-variant-numeric: tabular-nums;
    color: rgba(148, 163, 184, 0.65);
  }

  &:hover {
    border-color: rgba(129, 140, 248, 0.45);
    color: #fff;
  }

  &.active {
    border-color: rgba(129, 140, 248, 0.65);
    background: rgba(99, 102, 241, 0.22);
    color: #e0e7ff;

    em {
      color: #a5b4fc;
    }
  }
}

.po-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 20px;
}

.po-card {
  position: relative;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  isolation: isolate;
  border: 1px solid rgba(148, 163, 184, 0.14);
  border-radius: 18px;
  background: linear-gradient(180deg, rgba(15, 23, 42, 0.72), rgba(8, 12, 26, 0.88));
  box-shadow: 0 16px 36px rgba(0, 0, 0, 0.28);
  transition: transform 0.35s cubic-bezier(0.2, 0.7, 0.2, 1), border-color 0.35s, box-shadow 0.35s;
  animation: po-rise 0.55s cubic-bezier(0.2, 0.7, 0.2, 1) backwards;
  animation-delay: calc(60ms + var(--i, 0) * 45ms);

  &::before {
    content: '';
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    z-index: 2;
    height: 1px;
    background: linear-gradient(90deg, transparent, rgba(125, 211, 252, 0.8), rgba(192, 132, 252, 0.8), transparent);
    opacity: 0;
    transition: opacity 0.35s;
  }

  &::after {
    content: '';
    position: absolute;
    inset: 0;
    z-index: 0;
    border-radius: inherit;
    background: radial-gradient(320px circle at var(--mx, 50%) var(--my, 0px), rgba(125, 211, 252, 0.09), transparent 65%);
    opacity: 0;
    transition: opacity 0.35s ease;
    pointer-events: none;
  }

  &:hover {
    transform: translateY(-4px);
    border-color: rgba(129, 140, 248, 0.42);
    box-shadow:
      0 22px 48px rgba(0, 0, 0, 0.42),
      0 12px 40px rgba(99, 102, 241, 0.16);

    &::before,
    &::after {
      opacity: 1;
    }

    .po-card-media img {
      transform: scale(1.06);
    }

    .po-card-title {
      color: #c7d2fe;
    }

    .po-open-btn .el-icon {
      transform: translateX(4px);
    }
  }
}

.po-card-media {
  position: relative;
  z-index: 1;
  flex-shrink: 0;
  height: 140px;
  overflow: hidden;
  background: linear-gradient(135deg, #1e293b, #0f172a);

  img {
    display: block;
    width: 100%;
    height: 100%;
    object-fit: cover;
    object-position: center top;
    filter: saturate(1.05) brightness(0.92);
    transition: transform 0.6s cubic-bezier(0.2, 0.7, 0.2, 1);
  }
}

.po-card-media-shade {
  position: absolute;
  inset: 0;
  background: linear-gradient(180deg, rgba(5, 8, 22, 0.28) 0%, rgba(5, 8, 22, 0) 38%, rgba(8, 12, 26, 0.82) 100%);
  pointer-events: none;
}

.po-card-badge {
  position: absolute;
  top: 12px;
  left: 12px;
  padding: 4px 9px;
  border: 1px solid rgba(255, 255, 255, 0.14);
  border-radius: 999px;
  background: rgba(5, 8, 22, 0.55);
  backdrop-filter: blur(10px);
  color: #e2e8f0;
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.02em;
}

.po-card-index {
  position: absolute;
  top: 6px;
  right: 14px;
  color: rgba(255, 255, 255, 0.24);
  -webkit-text-stroke: 1px rgba(255, 255, 255, 0.38);
  font-size: 34px;
  font-weight: 800;
  font-variant-numeric: tabular-nums;
  line-height: 1;
  letter-spacing: -0.02em;
  transition: color 0.35s, -webkit-text-stroke-color 0.35s;
}

.po-card:hover .po-card-index {
  color: rgba(165, 180, 252, 0.24);
  -webkit-text-stroke-color: rgba(199, 210, 254, 0.62);
}

.po-card-cat {
  position: absolute;
  bottom: 12px;
  left: 12px;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 3px 9px 3px 8px;
  border: 1px solid rgba(255, 255, 255, 0.12);
  border-radius: 999px;
  background: rgba(5, 8, 22, 0.55);
  backdrop-filter: blur(8px);
  color: #e2e8f0;
  font-size: 11px;
  font-weight: 600;

  i {
    width: 5px;
    height: 5px;
    border-radius: 50%;
    background: #c4b5fd;
    box-shadow: 0 0 8px #c4b5fd;
  }

  &.is-company i {
    background: #38bdf8;
    box-shadow: 0 0 8px #38bdf8;
  }
}

.po-card-body {
  position: relative;
  z-index: 1;
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 10px;
  padding: 18px 20px 16px;
}

.po-card-title {
  margin: 0;
  color: #f1f5f9;
  font-size: 17px;
  font-weight: 700;
  line-height: 1.4;
  letter-spacing: -0.01em;
  transition: color 0.25s;
}

.po-card-desc {
  display: -webkit-box;
  min-height: 3.4em;
  margin: 0;
  overflow: hidden;
  color: rgba(203, 213, 225, 0.72);
  font-size: 13px;
  line-height: 1.7;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
}

.po-card-features {
  display: flex;
  flex-direction: column;
  gap: 7px;
  margin-top: 2px;
}

.po-card-section-label {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 11px;
  font-weight: 600;
  letter-spacing: 0.08em;
  color: rgba(148, 163, 184, 0.75);

  em {
    font-style: normal;
    font-weight: 500;
    letter-spacing: 0;
    color: rgba(129, 140, 248, 0.9);
  }
}

.po-feature-pills {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.po-feature-pill {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  max-width: 100%;
  padding: 4px 8px;
  border: 1px solid rgba(129, 140, 248, 0.16);
  border-radius: 8px;
  background: rgba(99, 102, 241, 0.12);
  color: #c7d2fe;
  font-size: 11.5px;
  line-height: 1.3;

  i {
    flex-shrink: 0;
    font-style: normal;
    font-size: 12px;
    line-height: 1;
  }
}

.po-feature-text {
  overflow: hidden;
  font-weight: 500;
  white-space: nowrap;
  text-overflow: ellipsis;
}

.po-feature-more {
  align-self: center;
  padding: 0 2px;
  color: rgba(148, 163, 184, 0.65);
  font-size: 11px;
}

.po-card-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;

  > span {
    padding: 2px 7px;
    border-radius: 6px;
    background: rgba(148, 163, 184, 0.08);
    color: rgba(148, 163, 184, 0.78);
    font-size: 11px;
    line-height: 1.5;
  }

  .po-tag-more {
    padding: 2px 0;
    background: transparent;
    color: rgba(148, 163, 184, 0.5);
  }
}

.po-card-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-top: auto;
  padding-top: 12px;
  border-top: 1px solid rgba(148, 163, 184, 0.1);
}

.po-open-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 0;
  border: none;
  background: transparent;
  color: #c7d2fe;
  font-family: inherit;
  font-size: 13px;
  font-weight: 600;
  cursor: pointer;
  transition: color 0.2s;

  .el-icon {
    font-size: 13px;
    transition: transform 0.3s cubic-bezier(0.2, 0.7, 0.2, 1);
  }

  &:hover {
    color: #fff;
  }
}

.po-link {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 4px 8px;
  border: 1px solid transparent;
  border-radius: 8px;
  color: rgba(148, 163, 184, 0.75);
  font-size: 12px;
  text-decoration: none;
  white-space: nowrap;
  transition: color 0.2s, background 0.2s;

  &:hover {
    background: rgba(148, 163, 184, 0.1);
    color: #e2e8f0;
  }
}

.po-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 72px 20px 80px;
  text-align: center;
}

.po-empty-icon {
  display: grid;
  place-items: center;
  width: 56px;
  height: 56px;
  margin-bottom: 16px;
  border: 1px solid rgba(148, 163, 184, 0.18);
  border-radius: 50%;
  background: rgba(148, 163, 184, 0.08);
  color: rgba(148, 163, 184, 0.8);
  font-size: 22px;
}

.po-empty-title {
  margin: 0 0 6px;
  color: #e2e8f0;
  font-size: 17px;
  font-weight: 600;
}

.po-empty-desc {
  margin: 0 0 18px;
  color: rgba(148, 163, 184, 0.72);
  font-size: 13px;
}

.po-empty-btn {
  padding: 8px 18px;
  border: 1px solid rgba(129, 140, 248, 0.5);
  border-radius: 999px;
  background: rgba(99, 102, 241, 0.2);
  color: #e0e7ff;
  font-family: inherit;
  font-size: 13px;
  cursor: pointer;
  transition: background 0.2s;

  &:hover {
    background: rgba(99, 102, 241, 0.35);
  }
}

@keyframes po-rise {
  from {
    opacity: 0;
    transform: translateY(16px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

@keyframes po-drift {
  from {
    transform: translate3d(0, 0, 0) scale(1);
  }
  to {
    transform: translate3d(40px, -30px, 0) scale(1.1);
  }
}

.po-overlay :focus-visible {
  outline: 2px solid rgba(129, 140, 248, 0.85);
  outline-offset: 2px;
}

.po-overlay .po-search-input:focus-visible {
  outline: none;
}

.po-fade-enter-active,
.po-fade-leave-active {
  transition: opacity 0.28s ease;
}

.po-fade-enter-from,
.po-fade-leave-to {
  opacity: 0;
}

@media (min-width: 1120px) {
  .po-grid {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
}

@media (max-width: 960px) {
  .po-hero {
    flex-direction: column;
    align-items: flex-start;
    gap: 22px;
    padding-top: 30px;
  }

  .po-stats {
    width: 100%;
    grid-template-columns: repeat(4, minmax(0, 1fr));
  }
}

@media (max-width: 768px) {
  .po-controls {
    position: static;
    margin-bottom: 16px;
    padding-bottom: 4px;
    background: transparent;
    backdrop-filter: none;
  }

  .po-controls-row {
    align-items: stretch;
    flex-direction: column;
  }

  .po-search {
    width: 100%;
  }

  .po-tech-row {
    align-items: flex-start;
  }

  .po-tech-chips {
    flex-wrap: nowrap;
    overflow-x: auto;
    padding-bottom: 2px;
    scrollbar-width: none;

    &::-webkit-scrollbar {
      display: none;
    }
  }

  .po-tech-chip {
    flex-shrink: 0;
  }
}

@media (max-width: 700px) {
  .po-grid {
    grid-template-columns: 1fr;
    gap: 16px;
  }

  .po-topbar .po-topbar-inner {
    padding: 0 20px;
  }

  .po-shell {
    padding: 0 20px 32px;
  }
}

@media (max-width: 600px) {
  .po-topbar .po-key-hint {
    display: none;
  }

  .po-stats {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .po-title {
    font-size: 34px;
  }

  .po-subtitle {
    font-size: 14px;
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
