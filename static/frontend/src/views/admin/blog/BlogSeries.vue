<template>
  <div class="page-container">
    <div class="page-header">
      <div>
        <h2>博客系列</h2>
        <p class="subtitle">按顺序组织连载内容</p>
      </div>
      <div class="header-actions">
        <el-button round @click="$router.push('/admin/blog')">返回文章</el-button>
        <el-button type="primary" round @click="openCreate">新建系列</el-button>
      </div>
    </div>

    <el-card class="table-card" shadow="never">
      <el-table :data="list" v-loading="loading" style="width: 100%">
        <el-table-column label="系列" min-width="220">
          <template #default="{ row }">
            <div class="series-cell">
              <span class="series-title">{{ row.title }}</span>
              <span class="series-slug">/{{ row.slug }}</span>
            </div>
          </template>
        </el-table-column>
        <el-table-column label="描述" min-width="260">
          <template #default="{ row }">
            <span class="muted">{{ row.description || '—' }}</span>
          </template>
        </el-table-column>
        <el-table-column label="文章数" width="100">
          <template #default="{ row }">
            <span class="muted">{{ row.articleCount }}</span>
          </template>
        </el-table-column>
        <el-table-column label="排序" width="90">
          <template #default="{ row }">
            <span class="muted">{{ row.sortOrder }}</span>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="150" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="openEdit(row)">编辑</el-button>
            <el-button link type="danger" @click="onDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
      <el-empty v-if="!loading && !list.length" description="还没有系列" />
    </el-card>

    <el-dialog v-model="dialogVisible" :title="editing ? '编辑系列' : '新建系列'" width="min(520px, 92vw)" align-center>
      <el-form :model="form" label-width="80px">
        <el-form-item label="标题" required>
          <el-input v-model="form.title" maxlength="200" placeholder="系列标题" />
        </el-form-item>
        <el-form-item label="Slug">
          <el-input v-model="form.slug" placeholder="留空自动生成拼音" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="form.description" type="textarea" :rows="3" maxlength="500" show-word-limit />
        </el-form-item>
        <el-form-item label="排序">
          <el-input-number v-model="form.sortOrder" :min="0" :max="9999" controls-position="right" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button round @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" round :loading="saving" @click="save">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import blogApi from '@/api/blog'

defineOptions({ name: 'AdminBlogSeries' })

const list = ref([])
const loading = ref(false)
const saving = ref(false)
const dialogVisible = ref(false)
const editing = ref(null)
const form = reactive({ title: '', slug: '', description: '', sortOrder: 0 })

async function loadList() {
  loading.value = true
  try {
    const res = await blogApi.adminSeries()
    if (res.code === 0) list.value = res.data || []
    else ElMessage.error(res.msg || '加载失败')
  } catch (e) {
    console.error('[blog-series] load failed', e)
    ElMessage.error('加载系列失败')
  } finally {
    loading.value = false
  }
}

function openCreate() {
  editing.value = null
  Object.assign(form, { title: '', slug: '', description: '', sortOrder: list.value.length })
  dialogVisible.value = true
}

function openEdit(row) {
  editing.value = row
  Object.assign(form, {
    title: row.title,
    slug: row.slug,
    description: row.description || '',
    sortOrder: row.sortOrder || 0
  })
  dialogVisible.value = true
}

async function save() {
  if (!form.title.trim()) {
    ElMessage.warning('请填写系列标题')
    return
  }
  saving.value = true
  try {
    const payload = {
      title: form.title.trim(),
      slug: form.slug.trim() || undefined,
      description: form.description,
      sortOrder: form.sortOrder
    }
    const res = editing.value
      ? await blogApi.updateSeries(editing.value.id, payload)
      : await blogApi.createSeries(payload)
    if (res.code === 0) {
      ElMessage.success('已保存')
      dialogVisible.value = false
      loadList()
    } else {
      ElMessage.error(res.msg || '保存失败')
    }
  } catch (e) {
    console.error('[blog-series] save failed', e)
    ElMessage.error('保存失败')
  } finally {
    saving.value = false
  }
}

async function onDelete(row) {
  try {
    await ElMessageBox.confirm(`确定删除系列「${row.title}」？系列内文章会保留，仅解除关联。`, '确认删除', {
      type: 'warning',
      confirmButtonText: '删除',
      cancelButtonText: '取消'
    })
  } catch {
    return
  }
  try {
    const res = await blogApi.removeSeries(row.id)
    if (res.code === 0) {
      ElMessage.success('已删除')
      loadList()
    } else {
      ElMessage.error(res.msg || '删除失败')
    }
  } catch (e) {
    ElMessage.error('删除失败')
  }
}

onMounted(loadList)
</script>

<style scoped>
.page-container {
  padding: 24px;
}

.page-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 20px;
}

.page-header h2 {
  margin: 0;
  color: var(--el-text-color-primary);
}

.subtitle {
  margin: 4px 0 0;
  font-size: 13px;
  color: var(--el-text-color-secondary);
}

.header-actions {
  display: flex;
  gap: 8px;
}

.table-card {
  border-radius: 14px;
  box-shadow: 0 6px 24px rgba(0, 0, 0, 0.04);
}

.series-cell {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.series-title {
  color: var(--el-text-color-primary);
  font-weight: 500;
}

.series-slug {
  font-size: 12px;
  color: var(--el-text-color-placeholder);
  font-family: 'JetBrains Mono', Consolas, monospace;
}

.muted {
  color: var(--el-text-color-secondary);
  font-size: 13px;
}
</style>
