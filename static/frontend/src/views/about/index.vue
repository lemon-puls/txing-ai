<template>
  <div class="about-page">
    <!-- 首屏：蓝天云海 + HUD 名片舱 + 快捷问 AI -->
    <AboutHero
      :hero-data="heroData"
      :skills="skillSets"
      :projects-count="projects.length"
      :timeline="timeline"
      :contact-links="contactView.links"
      :film="filmData"
      @ask-ai="askFromHero"
    />

    <!-- 吸顶速览导航：紧跟首屏文档流，CSS sticky 贴顶，不遮挡首屏内容 -->
    <div class="subnav-sticky">
      <div class="subnav-inner">
        <a href="#" class="subnav-brand" @click.prevent="backToTop">
          <span class="brand-avatar">{{ heroInitial }}</span>
          <span class="brand-name">{{ heroData.name }}</span>
        </a>

        <nav class="subnav-links" aria-label="页面区块导航">
          <a
            v-for="item in navItems"
            :key="item.id"
            :href="`#${item.id}`"
            class="subnav-link"
            :class="{ active: activeSection === item.id, 'is-ai': item.ai }"
            :aria-current="activeSection === item.id ? 'location' : undefined"
            @click.prevent="scrollToSection(item.id)"
          >
            <i v-if="item.ai" class="ai-spark" aria-hidden="true"></i>{{ item.label }}
          </a>
        </nav>

        <button type="button" class="subnav-cta" @click="scrollToSection('contact')">
          联系我
        </button>
      </div>
    </div>

    <main class="about-body">
      <!-- 01 AI 问答：紧跟首屏第一位，招聘者进来即可基于 AI 快速了解作者 -->
      <section id="ask" class="about-section ask-section">
        <SectionHeader
          index="01"
          eyebrow="Ask My AI · 30s 了解我"
          title="问问我吧"
          subtitle="AI 已通读我的全部项目细节、技术栈与工程经历——比起翻简历，直接问它更快"
        />
        <div class="ask-shell" v-reveal>
          <AskPanel ref="askPanelRef" />
        </div>
      </section>

      <!-- 02 为什么选择我：痛点提问 → 我的答案（攻心结构，紧跟 AI 问答） -->
      <ReasonsSection :reasons="whyChooseMe" />

      <!-- 03 精选作品 -->
      <ProjectsSection :projects="projects" :loading="loading" />

      <!-- 04 核心能力 -->
      <CapabilitySection :skills="skillSets" />

      <!-- 05 成长轨迹 -->
      <TimelineSection :timeline="timeline" />
    </main>

    <!-- 05 联系与页脚 -->
    <ContactFooter :contact="contactView" :name="heroData.name" />
  </div>
</template>

<script setup name="AboutPage">
import { computed, nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import { Monitor, Message } from '@element-plus/icons-vue'
import { defaultApi } from '@/api'
import { resolveIcon } from '@/utils/iconResolver.js'
import AskPanel from '@/components/wiki/AskPanel.vue'
import AboutHero from './components/AboutHero.vue'
import SectionHeader from './components/SectionHeader.vue'
import ProjectsSection from './components/ProjectsSection.vue'
import ReasonsSection from './components/ReasonsSection.vue'
import CapabilitySection from './components/CapabilitySection.vue'
import TimelineSection from './components/TimelineSection.vue'
import ContactFooter from './components/ContactFooter.vue'
import { vReveal } from './reveal.js'

const loading = ref(true)
const heroData = ref({
  avatarText: '',
  avatarImage: '',
  statusText: '',
  name: '',
  subtitle: '',
  quickQuestions: []
})

const skills = ref([])
const projectsRaw = ref([])
const timelineRaw = ref([])
const whyChooseMe = ref([])
const filmData = ref(null)

const contactData = ref({
  title: '',
  desc: '',
  links: []
})

const heroInitial = computed(() =>
  (heroData.value.avatarText || heroData.value.name || '·').trim().slice(0, 1).toUpperCase()
)

const skillSets = computed(() =>
  skills.value.map((s) => ({
    category: s.category,
    icon: resolveIcon(s.iconKey) || Monitor,
    tags: s.tags || [],
    level: s.level,
    sort: s.sort
  }))
)

const projects = computed(() =>
  projectsRaw.value.map((p) => ({
    ...p,
    icon: resolveIcon(p.iconKey) || Monitor,
    gradient: `project-gradient-${p.gradient || 1}`,
    category: p.category || 'company',
    // url 为后端读取时签名的临时地址；仅保留有效项
    coverMedia: (p.coverMedia || [])
      .map((m) => ({ type: m.type || 'image', url: m.url }))
      .filter((m) => m.url)
  }))
)

const timeline = computed(() =>
  timelineRaw.value.map((t) => ({
    ...t,
    tags: t.tags || []
  }))
)

const contactView = computed(() => ({
  title: contactData.value.title,
  desc: contactData.value.desc,
  links: (contactData.value.links || []).map((l) => ({
    ...l,
    icon: resolveIcon(l.iconKey) || Message
  }))
}))

const loadAboutSnapshot = async () => {
  loading.value = true
  try {
    const res = await defaultApi.apiAboutGet()
    if (res?.code === 0 && res.data) {
      const data = res.data
      if (data.hero) {
        heroData.value = {
          avatarText: data.hero.avatarText || '',
          avatarImage: data.hero.avatarImage || '',
          statusText: data.hero.statusText || '',
          name: data.hero.name || '',
          subtitle: data.hero.subtitle || '',
          quickQuestions: data.hero.quickQuestions || []
        }
      }
      whyChooseMe.value = (data.reasons || []).map((r) => ({
        id: r.id,
        emoji: r.emoji,
        title: r.title,
        desc: r.desc,
        tags: r.tags || [],
        stats: r.stats || [],
        question: r.question || null,
        points: r.points || []
      }))
      skills.value = data.skills || []
      projectsRaw.value = data.projects || []
      timelineRaw.value = data.timeline || []
      filmData.value =
        data.film &&
        data.film.enabled !== false &&
        data.film.content &&
        Object.keys(data.film.content).length
          ? data.film
          : null
      if (data.contact) {
        contactData.value = {
          title: data.contact.title || '',
          desc: data.contact.desc || '',
          links: data.contact.links || []
        }
      }
    }
  } catch (err) {
    console.error('[About] 加载关于我数据失败：', err)
  } finally {
    loading.value = false
  }
}

// ===== 吸顶导航与 scrollspy =====
const askPanelRef = ref(null)

// 首屏「快捷问 AI」：滚动到问答区并直接发问
// Hero quick-ask: scroll to the AI section and start the conversation immediately
const askFromHero = async (question) => {
  activeSection.value = 'ask'
  document.getElementById('ask')?.scrollIntoView({ behavior: 'smooth', block: 'start' })
  await nextTick()
  askPanelRef.value?.ask(question)
}

const navItems = [
  { id: 'ask', label: 'AI 问答', ai: true },
  { id: 'why', label: '为什么选择我' },
  { id: 'projects', label: '精选作品' },
  { id: 'skills', label: '核心能力' },
  { id: 'journey', label: '成长轨迹' },
  { id: 'contact', label: '联系方式' }
]
const activeSection = ref('ask')
let scrollRaf = null

const updateScrollSpy = () => {
  scrollRaf = null
  const threshold = 120
  let current = ''
  for (const item of navItems) {
    const el = document.getElementById(item.id)
    if (el && el.getBoundingClientRect().top <= threshold) current = item.id
  }
  // 接近页面底部时锁定「联系方式」
  if (window.innerHeight + window.scrollY >= document.documentElement.scrollHeight - 40) {
    current = 'contact'
  }
  if (current && current !== activeSection.value) {
    activeSection.value = current
    // 横向滚动容器内让当前激活项居中露出（只改横向 scrollLeft，不引起页面纵向跳动）
    const activeLink = document.querySelector(`.subnav-link[href="#${current}"]`)
    const track = activeLink?.parentElement
    if (activeLink && track && track.scrollWidth > track.clientWidth) {
      track.scrollTo({
        left: activeLink.offsetLeft - track.clientWidth / 2 + activeLink.clientWidth / 2,
        behavior: 'smooth'
      })
    }
  }
}

const onScroll = () => {
  if (scrollRaf == null) scrollRaf = requestAnimationFrame(updateScrollSpy)
}

const scrollToSection = (id) => {
  activeSection.value = id
  document.getElementById(id)?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

const backToTop = () => window.scrollTo({ top: 0, behavior: 'smooth' })

onMounted(async () => {
  window.addEventListener('scroll', onScroll, { passive: true })
  updateScrollSpy()
  await loadAboutSnapshot()
  updateScrollSpy()
})

onBeforeUnmount(() => {
  window.removeEventListener('scroll', onScroll)
  if (scrollRaf != null) cancelAnimationFrame(scrollRaf)
})
</script>

<style lang="scss">
// 页面级设计令牌（非 scoped：CSS 变量沿 DOM 继承给所有子组件；选择器均以 .about-page 限定，不污染全局）
// Page tokens scoped under .about-page; CSS custom properties cascade to all child components
.about-page {
  --ab-bg: #f6f7fb;
  --ab-surface: #ffffff;
  --ab-surface-2: #f0f3f9;
  --ab-ink: #0c1324;
  --ab-muted: #59647c;
  --ab-line: rgba(15, 23, 42, 0.09);
  --ab-accent: #2563eb;
  --ab-font-mono: 'JetBrains Mono', 'SFMono-Regular', Consolas, 'Liberation Mono', Menlo, monospace;

  position: relative;
  width: 100%;
  background: var(--ab-bg);
  color: var(--ab-ink);
  font-family: 'Inter', -apple-system, BlinkMacSystemFont, 'PingFang SC', 'Hiragino Sans GB', 'Microsoft YaHei', 'Segoe UI', sans-serif;
  overflow-x: clip;

  .about-body {
    max-width: 1200px;
    margin: 0 auto;
  }

  .about-section {
    padding: 40px 32px 56px;
    scroll-margin-top: 72px;
  }

  .ask-section {
    padding-top: 28px;
  }

  .ask-shell {
    border-radius: 24px;
    overflow: hidden;
  }

  // 滚动入场过渡（v-reveal 指令驱动）
  .ab-reveal {
    opacity: 0;
    transform: translateY(20px);
    transition:
      opacity 0.65s cubic-bezier(0.22, 1, 0.36, 1),
      transform 0.65s cubic-bezier(0.22, 1, 0.36, 1);

    &.is-revealed {
      opacity: 1;
      transform: translateY(0);
    }
  }

  a:focus-visible,
  button:focus-visible,
  [role='button']:focus-visible {
    outline: 2px solid var(--ab-accent);
    outline-offset: 3px;
  }
}

html.dark .about-page {
  --ab-bg: #0a0f1c;
  --ab-surface: #111829;
  --ab-surface-2: #182136;
  --ab-ink: #eef3fc;
  --ab-muted: #9aa8c2;
  --ab-line: rgba(226, 232, 240, 0.09);
  --ab-accent: #60a5fa;
}

@media (prefers-reduced-motion: reduce) {
  .about-page .ab-reveal {
    opacity: 1 !important;
    transform: none !important;
    transition: none !important;
  }
}

// 吸顶速览导航
.subnav-sticky {
  position: sticky;
  top: 0;
  z-index: 60;
  background: color-mix(in srgb, var(--ab-bg) 86%, transparent);
  backdrop-filter: blur(16px) saturate(1.4);
  -webkit-backdrop-filter: blur(16px) saturate(1.4);
  border-bottom: 1px solid var(--ab-line);

  .subnav-inner {
    max-width: 1200px;
    height: 62px;
    margin: 0 auto;
    padding: 0 32px;
    display: flex;
    align-items: center;
    gap: 24px;
  }

  .subnav-brand {
    display: inline-flex;
    align-items: center;
    gap: 10px;
    text-decoration: none;
    color: var(--ab-ink);
    flex-shrink: 0;

    .brand-avatar {
      width: 30px;
      height: 30px;
      border-radius: 8px;
      display: grid;
      place-items: center;
      font-size: 14px;
      font-weight: 800;
      color: #fff;
      background: linear-gradient(135deg, #3b82f6, #1d4ed8);
    }

    .brand-name {
      font-size: 14.5px;
      font-weight: 700;
      letter-spacing: -0.01em;
    }
  }

  .subnav-links {
    display: flex;
    align-items: center;
    gap: 4px;
    margin-left: auto;
    overflow-x: auto;
    scrollbar-width: none;

    &::-webkit-scrollbar { display: none; }
  }

  .subnav-link {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 7px 13px;
    border-radius: 8px;
    font-size: 13.5px;
    font-weight: 500;
    color: var(--ab-muted);
    text-decoration: none;
    white-space: nowrap;
    transition: color 0.2s ease, background 0.2s ease;

    .ai-spark {
      width: 6px;
      height: 6px;
      border-radius: 50%;
      background: var(--ab-accent);
      box-shadow: 0 0 0 3px color-mix(in srgb, var(--ab-accent) 18%, transparent);
    }

    &:hover {
      color: var(--ab-ink);
      background: color-mix(in srgb, var(--ab-ink) 5%, transparent);
    }

    &.active {
      color: var(--ab-accent);
      font-weight: 600;
      background: color-mix(in srgb, var(--ab-accent) 11%, transparent);
    }
  }

  .subnav-cta {
    flex-shrink: 0;
    height: 36px;
    padding: 0 16px;
    border-radius: 9px;
    border: none;
    background: var(--ab-ink);
    color: var(--ab-bg);
    font-family: inherit;
    font-size: 13px;
    font-weight: 600;
    cursor: pointer;
    transition: opacity 0.2s ease, transform 0.2s ease;

    &:hover {
      opacity: 0.88;
      transform: translateY(-1px);
    }
  }
}

@media (max-width: 768px) {
  .about-page .about-section {
    padding: 28px 20px 40px;
    scroll-margin-top: 64px;
  }

  .subnav-sticky {
    .subnav-inner {
      padding: 0 16px;
      gap: 12px;
      height: 56px;
    }

    .brand-name {
      display: none;
    }

    .subnav-links {
      margin-left: 0;
      flex: 1;
      min-width: 0;
    }

    .subnav-link {
      padding: 6px 10px;
      font-size: 12.5px;
    }

    // 移动端导航链接里已有「联系方式」，隐藏右侧重复 CTA 给链接让位
    .subnav-cta {
      display: none;
    }
  }
}
</style>
