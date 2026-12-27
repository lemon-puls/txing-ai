<template>
  <section id="projects" class="about-section projects-section">
    <SectionHeader
      index="03"
      eyebrow="Selected Works"
      title="精选作品"
      subtitle="从系统架构到产品落地，点击展开查看完整方案、架构图与实机演示"
    >
      <template #extra>
        <div class="projects-toolbar">
          <div class="filter-track" role="tablist" aria-label="项目类别切换">
            <button
              v-for="opt in filterOptions"
              :key="opt.value"
              type="button"
              role="tab"
              :aria-selected="projectFilter === opt.value"
              class="filter-btn"
              :class="{ active: projectFilter === opt.value }"
              @click="switchFilter(opt.value)"
            >
              <span>{{ opt.label }}</span>
              <span class="filter-count">{{ countByCategory(opt.value) }}</span>
            </button>
          </div>
          <button type="button" class="overview-trigger" title="一屏速览全部项目" @click="overviewVisible = true">
            <el-icon><Grid /></el-icon>
            <span>项目总览</span>
          </button>
        </div>
      </template>
    </SectionHeader>

    <div v-if="filteredProjects.length" class="projects-list">
      <article
        v-for="(project, idx) in filteredProjects"
        :id="`project-card-${project.id}`"
        :key="project.id"
        v-reveal="Math.min(idx, 3) * 60"
        class="project-card"
        :class="{ expanded: expandedProject === project.id }"
      >
        <!-- 视觉区：封面轮播（图片/视频混合）+ 模糊垫底完整展示 -->
        <div class="project-visual" :class="project.gradient" @click="toggleProject(project.id)">
          <el-carousel
            v-if="project.coverMedia && project.coverMedia.length"
            class="cover-carousel"
            :interval="5500"
            arrow="hover"
            indicator-position="none"
            @click.stop
          >
            <el-carousel-item v-for="(m, mIdx) in project.coverMedia" :key="mIdx">
              <div class="cover-media-wrap">
                <template v-if="m.type === 'image'">
                  <img :src="m.url" class="cover-media" :alt="project.name" loading="lazy" @click.stop="openCoverPreview(project, m)" />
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
            <i class="promo-grid"></i>
            <i class="promo-glow"></i>
            <div class="promo-mark">TXING&nbsp;AI</div>
            <div class="promo-sub">智 能 对 话 平 台</div>
            <div class="promo-play">
              <el-icon><VideoPlay /></el-icon>
              <span>展开观看介绍影片 · 55s</span>
            </div>
          </div>
          <div v-else class="project-icon-fallback">
            <component :is="project.icon" />
          </div>

          <div class="visual-top">
            <span v-if="project.badge" class="project-badge">{{ project.badge }}</span>
            <span v-if="project.badge !== categoryLabel(project)" class="project-category">{{ categoryLabel(project) }}</span>
          </div>
        </div>

        <!-- 信息区 -->
        <div class="project-info">
          <div v-if="project.tags && project.tags.length" class="project-tags">
            <span v-for="tag in project.tags" :key="tag" class="project-tag">{{ tag }}</span>
          </div>

          <h3 class="project-name" @click="toggleProject(project.id)">{{ project.name }}</h3>
          <p class="project-desc">{{ project.desc }}</p>

          <ul v-if="project.highlights && project.highlights.length" class="project-highlights">
            <li v-for="hl in project.highlights.slice(0, 3)" :key="hl">
              <el-icon><CircleCheck /></el-icon>
              <span>{{ hl }}</span>
            </li>
          </ul>
          <p v-if="project.highlights && project.highlights.length > 3" class="more-highlights">
            另有 {{ project.highlights.length - 3 }} 项亮点，展开查看完整说明
          </p>

          <div class="project-footer">
            <button
              type="button"
              class="expand-btn"
              :aria-expanded="expandedProject === project.id"
              :aria-controls="`project-detail-wrap-${project.id}`"
              @click="toggleProject(project.id)"
            >
              <span>{{ expandedProject === project.id ? '收起详情' : '展开方案详情' }}</span>
              <el-icon class="expand-chevron" :class="{ rotated: expandedProject === project.id }">
                <ArrowDown />
              </el-icon>
            </button>
            <a
              v-if="project.link"
              :href="project.link"
              target="_blank"
              rel="noopener noreferrer"
              class="project-link"
              @click.stop
            >
              <span>访问项目</span>
              <el-icon><TopRight /></el-icon>
            </a>
          </div>
        </div>

        <!-- 展开详情：0fr → 1fr 网格过渡，关闭时 visibility 隐藏防 Tab 误入 -->
        <div
          :id="`project-detail-wrap-${project.id}`"
          class="detail-collapse"
          :class="{ open: expandedProject === project.id }"
        >
          <div class="detail-clip">
            <ProjectDetail
              :project="project"
              :expanded="expandedProject === project.id"
              @close="expandedProject = null"
              @preview-media="openMediaPreview"
            />
          </div>
        </div>
      </article>
    </div>

    <div v-else class="projects-empty">
      <p>{{ loading ? '正在加载项目数据…' : '该分类下暂无项目' }}</p>
    </div>

    <!-- 项目总览弹窗：沿用独立设计的全屏速览组件 -->
    <ProjectOverview v-model:visible="overviewVisible" :projects="projects" @select="openProjectFromOverview" />

    <!-- 媒体灯箱 -->
    <el-dialog
      v-model="mediaPreviewVisible"
      :title="currentMedia?.caption"
      width="min(960px, 92vw)"
      align-center
      class="about-media-dialog"
    >
      <div class="lightbox-body">
        <img v-if="currentMedia?.type === 'image'" :src="currentMedia.url" :alt="currentMedia.caption" />
        <video v-else-if="currentMedia?.type === 'video'" :src="currentMedia.url" controls autoplay playsinline />
      </div>
    </el-dialog>
  </section>
</template>

<script setup>
import { computed, nextTick, ref } from 'vue'
import { ArrowDown, CircleCheck, Grid, TopRight, VideoPlay } from '@element-plus/icons-vue'
import ProjectOverview from '@/components/about/ProjectOverview.vue'
import SectionHeader from './SectionHeader.vue'
import ProjectDetail from './ProjectDetail.vue'
import { vReveal } from '../reveal.js'

const props = defineProps({
  projects: { type: Array, default: () => [] },
  loading: { type: Boolean, default: false }
})

const filterOptions = [
  { value: 'all', label: '全部' },
  { value: 'company', label: '公司项目' },
  { value: 'personal', label: '个人项目' }
]
const projectFilter = ref('all')
const filteredProjects = computed(() =>
  projectFilter.value === 'all'
    ? props.projects
    : props.projects.filter((p) => p.category === projectFilter.value)
)
const countByCategory = (value) =>
  value === 'all' ? props.projects.length : props.projects.filter((p) => p.category === value).length

const expandedProject = ref(null)
// 介绍影片专属海报（与详情内嵌理念影片同一判定规则）
const isPromoProject = (p) => !!p?.showPromo
const categoryLabel = (p) => (p.category === 'company' ? '企业项目' : '个人作品')

const switchFilter = (value) => {
  projectFilter.value = value
  // 切换类别时收起当前展开项，避免隐藏的展开态残留
  expandedProject.value = null
}

const toggleProject = (id) => {
  expandedProject.value = expandedProject.value === id ? null : id
}

// 从总览弹窗跳入指定项目：恢复筛选、展开详情并滚动到卡片顶部（scroll-margin 避开吸顶导航）
const openProjectFromOverview = async (id) => {
  const target = props.projects.find((p) => p.id === id)
  if (!target) return
  if (projectFilter.value !== 'all' && target.category !== projectFilter.value) {
    projectFilter.value = 'all'
  }
  expandedProject.value = id
  await nextTick()
  document.getElementById(`project-card-${id}`)?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

const overviewVisible = ref(false)
const mediaPreviewVisible = ref(false)
const currentMedia = ref(null)

const openMediaPreview = (media) => {
  currentMedia.value = media
  mediaPreviewVisible.value = true
}
const openCoverPreview = (project, media) => {
  openMediaPreview({ ...media, caption: media.caption || `${project.name} · 封面` })
}
</script>

<style scoped lang="scss">
// 封面渐变 1-4 必须与后台 constants.js PROJECT_GRADIENTS 保持一致
// Cover gradients 1-4 must stay in sync with admin constants.js PROJECT_GRADIENTS
.project-gradient-1 { background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); }
.project-gradient-2 { background: linear-gradient(135deg, #f093fb 0%, #f5576c 100%); }
.project-gradient-3 { background: linear-gradient(135deg, #4facfe 0%, #00f2fe 100%); }
.project-gradient-4 { background: linear-gradient(135deg, #43e97b 0%, #38f9d7 100%); }

.projects-toolbar {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 12px;
}

.filter-track {
  display: inline-flex;
  align-items: center;
  padding: 4px;
  border-radius: 12px;
  background: var(--ab-surface-2);
  border: 1px solid var(--ab-line);
  gap: 2px;
}

.filter-btn {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  padding: 8px 15px;
  border: none;
  border-radius: 9px;
  background: transparent;
  color: var(--ab-muted);
  font-family: inherit;
  font-size: 13.5px;
  font-weight: 500;
  cursor: pointer;
  white-space: nowrap;
  transition: background 0.25s ease, color 0.25s ease, box-shadow 0.25s ease;

  &:hover {
    color: var(--ab-ink);
  }

  &.active {
    background: var(--ab-surface);
    color: var(--ab-ink);
    font-weight: 600;
    box-shadow: 0 2px 8px rgba(15, 23, 42, 0.08);
  }

  .filter-count {
    font-family: 'JetBrains Mono', Consolas, monospace;
    font-size: 11.5px;
    padding: 1px 6px;
    border-radius: 5px;
    background: color-mix(in srgb, var(--ab-accent) 10%, transparent);
    color: var(--ab-accent);
  }
}

.overview-trigger {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  height: 44px;
  padding: 0 16px;
  border-radius: 12px;
  border: 1px solid var(--ab-line);
  background: var(--ab-surface);
  color: var(--ab-ink);
  font-family: inherit;
  font-size: 13.5px;
  font-weight: 600;
  cursor: pointer;
  transition: border-color 0.25s ease, color 0.25s ease, transform 0.25s ease;

  .el-icon {
    color: var(--ab-accent);
  }

  &:hover {
    border-color: var(--ab-accent);
    color: var(--ab-accent);
    transform: translateY(-1px);
  }
}

.projects-list {
  display: grid;
  gap: 28px;
}

.project-card {
  scroll-margin-top: 84px;
  display: grid;
  grid-template-columns: minmax(0, 46%) minmax(0, 1fr);
  background: var(--ab-surface);
  border: 1px solid var(--ab-line);
  border-radius: 20px;
  overflow: hidden;
  transition: border-color 0.35s ease, box-shadow 0.35s ease;

  &:hover {
    border-color: color-mix(in srgb, var(--ab-accent) 30%, var(--ab-line));
    box-shadow: 0 18px 48px rgba(15, 23, 42, 0.07);
  }

  html.dark & {
    &:hover {
      box-shadow: 0 22px 56px rgba(0, 0, 0, 0.4);
    }
  }

  &.expanded {
    border-color: color-mix(in srgb, var(--ab-accent) 45%, var(--ab-line));
    box-shadow: 0 20px 56px color-mix(in srgb, var(--ab-accent) 12%, transparent);
  }
}

.project-visual {
  position: relative;
  min-height: 340px;
  overflow: hidden;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
}

.cover-carousel {
  position: absolute;
  inset: 0;

  :deep(.el-carousel__container) {
    height: 100%;
  }

  :deep(.el-carousel__arrow) {
    background: rgba(8, 12, 24, 0.5);
    backdrop-filter: blur(6px);
  }

  :deep(.el-carousel__arrow--left) { left: 14px; }
  :deep(.el-carousel__arrow--right) { right: 14px; }
}

.cover-media-wrap {
  position: relative;
  width: 100%;
  height: 100%;
  overflow: hidden;
  background:
    radial-gradient(100% 90% at 50% 0%, #1b2b4d 0%, #0b1222 70%);
}

.cover-media {
  position: absolute;
  inset: 0;
  box-sizing: border-box;
  width: 100%;
  height: 100%;
  padding: 26px 22px 22px;
  object-fit: contain;
  display: block;
  cursor: zoom-in;
  transition: transform 0.5s ease;
}

.project-card:hover .cover-media {
  transform: scale(1.015);
}

.project-icon-fallback {
  width: 96px;
  height: 96px;
  border-radius: 26px;
  background: rgba(255, 255, 255, 0.18);
  border: 1px solid rgba(255, 255, 255, 0.28);
  backdrop-filter: blur(10px);
  display: grid;
  place-items: center;
  color: #fff;
  box-shadow: 0 16px 40px rgba(0, 0, 0, 0.16);
  transition: transform 0.35s ease;

  svg {
    width: 46px;
    height: 46px;
  }

  .project-visual:hover & {
    transform: scale(1.08) rotate(4deg);
  }
}

// 介绍影片海报封面
.promo-cover {
  position: absolute;
  inset: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 12px;
  background: radial-gradient(120% 90% at 50% 15%, #12234c 0%, #070d1d 60%, #040813 100%);
}

.promo-grid {
  position: absolute;
  inset: 0;
  background-image:
    linear-gradient(rgba(96, 165, 250, 0.09) 1px, transparent 1px),
    linear-gradient(90deg, rgba(96, 165, 250, 0.09) 1px, transparent 1px);
  background-size: 32px 32px;
  -webkit-mask-image: radial-gradient(circle at 50% 50%, #000, transparent 80%);
  mask-image: radial-gradient(circle at 50% 50%, #000, transparent 80%);
}

.promo-glow {
  position: absolute;
  width: 68%;
  aspect-ratio: 1;
  border-radius: 50%;
  background: radial-gradient(circle, rgba(59, 130, 246, 0.32) 0%, rgba(168, 85, 247, 0.14) 45%, transparent 70%);
  filter: blur(26px);
  animation: promoGlow 6s ease-in-out infinite alternate;
}

.promo-mark {
  position: relative;
  font-size: clamp(32px, 3.2vw, 46px);
  font-weight: 800;
  letter-spacing: 0.12em;
  background: linear-gradient(110deg, #e6efff 20%, #9dc4ff 50%, #60a5fa 75%);
  -webkit-background-clip: text;
  background-clip: text;
  -webkit-text-fill-color: transparent;
}

.promo-sub {
  position: relative;
  font-size: 13px;
  letter-spacing: 0.5em;
  text-indent: 0.5em;
  color: rgba(206, 224, 255, 0.72);
}

.promo-play {
  position: relative;
  display: inline-flex;
  align-items: center;
  gap: 8px;
  margin-top: 8px;
  padding: 9px 20px;
  border-radius: 999px;
  font-size: 12.5px;
  letter-spacing: 0.05em;
  color: #eaf2ff;
  border: 1px solid rgba(130, 168, 255, 0.42);
  background: rgba(24, 40, 80, 0.55);
  backdrop-filter: blur(6px);
  transition: box-shadow 0.3s ease, border-color 0.3s ease;
}

.project-visual:hover .promo-play {
  border-color: rgba(125, 211, 252, 0.85);
  box-shadow: 0 0 26px rgba(96, 200, 255, 0.32);
}

.visual-top {
  position: absolute;
  top: 16px;
  left: 16px;
  right: 16px;
  z-index: 3;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  pointer-events: none;

  .project-badge {
    padding: 5px 11px;
    border-radius: 7px;
    font-size: 11.5px;
    font-weight: 600;
    letter-spacing: 0.03em;
    color: #f8fafc;
    background: rgba(9, 14, 28, 0.68);
    border: 1px solid rgba(255, 255, 255, 0.18);
    backdrop-filter: blur(10px);
  }

  .project-category {
    padding: 5px 10px;
    border-radius: 7px;
    font-size: 11px;
    font-weight: 500;
    color: #e2e8f0;
    background: rgba(9, 14, 28, 0.52);
    backdrop-filter: blur(10px);
  }
}

// 信息区
.project-info {
  display: flex;
  flex-direction: column;
  padding: 32px 34px;
  min-width: 0;
}

.project-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;

  .project-tag {
    padding: 4px 10px;
    border-radius: 6px;
    font-family: 'JetBrains Mono', 'SFMono-Regular', Consolas, monospace;
    font-size: 12px;
    font-weight: 500;
    color: var(--ab-accent);
    background: color-mix(in srgb, var(--ab-accent) 9%, transparent);
  }
}

.project-name {
  margin: 14px 0 10px;
  font-size: clamp(20px, 2vw, 25px);
  font-weight: 800;
  line-height: 1.3;
  letter-spacing: -0.02em;
  color: var(--ab-ink);
  cursor: pointer;
  transition: color 0.2s ease;

  &:hover {
    color: var(--ab-accent);
  }
}

.project-desc {
  margin: 0;
  font-size: 14.5px;
  line-height: 1.75;
  color: var(--ab-muted);
}

.project-highlights {
  list-style: none;
  margin: 20px 0 0;
  padding: 0;
  display: grid;
  gap: 10px;

  li {
    display: flex;
    align-items: flex-start;
    gap: 9px;
    font-size: 13.5px;
    line-height: 1.55;
    color: var(--ab-ink);
  }

  .el-icon {
    color: #10b981;
    font-size: 17px;
    margin-top: 2px;
    flex-shrink: 0;
  }
}

.more-highlights {
  margin: 8px 0 0 26px;
  font-size: 12px;
  color: var(--ab-muted);
}

.project-footer {
  margin-top: auto;
  padding-top: 26px;
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 14px;
}

.expand-btn {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  height: 42px;
  padding: 0 18px;
  border-radius: 10px;
  border: 1px solid transparent;
  background: #2563eb;
  color: #fff;
  font-family: inherit;
  font-size: 13.5px;
  font-weight: 600;
  cursor: pointer;
  transition: background 0.25s ease, box-shadow 0.25s ease;

  &:hover {
    background: #1d4ed8;
    box-shadow: 0 8px 24px rgba(37, 99, 235, 0.3);
  }

  .project-card.expanded & {
    background: color-mix(in srgb, var(--ab-accent) 12%, var(--ab-surface));
    color: var(--ab-accent);
    border-color: color-mix(in srgb, var(--ab-accent) 30%, transparent);
  }

  .expand-chevron {
    transition: transform 0.3s ease;

    &.rotated {
      transform: rotate(180deg);
    }
  }
}

.project-link {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 13.5px;
  font-weight: 600;
  color: var(--ab-ink);
  text-decoration: none;
  padding: 8px 6px;
  transition: color 0.2s ease;

  &:hover {
    color: var(--ab-accent);
  }
}

// 详情收展外壳
.detail-collapse {
  grid-column: 1 / -1;
  display: grid;
  grid-template-rows: 0fr;
  transition: grid-template-rows 0.45s cubic-bezier(0.22, 1, 0.36, 1);
  border-top: 1px solid transparent;

  &.open {
    grid-template-rows: 1fr;
    border-top-color: var(--ab-line);
  }

  .detail-clip {
    overflow: hidden;
    min-height: 0;
    visibility: hidden;
    transition: visibility 0s linear 0.45s;
  }

  &.open .detail-clip {
    visibility: visible;
    transition-delay: 0s;
  }
}

.projects-empty {
  padding: 64px 24px;
  text-align: center;
  color: var(--ab-muted);
  border: 1px dashed var(--ab-line);
  border-radius: 20px;
  background: var(--ab-surface);
}

.lightbox-body {
  img, video {
    display: block;
    width: 100%;
    max-height: 74vh;
    object-fit: contain;
    border-radius: 10px;
    background: #0b1120;
  }
}

@keyframes promoGlow {
  from { transform: scale(0.92); opacity: 0.8; }
  to { transform: scale(1.08); opacity: 1; }
}

@media (max-width: 900px) {
  .project-card {
    grid-template-columns: minmax(0, 1fr);
  }

  .project-visual {
    min-height: 0;
    height: 260px;
  }

  .project-info {
    padding: 24px 22px;
  }
}

@media (max-width: 640px) {
  .projects-toolbar {
    width: 100%;
  }

  .filter-track {
    flex: 1;
    justify-content: space-between;
  }

  .filter-btn {
    padding: 8px 10px;
    flex: 1;
    justify-content: center;
  }

  .project-visual {
    height: 220px;
  }
}
</style>
