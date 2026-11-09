<template>
  <section class="article-graph" aria-labelledby="article-graph-title">
    <div class="graph-head">
      <span id="article-graph-title" class="graph-title">关系网络</span>
      <span class="graph-legend">
        <span class="legend-item is-wiki"><i aria-hidden="true"></i>知识页</span>
        <span class="legend-item is-post"><i aria-hidden="true"></i>文章</span>
        <span class="legend-item is-backlink"><i aria-hidden="true"></i>引用本文</span>
      </span>
    </div>

    <svg
      class="graph-svg"
      :viewBox="`0 0 ${layout.width} ${layout.height}`"
      role="group"
      :aria-label="`以《${title}》为中心的关系网络`"
    >
      <line
        v-for="node in positioned"
        :key="`edge-${node.key}`"
        :x1="center.x"
        :y1="center.y"
        :x2="node.x"
        :y2="node.y"
        class="graph-edge"
        :class="`is-${node.type}`"
      />

      <g class="graph-center">
        <rect :x="center.x - (isNarrow ? 90 : 110)" :y="center.y - 22" :width="isNarrow ? 180 : 220" height="44" rx="22" />
        <text :x="center.x" :y="center.y + 5" text-anchor="middle">{{ centerLabel }}</text>
      </g>

      <g
        v-for="node in positioned"
        :key="node.key"
        class="graph-node"
        :class="`is-${node.type}`"
        role="link"
        tabindex="0"
        :aria-label="`${node.typeLabel}：${node.title}`"
        @click="go(node)"
        @keydown.enter.prevent="go(node)"
        @keydown.space.prevent="go(node)"
      >
        <circle :cx="node.x" :cy="node.y" r="6" class="graph-dot" />
        <text :x="node.lx" :y="node.ly + 4" :text-anchor="node.anchor">{{ node.short }}</text>
        <title>{{ node.title }}</title>
      </g>
    </svg>
  </section>
</template>

<script setup>
import { computed, onBeforeUnmount, ref } from 'vue'
import { useRouter } from 'vue-router'

defineOptions({ name: 'ArticleGraph' })

const props = defineProps({
  title: { type: String, default: '' },
  wiki: { type: Array, default: () => [] },
  posts: { type: Array, default: () => [] },
  backlinks: { type: Array, default: () => [] }
})

const router = useRouter()

// 窄屏用更小的坐标系，保证 SVG 缩放后文字仍然可读
const narrowQuery = window.matchMedia('(max-width: 720px)')
const isNarrow = ref(narrowQuery.matches)
function syncNarrow(event) {
  isNarrow.value = event.matches
}
narrowQuery.addEventListener('change', syncNarrow)
onBeforeUnmount(() => narrowQuery.removeEventListener('change', syncNarrow))

const layout = computed(() =>
  isNarrow.value
    ? { width: 380, height: 300, radiusX: 118, radiusY: 96, labelGap: 18 }
    : { width: 720, height: 280, radiusX: 200, radiusY: 92, labelGap: 28 }
)

const center = computed(() => ({ x: layout.value.width / 2, y: layout.value.height / 2 }))

function shorten(text, max) {
  const value = String(text || '').trim()
  return value.length > max ? `${value.slice(0, max)}…` : value
}

const centerLabel = computed(() => shorten(props.title, isNarrow.value ? 10 : 16))

// 出链（知识页/文章）+ 入链（引用本文），去重并按类型限制数量
const nodes = computed(() => {
  const list = []
  const seen = new Set()
  const push = (type, typeLabel, item, to) => {
    if (!item?.slug || seen.has(to)) return
    seen.add(to)
    list.push({ key: `${type}:${item.slug}`, type, typeLabel, title: item.title || item.slug, to })
  }
  props.wiki.slice(0, 4).forEach((item) => push('wiki', '知识页', item, `/wiki/${item.slug}`))
  props.posts.slice(0, 3).forEach((item) => push('post', '文章', item, `/blog/${item.slug}`))
  props.backlinks.slice(0, 3).forEach((item) => push('backlink', '引用本文', item, `/blog/${item.slug}`))
  return list.slice(0, 9)
})

const positioned = computed(() => {
  const total = nodes.value.length
  const cfg = layout.value
  const mid = center.value
  return nodes.value.map((node, index) => {
    const angle = -Math.PI / 2 + (index * 2 * Math.PI) / Math.max(total, 1)
    const cos = Math.cos(angle)
    const x = mid.x + cfg.radiusX * cos
    const y = mid.y + cfg.radiusY * Math.sin(angle)
    if (isNarrow.value) {
      // 窄屏：标签放在节点正下方，避免左右越界被裁切
      return { ...node, x, y, lx: x, ly: y + cfg.labelGap, anchor: 'middle', short: shorten(node.title, 7) }
    }
    return {
      ...node,
      x,
      y,
      lx: mid.x + (cfg.radiusX + cfg.labelGap) * cos,
      ly: mid.y + (cfg.radiusY + 12) * Math.sin(angle),
      anchor: cos > 0.25 ? 'start' : cos < -0.25 ? 'end' : 'middle',
      short: shorten(node.title, 10)
    }
  })
})

function go(node) {
  if (node?.to) router.push(node.to)
}
</script>

<style scoped>
.article-graph {
  --graph-wiki: #2a78d6;
  --graph-post: #8a94a6;
  --graph-backlink: #7c5cff;
  --graph-line: color-mix(in srgb, var(--bp-text) 18%, transparent);
  margin-top: var(--bp-space-16);
  padding-top: var(--bp-space-6);
  border-top: 1px solid var(--bp-line);
}

html.dark .article-graph {
  --graph-wiki: #6aa8f0;
  --graph-post: #a7b0c0;
  --graph-backlink: #a48bff;
  --graph-line: color-mix(in srgb, var(--bp-text) 24%, transparent);
}

.graph-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--bp-space-4);
  margin-bottom: var(--bp-space-4);
}

.graph-title {
  font-family: var(--bp-mono);
  font-size: 11px;
  letter-spacing: 0.1em;
  color: var(--bp-text-muted);
}

.graph-legend {
  display: flex;
  gap: var(--bp-space-4);
  font-size: 11.5px;
  color: var(--bp-text-faint);
}

.legend-item {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.legend-item i {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: var(--graph-post);
}

.legend-item.is-wiki i {
  background: var(--graph-wiki);
}

.legend-item.is-backlink i {
  background: var(--graph-backlink);
}

.graph-svg {
  display: block;
  width: 100%;
  height: auto;
}

.graph-edge {
  stroke: var(--graph-line);
  stroke-width: 1;
}

.graph-edge.is-wiki {
  stroke: color-mix(in srgb, var(--graph-wiki) 45%, transparent);
}

.graph-edge.is-backlink {
  stroke: color-mix(in srgb, var(--graph-backlink) 45%, transparent);
  stroke-dasharray: 4 4;
}

.graph-center rect {
  fill: var(--bp-surface);
  stroke: var(--bp-accent-line);
}

.graph-center text {
  font-size: 13px;
  font-weight: 600;
  fill: var(--bp-text);
}

.graph-node {
  cursor: pointer;
  outline: none;
}

.graph-node text {
  font-size: 11.5px;
  fill: var(--bp-text-muted);
  transition: fill var(--bp-ease);
}

.graph-dot {
  fill: var(--graph-post);
  transition: r var(--bp-ease);
}

.graph-node.is-wiki .graph-dot {
  fill: var(--graph-wiki);
}

.graph-node.is-backlink .graph-dot {
  fill: var(--graph-backlink);
}

.graph-node:hover text,
.graph-node:focus-visible text {
  fill: var(--bp-accent-text);
}

.graph-node:hover .graph-dot,
.graph-node:focus-visible .graph-dot {
  r: 8;
}

.graph-node:focus-visible .graph-dot {
  stroke: var(--bp-accent);
  stroke-width: 3;
}

@media (max-width: 720px) {
  .graph-head {
    flex-direction: column;
    align-items: flex-start;
    gap: 6px;
  }

  .graph-svg {
    /* 窄屏保持可读：整图缩放，文字不小于 9px */
    min-height: 190px;
  }
}
</style>
