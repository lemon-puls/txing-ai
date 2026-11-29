<template>
  <!-- 左下角悬浮入口：有本机阅读数据才出现；徽标 = 继续阅读 + 稍后再读条数 -->
  <button
    v-if="total > 0"
    type="button"
    class="my-reading-dock"
    :aria-label="`我的阅读：继续阅读 ${continueList.length} 篇，稍后再读 ${savedList.length} 篇`"
    aria-haspopup="dialog"
    @click="open"
  >
    <el-icon :size="18"><Collection /></el-icon>
    <span v-if="total" class="dock-badge" aria-hidden="true">{{ total > 99 ? '99+' : total }}</span>
  </button>

  <!-- 我的阅读面板：继续阅读（带进度）+ 稍后再读；本机数据，不上报 -->
  <el-drawer
    v-model="drawerVisible"
    direction="ltr"
    size="min(380px, 88vw)"
    class="my-reading-drawer"
    :with-header="false"
    append-to-body
    @open="refresh"
  >
    <div class="mrd-inner">
      <div class="mrd-head">
        <div class="mrd-head-text">
          <div class="mrd-title">我的阅读</div>
          <div class="mrd-sub">仅保存在本机浏览器</div>
        </div>
        <button
          v-if="continueList.length"
          type="button"
          class="mrd-clear"
          @click="clearAllHistory"
        >
          清除历史
        </button>
      </div>

      <template v-if="continueList.length">
        <div class="mrd-label">继续阅读</div>
        <div class="mrd-continue">
          <div v-for="item in continueList" :key="item.slug" class="mrd-item">
            <router-link :to="`/blog/${item.slug}`" class="mrd-item-main" @click="drawerVisible = false">
              <span class="mrd-item-title" :title="item.title">{{ item.title }}</span>
              <span class="mrd-progress" aria-hidden="true">
                <span class="mrd-progress-fill" :style="{ width: `${item.progress}%` }"></span>
              </span>
              <span class="mrd-item-meta">{{ item.progress >= 95 ? '已读完' : `读到 ${Math.max(1, Math.round(item.progress))}%` }}</span>
            </router-link>
            <button
              type="button"
              class="mrd-remove"
              :aria-label="`从阅读历史移除《${item.title}》`"
              @click="removeContinue(item.slug)"
            >
              <el-icon :size="12"><Close /></el-icon>
            </button>
          </div>
        </div>
      </template>
      <div v-else class="mrd-empty">还没有阅读记录，读过的文章会出现在这里</div>

      <template v-if="savedList.length">
        <div class="mrd-label">稍后再读</div>
        <div class="mrd-saved">
          <span v-for="item in savedList" :key="item.slug" class="mrd-chip">
            <router-link :to="`/blog/${item.slug}`" class="mrd-chip-link" :title="item.title" @click="drawerVisible = false">
              {{ item.title }}
            </router-link>
            <button
              type="button"
              class="mrd-remove"
              :aria-label="`从稍后再读移除《${item.title}》`"
              @click="removeSavedItem(item.slug)"
            >
              <el-icon :size="11"><Close /></el-icon>
            </button>
          </span>
        </div>
      </template>
    </div>
  </el-drawer>
</template>

<script setup>
// 博客公开页左侧「我的阅读」悬浮入口：数据来自 utils/readingList（本机 localStorage），
// 存储层每次写入广播 blog:reading-changed，这里监听即可与文章页的收藏/滚动进度保持同步。
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { Close, Collection } from '@element-plus/icons-vue'
import { clearHistory, listHistory, listSaved, removeHistory, removeSaved } from '@/utils/readingList'

const drawerVisible = ref(false)
const continueList = ref([])
const savedList = ref([])
const total = computed(() => continueList.value.length + savedList.value.length)

function refresh() {
  continueList.value = listHistory()
    .filter((item) => Number(item.progress) > 0)
    .slice(0, 6)
  savedList.value = listSaved().slice(0, 12)
}

function open() {
  refresh()
  drawerVisible.value = true
}

function removeContinue(slug) {
  removeHistory(slug)
  refresh()
}

function removeSavedItem(slug) {
  removeSaved(slug)
  refresh()
}

function clearAllHistory() {
  clearHistory()
  refresh()
}

onMounted(() => {
  refresh()
  window.addEventListener('blog:reading-changed', refresh)
})

onBeforeUnmount(() => {
  window.removeEventListener('blog:reading-changed', refresh)
})
</script>

<style scoped>
/* 悬浮钮：与右侧「问博客」FAB（right:28/bottom:28）左右对称 */
.my-reading-dock {
  position: fixed;
  left: 20px;
  bottom: 28px;
  z-index: 40;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 48px;
  height: 48px;
  border-radius: 999px;
  border: 1px solid var(--bp-line);
  background: var(--bp-surface);
  color: var(--bp-text-muted);
  cursor: pointer;
  box-shadow: 0 6px 18px color-mix(in srgb, #000 10%, transparent);
  transition: color var(--bp-ease), border-color var(--bp-ease), transform var(--bp-ease);
}

.my-reading-dock:hover {
  color: var(--el-color-primary);
  border-color: color-mix(in srgb, var(--el-color-primary) 40%, var(--bp-line));
  transform: translateY(-2px);
}

.dock-badge {
  position: absolute;
  top: -4px;
  right: -4px;
  min-width: 18px;
  height: 18px;
  padding: 0 5px;
  border-radius: 999px;
  background: var(--el-color-primary);
  color: #fff;
  font-family: var(--bp-mono);
  font-size: 11px;
  font-weight: 600;
  line-height: 18px;
  text-align: center;
}

/* 面板（抽屉 teleport 到 body，.blog-public 变量不可用 → 统一用 EP 变量，亮暗自适应） */
.mrd-inner {
  display: flex;
  flex-direction: column;
  height: 100%;
  padding: 20px 18px 16px;
  overflow-y: auto;
}

.mrd-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  padding-bottom: 14px;
  margin-bottom: 6px;
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.mrd-title {
  font-size: 16px;
  font-weight: 650;
  color: var(--el-text-color-primary);
}

.mrd-sub {
  margin-top: 4px;
  font-size: 11.5px;
  color: var(--el-text-color-placeholder);
}

.mrd-clear {
  border: none;
  background: transparent;
  padding: 2px 0;
  font-family: 'JetBrains Mono', Consolas, monospace;
  font-size: 12px;
  color: var(--el-text-color-secondary);
  cursor: pointer;
  transition: color 0.2s ease;
}

.mrd-clear:hover {
  color: var(--el-color-danger);
}

.mrd-label {
  margin: 16px 0 10px;
  font-family: 'JetBrains Mono', Consolas, monospace;
  font-size: 11px;
  letter-spacing: 0.12em;
  color: var(--el-text-color-placeholder);
}

.mrd-continue {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.mrd-item {
  position: relative;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 12px;
  background: var(--el-bg-color-page);
  transition: border-color 0.2s ease;
}

.mrd-item:hover {
  border-color: color-mix(in srgb, var(--el-color-primary) 35%, var(--el-border-color-lighter));
}

.mrd-item-main {
  display: flex;
  flex-direction: column;
  gap: 7px;
  padding: 12px 30px 10px 12px;
  text-decoration: none;
  color: inherit;
}

.mrd-item-title {
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  font-size: 13.5px;
  line-height: 1.45;
  color: var(--el-text-color-primary);
}

.mrd-progress {
  display: block;
  height: 3px;
  border-radius: 2px;
  background: color-mix(in srgb, var(--el-text-color-placeholder) 22%, transparent);
  overflow: hidden;
}

.mrd-progress-fill {
  display: block;
  height: 100%;
  border-radius: inherit;
  background: var(--el-color-primary);
}

.mrd-item-meta {
  font-family: 'JetBrains Mono', Consolas, monospace;
  font-size: 11px;
  color: var(--el-text-color-secondary);
}

.mrd-remove {
  position: absolute;
  top: 8px;
  right: 8px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 22px;
  height: 22px;
  border: none;
  border-radius: 6px;
  background: transparent;
  color: var(--el-text-color-placeholder);
  cursor: pointer;
  transition: color 0.2s ease;
}

.mrd-remove:hover {
  color: var(--el-color-danger);
}

.mrd-empty {
  padding: 22px 12px;
  border: 1px dashed var(--el-border-color-lighter);
  border-radius: 12px;
  font-size: 12.5px;
  line-height: 1.6;
  color: var(--el-text-color-secondary);
  text-align: center;
}

.mrd-saved {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.mrd-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  max-width: 100%;
  padding: 6px 10px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 999px;
  background: var(--el-bg-color-page);
}

.mrd-chip-link {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  max-width: 230px;
  font-size: 12.5px;
  text-decoration: none;
  color: var(--el-text-color-regular);
  transition: color 0.2s ease;
}

.mrd-chip:hover .mrd-chip-link {
  color: var(--el-color-primary);
}

.mrd-chip .mrd-remove {
  position: static;
  width: 18px;
  height: 18px;
  border-radius: 50%;
}

@media (max-width: 720px) {
  .my-reading-dock {
    left: 14px;
    bottom: 20px;
    width: 44px;
    height: 44px;
  }
}
</style>
