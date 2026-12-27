<template>
  <SectionCard
    id="section-film"
    title="自我介绍影片"
    icon="VideoCamera"
    description="首屏自动播放的自我介绍影片：内容 JSON + 真实界面截图（上传到 COS）"
    :count="contentReady ? 1 : 0"
  >
    <template #actions>
      <el-button round type="primary" size="small" :icon="Check" :loading="saving" @click="save">
        保存影片配置
      </el-button>
    </template>

    <div v-loading="saving" class="film-admin">
      <div class="film-row">
        <span class="film-label">启用影片</span>
        <el-switch v-model="enabled" />
        <span class="film-tip">关闭后前台首屏不渲染影片（其余内容不受影响）</span>
      </div>

      <div class="film-block">
        <div class="block-head">
          <span class="block-title">影片内容（JSON）</span>
          <el-button round size="small" :icon="MagicStick" @click="formatJson">格式化</el-button>
        </div>
        <p class="block-desc">
          结构：<code>identity</code> 身份文案 / <code>stack</code> 技术背景 / <code>overview</code> 项目总览 /
          <code>projects</code> 项目详解 / <code>highlights</code> 核心亮点（items 与 details 对应）。保存前会校验 JSON 合法性。
        </p>
        <el-input
          v-model="contentText"
          type="textarea"
          :rows="24"
          resize="vertical"
          spellcheck="false"
          class="json-input"
        />
      </div>

      <div class="film-block">
        <div class="block-head">
          <span class="block-title">真实界面截图（COS）</span>
          <el-button round size="small" :icon="Plus" @click="addShot">添加截图</el-button>
        </div>
        <p class="block-desc">从左到右对应影片中「项目 04」的三联窗轮播；落库只存 COS key，前台读取时现签临时 URL。</p>
        <div v-if="shots.length" class="shot-list">
          <div v-for="(shot, idx) in shots" :key="idx" class="shot-item">
            <MediaUploader
              v-model="shot.url"
              media-type="image"
              key-prefix="about/film"
              :width="180"
              :height="102"
              placeholder="上传截图"
              :max-size="10"
              @change="(info) => (shot.key = info.key)"
            />
            <div class="shot-meta">
              <span class="shot-no">截图 0{{ idx + 1 }}</span>
              <el-input v-model="shot.caption" placeholder="图注，如 多供应商 · 模型映射与选路" maxlength="60" show-word-limit />
              <span class="shot-key" :title="shot.key">key：{{ shot.key || '（未上传）' }}</span>
              <div class="shot-ops">
                <el-button text :disabled="idx === 0" :icon="Top" @click="moveShot(idx, -1)" />
                <el-button text :disabled="idx === shots.length - 1" :icon="Bottom" @click="moveShot(idx, 1)" />
                <el-button text type="danger" :icon="Delete" @click="shots.splice(idx, 1)" />
              </div>
            </div>
          </div>
        </div>
        <el-empty v-else description="还没有截图" :image-size="70" />
      </div>
    </div>
  </SectionCard>
</template>

<script setup>
// 自我介绍影片配置：整段影片 JSON（后台存储，开源仓库不含个人信息）+ COS 截图
// Film config: JSON content stored in DB + screenshots stored as COS keys
import { ref, computed, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { Check, MagicStick, Plus, Delete, Top, Bottom } from '@element-plus/icons-vue'
import { defaultApi } from '@/api'
import SectionCard from './SectionCard.vue'
import MediaUploader from '@/components/common/MediaUploader.vue'

const props = defineProps({
  data: { type: Object, default: null }
})
const emit = defineEmits(['changed'])

const enabled = ref(true)
const contentText = ref('{}')
const shots = ref([])
const saving = ref(false)

const contentReady = computed(() => {
  try {
    const v = JSON.parse(contentText.value || '{}')
    return !!v && typeof v === 'object' && Object.keys(v).length > 0
  } catch {
    return false
  }
})

watch(
  () => props.data,
  (v) => {
    if (!v) return
    enabled.value = v.enabled !== false
    contentText.value = JSON.stringify(v.content || {}, null, 2)
    shots.value = (v.shots || []).map((s) => ({ key: s.key || '', url: s.url || '', caption: s.caption || '' }))
  },
  { immediate: true }
)

const addShot = () => shots.value.push({ key: '', url: '', caption: '' })

const moveShot = (idx, delta) => {
  const target = idx + delta
  if (target < 0 || target >= shots.value.length) return
  const next = [...shots.value]
  ;[next[idx], next[target]] = [next[target], next[idx]]
  shots.value = next
}

const formatJson = () => {
  try {
    contentText.value = JSON.stringify(JSON.parse(contentText.value), null, 2)
  } catch (e) {
    ElMessage.error('JSON 语法错误：' + e.message)
  }
}

const save = async () => {
  let parsed
  try {
    parsed = JSON.parse(contentText.value)
  } catch (e) {
    ElMessage.error('JSON 语法错误：' + e.message)
    return
  }
  if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
    ElMessage.warning('影片内容必须是一个 JSON 对象')
    return
  }
  const validShots = shots.value.filter((s) => s.key)
  if (validShots.length !== shots.value.length) {
    ElMessage.warning('存在未上传成功的截图，请补传或删除')
    return
  }
  saving.value = true
  try {
    const res = await defaultApi.apiAdminAboutFilmPut({
      enabled: enabled.value,
      content: parsed,
      shots: validShots.map((s) => ({ key: s.key, caption: s.caption || '' }))
    })
    if (res?.code === 0) {
      ElMessage.success('保存成功')
      emit('changed')
    } else {
      ElMessage.error(res?.msg || '保存失败')
    }
  } catch (e) {
    ElMessage.error('保存失败：' + (e?.body?.msg || e.message))
  } finally {
    saving.value = false
  }
}
</script>

<style lang="scss" scoped>
.film-admin {
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.film-row {
  display: flex;
  align-items: center;
  gap: 12px;

  .film-label {
    font-size: 13px;
    font-weight: 600;
    color: var(--el-text-color-primary);
  }

  .film-tip {
    font-size: 12px;
    color: var(--el-text-color-secondary);
  }
}

.film-block {
  display: flex;
  flex-direction: column;
  gap: 8px;

  .block-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
  }

  .block-title {
    font-size: 13px;
    font-weight: 600;
    color: var(--el-text-color-primary);
  }

  .block-desc {
    margin: 0;
    font-size: 12px;
    line-height: 1.6;
    color: var(--el-text-color-secondary);

    code {
      padding: 1px 4px;
      border-radius: 4px;
      background: var(--el-fill-color-light);
    }
  }
}

.json-input :deep(.el-textarea__inner) {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 12px;
  line-height: 1.55;
}

.shot-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.shot-item {
  display: flex;
  gap: 14px;
  padding: 12px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 12px;

  .shot-meta {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  .shot-no {
    font-size: 12px;
    font-weight: 600;
    color: var(--el-text-color-primary);
  }

  .shot-key {
    font-size: 11px;
    color: var(--el-text-color-secondary);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .shot-ops {
    display: flex;
    gap: 2px;
  }
}
</style>
