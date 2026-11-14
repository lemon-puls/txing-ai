<template>
  <div class="sync-settings">
    <div class="sync-head">
      <h2 class="sync-title">同步平台</h2>
      <p class="sync-desc">把博客文章一键推送到第三方平台的草稿箱，在你确认后再发布。凭据加密保存在本服务器，不会回传明文。</p>
    </div>

    <!-- 平台卡片：v-for 适配器注册表，新增平台无需改页面 -->
    <el-card v-for="platform in platforms" :key="platform.platform" class="platform-card" shadow="never">
      <div class="platform-head">
        <div class="platform-name">
          <span class="platform-logo">{{ platformLogo(platform.platform) }}</span>
          <div>
            <div class="platform-title">{{ platformLabel(platform.platform) }}</div>
            <div class="platform-status" :class="platform.credentialSaved ? 'is-ok' : 'is-empty'">
              <template v-if="platform.credentialSaved">
                已连接{{ platform.accountName ? `：${platform.accountName}` : '' }}
                <span v-if="platform.lastVerifiedAt" class="verified-at">
                  （{{ formatDate(platform.lastVerifiedAt) }} 验证）
                </span>
              </template>
              <template v-else>未连接</template>
            </div>
          </div>
        </div>
        <div class="platform-actions">
          <el-button v-if="platform.credentialSaved" round :loading="verifying === platform.platform" @click="verify(platform)">
            验证连接
          </el-button>
          <el-button v-if="platform.credentialSaved" round type="danger" plain @click="removeCredential(platform)">
            断开
          </el-button>
        </div>
      </div>

      <el-form label-position="top" class="credential-form">
        <el-form-item :label="platform.credentialSaved ? '更换凭据（重新粘贴 Cookie）' : '粘贴登录 Cookie'">
          <el-input
            v-model="credentialInputs[platform.platform]"
            type="textarea"
            :rows="4"
            :placeholder="cookiePlaceholder(platform.platform)"
            spellcheck="false"
          />
          <div class="credential-hint">
            获取方式：浏览器登录 {{ platformLabel(platform.platform) }} → F12 打开开发者工具 → Network → 任选一个
            api.juejin.cn 请求 → 复制请求头里 <code>Cookie:</code> 后的整串内容粘贴到上面。
            Cookie 过期（约 1~3 个月）时在此重新粘贴即可。
          </div>
        </el-form-item>
        <el-button
          type="primary"
          round
          :loading="saving === platform.platform"
          :disabled="!credentialInputs[platform.platform]?.trim()"
          @click="saveCredential(platform)"
        >
          验证并保存
        </el-button>
      </el-form>

      <div class="platform-notes">
        <p>推送方式：文章编辑页 → 右侧「同步推送」→ 一键推送到平台草稿箱，重复推送更新同一篇草稿。</p>
        <p>图片处理：正文图片与封面会自动转存到平台图床，避免本站签名链接过期后图挂。</p>
      </div>
    </el-card>
  </div>
</template>

<script setup>
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import blogApi from '@/api/blog'

// 平台展示信息（新平台接入时在两个 map 里补一行即可）
const PLATFORM_LABELS = { juejin: '稀土掘金' }
const PLATFORM_LOGOS = { juejin: '稀土' }

const platforms = ref([])
const credentialInputs = reactive({})
const saving = ref('')
const verifying = ref('')

const platformLabel = (p) => PLATFORM_LABELS[p] || p
const platformLogo = (p) => PLATFORM_LOGOS[p] || p.slice(0, 2).toUpperCase()

function cookiePlaceholder(platform) {
  if (platform === 'juejin') return 'sessionid_us=...; uuid_tt_dd=...; ...（整串 Cookie）'
  return '整串 Cookie 或凭据'
}

function formatDate(value) {
  if (!value) return ''
  const d = new Date(value)
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`
}

async function loadPlatforms() {
  try {
    const res = await blogApi.syncPlatforms()
    if (res.code === 0) platforms.value = res.data || []
    else ElMessage.error(res.msg || '加载平台列表失败')
  } catch {
    ElMessage.error('加载平台列表失败')
  }
}

async function saveCredential(platform) {
  saving.value = platform.platform
  try {
    const res = await blogApi.saveSyncCredential(platform.platform, credentialInputs[platform.platform].trim())
    if (res.code === 0) {
      const idx = platforms.value.findIndex((p) => p.platform === platform.platform)
      if (idx >= 0) platforms.value[idx] = { ...platforms.value[idx], ...res.data, credentialSaved: true }
      credentialInputs[platform.platform] = ''
      ElMessage.success(`已连接${res.data?.accountName ? `：${res.data.accountName}` : ''}`)
    } else {
      ElMessage.error(res.msg || '验证失败，请检查 Cookie')
    }
  } catch {
    ElMessage.error('验证失败，请检查 Cookie')
  } finally {
    saving.value = ''
  }
}

async function verify(platform) {
  verifying.value = platform.platform
  try {
    const res = await blogApi.verifySyncCredential(platform.platform)
    if (res.code === 0) {
      ElMessage.success(`连接正常${res.data?.name ? `：${res.data.name}` : ''}`)
    } else {
      ElMessage.error(res.msg || '连接已失效，请重新粘贴 Cookie')
    }
  } catch {
    ElMessage.error('连接已失效，请重新粘贴 Cookie')
  } finally {
    verifying.value = ''
  }
}

async function removeCredential(platform) {
  try {
    await ElMessageBox.confirm(
      '断开后将删除本机保存的 Cookie，文章的推送记录会保留（重新连接后可继续更新原草稿）。确定断开？',
      `断开 ${platformLabel(platform.platform)}`,
      { confirmButtonText: '断开', cancelButtonText: '取消', type: 'warning' }
    )
  } catch {
    return
  }
  try {
    const res = await blogApi.deleteSyncCredential(platform.platform)
    if (res.code === 0) {
      await loadPlatforms()
      ElMessage.success('已断开')
    } else {
      ElMessage.error(res.msg || '操作失败')
    }
  } catch {
    ElMessage.error('操作失败')
  }
}

onMounted(loadPlatforms)
</script>

<style scoped>
.sync-settings {
  max-width: 860px;
}

.sync-head {
  margin-bottom: 20px;
}

.sync-title {
  margin: 0 0 6px;
  font-size: 20px;
  font-weight: 650;
}

.sync-desc {
  margin: 0;
  font-size: 13px;
  line-height: 1.6;
  color: var(--el-text-color-secondary);
}

.platform-card {
  border-radius: 16px;
  margin-bottom: 16px;
}

.platform-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
}

.platform-name {
  display: flex;
  align-items: center;
  gap: 12px;
}

.platform-logo {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 44px;
  height: 44px;
  border-radius: 12px;
  background: var(--el-color-primary);
  color: #fff;
  font-size: 14px;
  font-weight: 600;
}

.platform-title {
  font-size: 15px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.platform-status {
  margin-top: 2px;
  font-size: 12.5px;
}

.platform-status.is-ok {
  color: var(--el-color-success);
}

.platform-status.is-empty {
  color: var(--el-text-color-placeholder);
}

.verified-at {
  color: var(--el-text-color-placeholder);
}

.platform-actions {
  display: flex;
  gap: 8px;
}

.credential-form {
  margin-top: 14px;
}

.credential-hint {
  margin-top: 6px;
  font-size: 12px;
  line-height: 1.6;
  color: var(--el-text-color-secondary);
}

.credential-hint code {
  padding: 1px 6px;
  border-radius: 6px;
  background: var(--el-fill-color-light);
  font-family: 'JetBrains Mono', Consolas, monospace;
}

.platform-notes {
  margin-top: 12px;
  padding: 10px 14px;
  border-radius: 10px;
  background: var(--el-fill-color-lighter);
}

.platform-notes p {
  margin: 2px 0;
  font-size: 12px;
  line-height: 1.6;
  color: var(--el-text-color-secondary);
}
</style>
