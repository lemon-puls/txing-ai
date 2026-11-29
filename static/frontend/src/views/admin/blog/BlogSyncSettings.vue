<template>
  <div class="sync-page">
    <header class="page-head">
      <div>
        <h1 class="page-title">同步平台</h1>
        <p class="page-desc">把文章推送到第三方平台，或从平台导入历史文章。凭据加密保存在服务器，不会回传明文。</p>
      </div>
      <div class="page-head-actions">
        <el-button round size="small" @click="openAgentTokens">浏览器扩展 · 自动续期</el-button>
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
      </div>
    </header>

    <template v-if="activeTab === 'connect'">
      <el-empty v-if="!platforms.length" description="暂无可接入的平台" />

      <template v-else>
        <!-- 顶部平台切换：一次只显示一个平台 -->
        <div class="platform-switcher" role="tablist" aria-label="选择平台">
          <button
            v-for="p in platforms"
            :key="p.platform"
            type="button"
            role="tab"
            class="platform-switch-btn"
            :class="{ 'is-active': activePlatformKey === p.platform }"
            :aria-selected="activePlatformKey === p.platform ? 'true' : 'false'"
            @click="switchPlatform(p.platform)"
          >
            <img :src="platformLogo(p.platform)" :alt="platformLabel(p.platform)" class="platform-switch-logo" />
            <span class="platform-switch-name">{{ platformLabel(p.platform) }}</span>
            <span class="platform-switch-dot" :class="{ 'is-on': p.credentialSaved }" aria-hidden="true"></span>
          </button>
        </div>

        <template v-if="activePlatform">
          <!-- 账号卡（上） -->
          <section class="panel account-panel">
            <div class="account-row">
              <img :src="platformLogo(activePlatform.platform)" :alt="platformLabel(activePlatform.platform)" class="platform-badge-img" />
              <div class="account-info">
                <div class="account-name-line">
                  <h2 class="account-name">{{ platformLabel(activePlatform.platform) }}</h2>
                  <span class="status-chip" :class="activePlatform.credentialSaved ? 'is-on' : 'is-off'">
                    <i class="status-dot" aria-hidden="true"></i>
                    {{ activePlatform.credentialSaved ? '已连接' : '未连接' }}
                  </span>
                </div>
                <p v-if="activePlatform.credentialSaved" class="account-meta">
                  {{ activePlatform.accountName || '账号已验证' }}
                  <template v-if="activePlatform.lastVerifiedAt"> · {{ formatDate(activePlatform.lastVerifiedAt) }} 验证</template>
                  · 凭据已加密保存
                </p>
                <p v-else class="account-meta">粘贴一次登录 Cookie 即可开始推送与导入</p>
              </div>
              <div v-if="activePlatform.credentialSaved" class="account-actions">
                <el-button round size="small" :loading="verifying === activePlatform.platform" @click="verify(activePlatform)">
                  验证连接
                </el-button>
                <el-button round size="small" @click="toggleRebind(activePlatform)">
                  {{ rebindOpen[activePlatform.platform] ? '收起' : '重新绑定' }}
                </el-button>
                <el-button text size="small" type="danger" @click="removeCredential(activePlatform)">断开</el-button>
              </div>
            </div>

            <div v-if="!activePlatform.credentialSaved || rebindOpen[activePlatform.platform]" class="credential-box">
              <label class="field-label" for="sync-cookie">登录 Cookie</label>
              <el-input
                id="sync-cookie"
                v-model="credentialInputs[activePlatform.platform]"
                type="textarea"
                :rows="3"
                :placeholder="cookiePlaceholder(activePlatform.platform)"
                spellcheck="false"
                class="credential-input"
              />
              <div class="credential-foot">
                <el-button
                  type="primary"
                  round
                  :loading="saving === activePlatform.platform"
                  :disabled="!credentialInputs[activePlatform.platform]?.trim()"
                  @click="saveCredential(activePlatform)"
                >
                  验证并保存
                </el-button>
                <details class="cookie-guide">
                  <summary>如何获取 Cookie？</summary>
                  <ol>
                    <li>浏览器登录 {{ platformLabel(activePlatform.platform) }}，按 <kbd>F12</kbd> 打开开发者工具</li>
                    <li>切到 Network，任选一个 {{ platformHost(activePlatform.platform) }} 请求</li>
                    <li>复制请求头里 <code>Cookie:</code> 后的整串内容，粘贴到上方</li>
                  </ol>
                  <p>Cookie 会过期，失效后在此重新粘贴即可。</p>
                </details>
              </div>
            </div>

            <p v-if="activePlatform.credentialSaved && activePlatform.lastVerifyError" class="account-error">
              ⚠ 凭据校验失败：{{ activePlatform.lastVerifyError }}
            </p>

            <div v-if="activePlatform.credentialSaved" class="agent-block">
              <div class="agent-block-head">
                <div>
                  <div class="agent-title">自动续期（浏览器扩展）</div>
                  <p class="agent-desc">
                    在本地浏览器安装扩展后，登录 CSDN/掘金的 Cookie 变化时会自动加密同步到这台服务器，无需手动粘贴。
                    <template v-if="activePlatform.lastAgentSyncAt">
                      最近自动同步：{{ formatDate(activePlatform.lastAgentSyncAt) }}。
                    </template>
                  </p>
                </div>
                <el-button round size="small" @click="openAgentTokens">扩展接入</el-button>
              </div>
            </div>

            <p v-if="activePlatform.credentialSaved" class="account-tips-hint">
              推送：文章编辑器右侧「同步推送」；图片自动转存；重复推送更新同一篇，不产生重复文章。
            </p>
          </section>

          <!-- 导入：默认只显示按钮，点击后展开卡片（上下布局） -->
          <section v-if="activePlatform.credentialSaved" class="panel import-panel">
            <template v-for="state in [importStateOf(activePlatform)]" :key="activePlatform.platform">
              <div v-if="!state.open" class="import-collapsed">
                <div class="import-collapsed-text">
                  <h3 class="panel-title">从{{ platformLabel(activePlatform.platform) }}导入文章</h3>
                  <p class="panel-sub">把平台上的历史文章导入为本站草稿。</p>
                </div>
                <el-button type="primary" round @click="openImportPanel(activePlatform)">导入文章</el-button>
              </div>

              <template v-else>
                <div class="panel-head">
                  <div class="panel-head-main">
                    <h3 class="panel-title">从{{ platformLabel(activePlatform.platform) }}导入文章</h3>
                    <p class="panel-sub">导入为本站草稿；已导入或同标题文章自动跳过。</p>
                  </div>
                  <div class="panel-head-actions">
                    <el-button round size="small" :loading="state.listing" @click="loadArticles(activePlatform)">
                      刷新列表
                    </el-button>
                    <el-button round size="small" @click="closeImportPanel(activePlatform)">收起</el-button>
                  </div>
                </div>

                <div v-if="state.items.length" class="import-toolbar">
                  <el-checkbox
                    :model-value="allSelectedOf(state)"
                    :indeterminate="someSelectedOf(state) && !allSelectedOf(state)"
                    @change="(v) => toggleSelectAll(state, v)"
                  >
                    全选（{{ state.items.length }}）
                  </el-checkbox>
                  <span class="import-count">已选 {{ state.selectedIds.length }} 篇</span>
                  <span class="import-spacer"></span>
                  <el-button round size="small" :loading="state.importingAll" @click="importAll(activePlatform)">
                    全量同步
                  </el-button>
                  <el-button
                    type="primary"
                    round
                    size="small"
                    :loading="state.importing"
                    :disabled="!state.selectedIds.length"
                    @click="importSelected(activePlatform)"
                  >
                    同步选中 {{ state.selectedIds.length }} 篇
                  </el-button>
                </div>

                <el-table v-if="state.items.length" :data="state.items" size="small" class="import-table">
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

                <!-- 滚动到底部自动加载更多（哨兵元素） -->
                <div v-if="state.items.length" ref="importSentinelRef" class="import-sentinel">
                  <span v-if="state.loadingMore">加载中…</span>
                  <span v-else-if="state.hasMore">继续下滑加载更多</span>
                  <span v-else>已加载全部</span>
                </div>

                <div v-if="state.result" class="import-result">
                  <p class="import-result-summary">
                    本次导入 {{ state.result.imported }} 篇 · 跳过 {{ state.result.skipped }} 篇 · 失败 {{ state.result.failed }} 篇
                  </p>
                  <p v-for="item in failedItemsOf(state)" :key="item.id" class="import-failed">
                    {{ item.title || item.id }}：{{ item.reason }}
                  </p>
                  <p v-for="(warn, wi) in warningItemsOf(state)" :key="`w${wi}`" class="import-failed">
                    ⚠ {{ warn }}
                  </p>
                </div>

                <div v-if="!state.items.length && !state.listing" class="import-empty">
                  <p>还没有加载文章列表，点击「刷新列表」开始。</p>
                </div>
              </template>
            </template>
          </section>
        </template>
      </template>
    </template>


    <PlatformDashboardPanel v-else :platforms="platforms" />

    <!-- 浏览器扩展接入令牌 -->
    <el-dialog v-model="agentVisible" title="浏览器扩展接入" width="min(560px, 92vw)" align-center>
      <p class="agent-dialog-desc">
        后台部署在云端、你在本地浏览器登录平台时，用扩展把 Cookie 自动推到云端。令牌只允许写入平台凭据，可随时吊销。
      </p>

      <el-alert v-if="newAgentToken" type="success" :closable="false" class="agent-token-alert">
        <p class="agent-token-label">新令牌（只显示一次，请立即复制到扩展）</p>
        <div class="agent-token-row">
          <code class="agent-token-value">{{ newAgentToken }}</code>
          <el-button size="small" round @click="copyAgentToken">复制</el-button>
        </div>
      </el-alert>

      <div class="agent-actions">
        <el-input v-model="agentLabel" size="small" placeholder="备注（如：家里 Windows Chrome）" class="agent-label-input" />
        <el-button type="primary" round size="small" :loading="issuingAgent" @click="issueAgentToken">生成接入令牌</el-button>
      </div>

      <div v-if="agentTokens.length" class="agent-token-list">
        <div v-for="tk in agentTokens" :key="tk.id" class="agent-token-item">
          <div class="agent-token-meta">
            <span class="agent-token-name">{{ tk.label || `令牌 #${tk.id}` }}</span>
            <span class="agent-token-time">
              创建 {{ formatDate(tk.createTime) }}
              <template v-if="tk.lastUsedAt"> · 最近使用 {{ formatDate(tk.lastUsedAt) }}</template>
            </span>
          </div>
          <el-button text size="small" type="danger" @click="revokeAgentToken(tk)">吊销</el-button>
        </div>
      </div>
      <p v-else class="agent-empty">还没有接入令牌。</p>

      <details class="agent-guide">
        <summary>扩展安装与配置步骤</summary>
        <ol>
          <li>把仓库中 <code>tools/sync-extension/</code> 目录拷到本地</li>
          <li>Chrome 打开 <code>chrome://extensions</code>，开启「开发者模式」，点「加载已解压的扩展程序」选择该目录</li>
          <li>点扩展图标 → 选项：填写服务器地址（如 <code>{{ siteBaseHint }}</code>）和上面生成的令牌</li>
          <li>在浏览器登录 CSDN/掘金即可，扩展会在 Cookie 变化时自动同步（每 30 分钟兜底一次）</li>
        </ol>
      </details>

      <template #footer>
        <el-button round @click="agentVisible = false">关闭</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useRouter } from 'vue-router'
import PlatformDashboardPanel from './PlatformDashboardPanel.vue'
import juejinLogo from '@/assets/logos/juejin.svg'
import csdnLogo from '@/assets/logos/csdn.png'
import blogApi from '@/api/blog'

const router = useRouter()

// 平台展示信息（新平台接入时在两个 map 里补一行即可）
const PLATFORM_LABELS = { juejin: '稀土掘金', csdn: 'CSDN' }
const PLATFORM_LOGOS = { juejin: juejinLogo, csdn: csdnLogo }
const platformLogo = (p) => PLATFORM_LOGOS[p] || ''
const PLATFORM_HOSTS = { juejin: 'api.juejin.cn', csdn: 'blog.csdn.net' }

const platformHost = (p) => PLATFORM_HOSTS[p] || '平台站点' 

const activeTab = ref('connect')
// 浏览器扩展接入令牌
const agentVisible = ref(false)
const agentTokens = ref([])
const agentLabel = ref('')
const issuingAgent = ref(false)
const newAgentToken = ref('')
const siteBaseHint = computed(() => `${window.location.origin}/api/blog/sync/agent/credential`)
// 当前平台（顶部切换，一次只显示一个）
const ACTIVE_PLATFORM_KEY = 'blog_sync_active_platform'
const activePlatformKey = ref('')
const activePlatform = computed(() => platforms.value.find((p) => p.platform === activePlatformKey.value) || null)

function switchPlatform(key) {
  activePlatformKey.value = key
  try {
    localStorage.setItem(ACTIVE_PLATFORM_KEY, key)
  } catch {
    // 忽略
  }
}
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
    if (res.code === 0) {
      platforms.value = res.data || []
      if (!platforms.value.some((p) => p.platform === activePlatformKey.value)) {
        let saved = ''
        try {
          saved = localStorage.getItem(ACTIVE_PLATFORM_KEY) || ''
        } catch {
          saved = ''
        }
        const preferred = platforms.value.find((p) => p.platform === saved && p.credentialSaved)
          || platforms.value.find((p) => p.credentialSaved)
          || platforms.value[0]
        if (preferred) activePlatformKey.value = preferred.platform
      }
    }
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

// ---- 浏览器扩展接入 ----
async function openAgentTokens() {
  agentVisible.value = true
  newAgentToken.value = ''
  await loadAgentTokens()
}

async function loadAgentTokens() {
  try {
    const res = await blogApi.listSyncAgentTokens()
    if (res.code === 0) agentTokens.value = res.data || []
  } catch {
    // 静默
  }
}

async function issueAgentToken() {
  if (issuingAgent.value) return
  issuingAgent.value = true
  try {
    const res = await blogApi.issueSyncAgentToken(agentLabel.value.trim())
    if (res.code === 0) {
      newAgentToken.value = res.data?.token || ''
      agentLabel.value = ''
      await loadAgentTokens()
    } else {
      ElMessage.error(res.msg || '生成令牌失败')
    }
  } catch {
    ElMessage.error('生成令牌失败')
  } finally {
    issuingAgent.value = false
  }
}

async function copyAgentToken() {
  try {
    await navigator.clipboard.writeText(newAgentToken.value)
    ElMessage.success('已复制，请粘贴到扩展选项')
  } catch {
    ElMessage.warning('复制失败，请手动选中复制')
  }
}

async function revokeAgentToken(token) {
  try {
    await ElMessageBox.confirm('吊销后该扩展将无法再同步凭据，确定？', '吊销接入令牌', {
      confirmButtonText: '吊销',
      cancelButtonText: '取消',
      type: 'warning'
    })
  } catch {
    return
  }
  const res = await blogApi.revokeSyncAgentToken(token.id)
  if (res.code === 0) {
    await loadAgentTokens()
    ElMessage.success('已吊销')
  } else {
    ElMessage.error(res.msg || '吊销失败')
  }
}

// 反向导入：每个平台独立状态（列表/勾选/结果），避免串台 ----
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
      open: false,
      result: null
    }
  }
  return importStates[key]
}

const failedItemsOf = (state) => (state.result?.items || []).filter((i) => i.status === 'failed')
// 图片转存失败等非阻断警告
const warningItemsOf = (state) =>
  (state.result?.items || []).flatMap((i) => (i.warnings || []).map((w) => `${i.title || i.id}：${w}`))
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
    requestAnimationFrame(() => onImportScroll())
  }
}

function loadMore(platform) {
  return loadArticles(platform, { append: true })
}

// 打开导入卡片：首次打开自动加载列表
async function openImportPanel(platform) {
  const state = importStateOf(platform)
  state.open = true
  if (!state.items.length) await loadArticles(platform)
}

function closeImportPanel(platform) {
  importStateOf(platform).open = false
}

// 滚动到底部自动加载更多（哨兵进入视口且还有下一页时触发）
const importSentinelRef = ref(null)
// 后台滚动发生在 .main 容器里，不是 window；挂载时解析真实滚动容器
let importScrollTarget = null

function onImportScroll() {
  const state = activePlatform.value ? importStateOf(activePlatform.value) : null
  // v-for 内的模板 ref 会收集成数组
  const raw = importSentinelRef.value
  const el = Array.isArray(raw) ? raw[0] : raw
  if (!state || !state.open || !el || !state.hasMore || state.loadingMore || state.listing) return
  const rect = el.getBoundingClientRect()
  const viewportBottom = importScrollTarget && importScrollTarget !== window
    ? importScrollTarget.getBoundingClientRect().bottom
    : window.innerHeight
  if (rect.top < viewportBottom + 240) loadMore(activePlatform.value)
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
  const state = importStateOf(platform)
  const remaining = state.items.filter((i) => !i.imported).length
  try {
    await ElMessageBox.confirm(
      `将同步${platformLabel(platform.platform)}上的全部文章（最多 400 篇）；已导入或同标题文章会自动跳过${remaining ? `；当前列表还有 ${remaining} 篇未导入` : ''}。`,
      '全量同步',
      { confirmButtonText: '开始同步', cancelButtonText: '取消', type: 'warning' }
    )
  } catch {
    return
  }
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

onMounted(() => {
  loadPlatforms()
  importScrollTarget = document.querySelector('.main') || window
  importScrollTarget.addEventListener('scroll', onImportScroll, { passive: true })
})

onBeforeUnmount(() => {
  importScrollTarget?.removeEventListener('scroll', onImportScroll)
})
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

.page-head-actions {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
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
  display: flex;
  align-items: center;
  gap: 8px;
  margin-left: auto;
}

.account-actions .el-button {
  margin-left: 0;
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

/* 平台切换：一次一个平台 */
.platform-switcher {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
  margin-bottom: 16px;
}

.platform-switch-btn {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 8px 16px 8px 10px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 999px;
  background: var(--el-bg-color);
  color: var(--el-text-color-regular);
  font-size: 13px;
  cursor: pointer;
  transition: border-color 0.18s ease, color 0.18s ease, background-color 0.18s ease;
}

.platform-switch-btn:hover {
  border-color: color-mix(in srgb, var(--el-color-primary) 40%, var(--el-border-color-lighter));
}

.platform-switch-btn.is-active {
  border-color: color-mix(in srgb, var(--el-color-primary) 55%, transparent);
  background: color-mix(in srgb, var(--el-color-primary) 6%, var(--el-bg-color));
  color: var(--el-color-primary);
  font-weight: 600;
}

.platform-switch-logo {
  width: 22px;
  height: 22px;
  border-radius: 6px;
  object-fit: contain;
}

.platform-switch-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--el-text-color-placeholder);
}

.platform-switch-dot.is-on {
  background: var(--el-color-success);
}

.platform-badge-img {
  width: 48px;
  height: 48px;
  flex: none;
  border-radius: 14px;
  object-fit: contain;
  background: var(--el-bg-color);
  padding: 6px;
  box-sizing: border-box;
}

/* 导入折叠态：只露出按钮 */
.import-collapsed {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
}

.import-collapsed-text .panel-sub {
  margin-top: 4px;
}

.panel-head-actions {
  display: flex;
  gap: 8px;
}

.import-sentinel {
  padding: 14px 0 4px;
  text-align: center;
  font-size: 12px;
  color: var(--el-text-color-placeholder);
}

.account-tips-hint {
  margin: 14px 0 0;
  padding-top: 14px;
  border-top: 1px dashed var(--el-border-color-lighter);
  font-size: 12px;
  line-height: 1.6;
  color: var(--el-text-color-secondary);
}

.account-error {
  margin: 10px 0 0;
  padding: 8px 12px;
  border-radius: 10px;
  background: color-mix(in srgb, var(--el-color-danger) 8%, transparent);
  color: var(--el-color-danger);
  font-size: 12px;
}

.agent-block {
  margin-top: 14px;
  padding-top: 14px;
  border-top: 1px dashed var(--el-border-color-lighter);
}

.agent-block-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
}

.agent-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.agent-desc {
  margin: 4px 0 0;
  font-size: 12px;
  line-height: 1.6;
  color: var(--el-text-color-secondary);
  max-width: 620px;
}

.agent-dialog-desc {
  margin: 0 0 12px;
  font-size: 12.5px;
  line-height: 1.6;
  color: var(--el-text-color-secondary);
}

.agent-token-alert {
  margin-bottom: 12px;
}

.agent-token-label {
  margin: 0 0 6px;
  font-size: 12px;
}

.agent-token-row {
  display: flex;
  align-items: center;
  gap: 10px;
}

.agent-token-value {
  flex: 1;
  min-width: 0;
  overflow-x: auto;
  white-space: nowrap;
  padding: 6px 10px;
  border-radius: 8px;
  background: var(--el-fill-color-light);
  font-family: 'JetBrains Mono', Consolas, monospace;
  font-size: 12px;
}

.agent-actions {
  display: flex;
  gap: 8px;
  margin-bottom: 12px;
}

.agent-label-input {
  flex: 1;
}

.agent-token-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.agent-token-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 8px 12px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 10px;
}

.agent-token-meta {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.agent-token-name {
  font-size: 13px;
  color: var(--el-text-color-primary);
}

.agent-token-time {
  font-size: 11.5px;
  color: var(--el-text-color-placeholder);
}

.agent-empty {
  margin: 0;
  font-size: 12.5px;
  color: var(--el-text-color-placeholder);
}

.agent-guide {
  margin-top: 14px;
  font-size: 12px;
  color: var(--el-text-color-secondary);
}

.agent-guide summary {
  cursor: pointer;
  color: var(--el-color-primary);
  font-size: 12.5px;
}

.agent-guide ol {
  margin: 10px 0 0;
  padding-left: 18px;
  line-height: 1.9;
}

.agent-guide code {
  padding: 1px 5px;
  border-radius: 5px;
  background: var(--el-fill-color-light);
  font-family: 'JetBrains Mono', Consolas, monospace;
}
</style>
