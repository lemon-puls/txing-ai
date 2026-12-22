<template>
  <div class="skills-manage-page">
    <el-card class="skills-card" shadow="never">
      <template #header>
        <div class="card-header">
          <div class="header-left">
            <div class="header-icon">
              <el-icon :size="18"><MagicStick /></el-icon>
            </div>
            <div class="header-text">
              <div class="header-title">Skills 管理</div>
              <div class="header-subtitle">管理运营 Agent 可复用的工作流技能；禁用后不会注入 Agent，自定义 Skill 可在对话中沉淀并在此维护</div>
            </div>
          </div>
          <el-button type="primary" round @click="openCreate()">
            <el-icon class="btn-icon"><Plus /></el-icon>
            新建 Skill
          </el-button>
        </div>
      </template>

      <div class="filter-bar">
        <el-input
          v-model="filters.keyword"
          clearable
          placeholder="搜索名称 / slug / 描述 / 触发词"
          class="search-input"
          @keyup.enter="handleSearch"
          @clear="handleSearch"
        >
          <template #prefix><el-icon><Search /></el-icon></template>
        </el-input>
        <el-select v-model="filters.type" clearable placeholder="类型" class="filter-select" @change="handleSearch">
          <el-option label="内置 Skill" value="builtin" />
          <el-option label="自定义 Skill" value="custom" />
        </el-select>
        <el-select v-model="filters.enabled" clearable placeholder="状态" class="filter-select" @change="handleSearch">
          <el-option label="已启用" :value="true" />
          <el-option label="已禁用" :value="false" />
        </el-select>
        <el-button round @click="resetFilters">重置</el-button>
        <el-button round :loading="loading" @click="loadList">
          <el-icon class="btn-icon"><Refresh /></el-icon>
          刷新
        </el-button>
      </div>

      <el-table v-loading="loading" :data="list" row-key="id" class="skills-table" empty-text="暂无 Skill">
        <el-table-column label="名称 / Slug" min-width="210">
          <template #default="{ row }">
            <div class="skill-name-cell">
              <div class="skill-name">{{ row.name }}</div>
              <code class="skill-slug">{{ row.slug }}</code>
            </div>
          </template>
        </el-table-column>

        <el-table-column label="类型" width="90" align="center">
          <template #default="{ row }">
            <el-tag :type="row.builtin ? 'info' : 'success'" effect="plain" round size="small">
              {{ row.builtin ? '内置' : '自定义' }}
            </el-tag>
          </template>
        </el-table-column>

        <el-table-column label="描述" min-width="220">
          <template #default="{ row }">
            <span class="desc-text" :title="row.description">{{ row.description || '—' }}</span>
          </template>
        </el-table-column>

        <el-table-column label="触发词 / 工具" min-width="180">
          <template #default="{ row }">
            <div class="meta-tags">
              <el-tag v-for="t in splitMeta(row.triggers, 2)" :key="'t-' + t" size="small" effect="plain">
                {{ t }}
              </el-tag>
              <el-tag v-if="metaCount(row.triggers) > 2" size="small" type="info" effect="plain">
                +{{ metaCount(row.triggers) - 2 }}
              </el-tag>
              <el-tag
                v-for="tool in splitMeta(row.tools, 2)"
                :key="'tool-' + tool"
                size="small"
                type="warning"
                effect="plain"
                class="tool-tag"
              >
                {{ tool }}
              </el-tag>
              <span v-if="!row.triggers && !row.tools" class="muted">—</span>
            </div>
          </template>
        </el-table-column>

        <el-table-column label="状态" width="86" align="center">
          <template #default="{ row }">
            <el-switch
              :model-value="row.enabled"
              :loading="statusLoadingId === row.id"
              :disabled="statusLoadingId !== null && statusLoadingId !== row.id"
              @change="(val) => handleToggleStatus(row, val)"
            />
          </template>
        </el-table-column>

        <el-table-column label="版本 / 使用" width="120" align="center">
          <template #default="{ row }">
            <div class="usage-cell">
              <span>v{{ row.version }}</span>
              <span class="usage-count">使用 {{ row.usageCount }} 次</span>
            </div>
          </template>
        </el-table-column>

        <el-table-column label="更新时间" width="168">
          <template #default="{ row }">
            <span class="time-text">{{ formatTime(row.updateTime) }}</span>
          </template>
        </el-table-column>

        <el-table-column label="操作" width="196" fixed="right" align="right">
          <template #default="{ row }">
            <div class="row-actions">
              <el-button text size="small" type="primary" @click="openView(row)">
                <el-icon><View /></el-icon>查看
              </el-button>
              <el-button v-if="!row.builtin" text size="small" type="primary" @click="openEdit(row)">
                <el-icon><EditPen /></el-icon>编辑
              </el-button>
              <el-button text size="small" @click="openCopy(row)">
                <el-icon><CopyDocument /></el-icon>复制
              </el-button>
              <el-button v-if="!row.builtin" text size="small" type="danger" @click="handleDelete(row)">
                <el-icon><Delete /></el-icon>删除
              </el-button>
            </div>
          </template>
        </el-table-column>
      </el-table>

      <div class="pagination-wrap">
        <el-pagination
          v-model:current-page="page"
          v-model:page-size="pageSize"
          :total="total"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next"
          background
          @current-change="loadList"
          @size-change="handleSizeChange"
        />
      </div>
    </el-card>

    <!-- 新建 / 编辑弹窗 -->
    <el-dialog
      v-model="editVisible"
      :title="editMode === 'create' ? '新建 Skill' : '编辑 Skill'"
      width="min(760px, 92vw)"
      align-center
      :close-on-click-modal="false"
    >
      <el-form label-position="top" class="skill-form" @submit.prevent>
        <div class="form-grid">
          <el-form-item label="名称" required>
            <el-input v-model="form.name" maxlength="100" show-word-limit placeholder="例如：博客发布并汇入知识库" />
          </el-form-item>
          <el-form-item label="Slug" required>
            <el-input v-model="form.slug" maxlength="64" placeholder="小写字母/数字/短横线，如 blog-publish-ingest" />
          </el-form-item>
        </div>
        <el-form-item label="描述">
          <el-input v-model="form.description" maxlength="512" show-word-limit placeholder="一句话说明这个 Skill 解决什么问题、什么时候使用" />
        </el-form-item>
        <div class="form-grid">
          <el-form-item label="触发词 / 场景">
            <el-input v-model="form.triggers" maxlength="500" placeholder="逗号分隔，例如：发布文章,汇入知识库,批量发布" />
          </el-form-item>
          <el-form-item label="建议使用的工具">
            <el-select
              v-model="form.tools"
              multiple
              filterable
              allow-create
              default-first-option
              placeholder="选择或输入工具名"
              class="full-width"
            >
              <el-option v-for="tool in availableTools" :key="tool" :label="tool" :value="tool" />
            </el-select>
          </el-form-item>
        </div>
        <el-form-item label="Instructions（工作流说明，Markdown）" required>
          <el-input
            v-model="form.instructions"
            type="textarea"
            :rows="12"
            maxlength="30000"
            show-word-limit
            resize="vertical"
            class="instructions-input"
            placeholder="描述目标、步骤、要调用的工具、禁止事项和输出要求。Agent 会在匹配任务前加载这段说明。"
          />
        </el-form-item>
        <el-form-item label="启用状态">
          <div class="switch-row">
            <el-switch v-model="form.enabled" />
            <span class="switch-text">{{ form.enabled ? '启用：会注入 Agent 并允许 skill_read 加载' : '禁用：不会注入 Agent，也不会被加载' }}</span>
          </div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button round @click="editVisible = false">取消</el-button>
        <el-button type="primary" round :loading="saving" @click="handleSave">
          {{ editMode === 'create' ? '创建' : '保存' }}
        </el-button>
      </template>
    </el-dialog>

    <!-- 查看详情抽屉 -->
    <el-drawer
      v-model="viewVisible"
      :title="viewSkill?.name || 'Skill 详情'"
      size="min(760px, 94vw)"
      class="skill-view-drawer"
    >
      <div v-loading="viewLoading" class="view-body">
        <template v-if="viewSkill">
          <div class="view-header">
            <div class="view-title">
              <span>{{ viewSkill.name }}</span>
              <el-tag :type="viewSkill.builtin ? 'info' : 'success'" effect="plain" round size="small">
                {{ viewSkill.builtin ? '内置' : '自定义' }}
              </el-tag>
              <el-tag :type="viewSkill.enabled ? 'success' : 'info'" effect="plain" round size="small">
                {{ viewSkill.enabled ? '已启用' : '已禁用' }}
              </el-tag>
            </div>
            <code class="skill-slug">{{ viewSkill.slug }}</code>
          </div>
          <p v-if="viewSkill.description" class="view-desc">{{ viewSkill.description }}</p>

          <div class="view-meta">
            <div class="meta-item">
              <span class="meta-label">版本</span>
              <span>v{{ viewSkill.version }}</span>
            </div>
            <div class="meta-item">
              <span class="meta-label">使用次数</span>
              <span>{{ viewSkill.usageCount }}</span>
            </div>
            <div class="meta-item">
              <span class="meta-label">更新时间</span>
              <span>{{ formatTime(viewSkill.updateTime) }}</span>
            </div>
            <div v-if="viewSkill.lastUsedAt" class="meta-item">
              <span class="meta-label">最近使用</span>
              <span>{{ formatTime(viewSkill.lastUsedAt) }}</span>
            </div>
          </div>

          <div v-if="viewSkill.triggers" class="view-section">
            <div class="section-title">触发词</div>
            <div class="meta-tags">
              <el-tag v-for="t in splitMeta(viewSkill.triggers, 50)" :key="t" size="small" effect="plain">{{ t }}</el-tag>
            </div>
          </div>
          <div v-if="viewSkill.tools" class="view-section">
            <div class="section-title">建议工具</div>
            <div class="meta-tags">
              <el-tag v-for="t in splitMeta(viewSkill.tools, 50)" :key="t" size="small" type="warning" effect="plain">{{ t }}</el-tag>
            </div>
          </div>

          <div class="view-section">
            <div class="section-title">Instructions</div>
            <div class="instructions-preview" v-html="renderMarkdown(viewSkill.instructions || '')"></div>
          </div>

          <div class="view-actions">
            <el-button v-if="!viewSkill.builtin" type="primary" round @click="openEdit(viewSkill)">
              <el-icon><EditPen /></el-icon>编辑 Skill
            </el-button>
            <el-button round @click="openCopy(viewSkill)">
              <el-icon><CopyDocument /></el-icon>复制为自定义
            </el-button>
          </div>
        </template>
      </div>
    </el-drawer>
  </div>
</template>

<script setup name="OpsSkillsManage">
import { reactive, ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  MagicStick, Plus, Search, Refresh, View, EditPen, Delete, CopyDocument
} from '@element-plus/icons-vue'
import { defaultApi } from '@/api'
import { renderMarkdown } from '@/utils/markdown'

const list = ref([])
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const loading = ref(false)
const availableTools = ref([])
const statusLoadingId = ref(null)

const filters = reactive({
  keyword: '',
  type: '',
  enabled: ''
})

const errorMsg = (res, fallback) => res?.msg || res?.message || fallback

const formatTime = (value) => {
  if (!value) return '—'
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return String(value)
  const pad = (n) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}

const splitList = (raw) => String(raw || '')
  .split(/[,，]/)
  .map((item) => item.trim())
  .filter(Boolean)

const splitMeta = (raw, limit) => splitList(raw).slice(0, limit)
const metaCount = (raw) => splitList(raw).length

const loadList = async () => {
  loading.value = true
  try {
    const query = { page: page.value, pageSize: pageSize.value }
    if (filters.keyword.trim()) query.keyword = filters.keyword.trim()
    if (filters.type === 'builtin') query.builtin = true
    if (filters.type === 'custom') query.builtin = false
    if (filters.enabled === true || filters.enabled === false) query.enabled = filters.enabled
    const response = await defaultApi.apiAdminOpsSkillsListGet(query)
    if (response.code !== 0) {
      ElMessage.error(errorMsg(response, '加载 Skill 列表失败'))
      return
    }
    const data = response.data || {}
    list.value = data.list || []
    total.value = Number(data.total) || 0
    if (Array.isArray(data.availableTools)) availableTools.value = data.availableTools
  } catch (error) {
    console.error('加载 Skill 列表失败:', error)
    ElMessage.error('加载 Skill 列表失败')
  } finally {
    loading.value = false
  }
}

const handleSearch = () => {
  page.value = 1
  loadList()
}

const handleSizeChange = () => {
  page.value = 1
  loadList()
}

const resetFilters = () => {
  filters.keyword = ''
  filters.type = ''
  filters.enabled = ''
  handleSearch()
}

// ===== 新建 / 编辑 =====
const editVisible = ref(false)
const editMode = ref('create')
const saving = ref(false)
const form = reactive({
  id: 0,
  name: '',
  slug: '',
  description: '',
  instructions: '',
  triggers: '',
  tools: [],
  enabled: true
})

const resetForm = () => {
  form.id = 0
  form.name = ''
  form.slug = ''
  form.description = ''
  form.instructions = ''
  form.triggers = ''
  form.tools = []
  form.enabled = true
}

const openCreate = (template) => {
  resetForm()
  editMode.value = 'create'
  if (template) {
    form.name = `${template.name} 副本`.slice(0, 100)
    form.slug = `${template.slug}-copy`.slice(0, 64)
    form.description = template.description || ''
    form.instructions = template.instructions || ''
    form.triggers = template.triggers || ''
    form.tools = splitList(template.tools)
    form.enabled = true
  }
  editVisible.value = true
}

const fetchSkillDetail = async (row) => {
  const response = await defaultApi.apiAdminOpsSkillsIdGet(row.id)
  if (response.code !== 0 || !response.data) {
    throw new Error(errorMsg(response, '加载 Skill 详情失败'))
  }
  return response.data
}

const openEdit = async (row) => {
  try {
    const detail = row.instructions !== undefined && row.instructions !== null ? row : await fetchSkillDetail(row)
    resetForm()
    editMode.value = 'edit'
    form.id = detail.id
    form.name = detail.name || ''
    form.slug = detail.slug || ''
    form.description = detail.description || ''
    form.instructions = detail.instructions || ''
    form.triggers = detail.triggers || ''
    form.tools = splitList(detail.tools)
    form.enabled = !!detail.enabled
    editVisible.value = true
    viewVisible.value = false
  } catch (error) {
    ElMessage.error(error?.message || '加载 Skill 详情失败')
  }
}

const openCopy = async (row) => {
  try {
    const detail = row.instructions !== undefined && row.instructions !== null ? row : await fetchSkillDetail(row)
    openCreate(detail)
    viewVisible.value = false
  } catch (error) {
    ElMessage.error(error?.message || '加载 Skill 详情失败')
  }
}

const validateForm = () => {
  if (!form.name.trim()) return '请输入 Skill 名称'
  if (!/^[a-z][a-z0-9-]{1,63}$/.test(form.slug.trim())) {
    return 'Slug 需为小写字母开头，仅含小写字母/数字/短横线，长度 2-64'
  }
  if (!form.instructions.trim()) return '请填写 Instructions'
  return ''
}

const handleSave = async () => {
  const err = validateForm()
  if (err) {
    ElMessage.warning(err)
    return
  }
  saving.value = true
  try {
    const payload = {
      name: form.name.trim(),
      slug: form.slug.trim(),
      description: form.description.trim(),
      instructions: form.instructions,
      triggers: form.triggers.trim(),
      tools: form.tools.map((item) => String(item).trim()).filter(Boolean).join(','),
      enabled: form.enabled
    }
    const response = editMode.value === 'create'
      ? await defaultApi.apiAdminOpsSkillsPost(payload)
      : await defaultApi.apiAdminOpsSkillsIdPut(form.id, payload)
    if (response.code !== 0) {
      ElMessage.error(errorMsg(response, editMode.value === 'create' ? '创建失败' : '保存失败'))
      return
    }
    ElMessage.success(editMode.value === 'create' ? 'Skill 已创建' : 'Skill 已保存')
    editVisible.value = false
    loadList()
  } catch (e) {
    console.error('保存 Skill 失败:', e)
    const msg = e?.response?.data?.msg || e?.response?.data?.message || e?.message || '保存失败'
    ElMessage.error(msg)
  } finally {
    saving.value = false
  }
}

// ===== 查看详情 =====
const viewVisible = ref(false)
const viewLoading = ref(false)
const viewSkill = ref(null)

const openView = async (row) => {
  viewVisible.value = true
  viewLoading.value = true
  viewSkill.value = null
  try {
    viewSkill.value = await fetchSkillDetail(row)
  } catch (error) {
    ElMessage.error(error?.message || '加载 Skill 详情失败')
    viewVisible.value = false
  } finally {
    viewLoading.value = false
  }
}

// ===== 启用/禁用 =====
const handleToggleStatus = async (row, val) => {
  if (statusLoadingId.value !== null) return
  statusLoadingId.value = row.id
  try {
    const response = await defaultApi.apiAdminOpsSkillsIdStatusPut(row.id, { enabled: !!val })
    if (response.code !== 0) {
      ElMessage.error(errorMsg(response, '更新状态失败'))
      return
    }
    row.enabled = response.data?.enabled ?? !!val
    if (viewSkill.value && viewSkill.value.id === row.id) {
      viewSkill.value.enabled = row.enabled
    }
    ElMessage.success(row.enabled ? 'Skill 已启用' : 'Skill 已禁用')
  } catch (error) {
    console.error('更新 Skill 状态失败:', error)
    ElMessage.error('更新状态失败')
  } finally {
    statusLoadingId.value = null
  }
}

// ===== 删除 =====
const handleDelete = async (row) => {
  try {
    await ElMessageBox.confirm(
      `确定删除自定义 Skill「${row.name}」（${row.slug}）吗？删除后不可恢复，也无法再被 Agent 加载。`,
      '删除 Skill',
      { confirmButtonText: '删除', cancelButtonText: '取消', type: 'warning' }
    )
  } catch {
    return
  }
  try {
    const response = await defaultApi.apiAdminOpsSkillsIdDelete(row.id)
    if (response.code !== 0) {
      ElMessage.error(errorMsg(response, '删除失败'))
      return
    }
    ElMessage.success('Skill 已删除')
    if (list.value.length === 1 && page.value > 1) page.value -= 1
    loadList()
  } catch (error) {
    console.error('删除 Skill 失败:', error)
    ElMessage.error('删除失败')
  }
}

onMounted(loadList)
</script>

<style scoped lang="scss">
.skills-manage-page {
  min-height: 100%;
  padding: 16px 20px 20px;
  box-sizing: border-box;
  background: linear-gradient(180deg, var(--el-color-primary-light-9), transparent 260px);

  html.dark & {
    background: linear-gradient(180deg, rgba(255, 255, 255, 0.03), transparent 260px);
  }
}

.skills-card {
  border-radius: 16px;
  overflow: hidden;
  box-shadow: 0 4px 24px rgba(0, 0, 0, 0.05);

  :deep(.el-card__header) {
    padding: 14px 20px;
    border-bottom: 1px solid var(--el-border-color-lighter);
  }

  :deep(.el-card__body) {
    padding: 16px 20px 18px;
  }
}

.card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;

  .header-left {
    display: flex;
    align-items: center;
    gap: 12px;
    min-width: 0;
  }

  .header-icon {
    width: 38px;
    height: 38px;
    border-radius: 12px;
    display: flex;
    align-items: center;
    justify-content: center;
    color: #fff;
    flex-shrink: 0;
    background: linear-gradient(135deg, var(--el-color-primary-light-3), var(--el-color-primary));
    box-shadow: 0 4px 12px var(--el-color-primary-light-8);
  }

  .header-title {
    font-size: 16px;
    font-weight: 700;
    line-height: 1.3;
  }

  .header-subtitle {
    font-size: 12px;
    color: var(--el-text-color-secondary);
    margin-top: 2px;
    line-height: 1.5;
  }
}

.btn-icon {
  margin-right: 4px;
}

.filter-bar {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
  margin-bottom: 14px;

  .search-input {
    width: 300px;
    max-width: 100%;
  }

  .filter-select {
    width: 140px;
  }
}

.skills-table {
  width: 100%;
  border-radius: 10px;

  :deep(.el-table__header th) {
    background: var(--el-fill-color-lighter);
    font-weight: 600;
  }
}

.skill-name-cell {
  display: flex;
  flex-direction: column;
  gap: 3px;
  min-width: 0;
}

.skill-name {
  font-size: 13px;
  font-weight: 600;
  color: var(--el-text-color-primary);
  line-height: 1.4;
}

.skill-slug {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 11px;
  color: var(--el-text-color-secondary);
  word-break: break-all;
}

.desc-text {
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  font-size: 12px;
  line-height: 1.5;
  color: var(--el-text-color-regular);
}

.meta-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  max-height: 48px;
  overflow: hidden;

  .tool-tag {
    font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  }
}

.muted {
  color: var(--el-text-color-placeholder);
}

.usage-cell {
  display: flex;
  flex-direction: column;
  gap: 2px;
  font-size: 12px;
  color: var(--el-text-color-regular);

  .usage-count {
    font-size: 11px;
    color: var(--el-text-color-secondary);
  }
}

.time-text {
  font-size: 12px;
  color: var(--el-text-color-secondary);
  white-space: nowrap;
}

.row-actions {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 2px;
  flex-wrap: wrap;

  :deep(.el-button) {
    padding: 3px 5px;
    margin-left: 0;
  }
}

.pagination-wrap {
  display: flex;
  justify-content: flex-end;
  margin-top: 14px;
}

.skill-form {
  .form-grid {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 12px;
  }

  .full-width {
    width: 100%;
  }

  .instructions-input :deep(textarea) {
    font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
    font-size: 12px;
    line-height: 1.6;
  }

  .switch-row {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
  }

  .switch-text {
    font-size: 12px;
    color: var(--el-text-color-secondary);
  }
}

.view-body {
  padding: 0 4px 16px;
  min-height: 160px;
}

.view-header {
  display: flex;
  flex-direction: column;
  gap: 5px;

  .view-title {
    display: flex;
    align-items: center;
    gap: 6px;
    flex-wrap: wrap;
    font-size: 17px;
    font-weight: 700;
    color: var(--el-text-color-primary);
  }
}

.view-desc {
  margin: 10px 0 0;
  font-size: 13px;
  line-height: 1.7;
  color: var(--el-text-color-regular);
}

.view-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 14px;
  margin-top: 12px;
  padding: 10px 12px;
  border-radius: 10px;
  background: var(--el-fill-color-lighter);
  font-size: 12px;

  .meta-item {
    display: inline-flex;
    align-items: center;
    gap: 5px;
  }

  .meta-label {
    color: var(--el-text-color-secondary);
  }
}

.view-section {
  margin-top: 16px;

  .section-title {
    font-size: 13px;
    font-weight: 600;
    color: var(--el-text-color-primary);
    margin-bottom: 7px;
  }
}

.instructions-preview {
  padding: 12px 14px;
  border-radius: 10px;
  border: 1px solid var(--el-border-color-lighter);
  background: var(--el-fill-color-lighter);
  font-size: 13px;
  line-height: 1.7;
  color: var(--el-text-color-regular);
  word-break: break-word;
  overflow-x: auto;

  :deep(h1), :deep(h2), :deep(h3) {
    margin: 10px 0 6px;
    color: var(--el-text-color-primary);
  }
  :deep(p) {
    margin: 4px 0;
  }
  :deep(code) {
    font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
    font-size: 12px;
    background: var(--el-fill-color-dark);
    padding: 1px 4px;
    border-radius: 4px;
  }
  :deep(pre) {
    background: var(--el-fill-color-dark);
    padding: 10px;
    border-radius: 8px;
    overflow-x: auto;
  }
  :deep(ul), :deep(ol) {
    padding-left: 20px;
  }
}

.view-actions {
  display: flex;
  gap: 8px;
  margin-top: 20px;
  padding-top: 14px;
  border-top: 1px solid var(--el-border-color-lighter);
}

@media (max-width: 720px) {
  .skills-manage-page {
    padding: 12px;
  }

  .filter-bar {
    .search-input,
    .filter-select {
      width: 100%;
    }
  }

  .skill-form .form-grid {
    grid-template-columns: 1fr;
    gap: 0;
  }
}
</style>
