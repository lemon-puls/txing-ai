<template>
  <div ref="detailRootRef" class="project-detail">
    <div class="detail-topbar">
      <div class="detail-heading">
        <span class="detail-mono">CASE STUDY</span>
        <h4>方案设计与项目实现</h4>
      </div>
      <button type="button" class="detail-close" aria-label="收起项目详情" @click="$emit('close')">
        <el-icon><Close /></el-icon>
        <span>收起</span>
      </button>
    </div>

    <!-- 介绍影片区（Txing AI 专属）：理念影片（代码动画）与作品媒体视频切换 -->
    <div v-if="isPromo" class="detail-block promo-wrap">
      <div class="promo-tabs" role="tablist" aria-label="介绍影片切换">
        <button
          type="button"
          role="tab"
          :aria-selected="promoTab === 'concept'"
          class="promo-tab"
          :class="{ active: promoTab === 'concept' }"
          @click="promoTab = 'concept'"
        >
          <el-icon><VideoPlay /></el-icon>理念影片 · 55s
        </button>
        <button
          v-for="v in videoItems"
          :key="v.key || v.url"
          type="button"
          role="tab"
          :aria-selected="promoTab === videoKey(v)"
          class="promo-tab"
          :class="{ active: promoTab === videoKey(v) }"
          @click="promoTab = videoKey(v)"
        >
          <el-icon><Film /></el-icon>{{ v.caption || '产品宣传片' }}
        </button>
      </div>
      <TxingPromoVideo v-if="promoTab === 'concept'" class="detail-promo" />
      <video
        v-else
        :key="promoTab"
        :src="activeVideoUrl"
        class="detail-promo-video"
        controls
        autoplay
        playsinline
      ></video>
    </div>

    <!-- 媒体画廊：横向滚动卡片，视频悬停预览、点击进灯箱 -->
    <div v-if="project.media && project.media.length" class="detail-block">
      <div class="block-head">
        <h5>项目实景与界面</h5>
        <span class="block-count">{{ project.media.length }} 项媒体</span>
      </div>
      <div class="gallery-scroll">
        <div
          v-for="(media, mIndex) in project.media"
          :key="mIndex"
          class="media-item"
          role="button"
          tabindex="0"
          :title="media.caption || '点击放大查看'"
          @click="$emit('preview-media', media)"
          @keydown.enter.prevent="$emit('preview-media', media)"
          @keydown.space.prevent="$emit('preview-media', media)"
        >
          <div class="media-thumb">
            <img v-if="media.type === 'image'" :src="media.url" :alt="media.caption || project.name" loading="lazy" />
            <template v-else>
              <video
                :src="media.url"
                muted
                loop
                preload="metadata"
                playsinline
                @mouseenter="$event.target.play()"
                @mouseleave="pauseAndReset($event.target)"
              />
              <span class="media-play-badge"><el-icon><VideoPlay /></el-icon></span>
            </template>
          </div>
          <div v-if="media.caption" class="media-caption">{{ media.caption }}</div>
        </div>
      </div>
    </div>

    <!-- 技术栈 -->
    <div v-if="project.techStack && project.techStack.length" class="detail-block">
      <div class="block-head">
        <h5>技术栈</h5>
      </div>
      <div class="tech-items">
        <span v-for="tech in project.techStack" :key="tech.name" class="tech-item">
          <span v-if="tech.icon" class="tech-icon">{{ tech.icon }}</span>
          <span>{{ tech.name }}</span>
        </span>
      </div>
    </div>

    <!-- 系统架构：默认展开，Mermaid 图表渲染完成后支持全屏缩放查看 -->
    <div v-if="project.architecture" class="detail-block arch-section">
      <div
        class="block-head collapsible"
        role="button"
        tabindex="0"
        :aria-expanded="openArch"
        @click="openArch = !openArch"
        @keydown.enter.prevent="openArch = !openArch"
        @keydown.space.prevent="openArch = !openArch"
      >
        <h5>系统架构</h5>
        <span class="block-tools">
          <button
            v-if="chartReady"
            type="button"
            class="arch-zoom-btn"
            @click.stop="openArchViewer(project.name, detailRootRef)"
          >
            <el-icon><FullScreen /></el-icon>
            <span>放大查看</span>
          </button>
          <el-icon class="chevron" :class="{ open: openArch }"><ArrowDown /></el-icon>
        </span>
      </div>
      <div class="collapse-wrap" :class="{ open: openArch }">
        <div class="collapse-clip">
          <div class="arch-markdown markdown-body" v-html="renderMarkdown(project.architecture)"></div>
        </div>
      </div>
    </div>

    <!-- 工作亮点：点击带详情的条目展开 Markdown 详细设计 -->
    <div v-if="project.features && project.features.length" class="detail-block">
      <div class="block-head">
        <h5>工作亮点与核心职责</h5>
        <span class="block-count">{{ project.features.length }} 项</span>
      </div>
      <div class="features-list">
        <div
          v-for="feature in project.features"
          :key="feature.title"
          class="feature-item"
          :class="{ 'has-detail': !!feature.detail, 'detail-open': openFeature === feature.title }"
        >
          <div
            class="feature-head"
            :role="feature.detail ? 'button' : undefined"
            :tabindex="feature.detail ? 0 : undefined"
            :aria-expanded="feature.detail ? openFeature === feature.title : undefined"
            @click="feature.detail && toggleFeature(feature.title)"
            @keydown.enter.prevent="feature.detail && toggleFeature(feature.title)"
            @keydown.space.prevent="feature.detail && toggleFeature(feature.title)"
          >
            <span class="feature-icon">{{ feature.icon }}</span>
            <div class="feature-title-group">
              <h6>{{ feature.title }}</h6>
              <p v-if="feature.desc">{{ feature.desc }}</p>
            </div>
            <span v-if="feature.detail" class="feature-more">
              <span>{{ openFeature === feature.title ? '收起设计' : '详细设计' }}</span>
              <el-icon class="chevron" :class="{ open: openFeature === feature.title }"><ArrowDown /></el-icon>
            </span>
          </div>
          <div v-if="feature.detail" class="collapse-wrap feature-detail-wrap" :class="{ open: openFeature === feature.title }">
            <div class="collapse-clip">
              <div class="feature-markdown markdown-body" v-html="renderMarkdown(feature.detail)"></div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- 架构图全屏查看器（teleport 到 body；颜色显式指定，不依赖 .about-page 作用域变量） -->
    <teleport to="body">
      <transition name="viewer-fade">
        <div v-if="archViewer.visible" class="ab-arch-viewer" role="dialog" aria-modal="true" aria-label="系统架构大图查看" @wheel.prevent="onViewerWheel">
          <div class="ab-arch-viewer-toolbar">
            <span class="ab-arch-viewer-title">{{ archViewer.name }} · 系统架构</span>
            <div class="ab-arch-viewer-ops">
              <button type="button" title="缩小" aria-label="缩小" @click="zoomViewerStep(-1)"><el-icon><ZoomOut /></el-icon></button>
              <span class="ab-arch-viewer-scale">{{ Math.round(archViewer.scale * 100) }}%</span>
              <button type="button" title="放大" aria-label="放大" @click="zoomViewerStep(1)"><el-icon><ZoomIn /></el-icon></button>
              <button type="button" title="适应屏幕" aria-label="适应屏幕" @click="fitViewer"><el-icon><Aim /></el-icon></button>
              <button type="button" title="关闭 (Esc)" aria-label="关闭" @click="closeArchViewer"><el-icon><Close /></el-icon></button>
            </div>
          </div>
          <div ref="viewerCanvasRef" class="ab-arch-viewer-canvas">
            <div
              class="ab-arch-viewer-stage"
              :style="{ transform: `translate(${archViewer.x}px, ${archViewer.y}px) scale(${archViewer.scale})` }"
              @pointerdown="onViewerPointerDown"
              @pointermove="onViewerPointerMove"
              @pointerup="onViewerPointerUp"
              @pointercancel="onViewerPointerUp"
              @dblclick="fitViewer"
              v-html="archViewer.svg"
            ></div>
          </div>
          <div class="ab-arch-viewer-tip">滚轮缩放 · 拖拽平移 · 双击适应屏幕 · Esc 关闭</div>
        </div>
      </transition>
    </teleport>
  </div>
</template>

<script setup>
import { computed, nextTick, ref, watch } from 'vue'
import { marked } from 'marked'
import {
  ArrowDown,
  Close,
  FullScreen,
  ZoomIn,
  ZoomOut,
  Aim,
  VideoPlay,
  Film
} from '@element-plus/icons-vue'
import TxingPromoVideo from '@/components/TxingPromoVideo.vue'
import { useProjectDiagrams } from '../composables/useProjectDiagrams.js'

const props = defineProps({
  project: { type: Object, required: true },
  expanded: { type: Boolean, default: false }
})
defineEmits(['close', 'preview-media'])

const detailRootRef = ref(null)
const openArch = ref(true)
const openFeature = ref(null)
const promoTab = ref('concept')

const {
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
} = useProjectDiagrams()

const isPromo = computed(() => !!props.project?.showPromo)
const videoItems = computed(() => (props.project?.media || []).filter((m) => m.type === 'video'))
const videoKey = (v) => `video-${v.key || v.url}`
const activeVideo = computed(() => videoItems.value.find((v) => videoKey(v) === promoTab.value))
const activeVideoUrl = computed(() => activeVideo.value?.url || '')

const toggleFeature = (title) => {
  openFeature.value = openFeature.value === title ? null : title
}

const pauseAndReset = (video) => {
  video.pause()
  video.currentTime = 0
}

watch(
  () => props.expanded,
  async (val) => {
    if (val) {
      openArch.value = true
      openFeature.value = null
      promoTab.value = 'concept'
      await nextTick()
      await renderDiagrams(detailRootRef.value)
    } else {
      closeArchViewer()
    }
  },
  { immediate: true }
)

watch([openArch, openFeature], async () => {
  await nextTick()
  await renderDiagrams(detailRootRef.value)
})

// 仅后台管理员可编辑的内容渲染为 Markdown（与原版一致：breaks 兼容历史纯文本）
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
</script>

<style scoped lang="scss">
// Markdown 面板排版（架构与亮点详细设计共用；v-html 节点用 :deep 穿透）
@mixin markdown-panel {
  font-size: 14px;
  line-height: 1.8;
  color: var(--ab-ink);
  overflow-wrap: break-word;

  > :deep(*:first-child) { margin-top: 0; }
  > :deep(*:last-child) { margin-bottom: 0; }

  :deep(p) { margin: 0 0 10px; }

  :deep(h1), :deep(h2), :deep(h3), :deep(h4), :deep(h5), :deep(h6) {
    margin: 18px 0 8px;
    font-weight: 700;
    line-height: 1.4;
    color: var(--ab-ink);
  }
  :deep(h1) { font-size: 18px; }
  :deep(h2) { font-size: 17px; }
  :deep(h3) { font-size: 15.5px; }
  :deep(h4), :deep(h5), :deep(h6) { font-size: 14.5px; }

  :deep(ul), :deep(ol) {
    margin: 0 0 10px;
    padding-left: 20px;

    li { margin: 4px 0; }
    li::marker { color: var(--ab-accent); }
  }

  :deep(a) {
    color: var(--ab-accent);
    text-decoration: none;
    &:hover { text-decoration: underline; }
  }

  :deep(strong) {
    color: var(--ab-ink);
    font-weight: 700;
  }

  :deep(code) {
    padding: 2px 6px;
    border-radius: 6px;
    background: var(--ab-surface-2);
    color: var(--ab-accent);
    font-family: 'JetBrains Mono', 'SFMono-Regular', Consolas, Menlo, monospace;
    font-size: 12.5px;
  }

  :deep(pre) {
    margin: 0 0 12px;
    padding: 14px 16px;
    border-radius: 10px;
    background: #0d1117;
    overflow-x: auto;

    code {
      padding: 0;
      background: transparent;
      color: #e6edf3;
    }
  }

  // Mermaid 图表固定白底：保证浅色配色的架构图在暗色主题下同样清晰
  :deep(.mermaid-chart) {
    margin: 4px 0 12px;
    padding: 16px;
    background: #ffffff;
    border: 1px solid rgba(15, 23, 42, 0.1);
    border-radius: 12px;
    text-align: center;
    overflow-x: auto;

    svg {
      max-width: 100%;
      height: auto;
    }

    &.mermaid-chart--fallback {
      font-family: 'SFMono-Regular', Consolas, monospace;
      font-size: 12px;
      color: #475569;
      white-space: pre-wrap;
      text-align: left;
    }
  }

  :deep(blockquote) {
    margin: 0 0 12px;
    padding: 10px 16px;
    border-left: 3px solid var(--ab-accent);
    background: var(--ab-surface-2);
    border-radius: 0 8px 8px 0;
    color: var(--ab-muted);

    p { margin: 0; }
  }

  :deep(table) {
    display: block;
    width: 100%;
    margin: 0 0 12px;
    border-collapse: collapse;
    font-size: 13px;
    overflow-x: auto;
  }

  :deep(th), :deep(td) {
    border: 1px solid var(--ab-line);
    padding: 7px 12px;
    text-align: left;
  }

  :deep(th) {
    background: var(--ab-surface-2);
    font-weight: 600;
  }

  :deep(img) {
    display: block;
    max-width: 100%;
    margin: 8px 0;
    border-radius: 8px;
  }

  :deep(hr) {
    margin: 16px 0;
    border: none;
    border-top: 1px solid var(--ab-line);
  }
}

.project-detail {
  padding: 32px 36px 36px;
  background: var(--ab-surface-2);
}

.detail-topbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 28px;

  .detail-heading {
    display: flex;
    align-items: baseline;
    gap: 14px;
    flex-wrap: wrap;

    .detail-mono {
      font-family: 'JetBrains Mono', 'SFMono-Regular', Consolas, monospace;
      font-size: 11.5px;
      font-weight: 600;
      letter-spacing: 0.16em;
      color: var(--ab-accent);
    }

    h4 {
      margin: 0;
      font-size: 19px;
      font-weight: 750;
      color: var(--ab-ink);
    }
  }

  .detail-close {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 7px 14px;
    border-radius: 9px;
    border: 1px solid var(--ab-line);
    background: var(--ab-surface);
    color: var(--ab-muted);
    font-family: inherit;
    font-size: 13px;
    cursor: pointer;
    transition: color 0.2s, border-color 0.2s;

    &:hover {
      color: var(--ab-accent);
      border-color: var(--ab-accent);
    }
  }
}

.detail-block {
  margin-bottom: 30px;

  &:last-child {
    margin-bottom: 0;
  }
}

.block-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 14px;

  h5 {
    margin: 0;
    font-size: 15.5px;
    font-weight: 700;
    color: var(--ab-ink);
  }

  .block-count {
    font-size: 12px;
    color: var(--ab-muted);
    font-family: 'JetBrains Mono', Consolas, monospace;
  }

  &.collapsible {
    cursor: pointer;
    user-select: none;
  }

  .block-tools {
    display: flex;
    align-items: center;
    gap: 12px;
  }

  .arch-zoom-btn {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 5px 12px;
    border-radius: 8px;
    border: 1px solid var(--ab-line);
    background: var(--ab-surface);
    color: var(--ab-accent);
    font-family: inherit;
    font-size: 12.5px;
    cursor: pointer;

    &:hover {
      border-color: var(--ab-accent);
    }
  }
}

.chevron {
  color: var(--ab-muted);
  transition: transform 0.3s ease;

  &.open {
    transform: rotate(180deg);
    color: var(--ab-accent);
  }
}

// 0fr → 1fr 网格过渡：不依赖 max-height，任意长内容都能平滑收展
.collapse-wrap {
  display: grid;
  grid-template-rows: 0fr;
  transition: grid-template-rows 0.36s cubic-bezier(0.4, 0, 0.2, 1);

  &.open {
    grid-template-rows: 1fr;
  }

  > .collapse-clip {
    overflow: hidden;
    min-height: 0;
    // flex 列布局让子项 margin-box 稳定计入轨道高度，避免 0fr 收展裁切底部外边距
    display: flex;
    flex-direction: column;
  }
}

.arch-markdown {
  padding: 20px 22px;
  background: var(--ab-surface);
  border: 1px solid var(--ab-line);
  border-radius: 14px;
  @include markdown-panel;
}

// 影片切换
.promo-tabs {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-bottom: 14px;
}

.promo-tab {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 8px 16px;
  border: 1px solid var(--ab-line);
  border-radius: 999px;
  background: var(--ab-surface);
  color: var(--ab-muted);
  font-family: inherit;
  font-size: 13px;
  cursor: pointer;
  transition: all 0.2s ease;

  &:hover {
    color: var(--ab-accent);
    border-color: var(--ab-accent);
  }

  &.active {
    background: var(--ab-accent);
    border-color: var(--ab-accent);
    color: #fff;
  }
}

.detail-promo-video {
  display: block;
  width: 100%;
  max-width: 960px;
  aspect-ratio: 16 / 9;
  border-radius: 14px;
  background: #000;
  box-shadow: 0 12px 32px rgba(2, 6, 23, 0.2);
}

// 媒体画廊
.gallery-scroll {
  display: flex;
  gap: 16px;
  overflow-x: auto;
  padding-bottom: 10px;
  scroll-snap-type: x proximity;
  scrollbar-width: thin;
  scrollbar-color: var(--ab-line) transparent;

  &::-webkit-scrollbar { height: 6px; }
  &::-webkit-scrollbar-thumb {
    background: var(--ab-line);
    border-radius: 3px;
  }
}

.media-item {
  flex-shrink: 0;
  width: 300px;
  border-radius: 12px;
  overflow: hidden;
  background: var(--ab-surface);
  border: 1px solid var(--ab-line);
  scroll-snap-align: start;
  cursor: zoom-in;
  transition: transform 0.25s ease, box-shadow 0.25s ease, border-color 0.25s ease;

  &:hover {
    transform: translateY(-2px);
    border-color: var(--ab-accent);
    box-shadow: 0 12px 28px rgba(15, 23, 42, 0.1);
  }

  &:focus-visible {
    outline: 2px solid var(--ab-accent);
    outline-offset: 2px;
  }
}

.media-thumb {
  position: relative;
  height: 170px;
  background: #0b1120;

  img, video {
    width: 100%;
    height: 100%;
    object-fit: cover;
    display: block;
  }
}

.media-play-badge {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  width: 44px;
  height: 44px;
  border-radius: 50%;
  background: rgba(8, 12, 24, 0.55);
  backdrop-filter: blur(4px);
  border: 1.5px solid rgba(255, 255, 255, 0.85);
  color: #fff;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 22px;
  pointer-events: none;
}

.media-caption {
  padding: 10px 14px;
  font-size: 12.5px;
  color: var(--ab-muted);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

// 技术栈
.tech-items {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}

.tech-item {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  padding: 7px 13px;
  border-radius: 8px;
  background: var(--ab-surface);
  border: 1px solid var(--ab-line);
  font-size: 13px;
  font-weight: 500;
  color: var(--ab-ink);

  .tech-icon {
    font-size: 15px;
  }
}

// 工作亮点手风琴
.features-list {
  display: grid;
  gap: 12px;
}

.feature-item {
  background: var(--ab-surface);
  border: 1px solid var(--ab-line);
  border-radius: 14px;
  overflow: hidden;
  transition: border-color 0.25s ease, box-shadow 0.25s ease;

  &:hover {
    border-color: color-mix(in srgb, var(--ab-accent) 35%, transparent);
  }

  &.detail-open {
    border-color: color-mix(in srgb, var(--ab-accent) 45%, transparent);
    box-shadow: 0 10px 28px rgba(15, 23, 42, 0.06);
  }
}

.feature-head {
  display: flex;
  align-items: flex-start;
  gap: 14px;
  padding: 18px 20px;

  .has-detail & {
    cursor: pointer;
  }

  .feature-icon {
    font-size: 22px;
    line-height: 1.3;
    flex-shrink: 0;
  }

  .feature-title-group {
    flex: 1;
    min-width: 0;
  }

  h6 {
    margin: 0 0 5px;
    font-size: 15px;
    font-weight: 700;
    color: var(--ab-ink);
  }

  p {
    margin: 0;
    font-size: 13.5px;
    line-height: 1.65;
    color: var(--ab-muted);
  }

  .feature-more {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    flex-shrink: 0;
    font-size: 12.5px;
    font-weight: 500;
    color: var(--ab-accent);
  }
}

.feature-markdown {
  margin: 0 20px 20px;
  padding: 16px 20px;
  background: var(--ab-surface-2);
  border-radius: 10px;
  border: 1px solid var(--ab-line);
  @include markdown-panel;
}

@media (max-width: 768px) {
  .project-detail {
    padding: 22px 18px 26px;
  }

  .feature-head {
    flex-wrap: wrap;
    padding: 16px;

    .feature-title-group {
      flex: 1 1 calc(100% - 36px);
    }

    .feature-more {
      margin-left: 36px;
    }
  }

  .feature-markdown {
    margin: 0 14px 14px;
    padding: 14px;
  }

  .media-item {
    width: 248px;
  }

  .media-thumb {
    height: 145px;
  }
}

// ===== 全屏架构图查看器（teleport 到 body，显式配色） =====
.ab-arch-viewer {
  position: fixed;
  inset: 0;
  z-index: 3100;
  display: flex;
  flex-direction: column;
  background: rgba(8, 13, 28, 0.94);
  backdrop-filter: blur(6px);

  .ab-arch-viewer-toolbar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    flex-wrap: wrap;
    gap: 12px;
    padding: 14px 22px;
    color: #e2e8f0;

    .ab-arch-viewer-title {
      font-size: 14px;
      font-weight: 600;
    }

    .ab-arch-viewer-ops {
      display: flex;
      align-items: center;
      gap: 8px;

      button {
        width: 34px;
        height: 34px;
        display: grid;
        place-items: center;
        border: 1px solid rgba(226, 232, 240, 0.25);
        border-radius: 8px;
        background: rgba(255, 255, 255, 0.08);
        color: #e2e8f0;
        cursor: pointer;
        transition: background 0.2s;

        &:hover {
          background: rgba(255, 255, 255, 0.2);
        }
      }

      .ab-arch-viewer-scale {
        min-width: 48px;
        text-align: center;
        font-size: 13px;
        font-family: 'JetBrains Mono', Consolas, monospace;
      }
    }
  }

  .ab-arch-viewer-canvas {
    flex: 1;
    position: relative;
    overflow: hidden;

    .ab-arch-viewer-stage {
      position: absolute;
      top: 0;
      left: 0;
      width: max-content;
      padding: 20px;
      background: #ffffff;
      border-radius: 12px;
      box-shadow: 0 12px 48px rgba(0, 0, 0, 0.45);
      cursor: grab;
      user-select: none;
      transform-origin: 0 0;
      touch-action: none;

      &:active {
        cursor: grabbing;
      }

      :deep(svg) {
        display: block;
      }
    }
  }

  .ab-arch-viewer-tip {
    padding: 10px 16px 16px;
    text-align: center;
    font-size: 12px;
    color: rgba(226, 232, 240, 0.6);
  }
}

.viewer-fade-enter-active,
.viewer-fade-leave-active {
  transition: opacity 0.22s ease;
}

.viewer-fade-enter-from,
.viewer-fade-leave-to {
  opacity: 0;
}
</style>
