<template>
  <div class="wiki-detail-page">
    <div class="detail-shell">
      <div v-if="loading" class="loading-wrap">
        <el-skeleton :rows="8" animated />
      </div>

      <el-empty v-else-if="error" :description="error">
        <el-button round type="primary" @click="$router.push('/wiki')">返回知识库</el-button>
      </el-empty>

      <div v-else-if="page" class="detail-layout">
        <article class="wiki-article">
          <router-link to="/wiki" class="back-link"><ArrowIcon direction="left" :size="12" /> 知识库</router-link>

          <header class="article-header">
            <div class="article-meta">
              <span class="type-badge">{{ typeLabel(page.pageType) }}</span>
              <span>v{{ page.version }}</span>
              <span class="dot">·</span>
              <span>更新于 {{ formatDate(page.updateTime) }}</span>
            </div>
            <h1>{{ page.title }}</h1>
            <p v-if="page.summary" class="article-summary">{{ page.summary }}</p>
          </header>

          <MarkdownViewer :content="page.content" theme="minimal" @toc="onToc" />

          <section v-if="relatedArticles.length" class="related-section">
            <h3>相关博客文章</h3>
            <div class="related-posts">
              <router-link v-for="article in relatedArticles" :key="article.slug" :to="`/blog/${article.slug}`" class="related-post">
                {{ article.title }} <ArrowIcon :size="13" />
              </router-link>
            </div>
          </section>

          <section v-if="relatedPages.length" class="related-section">
            <div class="related-head">
              <h3>相关知识页</h3>
              <router-link to="/wiki/graph" class="related-graph-link">
                <el-icon :size="12"><Connection /></el-icon> 在知识图谱中查看
              </router-link>
            </div>
            <div class="related-chips">
              <router-link
                v-for="item in relatedPages"
                :key="item.slug"
                :to="`/wiki/${item.slug}`"
                class="related-chip"
                :title="chipTitle(item)"
              >
                {{ item.title || item.label }}<span v-if="item.direction === 'both'" class="chip-both" aria-hidden="true">⇄</span>
              </router-link>
            </div>
          </section>

          <footer class="article-footer">
            <router-link to="/wiki" class="footer-back"><ArrowIcon direction="left" :size="13" /> 返回知识库</router-link>
            <router-link to="/blog">浏览博客 <ArrowIcon :size="13" /></router-link>
          </footer>
        </article>

        <aside v-if="toc.length" class="toc-aside">
          <div class="toc-title">目录</div>
          <button
            v-for="item in toc"
            :key="item.id"
            type="button"
            class="toc-item"
            :class="`level-${item.level}`"
            @click="jump(item.id)"
          >
            {{ item.text }}
          </button>
        </aside>
      </div>
    </div>
  </div>
</template>

<script setup>
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { Connection } from '@element-plus/icons-vue'
import wikiApi from '@/api/wiki'
import blogApi from '@/api/blog'
import { formatDate } from '@/utils/blogFormat'
import { applySeo, articleJsonLd, absoluteUrl, clearSeo } from '@/utils/seo'
import MarkdownViewer from '@/components/blog/MarkdownViewer.vue'
import ArrowIcon from '@/components/common/ArrowIcon.vue'

defineOptions({ name: 'WikiPage' })

const route = useRoute()
const page = ref(null)
const loading = ref(true)
const error = ref('')
const toc = ref([])
const relatedArticles = ref([])
const relatedPages = ref([])

const TYPE_LABELS = { summary: '概览', entity: '实体', concept: '概念' }
function typeLabel(type) {
  return TYPE_LABELS[type] || type || '页面'
}

function onToc(items) {
  toc.value = items
}

function jump(id) {
  document.getElementById(id)?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

// 解析正文里的 [[wiki:slug|文字]] 引用，用于“相关知识页”
function parseWikiLinks(content, titleMap) {
  const re = /\[\[(?:([a-z]+):)?([0-9a-z][0-9a-z-]*)(?:\\?\|([^\]]*))?\]\]/g
  const result = []
  const seen = new Set()
  let match
  while ((match = re.exec(content || ''))) {
    const type = match[1]
    if (type && type !== 'wiki') continue
    const slug = match[2]
    if (!slug || slug === route.params.slug || seen.has(slug)) continue
    seen.add(slug)
    result.push({ slug, label: (match[3] || '').trim() || titleMap.get(slug) || slug })
  }
  return result
}

// 相关页 chip 的悬浮提示：摘要 + 关系方向（服务端 related 优先，兜底数据无这些字段）
const DIR_LABELS = { both: '互链', out: '本文引用', back: '引用本文' }
function chipTitle(item) {
  const parts = []
  if (item.summary) parts.push(item.summary)
  const dir = DIR_LABELS[item.direction]
  if (dir) parts.push(dir)
  return parts.join(' · ') || item.title || item.label || item.slug
}

async function load() {
  loading.value = true
  error.value = ''
  page.value = null
  toc.value = []
  relatedArticles.value = []
  relatedPages.value = []

  try {
    const res = await wikiApi.publicGet(route.params.slug)
    if (res.code !== 0) {
      error.value = res.msg || '页面不存在'
      return
    }
    page.value = res.data
    const pageUrl = absoluteUrl(`/wiki/${page.value.slug}`)
    applySeo({
      title: `${page.value.title} - 知识库`,
      description: page.value.summary || '',
      canonical: pageUrl,
      type: 'article',
      jsonLd: articleJsonLd({
        type: 'Article',
        title: page.value.title,
        description: page.value.summary || '',
        updatedAt: page.value.updateTime || undefined,
        url: pageUrl
      })
    })

    // 服务端 related（出链+反链、已发布过滤）优先；旧响应无该字段时退回正文解析
    const serverRelated = Array.isArray(res.data?.related) ? res.data.related : null
    const [articlesRes, listRes] = await Promise.allSettled([
      blogApi.byWiki(route.params.slug),
      serverRelated ? Promise.resolve(null) : wikiApi.publicList(1, 200)
    ])
    if (articlesRes.status === 'fulfilled' && articlesRes.value.code === 0) {
      relatedArticles.value = articlesRes.value.data || []
    }
    if (serverRelated) {
      relatedPages.value = serverRelated
    } else {
      const titleMap = new Map()
      if (listRes.status === 'fulfilled' && listRes.value?.code === 0) {
        for (const item of listRes.value.data?.list || []) titleMap.set(item.slug, item.title)
      }
      relatedPages.value = parseWikiLinks(page.value.content, titleMap)
    }
  } catch (e) {
    console.error('[wiki] load page failed', e)
    error.value = '加载页面失败，请稍后重试'
  } finally {
    loading.value = false
  }
}

watch(() => route.params.slug, load)

onMounted(load)
onBeforeUnmount(() => {
  clearSeo()
  document.title = 'Txing AI'
})
</script>

<style scoped>
.wiki-detail-page {
  flex: 1;
  min-height: calc(100vh - 64px);
  padding: 56px 24px 120px;
  background-color: var(--el-bg-color);
  background-image: linear-gradient(180deg, color-mix(in srgb, var(--el-fill-color-light) 35%, transparent), transparent 260px);
}

.detail-shell {
  max-width: 1120px;
  margin: 0 auto;
}

.loading-wrap {
  max-width: 760px;
  margin: 0 auto;
}

.detail-layout {
  display: flex;
  align-items: flex-start;
  justify-content: center;
  gap: 56px;
}

.wiki-article {
  width: 100%;
  max-width: 760px;
  min-width: 0;
}

.back-link {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 14px;
  color: var(--el-text-color-secondary);
  text-decoration: none;
}

.back-link:hover {
  color: var(--el-color-primary);
}

.back-link:hover .arrow-icon {
  transform: translateX(-3px);
}

.article-header {
  margin: 22px 0 36px;
}

.article-meta {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 13px;
  color: var(--el-text-color-placeholder);
}

.type-badge {
  padding: 2px 9px;
  border-radius: 999px;
  font-size: 11.5px;
  color: var(--el-color-primary);
  background: color-mix(in srgb, var(--el-color-primary) 9%, transparent);
}

.dot {
  opacity: 0.5;
}

.article-header h1 {
  margin: 14px 0 0;
  font-size: clamp(30px, 5vw, 44px);
  line-height: 1.2;
  letter-spacing: -0.03em;
  color: var(--el-text-color-primary);
}

.article-summary {
  margin: 16px 0 0;
  font-size: 16px;
  line-height: 1.8;
  color: var(--el-text-color-secondary);
}

.related-section {
  margin-top: 48px;
  padding-top: 24px;
  border-top: 1px solid var(--el-border-color-lighter);
}

.related-head {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 14px;
}

.related-section h3 {
  margin: 0;
  font-size: 12px;
  letter-spacing: 0.14em;
  text-transform: uppercase;
  color: var(--el-text-color-placeholder);
}

.related-graph-link {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 12.5px;
  color: var(--el-text-color-secondary);
  text-decoration: none;
}

.related-graph-link:hover {
  color: var(--el-color-primary);
}

.related-posts {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.related-post {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  width: fit-content;
  font-size: 14px;
  color: var(--el-text-color-regular);
  text-decoration: none;
}

.related-post:hover {
  color: var(--el-color-primary);
}

.related-post .arrow-icon {
  opacity: 0.5;
}

.related-post:hover .arrow-icon {
  opacity: 1;
  transform: translateX(3px);
}

.related-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.related-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 5px 12px;
  border-radius: 999px;
  font-size: 13px;
  color: var(--el-color-primary);
  background: color-mix(in srgb, var(--el-color-primary) 8%, transparent);
  border: 1px solid color-mix(in srgb, var(--el-color-primary) 18%, transparent);
  text-decoration: none;
}

/* 互链标记：双向引用是相关性最强的关系 */
.chip-both {
  font-size: 11px;
  opacity: 0.75;
}

.related-chip:hover {
  background: color-mix(in srgb, var(--el-color-primary) 15%, transparent);
}

.article-footer {
  display: flex;
  justify-content: space-between;
  gap: 16px;
  margin-top: 56px;
  padding-top: 20px;
  border-top: 1px solid var(--el-border-color-lighter);
  font-size: 14px;
}

.article-footer a {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  color: var(--el-text-color-secondary);
  text-decoration: none;
}

.article-footer a:hover {
  color: var(--el-color-primary);
}

.article-footer a:hover .arrow-icon {
  transform: translateX(3px);
}

.article-footer a.footer-back:hover .arrow-icon {
  transform: translateX(-3px);
}

.toc-aside {
  position: sticky;
  top: 96px;
  width: 220px;
  flex-shrink: 0;
  padding: 4px 0 4px 20px;
  border-left: 1px solid var(--el-border-color-lighter);
}

.toc-title {
  font-size: 12px;
  letter-spacing: 0.14em;
  text-transform: uppercase;
  color: var(--el-text-color-placeholder);
  margin-bottom: 12px;
}

.toc-item {
  display: block;
  width: 100%;
  padding: 5px 0;
  border: none;
  background: transparent;
  text-align: left;
  font-size: 13px;
  line-height: 1.5;
  color: var(--el-text-color-secondary);
  cursor: pointer;
}

.toc-item:hover {
  color: var(--el-color-primary);
}

.toc-item.level-1 {
  display: none;
}

.toc-item.level-3 {
  padding-left: 14px;
  font-size: 12.5px;
  color: var(--el-text-color-placeholder);
}

@media (max-width: 1024px) {
  .toc-aside {
    display: none;
  }
}

@media (max-width: 720px) {
  .wiki-detail-page {
    padding: 36px 16px 90px;
  }
}
</style>
