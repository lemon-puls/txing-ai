<template>
  <div class="wiki-page">
    <div class="wiki-shell">
      <header class="wiki-hero">
        <div class="hero-eyebrow">PERSONAL KNOWLEDGE BASE</div>
        <h1>知识库<span class="hero-dot">.</span></h1>
        <p>由博客与日常笔记持续编译而成的个人知识网络。</p>
      </header>

      <div class="wiki-toolbar">
        <el-input
          v-model="keyword"
          class="search-input"
          placeholder="搜索知识页…"
          clearable
          round
          @keyup.enter="load"
          @clear="load"
        >
          <template #prefix><el-icon><Search /></el-icon></template>
        </el-input>
        <router-link to="/blog" class="toolbar-link">← 返回博客</router-link>
      </div>

      <div v-loading="loading" class="wiki-body">
        <template v-if="pages.length">
          <section v-for="group in groups" :key="group.type" class="wiki-group">
            <div class="group-head">
              <h2>{{ group.label }}</h2>
              <span class="group-count">{{ group.items.length }}</span>
            </div>
            <div class="wiki-grid">
              <router-link
                v-for="page in group.items"
                :key="page.slug"
                :to="`/wiki/${page.slug}`"
                class="wiki-card"
              >
                <div class="card-head">
                  <span class="card-type">{{ typeLabel(page.pageType) }}</span>
                  <span class="card-date">{{ formatDate(page.updateTime) }}</span>
                </div>
                <h3>{{ page.title }}</h3>
                <p v-if="page.summary">{{ page.summary }}</p>
                <span class="card-arrow">→</span>
              </router-link>
            </div>
          </section>
        </template>
        <el-empty v-else-if="!loading" description="知识库里还没有已发布的页面" />
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { Search } from '@element-plus/icons-vue'
import wikiApi from '@/api/wiki'
import { formatDate } from '@/utils/blogFormat'

defineOptions({ name: 'WikiHome' })

const pages = ref([])
const loading = ref(true)
const keyword = ref('')

const TYPE_LABELS = { summary: '概览', entity: '实体', concept: '概念' }
const TYPE_ORDER = ['summary', 'entity', 'concept']

function typeLabel(type) {
  return TYPE_LABELS[type] || type || '页面'
}

const groups = computed(() => {
  const map = new Map()
  for (const page of pages.value) {
    const type = page.pageType || 'other'
    if (!map.has(type)) map.set(type, [])
    map.get(type).push(page)
  }
  return [...map.entries()]
    .sort((a, b) => {
      const ai = TYPE_ORDER.indexOf(a[0])
      const bi = TYPE_ORDER.indexOf(b[0])
      return (ai === -1 ? 99 : ai) - (bi === -1 ? 99 : bi)
    })
    .map(([type, items]) => ({ type, label: typeLabel(type), items }))
})

async function load() {
  loading.value = true
  try {
    const res = await wikiApi.publicList(1, 200, keyword.value.trim())
    if (res.code === 0) pages.value = res.data?.list || []
    else ElMessage.error(res.msg || '加载知识库失败')
  } catch (e) {
    console.error('[wiki] load failed', e)
    ElMessage.error('加载知识库失败')
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<style scoped>
.wiki-page {
  flex: 1;
  min-height: calc(100vh - 64px);
  padding: 76px 24px 120px;
  background-color: var(--el-bg-color);
  background-image:
    radial-gradient(900px 380px at 8% -10%, color-mix(in srgb, var(--el-color-primary) 6%, transparent), transparent 70%),
    linear-gradient(180deg, color-mix(in srgb, var(--el-fill-color-light) 45%, transparent), transparent 240px);
}

.wiki-shell {
  max-width: 1080px;
  margin: 0 auto;
}

.wiki-hero {
  padding-bottom: 34px;
  border-bottom: 1px solid var(--el-border-color-lighter);
  margin-bottom: 32px;
}

.hero-eyebrow {
  font-size: 12px;
  letter-spacing: 0.24em;
  text-transform: uppercase;
  color: var(--el-text-color-placeholder);
}

.wiki-hero h1 {
  margin: 14px 0 0;
  font-size: clamp(44px, 7vw, 72px);
  line-height: 1;
  font-weight: 650;
  letter-spacing: -0.045em;
  color: var(--el-text-color-primary);
}

.hero-dot {
  color: var(--el-color-primary);
}

.wiki-hero p {
  margin: 18px 0 0;
  font-size: 16px;
  line-height: 1.7;
  color: var(--el-text-color-secondary);
}

.wiki-toolbar {
  display: flex;
  align-items: center;
  gap: 16px;
  margin-bottom: 28px;
}

.search-input {
  max-width: 360px;
}

.toolbar-link {
  margin-left: auto;
  font-size: 14px;
  color: var(--el-text-color-secondary);
  text-decoration: none;
}

.toolbar-link:hover {
  color: var(--el-color-primary);
}

.wiki-body {
  min-height: 240px;
}

.wiki-group {
  margin-bottom: 42px;
}

.group-head {
  display: flex;
  align-items: baseline;
  gap: 10px;
  margin-bottom: 14px;
}

.group-head h2 {
  margin: 0;
  font-size: 20px;
  letter-spacing: -0.01em;
  color: var(--el-text-color-primary);
}

.group-count {
  font-size: 12px;
  color: var(--el-text-color-placeholder);
}

.wiki-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 14px;
}

.wiki-card {
  position: relative;
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 18px 20px;
  border-radius: 14px;
  border: 1px solid var(--el-border-color-lighter);
  background: var(--el-bg-color);
  text-decoration: none;
  color: inherit;
  transition: all 0.2s ease;
}

.wiki-card:hover {
  border-color: color-mix(in srgb, var(--el-color-primary) 40%, transparent);
  transform: translateY(-2px);
  box-shadow: 0 10px 26px color-mix(in srgb, var(--el-color-primary) 10%, transparent);
}

.card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.card-type {
  font-size: 11.5px;
  padding: 2px 9px;
  border-radius: 999px;
  color: var(--el-color-primary);
  background: color-mix(in srgb, var(--el-color-primary) 8%, transparent);
}

.card-date {
  font-size: 11.5px;
  color: var(--el-text-color-placeholder);
}

.wiki-card h3 {
  margin: 0;
  font-size: 17px;
  line-height: 1.45;
  color: var(--el-text-color-primary);
  transition: color 0.2s ease;
}

.wiki-card:hover h3 {
  color: var(--el-color-primary);
}

.wiki-card p {
  margin: 0;
  font-size: 13.5px;
  line-height: 1.7;
  color: var(--el-text-color-secondary);
  display: -webkit-box;
  -webkit-line-clamp: 3;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.card-arrow {
  align-self: flex-end;
  font-size: 15px;
  color: var(--el-text-color-placeholder);
  opacity: 0;
  transition: all 0.2s ease;
}

.wiki-card:hover .card-arrow {
  opacity: 1;
  color: var(--el-color-primary);
  transform: translateX(3px);
}

@media (max-width: 720px) {
  .wiki-page {
    padding: 44px 16px 80px;
  }

  .wiki-toolbar {
    flex-wrap: wrap;
  }

  .search-input {
    max-width: none;
    flex: 1 1 100%;
  }

  .toolbar-link {
    margin-left: 0;
  }
}
</style>
