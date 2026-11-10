<template>
  <router-link
    :to="`/blog/${post.slug}`"
    class="article-row"
    :class="{ 'has-cover': showCover }"
  >
    <span v-if="showIndex" class="ar-index">{{ String(index + 1).padStart(2, '0') }}</span>

    <span class="ar-date">{{ dateText }}</span>

    <div class="ar-body">
      <div class="ar-title-line">
        <span v-if="post.series" class="ar-series">{{ post.series.title }}</span>
        <h2 class="ar-title">
          <template v-for="(seg, i) in titleSegs" :key="`t${i}`">
            <mark v-if="seg.hit" class="ar-hit">{{ seg.text }}</mark>
            <template v-else>{{ seg.text }}</template>
          </template>
        </h2>
        <span v-if="post.featured" class="ar-featured">推荐</span>
      </div>

      <!-- 命中正文时用片段替换摘要：读者能直接看到「为什么这篇会出现」 -->
      <p v-if="summaryText" class="ar-summary" :class="{ 'is-snippet': Boolean(post.matchSnippet) }">
        <span v-if="post.matchSnippet" class="ar-snippet-tag">正文命中</span>
        <template v-for="(seg, i) in summarySegs" :key="`s${i}`">
          <mark v-if="seg.hit" class="ar-hit">{{ seg.text }}</mark>
          <template v-else>{{ seg.text }}</template>
        </template>
      </p>

      <div class="ar-foot">
        <div v-if="post.tags && post.tags.length" class="ar-tags">
          <span v-for="tag in post.tags.slice(0, 4)" :key="tag.id || tag.slug" class="ar-tag">
            #{{ tag.name }}
          </span>
        </div>
        <span class="ar-read">{{ post.readingMinutes || 0 }} 分钟</span>
      </div>
    </div>

    <!-- 封面为装饰：alt 置空；签名 URL 失效时切同比例占位，不出现破图与 alt 文本 -->
    <span v-if="showCover" class="ar-cover" :class="{ 'is-failed': coverFailed }" aria-hidden="true">
      <img
        v-if="!coverFailed"
        :src="post.coverUrl"
        alt=""
        loading="lazy"
        @error="coverFailed = true"
      />
      <span v-else class="ar-cover-fallback">
        <el-icon :size="22"><Picture /></el-icon>
      </span>
    </span>

    <span class="ar-arrow" aria-hidden="true"><ArrowIcon :size="16" /></span>
  </router-link>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import { Picture } from '@element-plus/icons-vue'
import { formatDate } from '@/utils/blogFormat'
import { parseSearchTerms, splitHighlight } from '@/utils/blogSearch'
import ArrowIcon from '@/components/common/ArrowIcon.vue'

const props = defineProps({
  post: { type: Object, required: true },
  index: { type: Number, default: 0 },
  showIndex: { type: Boolean, default: true },
  // 当前搜索词：用于标题/片段高亮；非搜索态为空
  keyword: { type: String, default: '' }
})

const dateText = computed(() => {
  const formatted = formatDate(props.post.publishedAt)
  return formatted ? formatted.replaceAll('-', '.') : '—'
})

const showCover = computed(() => Boolean(props.post.coverUrl))
const coverFailed = ref(false)
watch(
  () => [props.post.id, props.post.coverUrl],
  () => {
    coverFailed.value = false
  }
)

const terms = computed(() => parseSearchTerms(props.keyword))
const titleSegs = computed(() => splitHighlight(props.post.title, terms.value))
const summaryText = computed(() => props.post.matchSnippet || props.post.summary || '')
const summarySegs = computed(() => splitHighlight(summaryText.value, terms.value))
</script>

<style scoped>
.article-row {
  display: grid;
  grid-template-columns: 40px 96px minmax(0, 1fr) 20px;
  align-items: start;
  gap: var(--bp-space-4);
  padding: var(--bp-space-6) var(--bp-space-3);
  border-bottom: 1px solid var(--bp-line);
  border-radius: 12px;
  color: inherit;
  text-decoration: none;
  transition: transform var(--bp-ease), background var(--bp-ease), border-color var(--bp-ease);
}

.article-row:hover {
  transform: translateY(-2px);
  background: color-mix(in srgb, var(--bp-accent) 4%, transparent);
  border-bottom-color: transparent;
}

.article-row:focus-visible {
  outline: 2px solid var(--bp-accent);
  outline-offset: -2px;
}

.article-row.has-cover {
  grid-template-columns: 40px 96px minmax(0, 1fr) 168px 20px;
}

/* 列表封面：16:10 缩略图，悬停轻微放大 */
.ar-cover {
  position: relative;
  width: 168px;
  aspect-ratio: 16 / 10;
  align-self: start;
  margin-top: 2px;
  overflow: hidden;
  border-radius: 10px;
  background: var(--bp-surface-soft);
}

.ar-cover img {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform var(--bp-ease);
}

.article-row:hover .ar-cover img {
  transform: scale(1.04);
}

.ar-cover-fallback {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  color: color-mix(in srgb, var(--el-color-primary) 52%, transparent);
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

html.dark .ar-cover-fallback {
  color: color-mix(in srgb, var(--el-color-primary) 62%, transparent);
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

.ar-index {
  padding-top: 2px;
  font-family: var(--bp-mono);
  font-size: 12px;
  font-variant-numeric: tabular-nums;
  color: var(--bp-text-faint);
}

.ar-date {
  padding-top: 2px;
  font-family: var(--bp-mono);
  font-size: 12px;
  font-variant-numeric: tabular-nums;
  letter-spacing: 0.02em;
  color: var(--bp-text-faint);
  white-space: nowrap;
}

.ar-body {
  min-width: 0;
}

.ar-title-line {
  display: flex;
  align-items: baseline;
  flex-wrap: wrap;
  gap: var(--bp-space-2) var(--bp-space-3);
}

.ar-series {
  flex-shrink: 0;
  padding: 1px 8px;
  border-radius: var(--bp-radius-pill);
  background: var(--bp-accent-soft);
  color: var(--bp-accent-text);
  font-family: var(--bp-mono);
  font-size: 10.5px;
  letter-spacing: 0.06em;
}

.ar-featured {
  flex-shrink: 0;
  font-family: var(--bp-mono);
  font-size: 10.5px;
  letter-spacing: 0.1em;
  color: var(--bp-accent-text);
}

.ar-title {
  margin: 0;
  min-width: 0;
  font-size: 20px;
  line-height: 1.4;
  font-weight: 620;
  letter-spacing: -0.015em;
  color: var(--bp-text);
  overflow-wrap: anywhere;
  transition: color var(--bp-ease);
}

.article-row:hover .ar-title {
  color: var(--bp-accent-text);
}

.ar-summary {
  margin: var(--bp-space-2) 0 0;
  font-size: 14px;
  line-height: 1.7;
  color: var(--bp-text-muted);
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.ar-summary.is-snippet {
  font-size: 13.5px;
}

.ar-snippet-tag {
  display: inline-block;
  margin-right: var(--bp-space-2);
  padding: 0 6px;
  border-radius: var(--bp-radius-pill);
  background: var(--bp-accent-soft);
  color: var(--bp-accent-text);
  font-family: var(--bp-mono);
  font-size: 10.5px;
  line-height: 1.7;
  letter-spacing: 0.06em;
  vertical-align: 1px;
}

/* 命中高亮：浏览器默认的 <mark> 黄底过于刺眼，改为主色淡底 */
.ar-hit {
  padding: 0 1px;
  border-radius: 3px;
  background: color-mix(in srgb, var(--bp-accent) 20%, transparent);
  color: var(--bp-text);
}

html.dark .ar-hit {
  background: color-mix(in srgb, var(--bp-accent) 36%, transparent);
  color: var(--bp-text);
}

.ar-foot {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--bp-space-2) var(--bp-space-4);
  margin-top: var(--bp-space-3);
}

.ar-tags {
  display: flex;
  flex-wrap: wrap;
  gap: var(--bp-space-3);
}

.ar-tag {
  font-size: 11.5px;
  color: var(--bp-text-faint);
}

.ar-read {
  margin-left: auto;
  font-family: var(--bp-mono);
  font-size: 11.5px;
  font-variant-numeric: tabular-nums;
  color: var(--bp-text-faint);
  white-space: nowrap;
}

.ar-arrow {
  padding-top: 3px;
  color: var(--bp-text-faint);
  opacity: 0;
  transform: translateX(-4px);
  transition: opacity var(--bp-ease), transform var(--bp-ease), color var(--bp-ease);
}

.article-row:hover .ar-arrow {
  opacity: 1;
  transform: translateX(0);
  color: var(--bp-accent-text);
}

@media (max-width: 720px) {
  .article-row {
    grid-template-columns: minmax(0, 1fr);
    gap: var(--bp-space-2);
    padding: var(--bp-space-4) var(--bp-space-2);
  }

  /* 窄屏：日期独占一行，正文与封面左右两列 */
  .article-row.has-cover {
    grid-template-columns: minmax(0, 1fr) 92px;
    column-gap: var(--bp-space-4);
  }

  .article-row.has-cover .ar-date {
    grid-column: 1 / -1;
    grid-row: 1;
  }

  .article-row.has-cover .ar-body {
    grid-column: 1;
    grid-row: 2;
  }

  .article-row.has-cover .ar-cover {
    grid-column: 2;
    grid-row: 2;
    width: 92px;
    margin-top: 0;
  }

  .ar-index,
  .ar-arrow {
    display: none;
  }

  .ar-date {
    order: -1;
    font-size: 11px;
  }

  .ar-title {
    font-size: 18px;
  }

  .ar-read {
    margin-left: 0;
  }
}
</style>
