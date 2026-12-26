<template>
  <div class="about-container">
    <!-- 3D 星云星空背景（Three.js 粒子云） -->
    <!-- 3D nebula starfield background (Three.js particle cloud) -->
    <div ref="starfieldRef" class="starfield-bg"></div>

    <!-- Hero Section -->
    <section class="hero-section">
      <!-- 云海天幕：Hero 顶部天空，向下渐隐过渡到星空（滚动即"穿云入星空"） -->
      <!-- Cloud-sky dome: hero sky fading down into the starfield ("through the clouds into space" on scroll) -->
      <CloudSky class="hero-sky" />
      <div class="hero-content animate-on-scroll">
        <div class="avatar-wrapper">
          <div class="main-avatar">
            <!-- 图片头像优先；未配置时回落到文字占位 -->
            <!-- image avatar first; fall back to placeholder text when unset -->
            <img v-if="heroData.avatarImage" :src="heroData.avatarImage" class="avatar-img" alt="" />
            <span v-else class="avatar-text">{{ heroData.avatarText }}</span>
            <div class="avatar-ring"></div>
            <div class="avatar-ring ring-2"></div>
            <!-- 在线状态徽章：社交头像的在线点惯例，语义自带、不占版式 -->
            <!-- Online presence dot: the social-avatar convention, self-explanatory and layout-free -->
            <span v-if="heroData.statusText" class="online-badge"></span>
          </div>
        </div>
        <!-- 状态文案：标题上方的 eyebrow 引导语，无背景无边框，读作一句话而非标签 -->
        <!-- Status copy: eyebrow lead-in above the title — no box, no border, reads as a sentence -->
        <p v-if="heroData.statusText" class="status-eyebrow">{{ heroData.statusText }}</p>
        <h1 class="hero-title">
          你好，我是
          <!-- FlickerText 名字特效：入场霓虹灯管点亮，悬停再闪三下 -->
          <!-- FlickerText name effect: neon-tube warm-up on enter, three blinks on hover -->
          <FlickerText
            :text="heroData.name"
            tag="span"
            class="flicker-name"
            color-mode="gradient"
            gradient-start="var(--el-color-primary)"
            gradient-end="#a855f7"
            :gradient-angle="45"
            :flicker="nameEnterFlicker"
            :flicker-hover="nameHoverFlicker"
          />
        </h1>
        <p class="hero-subtitle animate-on-scroll delay-1">
          {{ displayedSubtitle }}
        </p>
        <div class="hero-actions animate-on-scroll delay-2">
          <el-button type="primary" size="large" round @click="openOverview" class="action-btn">
            <span class="btn-content">
              <el-icon><Grid /></el-icon>
              项目总览
            </span>
          </el-button>
          <el-button size="large" round @click="scrollToProjects" class="action-btn secondary">
            <span class="btn-content">
              查看我的作品
              <el-icon class="btn-arrow"><ArrowDown /></el-icon>
            </span>
          </el-button>
          <el-button size="large" round @click="scrollToContact" class="action-btn secondary">
            联系我
          </el-button>
        </div>
        <div class="scroll-indicator animate-on-scroll delay-3">
          <div class="mouse">
            <div class="wheel"></div>
          </div>
          <span>向下滚动探索</span>
        </div>
      </div>
      <div class="hero-bg-blobs">
        <div class="blob blob-1"></div>
        <div class="blob blob-2"></div>
        <div class="blob blob-3"></div>
      </div>
      <!-- Floating tech icons -->
      <div class="floating-icons">
        <div v-for="(icon, index) in floatingIcons" :key="icon.name"
             class="floating-icon"
             :class="`icon-${index}`"
             :style="{ animationDelay: `${index * 0.5}s` }">
          <span>{{ icon.symbol }}</span>
        </div>
      </div>
    </section>

    <!-- AI 问答 Section（LLM Wiki 知识库）：紧跟首屏，开场即可向 AI 发问 -->
    <section id="ask" class="section ask-section">
      <div class="section-header animate-on-scroll">
        <h2 class="section-title">问问我吧</h2>
        <div class="title-underline"></div>
        <p class="section-subtitle">AI 读过我的全部资料，替我随时在线</p>
      </div>
      <AskPanel />
    </section>

    <!-- Why Choose Me Section -->
    <section class="section why-me-section">
      <div class="section-header animate-on-scroll">
        <h2 class="section-title">为什么选择我？</h2>
        <div class="title-underline"></div>
        <p class="section-subtitle">专注 · 热情 · 追求极致</p>
      </div>
      <div class="why-me-grid">
        <div v-for="(reason, index) in whyChooseMe" :key="reason.title"
             class="why-me-card animate-on-scroll"
             :style="{ animationDelay: `${index * 0.15}s` }">
          <div class="card-glow"></div>
          <div class="card-icon-wrapper">
            <div class="icon-bg"></div>
            <span class="card-emoji">{{ reason.emoji }}</span>
          </div>
          <h3 class="card-title">{{ reason.title }}</h3>
          <p class="card-desc">{{ reason.desc }}</p>
          <div class="card-stats" v-if="reason.stats">
            <div v-for="stat in reason.stats" :key="stat.label" class="stat-item">
              <span class="stat-number">{{ stat.value }}</span>
              <span class="stat-label">{{ stat.label }}</span>
            </div>
          </div>
          <div class="card-tags">
            <span v-for="tag in reason.tags" :key="tag" class="tag">{{ tag }}</span>
          </div>
        </div>
      </div>
    </section>

    <!-- Skills Section -->
    <section class="section skills-section">
      <div class="section-header animate-on-scroll">
        <h2 class="section-title">核心能力</h2>
        <div class="title-underline"></div>
      </div>
      <div class="skills-grid">
        <div v-for="(skill, index) in skillSets" :key="skill.category"
             class="skill-card animate-on-scroll"
             :style="{ animationDelay: `${index * 0.1}s` }">
          <div class="skill-icon">
            <el-icon><component :is="skill.icon" /></el-icon>
          </div>
          <h3 class="skill-title">{{ skill.category }}</h3>
          <div class="skill-tags">
            <span v-for="tag in skill.tags" :key="tag" class="skill-tag">{{ tag }}</span>
          </div>
          <div class="skill-progress" v-if="skill.level">
            <div class="progress-bar">
              <div class="progress-fill" :style="{ width: skill.level + '%' }"></div>
            </div>
            <span class="progress-text">{{ skill.level }}%</span>
          </div>
        </div>
      </div>
    </section>

    <!-- Projects Section -->
    <section id="projects" class="section projects-section">
      <div class="section-header animate-on-scroll">
        <h2 class="section-title">精选作品</h2>
        <div class="title-underline"></div>
        <p class="section-subtitle">点击卡片展开查看详情 · 可打开项目总览快速筛选浏览</p>
      </div>

      <!-- 项目总览入口：全屏作品集速览，方便面试官快速了解全部项目 -->
      <!-- Project overview entry: fullscreen portfolio brief for quickly scanning every project -->
      <div class="overview-entry animate-on-scroll">
        <button type="button" class="overview-entry-btn" @click="openOverview">
          <el-icon><Grid /></el-icon>
          <span>打开项目总览</span>
          <em>一屏纵览 {{ projects.length }} 个项目</em>
          <el-icon class="overview-entry-arrow"><ArrowRight /></el-icon>
        </button>
      </div>

      <!-- 项目类别切换器：全部 / 公司项目 / 个人项目 -->
      <!-- Project category switcher: all / company / personal -->
      <div class="project-filter animate-on-scroll" role="tablist" aria-label="项目类别切换">
        <div class="filter-track">
          <div class="filter-thumb" :style="{ transform: `translateX(${filterIndex * 100}%)` }"></div>
          <button
            v-for="opt in filterOptions"
            :key="opt.value"
            class="filter-btn"
            :class="{ active: projectFilter === opt.value }"
            role="tab"
            :aria-selected="projectFilter === opt.value"
            @click="switchFilter(opt.value)"
          >
            <span class="filter-count">{{ countByCategory(opt.value) }}</span>
            {{ opt.label }}
          </button>
        </div>
      </div>

      <div class="projects-grid">

        <div v-for="project in filteredProjects" :key="project.id"
             :id="`project-card-${project.id}`"
             class="project-card"
             :class="{ 'expanded': expandedProject === project.id }">
          <div class="project-image" :class="project.gradient" @click="toggleProject(project.id)">
            <!-- 封面轮播：图片/视频混合，未配置时回退渐变+图标 -->
            <!-- Cover carousel: mixed image/video, falls back to gradient + icon when empty -->
            <el-carousel
              v-if="project.coverMedia && project.coverMedia.length"
              class="cover-carousel"
              :interval="5000"
              arrow="hover"
              :indicator-position="'none'"
              @click.stop
            >
              <el-carousel-item v-for="(m, mIdx) in project.coverMedia" :key="mIdx">
                <!-- contain 完整展示 + 模糊垫底：任何比例都不裁切，留边由图片自身的模糊放大填充 -->
                <!-- Contain shows the whole media; a blurred oversized copy fills the letterbox bars -->
                <div class="cover-media-wrap">
                  <template v-if="m.type === 'image'">
                    <img :src="m.url" class="cover-media-blur" alt="" aria-hidden="true" />
                    <img :src="m.url" class="cover-media" :alt="project.name" @click.stop="openCoverPreview(project, m)" />
                  </template>
                  <video
                    v-else
                    :src="m.url"
                    class="cover-media"
                    muted
                    loop
                    preload="metadata"
                    playsinline
                    @click.stop="openCoverPreview(project, m)"
                    @mouseenter="$event.target.play()"
                    @mouseleave="$event.target.pause()"
                  />
                </div>
              </el-carousel-item>
            </el-carousel>
            <div v-else-if="isPromoProject(project)" class="promo-cover">
              <i class="promo-cover-glow"></i>
              <div class="promo-cover-mark">TXING&nbsp;AI</div>
              <div class="promo-cover-sub">智 能 对 话 平 台</div>
              <div class="promo-cover-play">
                <el-icon><VideoPlay /></el-icon>
                <span>观看介绍影片 · 55s</span>
              </div>
            </div>
            <div v-else class="project-icon">
              <el-icon><component :is="project.icon" /></el-icon>
            </div>
            <div class="project-badge">{{ project.badge }}</div>
            <div
              class="expand-hint"
              role="button"
              tabindex="0"
              :aria-label="expandedProject === project.id ? '收起详情' : '展开详情'"
              :title="expandedProject === project.id ? '收起详情' : '展开详情'"
              @click.stop="toggleProject(project.id)"
              @keydown.enter.stop.prevent="toggleProject(project.id)"
              @keydown.space.stop.prevent="toggleProject(project.id)"
            >
              <el-icon class="expand-icon" :class="{ 'rotated': expandedProject === project.id }">
                <ArrowDown />
              </el-icon>
            </div>
          </div>
          <div class="project-info">
            <div class="project-tags">
              <span v-for="tag in project.tags" :key="tag" class="project-tag">{{ tag }}</span>
            </div>
            <h3 class="project-name" @click="toggleProject(project.id)">{{ project.name }}</h3>
            <p class="project-desc">{{ project.desc }}</p>
            <div class="project-highlights">
              <div v-for="hl in project.highlights" :key="hl" class="highlight-item">
                <el-icon><CircleCheck /></el-icon>
                <span>{{ hl }}</span>
              </div>
            </div>
            <a v-if="project.link" :href="project.link" target="_blank" class="project-link">
              <span>访问项目</span>
              <el-icon><ArrowRight /></el-icon>
            </a>
          </div>

          <!-- Expanded Detail Section -->
          <transition name="slide-fade">
            <div v-if="expandedProject === project.id" class="project-detail">
              <div class="detail-header">
                <h4>项目详情</h4>
                <el-button text @click="expandedProject = null">
                  <el-icon><Close /></el-icon>
                </el-button>
              </div>

              <!-- 项目介绍影片：Txing AI 专属。顶部影片区可切换：理念影片（代码动画）/ 作品媒体里的视频（如产品宣传片 mp4） -->
              <!-- Project promo film area (Txing AI only): switch between the code-driven concept film and mp4 films from project media -->
              <div v-if="isPromoProject(project)" class="detail-promo-wrap">
                <div class="promo-tabs" v-if="promoVideoItems(project).length">
                  <button class="promo-tab" :class="{ active: promoTab === 'concept' }" @click="promoTab = 'concept'">
                    <el-icon><VideoPlay /></el-icon>理念影片 · 55s
                  </button>
                  <button
                    v-for="v in promoVideoItems(project)"
                    :key="v.key"
                    class="promo-tab"
                    :class="{ active: promoTab === v.key }"
                    @click="promoTab = v.key"
                  >
                    <el-icon><Film /></el-icon>{{ v.caption || '产品宣传片' }}
                  </button>
                </div>
                <TxingPromoVideo v-if="promoTab === 'concept'" class="detail-promo" />
                <video
                  v-else
                  :src="videoByKey(project, promoTab)?.url"
                  class="detail-promo-video"
                  controls
                  autoplay
                  playsinline
                ></video>
              </div>

              <!-- Media Gallery -->
              <div class="media-gallery" v-if="project.media && project.media.length">
                <div class="gallery-scroll">
                  <div v-for="(media, mIndex) in project.media" :key="mIndex" class="media-item">
                    <img v-if="media.type === 'image'" :src="media.url" :alt="media.caption" @click="openMediaPreview(media)" />
                    <video
                      v-else-if="media.type === 'video'"
                      :src="media.url"
                      muted
                      loop
                      preload="metadata"
                      playsinline
                      @mouseenter="$event.target.play()"
                      @mouseleave="$event.target.pause()"
                      @click="openMediaPreview(media)"
                    />
                    <div v-if="media.type === 'video'" class="media-play-badge"><el-icon><VideoPlay /></el-icon></div>
                    <div class="media-caption">{{ media.caption }}</div>
                  </div>
                </div>
              </div>

              <!-- Tech Stack -->
              <div class="tech-stack" v-if="project.techStack">
                <h4>技术栈</h4>
                <div class="tech-items">
                  <div v-for="tech in project.techStack" :key="tech.name" class="tech-item">
                    <span class="tech-icon">{{ tech.icon }}</span>
                    <span class="tech-name">{{ tech.name }}</span>
                  </div>
                </div>
              </div>

              <!-- 系统架构：独立区块（后台「系统架构」字段），默认展开，支持收起与放大查看 -->
              <!-- System architecture: standalone section (admin field), open by default, collapsible & zoomable -->
              <div
                v-if="project.architecture"
                class="arch-section"
                :class="{ 'arch-open': openArch === project.id }"
              >
                <div class="arch-header" @click="toggleArch(project.id)">
                  <h4>系统架构</h4>
                  <span class="arch-tools">
                    <el-button
                      v-if="archChartReady[project.id]"
                      text
                      size="small"
                      class="arch-zoom-btn"
                      @click.stop="openArchViewer(project)"
                    >
                      <el-icon><FullScreen /></el-icon>
                      <span>放大查看</span>
                    </el-button>
                    <el-icon class="arch-chevron"><ArrowDown /></el-icon>
                  </span>
                </div>
                <div class="arch-body-wrap">
                  <div class="arch-body-clip">
                    <div :id="`arch-body-${project.id}`" class="arch-body" v-html="renderMarkdown(project.architecture)"></div>
                  </div>
                </div>
              </div>

              <!-- 工作亮点（features 字段暂承载亮点内容，后续如需独立的核心功能/工作职责栏再说） -->
              <!-- Work highlights (the features field carries highlight content for now) -->
              <!-- 点击展开详细设计：detail 以 Markdown 渲染，0fr→1fr 网格动画 -->
              <!-- Click to expand design details: detail rendered as Markdown, 0fr→1fr grid animation -->
              <div class="key-features" v-if="project.features">
                <h4>工作亮点</h4>
                <div class="features-grid">
                  <div
                    v-for="feature in project.features"
                    :key="feature.title"
                    class="feature-item"
                    :class="{ 'has-detail': !!feature.detail, 'detail-open': openFeature === feature.title }"
                    @click="feature.detail && toggleFeature(feature.title)"
                  >
                    <span class="feature-icon">{{ feature.icon }}</span>
                    <div class="feature-body">
                      <div class="feature-head">
                        <h5>{{ feature.title }}</h5>
                        <el-icon v-if="feature.detail" class="feature-chevron"><ArrowDown /></el-icon>
                      </div>
                      <p>{{ feature.desc }}</p>
                      <div v-if="feature.detail" class="feature-detail-wrap" @click.stop>
                        <div class="feature-detail-clip">
                          <!-- 详情支持 Markdown：后台编辑「详细内容」，前端渲染为富文本面板 -->
                          <!-- Detail supports Markdown: authored in admin, rendered as a rich panel -->
                          <div class="feature-detail" v-html="renderMarkdown(feature.detail)"></div>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </transition>
        </div>
      </div>
    </section>

    <!-- Timeline Section -->
    <section class="section timeline-section">
      <div class="section-header animate-on-scroll">
        <h2 class="section-title">成长轨迹</h2>
        <div class="title-underline"></div>
      </div>
      <div class="timeline">
        <div v-for="(item, index) in timeline" :key="index"
             class="timeline-item animate-on-scroll"
             :style="{ animationDelay: `${index * 0.2}s` }">
          <div class="timeline-dot">
            <div class="dot-inner"></div>
            <div class="dot-pulse"></div>
          </div>
          <div class="timeline-content">
            <div class="timeline-time">{{ item.time }}</div>
            <h3 class="timeline-title">{{ item.title }}</h3>
            <p class="timeline-desc">{{ item.desc }}</p>
            <div class="timeline-tags" v-if="item.tags">
              <span v-for="tag in item.tags" :key="tag" class="timeline-tag">{{ tag }}</span>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- Contact Section -->
    <section id="contact" class="section contact-section">
      <div class="contact-card animate-on-scroll">
        <div class="contact-bg-gradient"></div>
        <div class="contact-particles">
          <div v-for="i in 20" :key="i" class="contact-particle" :style="getContactParticleStyle(i)"></div>
        </div>
        <h2>{{ contactView.title }}</h2>
        <p>{{ contactView.desc }}</p>
        <div class="contact-links">
          <a
            v-for="(link, idx) in contactView.links"
            :key="idx"
            :href="link.url"
            target="_blank"
            class="contact-link"
          >
            <el-icon><component :is="link.icon" /></el-icon>
            <span>{{ link.label }}</span>
          </a>
        </div>
      </div>
    </section>

    <!-- 项目总览：全屏作品集速览 -->
    <!-- Project overview: fullscreen portfolio brief -->
    <ProjectOverview
      v-model:visible="overviewVisible"
      :projects="projects"
      @select="openProjectFromOverview"
    />

    <!-- Media Preview Dialog -->
    <el-dialog v-model="mediaPreviewVisible" :title="currentMedia?.caption" width="80%" center>
      <img v-if="currentMedia?.type === 'image'" :src="currentMedia.url" style="width: 100%; border-radius: 12px;" />
      <video v-else-if="currentMedia?.type === 'video'" :src="currentMedia.url" controls autoplay style="width: 100%; border-radius: 12px;" />
    </el-dialog>

    <!-- 架构图查看器：全屏遮罩，滚轮缩放 / 拖拽平移 / 双击适应屏幕 -->
    <!-- Architecture viewer: fullscreen overlay, wheel zoom / drag pan / double-click to fit -->
    <teleport to="body">
      <transition name="viewer-fade">
        <div v-if="archViewer.visible" class="arch-viewer" @wheel.prevent="onViewerWheel">
          <div class="arch-viewer-toolbar">
            <span class="arch-viewer-title">{{ archViewer.name }} · 系统架构</span>
            <div class="arch-viewer-ops">
              <button title="缩小" @click="zoomViewerStep(-1)"><el-icon><ZoomOut /></el-icon></button>
              <span class="arch-viewer-scale">{{ Math.round(archViewer.scale * 100) }}%</span>
              <button title="放大" @click="zoomViewerStep(1)"><el-icon><ZoomIn /></el-icon></button>
              <button title="适应屏幕" @click="fitViewer"><el-icon><Aim /></el-icon></button>
              <button title="关闭 (Esc)" @click="closeArchViewer"><el-icon><Close /></el-icon></button>
            </div>
          </div>
          <div ref="viewerCanvasRef" class="arch-viewer-canvas">
            <div
              class="arch-viewer-stage"
              :style="{ transform: `translate(${archViewer.x}px, ${archViewer.y}px) scale(${archViewer.scale})` }"
              v-html="archViewer.svg"
              @pointerdown="onViewerPointerDown"
              @pointermove="onViewerPointerMove"
              @pointerup="onViewerPointerUp"
              @pointercancel="onViewerPointerUp"
              @dblclick="fitViewer"
            ></div>
          </div>
          <div class="arch-viewer-tip">滚轮缩放 · 拖拽平移 · 双击适应屏幕 · Esc 关闭</div>
        </div>
      </transition>
    </teleport>
  </div>
</template>

<script setup name="AboutPage">
import { ref, reactive, onMounted, onUnmounted, computed, nextTick, h } from 'vue'
import {
  ArrowRight,
  ArrowDown,
  CircleCheck,
  Close,
  Message,
  Cpu,
  Monitor,
  Promotion,
  Platform,
  Document,
  ChatDotRound,
  DataLine,
  FullScreen,
  ZoomIn,
  ZoomOut,
  Aim,
  VideoPlay,
  Film,
  Grid
} from '@element-plus/icons-vue'
import { defaultApi } from '@/api'
import { resolveIcon } from '@/utils/iconResolver.js'
import { marked } from 'marked'
import { BufferAttribute, BufferGeometry, CanvasTexture, Group, PerspectiveCamera, Points, PointsMaterial, SRGBColorSpace, Scene, WebGLRenderer } from 'three'
import CloudSky from '@/components/CloudSky.vue'
import FlickerText from '@/components/FlickerText.vue'
import AskPanel from '@/components/wiki/AskPanel.vue'
import TxingPromoVideo from '@/components/TxingPromoVideo.vue'
import ProjectOverview from '@/components/about/ProjectOverview.vue'

// Github 自定义图标：render function 形式（template 字符串 runtime-only 下不编译，渲染为空）
const Github = () =>
  h('svg', { xmlns: 'http://www.w3.org/2000/svg', width: '18', height: '18', viewBox: '0 0 24 24' }, [
    h('path', {
      fill: 'currentColor',
      d: 'M12 2A10 10 0 0 0 2 12c0 4.42 2.87 8.17 6.84 9.5c.5.08.66-.23.66-.5v-1.69c-2.77.6-3.36-1.34-3.36-1.34c-.46-1.16-1.11-1.47-1.11-1.47c-.91-.62.07-.6.07-.6c1 .07 1.53 1.03 1.53 1.03c.87 1.52 2.34 1.07 2.91.83c.09-.65.35-1.09.63-1.34c-2.22-.25-4.55-1.11-4.55-4.92c0-1.11.38-2 1.03-2.71c-.1-.25-.45-1.29.1-2.64c0 0 .84-.27 2.75 1.02c.79-.22 1.65-.33 2.5-.33c.85 0 1.71.11 2.5.33c1.91-1.29 2.75-1.02 2.75-1.02c.55 1.35.2 2.39.1 2.64c.65.71 1.03 1.6 1.03 2.71c0 3.82-2.34 4.66-4.57 4.91c.36.31.69.92.69 1.85V21c0 .27.16.59.67.5C19.14 20.16 22 16.42 22 12A10 10 0 0 0 12 2z'
    })
  ])

// 后台配置数据
// Backend-configured data
const loading = ref(true)
const heroData = ref({
  avatarText: 'T',
  avatarImage: '',
  statusText: 'Ready for New Challenges',
  name: 'Txing',
  subtitle: '全栈开发工程师 / AI 架构爱好者 / 产品极客'
})

// Typing effect（仅副标题；主标题名字改由 FlickerText 呈现）
// Typing effect (subtitle only; the hero name is now rendered by FlickerText)
let fullSubtitle = ''
const displayedSubtitle = ref('')
const subtitleIndex = ref(0)

const subtitleInterval = ref(null)
let subtitleDelayTimer = null

const startTyping = () => {
  if (!fullSubtitle) return
  // 重置
  displayedSubtitle.value = ''
  subtitleIndex.value = 0

  if (subtitleInterval.value) clearInterval(subtitleInterval.value)
  if (subtitleDelayTimer) clearTimeout(subtitleDelayTimer)

  // 保留原节奏：延迟 300ms 后开始打副标题
  // Keep the original rhythm: subtitle typing starts after a 300ms delay
  subtitleDelayTimer = setTimeout(() => {
    subtitleInterval.value = setInterval(() => {
      if (subtitleIndex.value < fullSubtitle.length) {
        displayedSubtitle.value += fullSubtitle[subtitleIndex.value]
        subtitleIndex.value++
      } else {
        clearInterval(subtitleInterval.value)
      }
    }, 50)
  }, 300)
}

// FlickerText 名字闪烁配置
// FlickerText name flicker configs
// 入场：霓虹灯管点亮式——描边与实填交替亮起。注意：逐字母透明度闪烁对
// background-clip:text 渐变文字不可见（背景画在父层），故只用整词相位闪烁
// Enter: neon-tube warm-up alternating outline/filled. Letter-opacity flicker is
// invisible on background-clip:text gradients (background paints on the parent),
// so only whole-word phase flicker is used here
const nameEnterFlicker = {
  replay: 'yes',
  ease: { duration: 2.2, ease: 'easeInOut' },
  flickerCount: 9,
  showStroke: true,
  strokePosition: 'start',
  strokeCount: 2,
  strokeColor: 'var(--el-color-primary)',
  strokeWidth: 1.5,
  wordFlickerEnabled: true,
  letterFlickerEnabled: false
}
// 悬停：整词快速闪 3 下
// Hover: three quick whole-word blinks
const nameHoverFlicker = {
  ease: { duration: 1.5, ease: 'easeInOut' },
  flickerCount: 3,
  showStroke: false,
  wordFlickerEnabled: true,
  letterFlickerEnabled: false
}

onMounted(async () => {
  // 初始化 3D 星空背景
  initStarfield()
  // 初始化元素按压动效
  initField()
  // 先加载后台配置
  await loadAboutSnapshot()
  // 同步 typing 字符串（名字由 FlickerText 直接响应 heroData，无需同步）
  fullSubtitle = heroData.value.subtitle || ''
  // 启动打字机
  startTyping()

  // Setup Intersection Observer
  setupScrollAnimations()
})

onUnmounted(() => {
  if (subtitleDelayTimer) clearTimeout(subtitleDelayTimer)
  if (subtitleInterval.value) clearInterval(subtitleInterval.value)
  if (observer.value) observer.value.disconnect()
  disposeStarfield()
  disposeField()
  // 兜底恢复查看器对页面滚动的锁定
  // Safety: release the viewer's page scroll lock on unmount
  if (archViewer.visible) closeArchViewer()
  document.body.style.overflow = ''
})

const observer = ref(null)

const setupScrollAnimations = () => {
  observer.value = new IntersectionObserver((entries) => {
    entries.forEach(entry => {
      if (entry.isIntersecting) {
        entry.target.classList.add('animated')
        observer.value.unobserve(entry.target)
      }
    })
  }, {
    threshold: 0.1,
    rootMargin: '0px 0px -50px 0px'
  })

  // Observe all elements with animate-on-scroll class
  setTimeout(() => {
    document.querySelectorAll('.animate-on-scroll').forEach(el => {
      observer.value.observe(el)
    })
  }, 100)
}

// 浮动小图标（来自后台）
// Floating icons (from backend)
const floatingIcons = ref([])

// 为什么选择我（来自后台）
// Why choose me cards (from backend)
const whyChooseMe = ref([])

// 核心能力（来自后台）
// Skill sets (from backend)
// 通过 iconKey 动态解析为组件
const skillSets = computed(() =>
  skills.value.map((s) => ({
    category: s.category,
    icon: resolveIcon(s.iconKey) || Monitor,
    tags: s.tags || [],
    level: s.level,
    sort: s.sort
  }))
)

// 精选作品（来自后台）
// Projects (from backend)
const projects = computed(() =>
  projectsRaw.value.map((p) => ({
    ...p,
    icon: resolveIcon(p.iconKey) || Platform,
    gradient: `project-gradient-${p.gradient || 1}`,
    category: p.category || 'company',
    // 封面轮播（图片/视频混合）；url 为后端读取时签名的临时地址
    // Cover carousel (mixed image/video); url is a signed temp URL generated on read
    coverMedia: (p.coverMedia || [])
      .map((m) => ({ type: m.type || 'image', url: m.url }))
      .filter((m) => m.url)
  }))
)

// 项目类别切换：all / company / personal（滑动指示的胶囊分段控件）
// Project category filter: all / company / personal (pill segmented control with sliding thumb)
const filterOptions = [
  { value: 'all', label: '全部' },
  { value: 'company', label: '公司项目' },
  { value: 'personal', label: '个人项目' }
]
const projectFilter = ref('all')
const filterIndex = computed(() => filterOptions.findIndex((o) => o.value === projectFilter.value))
const filteredProjects = computed(() =>
  projectFilter.value === 'all'
    ? projects.value
    : projects.value.filter((p) => p.category === projectFilter.value)
)
const countByCategory = (value) =>
  value === 'all'
    ? projects.value.length
    : projects.value.filter((p) => p.category === value).length
const switchFilter = (value) => {
  if (projectFilter.value === value) return
  projectFilter.value = value
  // 切换类别时收起已展开的卡片、亮点详情与系统架构
  // Collapse expanded card, highlight detail & architecture on category switch
  expandedProject.value = null
  openFeature.value = null
  openArch.value = null
}

// 成长轨迹（来自后台）
// Timeline (from backend)
const timeline = computed(() =>
  timelineRaw.value.map((t) => ({
    ...t,
    tags: t.tags || []
  }))
)

// 联系区（来自后台）
// Contact section (from backend)
const contactData = ref({
  title: '准备好一起创造价值了吗？',
  desc: '我一直在寻找具有挑战性的机会，期待与优秀的团队共同成长。',
  links: [
    {
      iconKey: 'Message',
      label: '邮件联系',
      url: 'mailto:contact@txing.ai'
    },
    {
      iconKey: 'Github',
      label: 'GitHub 仓库',
      url: 'https://github.com/lemon-puls/txing-ai'
    }
  ]
})

// 联系区视图对象（按 iconKey 解析图标组件）
const contactView = computed(() => ({
  title: contactData.value.title,
  desc: contactData.value.desc,
  links: (contactData.value.links || []).map((l) => ({
    ...l,
    icon: resolveIcon(l.iconKey) || Message
  }))
}))

// 内部使用的原始数据 ref（不被组件直接消费，由上面的 computed 加工）
const skills = ref([])
const projectsRaw = ref([])
const timelineRaw = ref([])

// 加载关于我页面聚合数据
// Load aggregated about-me snapshot from backend
const loadAboutSnapshot = async () => {
  loading.value = true
  try {
    const res = await defaultApi.apiAboutGet()
    if (res?.code === 0 && res.data) {
      const data = res.data
      console.log("data", data)
      // Hero
      if (data.hero) {
        heroData.value = {
          avatarText: data.hero.avatarText || 'T',
          avatarImage: data.hero.avatarImage || '',
          statusText: data.hero.statusText || '',
          name: data.hero.name || 'Txing',
          subtitle: data.hero.subtitle || ''
        }
      }
      floatingIcons.value = data.floatingIcons || []
      whyChooseMe.value = (data.reasons || []).map((r) => ({
        emoji: r.emoji,
        title: r.title,
        desc: r.desc,
        tags: r.tags || [],
        stats: r.stats || []
      }))
      skills.value = data.skills || []
      projectsRaw.value = data.projects || []
      console.log(projectsRaw.value)
      timelineRaw.value = data.timeline || []
      if (data.contact) {
        contactData.value = {
          title: data.contact.title || contactData.value.title,
          desc: data.contact.desc || '',
          links: data.contact.links || contactData.value.links
        }
      }
    }
  } catch (err) {
    console.error('[About] 加载关于我数据失败：', err)
  } finally {
    loading.value = false
  }
}

// 项目总览（全屏作品集速览）开关
// Project overview (fullscreen portfolio brief) visibility
const overviewVisible = ref(false)
const openOverview = () => {
  overviewVisible.value = true
}

// 从总览进入某个项目：恢复对应类别可见、展开卡片并滚动定位
// Jump from the overview into a project: make it visible, expand it and scroll into view
const openProjectFromOverview = async (id) => {
  const target = projects.value.find((p) => p.id === id)
  if (!target) return
  if (projectFilter.value !== 'all' && target.category !== projectFilter.value) {
    projectFilter.value = 'all'
  }
  expandedProject.value = id
  openFeature.value = null
  promoTab.value = 'concept'
  openArch.value = id
  await nextTick()
  // 先滚动定位再渲染图表，避免图表懒加载拖慢跳转反馈
  // Scroll first, then render diagrams so lazy-loading Mermaid doesn't delay the jump
  document.getElementById(`project-card-${id}`)?.scrollIntoView({ behavior: 'smooth', block: 'start' })
  await renderMermaidInDetail()
}

// Project expand state
const expandedProject = ref(null)
// 介绍影片项目：Txing AI 智能对话平台（卡片海报 + 详情内嵌播放器）
// Promo-film project: Txing AI (card poster + embedded player in the detail)
const isPromoProject = (p) => (p?.name || '').includes('Txing AI 智能对话平台')
// 详情顶部影片切换：'concept' = 代码驱动理念影片；其余值 = 作品媒体里视频的 key
// Top film switcher in detail: 'concept' = code-driven concept film; otherwise a video key from project media
const promoTab = ref('concept')
const promoVideoItems = (p) => (p?.media || []).filter((m) => m.type === 'video')
const videoByKey = (p, key) => promoVideoItems(p).find((v) => v.key === key)
// 工作亮点详情展开（单开，按标题记录当前展开项；切换项目时收起）
// Expanded highlight detail (single-open, keyed by title; collapsed on project switch)
const openFeature = ref(null)
// 系统架构区块展开状态（按项目 id 记录；项目详情展开时默认展开）
// Architecture section expanded (keyed by project id; open by default with the project detail)
const openArch = ref(null)
// 各项目架构图是否已渲染成功（控制「放大查看」按钮显隐）
// Whether each project's chart has rendered (controls the zoom button visibility)
const archChartReady = reactive({})
// 展开状态按项目 id 记录（类别过滤会改变列表，index 定位会错位）
// Expansion keyed by project id (filtering reshuffles the list, index would mismatch)
const toggleProject = async (id) => {
  const next = expandedProject.value === id ? null : id
  expandedProject.value = next
  openFeature.value = null
  promoTab.value = 'concept'
  openArch.value = next
  // 展开后渲染架构区与详情中的 Mermaid 图表
  // Render Mermaid diagrams in the architecture section & details after expanding
  if (next) {
    await nextTick()
    await renderMermaidInDetail()
  }
}
const toggleArch = async (id) => {
  openArch.value = openArch.value === id ? null : id
  // 展开后渲染架构区中的 Mermaid 图表
  // Render Mermaid diagrams in the architecture section after expanding
  if (openArch.value) {
    await nextTick()
    await renderMermaidInDetail()
  }
}
const toggleFeature = async (title) => {
  openFeature.value = openFeature.value === title ? null : title
  // 展开后渲染详情中的 Mermaid 图表
  // Render Mermaid diagrams in the detail after expanding
  if (openFeature.value) {
    await nextTick()
    await renderMermaidInDetail()
  }
}

// ===== Mermaid 图表渲染（详情 Markdown 中的 ```mermaid 代码块） =====
// ===== Mermaid diagram rendering (```mermaid blocks inside detail markdown) =====
// 包体积大，按需懒加载：仅当展开的详情包含图表时才拉取
// The bundle is large; lazy-load it only when an opened detail contains a diagram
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

// 详情/架构区渲染后把 language-mermaid 代码块替换为 SVG 图表
// Replace language-mermaid code blocks with SVG diagrams after detail/architecture renders
let mermaidSeq = 0
const renderMermaidInDetail = async () => {
  const blocks = document.querySelectorAll(
    '.feature-item.detail-open pre > code.language-mermaid, .arch-section.arch-open pre > code.language-mermaid'
  )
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
    // 幂等：已处理过的代码块跳过（v-html 未变化时 DOM 修改会保留）
    // Idempotent: skip processed blocks (DOM edits persist while v-html stays unchanged)
    if (!pre || pre.dataset.mermaidDone) continue
    pre.dataset.mermaidDone = '1'
    const holder = document.createElement('div')
    holder.className = 'mermaid-chart'
    try {
      const { svg } = await mermaid.render(`about-mmd-${Date.now()}-${mermaidSeq++}`, code.textContent)
      holder.innerHTML = svg
    } catch (err) {
      // 渲染失败回退为源码展示，不影响其余内容
      // Fall back to showing the source on render failure
      console.error('[About] Mermaid 渲染失败：', err)
      holder.classList.add('mermaid-chart--fallback')
      holder.textContent = code.textContent
    }
    pre.replaceWith(holder)
  }
  // 架构图渲染成功后点亮「放大查看」按钮
  // Light up the zoom button once an architecture chart has rendered
  document
    .querySelectorAll('.arch-section .arch-body .mermaid-chart:not(.mermaid-chart--fallback)')
    .forEach((el) => {
      const host = el.closest('.arch-body')
      if (host?.id?.startsWith('arch-body-')) {
        archChartReady[host.id.slice('arch-body-'.length)] = true
      }
    })
}
// 详情按 Markdown 渲染为 HTML（内容仅后台管理员可编辑）
// Render the detail text as Markdown HTML (content authored by admins only)
// breaks:true 让单换行也断行，兼容历史纯文本内容；按调用传参，不污染全局 marked 配置
// breaks:true keeps single newlines as line breaks (back-compat with legacy plain text);
// pass options per call instead of setOptions to avoid leaking into other marked consumers
const renderMarkdown = (detail) => {
  const text = String(detail || '').trim()
  if (!text) return ''
  try {
    return marked.parse(text, { breaks: true, gfm: true })
  } catch (err) {
    console.error('[About] Markdown 渲染失败：', err)
    return ''
  }
}

// Media preview
const mediaPreviewVisible = ref(false)
const currentMedia = ref(null)
const openMediaPreview = (media) => {
  currentMedia.value = media
  mediaPreviewVisible.value = true
}

// 项目封面图 / 封面视频同样支持点击放大查看
const openCoverPreview = (project, media) => {
  openMediaPreview({
    ...media,
    caption: media.caption || `${project.name} · 封面`
  })
}

// ===== 架构图放大查看器（全屏，滚轮缩放 / 拖拽平移 / 双击适应屏幕） =====
// ===== Architecture chart viewer (fullscreen; wheel zoom / drag pan / double-click to fit) =====
const viewerCanvasRef = ref(null)
const archViewer = reactive({ visible: false, name: '', svg: '', scale: 1, x: 0, y: 0 })
let viewerDrag = null

const openArchViewer = (project) => {
  // 从已渲染的架构区取 SVG；图表尚未就绪时不响应
  // Grab the SVG from the rendered section; ignore clicks before the chart is ready
  const host = document.getElementById(`arch-body-${project.id}`)
  const svgEl = host?.querySelector('.mermaid-chart:not(.mermaid-chart--fallback) svg')
  if (!svgEl) return
  archViewer.name = project.name
  archViewer.svg = svgEl.outerHTML
  archViewer.visible = true
  // 查看器打开期间锁定页面滚动
  // Lock page scrolling while the viewer is open
  document.body.style.overflow = 'hidden'
  window.addEventListener('keydown', onViewerKeydown)
  window.addEventListener('resize', fitViewer)
  // 等挂载完成后修正 SVG 尺寸并适配屏幕
  // Fix the SVG size then fit to the screen once mounted
  nextTick(initViewerSvg)
}
const closeArchViewer = () => {
  archViewer.visible = false
  document.body.style.overflow = ''
  window.removeEventListener('keydown', onViewerKeydown)
  window.removeEventListener('resize', fitViewer)
}
const onViewerKeydown = (e) => {
  if (e.key === 'Escape') closeArchViewer()
}

// mermaid 输出的 svg 带固定 max-width 且宽度为 100%，放大查看前先改为显式像素尺寸
// mermaid ships svg with width 100% + fixed max-width; switch to explicit px before zooming
const initViewerSvg = () => {
  const svg = document.querySelector('.arch-viewer-stage svg')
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
// Fit to screen: scale into the canvas and center
const fitViewer = () => {
  const canvas = viewerCanvasRef.value
  if (!canvas) return
  const stage = canvas.querySelector('.arch-viewer-stage')
  if (!stage) return
  const w = stage.offsetWidth || 1
  const h = stage.offsetHeight || 1
  const scale = Math.min((canvas.clientWidth - 48) / w, (canvas.clientHeight - 48) / h, 1)
  archViewer.scale = scale
  archViewer.x = (canvas.clientWidth - w * scale) / 2
  archViewer.y = (canvas.clientHeight - h * scale) / 2
}

// 以 (cx, cy) 为锚点缩放，保持光标下的内容不动
// Zoom around (cx, cy), keeping the content under the cursor still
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

// 拖拽平移（Pointer Capture 保证移出画布也能继续跟踪）
// Drag to pan (pointer capture keeps tracking outside the canvas)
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

// ===== 3D 星云星空背景（Three.js） =====
// ===== 3D nebula starfield background (Three.js) =====
const CUBE_SIZE = 1000 // 立方体空间边长 / cube space edge length
const STAR_TWINKLE = 0.35 // 闪烁速度系数 / twinkle speed factor
// 三层星等：共 6000 颗，大小/亮度/色温分层营造纵深（贴图为圆形柔光，避免方块颗粒）
// Three magnitude layers: 6000 stars total, sized/tinted for depth (round soft sprite, no square dots)
const STAR_LAYERS = [
  { count: 4000, size: 1.2, color: 0xaac8ff, opacity: 0.55 },
  { count: 1600, size: 2.2, color: 0x6ea8ff, opacity: 0.7 },
  { count: 400, size: 3.6, color: 0x4e8cff, opacity: 0.85 }
]

const starfieldRef = ref(null)
let starAnimationId = null
let starRenderer = null
let starScene = null
let starCamera = null
let starGroup = null
let starLayers = []
let starTexture = null

// 生成圆形柔光星点贴图：中心亮核 + 柔和光晕
// Generate the round soft-glow star sprite: bright core + gentle halo
const createStarTexture = () => {
  const size = 64
  const canvas = document.createElement('canvas')
  canvas.width = size
  canvas.height = size
  const ctx = canvas.getContext('2d')
  const gradient = ctx.createRadialGradient(size / 2, size / 2, 0, size / 2, size / 2, size / 2)
  gradient.addColorStop(0, 'rgba(255, 255, 255, 1)')
  gradient.addColorStop(0.3, 'rgba(232, 240, 255, 0.85)')
  gradient.addColorStop(0.6, 'rgba(160, 200, 255, 0.22)')
  gradient.addColorStop(1, 'rgba(160, 200, 255, 0)')
  ctx.fillStyle = gradient
  ctx.fillRect(0, 0, size, size)
  const texture = new CanvasTexture(canvas)
  texture.colorSpace = SRGBColorSpace
  return texture
}

// 初始化星空：在立方体空间内随机分布半透明蓝色粒子，相机置于 z=220
// Init starfield: scatter translucent blue particles in a cube space, camera at z=220
const initStarfield = () => {
  const container = starfieldRef.value
  if (!container || starRenderer) return

  starScene = new Scene()
  starCamera = new PerspectiveCamera(75, window.innerWidth / window.innerHeight, 0.1, 2000)
  starCamera.position.z = 220

  starTexture = createStarTexture()
  starGroup = new Group()
  starLayers = STAR_LAYERS.map((layer) => {
    const geometry = new BufferGeometry()
    const positions = new Float32Array(layer.count * 3)
    for (let i = 0; i < positions.length; i++) {
      positions[i] = (Math.random() - 0.5) * CUBE_SIZE
    }
    geometry.setAttribute('position', new BufferAttribute(positions, 3))
    const material = new PointsMaterial({
      color: layer.color,
      size: layer.size,
      map: starTexture,
      transparent: true,
      opacity: layer.opacity,
      sizeAttenuation: true,
      depthWrite: false
    })
    const points = new Points(geometry, material)
    starGroup.add(points)
    return { points, material, baseOpacity: layer.opacity, phase: Math.random() * Math.PI * 2 }
  })
  starScene.add(starGroup)

  starRenderer = new WebGLRenderer({ antialias: true, alpha: true, powerPreference: 'high-performance' })
  starRenderer.setPixelRatio(Math.min(window.devicePixelRatio, 2))
  starRenderer.setSize(window.innerWidth, window.innerHeight)
  // 透明清屏色，露出容器的 CSS 渐变深空底色
  // Transparent clear color to reveal the container's CSS deep-space gradient
  starRenderer.setClearColor(0x000000, 0)
  container.appendChild(starRenderer.domElement)
  window.addEventListener('resize', handleStarfieldResize)

  animateStarfield()
}

// 每帧绕 Y 轴与 X 轴极缓慢旋转整团粒子云，各层相位错开轻微闪烁
// Rotate the whole cloud very slowly around Y/X axes; layers twinkle out of phase
const animateStarfield = () => {
  starAnimationId = requestAnimationFrame(animateStarfield)
  starGroup.rotation.y += 0.0012
  starGroup.rotation.x += 0.0004
  const t = performance.now() * 0.001 * STAR_TWINKLE
  for (const layer of starLayers) {
    layer.material.opacity = layer.baseOpacity * (0.82 + 0.18 * Math.sin(t + layer.phase))
  }
  starRenderer.render(starScene, starCamera)
}

// 窗口 resize 自适应，画布保持全屏
// Adapt to window resize, keep the canvas fullscreen
const handleStarfieldResize = () => {
  if (!starRenderer || !starCamera) return
  starCamera.aspect = window.innerWidth / window.innerHeight
  starCamera.updateProjectionMatrix()
  starRenderer.setSize(window.innerWidth, window.innerHeight)
}

// 离开页面时释放 WebGL 资源，避免上下文泄漏
// Dispose WebGL resources on leave to avoid context leaks
const disposeStarfield = () => {
  cancelAnimationFrame(starAnimationId)
  window.removeEventListener('resize', handleStarfieldResize)
  for (const layer of starLayers) {
    layer.points.geometry.dispose()
    layer.material.dispose()
  }
  starLayers = []
  if (starTexture) {
    starTexture.dispose()
    starTexture = null
  }
  if (starRenderer) {
    starRenderer.dispose()
    starRenderer.forceContextLoss?.()
    starRenderer.domElement.remove()
    starRenderer = null
  }
  starScene = null
  starCamera = null
  starGroup = null
}

// ===== 鼠标交互元素动效（磁性按压 + 弹性回弹） =====
// ===== Mouse-interactive element motion (magnetic press + elastic rebound) =====
const FIELD_RADIUS = 240 // 交互影响半径 px / influence radius
const FIELD_STRENGTH = 12 // 最大推离位移 px / max push displacement
const FIELD_STIFFNESS = 0.1 // 弹簧刚度 / spring stiffness
const FIELD_DAMPING = 0.75 // 弹簧阻尼（带轻微过冲的弹性感）/ spring damping (subtle overshoot)
const FIELD_SCAN_INTERVAL = 90 // 目标元素重扫间隔（帧）/ target rescan interval (frames)
// 参与按压动效的元素选择器 / selectors of elements joining the press effect
const FIELD_SELECTORS = '.why-me-card, .skill-card, .project-card, .timeline-content, .contact-card, .hero-actions .action-btn, .avatar-wrapper'

const fieldStateMap = new Map()
let fieldAnimationId = null
let fieldFrame = 0
const fieldMouse = { x: 0, y: 0, active: false }

// 收集目标元素：数据异步加载后卡片才会渲染，故周期性重扫并增量维护状态
// Collect target elements: cards render after async data, so rescan periodically
const collectFieldTargets = () => {
  const els = document.querySelectorAll(FIELD_SELECTORS)
  const seen = new Set()
  els.forEach((el) => {
    seen.add(el)
    if (!fieldStateMap.has(el)) {
      fieldStateMap.set(el, { el, x: 0, y: 0, vx: 0, vy: 0 })
    }
  })
  for (const key of [...fieldStateMap.keys()]) {
    if (!seen.has(key)) fieldStateMap.delete(key)
  }
}

// 物理步进：推离目标随距离二次衰减，弹簧阻尼积分产生按压与回弹
// Physics step: push target falls off quadratically, spring-damper integrates press & rebound
const updateField = () => {
  const states = [...fieldStateMap.values()]
  // 先集中读取几何信息，再统一写样式，避免逐元素读写触发布局抖动
  // Read all rects first, then write styles, to avoid per-element layout thrash
  const rects = states.map((s) => s.el.getBoundingClientRect())
  for (let i = 0; i < states.length; i++) {
    const s = states[i]
    const rect = rects[i]
    let tx = 0
    let ty = 0
    if (rect.width > 0 && fieldMouse.active) {
      // 减去当前位移还原真实中心，避免位移反馈干扰距离计算
      // Subtract the applied offset to recover the true center (no feedback)
      const cx = rect.left + rect.width / 2 - s.x
      const cy = rect.top + rect.height / 2 - s.y
      const dx = cx - fieldMouse.x
      const dy = cy - fieldMouse.y
      const dist = Math.sqrt(dx * dx + dy * dy)
      if (dist < FIELD_RADIUS && dist > 0.001) {
        const f = 1 - dist / FIELD_RADIUS
        const push = f * f * FIELD_STRENGTH
        tx = (dx / dist) * push
        ty = (dy / dist) * push
      }
    }
    s.vx = (s.vx + (tx - s.x) * FIELD_STIFFNESS) * FIELD_DAMPING
    s.vy = (s.vy + (ty - s.y) * FIELD_STIFFNESS) * FIELD_DAMPING
    s.x += s.vx
    s.y += s.vy
  }
  for (let i = 0; i < states.length; i++) {
    const s = states[i]
    if (!fieldMouse.active && Math.abs(s.x) < 0.02 && Math.abs(s.y) < 0.02 && Math.abs(s.vx) < 0.02 && Math.abs(s.vy) < 0.02) {
      s.x = 0
      s.y = 0
      s.vx = 0
      s.vy = 0
      s.el.style.translate = ''
      s.el.style.rotate = ''
      continue
    }
    // 用独立 transform 属性 translate/rotate，不覆盖元素自身的 CSS hover transform
    // Use individual transform props so the elements' own CSS hover transforms still compose
    s.el.style.translate = `${s.x.toFixed(2)}px ${s.y.toFixed(2)}px`
    s.el.style.rotate = `${(s.x * 0.06).toFixed(3)}deg`
  }
}

const animateField = () => {
  fieldAnimationId = requestAnimationFrame(animateField)
  if (fieldFrame % FIELD_SCAN_INTERVAL === 0) collectFieldTargets()
  fieldFrame++
  updateField()
}

const handleFieldPointerMove = (e) => {
  fieldMouse.x = e.clientX
  fieldMouse.y = e.clientY
  fieldMouse.active = true
}

// 鼠标移出窗口/页面失焦：释放按压，元素弹性回弹
// Pointer leaves the window / page blurs: release the press, elements rebound
const handleFieldPointerLeave = () => {
  fieldMouse.active = false
}

const initField = () => {
  if (fieldAnimationId) return
  // 尊重系统"减少动态效果"偏好 / respect the system reduced-motion preference
  if (window.matchMedia && window.matchMedia('(prefers-reduced-motion: reduce)').matches) return
  collectFieldTargets()
  window.addEventListener('pointermove', handleFieldPointerMove, { passive: true })
  document.documentElement.addEventListener('mouseleave', handleFieldPointerLeave)
  window.addEventListener('blur', handleFieldPointerLeave)
  animateField()
}

const disposeField = () => {
  cancelAnimationFrame(fieldAnimationId)
  window.removeEventListener('pointermove', handleFieldPointerMove)
  document.documentElement.removeEventListener('mouseleave', handleFieldPointerLeave)
  window.removeEventListener('blur', handleFieldPointerLeave)
  fieldAnimationId = null
  fieldStateMap.forEach((s) => {
    s.el.style.translate = ''
    s.el.style.rotate = ''
  })
  fieldStateMap.clear()
  fieldMouse.active = false
}

const getContactParticleStyle = (index) => {
  const size = Math.random() * 4 + 2
  return {
    width: `${size}px`,
    height: `${size}px`,
    left: `${Math.random() * 100}%`,
    top: `${Math.random() * 100}%`,
    animationDelay: `${Math.random() * 5}s`
  }
}

const scrollToProjects = () => {
  document.getElementById('projects')?.scrollIntoView({ behavior: 'smooth' })
}

const scrollToContact = () => {
  document.getElementById('contact')?.scrollIntoView({ behavior: 'smooth' })
}
</script>

<style scoped lang="scss">
// Markdown 面板排版（工作亮点详情与系统架构区块共用；v-html 节点需 :deep 穿透）
// Markdown panel typography shared by feature details & the architecture section (v-html nodes need :deep)
// 面板底色/边距等外观由使用处自行定义
// Panel chrome (background/padding) stays at the usage site
@mixin markdown-panel {
  font-size: 13.5px;
  line-height: 1.8;
  color: var(--el-text-color-regular);
  overflow-wrap: break-word;

  // 首尾元素贴边，避免面板上下出现多余空隙
  // Flush first/last children to avoid extra gaps inside the panel
  > :deep(*:first-child) {
    margin-top: 0;
  }

  > :deep(*:last-child) {
    margin-bottom: 0;
  }

  :deep(p) {
    margin: 0 0 10px;
  }

  :deep(h1), :deep(h2), :deep(h3), :deep(h4), :deep(h5), :deep(h6) {
    margin: 18px 0 8px;
    font-weight: 700;
    line-height: 1.4;
    color: var(--el-text-color-primary);
  }

  :deep(h1) { font-size: 17px; }
  :deep(h2) { font-size: 16px; }
  :deep(h3) { font-size: 15px; }
  :deep(h4), :deep(h5), :deep(h6) { font-size: 14px; }

  :deep(ul), :deep(ol) {
    margin: 0 0 10px;
    padding-left: 20px;

    li {
      margin: 4px 0;
    }

    li::marker {
      color: var(--el-color-primary);
    }
  }

  :deep(a) {
    color: var(--el-color-primary);
    text-decoration: none;

    &:hover {
      text-decoration: underline;
    }
  }

  :deep(strong) {
    color: var(--el-text-color-primary);
    font-weight: 700;
  }

  :deep(code) {
    padding: 2px 6px;
    border-radius: 6px;
    background: var(--el-fill-color);
    color: var(--el-color-primary);
    font-family: 'SFMono-Regular', Consolas, 'Liberation Mono', Menlo, monospace;
    font-size: 12.5px;
  }

  :deep(pre) {
    margin: 0 0 10px;
    padding: 12px 14px;
    border-radius: 10px;
    // 代码块固定深色底，明暗主题下都有足够对比度
    // Fixed dark code background keeps contrast in both themes
    background: #0d1117;
    overflow-x: auto;

    code {
      padding: 0;
      background: transparent;
      color: #e6edf3;
    }
  }

  // Mermaid 图表容器：白底卡片居中展示，宽图横向滚动
  // Mermaid chart container: centered white card, wide diagrams scroll horizontally
  :deep(.mermaid-chart) {
    margin: 0 0 10px;
    padding: 12px;
    background: var(--el-bg-color);
    border: 1px solid var(--el-border-color-lighter);
    border-radius: 10px;
    text-align: center;
    overflow-x: auto;

    svg {
      max-width: 100%;
      height: auto;
    }

    // 渲染失败回退：等宽展示源码
    // Fallback on render failure: monospace source view
    &.mermaid-chart--fallback {
      font-family: 'SFMono-Regular', Consolas, 'Liberation Mono', Menlo, monospace;
      font-size: 12px;
      color: var(--el-text-color-secondary);
      white-space: pre-wrap;
      text-align: left;
    }
  }

  :deep(blockquote) {
    margin: 0 0 10px;
    padding: 8px 14px;
    border-left: 3px solid var(--el-color-primary-light-5);
    background: var(--el-fill-color);
    border-radius: 0 8px 8px 0;
    color: var(--el-text-color-secondary);

    p {
      margin: 0;
    }
  }

  // 块级表格 + 横向滚动，避免宽表撑破移动端卡片
  // Block table with horizontal scroll keeps wide tables inside the card
  :deep(table) {
    display: block;
    width: 100%;
    margin: 0 0 10px;
    border-collapse: collapse;
    font-size: 13px;
    overflow-x: auto;
  }

  :deep(th), :deep(td) {
    border: 1px solid var(--el-border-color-lighter);
    padding: 6px 10px;
    text-align: left;
  }

  :deep(th) {
    background: var(--el-fill-color);
    font-weight: 600;
  }

  :deep(img) {
    display: block;
    max-width: 100%;
    margin: 8px 0;
    border-radius: 8px;
  }

  :deep(hr) {
    margin: 14px 0;
    border: none;
    border-top: 1px solid var(--el-border-color-lighter);
  }
}

.about-container {
  position: relative;
  width: 100%;
  color: var(--el-text-color-primary);
  font-family: 'Inter', -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
  overflow-x: hidden;
}

// 3D 星空背景容器：CSS 渐变作深空底色，WebGL 画布透明叠加
// Starfield container: CSS gradient as the deep-space base, WebGL canvas overlaid transparently
.starfield-bg {
  position: fixed;
  top: 0;
  left: 0;
  width: 100vw;
  height: 100vh;
  z-index: 0;
  overflow: hidden;
  pointer-events: none;
  background: linear-gradient(180deg, #eaf1ff 0%, #f6f9ff 45%, #edf2fc 100%);

  html.dark & {
    background: linear-gradient(180deg, #04070f 0%, #0a1024 45%, #101a38 100%);
  }

  canvas {
    display: block;
  }
}

// 影片海报封面光晕呼吸
// Breathing glow for the promo-film poster cover
@keyframes promoGlow {
  from {
    transform: scale(0.92);
    opacity: 0.75;
  }
  to {
    transform: scale(1.08);
    opacity: 1;
  }
}

@keyframes float-particle {
  0%, 100% {
    transform: translateY(0) translateX(0) scale(1);
    opacity: 0.3;
  }
  25% {
    transform: translateY(-100px) translateX(50px) scale(1.2);
    opacity: 0.5;
  }
  50% {
    transform: translateY(-200px) translateX(-30px) scale(0.8);
    opacity: 0.2;
  }
  75% {
    transform: translateY(-150px) translateX(80px) scale(1.1);
    opacity: 0.4;
  }
}

.section {
  position: relative;
  z-index: 1;
  padding: 80px 24px;
  max-width: 1100px;
  margin: 0 auto;
}

/* 问问问吧：交互主角，给更宽的舞台 */
.ask-section {
  max-width: 1280px;
}

.section-header {
  text-align: center;
  margin-bottom: 60px;

  .section-title {
    font-size: 36px;
    font-weight: 800;
    margin-bottom: 12px;
    color: var(--el-text-color-primary, #1e293b);
    background: linear-gradient(135deg, var(--el-text-color-primary), var(--el-color-primary));
    -webkit-background-clip: text;
    -webkit-text-fill-color: transparent;
    background-clip: text;
  }

  .title-underline {
    width: 80px;
    height: 4px;
    background: linear-gradient(90deg, var(--el-color-primary), #6366f1);
    margin: 0 auto;
    border-radius: 2px;
    position: relative;

    &::after {
      content: '';
      position: absolute;
      width: 12px;
      height: 12px;
      background: var(--el-color-primary);
      border-radius: 50%;
      top: 50%;
      left: 50%;
      transform: translate(-50%, -50%);
      box-shadow: 0 0 10px var(--el-color-primary);
    }
  }

  .section-subtitle {
    margin-top: 16px;
    font-size: 16px;
    color: var(--el-text-color-secondary);
  }
}

/* Scroll Animation Base */
.animate-on-scroll {
  opacity: 0;
  transform: translateY(40px);
  transition: opacity 0.8s cubic-bezier(0.4, 0, 0.2, 1), transform 0.8s cubic-bezier(0.4, 0, 0.2, 1);

  &.animated {
    opacity: 1;
    transform: translateY(0);
  }

  &.delay-1 { transition-delay: 0.2s; }
  &.delay-2 { transition-delay: 0.4s; }
  &.delay-3 { transition-delay: 0.6s; }
}

/* Hero Section */
.hero-section {
  position: relative;
  z-index: 1;
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  text-align: center;
  padding: 80px 24px;
  overflow: hidden;

  // 云海天幕：垫在光斑与内容之下，底部渐隐露出星空，避免与星空生硬切换
  // Cloud-sky dome: beneath blobs and content, fading down into the starfield for a seamless handoff
  .hero-sky {
    z-index: 0;
    -webkit-mask-image: linear-gradient(to bottom, #000 0%, #000 58%, transparent 97%);
    mask-image: linear-gradient(to bottom, #000 0%, #000 58%, transparent 97%);
  }

  .hero-content {
    position: relative;
    z-index: 2;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 24px;
  }

  .avatar-wrapper {
    position: relative;
    margin-bottom: 10px;

    .main-avatar {
      width: 140px;
      height: 140px;
      border-radius: 50%;
      background: linear-gradient(135deg, var(--el-color-primary), #6366f1);
      display: flex;
      align-items: center;
      justify-content: center;
      box-shadow: 0 10px 40px rgba(43, 94, 255, 0.4);
      position: relative;
      // 高于下方铭牌，圆底把铭牌上缘"压"在身后
      // above the nameplate so the circle's bottom tucks it behind
      z-index: 1;

      .avatar-img {
        // 铺满圆形容器，不变形；置于文字层同层级（环在其上）
        // fill the circular container without distortion
        position: absolute;
        inset: 0;
        width: 100%;
        height: 100%;
        object-fit: cover;
        border-radius: 50%;
        z-index: 1;
      }

      .avatar-text {
        font-size: 56px;
        font-weight: 900;
        color: white;
        position: relative;
        z-index: 2;
      }

      .avatar-ring {
        position: absolute;
        width: 100%;
        height: 100%;
        border: 2px solid var(--el-color-primary-light-3);
        border-radius: 50%;
        animation: pulse-ring 3s infinite;

        &.ring-2 {
          animation-delay: 1.5s;
        }
      }

      // 在线状态徽章：右下角 45°，白环 + 极淡呼吸光晕；不占版式，只做"在线"的语义点缀
      // Presence dot at 45°: white ring plus a faint breathing glow — semantic, not layout
      .online-badge {
        position: absolute;
        right: 10px;
        bottom: 10px;
        width: 19px;
        height: 19px;
        border-radius: 50%;
        background: radial-gradient(circle at 32% 30%, #4ade80, #16a34a);
        border: 3px solid rgb(255 255 255 / 96%);
        box-shadow: 0 2px 10px rgb(22 163 74 / 45%);
        z-index: 3;

        // 光晕呼吸而不缩放，避免小圆点视觉上"跳动"
        // glow breathing without scaling, so the dot never visually bounces
        &::after {
          content: '';
          position: absolute;
          inset: -5px;
          border-radius: 50%;
          background: radial-gradient(circle, rgb(34 197 94 / 34%), transparent 68%);
          animation: online-breathe 2.8s ease-in-out infinite;
          pointer-events: none;
        }

        html.dark & {
          border-color: rgb(15 23 42 / 92%);
        }
      }
    }
  }

  // 标题上方的 eyebrow 状态文案：层级只靠字号/字重/颜色/字距，不加任何容器
  // Eyebrow status above the title: hierarchy from size/weight/color/tracking only, no container
  .status-eyebrow {
    margin: -12px 0 -14px;
    font-size: 13px;
    font-weight: 500;
    letter-spacing: 0.1em;
    color: #334155;
    opacity: 0.85;
    // 天空底上的轻微白晕，提升清晰度而非加背景框
    // a faint white halo for legibility on the sky, instead of a background box
    text-shadow: 0 1px 6px rgb(255 255 255 / 55%);

    html.dark & {
      color: #cbd5e1;
      opacity: 0.8;
      text-shadow: none;
    }
  }

  .hero-title {
    font-size: 60px;
    font-weight: 900;
    margin: 0;
    color: var(--el-text-color-primary, #0f172a);
    letter-spacing: -1px;

    // FlickerText 名字特效：在组件内联渐变之上补回原 .highlight 的流动渐变
    // FlickerText name effect: layers the original flowing gradient over the component's inline gradient
    .flicker-name {
      background-size: 200% 200% !important;
      animation: gradient-shift 3s ease infinite;
    }
  }

  .hero-subtitle {
    font-size: 20px;
    color: var(--el-text-color-secondary, #64748b);
    max-width: 600px;
    line-height: 1.6;
    min-height: 32px;
  }

  .hero-actions {
    display: flex;
    gap: 16px;
    margin-top: 10px;

    .action-btn {
      padding: 14px 36px;
      font-weight: 600;
      font-size: 16px;
      // 显式列举过渡属性：排除 translate/rotate（由按压动效逐帧驱动）
      // Explicit transition props: exclude translate/rotate (driven per-frame by the press effect)
      transition: transform 0.4s cubic-bezier(0.4, 0, 0.2, 1), box-shadow 0.4s cubic-bezier(0.4, 0, 0.2, 1);
      position: relative;
      overflow: hidden;

      &::before {
        content: '';
        position: absolute;
        top: 0;
        left: -100%;
        width: 100%;
        height: 100%;
        background: linear-gradient(90deg, transparent, rgba(255,255,255,0.2), transparent);
        transition: left 0.5s;
      }

      &:hover::before {
        left: 100%;
      }

      .btn-content {
        display: flex;
        align-items: center;
        gap: 8px;
      }

      .btn-arrow {
        animation: bounce-down 1.5s ease-in-out infinite;
      }

      &.secondary {
        background-color: var(--el-bg-color);
        border: 2px solid var(--el-border-color);
        color: var(--el-text-color-regular);

        &:hover {
          background-color: var(--el-fill-color-light);
          border-color: var(--el-color-primary);
          color: var(--el-color-primary);
        }
      }

      &:hover {
        transform: translateY(-4px);
        box-shadow: 0 12px 30px rgba(43, 94, 255, 0.3);
      }
    }
  }

  .scroll-indicator {
    margin-top: 40px;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 12px;
    color: var(--el-text-color-secondary);
    font-size: 14px;

    .mouse {
      width: 28px;
      height: 44px;
      border: 2px solid var(--el-text-color-secondary);
      border-radius: 14px;
      display: flex;
      justify-content: center;
      padding-top: 8px;

      .wheel {
        width: 4px;
        height: 10px;
        background: var(--el-color-primary);
        border-radius: 2px;
        animation: scroll-wheel 2s ease-in-out infinite;
      }
    }
  }

  .hero-bg-blobs {
    position: absolute;
    top: 0;
    left: 0;
    width: 100%;
    height: 100%;
    z-index: 1;
    pointer-events: none;

    .blob {
      position: absolute;
      filter: blur(100px);
      opacity: 0.5;
      border-radius: 50%;
      animation: float-blob 15s infinite alternate ease-in-out;

      // 暗色下云海已撑起天幕，彩斑调暗以免与夜空云层打架
      // Dark theme: the cloud dome already fills the sky; dim the blobs to avoid clutter
      html.dark & {
        opacity: 0.22;
      }
    }

    .blob-1 {
      width: 500px;
      height: 500px;
      background: var(--el-color-primary-light-5);
      top: 5%;
      left: 10%;
    }

    .blob-2 {
      width: 400px;
      height: 400px;
      background: #c7d2fe;
      bottom: 10%;
      right: 10%;
      animation-delay: -7s;
    }

    .blob-3 {
      width: 300px;
      height: 300px;
      background: #e0e7ff;
      top: 50%;
      left: 50%;
      animation-delay: -3s;
    }
  }

  .floating-icons {
    position: absolute;
    top: 0;
    left: 0;
    width: 100%;
    height: 100%;
    z-index: 1;
    pointer-events: none;
    overflow: hidden;
  }

  .floating-icon {
    position: absolute;
    font-size: 32px;
    opacity: 0.15;
    animation: float-icon 20s linear infinite;

    &.icon-0 { top: 10%; left: 5%; }
    &.icon-1 { top: 20%; right: 10%; }
    &.icon-2 { top: 60%; left: 8%; }
    &.icon-3 { top: 40%; right: 15%; }
    &.icon-4 { bottom: 20%; left: 15%; }
    &.icon-5 { bottom: 30%; right: 5%; }
  }
}

/* Why Choose Me Section */
.why-me-section {
  background: transparent;
  position: relative;

  &::before {
    content: '';
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    background:
      radial-gradient(ellipse at 20% 50%, rgba(99, 102, 241, 0.08) 0%, transparent 50%),
      radial-gradient(ellipse at 80% 50%, rgba(139, 92, 246, 0.06) 0%, transparent 50%);
    pointer-events: none;
  }
}

.why-me-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(260px, 1fr));
  gap: 24px;
  position: relative;
  z-index: 1;
}

.why-me-card {
  position: relative;
  // 显式建立层叠上下文：配合 .card-glow 的 z-index:-1，保证光晕垫在背景之上、内容之下
  // Establish a stacking context explicitly: keeps .card-glow (z-index:-1) above the card
  // background yet below its content
  isolation: isolate;
  background: rgba(255, 255, 255, 0.6);
  backdrop-filter: blur(20px);
  padding: 32px;
  border-radius: 24px;
  box-shadow: 0 4px 24px rgba(0, 0, 0, 0.06);
  // 显式列举过渡属性：排除 translate/rotate（由按压动效逐帧驱动）
  // Explicit transition props: exclude translate/rotate (driven per-frame by the press effect)
  transition: transform 0.4s cubic-bezier(0.4, 0, 0.2, 1), box-shadow 0.4s cubic-bezier(0.4, 0, 0.2, 1), border-color 0.4s cubic-bezier(0.4, 0, 0.2, 1), background 0.4s cubic-bezier(0.4, 0, 0.2, 1);
  border: 1px solid rgba(255, 255, 255, 0.8);
  overflow: hidden;

  &:hover {
    transform: translateY(-8px);
    box-shadow: 0 20px 40px rgba(43, 94, 255, 0.15);
    border-color: rgba(99, 102, 241, 0.3);
    background: rgba(255, 255, 255, 0.8);

    .card-glow {
      opacity: 1;
    }

    .card-icon-wrapper .icon-bg {
      transform: scale(1.2);
    }
  }

  .card-glow {
    position: absolute;
    // z-index:-1：定位元素默认绘制在非定位兄弟内容之上，hover 光晕会把文字罩住；
    // 沉到内容层之下、卡片背景之上，只做底光
    // z-index:-1: positioned elements paint above non-positioned siblings by default,
    // so the hover glow used to veil the text; sink it below content, above the background
    z-index: -1;
    top: -50%;
    left: -50%;
    width: 200%;
    height: 200%;
    background: radial-gradient(circle, var(--el-color-primary-light-9) 0%, transparent 70%);
    opacity: 0;
    transition: opacity 0.5s;
    pointer-events: none;
  }

  .card-icon-wrapper {
    position: relative;
    width: 72px;
    height: 72px;
    margin-bottom: 24px;

    .icon-bg {
      position: absolute;
      width: 100%;
      height: 100%;
      background: linear-gradient(135deg, rgba(99, 102, 241, 0.1), rgba(139, 92, 246, 0.15));
      border-radius: 20px;
      transition: transform 0.4s;
    }

    .card-emoji {
      position: relative;
      z-index: 2;
      display: flex;
      align-items: center;
      justify-content: center;
      width: 100%;
      height: 100%;
      font-size: 36px;
    }
  }

  .card-title {
    font-size: 20px;
    font-weight: 700;
    margin: 0 0 12px 0;
    color: var(--el-text-color-primary);
  }

  .card-desc {
    font-size: 14px;
    color: var(--el-text-color-secondary);
    line-height: 1.7;
    margin: 0 0 20px 0;
  }

  .card-stats {
    display: flex;
    gap: 24px;
    margin-bottom: 20px;
    padding: 16px;
    background: rgba(99, 102, 241, 0.06);
    border-radius: 16px;

    .stat-item {
      display: flex;
      flex-direction: column;
      align-items: center;
      gap: 4px;

      .stat-number {
        font-size: 24px;
        font-weight: 800;
        background: linear-gradient(135deg, var(--el-color-primary), #6366f1);
        -webkit-background-clip: text;
        -webkit-text-fill-color: transparent;
        background-clip: text;
      }

      .stat-label {
        font-size: 12px;
        color: var(--el-text-color-secondary);
      }
    }
  }

  .card-tags {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;

    .tag {
      background: rgba(99, 102, 241, 0.08);
      color: var(--el-color-primary);
      padding: 6px 14px;
      border-radius: 20px;
      font-size: 12px;
      font-weight: 500;
      transition: all 0.2s;

      &:hover {
        background: rgba(99, 102, 241, 0.15);
        transform: scale(1.05);
      }
    }
  }
}

/* Skills Section */
.skills-section {
  background: transparent;
}

.skills-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
  gap: 24px;

  .skill-card {
    background: var(--el-bg-color);
    padding: 30px;
    border-radius: 24px;
    box-shadow: 0 4px 20px rgba(0, 0, 0, 0.03);
    // 显式列举过渡属性：排除 translate/rotate（由按压动效逐帧驱动）
    // Explicit transition props: exclude translate/rotate (driven per-frame by the press effect)
    transition: transform 0.4s cubic-bezier(0.4, 0, 0.2, 1), box-shadow 0.4s cubic-bezier(0.4, 0, 0.2, 1), border-color 0.4s cubic-bezier(0.4, 0, 0.2, 1);
    border: 1px solid var(--el-border-color-lighter);

    &:hover {
      transform: translateY(-8px);
      box-shadow: 0 16px 40px rgba(43, 94, 255, 0.12);
      border-color: var(--el-color-primary-light-5);
    }

    .skill-icon {
      width: 60px;
      height: 60px;
      border-radius: 18px;
      background: linear-gradient(135deg, var(--el-color-primary-light-9), var(--el-color-primary-light-7));
      display: flex;
      align-items: center;
      justify-content: center;
      margin-bottom: 20px;

      .el-icon {
        font-size: 30px;
        color: var(--el-color-primary);
      }
    }

    .skill-title {
      font-size: 22px;
      font-weight: 700;
      margin: 0 0 16px 0;
      color: var(--el-text-color-primary);
    }

    .skill-tags {
      display: flex;
      flex-wrap: wrap;
      gap: 10px;
      margin-bottom: 20px;

      .skill-tag {
        background-color: var(--el-fill-color-light);
        color: var(--el-text-color-regular);
        padding: 8px 14px;
        border-radius: 10px;
        font-size: 13px;
        font-weight: 500;
        transition: all 0.3s;

        &:hover {
          background-color: var(--el-color-primary-light-9);
          color: var(--el-color-primary);
          transform: translateY(-2px);
        }
      }
    }

    .skill-progress {
      display: flex;
      align-items: center;
      gap: 12px;

      .progress-bar {
        flex: 1;
        height: 8px;
        background: var(--el-fill-color-light);
        border-radius: 4px;
        overflow: hidden;

        .progress-fill {
          height: 100%;
          background: linear-gradient(90deg, var(--el-color-primary), #6366f1);
          border-radius: 4px;
          transition: width 1.5s cubic-bezier(0.4, 0, 0.2, 1);
          position: relative;

          &::after {
            content: '';
            position: absolute;
            top: 0;
            left: 0;
            width: 100%;
            height: 100%;
            background: linear-gradient(90deg, transparent, rgba(255,255,255,0.3), transparent);
            animation: shimmer 2s infinite;
          }
        }
      }

      .progress-text {
        font-size: 14px;
        font-weight: 600;
        color: var(--el-color-primary);
        min-width: 40px;
      }
    }
  }
}

/* Projects Section */
.projects-section {
  background: transparent;
}

.projects-grid {
  display: grid;
  grid-template-columns: 1fr;
  gap: 36px;
  max-width: 1080px;
  margin: 0 auto;
}

/* 项目总览入口按钮：渐变描边胶囊，通往全屏速览 */
/* Project overview entry: gradient-outlined pill opening the fullscreen brief */
.overview-entry {
  display: flex;
  justify-content: center;
  margin: -26px auto 34px;

  .overview-entry-btn {
    display: inline-flex;
    align-items: center;
    gap: 9px;
    padding: 12px 22px;
    border: 1px solid var(--el-color-primary-light-5);
    border-radius: 999px;
    background: linear-gradient(135deg, var(--el-color-primary-light-9), var(--el-bg-color));
    color: var(--el-color-primary);
    font-family: inherit;
    font-size: 14px;
    font-weight: 600;
    cursor: pointer;
    box-shadow: 0 8px 24px rgba(43, 94, 255, 0.12);
    transition: transform 0.3s cubic-bezier(0.4, 0, 0.2, 1), box-shadow 0.3s, border-color 0.3s;

    em {
      font-style: normal;
      font-size: 12px;
      font-weight: 500;
      color: var(--el-text-color-secondary);
    }

    .overview-entry-arrow {
      transition: transform 0.3s;
    }

    &:hover {
      transform: translateY(-2px);
      border-color: var(--el-color-primary);
      box-shadow: 0 12px 30px rgba(43, 94, 255, 0.22);

      .overview-entry-arrow {
        transform: translateX(4px);
      }
    }
  }
}

/* 项目类别切换器：滑动指示的胶囊分段控件 */
/* Project category switcher: pill segmented control with sliding thumb */
.project-filter {
  display: flex;
  justify-content: center;
  margin: 0 auto 44px;
  max-width: 1080px;
}

.filter-track {
  position: relative;
  display: grid;
  grid-auto-flow: column;
  grid-auto-columns: 1fr;
  padding: 5px;
  border-radius: 999px;
  background: var(--el-bg-color);
  border: 1px solid var(--el-border-color-lighter);
  box-shadow: 0 8px 24px rgba(15, 23, 42, 0.08);
}

.filter-thumb {
  position: absolute;
  top: 5px;
  bottom: 5px;
  left: 5px;
  width: calc((100% - 10px) / 3);
  border-radius: 999px;
  background: linear-gradient(135deg, var(--el-color-primary), var(--el-color-primary-light-3));
  box-shadow: 0 4px 14px rgba(43, 94, 255, 0.35);
  transition: transform 0.35s cubic-bezier(0.4, 0, 0.2, 1);
}

.filter-btn {
  position: relative;
  z-index: 1;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  padding: 9px 22px;
  border: none;
  background: transparent;
  border-radius: 999px;
  font-size: 14px;
  font-family: inherit;
  color: var(--el-text-color-regular);
  cursor: pointer;
  white-space: nowrap;
  transition: color 0.3s;
}

.filter-btn:hover {
  color: var(--el-text-color-primary);
}

.filter-btn.active {
  color: #fff;
}

.filter-count {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 20px;
  height: 20px;
  padding: 0 6px;
  border-radius: 999px;
  font-size: 12px;
  background: var(--el-fill-color);
  color: var(--el-text-color-secondary);
  transition: background 0.3s, color 0.3s;
}

.filter-btn.active .filter-count {
  background: rgba(255, 255, 255, 0.25);
  color: #fff;
}

.project-card {
  scroll-margin-top: 24px;
  background: var(--el-bg-color);
  border-radius: 24px;
  overflow: hidden;
  box-shadow: 0 10px 30px rgba(0, 0, 0, 0.05);
  transition: box-shadow 0.4s cubic-bezier(0.4, 0, 0.2, 1), transform 0.4s cubic-bezier(0.4, 0, 0.2, 1);
  display: grid;
  grid-template-columns: 1fr;

  @media (min-width: 768px) {
    grid-template-columns: 42% 1fr;
  }

  &:hover {
    transform: translateY(-6px);
    box-shadow: 0 24px 50px rgba(43, 94, 255, 0.15);
  }

  &.expanded {
    box-shadow: 0 24px 50px rgba(43, 94, 255, 0.2);
  }

  .project-image {
    height: 280px;
    position: relative;
    display: flex;
    align-items: center;
    justify-content: center;
    overflow: hidden;
    cursor: pointer;

    @media (min-width: 768px) {
      height: auto;
      min-height: 320px;
    }

    // 封面轮播：铺满整个图区，压在渐变背景之上、角标/展开按钮之下
    // Cover carousel fills the media area, above gradient, below badge/expand hint
    .cover-carousel {
      position: absolute;
      inset: 0;
      z-index: 0;

      :deep(.el-carousel__container) {
        height: 100%;
      }

      :deep(.el-carousel__arrow) {
        background: rgba(0, 0, 0, 0.35);
      }

      .cover-media-wrap {
        position: absolute;
        inset: 0;
        overflow: hidden;
      }

      // 模糊垫底：放大超出容器，避免 blur 边缘露白
      // Blurred oversized copy as backdrop; oversize hides blur edge artifacts
      .cover-media-blur {
        position: absolute;
        inset: -24px;
        width: calc(100% + 48px);
        height: calc(100% + 48px);
        object-fit: cover;
        filter: blur(28px) brightness(0.85) saturate(1.1);
      }

      // 主体媒体：contain 完整展示，不裁切
      // Main media: contain — fully visible, no cropping
      .cover-media {
        position: absolute;
        inset: 0;
        display: block;
        width: 100%;
        height: 100%;
        object-fit: contain;
        cursor: zoom-in;
      }
    }

    &.project-gradient-1 {
      background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
    }

    &.project-gradient-2 {
      background: linear-gradient(135deg, #f093fb 0%, #f5576c 100%);
    }

    &.project-gradient-3 {
      background: linear-gradient(135deg, #4facfe 0%, #00f2fe 100%);
    }

    &.project-gradient-4 {
      background: linear-gradient(135deg, #43e97b 0%, #38f9d7 100%);
    }

    .project-icon {
      width: 90px;
      height: 90px;
      background: rgba(255, 255, 255, 0.2);
      backdrop-filter: blur(10px);
      border-radius: 24px;
      display: flex;
      align-items: center;
      justify-content: center;
      transition: all 0.4s ease;

      .el-icon {
        font-size: 44px;
        color: white;
      }
    }

    // 介绍影片海报封面（Txing AI 项目专属）：深空底 + 字标 + 播放胶囊
    // Promo-film poster cover (Txing AI only): deep-space base + wordmark + play pill
    .promo-cover {
      position: absolute;
      inset: 0;
      display: flex;
      flex-direction: column;
      align-items: center;
      justify-content: center;
      gap: 14px;
      background:
        radial-gradient(120% 90% at 50% 0%, #0a1226 0%, #05070f 55%, #04060d 100%);
      overflow: hidden;
    }

    .promo-cover-glow {
      position: absolute;
      width: 65%;
      aspect-ratio: 1;
      border-radius: 50%;
      background: radial-gradient(circle, rgba(77, 163, 255, 0.28) 0%, rgba(168, 85, 247, 0.16) 45%, transparent 70%);
      filter: blur(30px);
      animation: promoGlow 6s ease-in-out infinite alternate;
    }

    .promo-cover-mark {
      position: relative;
      font-size: clamp(30px, 3.4vw, 46px);
      font-weight: 800;
      letter-spacing: 0.1em;
      background: linear-gradient(110deg, #dfe9ff 20%, #9dc4ff 45%, #4da3ff 62%, #c9b2fb 82%);
      -webkit-background-clip: text;
      background-clip: text;
      -webkit-text-fill-color: transparent;
    }

    .promo-cover-sub {
      position: relative;
      font-size: clamp(12px, 1.1vw, 15px);
      letter-spacing: 0.5em;
      text-indent: 0.5em;
      color: rgba(206, 224, 255, 0.72);
    }

    .promo-cover-play {
      position: relative;
      display: inline-flex;
      align-items: center;
      gap: 8px;
      margin-top: 10px;
      padding: 10px 22px;
      border-radius: 999px;
      font-size: 13px;
      letter-spacing: 0.06em;
      color: #eaf2ff;
      border: 1px solid rgba(130, 168, 255, 0.45);
      background: rgba(24, 40, 80, 0.55);
      backdrop-filter: blur(6px);
      transition: all 0.35s ease;
    }

    .project-image:hover .promo-cover-play {
      border-color: rgba(124, 232, 255, 0.8);
      box-shadow: 0 0 26px rgba(96, 200, 255, 0.35);
      transform: translateY(-2px);
    }

    .project-badge {
      position: absolute;
      top: 16px;
      right: 16px;
      background: rgba(255, 255, 255, 0.25);
      backdrop-filter: blur(10px);
      color: white;
      padding: 8px 16px;
      border-radius: 20px;
      font-size: 12px;
      font-weight: 600;
    }

    .expand-hint {
      position: absolute;
      bottom: 16px;
      left: 50%;
      transform: translateX(-50%);
      background: rgba(255, 255, 255, 0.2);
      backdrop-filter: blur(10px);
      width: 40px;
      height: 40px;
      border-radius: 50%;
      display: flex;
      align-items: center;
      justify-content: center;
      transition: all 0.3s;

      .expand-icon {
        color: white;
        font-size: 20px;
        transition: transform 0.3s;

        &.rotated {
          transform: rotate(180deg);
        }
      }
    }

    &:hover {
      .project-icon {
        transform: scale(1.1) rotate(5deg);
      }

      .expand-hint {
        background: rgba(255, 255, 255, 0.3);
      }
    }
  }

  .project-info {
    padding: 32px;
    display: flex;
    flex-direction: column;
    gap: 12px;
    flex: 1;
    min-width: 0;

    @media (min-width: 768px) {
      padding: 36px 40px;
    }

    .project-tags {
      display: flex;
      gap: 8px;
      flex-wrap: wrap;

      .project-tag {
        font-size: 12px;
        color: var(--el-color-primary);
        background: var(--el-color-primary-light-9);
        padding: 6px 12px;
        border-radius: 8px;
        font-weight: 600;
        transition: all 0.2s;

        &:hover {
          background: var(--el-color-primary-light-7);
          transform: scale(1.05);
        }
      }
    }

    .project-name {
      font-size: 24px;
      font-weight: 800;
      margin: 0;
      color: var(--el-text-color-primary);
      cursor: pointer;
      transition: color 0.2s;

      &:hover {
        color: var(--el-color-primary);
      }
    }

    .project-desc {
      color: var(--el-text-color-secondary);
      line-height: 1.7;
      margin: 0;
      font-size: 14px;
    }

    .project-highlights {
      display: flex;
      flex-direction: column;
      gap: 10px;
      margin-top: 12px;

      .highlight-item {
        display: flex;
        align-items: flex-start;
        gap: 10px;
        font-size: 13px;
        color: var(--el-text-color-regular);

        .el-icon {
          color: #10b981;
          font-size: 18px;
          margin-top: 2px;
          flex-shrink: 0;
        }
      }
    }

    .project-link {
      display: inline-flex;
      align-items: center;
      gap: 8px;
      color: var(--el-color-primary);
      font-weight: 600;
      font-size: 14px;
      text-decoration: none;
      margin-top: 16px;
      padding: 10px 20px;
      background: var(--el-color-primary-light-9);
      border-radius: 12px;
      width: fit-content;
      transition: all 0.3s;

      &:hover {
        background: var(--el-color-primary);
        color: white;
        transform: translateX(4px);
      }
    }
  }

  /* Expanded Detail */
  .project-detail {
    grid-column: 1 / -1;
    border-top: 1px solid var(--el-border-color-lighter);
    padding: 32px 40px;
    background: var(--el-fill-color-lighter);

    @media (max-width: 767px) {
      padding: 28px;
    }

    .detail-header {
      display: flex;
      align-items: center;
      justify-content: space-between;
      margin-bottom: 24px;

      h4 {
        font-size: 18px;
        font-weight: 700;
        margin: 0;
        color: var(--el-text-color-primary);
      }
    }

    // 项目介绍影片区（Txing AI 专属）：胶囊 tab 在「理念影片 / 作品视频」间切换
    // Project promo film area (Txing AI only): pill tabs switch between concept film and media videos
    .detail-promo-wrap {
      max-width: 900px;
      margin: 0 auto 28px;

      .promo-tabs {
        display: flex;
        flex-wrap: wrap;
        justify-content: center;
        gap: 10px;
        margin-bottom: 14px;
      }

      .promo-tab {
        display: inline-flex;
        align-items: center;
        gap: 6px;
        padding: 8px 18px;
        border: 1px solid var(--el-border-color);
        border-radius: 999px;
        background: var(--el-bg-color);
        color: var(--el-text-color-regular);
        font-size: 14px;
        cursor: pointer;
        transition: all 0.25s;

        .el-icon {
          font-size: 15px;
        }

        &:hover {
          color: var(--el-color-primary);
          border-color: var(--el-color-primary-light-5);
        }

        &.active {
          background: var(--el-color-primary);
          border-color: var(--el-color-primary);
          color: #fff;
          box-shadow: 0 4px 14px var(--el-color-primary-light-5);
        }
      }

      :deep(.detail-promo) {
        margin: 0;
      }

      .detail-promo-video {
        display: block;
        width: 100%;
        aspect-ratio: 16 / 9;
        border-radius: 16px;
        background: #000;
        box-shadow: 0 8px 30px rgba(0, 0, 0, 0.18);
      }
    }

    .media-gallery {
      margin-bottom: 24px;

      .gallery-scroll {
        display: flex;
        gap: 16px;
        overflow-x: auto;
        padding-bottom: 12px;
        scrollbar-width: thin;

        &::-webkit-scrollbar {
          height: 6px;
        }

        &::-webkit-scrollbar-thumb {
          background: var(--el-color-primary-light-5);
          border-radius: 3px;
        }
      }

      .media-item {
        position: relative;
        flex-shrink: 0;
        width: 280px;
        border-radius: 16px;
        overflow: hidden;
        background: var(--el-bg-color);
        box-shadow: 0 4px 15px rgba(0, 0, 0, 0.1);
        transition: all 0.3s;
        cursor: pointer;

        &:hover {
          transform: scale(1.03);
          box-shadow: 0 8px 25px rgba(0, 0, 0, 0.15);
        }

        // 视频缩略图中央的播放角标（点击缩略图进灯箱播放）
        // Play badge over video thumbnails (click opens the lightbox player)
        .media-play-badge {
          position: absolute;
          top: 80px;
          left: 50%;
          transform: translate(-50%, -50%);
          width: 44px;
          height: 44px;
          border-radius: 50%;
          background: rgba(0, 0, 0, 0.45);
          backdrop-filter: blur(4px);
          border: 1.5px solid rgba(255, 255, 255, 0.75);
          color: #fff;
          display: flex;
          align-items: center;
          justify-content: center;
          font-size: 22px;
          pointer-events: none;
        }

        img, video {
          width: 100%;
          height: 160px;
          object-fit: cover;
        }

        .media-caption {
          padding: 12px;
          font-size: 13px;
          color: var(--el-text-color-secondary);
          text-align: center;
        }
      }
    }

    .tech-stack, .key-features {
      margin-bottom: 24px;

      h4 {
        font-size: 16px;
        font-weight: 700;
        margin: 0 0 16px 0;
        color: var(--el-text-color-primary);
      }
    }

    // 系统架构区块：标题在卡片外（与技术栈/工作亮点一致），头部点击收展，默认展开
    // Architecture section: title outside the card (consistent with tech stack / features), header toggles collapse, open by default
    .arch-section {
      margin-bottom: 24px;

      .arch-header {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: 8px;
        margin-bottom: 16px;
        cursor: pointer;
        user-select: none;

        h4 {
          font-size: 16px;
          font-weight: 700;
          margin: 0;
          color: var(--el-text-color-primary);
        }

        .arch-tools {
          display: flex;
          align-items: center;
          gap: 8px;
        }

        .arch-zoom-btn {
          font-size: 13px;
          color: var(--el-color-primary);

          .el-icon {
            margin-right: 4px;
          }
        }

        .arch-chevron {
          color: var(--el-color-primary);
          transition: transform 0.3s;
        }
      }

      &.arch-open .arch-chevron {
        transform: rotate(180deg);
      }

      // 与亮点详情一致的 0fr→1fr 收展动画
      // Same 0fr→1fr expand animation as feature details
      .arch-body-wrap {
        display: grid;
        grid-template-rows: 0fr;
        transition: grid-template-rows 0.35s cubic-bezier(0.4, 0, 0.2, 1);

        .arch-body-clip {
          overflow: hidden;
        }
      }

      &.arch-open .arch-body-wrap {
        grid-template-rows: 1fr;
      }

      // 架构内容卡片：与技术栈/亮点条目同为白卡，Markdown 排版共用 markdown-panel
      // Architecture content card: white card like tech/feature items; Markdown typography via markdown-panel
      .arch-body {
        padding: 16px 18px;
        background: var(--el-bg-color);
        border: 1px solid var(--el-border-color-lighter);
        border-radius: 16px;
        box-shadow: 0 2px 8px rgba(0, 0, 0, 0.05);

        @include markdown-panel;
      }
    }

    .tech-items {
      display: flex;
      flex-wrap: wrap;
      gap: 12px;

      .tech-item {
        display: flex;
        align-items: center;
        gap: 8px;
        background: var(--el-bg-color);
        padding: 10px 18px;
        border-radius: 12px;
        font-size: 14px;
        font-weight: 500;
        box-shadow: 0 2px 8px rgba(0, 0, 0, 0.05);
        transition: all 0.2s;

        &:hover {
          transform: translateY(-2px);
          box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
        }

        .tech-icon {
          font-size: 20px;
        }
      }
    }

    .features-grid {
      // 单列布局：展开的详细设计需要整行宽度才可读
      // Single column: expanded design details need the full row width
      display: grid;
      grid-template-columns: 1fr;
      gap: 12px;

      .feature-item {
        display: flex;
        gap: 14px;
        background: var(--el-bg-color);
        padding: 18px;
        border-radius: 16px;
        box-shadow: 0 2px 8px rgba(0, 0, 0, 0.05);
        border: 1px solid transparent;
        transition: box-shadow 0.2s, border-color 0.2s;

        // 有详情的项可点击展开
        // Items with details are clickable
        &.has-detail {
          cursor: pointer;
        }

        &.detail-open {
          border-color: var(--el-color-primary-light-7);
        }

        &:hover {
          box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
        }

        .feature-icon {
          font-size: 28px;
          flex-shrink: 0;
        }

        .feature-body {
          flex: 1;
          min-width: 0;
        }

        .feature-head {
          display: flex;
          align-items: center;
          justify-content: space-between;
          gap: 8px;
          margin-bottom: 6px;

          h5 {
            font-size: 15px;
            font-weight: 700;
            margin: 0;
            color: var(--el-text-color-primary);
          }

          .feature-chevron {
            color: var(--el-color-primary);
            transition: transform 0.3s;
          }
        }

        &.detail-open .feature-chevron {
          transform: rotate(180deg);
        }

        p {
          font-size: 13px;
          color: var(--el-text-color-secondary);
          margin: 0;
          line-height: 1.5;
        }

        // 0fr→1fr 网格展开动画（内容始终渲染，比 max-height 更稳）
        // 0fr→1fr grid expand animation (content stays rendered; more robust than max-height)
        .feature-detail-wrap {
          display: grid;
          grid-template-rows: 0fr;
          transition: grid-template-rows 0.35s cubic-bezier(0.4, 0, 0.2, 1);

          .feature-detail-clip {
            overflow: hidden;
          }

          // 详情面板：Markdown 渲染容器（v-html 节点不在模板中，需 :deep 穿透）
          // Detail panel: Markdown container (v-html nodes are outside the template, :deep required)
          .feature-detail {
            margin-top: 12px;
            padding: 16px 18px;
            background: var(--el-fill-color-light);
            border: 1px solid var(--el-border-color-lighter);
            border-radius: 12px;

            @include markdown-panel;
          }
        }

        &.detail-open .feature-detail-wrap {
          grid-template-rows: 1fr;
        }
      }
    }
  }
}

/* Slide Fade Transition */
.slide-fade-enter-active {
  transition: opacity 0.4s cubic-bezier(0.4, 0, 0.2, 1), transform 0.4s cubic-bezier(0.4, 0, 0.2, 1), max-height 0.4s cubic-bezier(0.4, 0, 0.2, 1);
  overflow: hidden;
}

.slide-fade-leave-active {
  transition: opacity 0.3s cubic-bezier(0.4, 0, 0.2, 1), transform 0.3s cubic-bezier(0.4, 0, 0.2, 1), max-height 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  overflow: hidden;
}

.slide-fade-enter-from {
  transform: translateY(-20px);
  opacity: 0;
  max-height: 0;
}

.slide-fade-leave-to {
  transform: translateY(-10px);
  opacity: 0;
  max-height: 0;
}

.slide-fade-enter-to,
.slide-fade-leave-from {
  max-height: 1000px;
}

/* Timeline Section */
.timeline-section {
  background: transparent;
}

.timeline {
  position: relative;
  max-width: 700px;
  margin: 0 auto;

  &::before {
    content: '';
    position: absolute;
    left: 20px;
    top: 0;
    bottom: 0;
    width: 3px;
    background: linear-gradient(180deg, var(--el-color-primary), var(--el-color-primary-light-3), transparent);
    border-radius: 2px;
  }

  .timeline-item {
    position: relative;
    padding-left: 60px;
    margin-bottom: 40px;

    &:last-child {
      margin-bottom: 0;
    }

    .timeline-dot {
      position: absolute;
      left: 10px;
      top: 0;
      width: 24px;
      height: 24px;
      background: var(--el-bg-color);
      border: 3px solid var(--el-color-primary);
      border-radius: 50%;
      z-index: 2;
      display: flex;
      align-items: center;
      justify-content: center;

      .dot-inner {
        width: 8px;
        height: 8px;
        background: var(--el-color-primary);
        border-radius: 50%;
      }

      .dot-pulse {
        position: absolute;
        width: 100%;
        height: 100%;
        border-radius: 50%;
        border: 2px solid var(--el-color-primary);
        animation: pulse-ring 2s infinite;
      }
    }

    .timeline-content {
      background: var(--el-bg-color);
      padding: 28px;
      border-radius: 20px;
      box-shadow: 0 4px 20px rgba(0, 0, 0, 0.04);
      // 显式列举过渡属性：排除 translate/rotate（由按压动效逐帧驱动）
      // Explicit transition props: exclude translate/rotate (driven per-frame by the press effect)
      transition: transform 0.4s cubic-bezier(0.4, 0, 0.2, 1), box-shadow 0.4s cubic-bezier(0.4, 0, 0.2, 1), border-color 0.4s cubic-bezier(0.4, 0, 0.2, 1);
      border: 1px solid var(--el-border-color-lighter);

      &:hover {
        transform: translateX(12px);
        box-shadow: 0 12px 30px rgba(43, 94, 255, 0.1);
        border-color: var(--el-color-primary-light-5);
      }

      .timeline-time {
        font-size: 14px;
        font-weight: 600;
        color: var(--el-color-primary);
        margin-bottom: 10px;
        display: inline-block;
        background: var(--el-color-primary-light-9);
        padding: 4px 12px;
        border-radius: 8px;
      }

      .timeline-title {
        font-size: 20px;
        font-weight: 700;
        margin: 0 0 10px 0;
        color: var(--el-text-color-primary);
      }

      .timeline-desc {
        font-size: 14px;
        color: var(--el-text-color-secondary);
        line-height: 1.7;
        margin: 0 0 16px 0;
      }

      .timeline-tags {
        display: flex;
        flex-wrap: wrap;
        gap: 8px;

        .timeline-tag {
          font-size: 12px;
          color: var(--el-text-color-regular);
          background: var(--el-fill-color-light);
          padding: 6px 12px;
          border-radius: 8px;
          font-weight: 500;
        }
      }
    }
  }
}

/* Contact Section */
.contact-section {
  display: flex;
  justify-content: center;
  text-align: center;
  padding-bottom: 100px;
}

.contact-card {
  position: relative;
  background: linear-gradient(135deg, #0f172a 0%, #1e293b 100%);
  color: white;
  padding: 70px 40px;
  border-radius: 36px;
  width: 100%;
  max-width: 850px;
  box-shadow: 0 25px 60px rgba(15, 23, 42, 0.4);
  overflow: hidden;

  .contact-bg-gradient {
    position: absolute;
    top: -50%;
    left: -50%;
    width: 200%;
    height: 200%;
    background: radial-gradient(circle, rgba(43, 94, 255, 0.15) 0%, transparent 70%);
    animation: rotate-gradient 20s linear infinite;
    pointer-events: none;
  }

  .contact-particles {
    position: absolute;
    top: 0;
    left: 0;
    width: 100%;
    height: 100%;
    pointer-events: none;

    .contact-particle {
      position: absolute;
      background: rgba(255, 255, 255, 0.1);
      border-radius: 50%;
      animation: float-particle 15s linear infinite;
    }
  }

  h2 {
    position: relative;
    font-size: 36px;
    font-weight: 800;
    margin-bottom: 20px;
    z-index: 1;
  }

  p {
    position: relative;
    font-size: 18px;
    color: #94a3b8;
    margin-bottom: 48px;
    z-index: 1;
  }

  .contact-links {
    position: relative;
    display: flex;
    justify-content: center;
    gap: 24px;
    flex-wrap: wrap;
    z-index: 1;

    .contact-link {
      display: flex;
      align-items: center;
      gap: 10px;
      background: rgba(255, 255, 255, 0.1);
      color: white;
      padding: 16px 32px;
      border-radius: 16px;
      text-decoration: none;
      font-weight: 600;
      font-size: 16px;
      transition: all 0.4s cubic-bezier(0.4, 0, 0.2, 1);
      border: 1px solid rgba(255, 255, 255, 0.1);
      backdrop-filter: blur(10px);

      &:hover {
        background: rgba(255, 255, 255, 0.2);
        transform: translateY(-4px);
        border-color: rgba(255, 255, 255, 0.3);
        box-shadow: 0 12px 30px rgba(0, 0, 0, 0.3);
      }
    }
  }
}

/* Animations */
@keyframes float-blob {
  0% { transform: translate(0, 0) scale(1); }
  33% { transform: translate(30px, -50px) scale(1.1); }
  66% { transform: translate(-20px, 30px) scale(0.9); }
  100% { transform: translate(50px, 50px) scale(1.05); }
}
@keyframes online-breathe {
  0%, 100% { opacity: 0.45; transform: scale(0.92); }
  50% { opacity: 1; transform: scale(1.1); }
}

@keyframes pulse-ring {
  0% { transform: scale(1); opacity: 1; }
  100% { transform: scale(1.5); opacity: 0; }
}
@keyframes rotate-gradient {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}

@keyframes gradient-shift {
  0%, 100% { background-position: 0% 50%; }
  50% { background-position: 100% 50%; }
}

@keyframes bounce-down {
  0%, 100% { transform: translateY(0); }
  50% { transform: translateY(4px); }
}

@keyframes scroll-wheel {
  0% { transform: translateY(0); opacity: 1; }
  100% { transform: translateY(12px); opacity: 0; }
}

@keyframes float-icon {
  0% { transform: translateY(0) rotate(0deg); }
  25% { transform: translateY(-30px) rotate(90deg); }
  50% { transform: translateY(-10px) rotate(180deg); }
  75% { transform: translateY(-40px) rotate(270deg); }
  100% { transform: translateY(0) rotate(360deg); }
}

@keyframes shimmer {
  0% { transform: translateX(-100%); }
  100% { transform: translateX(100%); }
}

/* Responsive */
@media screen and (max-width: 768px) {
  .hero-title {
    font-size: 36px !important;
  }

  .hero-subtitle {
    font-size: 16px !important;
  }

  .hero-actions {
    flex-direction: column;
    width: 100%;
    max-width: 300px;
  }

  .projects-grid {
    max-width: 100%;
  }

  .skills-grid {
    grid-template-columns: 1fr;
  }

  .why-me-grid {
    grid-template-columns: 1fr;
  }

  .section {
    padding: 60px 16px;
  }

  .section-header {
    .section-title {
      font-size: 28px;
    }
  }

  .contact-card {
    padding: 40px 24px;
    border-radius: 24px;

    h2 {
      font-size: 24px;
    }

    p {
      font-size: 16px;
    }
  }

  .project-card {
    grid-template-columns: 1fr;

    .project-image {
      height: 220px;
      min-height: 0;
    }

    .project-info {
      padding: 28px;
    }

    .project-detail {
      .features-grid {
        grid-template-columns: 1fr;
      }
    }
  }
}

// 架构图查看器：teleport 到 body 的全屏遮罩（深色底 + 白色画布卡片）
// Architecture viewer: fullscreen overlay teleported to body (dark base + white stage card)
.arch-viewer {
  position: fixed;
  inset: 0;
  z-index: 3000;
  display: flex;
  flex-direction: column;
  background: rgba(15, 23, 42, 0.92);

  .arch-viewer-toolbar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    flex-wrap: wrap;
    gap: 8px;
    padding: 12px 20px;
    color: #e2e8f0;

    .arch-viewer-title {
      font-size: 14px;
      font-weight: 600;
    }

    .arch-viewer-ops {
      display: flex;
      align-items: center;
      gap: 10px;

      button {
        width: 32px;
        height: 32px;
        display: grid;
        place-items: center;
        border: 1px solid rgba(226, 232, 240, 0.25);
        border-radius: 8px;
        background: rgba(255, 255, 255, 0.08);
        color: #e2e8f0;
        cursor: pointer;
        transition: background 0.2s;

        &:hover {
          background: rgba(255, 255, 255, 0.18);
        }
      }

      .arch-viewer-scale {
        min-width: 44px;
        text-align: center;
        font-size: 13px;
      }
    }
  }

  .arch-viewer-canvas {
    flex: 1;
    position: relative;
    overflow: hidden;

    .arch-viewer-stage {
      position: absolute;
      top: 0;
      left: 0;
      width: max-content;
      padding: 16px;
      background: #ffffff;
      border-radius: 12px;
      box-shadow: 0 12px 48px rgba(0, 0, 0, 0.45);
      cursor: grab;
      user-select: none;
      transform-origin: 0 0;

      &:active {
        cursor: grabbing;
      }

      :deep(svg) {
        display: block;
      }
    }
  }

  .arch-viewer-tip {
    padding: 10px 0 14px;
    text-align: center;
    font-size: 12px;
    color: rgba(226, 232, 240, 0.55);
  }
}

.viewer-fade-enter-active,
.viewer-fade-leave-active {
  transition: opacity 0.2s;
}

.viewer-fade-enter-from,
.viewer-fade-leave-to {
  opacity: 0;
}
</style>
