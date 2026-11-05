<template>
  <div class="companion">
    <el-tooltip :content="isGlobal ? '问博客 / 知识库' : 'AI 阅读伴侣'" placement="left">
      <button type="button" class="companion-trigger" @click="open = true">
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
    >
      <div class="panel">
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
            <p>{{ isGlobal ? '试试这些问题：' : '可以基于本文内容回答问题，例如：' }}</p>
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
                <MarkdownViewer :content="msg.content || (msg.pending ? '…' : '')" theme="minimal" />
                <span v-if="msg.pending" class="cursor"></span>
              </div>
            </template>
          </div>
        </div>

        <footer class="panel-footer">
          <div v-if="errorText" class="panel-error">{{ errorText }}</div>
          <el-input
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
const messages = ref([])
const streaming = ref(false)
const errorText = ref('')
const bodyRef = ref(null)
const sessionId = ref('')
const drawerSize = ref('420px')
const toolStatus = ref('')
let controller = null

// 公开知识库探测：首次打开抽屉时请求一次，组件生命周期内缓存。
// 未知（null）按「有知识库」处理，失败静默，不影响问答主流程。
const publicKbTotal = ref(null)
const kbProbed = ref(false)
const kbEmpty = computed(() => isGlobal.value && publicKbTotal.value === 0)

const welcomeText = computed(() => {
  if (!isGlobal.value) return '我是这篇文章的 AI 阅读伴侣。'
  return kbEmpty.value
    ? '知识库正在建设中，目前可以就博客文章提问。'
    : '我可以在已发布的博客文章与知识库中查找答案。'
})

const footerHint = computed(() => {
  if (!isGlobal.value) return '回答仅基于本文内容'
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

function initSession() {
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

function scrollToBottom() {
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
  messages.value.push({ role: 'user', content: question })
  const assistant = { role: 'assistant', content: '', pending: true }
  messages.value.push(assistant)
  input.value = ''
  streaming.value = true
  scrollToBottom()

  const payload = { sessionId: sessionId.value, question, history }
  const handlers = {
    onMessage: (frame) => {
      if (frame.type === 'tool_call' && frame.status === 'running') {
        toolStatus.value = '正在检索博客与知识库…'
        return
      }
      if (frame.type === 'tool_result') {
        toolStatus.value = ''
        return
      }
      if (frame.type === 'content') {
        toolStatus.value = ''
        assistant.content += frame.content || ''
        scrollToBottom()
      } else if (frame.type === 'error') {
        errorText.value = frame.error || '回答失败'
      }
    },
    onError: (e) => {
      errorText.value = e?.message || '网络异常，请稍后重试'
    },
    onComplete: () => {
      assistant.pending = false
      streaming.value = false
      toolStatus.value = ''
      controller = null
      if (!assistant.content) assistant.content = '抱歉，本次没有生成回答，请重试。'
      scrollToBottom()
    }
  }

  controller = isGlobal.value
    ? await askBlog(payload, handlers)
    : await askCompanion(props.slug, payload, { ...handlers, accessToken: props.accessToken })
}

function stop() {
  controller?.abort()
  controller = null
  streaming.value = false
  toolStatus.value = ''
  const last = messages.value[messages.value.length - 1]
  if (last?.pending) {
    last.pending = false
    if (!last.content) last.content = '（已停止）'
  }
}

function syncDrawerSize() {
  drawerSize.value = window.innerWidth <= 720 ? '100%' : '420px'
}

watch(open, (value) => {
  if (value) {
    scrollToBottom()
    probePublicKb()
  }
})

onMounted(() => {
  initSession()
  syncDrawerSize()
  window.addEventListener('resize', syncDrawerSize)
})

onBeforeUnmount(() => {
  window.removeEventListener('resize', syncDrawerSize)
  controller?.abort()
})
</script>

<style scoped>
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
  transition: transform 0.2s ease, box-shadow 0.2s ease;
}

.companion-trigger:hover {
  transform: translateY(-2px);
  box-shadow: 0 16px 36px color-mix(in srgb, var(--el-color-primary) 45%, transparent);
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
  display: flex;
  flex-direction: column;
  height: 100%;
  background: var(--el-bg-color);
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
