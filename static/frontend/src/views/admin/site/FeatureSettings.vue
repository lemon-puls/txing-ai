<template>
  <div class="feature-admin">
    <div class="page-header">
      <div class="header-left">
        <div class="header-icon">
          <el-icon :size="18"><Switch /></el-icon>
        </div>
        <div class="header-text">
          <div class="header-title">客户端功能</div>
          <div class="header-subtitle">控制前台各页面功能是否开放；关闭后导航入口隐藏，直接访问链接将回到首页</div>
        </div>
      </div>
      <div class="header-actions">
        <el-button circle :loading="loading" @click="load">
          <el-icon><Refresh /></el-icon>
        </el-button>
      </div>
    </div>

    <el-card class="feature-card" shadow="never" v-loading="loading">
      <div v-if="!loading && !rows.length" class="empty-wrap">
        <el-empty description="暂无可配置的功能" :image-size="72" />
      </div>

      <div v-for="item in rows" :key="item.key" class="feature-row">
        <div class="feature-icon" :class="{ 'is-off': !item.enabled }">
          <el-icon :size="20"><component :is="iconOf(item.key)" /></el-icon>
        </div>
        <div class="feature-main">
          <div class="feature-title-line">
            <span class="feature-name">{{ item.name }}</span>
            <code class="feature-path">{{ item.path }}</code>
            <el-tag :type="item.enabled ? 'success' : 'info'" size="small" effect="light" round>
              {{ item.enabled ? '已开放' : '已关闭' }}
            </el-tag>
          </div>
          <div class="feature-desc">{{ item.description }}</div>
        </div>
        <el-switch
          v-model="item.enabled"
          size="large"
          :aria-label="`切换${item.name}`"
        />
      </div>

      <div class="feature-footer">
        <span class="footer-hint" :class="{ 'is-dirty': dirty }">
          {{ dirty ? `有 ${dirtyCount} 项未保存更改` : '当前配置已保存' }}
        </span>
        <div class="footer-actions">
          <el-button round :disabled="!dirty || saving" @click="resetChanges">重置</el-button>
          <el-button type="primary" round :loading="saving" :disabled="!dirty || saving" @click="save">
            保存设置
          </el-button>
        </div>
      </div>
    </el-card>
  </div>
</template>

<script setup name="AdminSiteFeatures">
import { computed, onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import {
  AlarmClock,
  ChatDotRound,
  Collection,
  Document,
  Link,
  MagicStick,
  Refresh,
  Share,
  Switch,
  UserFilled
} from '@element-plus/icons-vue'
import { defaultApi } from '@/api'
import { useSiteFeatureStore } from '@/stores/siteFeatures'

const ICONS = {
  chat: ChatDotRound,
  assistant: MagicStick,
  websites: Link,
  workflow: Share,
  blog: Document,
  hotspot: AlarmClock,
  wiki: Collection,
  about: UserFilled
}

const iconOf = (key) => ICONS[key] || Switch

const rows = ref([])
const savedMap = ref({})
const loading = ref(false)
const saving = ref(false)
const siteFeatureStore = useSiteFeatureStore()

const dirtyCount = computed(
  () => rows.value.filter((r) => savedMap.value[r.key] !== r.enabled).length
)
const dirty = computed(() => dirtyCount.value > 0)

const syncRows = (list) => {
  const nextRows = (list || []).map((item) => ({ ...item, enabled: item.enabled !== false }))
  rows.value = nextRows
  savedMap.value = Object.fromEntries(nextRows.map((item) => [item.key, item.enabled]))
}

const load = async () => {
  loading.value = true
  try {
    const res = await defaultApi.apiAdminSiteFeaturesGet()
    if (res?.code === 0) {
      syncRows(res.data?.features)
      siteFeatureStore.applyFeatures(res.data?.features)
    } else {
      ElMessage.error(res?.msg || '加载失败')
    }
  } catch {
    ElMessage.error('加载失败')
  } finally {
    loading.value = false
  }
}

const resetChanges = () => {
  rows.value.forEach((item) => {
    item.enabled = savedMap.value[item.key] !== false
  })
}

const save = async () => {
  if (!dirty.value) return
  saving.value = true
  try {
    const features = Object.fromEntries(rows.value.map((item) => [item.key, item.enabled]))
    const res = await defaultApi.apiAdminSiteFeaturesPut({ features })
    if (res?.code === 0) {
      syncRows(res.data?.features)
      siteFeatureStore.applyFeatures(res.data?.features)
      ElMessage.success('保存成功，前台刷新后生效')
    } else {
      ElMessage.error(res?.msg || '保存失败')
    }
  } catch {
    ElMessage.error('保存失败')
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>

<style scoped>
.feature-admin {
  padding: 4px;
}

.page-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 16px;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 12px;
  min-width: 0;
}

.header-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 40px;
  height: 40px;
  flex-shrink: 0;
  border-radius: 12px;
  color: var(--el-color-primary);
  background: var(--el-color-primary-light-9);
}

.header-title {
  font-size: 18px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.header-subtitle {
  margin-top: 2px;
  font-size: 13px;
  color: var(--el-text-color-secondary);
}

.feature-card {
  border-radius: 14px;
}

.feature-card :deep(.el-card__body) {
  padding: 0;
}

.feature-row {
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 16px 20px;
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.feature-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 40px;
  height: 40px;
  flex-shrink: 0;
  border-radius: 12px;
  color: var(--el-color-primary);
  background: var(--el-color-primary-light-9);
  transition: all 0.2s ease;
}

.feature-icon.is-off {
  color: var(--el-text-color-secondary);
  background: var(--el-fill-color-light);
}

.feature-main {
  flex: 1;
  min-width: 0;
}

.feature-title-line {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
}

.feature-name {
  font-size: 15px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.feature-path {
  padding: 1px 6px;
  border-radius: 6px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
  background: var(--el-fill-color-light);
}

.feature-desc {
  margin-top: 4px;
  font-size: 13px;
  line-height: 1.5;
  color: var(--el-text-color-secondary);
}

.feature-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 14px 20px;
  background: var(--el-fill-color-lighter);
}

.footer-hint {
  font-size: 13px;
  color: var(--el-text-color-secondary);
}

.footer-hint.is-dirty {
  color: var(--el-color-warning);
}

.footer-actions {
  display: flex;
  gap: 8px;
}

.empty-wrap {
  padding: 24px 0;
}

@media (max-width: 640px) {
  .page-header {
    align-items: flex-start;
  }

  .feature-row {
    padding: 14px 16px;
  }

  .feature-footer {
    flex-direction: column;
    align-items: stretch;
    padding: 14px 16px;
  }

  .footer-actions {
    justify-content: flex-end;
  }
}
</style>
