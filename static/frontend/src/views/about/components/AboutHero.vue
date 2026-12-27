<template>
  <section ref="heroRef" class="about-hero">
    <!-- 原「蓝天组件」：WebGL 云海天空（亮色为晴朗蓝天白云、暗色为夜蓝月晕），自带鼠标视差与阵风 -->
    <!-- Original CloudSky component: WebGL cloud dome (clear blue day sky in light, night-blue in dark) -->
    <CloudSky class="hero-sky" />
    <div class="hero-veil" aria-hidden="true"></div>

    <div class="hero-inner">
      <div class="hero-main">
        <div class="hero-copy">
          <p class="hero-kicker">PORTFOLIO <span>/</span> 你好，我是</p>
          <h1 class="hero-name">{{ heroData.name }}</h1>

          <p v-if="heroData.subtitle" class="hero-subtitle">
            <template v-if="roleSegments.length > 1">
              <span v-for="(seg, i) in roleSegments" :key="seg" class="role-item">
                {{ seg }}<i v-if="i < roleSegments.length - 1" class="role-sep">·</i>
              </span>
            </template>
            <template v-else>{{ heroData.subtitle }}</template>
          </p>

          <div class="hero-actions">
            <button type="button" class="hero-btn hero-btn-primary" @click="scrollToId('ask')">
              <span class="ai-btn-spark"><el-icon><MagicStick /></el-icon></span>
              <span>问 AI 了解我</span>
            </button>
            <button type="button" class="hero-btn hero-btn-secondary" @click="scrollToId('projects')">
              <span>查看代表项目</span>
              <el-icon><ArrowDown /></el-icon>
            </button>
            <button type="button" class="hero-btn hero-btn-ghost" @click="scrollToId('contact')">
              联系我
            </button>
            <a
              v-if="githubUrl"
              :href="githubUrl"
              target="_blank"
              rel="noopener noreferrer"
              class="hero-icon-link"
              title="GitHub 主页 / 仓库"
              aria-label="GitHub"
            >
              <component :is="githubIcon" />
            </a>
          </div>

          <!-- 快捷提问：点击直接滚到「问问我吧」并自动发问 -->
          <div v-if="quickQuestions.length" class="hero-quick-ask">
            <span class="qa-label">试试问：</span>
            <button
              v-for="q in quickQuestions"
              :key="q"
              type="button"
              class="qa-chip"
              @click="emit('ask-ai', q)"
            >
              {{ q }}
            </button>
          </div>
        </div>

        <!-- 右侧：自我介绍影片（进入页面自动播放，由后台「自我介绍影片」配置驱动） -->
        <div v-if="film" class="hero-visual">
          <AboutIntroFilm class="hero-film" :film="film" :projects-count="projectsCount" />
        </div>
      </div>

      <!-- 底部指标栏：均由后台数据实时汇总，零硬编码 -->
      <div v-if="metrics.length" class="hero-metrics">
        <div v-for="m in metrics" :key="m.label" class="metric-item">
          <span class="metric-value">{{ m.value }}<small>{{ m.unit }}</small></span>
          <span class="metric-label">{{ m.label }}</span>
        </div>
        <div class="metric-hint" aria-hidden="true">
          <span class="hint-line"></span>
          <span>向下探索完整履历</span>
        </div>
      </div>
    </div>

    <!-- 底部柔化过渡带：从天空平滑融入下方编辑式阅读区 -->
    <div class="hero-fade" aria-hidden="true"></div>
  </section>
</template>

<script setup>
import { computed } from 'vue'
import { ArrowDown, MagicStick } from '@element-plus/icons-vue'
import { resolveIcon } from '@/utils/iconResolver.js'
import CloudSky from '@/components/CloudSky.vue'
import AboutIntroFilm from './AboutIntroFilm.vue'

const props = defineProps({
  heroData: { type: Object, required: true },
  skills: { type: Array, default: () => [] },
  projectsCount: { type: Number, default: 0 },
  timeline: { type: Array, default: () => [] },
  contactLinks: { type: Array, default: () => [] },
  film: { type: Object, default: null }
})
const emit = defineEmits(['ask-ai'])

const quickQuestions = computed(() => props.heroData.quickQuestions || [])

const roleSegments = computed(() =>
  (props.heroData.subtitle || '')
    .split(/\s*[/|｜]\s*/)
    .map((s) => s.trim())
    .filter(Boolean)
)

const githubIcon = computed(() => resolveIcon('Github'))
const githubUrl = computed(() => {
  const gh = props.contactLinks.find(
    (l) => l.url && (l.iconKey === 'Github' || l.url.includes('github.com'))
  )
  return gh?.url || ''
})

// 从第一条时间线里提取起始年份（形如 2021 / 2021.07 均兼容），提取不到则不展示该指标
const startYear = computed(() => {
  for (const item of props.timeline) {
    const m = String(item.time || '').match(/(20\d{2})/)
    if (m) return m[1]
  }
  return ''
})

const metrics = computed(() => {
  const list = [
    { value: String(props.projectsCount).padStart(2, '0'), unit: '+', label: '精选项目案例' },
    { value: String(props.skills.length).padStart(2, '0'), unit: '', label: '核心技术领域' }
  ]
  if (startYear.value) list.push({ value: startYear.value, unit: '', label: '工程实践起点' })
  return list
})

const scrollToId = (id) => {
  document.getElementById(id)?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}
</script>

<style scoped lang="scss">
.about-hero {
  // 亮色主题：晴朗蓝天 + 白色云海 → 墨蓝文字 / 白色玻璃面板（全部保证对比度）
  --hero-ink: #0a1734;
  --hero-subtitle: #12264d;
  --hero-sep: #2563eb;
  --hero-kicker: #0c2f74;
  --hero-name-bg: linear-gradient(110deg, #08142c 15%, #08142c 38%, #1d4ed8 48%, #4f46e5 52%, #08142c 62%, #08142c 85%);
  --hero-name-shadow: drop-shadow(0 10px 32px rgba(30, 64, 175, 0.18));
  --hero-chip-bg: rgba(255, 255, 255, 0.5);
  --hero-chip-border: rgba(15, 40, 90, 0.16);
  --hero-chip-ink: #14315f;
  --hero-chip-hover-bg: rgba(255, 255, 255, 0.82);
  --hero-chip-hover-border: rgba(37, 99, 235, 0.5);
  --hero-ghost-bg: rgba(255, 255, 255, 0.5);
  --hero-ghost-border: rgba(15, 40, 90, 0.2);
  --hero-ghost-ink: #0a1734;
  --hero-ghost-hover-bg: rgba(255, 255, 255, 0.82);
  --hero-ghost-hover-border: rgba(37, 99, 235, 0.55);
  --hero-metrics-bg: rgba(255, 255, 255, 0.6);
  --hero-metrics-border: rgba(37, 99, 235, 0.18);
  --hero-metrics-shadow: 0 18px 44px rgba(30, 64, 150, 0.14);
  --hero-metrics-value: #0a1734;
  --hero-metrics-unit: #2563eb;
  --hero-metrics-label: #33507f;
  --hero-metrics-hint: #44608f;

  // 暗色主题：夜蓝云穹 → 还原原深色玻璃质感
  html.dark & {
    --hero-ink: #f4f7ff;
    --hero-subtitle: #c2cde4;
    --hero-sep: #60a5fa;
    --hero-kicker: #7dd3fc;
    --hero-name-bg: linear-gradient(110deg, #ffffff 15%, #ffffff 38%, #8fd3ff 48%, #c4b5fd 52%, #ffffff 62%, #ffffff 85%);
    --hero-name-shadow: drop-shadow(0 0 28px rgba(96, 165, 250, 0.2));
    --hero-chip-bg: rgba(17, 30, 62, 0.55);
    --hero-chip-border: rgba(110, 156, 255, 0.2);
    --hero-chip-ink: #a9c2f5;
    --hero-chip-hover-bg: rgba(30, 58, 120, 0.45);
    --hero-chip-hover-border: rgba(96, 165, 250, 0.5);
    --hero-ghost-bg: rgba(255, 255, 255, 0.05);
    --hero-ghost-border: rgba(148, 163, 184, 0.3);
    --hero-ghost-ink: #e5edff;
    --hero-ghost-hover-bg: rgba(255, 255, 255, 0.09);
    --hero-ghost-hover-border: rgba(125, 211, 252, 0.55);
    --hero-metrics-bg: rgba(11, 21, 46, 0.52);
    --hero-metrics-border: rgba(120, 166, 255, 0.16);
    --hero-metrics-shadow: 0 0 0 rgba(0, 0, 0, 0);
    --hero-metrics-value: #f0f6ff;
    --hero-metrics-unit: #60a5fa;
    --hero-metrics-label: #9db0d6;
    --hero-metrics-hint: #8ea3cc;
  }

  position: relative;
  overflow: hidden;
  isolation: isolate;
  color: var(--hero-ink);
  background: linear-gradient(180deg, #4b93e8 0%, #b9d5f2 70%, #e6effc 100%);

  html.dark & {
    background: linear-gradient(180deg, #060d20 0%, #10204a 70%, #1a2a55 100%);
  }
}

// 云海背景：铺满整屏，向下柔和溶解进页面阅读底色
.hero-sky {
  z-index: 0;
  -webkit-mask-image: linear-gradient(to bottom, #000 0%, #000 72%, transparent 100%);
  mask-image: linear-gradient(to bottom, #000 0%, #000 72%, transparent 100%);
}

// 顶部轻雾：让亮色天空上的文字更沉稳，暗色下仅做极轻压暗
.hero-veil {
  position: absolute;
  inset: 0;
  z-index: 1;
  pointer-events: none;
  background:
    radial-gradient(80% 60% at 18% 20%, rgba(255, 255, 255, 0.32) 0%, transparent 60%),
    linear-gradient(180deg, rgba(255, 255, 255, 0.1) 0%, transparent 45%);

  html.dark & {
    background:
      radial-gradient(60% 50% at 75% 20%, rgba(43, 92, 255, 0.16) 0%, transparent 65%),
      linear-gradient(180deg, rgba(2, 6, 20, 0.18) 0%, transparent 45%);
  }
}

.hero-inner {
  position: relative;
  z-index: 3;
  max-width: 1220px;
  margin: 0 auto;
  padding: 48px 32px 40px;
}

.hero-main {
  display: grid;
  grid-template-columns: minmax(0, 0.9fr) minmax(0, 1.1fr);
  align-items: center;
  gap: 48px;
}

.hero-copy {
  min-width: 0;
}

.hero-kicker {
  margin: 0 0 6px;
  font-family: 'JetBrains Mono', 'SFMono-Regular', Consolas, monospace;
  font-size: 13px;
  font-weight: 600;
  letter-spacing: 0.22em;
  color: var(--hero-kicker);

  span {
    margin: 0 4px;
    opacity: 0.55;
  }
}

.hero-name {
  margin: 0;
  font-size: clamp(48px, 6.4vw, 84px);
  font-weight: 850;
  line-height: 1.08;
  letter-spacing: -0.03em;
  // 主题化渐变 + 入场两次流光扫过，定格后干净高级
  background: var(--hero-name-bg);
  background-size: 250% 100%;
  background-position: 100% 0;
  -webkit-background-clip: text;
  background-clip: text;
  -webkit-text-fill-color: transparent;
  animation: nameSheen 2.8s cubic-bezier(0.4, 0, 0.2, 1) 0.25s 2 both;
  filter: var(--hero-name-shadow);
}

.hero-subtitle {
  margin: 22px 0 0;
  font-size: clamp(16px, 1.6vw, 20px);
  line-height: 1.65;
  color: var(--hero-subtitle);
  font-weight: 500;

  .role-item {
    display: inline-flex;
    align-items: center;
  }

  .role-sep {
    margin: 0 12px;
    font-style: normal;
    color: var(--hero-sep);
    font-weight: 700;
  }
}

.hero-actions {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
  margin-top: 30px;
}

.hero-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 9px;
  height: 46px;
  padding: 0 20px;
  border-radius: 12px;
  font-family: inherit;
  font-size: 15px;
  font-weight: 600;
  cursor: pointer;
  transition: transform 0.25s ease, box-shadow 0.25s ease, background 0.25s ease, border-color 0.25s ease;

  &:focus-visible {
    outline: 2px solid #1d4ed8;
    outline-offset: 3px;
  }
}

.hero-btn-primary {
  border: 1px solid rgba(147, 197, 253, 0.5);
  background: linear-gradient(135deg, #2563eb 0%, #1d4ed8 100%);
  color: #fff;
  box-shadow: 0 10px 30px rgba(29, 78, 216, 0.4), inset 0 1px 0 rgba(255, 255, 255, 0.22);

  .el-icon {
    transition: transform 0.25s ease;
  }

  &:hover {
    transform: translateY(-2px);
    box-shadow: 0 14px 38px rgba(29, 78, 216, 0.5), inset 0 1px 0 rgba(255, 255, 255, 0.28);

    .el-icon {
      transform: translateY(2px);
    }
  }
}

.hero-btn-primary .ai-btn-spark {
  display: inline-flex;
  font-size: 16px;
}

.hero-btn-secondary {
  border: 1px solid rgba(37, 99, 235, 0.45);
  background: var(--hero-ghost-bg);
  color: var(--hero-ghost-ink);
  font-weight: 600;
  backdrop-filter: blur(10px);

  &:hover {
    transform: translateY(-2px);
    background: var(--hero-ghost-hover-bg);
    border-color: rgba(37, 99, 235, 0.7);
  }
}

.hero-quick-ask {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 16px;

  .qa-label {
    font-size: 12.5px;
    font-weight: 600;
    color: var(--hero-subtitle);
    margin-right: 2px;
  }

  .qa-chip {
    padding: 5px 12px;
    border-radius: 999px;
    border: 1px solid var(--hero-chip-border);
    background: var(--hero-chip-bg);
    color: var(--hero-chip-ink);
    font-family: inherit;
    font-size: 12px;
    cursor: pointer;
    backdrop-filter: blur(8px);
    transition: background 0.2s ease, border-color 0.2s ease, transform 0.2s ease;

    &:hover {
      background: var(--hero-chip-hover-bg);
      border-color: var(--hero-chip-hover-border);
      transform: translateY(-1px);
    }
  }
}

.hero-btn-ghost {
  border: 1px solid var(--hero-ghost-border);
  background: var(--hero-ghost-bg);
  color: var(--hero-ghost-ink);
  backdrop-filter: blur(10px);

  &:hover {
    transform: translateY(-2px);
    border-color: var(--hero-ghost-hover-border);
    background: var(--hero-ghost-hover-bg);
  }
}

.hero-icon-link {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 48px;
  height: 48px;
  border-radius: 12px;
  color: var(--hero-ghost-ink);
  background: var(--hero-ghost-bg);
  border: 1px solid var(--hero-ghost-border);
  backdrop-filter: blur(10px);
  transition: transform 0.25s ease, border-color 0.25s ease, background 0.25s ease;

  &:hover {
    transform: translateY(-2px);
    border-color: var(--hero-ghost-hover-border);
    background: var(--hero-ghost-hover-bg);
  }

  :deep(svg) {
    width: 20px;
    height: 20px;
  }
}

// ===== HUD 名片舱 =====
.hero-visual {
  min-width: 0;

  // 深色影片卡浮在蓝天之上：外层柔光描边，让卡片有「玻璃装裱」感
  .hero-film:not(:fullscreen) {
    border-radius: 20px;
    box-shadow:
      0 34px 80px -24px rgba(8, 24, 72, 0.55),
      0 0 0 1px rgba(255, 255, 255, 0.4),
      0 0 0 7px rgba(255, 255, 255, 0.16);

    html.dark & {
      box-shadow:
        0 34px 80px -24px rgba(0, 0, 0, 0.65),
        0 0 0 1px rgba(130, 170, 255, 0.28),
        0 0 0 7px rgba(10, 18, 40, 0.4);
    }
  }
}

// ===== 底部指标栏 =====
.hero-metrics {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 16px 44px;
  margin-top: 40px;
  padding: 20px 26px;
  border-radius: 18px;
  background: var(--hero-metrics-bg);
  border: 1px solid var(--hero-metrics-border);
  backdrop-filter: blur(14px);
  box-shadow: var(--hero-metrics-shadow);

  .metric-item {
    display: flex;
    flex-direction: column;
    gap: 4px;
  }

  .metric-value {
    font-family: 'JetBrains Mono', 'SFMono-Regular', Consolas, monospace;
    font-size: 30px;
    font-weight: 700;
    line-height: 1.1;
    color: var(--hero-metrics-value);
    letter-spacing: -0.03em;

    small {
      font-size: 18px;
      color: var(--hero-metrics-unit);
      margin-left: 2px;
    }
  }

  .metric-label {
    font-size: 12.5px;
    color: var(--hero-metrics-label);
  }

  .metric-hint {
    margin-left: auto;
    display: inline-flex;
    align-items: center;
    gap: 10px;
    font-size: 12.5px;
    color: var(--hero-metrics-hint);

    .hint-line {
      width: 28px;
      height: 1px;
      background: linear-gradient(90deg, transparent, var(--hero-metrics-unit));
    }
  }
}

// 天空底色平滑过渡到页面阅读底色（--ab-bg 定义在父级 .about-page）
.hero-fade {
  position: relative;
  z-index: 4;
  height: 96px;
  margin-top: -1px;
  background: linear-gradient(180deg, rgba(255, 255, 255, 0) 0%, var(--ab-bg) 100%);
  pointer-events: none;

  html.dark & {
    background: linear-gradient(180deg, rgba(10, 15, 28, 0) 0%, var(--ab-bg) 100%);
  }
}

@keyframes nameSheen {
  0% { background-position: 100% 0; }
  100% { background-position: 0% 0; }
}

@media (max-width: 1024px) {
  .hero-main {
    grid-template-columns: minmax(0, 0.85fr) minmax(0, 1.15fr);
    gap: 32px;
  }

  .hero-metrics {
    gap: 20px 32px;
  }
}

@media (max-width: 820px) {
  .hero-inner {
    padding: 48px 20px 40px;
  }

  .hero-main {
    grid-template-columns: minmax(0, 1fr);
    gap: 40px;
  }

  .hero-visual {
    order: 2;
  }

  .hero-metrics {
    margin-top: 40px;
    padding: 20px;
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 20px;

    .metric-hint {
      display: none;
    }

    .metric-value {
      font-size: 26px;
    }
  }
}

@media (prefers-reduced-motion: reduce) {
  .hero-name {
    animation: none !important;
  }
}
</style>
