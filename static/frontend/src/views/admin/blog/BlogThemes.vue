<template>
  <div class="page-container">
    <div class="page-header">
      <div>
        <h2>博客主题</h2>
        <p class="subtitle">内置主题只读；自定义主题作用于文章正文</p>
      </div>
      <div class="header-actions">
        <el-button round @click="$router.push('/admin/blog')">返回文章</el-button>
        <el-button type="primary" round @click="openCreate">新建自定义主题</el-button>
      </div>
    </div>

    <el-card class="section-card" shadow="never">
      <template #header><span class="section-title">内置主题</span></template>
      <div class="theme-grid">
        <div v-for="theme in builtInThemes" :key="theme.key" class="theme-card builtin">
          <div class="theme-name">{{ theme.name }}</div>
          <div class="theme-key">{{ theme.key }}</div>
          <span class="builtin-tag">内置</span>
        </div>
      </div>
    </el-card>

    <el-card class="section-card" shadow="never">
      <template #header><span class="section-title">掘金主题（社区开源）</span></template>
      <div class="theme-grid">
        <div v-for="theme in juejinThemes" :key="theme.key" class="theme-card builtin">
          <div class="theme-name">{{ theme.name }}</div>
          <div class="theme-key">{{ theme.key }}</div>
          <span class="builtin-tag">掘金</span>
        </div>
      </div>
    </el-card>

    <el-card class="section-card" shadow="never">
      <template #header><span class="section-title">自定义主题</span></template>
      <div v-if="customThemes.length" class="theme-grid">
        <div v-for="theme in customThemes" :key="theme.id" class="theme-card">
          <div class="theme-name">{{ theme.name }}</div>
          <div class="theme-key">{{ theme.key }}</div>
          <div class="theme-actions">
            <el-button link type="primary" @click="openEdit(theme)">编辑</el-button>
            <el-button link type="danger" @click="onDelete(theme)">删除</el-button>
          </div>
        </div>
      </div>
      <el-empty v-else description="还没有自定义主题" />
    </el-card>

    <el-dialog v-model="dialogVisible" :title="editing ? '编辑自定义主题' : '新建自定义主题'" width="min(900px, 92vw)" top="6vh" align-center>
      <div class="dialog-body">
        <div class="editor-pane">
          <el-form label-position="top">
            <el-form-item label="主题名称" required>
              <el-input v-model="form.name" maxlength="96" placeholder="例如：杂志排版" />
            </el-form-item>
            <el-form-item label="CSS（自动限定在文章正文作用域内）">
              <el-input
                v-model="form.css"
                type="textarea"
                :rows="18"
                class="css-input"
                placeholder="例如：&#10;h2 { font-family: Georgia, serif; }&#10;a { color: #8a5a2b; }"
              />
            </el-form-item>
          </el-form>
        </div>
        <div class="preview-pane">
          <div class="preview-title">实时预览</div>
          <div class="preview-box">
            <MarkdownViewer :content="sampleMarkdown" :theme="previewKey" />
          </div>
        </div>
      </div>
      <template #footer>
        <el-button round @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" round :loading="saving" @click="save">保存</el-button>
      </template>
    </el-dialog>

    <component :is="'style'" v-if="previewCss" v-html="previewCss" />
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import blogApi from '@/api/blog'
import { BUILT_IN_THEMES } from '@/utils/blogFormat'
import { JUEJIN_THEMES } from '@/utils/blogThemes'
import MarkdownViewer from '@/components/blog/MarkdownViewer.vue'

defineOptions({ name: 'AdminBlogThemes' })

const builtInThemes = BUILT_IN_THEMES
const juejinThemes = JUEJIN_THEMES
const customThemes = ref([])
const loading = ref(false)
const saving = ref(false)
const dialogVisible = ref(false)
const editing = ref(null)
const form = reactive({ name: '', css: '' })
const previewKey = 'custom-preview'

const sampleMarkdown = `# 示例标题

这是一段正文，用来预览自定义主题的字体、行高与强调色。你可以看到 **加粗文本**、[链接](/) 与 \`行内代码\`。

> 引用块也会应用主题样式。

## 二级标题

- 列表项一
- 列表项二

\`\`\`js
const hello = (name) => \`Hello, \${name}\`
\`\`\`
`

const previewCss = computed(() => {
  if (!form.css.trim()) return ''
  return `@scope (.blog-article[data-theme="${previewKey}"]) { ${form.css} }`
})

async function loadList() {
  loading.value = true
  try {
    const res = await blogApi.adminThemes()
    if (res.code === 0) customThemes.value = res.data || []
    else ElMessage.error(res.msg || '加载失败')
  } catch (e) {
    console.error('[blog-theme] load failed', e)
    ElMessage.error('加载主题失败')
  } finally {
    loading.value = false
  }
}

function openCreate() {
  editing.value = null
  form.name = ''
  form.css = ''
  dialogVisible.value = true
}

function openEdit(theme) {
  editing.value = theme
  form.name = theme.name
  form.css = theme.css || ''
  dialogVisible.value = true
}

async function save() {
  if (!form.name.trim()) {
    ElMessage.warning('请填写主题名称')
    return
  }
  saving.value = true
  try {
    const payload = { name: form.name.trim(), css: form.css }
    const res = editing.value
      ? await blogApi.updateTheme(editing.value.id, payload)
      : await blogApi.createTheme(payload)
    if (res.code === 0) {
      ElMessage.success('已保存')
      dialogVisible.value = false
      loadList()
    } else {
      ElMessage.error(res.msg || '保存失败')
    }
  } catch (e) {
    console.error('[blog-theme] save failed', e)
    ElMessage.error('保存失败')
  } finally {
    saving.value = false
  }
}

async function onDelete(theme) {
  try {
    await ElMessageBox.confirm(`确定删除主题「${theme.name}」？使用该主题的文章会回退到内置主题。`, '确认删除', {
      type: 'warning',
      confirmButtonText: '删除',
      cancelButtonText: '取消'
    })
  } catch {
    return
  }
  try {
    const res = await blogApi.removeTheme(theme.id)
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

.section-card {
  border-radius: 14px;
  margin-bottom: 16px;
}

.section-title {
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.theme-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: 12px;
}

.theme-card {
  position: relative;
  padding: 16px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 12px;
  background: var(--el-bg-color);
}

.theme-card.builtin {
  background: color-mix(in srgb, var(--el-color-primary) 4%, var(--el-bg-color));
}

.theme-name {
  font-size: 15px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.theme-key {
  margin-top: 6px;
  font-family: 'JetBrains Mono', Consolas, monospace;
  font-size: 12px;
  color: var(--el-text-color-placeholder);
}

.builtin-tag {
  position: absolute;
  top: 12px;
  right: 12px;
  font-size: 11px;
  padding: 2px 8px;
  border-radius: 999px;
  color: var(--el-color-primary);
  background: color-mix(in srgb, var(--el-color-primary) 10%, transparent);
}

.theme-actions {
  margin-top: 10px;
}

.dialog-body {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 24px;
  align-items: start;
}

.css-input :deep(.el-textarea__inner) {
  font-family: 'JetBrains Mono', Consolas, monospace;
  font-size: 12.5px;
  line-height: 1.7;
}

.preview-title {
  font-size: 13px;
  color: var(--el-text-color-secondary);
  margin-bottom: 8px;
}

.preview-box {
  max-height: 460px;
  overflow-y: auto;
  padding: 18px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 12px;
  background: var(--el-bg-color);
}

@media (max-width: 900px) {
  .dialog-body {
    grid-template-columns: 1fr;
  }
}

/* 窄屏：弹窗内边距与网格列都允许收缩，预览面板内部横向滚动而不是撑破弹窗 */
/* narrow screens: let the dialog paddings/grid tracks shrink; the preview scrolls internally */
@media (max-width: 768px) {
  :deep(.el-dialog__body) {
    padding: 12px;
  }

  .dialog-body {
    min-width: 0;
  }

  .dialog-body > * {
    min-width: 0;
  }

  .preview-box {
    overflow-x: auto;
  }
}
</style>
