import { nextTick, onBeforeUnmount, reactive, ref } from 'vue'

// Mermaid 懒加载：包体积大，仅展开含 ```mermaid 的详情时才拉取
// Lazy-load mermaid: fetched only when an expanded detail contains a diagram
// 注意：themeVariables 与 components/common/MarkdownInput.vue 保持一致，保证后台预览所见即所得
let mermaidPromise = null
const loadMermaid = () => {
  if (!mermaidPromise) {
    mermaidPromise = import('mermaid').then(({ default: mermaid }) => {
      mermaid.initialize({
        startOnLoad: false,
        securityLevel: 'strict',
        theme: 'base',
        themeVariables: {
          primaryColor: '#eef4ff',
          primaryBorderColor: '#6366f1',
          primaryTextColor: '#1f2937',
          lineColor: '#94a3b8',
          fontSize: '13px',
        },
      })
      return mermaid
    })
  }
  return mermaidPromise
}

let mermaidSeq = 0

export function useProjectDiagrams() {
  const chartReady = ref(false)

  // 把 rootEl 内未处理的 language-mermaid 代码块替换为 SVG（幂等，可重复调用）
  // Replace unprocessed language-mermaid blocks inside rootEl with SVG (idempotent)
  const renderDiagrams = async (rootEl) => {
    if (!rootEl) return
    const blocks = rootEl.querySelectorAll('pre > code.language-mermaid')
    if (!blocks.length) return
    let mermaid
    try {
      mermaid = await loadMermaid()
    } catch (err) {
      console.error('[About] Mermaid 加载失败：', err)
      return
    }
    for (const code of blocks) {
      const pre = code.closest('pre')
      if (!pre || pre.dataset.mermaidDone || !pre.isConnected) continue
      pre.dataset.mermaidDone = '1'
      const holder = document.createElement('div')
      holder.className = 'mermaid-chart'
      try {
        const { svg } = await mermaid.render(`about-mmd-${Date.now()}-${mermaidSeq++}`, code.textContent)
        holder.innerHTML = svg
      } catch (err) {
        console.error('[About] Mermaid 渲染失败：', err)
        holder.classList.add('mermaid-chart--fallback')
        holder.textContent = code.textContent
      }
      pre.replaceWith(holder)
    }
    await nextTick()
    chartReady.value = !!rootEl.querySelector('.arch-markdown .mermaid-chart:not(.mermaid-chart--fallback) svg')
  }

  // ===== 全屏架构图查看器：滚轮缩放 / 拖拽平移 / 双击适应屏幕 / Esc 关闭 =====
  const viewerCanvasRef = ref(null)
  const archViewer = reactive({ visible: false, name: '', svg: '', scale: 1, x: 0, y: 0 })
  let viewerDrag = null
  let prevBodyOverflow = ''

  const initViewerSvg = () => {
    const svg = document.querySelector('.ab-arch-viewer-stage svg')
    if (!svg) return
    const vb = svg.viewBox && svg.viewBox.baseVal
    if (vb && vb.width && vb.height) {
      svg.setAttribute('width', vb.width)
      svg.setAttribute('height', vb.height)
    }
    svg.style.maxWidth = 'none'
    fitViewer()
  }

  // 适应屏幕：整体缩放到画布内并居中
  const fitViewer = () => {
    const canvas = viewerCanvasRef.value
    if (!canvas) return
    const stage = canvas.querySelector('.ab-arch-viewer-stage')
    if (!stage) return
    const w = stage.offsetWidth || 1
    const h = stage.offsetHeight || 1
    const scale = Math.min((canvas.clientWidth - 48) / w, (canvas.clientHeight - 48) / h, 1)
    archViewer.scale = scale
    archViewer.x = (canvas.clientWidth - w * scale) / 2
    archViewer.y = (canvas.clientHeight - h * scale) / 2
  }

  const zoomViewerAt = (factor, cx, cy) => {
    const canvas = viewerCanvasRef.value
    if (!canvas) return
    const rect = canvas.getBoundingClientRect()
    const px = cx - rect.left
    const py = cy - rect.top
    const next = Math.min(4, Math.max(0.3, archViewer.scale * factor))
    const k = next / archViewer.scale
    archViewer.x = px - (px - archViewer.x) * k
    archViewer.y = py - (py - archViewer.y) * k
    archViewer.scale = next
  }

  const zoomViewerStep = (dir) => {
    const canvas = viewerCanvasRef.value
    if (!canvas) return
    const rect = canvas.getBoundingClientRect()
    zoomViewerAt(dir > 0 ? 1.2 : 1 / 1.2, rect.left + canvas.clientWidth / 2, rect.top + canvas.clientHeight / 2)
  }

  const onViewerWheel = (e) => zoomViewerAt(e.deltaY < 0 ? 1.12 : 1 / 1.12, e.clientX, e.clientY)

  // Pointer Capture 保证移出画布也能继续跟踪拖拽
  const onViewerPointerDown = (e) => {
    if (e.button !== 0) return
    viewerDrag = { px: e.clientX, py: e.clientY, ox: archViewer.x, oy: archViewer.y }
    e.currentTarget.setPointerCapture(e.pointerId)
  }
  const onViewerPointerMove = (e) => {
    if (!viewerDrag) return
    archViewer.x = viewerDrag.ox + (e.clientX - viewerDrag.px)
    archViewer.y = viewerDrag.oy + (e.clientY - viewerDrag.py)
  }
  const onViewerPointerUp = () => {
    viewerDrag = null
  }

  const onViewerKeydown = (e) => {
    if (e.key === 'Escape') closeArchViewer()
  }

  const openArchViewer = (name, rootEl) => {
    const svgEl = rootEl?.querySelector('.arch-markdown .mermaid-chart:not(.mermaid-chart--fallback) svg')
    if (!svgEl) return
    archViewer.name = name
    archViewer.svg = svgEl.outerHTML
    archViewer.visible = true
    prevBodyOverflow = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    window.addEventListener('keydown', onViewerKeydown)
    window.addEventListener('resize', fitViewer)
    nextTick(initViewerSvg)
  }

  const closeArchViewer = () => {
    if (!archViewer.visible) return
    archViewer.visible = false
    document.body.style.overflow = prevBodyOverflow
    window.removeEventListener('keydown', onViewerKeydown)
    window.removeEventListener('resize', fitViewer)
  }

  onBeforeUnmount(closeArchViewer)

  return {
    chartReady,
    renderDiagrams,
    archViewer,
    viewerCanvasRef,
    openArchViewer,
    closeArchViewer,
    fitViewer,
    zoomViewerStep,
    onViewerWheel,
    onViewerPointerDown,
    onViewerPointerMove,
    onViewerPointerUp
  }
}
