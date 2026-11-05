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
        <el-tooltip
          :disabled="form.allowIngest"
          content="请先在右侧发布设置中开启「允许汇入博客知识库」"
          placement="bottom"
        >
          <span class="ingest-btn-wrap">
            <el-button
              v-if="isEdit && form.status === 'published' && form.visibility === 'public'"
              round
              :loading="aiLoading === 'ingest'"
              :disabled="!form.allowIngest"
              @click="ingestWiki"
            >
              汇入知识库
            </el-button>
          </span>
        </el-tooltip>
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
          :ai-rewrite-handler="openAiRewrite"
          :upload-images="uploadImages"
          :preview-theme="form.themeKey"
          :preview-css="previewCustomCss"
          :preview-code-theme="form.codeTheme"
          @update:model-value="markDirty"
        />
      </main>

      <aside class="editor-side">
        <el-card shadow="never" class="side-card ai-card">
          <template #header><span class="side-title">AI 写作助手</span></template>
          <div class="ai-actions">
            <el-button round size="small" :loading="aiLoading === 'summary'" @click="generateSummary">生成摘要</el-button>
            <el-button round size="small" :loading="aiLoading === 'tags'" @click="generateTags">生成标签</el-button>
            <el-button round size="small" :loading="aiLoading === 'titles'" @click="generateTitles">生成标题</el-button>
            <el-button round size="small" @click="openDraft">从知识库生成初稿</el-button>
          </div>
          <p class="hint">选中文本后点击工具栏「AI 改写」；生成后以行内对比呈现在正文里（红=被修改的原文行，绿=新增行）。鼠标悬停改动行可在其右侧单独「接受 / 拒绝」，编辑器右下角支持「全部接受 / 全部拒绝」。</p>
        </el-card>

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
              <el-select v-model="form.themeKey" class="full" filterable @change="markDirty">
                <el-option-group v-for="group in themeGroups" :key="group.label" :label="group.label">
                  <el-option v-for="theme in group.options" :key="theme.key" :label="theme.name" :value="theme.key" />
                </el-option-group>
              </el-select>
            </el-form-item>
            <el-form-item label="代码高亮">
              <el-select v-model="form.codeTheme" class="full" filterable clearable placeholder="跟随正文主题" @change="markDirty">
                <el-option label="跟随正文主题" value="" />
                <el-option v-for="item in codeThemes" :key="item.key" :label="item.name" :value="item.key" />
              </el-select>
            </el-form-item>
            <el-form-item label="知识库联动">
              <div class="switch-row">
                <span class="switch-label">允许汇入博客知识库</span>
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

    <el-dialog
      v-model="rewriteVisible"
      title="AI 改写选中内容"
      width="620px"
      align-center
      :close-on-click-modal="false"
    >
      <div class="rewrite-pane">
        <div class="rewrite-label">选中内容</div>
        <div class="rewrite-text">{{ rewriteSelection }}</div>
      </div>
      <el-form label-position="top" class="rewrite-form">
        <el-form-item label="修改要求">
          <el-input
            v-model="rewriteInstruction"
            type="textarea"
            :rows="3"
            placeholder="例如：改得更简洁、补充一个例子、调整为更口语化的表达、保留技术细节但降低语气强度…"
            @keydown.ctrl.enter.prevent="runRewrite"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button round @click="rewriteVisible = false">取消</el-button>
        <el-button type="primary" round :loading="rewriteLoading" @click="runRewrite">生成改写</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="titlesVisible" title="标题候选" width="520px" align-center>
      <div class="candidate-list">
        <button v-for="(item, index) in titleCandidates" :key="index" type="button" class="candidate-item" @click="applyTitle(item)">
          {{ item }}
        </button>
      </div>
      <el-empty v-if="!titleCandidates.length" description="暂无候选标题" />
    </el-dialog>

    <el-dialog v-model="draftVisible" title="从知识库生成初稿" width="620px" align-center>
      <el-form label-position="top">
        <el-form-item label="选择知识库页面（仅已发布）">
          <el-select
            v-model="selectedWikiIds"
            multiple
            filterable
            class="full"
            :loading="wikiLoading"
            placeholder="选择页面"
          >
            <el-option v-for="page in wikiPages" :key="page.id" :label="page.title" :value="page.id">
              <span>{{ page.title }}</span>
              <span class="option-type">{{ page.pageType }}</span>
            </el-option>
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button round @click="draftVisible = false">取消</el-button>
        <el-button type="primary" round :loading="aiLoading === 'draft'" :disabled="!selectedWikiIds.length" @click="runDraft">
          生成初稿
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import blogApi from '@/api/blog'
import wikiApi from '@/api/wiki'
import { BUILT_IN_THEMES, formatDate, formatViews } from '@/utils/blogFormat'
import { JUEJIN_THEMES, CODE_THEMES } from '@/utils/blogThemes'
import MarkdownInput from '@/components/common/MarkdownInput.vue'
import MediaUploader from '@/components/common/MediaUploader.vue'
import { uploadFileToOSS } from '@/utils/ossUpload'

defineOptions({ name: 'AdminBlogEditor' })

const route = useRoute()
const router = useRouter()

const articleId = computed(() => Number(route.params.id) || 0)
const isEdit = computed(() => articleId.value > 0)
const autosaveKey = computed(() => `blog_autosave:${articleId.value || 'new'}`)

const saving = ref(false)
const dirty = ref(false)
const fileInput = ref(null)
let autosaveTimer = null
const seriesList = ref([])
const tagOptions = ref([])
const customThemes = ref([])
const codeThemes = CODE_THEMES
const versionsVisible = ref(false)
const versionsLoading = ref(false)
const versions = ref([])
const aiLoading = ref('')
const titlesVisible = ref(false)
const titleCandidates = ref([])
const polishVisible = ref(false)
const polishInput = ref('')
const polishResult = ref('')
const polishing = ref(false)
const rewriteVisible = ref(false)
const rewriteSelection = ref('')
const rewriteInstruction = ref('')
const rewriteLoading = ref(false)
let rewriteApply = null
const draftVisible = ref(false)
const wikiPages = ref([])
const wikiLoading = ref(false)
const selectedWikiIds = ref([])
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
  codeTheme: '',
  allowIngest: false,
  tags: [],
  status: '',
  views: 0
})

const themeGroups = computed(() => [
  { label: '内置主题', options: BUILT_IN_THEMES },
  { label: '掘金主题', options: JUEJIN_THEMES },
  ...(customThemes.value.length
    ? [{ label: '自定义主题', options: customThemes.value.map((t) => ({ key: t.key, name: t.name })) }]
    : [])
])

const previewCustomCss = computed(() => {
  const custom = customThemes.value.find((t) => t.key === form.themeKey)
  return custom?.css || ''
})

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
      codeTheme: data.codeTheme || '',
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
      codeTheme: form.codeTheme,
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
    try {
      localStorage.removeItem(autosaveKey.value)
    } catch {
      // 忽略
    }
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

async function generateSummary() {
  if (!form.contentMd.trim()) {
    ElMessage.warning('请先填写正文')
    return
  }
  aiLoading.value = 'summary'
  try {
    const res = await blogApi.aiSummary(form.title, form.contentMd)
    if (res.code === 0) {
      form.summary = res.data?.summary || ''
      dirty.value = true
      ElMessage.success('已生成摘要')
    } else {
      ElMessage.error(res.msg || '生成失败')
    }
  } catch (e) {
    console.error('[blog-editor] ai summary failed', e)
    ElMessage.error('生成摘要失败')
  } finally {
    aiLoading.value = ''
  }
}

async function generateTags() {
  if (!form.contentMd.trim()) {
    ElMessage.warning('请先填写正文')
    return
  }
  aiLoading.value = 'tags'
  try {
    const res = await blogApi.aiTags(form.title, form.contentMd)
    if (res.code === 0) {
      const merged = [...form.tags]
      for (const tag of res.data?.tags || []) {
        if (!merged.includes(tag) && merged.length < 8) merged.push(tag)
      }
      form.tags = merged
      dirty.value = true
      ElMessage.success('已追加标签')
    } else {
      ElMessage.error(res.msg || '生成失败')
    }
  } catch (e) {
    console.error('[blog-editor] ai tags failed', e)
    ElMessage.error('生成标签失败')
  } finally {
    aiLoading.value = ''
  }
}

async function generateTitles() {
  if (!form.contentMd.trim()) {
    ElMessage.warning('请先填写正文')
    return
  }
  aiLoading.value = 'titles'
  try {
    const res = await blogApi.aiTitles(form.contentMd)
    if (res.code === 0) {
      titleCandidates.value = res.data?.titles || []
      titlesVisible.value = true
    } else {
      ElMessage.error(res.msg || '生成失败')
    }
  } catch (e) {
    console.error('[blog-editor] ai titles failed', e)
    ElMessage.error('生成标题失败')
  } finally {
    aiLoading.value = ''
  }
}

function applyTitle(title) {
  form.title = title
  dirty.value = true
  titlesVisible.value = false
}

function openAiRewrite(payload) {
  if (payload?.empty) {
    ElMessage.warning('请先在编辑器中选中要修改的文本')
    return
  }
  rewriteSelection.value = payload.text
  rewriteApply = payload.apply
  rewriteInstruction.value = ''
  rewriteVisible.value = true
}

async function runRewrite() {
  if (!rewriteInstruction.value.trim()) {
    ElMessage.warning('请填写修改要求')
    return
  }
  rewriteLoading.value = true
  try {
    const res = await blogApi.aiRewrite({
      text: rewriteSelection.value,
      instruction: rewriteInstruction.value.trim(),
      title: form.title
    })
    if (res.code !== 0) {
      ElMessage.error(res.msg || '改写失败')
      return
    }
    // 生成成功后直接应用到编辑器，行内 diff 里决定去留
    const applyFn = rewriteApply
    const text = res.data?.text || ''
    rewriteVisible.value = false
    const mode = await applyFn(text)
    if (mode === 'accepted') {
      dirty.value = true
      ElMessage.success('已应用改写')
    } else {
      ElMessage.info('已拒绝本次改写，原文已还原')
    }
  } catch (e) {
    console.error('[blog-editor] ai rewrite failed', e)
    ElMessage.error('改写失败')
  } finally {
    rewriteLoading.value = false
  }
}

function openPolish() {
  polishInput.value = ''
  polishResult.value = ''
  polishVisible.value = true
}

async function runPolish() {
  if (!polishInput.value.trim()) {
    ElMessage.warning('请粘贴需要润色的文本')
    return
  }
  polishing.value = true
  try {
    const res = await blogApi.aiPolish(polishInput.value)
    if (res.code === 0) polishResult.value = res.data?.text || ''
    else ElMessage.error(res.msg || '润色失败')
  } catch (e) {
    console.error('[blog-editor] ai polish failed', e)
    ElMessage.error('润色失败')
  } finally {
    polishing.value = false
  }
}

function applyPolish() {
  if (!polishResult.value) return
  form.contentMd = `${form.contentMd.trimEnd()}\n\n${polishResult.value}\n`
  dirty.value = true
  polishVisible.value = false
  ElMessage.success('已插入正文')
}

async function openDraft() {
  draftVisible.value = true
  if (wikiPages.value.length) return
  wikiLoading.value = true
  try {
    const res = await wikiApi.listPublished(1, 200, '', '')
    if (res.code === 0) wikiPages.value = res.data?.list || []
  } catch (e) {
    console.error('[blog-editor] load wiki pages failed', e)
    ElMessage.error('加载知识库页面失败')
  } finally {
    wikiLoading.value = false
  }
}

async function runDraft() {
  if (!selectedWikiIds.value.length) return
  if (form.contentMd.trim()) {
    try {
      await ElMessageBox.confirm('生成初稿会替换当前正文，是否继续？', '确认生成', {
        type: 'warning',
        confirmButtonText: '继续',
        cancelButtonText: '取消'
      })
    } catch {
      return
    }
  }
  aiLoading.value = 'draft'
  try {
    const res = await blogApi.aiDraftFromWiki(selectedWikiIds.value)
    if (res.code === 0) {
      form.contentMd = res.data?.markdown || ''
      dirty.value = true
      draftVisible.value = false
      ElMessage.success('已生成初稿，请人工校对')
    } else {
      ElMessage.error(res.msg || '生成失败')
    }
  } catch (e) {
    console.error('[blog-editor] ai draft failed', e)
    ElMessage.error('生成初稿失败')
  } finally {
    aiLoading.value = ''
  }
}

async function ingestWiki() {
  try {
    await ElMessageBox.confirm('将把当前文章提交到博客知识库编译，编译完成后需审核草稿。是否继续？', '汇入知识库', {
      type: 'warning',
      confirmButtonText: '汇入',
      cancelButtonText: '取消'
    })
  } catch {
    return
  }
  aiLoading.value = 'ingest'
  try {
    const res = await blogApi.ingestWiki(articleId.value)
    if (res.code === 0) {
      if (res.data?.skipped) ElMessage.info(res.data?.message || '内容未变化，无需重复汇入')
      else ElMessage.success('已提交编译，可回到文章列表查看进度并去审核')
    } else {
      ElMessage.error(res.msg || '汇入失败')
    }
  } catch (e) {
    console.error('[blog-editor] ingest failed', e)
    ElMessage.error('汇入失败')
  } finally {
    aiLoading.value = ''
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

// bytemd 原生图片上传：工具栏选择文件、粘贴、拖拽都会走这里
async function uploadImages(files) {
  const results = []
  for (const file of files || []) {
    if (!file || !String(file.type || '').startsWith('image/')) continue
    if (file.size > 10 * 1024 * 1024) {
      ElMessage.warning(`${file.name || '图片'} 超过 10MB，已跳过`)
      continue
    }
    try {
      const { url } = await uploadFileToOSS(file, { keyPrefix: 'blog/content' })
      results.push({
        url,
        alt: (file.name || 'image').replace(/\.[^.]+$/, ''),
        title: ''
      })
    } catch (e) {
      console.error('[blog-editor] upload image failed', e)
      ElMessage.error(e?.message || '图片上传失败')
    }
  }
  return results
}

function saveLocalDraft() {
  if (!dirty.value) return
  try {
    const snapshot = { ...form }
    delete snapshot.password
    localStorage.setItem(autosaveKey.value, JSON.stringify({ form: snapshot, savedAt: Date.now() }))
  } catch {
    // localStorage 不可用时忽略
  }
}

async function restoreLocalDraft() {
  let raw = null
  try {
    raw = localStorage.getItem(autosaveKey.value)
  } catch {
    return
  }
  if (!raw) return
  let parsed
  try {
    parsed = JSON.parse(raw)
  } catch {
    return
  }
  if (!parsed?.form || (!parsed.form.title && !parsed.form.contentMd)) return
  try {
    await ElMessageBox.confirm('发现本地未保存的草稿，是否恢复？', '恢复草稿', {
      type: 'info',
      confirmButtonText: '恢复',
      cancelButtonText: '丢弃'
    })
    Object.assign(form, parsed.form, { password: '' })
    dirty.value = true
    ElMessage.success('已恢复本地草稿')
  } catch {
    try {
      localStorage.removeItem(autosaveKey.value)
    } catch {
      // 忽略
    }
  }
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
  await restoreLocalDraft()
  autosaveTimer = setInterval(saveLocalDraft, 30000)
})

onBeforeUnmount(() => {
  if (autosaveTimer) clearInterval(autosaveTimer)
  saveLocalDraft()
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

/* tooltip 需要包一层非 disabled 元素，disabled 的 button 不触发 hover */
.ingest-btn-wrap {
  display: inline-flex;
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

.ai-card :deep(.el-card__body) {
  padding-top: 14px;
}

.ai-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.ai-actions .el-button {
  margin-left: 0;
}

.rewrite-body {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px;
}

.rewrite-pane {
  display: flex;
  flex-direction: column;
  gap: 8px;
  min-width: 0;
}

.rewrite-label {
  font-size: 12px;
  letter-spacing: 0.1em;
  color: var(--el-text-color-placeholder);
}

.rewrite-text {
  max-height: 280px;
  overflow-y: auto;
  padding: 14px 16px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 12px;
  background: var(--el-fill-color-lighter);
  color: var(--el-text-color-regular);
  font-size: 13.5px;
  line-height: 1.75;
  white-space: pre-wrap;
  word-break: break-word;
}

.rewrite-text.result {
  background: color-mix(in srgb, var(--el-color-primary) 5%, var(--el-bg-color));
  border-color: color-mix(in srgb, var(--el-color-primary) 25%, transparent);
  color: var(--el-text-color-primary);
}

.rewrite-form {
  margin-top: 16px;
}

.candidate-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.candidate-item {
  padding: 10px 14px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 10px;
  background: var(--el-bg-color);
  color: var(--el-text-color-primary);
  text-align: left;
  font-size: 14px;
  cursor: pointer;
  transition: all 0.2s ease;
}

.candidate-item:hover {
  color: var(--el-color-primary);
  border-color: color-mix(in srgb, var(--el-color-primary) 45%, transparent);
  background: color-mix(in srgb, var(--el-color-primary) 4%, var(--el-bg-color));
}

.option-type {
  float: right;
  margin-left: 12px;
  font-size: 11px;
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
  .rewrite-body {
    grid-template-columns: 1fr;
  }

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
