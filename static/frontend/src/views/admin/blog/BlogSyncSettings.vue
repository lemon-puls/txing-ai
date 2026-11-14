<template>
  <div class="sync-page">
    <header class="page-head">
      <div>
        <h1 class="page-title">同步平台</h1>
        <p class="page-desc">把文章推送到第三方平台，或从平台导入历史文章。凭据加密保存在服务器，不会回传明文。</p>
      </div>
      <div class="view-switch" role="tablist" aria-label="同步平台视图">
        <button
          type="button"
          role="tab"
          :aria-selected="activeTab === 'connect'"
          :class="{ 'is-active': activeTab === 'connect' }"
          @click="activeTab = 'connect'"
        >
          账号与导入
        </button>
        <button
          type="button"
          role="tab"
          :aria-selected="activeTab === 'data'"
          :class="{ 'is-active': activeTab === 'data' }"
          @click="activeTab = 'data'"
        >
          平台数据
        </button>
      </div>
    </header>

    <template v-if="activeTab === 'connect'">
      <el-empty v-if="!platforms.length" description="暂无可接入的平台" />

      <template v-for="platform in platforms" :key="platform.platform">
        <div class="connect-layout" :class="{ 'is-single': !platform.credentialSaved }">
        <!-- 账号卡：右侧竖排；未连接时直接给表单 -->
        <section class="panel account-panel">
          <div class="account-row">
            <span class="platform-badge" aria-hidden="true">{{ platformLogo(platform.platform) }}</span>
            <div class="account-info">
              <div class="account-name-line">
                <h2 class="account-name">{{ platformLabel(platform.platform) }}</h2>
                <span class="status-chip" :class="platform.credentialSaved ? 'is-on' : 'is-off'">
                  <i class="status-dot" aria-hidden="true"></i>
                  {{ platform.credentialSaved ? '已连接' : '未连接' }}
                </span>
              </div>
              <p v-if="platform.credentialSaved" class="account-meta">
                {{ platform.accountName || '账号已验证' }}
                <template v-if="platform.lastVerifiedAt"> · {{ formatDate(platform.lastVerifiedAt) }} 验证</template>
                · 凭据已加密保存
              </p>
              <p v-else class="account-meta">粘贴一次登录 Cookie 即可开始推送与导入</p>
            </div>
            <div class="account-actions">
              <template v-if="platform.credentialSaved">
                <el-button round size="small" :loading="verifying === platform.platform" @click="verify(platform)">
                  验证连接
                </el-button>
                <el-button round size="small" @click="toggleRebind(platform)">
                  {{ rebindOpen[platform.platform] ? '收起' : '重新绑定' }}
                </el-button>
                <el-button text size="small" type="danger" @click="removeCredential(platform)">断开</el-button>
              </template>
            </div>
          </div>

          <!-- 未连接，或已连接但主动展开「重新绑定」时才显示表单 -->
          <div v-if="!platform.credentialSaved || rebindOpen[platform.platform]" class="credential-box">
            <label class="field-label" for="sync-cookie">登录 Cookie</label>
            <el-input
              id="sync-cookie"
              v-model="credentialInputs[platform.platform]"
              type="textarea"
              :rows="3"
              :placeholder="cookiePlaceholder(platform.platform)"
              spellcheck="false"
              class="credential-input"
            />
            <div class="credential-foot">
              <el-button
                type="primary"
                round
                :loading="saving === platform.platform"
                :disabled="!credentialInputs[platform.platform]?.trim()"
                @click="saveCredential(platform)"
              >
                验证并保存
              </el-button>
              <details class="cookie-guide">
                <summary>如何获取 Cookie？</summary>
                <ol>
                  <li>浏览器登录 {{ platformLabel(platform.platform) }}，按 <kbd>F12</kbd> 打开开发者工具</li>
                  <li>切到 Network，任选一个 {{ platformHost(platform.platform) }} 请求</li>
                  <li>复制请求头里 <code>Cookie:</code> 后的整串内容，粘贴到上方</li>
                </ol>
                <p>Cookie 约 1~3 个月过期，失效后在此重新粘贴即可。</p>
              </details>
            </div>
          </div>

          <ul class="account-tips">
            <li><b>推送</b>：文章编辑器右侧「同步推送」→ 推送到平台草稿箱</li>
            <li><b>图片</b>：正文图与封面自动转存平台图床，不会因签名过期失效</li>
            <li><b>重推</b>：再次推送更新同一篇草稿，不产生重复文章</li>
            <li><b>导入</b>：右侧列表勾选或全量同步，已导入自动跳过</li>
          </ul>
        </section>

        <!-- 导入卡：主列，表格与操作聚在一起 -->
        <section v-if="platform.credentialSaved" class="panel import-panel">
          <!-- 每个平台独立维护导入列表/勾选/结果，避免互相串台 -->
          <template v-for="state in [importStateOf(platform)]" :key="platform.platform">
          <div class="panel-head">
            <div class="panel-head-main">
              <h3 class="panel-title">从{{ platformLabel(platform.platform) }}导入文章</h3>
              <p class="panel-sub">导入为本站草稿，正文图片保留平台地址；已导入过的自动跳过。</p>
            </div>
            <el-button round :loading="state.listing" @click="loadArticles(platform)">
              {{ state.items.length ? '刷新列表' : '获取文章列表' }}
            </el-button>
          </div>

          <template v-if="state.items.length">
            <div class="import-toolbar">
              <el-checkbox
                :model-value="allSelectedOf(state)"
                :indeterminate="someSelectedOf(state) && !allSelectedOf(state)"
                @change="(v) => toggleSelectAll(state, v)"
              >
                全选（{{ state.items.length }}）
              </el-checkbox>
              <span class="import-count">已选 {{ state.selectedIds.length }} 篇</span>
              <span class="import-spacer"></span>
              <el-button
                v-if="state.hasMore"
                round
                size="small"
                :loading="state.loadingMore"
                @click="loadMore(platform)"
              >
                加载更多
              </el-button>
              <el-button
                round
                size="small"
                :loading="state.importingAll"
                @click="importAll(platform)"
              >
                全量同步
              </el-button>
              <el-button
                type="primary"
                round
                size="small"
                :loading="state.importing"
                :disabled="!state.selectedIds.length"
                @click="importSelected(platform)"
              >
                同步选中 {{ state.selectedIds.length }} 篇
              </el-button>
            </div>

            <el-table :data="state.items" size="small" class="import-table">
              <el-table-column width="44">
                <template #default="{ row }">
                  <el-checkbox
                    :model-value="state.selectedIds.includes(row.id)"
                    :disabled="row.imported"
                    @change="(v) => toggleRow(state, row, v)"
                  />
                </template>
              </el-table-column>
              <el-table-column label="标题" min-width="260">
                <template #default="{ row }">
                  <div class="import-row-title">
                    <span :class="{ 'is-imported': row.imported }" :title="row.title">{{ row.title }}</span>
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
              <el-table-column label="操作" width="86">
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

            <div v-if="state.result" class="import-result">
              <p class="import-result-summary">
                本次导入 {{ state.result.imported }} 篇 · 跳过 {{ state.result.skipped }} 篇 · 失败 {{ state.result.failed }} 篇
              </p>
              <p v-for="item in failedItemsOf(state)" :key="item.id" class="import-failed">
                {{ item.title || item.id }}：{{ item.reason }}
              </p>
            </div>
          </template>

          <div v-else class="import-empty">
            <p>点击「获取文章列表」，勾选要导入的文章，或直接全量同步。</p>
          </div>
          </template>
        </section>
        </div>
      </template>
    </template>

    <PlatformDashboardPanel v-else :platforms="platforms" />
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
const PLATFORM_LABELS = { juejin: '稀土掘金', csdn: 'CSDN' }
const PLATFORM_LOGOS = { juejin: '稀土', csdn: 'CSDN' }
const PLATFORM_HOSTS = { juejin: 'api.juejin.cn', csdn: 'blog.csdn.net' }

const platformHost = (p) => PLATFORM_HOSTS[p] || '平台站点' 

const activeTab = ref('connect')
// 已连接时凭据表单默认收起，按平台记录展开状态
const rebindOpen = reactive({})
const platforms = ref([])
const credentialInputs = reactive({})
const saving = ref('')
const verifying = ref('')

const platformLabel = (p) => PLATFORM_LABELS[p] || p

function toggleRebind(platform) {
  rebindOpen[platform.platform] = !rebindOpen[platform.platform]
}
const platformLogo = (p) => PLATFORM_LOGOS[p] || p.slice(0, 2).toUpperCase()

function cookiePlaceholder(platform) {
  if (platform === 'juejin') return 'sessionid_us=...; uuid_tt_dd=...; ...（整串 Cookie）'
  if (platform === 'csdn') return 'UserName=xxx; UserToken=xxx; ...（整串 Cookie）'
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

// ---- 反向导入：每个平台独立状态（列表/勾选/结果），避免串台 ----
const importStates = reactive({})

function importStateOf(platform) {
  const key = platform.platform
  if (!importStates[key]) {
    importStates[key] = {
      items: [],
      cursor: '',
      hasMore: false,
      selectedIds: [],
      listing: false,
      loadingMore: false,
      importing: false,
      importingAll: false,
      result: null
    }
  }
  return importStates[key]
}

const failedItemsOf = (state) => (state.result?.items || []).filter((i) => i.status === 'failed')
const allSelectedOf = (state) =>
  state.items.length > 0 &&
  state.selectedIds.length === state.items.filter((i) => !i.imported).length
const someSelectedOf = (state) => state.selectedIds.length > 0

async function loadArticles(platform, { append = false, keepResult = false } = {}) {
  const state = importStateOf(platform)
  if (append) {
    state.loadingMore = true
  } else {
    state.listing = true
    state.cursor = ''
    state.selectedIds = []
    if (!keepResult) state.result = null
  }
  try {
    const res = await blogApi.syncPlatformArticles(platform.platform, {
      cursor: append ? state.cursor : '',
      limit: 20
    })
    if (res.code === 0) {
      const items = res.data?.items || []
      state.items = append ? [...state.items, ...items] : items
      state.cursor = res.data?.cursor || ''
      state.hasMore = Boolean(res.data?.hasMore)
    } else {
      ElMessage.error(res.msg || '获取文章列表失败')
    }
  } catch {
    ElMessage.error('获取文章列表失败')
  } finally {
    state.listing = false
    state.loadingMore = false
  }
}

function loadMore(platform) {
  return loadArticles(platform, { append: true })
}

function toggleRow(state, row, checked) {
  if (row.imported) return
  if (checked) {
    if (!state.selectedIds.includes(row.id)) state.selectedIds.push(row.id)
  } else {
    state.selectedIds = state.selectedIds.filter((id) => id !== row.id)
  }
}

function toggleSelectAll(state, checked) {
  state.selectedIds = checked
    ? state.items.filter((i) => !i.imported).map((i) => i.id)
    : []
}

function openArticle(id) {
  router.push(`/admin/blog/editor/${id}`)
}

function openPlatform(row) {
  if (row.url) window.open(row.url, '_blank', 'noopener')
}

async function importSelected(platform) {
  const state = importStateOf(platform)
  if (!state.selectedIds.length) return
  await runImport(platform, { articleIds: [...state.selectedIds], all: false }, 'importing')
}

async function importAll(platform) {
  await runImport(platform, { all: true }, 'importingAll')
}

async function runImport(platform, payload, mode) {
  const state = importStateOf(platform)
  if (state.importing || state.importingAll) return
  if (mode === 'importingAll') state.importingAll = true
  else state.importing = true
  state.result = null
  try {
    const res = await blogApi.syncImportArticles(platform.platform, payload)
    if (res.code === 0) {
      const result = res.data || { imported: 0, skipped: 0, failed: 0, items: [] }
      state.selectedIds = []
      await loadArticles(platform, { keepResult: true })
      state.result = result
      ElMessage.success(
        `导入完成：新增 ${result.imported} 篇，跳过 ${result.skipped} 篇${result.failed ? `，失败 ${result.failed} 篇` : ''}`
      )
    } else {
      ElMessage.error(res.msg || '导入失败')
    }
  } catch {
    ElMessage.error('导入失败，请重试')
  } finally {
    state.importing = false
    state.importingAll = false
  }
}

onMounted(loadPlatforms)
</script>

<style scoped>
.sync-page {
  /* 占满后台内容区（老板要求），不再锁 1180px 留出右侧空白 */
  width: 100%;
  padding-bottom: 24px;
}

.page-head {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 20px;
  flex-wrap: wrap;
  margin-bottom: 20px;
}

.page-title {
  margin: 0 0 6px;
  font-size: 22px;
  font-weight: 700;
  letter-spacing: -0.01em;
  color: var(--el-text-color-primary);
}

.page-desc {
  margin: 0;
  font-size: 13px;
  line-height: 1.6;
  color: var(--el-text-color-secondary);
}

/* 视图切换：分段胶囊，替代默认下划线 Tab */
.view-switch {
  display: inline-flex;
  padding: 3px;
  border-radius: 999px;
  background: var(--el-fill-color-light);
}

.view-switch button {
  border: none;
  background: transparent;
  padding: 7px 18px;
  border-radius: 999px;
  font-size: 13px;
  color: var(--el-text-color-regular);
  cursor: pointer;
  transition: background-color 0.2s ease, color 0.2s ease, box-shadow 0.2s ease;
}

.view-switch button:hover {
  color: var(--el-color-primary);
}

.view-switch button.is-active {
  background: var(--el-bg-color);
  color: var(--el-color-primary);
  font-weight: 600;
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.08);
}

/* 面板：统一圆角与阴影，替代 EP 默认卡片边框感 */
.panel {
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 16px;
  background: var(--el-bg-color);
  padding: 20px 22px;
  margin-bottom: 16px;
}

/* 宽屏：导入区占主列，账号卡固定右栏，避免全宽长条 */
.connect-layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 340px;
  grid-template-areas: 'import account';
  gap: 16px;
  align-items: start;
}

.account-panel {
  grid-area: account;
  position: sticky;
  top: 16px;
}

.import-panel {
  grid-area: import;
}

.connect-layout.is-single {
  grid-template-columns: minmax(0, 1fr);
  grid-template-areas: 'account';
}

.account-row {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 14px;
}

.platform-badge {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 48px;
  height: 48px;
  flex: none;
  border-radius: 14px;
  background: linear-gradient(135deg, #4f8cff, #2f6bff);
  color: #fff;
  font-size: 13px;
  font-weight: 600;
  letter-spacing: 0.02em;
}

.account-info {
  flex: 1;
  min-width: 220px;
}

.account-name-line {
  display: flex;
  align-items: center;
  gap: 10px;
}

.account-name {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.status-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 2px 9px;
  border-radius: 999px;
  font-size: 11.5px;
  line-height: 18px;
}

.status-chip.is-on {
  color: var(--el-color-success);
  background: color-mix(in srgb, var(--el-color-success) 12%, transparent);
}

.status-chip.is-off {
  color: var(--el-text-color-secondary);
  background: var(--el-fill-color-light);
}

.status-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: currentColor;
}

.account-meta {
  margin: 5px 0 0;
  font-size: 12.5px;
  color: var(--el-text-color-secondary);
}

.account-actions {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 8px;
  width: 100%;
}

.account-actions .el-button {
  margin-left: 0;
}

.account-actions .el-button--text {
  grid-column: 1 / -1;
  justify-self: start;
}


.account-tips {
  margin: 16px 0 0;
  padding: 14px 0 0;
  border-top: 1px dashed var(--el-border-color-lighter);
  list-style: none;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.account-tips li {
  position: relative;
  padding-left: 12px;
  font-size: 12px;
  line-height: 1.65;
  color: var(--el-text-color-secondary);
}

.account-tips li::before {
  content: '';
  position: absolute;
  left: 0;
  top: 7px;
  width: 4px;
  height: 4px;
  border-radius: 50%;
  background: color-mix(in srgb, var(--el-color-primary) 60%, transparent);
}

.account-tips b {
  color: var(--el-text-color-regular);
  font-weight: 600;
}

/* ---- 凭据表单 ---- */
.credential-box {
  margin-top: 18px;
  padding-top: 18px;
  border-top: 1px dashed var(--el-border-color-lighter);
}

.field-label {
  display: block;
  margin-bottom: 8px;
  font-size: 12.5px;
  font-weight: 600;
  color: var(--el-text-color-regular);
}

.credential-input :deep(.el-textarea__inner) {
  border-radius: 10px;
  font-family: 'JetBrains Mono', Consolas, monospace;
  font-size: 12px;
}

.credential-foot {
  display: flex;
  align-items: flex-start;
  gap: 18px;
  flex-wrap: wrap;
  margin-top: 12px;
}

.cookie-guide {
  flex: 1;
  min-width: 260px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.cookie-guide summary {
  cursor: pointer;
  color: var(--el-color-primary);
  font-size: 12.5px;
  list-style: none;
}

.cookie-guide summary::-webkit-details-marker {
  display: none;
}

.cookie-guide summary::before {
  content: '？';
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 16px;
  height: 16px;
  margin-right: 6px;
  border-radius: 50%;
  background: color-mix(in srgb, var(--el-color-primary) 12%, transparent);
  font-size: 11px;
}

.cookie-guide ol {
  margin: 10px 0 6px;
  padding-left: 18px;
  line-height: 1.9;
}

.cookie-guide code {
  padding: 1px 5px;
  border-radius: 5px;
  background: var(--el-fill-color-light);
  font-family: 'JetBrains Mono', Consolas, monospace;
}

.cookie-guide kbd {
  padding: 1px 5px;
  border: 1px solid var(--el-border-color);
  border-radius: 5px;
  font-size: 11px;
}

.cookie-guide p {
  margin: 4px 0 0;
  color: var(--el-text-color-placeholder);
}

/* ---- 导入卡 ---- */
.panel-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
  margin-bottom: 14px;
}

.panel-title {
  margin: 0;
  font-size: 15px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.panel-sub {
  margin: 5px 0 0;
  font-size: 12.5px;
  line-height: 1.6;
  color: var(--el-text-color-secondary);
}

.import-toolbar {
  display: flex;
  align-items: center;
  gap: 14px;
  flex-wrap: wrap;
  padding: 10px 14px;
  margin-bottom: 4px;
  border-radius: 12px;
  background: var(--el-fill-color-lighter);
}

.import-count {
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.import-spacer {
  flex: 1;
}

.import-table {
  margin-top: 6px;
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

.import-empty {
  padding: 26px 16px;
  border: 1px dashed var(--el-border-color-lighter);
  border-radius: 12px;
  text-align: center;
}

.import-empty p {
  margin: 0;
  font-size: 12.5px;
  color: var(--el-text-color-secondary);
}

.import-result {
  margin-top: 12px;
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

@media (max-width: 1100px) {
  .connect-layout {
    grid-template-columns: minmax(0, 1fr);
    grid-template-areas: 'account' 'import';
  }
  .account-panel {
    position: static;
  }
  .account-actions {
    grid-template-columns: auto auto auto;
    justify-content: flex-start;
    width: auto;
  }
  .account-actions .el-button--text {
    grid-column: auto;
  }
}

@media (max-width: 720px) {
  .account-row {
    flex-direction: row;
    flex-wrap: wrap;
    align-items: center;
  }
  .account-actions {
    grid-template-columns: 1fr 1fr;
    width: 100%;
  }
}
</style>
