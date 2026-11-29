<template>
  <section v-if="items.length" class="recommend-section" aria-labelledby="recommend-title">
    <div class="rr-head">
      <h2 id="recommend-title" class="rr-title">推荐阅读</h2>
      <span class="rr-en">RECOMMENDED</span>
    </div>
    <div class="rr-grid">
      <ArticleCard
        v-for="(item, index) in items"
        :key="item.id || item.slug"
        :article="item"
        variant="card"
        :index="index"
        label="推荐"
      />
    </div>
  </section>
</template>

<script setup>
import { onMounted, ref, watch } from 'vue'
import blogApi from '@/api/blog'
import ArticleCard from '@/components/blog/ArticleCard.vue'

const props = defineProps({
  /** 当前文章 slug：推荐结果必须排除它 */
  exclude: { type: String, default: '' },
  limit: { type: Number, default: 3 }
})

const items = ref([])
let seq = 0

async function load() {
  const current = ++seq
  // 切换文章时先清空，避免短暂显示上一篇的推荐
  items.value = []
  try {
    const res = await blogApi.recommendations(
      { exclude: props.exclude || undefined, limit: props.limit },
      { silent: true }
    )
    if (current !== seq) return
    if (res?.code === 0) {
      const list = Array.isArray(res.data) ? res.data : []
      items.value = list.filter((item) => item.slug && item.slug !== props.exclude).slice(0, props.limit)
    }
  } catch (e) {
    // 接口未就绪或网络失败：整块隐藏，不打扰正文阅读
    if (current === seq) items.value = []
    console.warn('[blog] recommendations unavailable', e)
  }
}

watch(
  () => [props.exclude, props.limit],
  () => load()
)

onMounted(load)
</script>

<style scoped>
.recommend-section {
  margin-top: var(--bp-space-16);
}

.rr-head {
  display: flex;
  align-items: baseline;
  gap: var(--bp-space-3);
  padding-bottom: var(--bp-space-4);
  border-bottom: 1px solid var(--bp-line);
  margin-bottom: var(--bp-space-6);
}

.rr-title {
  margin: 0;
  font-size: 20px;
  font-weight: 650;
  letter-spacing: -0.015em;
  color: var(--bp-text);
}

.rr-en {
  font-family: var(--bp-mono);
  font-size: 11px;
  letter-spacing: 0.12em;
  color: var(--bp-text-faint);
}

.rr-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: var(--bp-space-6);
}

@media (max-width: 900px) {
  .rr-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 720px) {
  .recommend-section {
    margin-top: var(--bp-space-12);
  }

  .rr-grid {
    grid-template-columns: minmax(0, 1fr);
    gap: var(--bp-space-4);
  }
}
</style>
