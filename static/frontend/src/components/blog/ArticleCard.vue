<template>
  <router-link
    :to="`/blog/${article.slug}`"
    class="article-card"
    :class="[`is-${variant}`, { 'has-cover': Boolean(article.coverUrl) }]"
  >
    <!-- 封面为装饰：alt 置空；签名 URL 失效时切换同比例占位，避免破图与 alt 文本 -->
    <div v-if="article.coverUrl" class="ac-cover" :class="{ 'is-failed': coverFailed }">
      <img
        v-if="!coverFailed"
        :src="article.coverUrl"
        alt=""
        loading="lazy"
        @error="coverFailed = true"
      />
      <span v-else class="ac-cover-fallback" aria-hidden="true">
        <el-icon class="ac-cover-icon" :size="28"><Picture /></el-icon>
      </span>
    </div>

    <div class="ac-body">
      <div class="ac-eyebrow" aria-hidden="true">
        <span class="ac-label" :title="labelText">{{ labelText }}</span>
        <span v-if="article.featured && !label" class="ac-featured">推荐</span>
      </div>

      <h2 class="ac-title">{{ article.title }}</h2>
      <p v-if="showSummary && article.summary" class="ac-summary" :title="article.summary">{{ article.summary }}</p>

      <div class="ac-foot">
        <div class="ac-meta">
          <span>{{ formatDate(article.publishedAt) }}</span>
          <span class="ac-dot">·</span>
          <span>{{ article.readingMinutes || 0 }} 分钟</span>
          <template v-if="showViews">
            <span class="ac-dot">·</span>
            <span>{{ formatViews(article.views) }} 阅读</span>
          </template>
        </div>
        <div v-if="article.tags && article.tags.length" class="ac-tags">
          <span v-for="tag in article.tags.slice(0, 3)" :key="tag.id || tag.slug" class="ac-tag">
            #{{ tag.name }}
          </span>
        </div>
      </div>
    </div>
  </router-link>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import { Picture } from '@element-plus/icons-vue'
import { formatDate, formatViews } from '@/utils/blogFormat'

const props = defineProps({
  article: { type: Object, required: true },
  /** hero = 精选大卡（7 列）/ card = 标准卡（5 列或三等分）/ row = 横向紧凑卡 */
  variant: { type: String, default: 'card' },
  /** 序号（从 0 开始），无系列且无 label 时显示为等宽序号 */
  index: { type: Number, default: -1 },
  /** 覆盖 eyebrow 文案，如「精选」「推荐」 */
  label: { type: String, default: '' },
  showSummary: { type: Boolean, default: true },
  showViews: { type: Boolean, default: false }
})

const labelText = computed(() => {
  if (props.label) return props.label
  if (props.article.series?.title) return props.article.series.title
  if (props.index >= 0) return String(props.index + 1).padStart(2, '0')
  return '文章'
})

// 封面失败态：article 变化（含复用同一组件实例）时重置，重新尝试加载
const coverFailed = ref(false)
watch(
  () => [props.article?.id, props.article?.coverUrl],
  () => { coverFailed.value = false }
)
</script>

<style scoped>
.article-card {
  display: flex;
  flex-direction: column;
  min-width: 0;
  height: 100%;
  padding: 0;
  border: 1px solid var(--bp-line);
  border-radius: var(--bp-radius-card);
  background: var(--bp-surface);
  color: inherit;
  text-decoration: none;
  overflow: hidden;
  transition: transform var(--bp-ease), border-color var(--bp-ease), box-shadow var(--bp-ease);
}

.article-card:hover {
  transform: translateY(-2px);
  border-color: var(--bp-line-strong);
  box-shadow: var(--bp-shadow-hover);
}

.article-card:focus-visible {
  outline: 2px solid var(--bp-accent);
  outline-offset: 3px;
}

.ac-cover {
  position: relative;
  overflow: hidden;
  background: var(--bp-surface-soft);
}

.ac-cover img {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform var(--bp-ease);
}

/* 封面失败占位：柔和主色渐变 + 低透明图标；容器比例由各变体规则保持不变 */
.ac-cover-fallback {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  background:
    radial-gradient(
      120% 100% at 14% 0%,
      color-mix(in srgb, var(--el-color-primary) 18%, transparent),
      transparent 62%
    ),
    linear-gradient(
      135deg,
      color-mix(in srgb, var(--el-color-primary) 7%, var(--bp-surface-soft)),
      var(--bp-surface-soft)
    );
}

.ac-cover-icon {
  color: color-mix(in srgb, var(--el-color-primary) 52%, transparent);
}

html.dark .ac-cover-fallback {
  background:
    radial-gradient(
      120% 100% at 14% 0%,
      color-mix(in srgb, var(--el-color-primary) 24%, transparent),
      transparent 62%
    ),
    linear-gradient(
      135deg,
      color-mix(in srgb, var(--el-color-primary) 10%, var(--bp-surface-soft)),
      var(--bp-surface-soft)
    );
}

html.dark .ac-cover-icon {
  color: color-mix(in srgb, var(--el-color-primary) 62%, transparent);
}

.article-card:hover .ac-cover img {
  transform: scale(1.02);
}

.ac-body {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-width: 0;
  padding: var(--bp-space-6);
}

.ac-eyebrow {
  display: flex;
  align-items: center;
  gap: var(--bp-space-2);
  font-family: var(--bp-mono);
  font-size: 11.5px;
  font-weight: 500;
  letter-spacing: 0.12em;
  text-transform: uppercase;
  color: var(--bp-text-muted);
}

.ac-label {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.ac-featured {
  flex-shrink: 0;
  padding: 2px 8px;
  border-radius: var(--bp-radius-pill);
  background: var(--bp-accent-soft);
  color: var(--bp-accent-text);
  font-size: 10.5px;
  letter-spacing: 0.08em;
}

.ac-title {
  margin: var(--bp-space-3) 0 0;
  font-size: 21px;
  line-height: 1.35;
  font-weight: 650;
  letter-spacing: -0.02em;
  color: var(--bp-text);
  overflow-wrap: anywhere;
  transition: color var(--bp-ease);
}

.article-card:hover .ac-title {
  color: var(--bp-accent-text);
}

.ac-summary {
  margin: var(--bp-space-2) 0 0;
  font-size: 14px;
  line-height: 1.7;
  color: var(--bp-text-muted);
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.ac-foot {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--bp-space-2) var(--bp-space-4);
  margin-top: auto;
  padding-top: var(--bp-space-4);
}

.ac-meta {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
  font-family: var(--bp-mono);
  font-size: 11.5px;
  color: var(--bp-text-faint);
  font-variant-numeric: tabular-nums;
}

.ac-dot {
  opacity: 0.55;
}

.ac-tags {
  display: flex;
  flex-wrap: wrap;
  gap: var(--bp-space-2);
  margin-left: auto;
}

.ac-tag {
  font-size: 11.5px;
  color: var(--bp-text-faint);
}

/* 无封面变体：纯排版卡，不撑满等高网格，避免卡片内部出现大片空白 */
.article-card:not(.has-cover) {
  align-self: start;
  height: auto;
}

/* --- 无封面变体：纯排版卡，不用空白占位 --- */
.article-card:not(.has-cover) .ac-body {
  border-top: 2px solid var(--bp-accent-line);
}

/* --- hero：精选大卡 --- */
.article-card.is-hero .ac-cover {
  aspect-ratio: 16 / 8.4;
  /* 拉伸增高时的安全上限：避免侧卡很高时封面占满整屏 */
  /* cap for the stretched case so the cover never dominates the viewport */
  max-height: 440px;
}

/* 网格会把 hero 拉到与右侧侧卡列等高；让封面弹性吸收多余高度（杂志式全高封面），
   否则空白会堆在正文与底栏之间。未拉伸（单列/唯一精选）时保持自然宽高比。
   when stretched to match the side column, the cover absorbs the extra height */
.article-card.is-hero.has-cover .ac-cover {
  flex: 1 1 auto;
}

.article-card.is-hero.has-cover .ac-body {
  flex: 0 0 auto;
}

.article-card.is-hero .ac-body {
  padding: var(--bp-space-8);
}

.article-card.is-hero .ac-title {
  font-size: clamp(24px, 2.6vw, 32px);
  line-height: 1.25;
}

.article-card.is-hero .ac-summary {
  font-size: 15px;
  -webkit-line-clamp: 3;
}

/* --- card：标准卡 --- */
.article-card.is-card .ac-cover {
  aspect-ratio: 16 / 9;
}

/* --- row：横向紧凑卡（备用） --- */
.article-card.is-row {
  flex-direction: row;
  align-items: stretch;
}

.article-card.is-row .ac-cover {
  flex: 0 0 168px;
  aspect-ratio: auto;
  min-height: 112px;
}

.article-card.is-row .ac-body {
  padding: var(--bp-space-4) var(--bp-space-6);
}

.article-card.is-row .ac-title {
  font-size: 18px;
}

@media (max-width: 720px) {
  .article-card.is-hero .ac-body {
    padding: var(--bp-space-6);
  }

  .article-card.is-hero .ac-title {
    font-size: 23px;
  }

  .article-card.is-row {
    flex-direction: column;
  }

  .article-card.is-row .ac-cover {
    flex: none;
    width: 100%;
    aspect-ratio: 16 / 9;
  }

  .ac-tags {
    margin-left: 0;
  }
}
</style>
