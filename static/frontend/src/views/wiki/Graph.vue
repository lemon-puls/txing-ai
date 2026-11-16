<template>
  <div class="wiki-graph-page">
    <div class="graph-shell">
      <header class="graph-hero">
        <div class="hero-eyebrow">KNOWLEDGE GRAPH</div>
        <h1>知识图谱<span class="hero-dot">.</span></h1>
        <p>节点是已发布知识页，连线是页面间的互链引用。点击节点可直接打开对应页面。</p>
        <div v-if="!loading && data.nodes.length" class="graph-stats">
          <span class="stat"><b>{{ data.nodes.length }}</b> 个页面</span>
          <span class="stat"><b>{{ data.edges.length }}</b> 条连接</span>
        </div>
      </header>

      <div class="graph-toolbar">
        <router-link to="/wiki" class="toolbar-link"><ArrowIcon direction="left" :size="12" /> 返回知识库</router-link>
        <span v-if="!isMobile" class="toolbar-tip">点击节点打开页面 · 图例可点选隐藏同类节点</span>
      </div>

      <div v-loading="loading" class="graph-body">
        <!-- 空态：图谱没有任何互链 -->
        <section v-if="!loading && data.nodes.length === 0" class="graph-empty-card">
          <div class="empty-eyebrow">NO LINKS YET</div>
          <h2>还没有可展示的图谱</h2>
          <p>知识页之间通过互链引用连接。等知识页积累并互相引用后，这里会长出知识网络。</p>
          <router-link to="/wiki" class="empty-primary">先去浏览知识页 <ArrowIcon :size="13" /></router-link>
        </section>

        <!-- 宽屏：力导向图 -->
        <section v-else-if="!loading && !isMobile" class="graph-card">
          <div ref="chartEl" class="graph-chart"></div>
          <p class="graph-hint">拖动平移 · 滚轮缩放 · 点击节点打开页面</p>
        </section>

        <!-- 移动端：图谱降级为按连接数排序的列表 -->
        <section v-else-if="!loading" class="graph-list">
          <p class="list-hint">移动端以列表浏览图谱连接，按引用数排序：</p>
          <router-link v-for="n in rankedNodes" :key="n.slug" :to="`/wiki/${n.slug}`" class="graph-row">
            <i class="row-dot" :style="{ background: typeMeta(n).color }"></i>
            <span class="row-main">
              <span class="row-title">{{ n.title }}</span>
              <span class="row-sub">{{ typeMeta(n).label }} · 链入 {{ inDeg(n.slug) }} · 链出 {{ outDeg(n.slug) }}</span>
            </span>
            <ArrowIcon class="row-arrow" :size="13" />
          </router-link>
        </section>
      </div>
    </div>
  </div>
</template>

<script setup name="WikiGraph">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { use } from 'echarts/core'
import * as echarts from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import { GraphChart } from 'echarts/charts'
import { TooltipComponent, LegendComponent } from 'echarts/components'
import ArrowIcon from '@/components/common/ArrowIcon.vue'
import { useRouter } from 'vue-router'
import wikiApi from '@/api/wiki'
import { useThemeStore } from '@/stores/theme'
import { applySeo, absoluteUrl, clearSeo } from '@/utils/seo'

// 按需注册（与后台图谱面板同款范式）
use([CanvasRenderer, GraphChart, TooltipComponent, LegendComponent])

defineOptions({ name: 'WikiGraph' })

const router = useRouter()
const themeStore = useThemeStore()

// echarts 画布内读不到 CSS 变量，与公开博客页类型徽标配色保持一致
const TYPE_META = {
  summary: { label: '概览', color: '#E6A23C' },
  entity: { label: '实体', color: '#67C23A' },
  concept: { label: '概念', color: '#409EFF' }
}
// 未知 pageType 的兜底分类（正常不会出现，防御性保留）
const FALLBACK_META = { label: '其他', color: '#909399' }
const CATEGORY_LIST = [...Object.values(TYPE_META), FALLBACK_META]
function typeMeta(n) {
  return TYPE_META[n.pageType] || FALLBACK_META
}

const data = ref({ nodes: [], edges: [] })
const loading = ref(true)
const chartEl = ref(null)
let chart = null

// 移动端力导向图难拖难看，降级为连接数排序列表
const mq = window.matchMedia('(max-width: 768px)')
const isMobile = ref(mq.matches)
const onMqChange = (e) => { isMobile.value = e.matches }
mq.addEventListener('change', onMqChange)

const nodeBySlug = computed(() => new Map(data.value.nodes.map(n => [n.slug, n])))
const degreeBySlug = computed(() => {
  const deg = new Map()
  for (const e of data.value.edges) {
    const src = deg.get(e.source) || { in: 0, out: 0 }
    src.out++
    deg.set(e.source, src)
    const dst = deg.get(e.target) || { in: 0, out: 0 }
    dst.in++
    deg.set(e.target, dst)
  }
  return deg
})
const inDeg = (slug) => degreeBySlug.value.get(slug)?.in || 0
const outDeg = (slug) => degreeBySlug.value.get(slug)?.out || 0
const rankedNodes = computed(() =>
  [...data.value.nodes].sort((a, b) => {
    const da = a.degree || 0
    const db = b.degree || 0
    if (da !== db) return db - da
    return a.slug < b.slug ? -1 : 1
  })
)

const escapeHtml = (s) =>
  String(s || '').replace(/[&<>"']/g, (ch) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[ch]))

// 主题色板：暗色下标签/连线/浮层取 Element Plus 暗色近似值
const palette = computed(() => themeStore.isDark
  ? { text: '#A3A6AD', line: 'rgba(255,255,255,0.16)', tipBg: '#1d1e1f', tipBorder: '#414243', shadow: 'rgba(0,0,0,0.4)' }
  : { text: '#606266', line: '#dcdfe6', tipBg: '#fff', tipBorder: '#e4e7ed', shadow: 'rgba(0,0,0,0.12)' }
)

function buildOption() {
  const p = palette.value
  const sizeOf = (n) => 16 + Math.min((n.degree || 0) * 2, 14)
  const titleOf = (slug) => nodeBySlug.value.get(slug)?.title || slug
  return {
    backgroundColor: 'transparent',
    tooltip: {
      trigger: 'item',
      confine: true,
      backgroundColor: p.tipBg,
      borderColor: p.tipBorder,
      textStyle: { color: p.text, fontSize: 12 },
      formatter: (params) => {
        if (params.dataType === 'edge') {
          return `${escapeHtml(titleOf(params.data.source))} → ${escapeHtml(titleOf(params.data.target))}<br/>` +
            `<span style="color:#909399">${escapeHtml(params.data.anchorText || '')}</span>`
        }
        const n = data.value.nodes[params.dataIndex]
        if (!n) return ''
        const meta = typeMeta(n)
        return `<b>${escapeHtml(n.title)}</b><br/>` +
          `<span style="color:${meta.color}">● ${escapeHtml(meta.label)}</span><br/>` +
          `${escapeHtml(n.summary || '')}<br/>` +
          `<span style="color:#909399">链入 ${inDeg(n.slug)} · 链出 ${outDeg(n.slug)}</span>`
      }
    },
    legend: [{
      data: CATEGORY_LIST.map(m => m.label),
      top: 8,
      left: 12,
      icon: 'circle',
      itemWidth: 10,
      itemHeight: 10,
      textStyle: { color: p.text, fontSize: 12 }
    }],
    series: [{
      type: 'graph',
      layout: 'force',
      roam: true,
      draggable: true,
      // legend 色块取自 category 的 itemStyle（节点级 color 只影响节点本身）
      categories: CATEGORY_LIST.map(m => ({ name: m.label, itemStyle: { color: m.color } })),
      force: { repulsion: 420, gravity: 0.08, edgeLength: [90, 210], layoutAnimation: true },
      label: {
        show: true,
        position: 'bottom',
        fontSize: 11,
        color: p.text,
        formatter: (params) => {
          const t = titleOf(params.name) || ''
          return t.length > 14 ? t.slice(0, 13) + '…' : t
        }
      },
      labelLayout: { hideOverlap: true },
      emphasis: { focus: 'adjacency', label: { fontWeight: 600 } },
      itemStyle: { shadowBlur: 4, shadowColor: p.shadow },
      lineStyle: { color: p.line, width: 1.2, curveness: 0.12 },
      data: data.value.nodes.map(n => ({
        id: n.slug,
        name: n.slug,
        category: Math.max(0, CATEGORY_LIST.findIndex(m => m.label === typeMeta(n).label)),
        symbolSize: sizeOf(n),
        itemStyle: { color: typeMeta(n).color }
      })),
      links: data.value.edges.map(e => ({ source: e.source, target: e.target, anchorText: e.anchorText }))
    }]
  }
}

function renderChart() {
  if (isMobile.value || !chartEl.value || data.value.nodes.length === 0) return
  if (!chart) {
    chart = echarts.init(chartEl.value)
    // 点击节点 → 打开知识页（与条目标题跳转同一语义）
    chart.on('click', (params) => {
      if (params.dataType === 'node') router.push(`/wiki/${params.data.id}`)
    })
  }
  chart.setOption(buildOption())
}

function disposeChart() {
  if (chart) {
    chart.dispose()
    chart = null
  }
}

// 断点切换（旋转屏/缩放窗口）时重建画布，避免隐藏容器上得到 0 尺寸初始化
watch(isMobile, async (mobile) => {
  disposeChart()
  if (!mobile && data.value.nodes.length) {
    await nextTick()
    renderChart()
  }
})

// 跟随主题切换重绘（配色写死在画布里，不能只靠 CSS）
watch(() => themeStore.isDark, () => {
  if (chart) chart.setOption(buildOption())
})

const onResize = () => chart?.resize()
window.addEventListener('resize', onResize)

async function load() {
  loading.value = true
  try {
    const res = await wikiApi.publicGraph()
    if (res.code === 0 && res.data) {
      data.value = { nodes: res.data.nodes || [], edges: res.data.edges || [] }
    } else {
      data.value = { nodes: [], edges: [] }
    }
  } catch (e) {
    console.error('[wiki] load graph failed', e)
    data.value = { nodes: [], edges: [] }
  } finally {
    loading.value = false
    await nextTick()
    renderChart()
  }
}

onMounted(() => {
  applySeo({
    title: '知识图谱 - Txing AI',
    description: '公开知识库的知识网络：节点是已发布知识页，连线是页面间互链引用。',
    canonical: absoluteUrl('/wiki/graph'),
    type: 'website'
  })
  load()
})

onBeforeUnmount(() => {
  clearSeo()
  document.title = 'Txing AI'
  mq.removeEventListener('change', onMqChange)
  window.removeEventListener('resize', onResize)
  disposeChart()
})
</script>

<style scoped>
.wiki-graph-page {
  flex: 1;
  min-height: calc(100vh - 64px);
  padding: 76px 24px 120px;
  background-color: var(--el-bg-color);
  background-image:
    radial-gradient(900px 380px at 8% -10%, color-mix(in srgb, var(--el-color-primary) 6%, transparent), transparent 70%),
    linear-gradient(180deg, color-mix(in srgb, var(--el-fill-color-light) 45%, transparent), transparent 240px);
}

.graph-shell {
  /* 与公开博客/知识库统一内容宽 */
  max-width: 1120px;
  margin: 0 auto;
}

.graph-hero {
  padding-bottom: 32px;
  border-bottom: 1px solid var(--el-border-color-lighter);
  margin-bottom: 24px;
}

.hero-eyebrow {
  font-size: 12px;
  letter-spacing: 0.24em;
  text-transform: uppercase;
  color: var(--el-text-color-placeholder);
}

.graph-hero h1 {
  margin: 14px 0 0;
  font-size: clamp(40px, 6vw, 60px);
  line-height: 1;
  font-weight: 650;
  letter-spacing: -0.045em;
  color: var(--el-text-color-primary);
}

.hero-dot {
  color: var(--el-color-primary);
}

.graph-hero p {
  margin: 16px 0 0;
  font-size: 15px;
  line-height: 1.7;
  color: var(--el-text-color-secondary);
}

.graph-stats {
  display: flex;
  gap: 18px;
  margin-top: 16px;
}

.stat {
  font-size: 13px;
  color: var(--el-text-color-secondary);
}

.stat b {
  color: var(--el-text-color-primary);
  font-weight: 650;
}

.graph-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
  margin-bottom: 18px;
}

.toolbar-link {
  position: relative;
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 14px;
  color: var(--el-text-color-secondary);
  text-decoration: none;
}

/* 22px 高的文字链接：纵向补到 44px 命中区（同知识库首页范式） */
.toolbar-link::after {
  content: '';
  position: absolute;
  inset: -11px 0;
}

.toolbar-link:hover {
  color: var(--el-color-primary);
}

.toolbar-link:hover .arrow-icon {
  transform: translateX(-3px);
}

.toolbar-tip {
  font-size: 12px;
  color: var(--el-text-color-placeholder);
}

.graph-body {
  min-height: 320px;
}

.graph-card {
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 18px;
  background: var(--el-bg-color);
  overflow: hidden;
}

.graph-chart {
  width: 100%;
  height: 600px;
}

.graph-hint {
  margin: 0;
  padding: 10px 16px;
  font-size: 12px;
  color: var(--el-text-color-placeholder);
  border-top: 1px solid var(--el-border-color-lighter);
  text-align: center;
}

.graph-empty-card {
  max-width: 640px;
  margin: 0 auto;
  padding: 48px 32px;
  text-align: center;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 18px;
  background: var(--el-bg-color);
}

.empty-eyebrow {
  font-size: 11.5px;
  letter-spacing: 0.22em;
  text-transform: uppercase;
  color: var(--el-text-color-placeholder);
}

.graph-empty-card h2 {
  margin: 14px 0 0;
  font-size: 24px;
  letter-spacing: -0.02em;
  color: var(--el-text-color-primary);
}

.graph-empty-card p {
  margin: 12px auto 0;
  max-width: 480px;
  font-size: 14px;
  line-height: 1.75;
  color: var(--el-text-color-secondary);
}

.empty-primary {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  margin-top: 24px;
  padding: 0 24px;
  min-height: 36px;
  border-radius: 999px;
  font-size: 14px;
  color: #fff;
  background: var(--el-color-primary);
  text-decoration: none;
}

.empty-primary:hover {
  background: var(--el-color-primary-light-3);
}

.graph-list {
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 18px;
  background: var(--el-bg-color);
  padding: 14px;
}

.list-hint {
  margin: 2px 4px 12px;
  font-size: 12.5px;
  color: var(--el-text-color-placeholder);
}

.graph-row {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px;
  border-radius: 12px;
  text-decoration: none;
  color: inherit;
  transition: background 0.15s ease;
}

.graph-row:hover {
  background: var(--el-fill-color-light);
}

.row-dot {
  flex: none;
  width: 10px;
  height: 10px;
  border-radius: 50%;
}

.row-main {
  flex: 1;
  min-width: 0;
}

.row-title {
  display: block;
  font-size: 14.5px;
  font-weight: 600;
  color: var(--el-text-color-primary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.row-sub {
  display: block;
  margin-top: 2px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.row-arrow {
  flex: none;
  color: var(--el-text-color-placeholder);
}

@media (max-width: 768px) {
  .wiki-graph-page {
    padding: 44px 16px 80px;
  }

  .graph-hero h1 {
    font-size: 40px;
  }

  .graph-toolbar {
    align-items: flex-start;
    flex-direction: column;
  }
}
</style>
