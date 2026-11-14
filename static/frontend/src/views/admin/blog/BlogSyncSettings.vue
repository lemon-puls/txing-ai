<template>
  <div class="sync-settings">
    <div class="sync-head">
      <h2 class="sync-title">同步平台</h2>
      <p class="sync-desc">推送、导入与平台数据看板。凭据加密保存在本服务器，不会回传明文。</p>
    </div>

    <el-tabs v-model="activeTab" class="sync-tabs">
      <el-tab-pane label="连接与导入" name="connect">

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

      <!-- 反向导入：列出平台账号文章，勾选或全量导入；已导入的自动跳过 -->
      <div v-if="platform.credentialSaved" class="import-section">
        <div class="import-head">
          <div>
            <div class="import-title">从{{ platformLabel(platform.platform) }}导入文章</div>
            <div class="import-desc">导入为本站草稿，正文与封面保留平台图片地址；已导入过的文章自动跳过。</div>
          </div>
          <el-button
            round
            :loading="listing === platform.platform"
            @click="loadArticles(platform)"
          >
            {{ articleItems.length ? '刷新列表' : '获取我的文章列表' }}
          </el-button>
        </div>

        <template v-if="articleItems.length">
          <div class="import-toolbar">
            <el-checkbox
              :model-value="allSelected"
              :indeterminate="someSelected && !allSelected"
              @change="toggleSelectAll"
            >
              全选（{{ articleItems.length }}）
            </el-checkbox>
            <span class="import-count">已选 {{ selectedIds.length }} 篇</span>
          </div>
          <el-table :data="articleItems" size="small" class="import-table" @selection-change="onSelectionChange">
            <el-table-column width="44">
              <template #default="{ row }">
                <el-checkbox
                  :model-value="selectedIds.includes(row.id)"
                  :disabled="row.imported"
                  @change="(v) => toggleRow(row, v)"
                />
              </template>
            </el-table-column>
            <el-table-column label="标题" min-width="240">
              <template #default="{ row }">
                <div class="import-row-title">
                  <span :class="{ 'is-imported': row.imported }">{{ row.title }}</span>
                  <el-tag v-if="row.imported" size="small" type="success" effect="plain" round>已导入</el-tag>
                </div>
              </template>
            </el-table-column>
            <el-table-column label="发布" width="110">
              <template #default="{ row }">{{ formatDate(row.publishedAt) || '—' }}</template>
            </el-table-column>
            <el-table-column label="阅读" width="80">
              <template #default="{ row }">{{ row.views ?? 0 }}</template>
            </el-table-column>
            <el-table-column label="操作" width="96">
              <template #default="{ row }">
                <el-link
                  v-if="row.imported && row.articleId"
                  type="primary"
                  underline="never"
                  @click="openArticle(row.articleId)"
                >
                  去编辑
                </el-link>
                <el-link v-else type="primary" underline="never" @click="openPlatform(row)">原文</el-link>
              </template>
            </el-table-column>
          </el-table>
          <div class="import-actions">
            <el-button
              v-if="hasMore"
              round
              :loading="loadingMore === platform.platform"
              @click="loadMore(platform)"
            >
              加载更多
            </el-button>
            <el-button
              type="primary"
              round
              :loading="importing === platform.platform"
              :disabled="!selectedIds.length"
              @click="importSelected(platform)"
            >
              同步选中 {{ selectedIds.length }} 篇
            </el-button>
            <el-button
              round
              :loading="importingAll === platform.platform"
              @click="importAll(platform)"
            >
              全量同步（跳过已存在）
            </el-button>
          </div>
          <div v-if="importResult" class="import-result">
            <p class="import-result-summary">
              本次导入 {{ importResult.imported }} 篇 · 跳过 {{ importResult.skipped }} 篇 · 失败 {{ importResult.failed }} 篇
            </p>
            <p v-for="item in failedItems" :key="item.id" class="import-failed">
              {{ item.title || item.id }}：{{ item.reason }}
            </p>
          </div>
        </template>
      </div>
    </el-card>
      </el-tab-pane>

      <el-tab-pane label="平台数据" name="data">
        <PlatformDashboardPanel :platforms="platforms" />
      </el-tab-pane>
    </el-tabs>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useRouter } from 'vue-router'
import PlatformDashboardPanel from './PlatformDashboardPanel.vue'
import blogApi from '@/api/blog'

const router = useRouter()

// 平台展示信息（新平台接入时在两个 map 里补一行即可）
const PLATFORM_LABELS = { juejin: '稀土掘金' }
const PLATFORM_LOGOS = { juejin: '稀土' }

const activeTab = ref('connect')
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

// ---- 反向导入：列出平台文章 / 勾选 / 全量 ----
const articleItems = ref([])
const articleCursor = ref('')
const hasMore = ref(false)
const selectedIds = ref([])
const listing = ref('')
const loadingMore = ref('')
const importing = ref('')
const importingAll = ref('')
const importResult = ref(null)
const failedItems = computed(() => (importResult.value?.items || []).filter((i) => i.status === 'failed'))
const allSelected = computed(() => articleItems.value.length > 0 && selectedIds.value.length === articleItems.value.filter((i) => !i.imported).length)
const someSelected = computed(() => selectedIds.value.length > 0)

async function loadArticles(platform, { append = false, keepResult = false } = {}) {
  if (append) loadingMore.value = platform.platform
  else {
    listing.value = platform.platform
    articleCursor.value = ''
    selectedIds.value = []
    if (!keepResult) importResult.value = null
  }
  try {
    const res = await blogApi.syncPlatformArticles(platform.platform, {
      cursor: append ? articleCursor.value : '',
      limit: 20
    })
    if (res.code === 0) {
      const items = res.data?.items || []
      articleItems.value = append ? [...articleItems.value, ...items] : items
      articleCursor.value = res.data?.cursor || ''
      hasMore.value = Boolean(res.data?.hasMore)
    } else {
      ElMessage.error(res.msg || '获取文章列表失败')
    }
  } catch {
    ElMessage.error('获取文章列表失败')
  } finally {
    listing.value = ''
    loadingMore.value = ''
  }
}

function loadMore(platform) {
  return loadArticles(platform, { append: true })
}

function toggleRow(row, checked) {
  if (row.imported) return
  if (checked) {
    if (!selectedIds.value.includes(row.id)) selectedIds.value.push(row.id)
  } else {
    selectedIds.value = selectedIds.value.filter((id) => id !== row.id)
  }
}

function toggleSelectAll(checked) {
  selectedIds.value = checked
    ? articleItems.value.filter((i) => !i.imported).map((i) => i.id)
    : []
}

// el-table 的 selection-change 用不到（勾选由行内 checkbox 控制）
function onSelectionChange() {}

function openArticle(id) {
  router.push(`/admin/blog/editor/${id}`)
}

function openPlatform(row) {
  if (row.url) window.open(row.url, '_blank', 'noopener')
}

async function importSelected(platform) {
  if (!selectedIds.value.length) return
  await runImport(platform, { articleIds: [...selectedIds.value], all: false }, 'importing')
}

async function importAll(platform) {
  await runImport(platform, { all: true }, 'importingAll')
}

async function runImport(platform, payload, loadingKey) {
  if (importing.value || importingAll.value) return
  if (loadingKey === 'importingAll') importingAll.value = platform.platform
  else importing.value = platform.platform
  importResult.value = null
  try {
    const res = await blogApi.syncImportArticles(platform.platform, payload)
    if (res.code === 0) {
      const result = res.data || { imported: 0, skipped: 0, failed: 0, items: [] }
      selectedIds.value = []
      // 重新拉列表刷新「已导入」标记；loadArticles 会清空结果，重新赋回
      await loadArticles(platform, { keepResult: true })
      importResult.value = result
      ElMessage.success(`导入完成：新增 ${result.imported} 篇，跳过 ${result.skipped} 篇${result.failed ? `，失败 ${result.failed} 篇` : ''}`)
    } else {
      ElMessage.error(res.msg || '导入失败')
    }
  } catch {
    ElMessage.error('导入失败，请重试')
  } finally {
    importing.value = ''
    importingAll.value = ''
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

/* ---- 反向导入面板 ---- */
.import-section {
  margin-top: 16px;
  padding-top: 16px;
  border-top: 1px solid var(--el-border-color-lighter);
}

.import-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
}

.import-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.import-desc {
  margin-top: 4px;
  font-size: 12px;
  line-height: 1.6;
  color: var(--el-text-color-secondary);
}

.import-toolbar {
  display: flex;
  align-items: center;
  gap: 16px;
  margin: 12px 0 4px;
}

.import-count {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.import-table {
  margin-top: 4px;
}

.import-row-title {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}

.import-row-title span {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.import-row-title .is-imported {
  color: var(--el-text-color-secondary);
}

.import-actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  margin-top: 12px;
}

.import-result {
  margin-top: 10px;
  padding: 10px 14px;
  border-radius: 10px;
  background: var(--el-fill-color-lighter);
}

.import-result-summary {
  margin: 0;
  font-size: 12.5px;
  color: var(--el-text-color-secondary);
}

.import-failed {
  margin: 6px 0 0;
  font-size: 12px;
  line-height: 1.5;
  color: var(--el-color-danger);
}
</style>
