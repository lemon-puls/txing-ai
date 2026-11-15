<template>
  <div class="companion">
    <el-tooltip :content="isGlobal ? '问博客 / 知识库' : 'AI 阅读伴侣'" placement="left">
      <button
        ref="fabTriggerRef"
        type="button"
        class="companion-trigger"
        :class="{ 'is-fab-hidden': fabHidden, 'is-fab-gone': fabGone }"
        @click="open = true"
      >
        <el-icon class="trigger-icon"><MagicStick /></el-icon>
        <span class="trigger-label">{{ isGlobal ? '问博客' : 'AI' }}</span>
      </button>
    </el-tooltip>

    <el-drawer
      v-model="open"
      direction="rtl"
      :size="drawerSize"
      :with-header="false"
      append-to-body
      class="companion-drawer"
      @opened="focusComposer"
    >
      <div class="panel">
        <div
          v-if="!isNarrow"
          class="drawer-resizer"
          role="separator"
          aria-orientation="vertical"
          aria-label="拖动调整抽屉宽度，双击恢复默认"
          @pointerdown="startResize"
          @dblclick="resetWidth"
        ></div>
        <header class="panel-header">
          <div class="panel-title">
            <span class="ai-dot"></span>
            <div>
              <strong>{{ isGlobal ? 'AI 知识库助手' : 'AI 阅读伴侣' }}</strong>
              <p>{{ isGlobal ? '博客 + 知识库' : title }}</p>
            </div>
          </div>
          <el-button text circle @click="open = false">✕</el-button>
        </header>

        <div ref="bodyRef" class="panel-body">
          <div class="welcome">
            <p>{{ welcomeText }}</p>
            <p>{{ isGlobal ? '试试这些问题：' : '可以先基于本文回答，必要时联网补充，例如：' }}</p>
            <div class="suggestions">
              <button v-for="s in suggestions" :key="s" type="button" @click="useSuggestion(s)">{{ s }}</button>
            </div>
          </div>

          <div v-for="(msg, index) in messages" :key="index" class="message" :class="msg.role">
            <template v-if="msg.role === 'user'">
              <div class="bubble user-bubble">{{ msg.content }}</div>
            </template>
            <template v-else>
              <div class="assistant-block">
                <div v-if="msg.tools && msg.tools.length" class="tool-steps">
                  <div
                    v-for="step in msg.tools"
                    :key="step.id"
                    class="tool-step"
                    :class="`is-${step.status}`"
                    :title="step.detail || ''"
                  >
                    <span class="tool-step-dot" aria-hidden="true"></span>
                    <span class="tool-step-name">{{ toolLabel(step.name) }}</span>
                    <span class="tool-step-status">{{ toolStepStatus(step.status) }}</span>
                  </div>
                </div>
                <MarkdownViewer :content="msg.content || (msg.pending ? '…' : '')" theme="minimal" />
                <span v-if="msg.pending" class="cursor"></span>
              </div>
            </template>
          </div>
        </div>

        <footer class="panel-footer">
          <div v-if="errorText" class="panel-error">{{ errorText }}</div>
          <div v-if="quote" class="quote-chip">
            <span class="quote-mark" aria-hidden="true">引用</span>
            <span class="quote-text" :title="quote">{{ quote }}</span>
            <button type="button" class="quote-remove" aria-label="移除引用" @click="quote = ''">✕</button>
          </div>
          <el-input
            ref="inputRef"
            v-model="input"
            type="textarea"
            :rows="2"
            resize="none"
            placeholder="针对本文提问，Enter 发送，Shift+Enter 换行"
            :disabled="streaming"
            @keydown.enter.exact.prevent="send"
          />
          <div class="footer-actions">
            <span class="hint">{{ toolStatus || footerHint }}</span>
            <el-button v-if="streaming" round size="small" @click="stop">停止</el-button>
            <el-button v-else type="primary" round size="small" :disabled="!input.trim()" @click="send">发送</el-button>
          </div>
        </footer>
      </div>
    </el-drawer>
  </div>
</template>

<script setup>
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { MagicStick } from '@element-plus/icons-vue'
import { askCompanion, askBlog } from '@/api/blog'
import wikiApi from '@/api/wiki'
import MarkdownViewer from '@/components/blog/MarkdownViewer.vue'

const props = defineProps({
  // article 模式必填；global 模式（博客 + 知识库问答）留空
  slug: { type: String, default: '' },
  title: { type: String, default: '' },
  accessToken: { type: String, default: '' },
  // article：单篇文章阅读伴侣；global：全站 + 知识库联合问答
  mode: { type: String, default: 'article' }
})

const isGlobal = computed(() => props.mode === 'global')

const open = ref(false)
const input = ref('')
// 划词提问：读者选中的原文，作为追问上下文随问题一起发出
const quote = ref('')
const messages = ref([])
const streaming = ref(false)
const errorText = ref('')
const bodyRef = ref(null)
const inputRef = ref(null)
const sessionId = ref('')
const DEFAULT_DRAWER_WIDTH = 420
const DRAWER_WIDTH_KEY = 'blog-ai-drawer-width'
const isNarrow = ref(window.innerWidth <= 720)
const drawerWidth = ref(readDrawerWidth())
const drawerSize = computed(() => (isNarrow.value ? '100%' : `${drawerWidth.value}px`))
const toolStatus = ref('')
let controller = null
let abortReveal = null

// 公开知识库探测：首次打开抽屉时请求一次，组件生命周期内缓存。
// 未知（null）按「有知识库」处理，失败静默，不影响问答主流程。
const publicKbTotal = ref(null)
const kbProbed = ref(false)
const kbEmpty = computed(() => isGlobal.value && publicKbTotal.value === 0)

// --- 列表页 FAB 避让（仅 global 模式）---
// 实测 390 下滚动位 ≥3200 起触发器持续压住卡片标题/摘要（最高 ~4200px²），
// 收缩为图标态仍与全宽文本相交，无法做到重叠为 0；改为滚动方向避让：
// 向下滚动整体移出视口（隐藏态矩形在视口外，与内容求交恒为 0），
// 停止 ≥400ms 或向上滚动时，若与卡片文字/分页不再相交则恢复完整态。
// article 模式（详情页）不启用，行为保持原样。
const fabTriggerRef = ref(null)
const fabHidden = ref(false)
// 视觉隐藏（滑出视口）落定后再 display:none：rect 归零，
// 与任何内容 rect（含延伸到视口外的盒子）求交严格为 0
const fabGone = ref(false)
const FAB_IDLE_RESTORE_MS = 400
// 呼吸边距：文字与 FAB 之间至少留 6px，重叠严格为 0
const FAB_CLEARANCE = 6
// 遮挡判定对象：列表卡片可见文字与分页控件
const FAB_AVOID_SELECTOR = '.ar-title, .ar-summary, .ar-foot, .bp-pagination'
let fabIdleTimer = null
let fabGoneTimer = null
let fabLastY = 0

// FAB 的「驻留位」矩形（fixed 定位在右下角的原始盒子）。
// 隐藏态元素已被位移出视口，不能直接读 gBCR（会把矩形误判为不在内容上 → 恢复循环）；
// 用可见时缓存的右/下偏移与尺寸重建驻留位，遮挡判定始终对齐用户实际看到的位置。
let fabRestBox = null

function fabRestingRect() {
  const fab = fabTriggerRef.value
  if (!fab) return null
  const r = fab.getBoundingClientRect()
  if (!fabHidden.value && !fabGone.value && r.width) {
    fabRestBox = { right: r.right - window.innerWidth, bottom: r.bottom - window.innerHeight, w: r.width, h: r.height }
    return { left: r.left, right: r.right, top: r.top, bottom: r.bottom }
  }
  if (!fabRestBox) return null
  const right = window.innerWidth + fabRestBox.right
  const bottom = window.innerHeight + fabRestBox.bottom
  return { left: right - fabRestBox.w, right, top: bottom - fabRestBox.h, bottom }
}

function fabOverlapsContent() {
  const fr = fabRestingRect()
  if (!fr) return false
  const nodes = document.querySelectorAll(FAB_AVOID_SELECTOR)
  for (const el of nodes) {
    const r = el.getBoundingClientRect()
    const ox = Math.min(fr.right + FAB_CLEARANCE, r.right) - Math.max(fr.left - FAB_CLEARANCE, r.left)
    const oy = Math.min(fr.bottom + FAB_CLEARANCE, r.bottom) - Math.max(fr.top - FAB_CLEARANCE, r.top)
    if (ox > 0 && oy > 0) return true
  }
  return false
}

// 内容是否可能进入 FAB 的横向带宽：桌面宽屏下列表容器右缘够不到 FAB，无需避让（1440 不受影响）
function fabContentReachesBand() {
  const shell = document.querySelector('.blog-shell')
  const fab = fabTriggerRef.value
  if (!shell || !fab) return true
  return shell.getBoundingClientRect().right > fab.getBoundingClientRect().left
}

function scheduleFabIdleRestore() {
  if (fabIdleTimer) clearTimeout(fabIdleTimer)
  fabIdleTimer = setTimeout(() => {
    fabIdleTimer = null
    if (!fabOverlapsContent()) setFabHidden(false)
  }, FAB_IDLE_RESTORE_MS)
}

// 隐藏/显示统一入口。隐藏：240ms 滑出过渡后置 display:none（无过渡场景由定时器兜底）；
// 显示：display 与隐藏类同帧移除，立即出现（不做两段式入场，避免隐藏 tab 定时器
// 节流把恢复流程卡在中间态）
function setFabHidden(hidden) {
  if (hidden === fabHidden.value) {
    // 重复 hide：重排 display:none 兜底计时（连续滚动时它会被不断推迟）
    if (hidden) scheduleFabGone()
    return
  }
  clearTimeout(fabGoneTimer)
  fabGoneTimer = null
  fabHidden.value = hidden
  if (hidden) {
    scheduleFabGone()
  } else {
    fabGone.value = false
  }
}

function scheduleFabGone() {
  clearTimeout(fabGoneTimer)
  fabGoneTimer = setTimeout(() => {
    fabGoneTimer = null
    if (fabHidden.value) fabGone.value = true
  }, 300)
}

function onFabAvoidScroll() {
  if (!isGlobal.value) return
  const y = window.scrollY
  const delta = y - fabLastY
  fabLastY = y
  if (delta > 0 && y > 60 && fabContentReachesBand()) {
    // 向下滚动：立即移出视口
    setFabHidden(true)
  } else if (delta < 0) {
    // 向上滚动：无遮挡立即恢复，有遮挡保持隐藏
    setFabHidden(fabOverlapsContent())
  }
  scheduleFabIdleRestore()
}

const welcomeText = computed(() => {
  if (!isGlobal.value) return '我是这篇文章的 AI 阅读伴侣。'
  return kbEmpty.value
    ? '知识库正在建设中，目前可以就博客文章提问。'
    : '我可以在已发布的博客文章与知识库中查找答案。'
})

const footerHint = computed(() => {
  if (!isGlobal.value) return '优先基于本文，必要时联网检索补充'
  return kbEmpty.value ? '回答基于博客文章' : '回答基于博客与知识库'
})

const suggestions = computed(() => {
  if (!isGlobal.value) {
    return ['用三句话总结本文', '这篇文章的核心结论是什么？', '文中有哪些关键概念？']
  }
  if (kbEmpty.value) {
    return ['博客里有哪些关于 Docker 的文章？', '总结一下博客的核心主题', '最近发布了哪些文章？']
  }
  return ['博客里有哪些关于 Docker 的文章？', '总结一下博客的核心主题', '知识库里有哪些内容？']
})

async function probePublicKb() {
  if (!isGlobal.value || kbProbed.value) return
  kbProbed.value = true
  try {
    const res = await wikiApi.publicList(1, 1)
    if (res.code === 0 && res.data?.total != null) {
      const total = Number(res.data.total)
      if (Number.isFinite(total)) publicKbTotal.value = total
    }
  } catch (e) {
    console.error('[blog-ai] probe public wiki failed', e)
  }
}

const HISTORY_LIMIT = 30
const HISTORY_PREFIX = 'blog-ai-history:v1:'

function historyKeyFor(mode, slug) {
  return HISTORY_PREFIX + (mode === 'global' ? 'global' : `article:${slug || 'unknown'}`)
}

function currentHistoryKey() {
  return historyKeyFor(props.mode, props.slug)
}

function loadHistory() {
  messages.value = []
  sessionId.value = ''
  try {
    const raw = localStorage.getItem(currentHistoryKey())
    if (!raw) return
    const data = JSON.parse(raw)
    if (data && typeof data.sessionId === 'string') sessionId.value = data.sessionId
    if (Array.isArray(data?.messages)) {
      messages.value = data.messages
        .filter((m) => m && (m.role === 'user' || m.role === 'assistant') && String(m.content || '').trim())
        .slice(-HISTORY_LIMIT)
        .map((m) => ({ role: m.role, content: String(m.content), pending: false, tools: [] }))
      // 历史从 assistant 开头时去掉，保证以用户提问开始
      while (messages.value.length && messages.value[0].role === 'assistant') messages.value.shift()
    }
  } catch (e) {
    console.warn('[blog-ai] load history failed', e)
  }
}

function persistHistory(key = currentHistoryKey()) {
  try {
    const history = messages.value
      .filter((m) => String(m.content || '').trim())
      .slice(-HISTORY_LIMIT)
      .map((m) => ({ role: m.role, content: m.content }))
    if (!history.length && !sessionId.value) {
      localStorage.removeItem(key)
      return
    }
    localStorage.setItem(key, JSON.stringify({ sessionId: sessionId.value, messages: history }))
  } catch (e) {
    console.warn('[blog-ai] persist history failed', e)
  }
}

function initSession() {
  if (sessionId.value) return
  try {
    sessionId.value = crypto.randomUUID()
  } catch {
    sessionId.value = `blog-${Date.now()}-${Math.random().toString(36).slice(2, 8)}`
  }
}

function useSuggestion(text) {
  input.value = text
  send()
}

function scrollToBottom(force = false) {
  const el = bodyRef.value
  if (!el) return
  // 用户向上翻阅历史时不要强行拉回底部
  const nearBottom = el.scrollHeight - el.scrollTop - el.clientHeight < 120
  if (!force && !nearBottom) return
  nextTick(() => {
    if (bodyRef.value) bodyRef.value.scrollTop = bodyRef.value.scrollHeight
  })
}

function buildHistory() {
  return messages.value
    .filter((m) => !m.pending)
    .slice(-10)
    .map((m) => ({ role: m.role, content: m.content }))
}

async function send() {
  const question = input.value.trim()
  if (!question || streaming.value) return

  errorText.value = ''
  const history = buildHistory()
  const context = quote.value ? `关于这段内容：\n> ${quote.value}\n\n` : ''
  messages.value.push({ role: 'user', content: question })
  quote.value = ''
  // 必须使用 push 后数组返回的响应式代理，直接改原始对象不会触发 Vue 更新
  messages.value.push({ role: 'assistant', content: '', pending: true, tools: [] })
  const assistant = messages.value[messages.value.length - 1]
  input.value = ''
  streaming.value = true
  scrollToBottom()

  persistHistory()
  const payload = { sessionId: sessionId.value, question: context + question, history }
  // 流式揭示：网络块往往一次到几百字，直接渲染会“唰”地全出；
  // 用队列匀速揭示（积压越多步长越大），既平滑又能快速追上进度。
  let queue = ''
  let revealTimer = null
  let revealDone = false
  let cancelled = false

  const finish = () => {
    if (cancelled) return
    abortReveal = null
    assistant.pending = false
    streaming.value = false
    toolStatus.value = ''
    controller = null
    if (!assistant.content) assistant.content = '抱歉，本次没有生成回答，请重试。'
    persistHistory()
    scrollToBottom(true)
  }

  const pumpReveal = () => {
    revealTimer = null
    if (cancelled) return
    if (queue) {
      const step = queue.length > 240 ? Math.ceil(queue.length / 10)
        : queue.length > 60 ? Math.ceil(queue.length / 20)
          : 1
      assistant.content += queue.slice(0, step)
      queue = queue.slice(step)
      scrollToBottom()
    }
    if (queue) {
      revealTimer = setTimeout(pumpReveal, 30)
    } else if (revealDone) {
      finish()
    }
  }

  const scheduleReveal = () => {
    if (!revealTimer) revealTimer = setTimeout(pumpReveal, 20)
  }

  abortReveal = () => {
    cancelled = true
    if (revealTimer) clearTimeout(revealTimer)
    revealTimer = null
    queue = ''
    revealDone = true
  }

  // 失败（限流/网络/服务端错误）：立即结束流式状态，移除空的“…”气泡
  const failAnswer = (message) => {
    abortReveal?.()
    abortReveal = null
    assistant.pending = false
    streaming.value = false
    toolStatus.value = ''
    controller = null
    errorText.value = message || '回答失败，请稍后重试'
    if (!String(assistant.content || '').trim()) {
      const idx = messages.value.indexOf(assistant)
      if (idx >= 0) messages.value.splice(idx, 1)
    }
    persistHistory()
  }

  const handlers = {
    onMessage: (frame) => {
      if (frame.type === 'tool_call' && frame.status === 'running') {
        toolStatus.value = toolRunningText(frame.toolName)
        upsertToolStep(assistant, {
          id: frame.toolCallId || frame.toolName,
          name: frame.toolName,
          status: 'running',
          detail: frame.showMsg || frame.toolParams || ''
        })
        return
      }
      if (frame.type === 'tool_result') {
        toolStatus.value = ''
        upsertToolStep(assistant, {
          id: frame.toolCallId || frame.toolName,
          name: frame.toolName,
          status: frame.status === 'failed' ? 'failed' : 'completed',
          detail: frame.showMsg || ''
        })
        return
      }
      if (frame.type === 'content') {
        toolStatus.value = ''
        queue += frame.content || ''
        scheduleReveal()
      } else if (frame.type === 'error') {
        failAnswer(frame.error || '回答失败')
      }
    },
    onError: (e) => {
      failAnswer(e?.message || '网络异常，请稍后重试')
    },
    onComplete: () => {
      revealDone = true
      if (!queue && !revealTimer) finish()
    }
  }

  controller = isGlobal.value
    ? await askBlog(payload, handlers)
    : await askCompanion(props.slug, payload, { ...handlers, accessToken: props.accessToken })
}

function stop() {
  abortReveal?.()
  abortReveal = null
  controller?.abort()
  controller = null
  streaming.value = false
  toolStatus.value = ''
  const last = messages.value[messages.value.length - 1]
  if (last) last.pending = false
  persistHistory()
  if (last?.pending) {
    last.pending = false
    if (!last.content) last.content = '（已停止）'
  }
}

function syncDrawerSize() {
  isNarrow.value = window.innerWidth <= 720
  applyDrawerWidth()
  // 视口变化后重判遮挡：宽屏下不再相交时恢复显示
  if (isGlobal.value) setFabHidden(fabOverlapsContent())
}

function readDrawerWidth() {
  try {
    const saved = Number(localStorage.getItem(DRAWER_WIDTH_KEY))
    if (Number.isFinite(saved) && saved >= 320) return Math.min(saved, 900)
  } catch {
    // localStorage 不可用时用默认宽度
  }
  return DEFAULT_DRAWER_WIDTH
}

function persistDrawerWidth() {
  try {
    localStorage.setItem(DRAWER_WIDTH_KEY, String(drawerWidth.value))
  } catch {
    // 忽略持久化失败
  }
}

let resizeState = null
let resizeRaf = 0

function drawerElRef() {
  return document.querySelector('.companion-drawer.el-drawer')
}

// 拖拽期间直接改 DOM 宽度（不走 Vue 响应式），避免整棵消息树每帧重渲染
function applyDrawerWidth() {
  const el = drawerElRef()
  if (!el) return
  el.style.width = isNarrow.value ? '100%' : `${drawerWidth.value}px`
}

function startResize(e) {
  if (isNarrow.value) return
  const el = e.currentTarget?.closest('.el-drawer') || drawerElRef()
  if (!el) return
  const rect = el.getBoundingClientRect()
  resizeState = { startX: e.clientX, startWidth: rect.width, el, lastWidth: rect.width }
  document.body.classList.add('companion-resizing')
  try {
    e.currentTarget?.setPointerCapture?.(e.pointerId)
  } catch {
    // 合成事件/无效 pointerId 时忽略，仍然通过 window 监听拖动
  }
  window.addEventListener('pointermove', onResizeMove)
  window.addEventListener('pointerup', endResize, { once: true })
  e.preventDefault()
}

function onResizeMove(e) {
  if (!resizeState) return
  resizeState.lastX = e.clientX
  if (resizeRaf) return
  resizeRaf = requestAnimationFrame(() => {
    resizeRaf = 0
    if (!resizeState) return
    const max = Math.min(900, window.innerWidth - 80)
    const next = Math.round(
      Math.max(320, Math.min(max, resizeState.startWidth + resizeState.startX - resizeState.lastX))
    )
    resizeState.lastWidth = next
    resizeState.el.style.width = `${next}px`
  })
}

function endResize() {
  if (!resizeState) return
  if (resizeRaf) {
    cancelAnimationFrame(resizeRaf)
    resizeRaf = 0
  }
  const final = resizeState.lastWidth
  resizeState = null
  document.body.classList.remove('companion-resizing')
  window.removeEventListener('pointermove', onResizeMove)
  drawerWidth.value = final
  persistDrawerWidth()
}

function resetWidth() {
  drawerWidth.value = DEFAULT_DRAWER_WIDTH
  persistDrawerWidth()
  applyDrawerWidth()
}

const TOOL_LABELS = {
  hotspot_search: '联网搜索',
  web_search_tool: '联网搜索',
  hotspot_fetch: '抓取网页',
  blog_search_articles: '检索博客',
  blog_read_article: '读取文章',
  wiki_search_pages: '检索知识库',
  wiki_read_page: '读取知识库页面'
}

function toolLabel(name) {
  return TOOL_LABELS[name] || name || '工具调用'
}

function toolRunningText(name) {
  return `正在${toolLabel(name)}…`
}

function toolStepStatus(status) {
  if (status === 'running') return '进行中…'
  if (status === 'failed') return '失败'
  return '已完成'
}

function upsertToolStep(message, step) {
  if (!message.tools) message.tools = []
  const found = message.tools.find((s) => s.id === step.id)
  if (found) {
    Object.assign(found, step)
  } else {
    message.tools.push({ ...step })
  }
}

// 抽屉完成展开后再聚焦：Element Plus 会先把焦点放到自己的 sr-focus 锚点
function focusComposer() {
  inputRef.value?.focus?.()
}

// 划词提问入口：带着选中原文打开面板
const QUOTE_MAX_CHARS = 1200

function openWithQuote(text) {
  // 超长选区只截取前 1200 字作为追问上下文，避免把整篇正文塞进模型
  const cleaned = String(text || '').replace(/\s+/g, ' ').trim().slice(0, QUOTE_MAX_CHARS)
  if (cleaned) quote.value = cleaned
  open.value = true
}

defineExpose({ openWithQuote })

// 同一组件在文章间切换时：先保存上一篇，再加载新文章的历史
watch(
  () => [props.mode, props.slug],
  ([mode, slug], [oldMode, oldSlug]) => {
    persistHistory(historyKeyFor(oldMode, oldSlug))
    loadHistory()
    initSession()
  }
)

watch(open, (value) => {
  if (!value) quote.value = ''
  if (value) {
    scrollToBottom()
    probePublicKb()
  } else {
    // 关闭后焦点归还悬浮钮，避免落回 body
    fabTriggerRef.value?.focus?.()
  }
})

onMounted(() => {
  loadHistory()
  initSession()
  syncDrawerSize()
  fabLastY = window.scrollY
  window.addEventListener('resize', syncDrawerSize)
  window.addEventListener('scroll', onFabAvoidScroll, { passive: true })
})

onBeforeUnmount(() => {
  persistHistory()
  endResize()
  window.removeEventListener('resize', syncDrawerSize)
  window.removeEventListener('scroll', onFabAvoidScroll)
  if (fabIdleTimer) clearTimeout(fabIdleTimer)
  if (fabGoneTimer) clearTimeout(fabGoneTimer)
  controller?.abort()
})
</script>

<style scoped>
.quote-chip {
  display: flex;
  align-items: center;
  gap: 6px;
  margin-bottom: 8px;
  padding: 6px 10px;
  border-radius: 8px;
  background: var(--bp-accent-soft, rgba(64, 158, 255, 0.1));
  border: 1px solid var(--bp-accent-line, rgba(64, 158, 255, 0.3));
  font-size: 12px;
}

.quote-mark {
  flex-shrink: 0;
  font-family: var(--bp-mono, monospace);
  font-size: 10.5px;
  color: var(--bp-accent-text, var(--el-color-primary));
}

.quote-text {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--bp-text-muted, var(--el-text-color-secondary));
}

.quote-remove {
  flex-shrink: 0;
  border: none;
  background: transparent;
  color: var(--bp-text-faint, var(--el-text-color-placeholder));
  cursor: pointer;
  font-size: 12px;
}
.companion-trigger {
  position: fixed;
  right: 28px;
  bottom: 28px;
  z-index: 40;
  display: flex;
  align-items: center;
  gap: 6px;
  height: 48px;
  padding: 0 18px;
  border: none;
  border-radius: 999px;
  cursor: pointer;
  color: #fff;
  background: linear-gradient(135deg, var(--el-color-primary), color-mix(in srgb, var(--el-color-primary) 55%, #7c3aed));
  box-shadow: 0 12px 30px color-mix(in srgb, var(--el-color-primary) 35%, transparent);
  transition: transform 0.2s ease, box-shadow 0.2s ease, opacity 0.24s ease, visibility 0s;
}

.companion-trigger:hover {
  transform: translateY(-2px);
  box-shadow: 0 16px 36px color-mix(in srgb, var(--el-color-primary) 45%, transparent);
}

/* 避让隐藏态：整体滑到视口下方并淡出，visibility 延迟到过渡结束后再生效；
   放在 :hover 之后，同特异性下覆盖 hover 位移。
   过渡落定（300ms）后补 is-fab-gone → display:none，rect 归零 */
.companion-trigger.is-fab-hidden {
  opacity: 0;
  transform: translateY(calc(100vh + 100% + 40px));
  visibility: hidden;
  pointer-events: none;
  transition: transform 0.24s ease, opacity 0.24s ease, box-shadow 0.2s ease,
    visibility 0s linear 0.24s;
}

.companion-trigger.is-fab-gone {
  display: none;
}

@media (prefers-reduced-motion: reduce) {
  .companion-trigger,
  .companion-trigger.is-fab-hidden {
    transition: none;
  }
}

.trigger-icon {
  font-size: 18px;
}

.trigger-label {
  font-size: 14px;
  font-weight: 600;
  letter-spacing: 0.04em;
}

.panel {
  position: relative;
  display: flex;
  flex-direction: column;
  height: 100%;
  background: var(--el-bg-color);
}

/* 左侧拖拽调宽 */
.drawer-resizer {
  position: absolute;
  left: 0;
  top: 0;
  bottom: 0;
  width: 10px;
  z-index: 6;
  cursor: col-resize;
  touch-action: none;
}

.drawer-resizer::after {
  content: '';
  position: absolute;
  left: 3px;
  top: 50%;
  transform: translateY(-50%);
  width: 3px;
  height: 52px;
  border-radius: 999px;
  background: transparent;
  transition: background 0.15s ease;
}

.drawer-resizer:hover::after,
.drawer-resizer:active::after {
  background: var(--el-border-color-darker, var(--el-border-color));
}

:global(body.companion-resizing) {
  cursor: col-resize;
  user-select: none;
}

:global(body.companion-resizing .companion-drawer.el-drawer) {
  transition: none !important;
}

/* 工具调用步骤 */
.tool-steps {
  display: flex;
  flex-direction: column;
  gap: 4px;
  margin-bottom: 8px;
}

.tool-step {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.tool-step-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--el-color-primary);
  flex-shrink: 0;
}

.tool-step.is-running .tool-step-dot {
  animation: tool-pulse 1s ease-in-out infinite;
}

.tool-step.is-completed .tool-step-dot {
  background: var(--el-color-success);
}

.tool-step.is-failed .tool-step-dot {
  background: var(--el-color-danger);
}

.tool-step-status {
  color: var(--el-text-color-placeholder);
}

@keyframes tool-pulse {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.35; }
}

.panel-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  padding: 18px 20px;
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.panel-title {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  min-width: 0;
}

.ai-dot {
  width: 9px;
  height: 9px;
  margin-top: 7px;
  border-radius: 50%;
  background: var(--el-color-primary);
  box-shadow: 0 0 0 4px color-mix(in srgb, var(--el-color-primary) 16%, transparent);
  flex-shrink: 0;
}

.panel-title strong {
  font-size: 15px;
  color: var(--el-text-color-primary);
}

.panel-title p {
  margin: 4px 0 0;
  font-size: 12px;
  line-height: 1.5;
  color: var(--el-text-color-placeholder);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.panel-body {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  padding: 18px 20px;
}

.welcome {
  padding: 14px 16px;
  border-radius: 14px;
  background: color-mix(in srgb, var(--el-color-primary) 5%, transparent);
  color: var(--el-text-color-secondary);
  font-size: 13px;
  line-height: 1.75;
}

.welcome p {
  margin: 0 0 6px;
}

.suggestions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 10px;
}

.suggestions button {
  padding: 4px 10px;
  font-size: 12px;
  border-radius: 999px;
  border: 1px solid var(--el-border-color-lighter);
  background: var(--el-bg-color);
  color: var(--el-text-color-regular);
  cursor: pointer;
}

.suggestions button:hover {
  color: var(--el-color-primary);
  border-color: color-mix(in srgb, var(--el-color-primary) 45%, transparent);
}

.message {
  margin-top: 16px;
}

.message.user {
  display: flex;
  justify-content: flex-end;
}

.user-bubble {
  max-width: 86%;
  padding: 10px 14px;
  border-radius: 14px 14px 4px 14px;
  background: var(--el-color-primary);
  color: #fff;
  font-size: 14px;
  line-height: 1.65;
  white-space: pre-wrap;
  word-break: break-word;
}

.assistant-block {
  position: relative;
  padding: 12px 14px;
  border-radius: 14px 14px 14px 4px;
  background: var(--el-fill-color-lighter);
  font-size: 14px;
}

.assistant-block :deep(.blog-article) {
  font-size: 14px !important;
  line-height: 1.75 !important;
}

.assistant-block :deep(.blog-article h1),
.assistant-block :deep(.blog-article h2),
.assistant-block :deep(.blog-article h3) {
  font-size: 15px;
  margin: 14px 0 8px;
}

.assistant-block :deep(.blog-article p) {
  margin: 8px 0;
}

.assistant-block :deep(.blog-article .blog-code-block) {
  margin: 10px 0;
}

.cursor {
  display: inline-block;
  width: 7px;
  height: 15px;
  margin-left: 2px;
  vertical-align: text-bottom;
  background: var(--el-color-primary);
  animation: blink 1s step-end infinite;
}

@keyframes blink {
  50% { opacity: 0; }
}

.panel-footer {
  padding: 14px 20px 18px;
  border-top: 1px solid var(--el-border-color-lighter);
}

.panel-error {
  margin-bottom: 8px;
  font-size: 12.5px;
  color: var(--el-color-danger);
}

.footer-actions {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-top: 10px;
}

.hint {
  font-size: 11.5px;
  color: var(--el-text-color-placeholder);
}
</style>
