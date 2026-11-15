<template>
  <!-- 左侧悬浮入口：有收藏才出现；徽标 = 收藏数 -->
  <button
    v-if="list.length"
    type="button"
    class="hotspot-starred-dock"
    :aria-label="`收藏的开源项目 ${list.length} 个`"
    aria-haspopup="dialog"
    @click="drawerVisible = true"
  >
    <el-icon :size="18"><Star /></el-icon>
    <span class="dock-badge" aria-hidden="true">{{ list.length > 99 ? '99+' : list.length }}</span>
  </button>

  <!-- 收藏面板：本机数据，不上报 -->
  <el-drawer
    v-model="drawerVisible"
    direction="ltr"
    size="min(380px, 88vw)"
    class="hotspot-starred-drawer"
    :with-header="false"
    append-to-body
    @open="refresh"
  >
    <div class="hsd-inner">
      <div class="hsd-head">
        <div class="hsd-head-text">
          <div class="hsd-title">收藏的项目</div>
          <div class="hsd-sub">仅保存在本机浏览器</div>
        </div>
        <button v-if="list.length" type="button" class="hsd-clear" @click="clearAll">清空收藏</button>
      </div>

      <div v-if="list.length" class="hsd-list">
        <div v-for="item in list" :key="item.url" class="hsd-item">
          <div class="hsd-item-main">
            <span class="hsd-item-title" :title="item.cnName ? `${item.cnName} · ${item.title}` : item.title">
              <template v-if="item.cnName">{{ item.cnName }} · </template>{{ item.title }}
            </span>
            <span class="hsd-item-meta">
              <span v-if="item.stars">★ {{ formatStars(item.stars) }}</span>
              <span v-if="item.language">{{ item.language }}</span>
              <span v-if="item.date">发现于 {{ item.date }}</span>
            </span>
            <span v-if="item.tags && item.tags.length" class="hsd-item-tags">
              <span v-for="tg in item.tags" :key="tg" class="hsd-tag">{{ tg }}</span>
            </span>
          </div>
          <div class="hsd-item-actions">
            <button
              v-if="item.articleSlug"
              type="button"
              class="hsd-link"
              :aria-label="`查看《${item.title}》的日报解读`"
              @click="openDaily(item)"
            >
              日报
            </button>
            <a :href="item.url" target="_blank" rel="noopener nofollow" class="hsd-link">原文 ↗</a>
            <button
              type="button"
              class="hsd-remove"
              :aria-label="`取消收藏《${item.title}》`"
              @click="remove(item.url)"
            >
              <el-icon :size="12"><Close /></el-icon>
            </button>
          </div>
        </div>
      </div>

      <el-empty v-else description="还没有收藏的开源项目" :image-size="80" />
    </div>
  </el-drawer>
</template>

<script setup>
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Close, Star } from '@element-plus/icons-vue'
import { clearStarred, listStarred, removeStarred } from '@/utils/hotspotStarred'

const router = useRouter()
const drawerVisible = ref(false)
const list = ref([])

function refresh() {
  list.value = listStarred()
}

function formatStars(n) {
  return n >= 1000 ? `${(n / 1000).toFixed(1)}k` : String(n)
}

function remove(url) {
  removeStarred(url)
  refresh()
}

function clearAll() {
  clearStarred()
  refresh()
}

function openDaily(item) {
  drawerVisible.value = false
  router.push(`/blog/${item.articleSlug}#${item.anchor || `hotspot-${item.date}`}`)
}

onMounted(() => {
  refresh()
  window.addEventListener('hotspot:starred-changed', refresh)
})

onBeforeUnmount(() => {
  window.removeEventListener('hotspot:starred-changed', refresh)
})
</script>

<style scoped>
.hotspot-starred-dock {
  position: fixed;
  left: 18px;
  bottom: 24px;
  z-index: 90;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 42px;
  height: 42px;
  border: 1px solid var(--el-border-color-light);
  border-radius: 50%;
  background: var(--el-bg-color);
  color: var(--el-text-color-regular);
  cursor: pointer;
  box-shadow: 0 4px 14px color-mix(in srgb, var(--el-color-primary) 12%, rgba(0, 0, 0, 0.08));
  transition: transform 0.15s ease, color 0.15s ease;
}

.hotspot-starred-dock:hover {
  transform: translateY(-2px);
  color: var(--el-color-primary);
}

.dock-badge {
  position: absolute;
  top: -6px;
  right: -6px;
  min-width: 18px;
  height: 18px;
  padding: 0 4px;
  border-radius: 999px;
  background: var(--el-color-primary);
  color: #fff;
  font-size: 11px;
  line-height: 18px;
  text-align: center;
}

.hsd-inner {
  display: flex;
  flex-direction: column;
  height: 100%;
  padding: 18px 16px;
}

.hsd-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  margin-bottom: 12px;
}

.hsd-title {
  font-size: 16px;
  font-weight: 600;
}

.hsd-sub {
  margin-top: 2px;
  font-size: 12px;
  color: var(--el-text-color-placeholder);
}

.hsd-clear {
  border: none;
  background: none;
  color: var(--el-color-danger);
  font-size: 12.5px;
  cursor: pointer;
}

.hsd-list {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.hsd-item {
  padding: 10px 12px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 12px;
  background: var(--el-fill-color-lighter);
}

.hsd-item-title {
  display: block;
  font-size: 13.5px;
  font-weight: 600;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.hsd-item-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-top: 4px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.hsd-item-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  margin-top: 4px;
}

.hsd-tag {
  padding: 1px 8px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 999px;
  font-size: 11px;
  color: var(--el-text-color-secondary);
}

.hsd-item-actions {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-top: 8px;
}

.hsd-link {
  border: none;
  background: none;
  padding: 0;
  font-size: 12.5px;
  color: var(--el-color-primary);
  text-decoration: none;
  cursor: pointer;
}

.hsd-link:hover {
  text-decoration: underline;
}

.hsd-remove {
  margin-left: auto;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  border: none;
  border-radius: 50%;
  background: transparent;
  color: var(--el-text-color-placeholder);
  cursor: pointer;
}

.hsd-remove:hover {
  background: var(--el-fill-color);
  color: var(--el-color-danger);
}

@media (max-width: 720px) {
  .hotspot-starred-dock {
    left: 12px;
    bottom: 16px;
  }
}
</style>
