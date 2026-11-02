<template>
  <div class="wiki-admin">
    <el-card class="wiki-card" shadow="never">
      <template #header>
        <div class="card-header">
          <div class="header-title">
            <el-icon class="title-icon"><Collection /></el-icon>
            <span>知识库管理</span>
          </div>
          <div class="header-actions">
            <el-select v-model="kbId" size="small" class="kb-select" placeholder="选择知识库">
              <el-option
                v-for="kb in kbs"
                :key="kb.id"
                :label="`${kb.name}${kb.visibility === 'public' ? ' · 公开' : ' · 私有'}`"
                :value="kb.id"
              />
            </el-select>
            <el-button size="small" round @click="kbDialogVisible = true">新建知识库</el-button>
          </div>
        </div>
      </template>

      <el-tabs v-model="activeTab" class="wiki-tabs" @tab-change="handleTabChange">
        <el-tab-pane name="sources">
          <template #label>
            <span class="tab-label"><el-icon><Files /></el-icon> 源管理</span>
          </template>
          <SourcePanel ref="sourceRef" :kb-id="kbId" />
        </el-tab-pane>
        <el-tab-pane name="drafts">
          <template #label>
            <span class="tab-label"><el-icon><EditPen /></el-icon> 草稿审核</span>
          </template>
          <DraftPanel ref="draftRef" :kb-id="kbId" />
        </el-tab-pane>
        <el-tab-pane name="pages">
          <template #label>
            <span class="tab-label"><el-icon><Reading /></el-icon> 已发布页</span>
          </template>
          <PagePanel ref="pageRef" :kb-id="kbId" />
        </el-tab-pane>
        <el-tab-pane name="graph">
          <template #label>
            <span class="tab-label"><el-icon><Share /></el-icon> 知识图谱</span>
          </template>
          <GraphPanel ref="graphRef" :kb-id="kbId" />
        </el-tab-pane>
      </el-tabs>
    </el-card>

    <el-dialog v-model="kbDialogVisible" title="新建知识库" width="520px" align-center>
      <el-form :model="kbForm" label-width="90px">
        <el-form-item label="标识 key" required>
          <el-input v-model="kbForm.key" placeholder="小写字母/数字/连字符，如 blog" maxlength="64" />
        </el-form-item>
        <el-form-item label="名称" required>
          <el-input v-model="kbForm.name" placeholder="如：博客知识库" maxlength="128" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="kbForm.description" type="textarea" :rows="3" maxlength="512" />
        </el-form-item>
        <el-form-item label="可见性">
          <el-radio-group v-model="kbForm.visibility">
            <el-radio label="private">私有（仅后台/内部问答）</el-radio>
            <el-radio label="public">公开（前台可浏览）</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="场景">
          <el-select v-model="kbForm.scenario" class="full">
            <el-option label="个人" value="personal" />
            <el-option label="博客" value="blog" />
            <el-option label="自定义" value="custom" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button round @click="kbDialogVisible = false">取消</el-button>
        <el-button type="primary" round :loading="kbSaving" @click="createKB">创建</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup name="WikiAdmin">
import { nextTick, onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { Collection, Files, EditPen, Reading, Share } from '@element-plus/icons-vue'
import wikiApi from '@/api/wiki'
import SourcePanel from './SourcePanel.vue'
import DraftPanel from './DraftPanel.vue'
import PagePanel from './PagePanel.vue'
import GraphPanel from './GraphPanel.vue'

const activeTab = ref('sources')
const kbs = ref([])
const kbId = ref(null)
const kbDialogVisible = ref(false)
const kbSaving = ref(false)
const kbForm = reactive({
  key: '',
  name: '',
  description: '',
  visibility: 'private',
  scenario: 'custom'
})
const sourceRef = ref(null)
const draftRef = ref(null)
const pageRef = ref(null)
const graphRef = ref(null)
// 已挂载过的 Tab：首次进入由面板 onMounted 拉取，再进入时手动刷新，
// 保证 ingest 产出草稿、确认发布后跨 Tab 立即可见
const visited = new Set(['sources'])

const refreshers = {
  sources: () => sourceRef.value?.refresh(),
  drafts: () => draftRef.value?.refresh(),
  pages: () => pageRef.value?.refresh(),
  graph: () => graphRef.value?.refresh()
}

async function loadKBs(preferredId) {
  try {
    const res = await wikiApi.listKBs()
    if (res.code !== 0) {
      ElMessage.error(res.msg || '加载知识库失败')
      return
    }
    kbs.value = res.data || []
    const exists = kbs.value.some((kb) => kb.id === kbId.value)
    if (!exists) {
      const personal = kbs.value.find((kb) => kb.scenario === 'personal') || kbs.value[0]
      kbId.value = preferredId || personal?.id || null
    }
  } catch (e) {
    console.error('[wiki-admin] load kbs failed', e)
    ElMessage.error('加载知识库失败')
  }
}

async function createKB() {
  if (!kbForm.key.trim() || !kbForm.name.trim()) {
    ElMessage.warning('请填写标识 key 与名称')
    return
  }
  kbSaving.value = true
  try {
    const res = await wikiApi.createKB({
      key: kbForm.key.trim(),
      name: kbForm.name.trim(),
      description: kbForm.description,
      visibility: kbForm.visibility,
      scenario: kbForm.scenario
    })
    if (res.code === 0) {
      ElMessage.success('知识库已创建')
      kbDialogVisible.value = false
      Object.assign(kbForm, { key: '', name: '', description: '', visibility: 'private', scenario: 'custom' })
      await loadKBs(res.data?.id)
    } else {
      ElMessage.error(res.msg || '创建失败')
    }
  } catch (e) {
    console.error('[wiki-admin] create kb failed', e)
    ElMessage.error('创建失败')
  } finally {
    kbSaving.value = false
  }
}

const handleTabChange = (name) => {
  if (visited.has(name)) {
    nextTick(() => refreshers[name]?.())
  } else {
    visited.add(name)
  }
}

onMounted(() => loadKBs())
</script>

<style scoped lang="scss">
.wiki-admin {
  .wiki-card {
    border-radius: 18px;
    border: 1px solid var(--el-border-color-lighter);
  }

  .card-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    flex-wrap: wrap;
    gap: 8px;

    .header-title {
      display: flex;
      align-items: center;
      gap: 8px;
      font-size: 17px;
      font-weight: 700;
      color: var(--el-text-color-primary);

      .title-icon {
        color: var(--el-color-primary);
        font-size: 20px;
      }
    }

    .header-desc {
      font-size: 13px;
      color: var(--el-text-color-secondary);
    }

    .header-actions {
      display: flex;
      align-items: center;
      gap: 8px;
    }

    .kb-select {
      width: 220px;
    }
  }

  .wiki-tabs {
    :deep(.el-tabs__item) {
      font-size: 15px;
    }

    .tab-label {
      display: inline-flex;
      align-items: center;
      gap: 6px;
    }
  }
}
</style>
