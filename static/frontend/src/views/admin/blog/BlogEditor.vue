<template>
  <div class="editor-page">
    <header class="editor-topbar">
      <div class="topbar-left">
        <el-button text @click="goBack">← 返回</el-button>
        <span class="topbar-title">{{ isEdit ? '编辑文章' : '新建文章' }}</span>
        <el-tag v-if="form.status" size="small" :type="statusType(form.status)" round>{{ statusText(form.status) }}</el-tag>
        <span v-if="dirty" class="dirty-dot">未保存</span>
      </div>
      <div class="topbar-actions">
        <el-button v-if="isEdit" round @click="openVersions">版本</el-button>
        <el-button round @click="triggerImport">导入 .md</el-button>
        <el-button round @click="exportMarkdown">导出 .md</el-button>
        <el-button round :loading="saving" @click="save(false)">保存草稿</el-button>
        <el-button type="primary" round :loading="saving" @click="save(true)">保存并发布</el-button>
      </div>
    </header>

    <div class="editor-body">
      <main class="editor-main">
        <el-input v-model="form.title" class="title-input" placeholder="文章标题" @input="markDirty" />
        <MarkdownInput
          v-model="form.contentMd"
          :rows="26"
          placeholder="开始写作… 支持 Markdown、代码高亮、mermaid 与 [[wiki:slug|双链]]"
          @update:model-value="markDirty"
        />
      </main>

      <aside class="editor-side">
        <el-card shadow="never" class="side-card">
          <template #header><span class="side-title">发布设置</span></template>
          <el-form label-position="top" class="side-form">
            <el-form-item label="URL 标识（slug）">
              <el-input v-model="form.slug" placeholder="留空自动生成拼音" @input="markDirty" />
            </el-form-item>
            <el-form-item label="摘要">
              <el-input v-model="form.summary" type="textarea" :rows="3" maxlength="500" show-word-limit @input="markDirty" />
            </el-form-item>
            <el-form-item label="封面">
              <MediaUploader
                v-model="form.coverUrl"
                media-type="image"
                :max-size="5"
                width="100%"
                height="132px"
                placeholder="上传封面"
                @change="markDirty"
              />
            </el-form-item>
            <el-form-item label="可见性">
              <el-select v-model="form.visibility" class="full" @change="markDirty">
                <el-option label="公开" value="public" />
                <el-option label="仅自己可见" value="private" />
                <el-option label="密码访问" value="password" />
              </el-select>
            </el-form-item>
            <el-form-item v-if="form.visibility === 'password'" label="访问密码">
              <el-input
                v-model="form.password"
                type="password"
                show-password
                :placeholder="isEdit ? '留空保持不变' : '设置访问密码'"
                @input="markDirty"
              />
            </el-form-item>
          </el-form>
        </el-card>

        <el-card shadow="never" class="side-card">
          <template #header><span class="side-title">组织与样式</span></template>
          <el-form label-position="top" class="side-form">
            <el-form-item label="系列">
              <el-select v-model="form.seriesId" clearable class="full" placeholder="不归属系列" @change="markDirty">
                <el-option v-for="s in seriesList" :key="s.id" :label="s.title" :value="s.id" />
              </el-select>
            </el-form-item>
            <el-form-item label="系列内顺序">
              <el-input-number v-model="form.seriesOrder" :min="0" :max="999" controls-position="right" class="full" @change="markDirty" />
            </el-form-item>
            <el-form-item label="标签（最多 8 个）">
              <el-select
                v-model="form.tags"
                multiple
                filterable
                allow-create
                default-first-option
                class="full"
                placeholder="选择或输入新标签"
                @change="markDirty"
              >
                <el-option v-for="tag in tagOptions" :key="tag" :label="tag" :value="tag" />
              </el-select>
            </el-form-item>
            <el-form-item label="正文主题">
              <el-select v-model="form.themeKey" class="full" @change="markDirty">
                <el-option v-for="theme in themeOptions" :key="theme.key" :label="theme.name" :value="theme.key" />
              </el-select>
            </el-form-item>
            <el-form-item label="知识库联动">
              <div class="switch-row">
                <span class="switch-label">允许汇入个人知识库</span>
                <el-switch v-model="form.allowIngest" @change="markDirty" />
              </div>
              <p class="hint">仅公开文章可汇入；汇入后进入草稿审核流程。</p>
            </el-form-item>
          </el-form>
        </el-card>

        <div v-if="isEdit" class="side-meta">
          <span>ID {{ articleId }}</span>
          <span>{{ formatViews(form.views) }} 阅读</span>
        </div>
      </aside>
    </div>

    <input ref="fileInput" type="file" accept=".md,.markdown,text/markdown" hidden @change="onFileChange" />

    <el-dialog v-model="versionsVisible" title="发布快照" width="640px" align-center>
      <el-table :data="versions" v-loading="versionsLoading" style="width: 100%">
        <el-table-column label="版本" width="80">
          <template #default="{ row }">v{{ row.version }}</template>
        </el-table-column>
        <el-table-column label="标题" min-width="220">
          <template #default="{ row }">{{ row.title }}</template>
        </el-table-column>
        <el-table-column label="时间" width="150">
          <template #default="{ row }">{{ formatDate(row.createTime, true) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="90">
          <template #default="{ row }">
            <el-button link type="primary" @click="restoreVersion(row)">恢复</el-button>
          </template>
        </el-table-column>
      </el-table>
      <el-empty v-if="!versionsLoading && !versions.length" description="还没有发布快照" />
    </el-dialog>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import blogApi from '@/api/blog'
import { BUILT_IN_THEMES, formatDate, formatViews } from '@/utils/blogFormat'
import MarkdownInput from '@/components/common/MarkdownInput.vue'
import MediaUploader from '@/components/common/MediaUploader.vue'

defineOptions({ name: 'AdminBlogEditor' })

const route = useRoute()
const router = useRouter()

const articleId = computed(() => Number(route.params.id) || 0)
const isEdit = computed(() => articleId.value > 0)

const saving = ref(false)
const dirty = ref(false)
const fileInput = ref(null)
const seriesList = ref([])
const tagOptions = ref([])
const customThemes = ref([])
const versionsVisible = ref(false)
const versionsLoading = ref(false)
const versions = ref([])
const form = reactive({
  title: '',
  slug: '',
  summary: '',
  coverUrl: '',
  contentMd: '',
  visibility: 'public',
  password: '',
  seriesId: 0,
  seriesOrder: 0,
  themeKey: 'minimal',
  allowIngest: false,
  tags: [],
  status: '',
  views: 0
})

const themeOptions = computed(() => [
  ...BUILT_IN_THEMES,
  ...customThemes.value.map((t) => ({ key: t.key, name: t.name }))
])

function statusText(value) {
  return { draft: '草稿', published: '已发布', archived: '已归档' }[value] || value
}

function statusType(value) {
  return { draft: 'info', published: 'success', archived: 'warning' }[value] || 'info'
}

function markDirty() {
  dirty.value = true
}

function goBack() {
  router.push('/admin/blog')
}

async function loadOptions() {
  try {
    const [seriesRes, tagsRes, themesRes] = await Promise.all([
      blogApi.adminSeries(),
      blogApi.tags(),
      blogApi.themes()
    ])
    if (seriesRes.code === 0) seriesList.value = seriesRes.data || []
    if (tagsRes.code === 0) tagOptions.value = (tagsRes.data || []).map((t) => t.name)
    if (themesRes.code === 0) customThemes.value = themesRes.data || []
  } catch (e) {
    console.error('[blog-editor] load options failed', e)
  }
}

async function loadArticle() {
  if (!isEdit.value) return
  try {
    const res = await blogApi.adminGet(articleId.value)
    if (res.code !== 0) {
      ElMessage.error(res.msg || '文章不存在')
      return
    }
    const data = res.data
    Object.assign(form, {
      title: data.title || '',
      slug: data.slug || '',
      summary: data.summary || '',
      coverUrl: data.coverUrl || '',
      contentMd: data.contentMd || '',
      visibility: data.visibility || 'public',
      password: '',
      seriesId: data.seriesId || 0,
      seriesOrder: data.seriesOrder || 0,
      themeKey: data.themeKey || 'minimal',
      allowIngest: Boolean(data.allowIngest),
      tags: (data.tags || []).map((t) => t.name),
      status: data.status || '',
      views: data.views || 0
    })
    dirty.value = false
  } catch (e) {
    console.error('[blog-editor] load article failed', e)
    ElMessage.error('加载文章失败')
  }
}

async function save(publish) {
  if (!form.title.trim()) {
    ElMessage.warning('请先填写标题')
    return
  }
  if (form.visibility === 'password' && !isEdit.value && !form.password) {
    ElMessage.warning('密码文章需要设置访问密码')
    return
  }
  saving.value = true
  try {
    const payload = {
      title: form.title.trim(),
      slug: form.slug.trim() || undefined,
      summary: form.summary,
      coverUrl: form.coverUrl,
      contentMd: form.contentMd,
      visibility: form.visibility,
      password: form.password || undefined,
      seriesId: form.seriesId || 0,
      seriesOrder: form.seriesOrder || 0,
      themeKey: form.themeKey,
      allowIngest: form.allowIngest,
      tags: form.tags
    }
    const res = isEdit.value ? await blogApi.update(articleId.value, payload) : await blogApi.create(payload)
    if (res.code !== 0) {
      ElMessage.error(res.msg || '保存失败')
      return
    }
    const id = res.data?.id || articleId.value
    let final = res.data
    if (publish && id) {
      const publishRes = await blogApi.publish(id)
      if (publishRes.code !== 0) {
        ElMessage.error(publishRes.msg || '发布失败，已保存为草稿')
        return
      }
      final = publishRes.data
    }
    form.status = final?.status || (publish ? 'published' : 'draft')
    form.slug = final?.slug || form.slug
    form.password = ''
    dirty.value = false
    ElMessage.success(publish ? '已保存并发布' : '已保存')
    if (!isEdit.value && id) {
      router.replace(`/admin/blog/editor/${id}`)
    }
  } catch (e) {
    console.error('[blog-editor] save failed', e)
    ElMessage.error('保存失败')
  } finally {
    saving.value = false
  }
}

async function openVersions() {
  versionsVisible.value = true
  versionsLoading.value = true
  try {
    const res = await blogApi.versions(articleId.value)
    if (res.code === 0) versions.value = res.data || []
    else ElMessage.error(res.msg || '加载版本失败')
  } catch (e) {
    console.error('[blog-editor] load versions failed', e)
    ElMessage.error('加载版本失败')
  } finally {
    versionsLoading.value = false
  }
}

async function restoreVersion(row) {
  try {
    await ElMessageBox.confirm(`确定恢复到 v${row.version}？当前内容会先保存为一份新快照。`, '确认恢复', {
      type: 'warning',
      confirmButtonText: '恢复',
      cancelButtonText: '取消'
    })
  } catch {
    return
  }
  try {
    const res = await blogApi.restoreVersion(articleId.value, row.id)
    if (res.code === 0) {
      ElMessage.success('已恢复')
      versionsVisible.value = false
      await loadArticle()
      dirty.value = false
    } else {
      ElMessage.error(res.msg || '恢复失败')
    }
  } catch (e) {
    console.error('[blog-editor] restore failed', e)
    ElMessage.error('恢复失败')
  }
}

function triggerImport() {
  fileInput.value?.click()
}

async function onFileChange(event) {
  const file = event.target.files?.[0]
  if (!file) return
  try {
    const text = await file.text()
    const { frontMatter, body } = parseFrontMatter(text)
    form.contentMd = body
    if (frontMatter.title) form.title = frontMatter.title
    if (frontMatter.slug) form.slug = frontMatter.slug
    if (frontMatter.summary) form.summary = frontMatter.summary
    if (frontMatter.tags) form.tags = frontMatter.tags.split(',').map((t) => t.trim()).filter(Boolean)
    dirty.value = true
    ElMessage.success('已导入 Markdown')
  } catch (e) {
    console.error('[blog-editor] import failed', e)
    ElMessage.error('导入失败')
  } finally {
    event.target.value = ''
  }
}

function parseFrontMatter(text) {
  const match = /^---\r?\n([\s\S]*?)\r?\n---\r?\n?/.exec(text)
  if (!match) return { frontMatter: {}, body: text }
  const frontMatter = {}
  for (const line of match[1].split(/\r?\n/)) {
    const idx = line.indexOf(':')
    if (idx <= 0) continue
    frontMatter[line.slice(0, idx).trim()] = line.slice(idx + 1).trim().replace(/^["']|["']$/g, '')
  }
  return { frontMatter, body: text.slice(match[0].length) }
}

function exportMarkdown() {
  const tags = form.tags.join(', ')
  const frontMatter = [
    '---',
    `title: ${form.title || ''}`,
    `slug: ${form.slug || ''}`,
    `summary: ${form.summary || ''}`,
    `tags: ${tags}`,
    '---',
    ''
  ].join('\n')
  const blob = new Blob([frontMatter + form.contentMd], { type: 'text/markdown;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = `${form.slug || 'post'}.md`
  link.click()
  URL.revokeObjectURL(url)
}

onMounted(async () => {
  await loadOptions()
  await loadArticle()
})
</script>

<style scoped>
.editor-page {
  height: 100vh;
  display: flex;
  flex-direction: column;
  background: var(--el-bg-color-page);
}

.editor-topbar {
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  height: 60px;
  padding: 0 20px;
  background: var(--el-bg-color);
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.topbar-left {
  display: flex;
  align-items: center;
  gap: 12px;
  min-width: 0;
}

.topbar-title {
  font-size: 16px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.dirty-dot {
  font-size: 12px;
  color: var(--el-color-warning);
}

.topbar-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

.editor-body {
  flex: 1;
  min-height: 0;
  display: flex;
  gap: 18px;
  padding: 18px 20px 24px;
  overflow: hidden;
}

.editor-main {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 12px;
  overflow-y: auto;
  padding-right: 4px;
}

.title-input :deep(.el-input__inner) {
  height: 52px;
  font-size: 24px;
  font-weight: 600;
  letter-spacing: -0.02em;
}

.editor-side {
  width: 320px;
  flex-shrink: 0;
  overflow-y: auto;
  padding-right: 4px;
}

.side-card {
  border-radius: 14px;
  margin-bottom: 14px;
}

.side-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.side-form :deep(.el-form-item) {
  margin-bottom: 16px;
}

.full {
  width: 100%;
}

.switch-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  width: 100%;
  gap: 12px;
}

.switch-label {
  font-size: 13px;
  color: var(--el-text-color-regular);
}

.hint {
  margin: 6px 0 0;
  font-size: 12px;
  line-height: 1.6;
  color: var(--el-text-color-placeholder);
}

.side-meta {
  display: flex;
  justify-content: space-between;
  padding: 4px 6px;
  font-size: 12px;
  color: var(--el-text-color-placeholder);
}

@media (max-width: 1100px) {
  .editor-body {
    flex-direction: column;
    overflow-y: auto;
  }

  .editor-main {
    overflow: visible;
  }

  .editor-side {
    width: 100%;
    overflow: visible;
  }
}
</style>
