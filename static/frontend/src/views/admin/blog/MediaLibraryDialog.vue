<template>
  <el-dialog
    v-model="visible"
    title="图片库"
    width="min(880px, 92vw)"
    append-to-body
    class="media-library-dialog"
    @open="load(true)"
  >
    <div class="ml-toolbar">
      <el-radio-group v-model="prefix" size="small" @change="load(true)">
        <el-radio-button value="blog/">文章插图</el-radio-button>
        <el-radio-button value="media/">站点图片</el-radio-button>
      </el-radio-group>
      <el-input v-model="filter" size="small" placeholder="按文件名筛选" clearable class="ml-search" />
    </div>

    <div v-loading="loading" class="ml-body">
      <div v-if="filtered.length" class="ml-grid">
        <button
          v-for="item in filtered"
          :key="item.key"
          type="button"
          class="ml-item"
          :title="item.name"
          @click="pick(item)"
        >
          <img :src="item.url" :alt="item.name" loading="lazy" />
          <span class="ml-name" :title="item.name">{{ item.name }}</span>
        </button>
      </div>
      <p v-else-if="items.length" class="ml-empty">没有匹配的图片</p>
      <el-empty v-else description="这个目录还没有图片" :image-size="80" />
    </div>

    <template #footer>
      <el-button v-if="hasMore" :loading="loading" round @click="load(false)">加载更多</el-button>
      <el-button round @click="visible = false">关闭</el-button>
    </template>
  </el-dialog>
</template>

<script setup>
import { computed, ref } from 'vue'
import blogApi from '@/api/blog'

defineOptions({ name: 'MediaLibraryDialog' })

const visible = defineModel({ type: Boolean, default: false })
const emit = defineEmits(['pick'])

const prefix = ref('blog/')
const filter = ref('')
const items = ref([])
const marker = ref('')
const hasMore = ref(false)
const loading = ref(false)

const filtered = computed(() => {
  const kw = filter.value.trim().toLowerCase()
  if (!kw) return items.value
  return items.value.filter((item) => item.name.toLowerCase().includes(kw))
})

async function load(reset) {
  loading.value = true
  try {
    const res = await blogApi.media({
      prefix: prefix.value,
      marker: reset ? '' : marker.value,
      limit: 48
    })
    if (res.code !== 0) return
    const page = res.data || {}
    items.value = reset ? (page.items || []) : [...items.value, ...(page.items || [])]
    marker.value = page.nextMarker || ''
    hasMore.value = Boolean(page.hasMore)
  } finally {
    loading.value = false
  }
}

function pick(item) {
  emit('pick', item)
  visible.value = false
}
</script>

<style scoped>
.ml-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
}

.ml-search {
  width: 220px;
}

.ml-body {
  min-height: 220px;
  max-height: 56vh;
  overflow-y: auto;
}

.ml-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(132px, 1fr));
  gap: 12px;
}

.ml-item {
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 6px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 10px;
  background: var(--el-bg-color);
  cursor: pointer;
  transition: border-color 0.2s ease, transform 0.2s ease;
}

.ml-item:hover,
.ml-item:focus-visible {
  border-color: var(--el-color-primary);
  transform: translateY(-2px);
}

.ml-item img {
  width: 100%;
  aspect-ratio: 4 / 3;
  object-fit: cover;
  border-radius: 6px;
  background: var(--el-fill-color-light);
}

.ml-name {
  font-size: 11.5px;
  color: var(--el-text-color-secondary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.ml-empty {
  margin: 40px 0;
  text-align: center;
  font-size: 13px;
  color: var(--el-text-color-secondary);
}

@media (max-width: 720px) {
  .ml-toolbar {
    flex-direction: column;
    align-items: stretch;
  }

  .ml-search {
    width: 100%;
  }

  .ml-grid {
    grid-template-columns: repeat(auto-fill, minmax(104px, 1fr));
  }
}
</style>
