<template>
  <div class="editor-page">
    <header class="editor-topbar">
      <div class="topbar-left">
        <el-button text class="back-btn" @click="goBack"><ArrowIcon direction="left" :size="12" /> 返回</el-button>
        <span class="topbar-title">{{ isEdit ? '编辑文章' : '新建文章' }}</span>
        <el-tag v-if="form.status" size="small" :type="statusType(form.status)" round>{{ statusText(form.status) }}</el-tag>
        <span v-if="dirty" class="dirty-dot">未保存</span>
        <span class="word-count">{{ wordCount }} 字 · 约 {{ readMinutes }} 分钟</span>
        <span v-if="autosaveLabel" class="autosave-status" :class="`is-${autosaveState}`">
          <span class="autosave-full">{{ autosaveLabel }}</span>
          <span class="autosave-short">{{ autosaveShort }}</span>
        </span>
      </div>
      <div v-if="!isMobile" class="topbar-actions">
        <div class="tool-group">
          <el-tooltip
            v-if="isEdit"
            :disabled="!rewritePending"
            content="请先处理完 AI 改写（Alt+Y / Alt+N）"
            placement="bottom"
          >
            <span class="version-btn-wrap">
              <el-button text class="tool-btn" aria-label="版本历史" :title="rewritePending ? '' : '版本历史'" :disabled="rewritePending" @click="openVersions">
                <SvgIcon icon="editor-version" :size="16" class="tool-icon" />
                <span class="tool-label">版本</span>
              </el-button>
            </span>
          </el-tooltip>
          <el-tooltip
            :disabled="form.allowIngest"
            content="请先在右侧发布设置中开启「允许汇入博客知识库」"
            placement="bottom"
          >
            <span class="ingest-btn-wrap">
              <el-button
                v-if="isEdit && form.status === 'published' && form.visibility === 'public'"
                text
                class="tool-btn"
                aria-label="汇入知识库"
                :title="form.allowIngest ? '汇入知识库' : ''"
                :loading="aiLoading === 'ingest'"
                :disabled="!form.allowIngest"
                @click="ingestWiki"
              >
                <SvgIcon v-if="aiLoading !== 'ingest'" icon="editor-knowledge" :size="16" class="tool-icon" />
                <span class="tool-label">汇入知识库</span>
              </el-button>
            </span>
          </el-tooltip>
          <el-button v-if="aiImageConfigured" text class="tool-btn" aria-label="AI 配图" title="AI 配图" @click="openAiImage">
            <SvgIcon icon="editor-ai" :size="16" class="tool-icon" />
            <span class="tool-label">AI 配图</span>
          </el-button>
          <el-button text class="tool-btn" aria-label="图片库" title="图片库" @click="libraryVisible = true">
            <SvgIcon icon="editor-library" :size="16" class="tool-icon" />
            <span class="tool-label">图片库</span>
          </el-button>
          <el-button text class="tool-btn" aria-label="内容体检" title="内容体检" @click="runHealthCheck">
            <SvgIcon icon="editor-health" :size="16" class="tool-icon" />
            <span class="tool-label">体检</span>
          </el-button>
          <span class="tool-sep" aria-hidden="true"></span>
          <el-button text class="tool-btn" aria-label="导入 Markdown" title="导入 Markdown" @click="triggerImport">
            <SvgIcon icon="editor-import" :size="16" class="tool-icon" />
            <span class="tool-label">导入 .md</span>
          </el-button>
          <el-button text class="tool-btn" aria-label="导出 Markdown" title="导出 Markdown" @click="exportMarkdown">
            <SvgIcon icon="editor-export" :size="16" class="tool-icon" />
            <span class="tool-label">导出 .md</span>
          </el-button>
        </div>

        <span class="topbar-divider" aria-hidden="true"></span>

        <div class="commit-group">
          <el-button v-if="publicViewable" text class="view-public-btn" aria-label="查看文章" @click="openPublicPage">
            <SvgIcon icon="editor-view" :size="16" class="view-public-icon" />
            <span>查看文章</span>
          </el-button>
          <el-button round class="save-draft-btn" :loading="saving" @click="save(false)">
            <SvgIcon v-if="!saving" icon="editor-save" :size="15" class="btn-icon" />
            保存草稿
          </el-button>
          <el-button type="primary" round class="publish-btn" :loading="saving" @click="publishWithCheck">
            <SvgIcon v-if="!saving" icon="editor-publish" :size="15" class="btn-icon" />
            发布
          </el-button>
        </div>
      </div>

      <!-- 窄屏顶栏：设置图标 + 更多下拉；保存操作固定在底部条 -->
      <!-- narrow topbar: settings icon + "more" dropdown; save actions live in the fixed bottom bar -->
      <div v-else class="topbar-actions topbar-actions--mobile">
        <el-button
          circle
          class="mobile-icon-btn"
          aria-label="打开设置"
          @click="openSide"
        >
          <el-icon><Setting /></el-icon>
        </el-button>
        <el-dropdown trigger="click" @command="handleMoreCommand">
          <el-button circle class="mobile-icon-btn" aria-label="更多操作">
            <el-icon><MoreFilled /></el-icon>
          </el-button>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item v-if="isEdit" command="versions" :disabled="rewritePending">
                <span class="menu-item"><SvgIcon icon="editor-version" :size="15" class="menu-icon" />版本历史{{ rewritePending ? '（先处理改写）' : '' }}</span>
              </el-dropdown-item>
              <el-dropdown-item
                v-if="canIngest"
                command="ingest"
                :disabled="!form.allowIngest || aiLoading === 'ingest'"
              >
                <span class="menu-item"><SvgIcon icon="editor-knowledge" :size="15" class="menu-icon" />汇入知识库</span>
              </el-dropdown-item>
              <el-dropdown-item v-if="aiImageConfigured" command="ai-image">
                <span class="menu-item"><SvgIcon icon="editor-ai" :size="15" class="menu-icon" />AI 配图</span>
              </el-dropdown-item>
              <el-dropdown-item command="library">
                <span class="menu-item"><SvgIcon icon="editor-library" :size="15" class="menu-icon" />图片库</span>
              </el-dropdown-item>
              <el-dropdown-item command="health">
                <span class="menu-item"><SvgIcon icon="editor-health" :size="15" class="menu-icon" />内容体检</span>
              </el-dropdown-item>
              <el-dropdown-item command="import">
                <span class="menu-item"><SvgIcon icon="editor-import" :size="15" class="menu-icon" />导入 .md</span>
              </el-dropdown-item>
              <el-dropdown-item command="export">
                <span class="menu-item"><SvgIcon icon="editor-export" :size="15" class="menu-icon" />导出 .md</span>
              </el-dropdown-item>
              <el-dropdown-item v-if="publicViewable" command="view-public">
                <span class="menu-item"><SvgIcon icon="editor-view" :size="15" class="menu-icon" />查看文章</span>
              </el-dropdown-item>
              <el-dropdown-item divided command="save" :disabled="saving">
                <span class="menu-item"><SvgIcon icon="editor-save" :size="15" class="menu-icon" />保存草稿</span>
              </el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </div>
    </header>

    <!-- 多标签页/多端同时编辑：暂停自动保存，交给作者选择 -->
    <div v-if="autosaveState === 'conflict'" class="autosave-conflict" role="alert">
      <span class="autosave-conflict-text">这篇文章在别处被修改，自动保存已暂停。</span>
      <div class="autosave-conflict-actions">
        <el-button size="small" round @click="reloadRemote">重新加载远端</el-button>
        <el-button size="small" round type="primary" @click="overwriteRemote">覆盖保存我的版本</el-button>
      </div>
    </div>

    <div class="editor-body">
      <main class="editor-main">
        <div class="editor-title-bar">
          <el-input v-model="form.title" class="title-input" placeholder="文章标题" @input="markDirty" />
        </div>
        <div class="editor-canvas">
          <MarkdownInput
            ref="editorRef"
            v-model="form.contentMd"
            :rows="26"
            fill-height
          placeholder="开始写作… 支持 Markdown、代码高亮、mermaid 与 [[wiki:slug|双链]]"
          :ai-rewrite-handler="openAiRewrite"
          :upload-images="uploadImages"
          :preview-theme="form.themeKey"
          :preview-css="previewCustomCss"
          :preview-code-theme="form.codeTheme"
          :default-mode="isMobile ? 'tab' : 'split'"
            @update:model-value="markDirty"
            @rewrite-pending="onRewritePending"
          />
        </div>
      </main>

      <!-- 窄屏抽屉遮罩：点击关闭；用透明度过渡，避免合成器残影 -->
      <!-- narrow-screen side backdrop: click to close, opacity transition (no backdrop-filter residue) -->
      <div
        v-if="isMobile"
        class="editor-side-backdrop"
        :class="{ 'is-open': sideOpen }"
        @click="closeSide"
      />

      <aside
        class="editor-side"
        :class="{ 'is-open': sideOpen }"
        :inert="isMobile && !sideOpen"
        :aria-hidden="isMobile && !sideOpen ? 'true' : 'false'"
      >
        <el-card shadow="never" class="side-card ai-card">
          <template #header><span class="side-title">AI 写作助手</span></template>
          <div class="ai-actions">
            <el-button round size="small" :loading="aiLoading === 'summary'" @click="generateSummary">生成摘要</el-button>
            <el-button round size="small" :loading="aiLoading === 'tags'" @click="generateTags">生成标签</el-button>
            <el-button round size="small" :loading="aiLoading === 'titles'" @click="generateTitles">生成标题</el-button>
            <el-button round size="small" @click="openDraft">从知识库生成初稿</el-button>
          </div>
          <p class="hint">选中文本后点击工具栏「AI 改写」；生成后以行内对比呈现在正文里（红=原文、绿=改写；深色词为实际改动）。用 <kbd>Alt</kbd>+<kbd>Y</kbd> 接受、<kbd>Alt</kbd>+<kbd>N</kbd> 拒绝、<kbd>Alt</kbd>+<kbd>↑</kbd>/<kbd>↓</kbd> 定位当前改动块；右下角状态条可逐处或全部处理，处理完 8 秒内可撤销本次改写。</p>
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
            <el-form-item label="推荐">
              <div class="switch-row">
                <span class="switch-label">在首页精选区推荐</span>
                <el-switch v-model="form.featured" @change="markDirty" />
              </div>
              <p class="hint">开启后优先出现在首页「精选」与文末「推荐阅读」。</p>
            </el-form-item>
          </el-form>
        </el-card>

        <el-card shadow="never" class="side-card">
          <template #header><span class="side-title">同步推送</span></template>
          <div v-if="!isEdit" class="hint">先保存为草稿后即可推送到第三方平台。</div>
          <template v-else>
            <el-empty v-if="!connectedSyncPlatforms.length" description="未连接任何平台" :image-size="48">
              <el-button round size="small" @click="router.push('/admin/blog/sync')">去连接平台</el-button>
            </el-empty>
            <template v-else>
              <!-- 多平台切换：掘金 / CSDN -->
              <div v-if="connectedSyncPlatforms.length > 1" class="sync-platform-tabs" role="tablist" aria-label="同步平台">
                <button
                  v-for="p in connectedSyncPlatforms"
                  :key="p.platform"
                  type="button"
                  role="tab"
                  class="sync-platform-tab"
                  :class="{ 'is-active': activePlatform === p.platform }"
                  :aria-selected="activePlatform === p.platform ? 'true' : 'false'"
                  @click="selectSyncPlatform(p.platform)"
                >
                  {{ platformName(p.platform) }}
                </button>
              </div>

              <div class="sync-platform-row">
                <span class="sync-platform-name">{{ platformName(activePlatform) }}</span>
                <span class="sync-platform-state is-ok">
                  已连接{{ activeSyncPlatform?.accountName ? `：${activeSyncPlatform.accountName}` : '' }}
                </span>
              </div>
              <div v-if="activeMetrics" class="sync-metrics">
                <span>阅读 <b>{{ activeMetrics.views || 0 }}</b></span>
                <span>点赞 <b>{{ activeMetrics.diggs || 0 }}</b></span>
                <span>评论 <b>{{ activeMetrics.comments || 0 }}</b></span>
                <span>收藏 <b>{{ activeMetrics.collects || 0 }}</b></span>
              </div>
              <div v-if="activeRecord" class="sync-record">
                <template v-if="activeRecord.status === 'failed'">
                  <span class="sync-error">{{ activeRecord.errorMsg || '上次推送失败' }}</span>
                </template>
                <template v-else>
                  <a v-if="activeRecord.url" :href="activeRecord.url" target="_blank" rel="noopener" class="sync-link">
                    {{ activeRecord.status === 'published' ? '查看已发布文章' : '查看平台草稿' }}
                  </a>
                  <span v-if="activeRecord.lastSyncedAt" class="sync-time">
                    {{ formatSyncTime(activeRecord.lastSyncedAt) }} 同步
                  </span>
                </template>
              </div>
              <div class="sync-actions">
                <el-button
                  round
                  class="full"
                  :loading="syncLoading"
                  :disabled="syncLoading || rewritePending"
                  @click="pushToActivePlatform"
                >
                  {{ activeRecord?.draftId || activeRecord?.postId ? '更新平台草稿' : '推送到草稿箱' }}
                </el-button>
                <el-button
                  v-if="!activeRecord?.postId"
                  type="primary"
                  round
                  class="full"
                  :loading="publishing"
                  :disabled="syncLoading || publishing || rewritePending"
                  @click="openPublish"
                >
                  直接发布
                </el-button>
                <el-button
                  v-if="!activeRecord?.postId && activeRecord?.draftId && activePlatform === 'juejin'"
                  text
                  class="full sync-link-btn"
                  @click="openJuejinDraft"
                >
                  或去掘金编辑器发布
                </el-button>
                <el-button
                  v-if="activeRecord?.postId"
                  type="primary"
                  round
                  class="full"
                  :loading="republishing"
                  :disabled="syncLoading || republishing || rewritePending"
                  @click="republishToActive"
                >
                  重新发布（覆盖）
                </el-button>
              </div>
              <p v-if="!activeRecord?.postId" class="hint">
                「直接发布」无需先推草稿：提交时会自动创建/更新草稿并发布。{{ activePlatform === 'juejin' ? '正文或摘要过短时掘金可能拒绝。' : '' }}
              </p>
              <p v-if="activeRecord?.postId" class="hint sync-overwrite-hint">
                重新发布会更新平台上同一篇文章（阅读与互动数据保留），你在{{ platformName(activePlatform) }}后台的修改会被本站内容覆盖。
              </p>
              <div v-if="syncWarnings.length" class="sync-warnings">
                <p v-for="w in syncWarnings" :key="w">⚠ {{ w }}</p>
              </div>
            </template>
          </template>
        </el-card>

        <el-card shadow="never" class="side-card">
          <template #header><span class="side-title">组织与样式</span></template>
          <el-form label-position="top" class="side-form">
            <el-form-item label="系列">
              <el-select v-model="form.seriesId" clearable class="full" placeholder="不归属系列" @change="onSeriesChange">
                <!-- 显式提供 0 选项：seriesId=0 表示不归属，否则空列表时下拉会直接显示「0」 -->
                <!-- explicit 0 option: without it an empty series list renders the raw "0" -->
                <el-option label="不归属系列" :value="0" />
                <el-option v-for="s in seriesList" :key="s.id" :label="s.title" :value="s.id" />
              </el-select>
            </el-form-item>
            <el-form-item v-if="form.seriesId" label="系列内顺序">
              <div class="series-order">
                <p v-if="seriesOrderLoading" class="series-order-hint">正在加载系列文章…</p>
                <template v-else>
                  <ul ref="seriesOrderListRef" class="series-order-list">
                    <li
                      v-for="(item, index) in seriesOrderItems"
                      :key="item.key"
                      class="series-order-item"
                      :class="{ 'is-current': item.current, 'is-pending': item.pending }"
                    >
                      <span class="series-drag" aria-hidden="true">⋮⋮</span>
                      <span class="series-index">{{ index + 1 }}</span>
                      <span class="series-item-title" :title="item.title">{{ item.title }}</span>
                      <span class="series-actions">
                        <button
                          type="button"
                          :disabled="index === 0"
                          aria-label="上移"
                          @click="moveSeriesItem(index, -1)"
                        >↑</button>
                        <button
                          type="button"
                          :disabled="index === seriesOrderItems.length - 1"
                          aria-label="下移"
                          @click="moveSeriesItem(index, 1)"
                        >↓</button>
                      </span>
                    </li>
                  </ul>
                  <p class="hint">
                    拖拽或用 ↑↓ 调整顺序{{ seriesOrderHasPending ? '，保存后生效' : '，调整后立即保存' }}。
                  </p>
                </template>
              </div>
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
              <ThemePicker
                v-model="form.themeKey"
                kind="article"
                :groups="themeGroups"
                placeholder="选择正文主题"
                @change="markDirty"
              />
            </el-form-item>
            <el-form-item label="代码高亮">
              <ThemePicker
                v-model="form.codeTheme"
                kind="code"
                :groups="codeThemeGroups"
                allow-empty
                empty-label="跟随正文主题"
                placeholder="跟随正文主题"
                @change="markDirty"
              />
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

    <!-- 窄屏底部固定操作条：保存草稿 + 发布 -->
    <!-- narrow-screen fixed action bar -->
    <div v-if="isMobile" class="mobile-save-bar">
      <el-button round :loading="saving" @click="save(false)">
        <SvgIcon v-if="!saving" icon="editor-save" :size="15" class="btn-icon" />
        保存草稿
      </el-button>
      <el-button type="primary" round :loading="saving" @click="publishWithCheck">
        <SvgIcon v-if="!saving" icon="editor-publish" :size="15" class="btn-icon" />
        发布
      </el-button>
    </div>

    <input ref="fileInput" type="file" accept=".md,.markdown,text/markdown" hidden @change="onFileChange" />

    <MediaLibraryDialog v-model="libraryVisible" @pick="insertLibraryImage" />

    <AiImagePanel
      v-model="aiImageVisible"
      :article-id="articleId"
      :title="form.title"
      :content="form.contentMd"
      :theme-key="form.themeKey"
      :style="form.aiImageStyle"
      :selection="aiImageSelection"
      @update:style="onAiImageStyleChange"
      @insert="insertAIImage"
      @replace="replaceAIImageUrl"
      @set-cover="onAiImageSetCover"
    />

    <VersionHistoryDialog
      v-model="versionsVisible"
      :article-id="articleId"
      :article="currentArticle"
      :dirty="dirty"
      :article-status="form.status"
      :rewrite-pending="rewritePending"
      :save-current="saveCurrentDraft"
      @restored="onVersionRestored"
    />

    <el-dialog
      v-model="rewriteVisible"
      title="AI 改写选中内容"
      width="min(620px, 92vw)"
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
            :disabled="rewriteLoading"
            placeholder="例如：改得更简洁、补充一个例子、调整为更口语化的表达、保留技术细节但降低语气强度…"
            @keydown.ctrl.enter.prevent="runRewrite"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button round @click="rewriteVisible = false">取消</el-button>
        <el-button type="primary" round :loading="rewriteLoading" :disabled="rewriteLoading" @click="runRewrite">生成改写</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="titlesVisible" title="标题候选" width="min(520px, 92vw)" align-center>
      <div class="candidate-list">
        <button v-for="(item, index) in titleCandidates" :key="index" type="button" class="candidate-item" @click="applyTitle(item)">
          {{ item }}
        </button>
      </div>
      <el-empty v-if="!titleCandidates.length" description="暂无候选标题" />
    </el-dialog>

    <!-- 首次直接发布：掘金要求分类 + 标签 -->
    <el-dialog v-model="publishVisible" title="直接发布到掘金" width="min(520px, 92vw)" align-center>
      <p class="publish-tip">发布后进入掘金审核（一般几分钟到数小时），通过后公开可见。正文或摘要过短可能被平台拒绝。</p>
      <el-form label-position="top">
        <el-form-item label="分类" required>
          <div class="category-chips" role="radiogroup" aria-label="掘金分类">
            <button
              v-for="c in taxonomy.categories"
              :key="c.id"
              type="button"
              class="category-chip"
              :class="{ 'is-active': publishCategory === c.id }"
              role="radio"
              :aria-checked="publishCategory === c.id ? 'true' : 'false'"
              :disabled="taxonomyLoading"
              @click="publishCategory = c.id"
            >
              {{ c.name }}
            </button>
            <span v-if="taxonomyLoading" class="category-loading">加载分类…</span>
          </div>
        </el-form-item>
        <el-form-item label="标签（1~2 个，掘金限制最多 2 个）" required>
          <el-select
            v-model="publishTags"
            class="full"
            multiple
            filterable
            remote
            reserve-keyword
            :multiple-limit="2"
            :remote-method="searchTags"
            :loading="tagLoading"
            placeholder="输入关键词搜索标签"
          >
            <el-option v-for="tag in taxonomy.tags" :key="tag.id" :label="tag.name" :value="tag.id" />
          </el-select>
          <p class="tag-hint">还能添加 {{ Math.max(0, 2 - publishTags.length) }} 个标签</p>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button round @click="publishVisible = false">取消</el-button>
        <el-button type="primary" round :loading="publishing" :disabled="publishing" @click="confirmPublish">确认发布</el-button>
      </template>
    </el-dialog>

    <!-- 发布：可选同时发布到第三方平台 -->
    <el-dialog v-model="publishOptionsVisible" title="发布" width="min(520px, 92vw)" align-center :close-on-click-modal="false">
      <p class="publish-tip">发布后文章会在本站公开可见。</p>
      <div v-if="connectedSyncPlatforms.length" class="sync-options">
        <el-checkbox
          v-for="p in connectedSyncPlatforms"
          :key="p.platform"
          :model-value="publishTargets.includes(p.platform)"
          class="sync-option"
          @change="(v) => togglePublishTarget(p.platform, v)"
        >
          同时发布到{{ platformName(p.platform) }}
        </el-checkbox>
      </div>

      <template v-if="needJuejinTaxonomy">
          <div class="publish-extra">
            <div class="publish-extra-label">分类</div>
            <div class="category-chips" role="radiogroup" aria-label="掘金分类">
              <button
                v-for="c in taxonomy.categories"
                :key="c.id"
                type="button"
                class="category-chip"
                :class="{ 'is-active': publishCategory === c.id }"
                role="radio"
                :aria-checked="publishCategory === c.id ? 'true' : 'false'"
                :disabled="taxonomyLoading"
                @click="publishCategory = c.id"
              >
                {{ c.name }}
              </button>
              <span v-if="taxonomyLoading" class="category-loading">加载分类…</span>
            </div>
            <div class="publish-extra-label">标签（1~2 个）</div>
            <el-select
              v-model="publishTags"
              class="full"
              multiple
              filterable
              remote
              reserve-keyword
              :multiple-limit="2"
              :remote-method="searchTags"
              :loading="tagLoading"
              placeholder="输入关键词搜索标签"
            >
              <el-option v-for="tag in taxonomy.tags" :key="tag.id" :label="tag.name" :value="tag.id" />
            </el-select>
            <p class="tag-hint">还能添加 {{ Math.max(0, 2 - publishTags.length) }} 个标签</p>
          </div>
        </template>
      <p v-if="publishTargets.includes('juejin') && juejinRecord?.postId" class="hint sync-overwrite-hint">
        掘金上已发布过同一篇文章：本次会覆盖其正文（阅读与互动数据保留），平台侧手动修改会被覆盖。
      </p>
      <p v-if="publishTargets.includes('csdn')" class="hint">
        CSDN 使用文章标签自动填充分类/标签，发布后若审核未通过可在 CSDN 后台调整。
      </p>

      <template #footer>
        <el-button round @click="publishOptionsVisible = false">取消</el-button>
        <el-button type="primary" round :loading="publishingAll" :disabled="publishingAll" @click="confirmPublishAll">
          确认发布
        </el-button>
      </template>
    </el-dialog>

    <!-- 内容体检 + AI 校对：离线规则问题列表 + 一键 AI 校对（错别字/语病/标点/用词） -->
    <el-dialog v-model="healthVisible" title="内容体检" width="min(560px, 92vw)" align-center>
      <div v-if="healthIssues.length" class="publish-check">
        <p>以下内容会影响展示或阅读体验：</p>
        <ul>
          <li v-for="item in healthIssues" :key="item">{{ item }}</li>
        </ul>
      </div>
      <div v-else class="publish-check"><p>规则体检未发现明显问题。</p></div>
      <p class="proofread-tip">「AI 校对」由 AI 检查全文的错别字、语病、标点与用词，结果以行内 diff 呈现，逐处确认后才写入正文。</p>
      <template #footer>
        <el-button round @click="healthVisible = false">关闭</el-button>
        <el-button round type="primary" :loading="proofreading" :disabled="proofreading || rewritePending" @click="runProofread">
          AI 校对
        </el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="draftVisible" title="从知识库生成初稿" width="min(620px, 92vw)" align-center>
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
import { computed, h, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { onBeforeRouteLeave, useRoute, useRouter } from 'vue-router'
import { ElButton, ElMessage, ElMessageBox, ElNotification } from 'element-plus'
import { MoreFilled, Setting } from '@element-plus/icons-vue'
import blogApi from '@/api/blog'
import wikiApi from '@/api/wiki'
import { BUILT_IN_THEMES, formatViews } from '@/utils/blogFormat'
import { JUEJIN_THEMES, CODE_THEMES, getThemeDotColor } from '@/utils/blogThemes'
import ArrowIcon from '@/components/common/ArrowIcon.vue'
import MarkdownInput from '@/components/common/MarkdownInput.vue'
import MediaUploader from '@/components/common/MediaUploader.vue'
import VersionHistoryDialog from './VersionHistoryDialog.vue'
import MediaLibraryDialog from './MediaLibraryDialog.vue'
import ThemePicker from '@/components/blog/ThemePicker.vue'
import AiImagePanel from './AiImagePanel.vue'
import { uploadFileToOSS } from '@/utils/ossUpload'
import Sortable from 'sortablejs'
import { countBlogWords, readingMinutes } from '@/utils/blogCount'

defineOptions({ name: 'AdminBlogEditor' })

const route = useRoute()
const router = useRouter()

const articleId = computed(() => Number(route.params.id) || 0)
// 新建文章保存后路由变更异步，推送/发布需要拿到刚落库的 ID
const lastSavedArticleId = ref(0)
const isEdit = computed(() => articleId.value > 0)
// 本地草稿 key 用独立 id：离开路由时 route.params 会先失效，
// 若直接读 computed articleId，卸载保存会误写到 blog_autosave:new
// keep a stable autosave id: route.params becomes empty before unmount, which would
// otherwise write the final draft to blog_autosave:new instead of the article key
const autosaveArticleId = ref(Number(route.params.id) || 0)
const autosaveKey = computed(() => `blog_autosave:${autosaveArticleId.value || 'new'}`)

// 编辑器的窄屏断点（≤960px）：顶栏收纳、侧栏变抽屉、底部固定保存条
// editor narrow breakpoint (≤960px): condensed topbar, drawer sidebar, fixed bottom actions
const isMobile = ref(false)
const sideOpen = ref(false)
let mobileMq = null
// 打开抽屉前的 body overflow，关闭时精确复位（不粗暴写回空串）
// remember the pre-drawer body overflow so closing restores it exactly
let bodyOverflowBefore = ''

function onMobileMqChange(event) {
  isMobile.value = event.matches
}

function openSide() {
  sideOpen.value = true
}

function closeSide() {
  sideOpen.value = false
}

// 窄屏「更多」下拉：复用桌面端各按钮的同一套处理函数
// narrow "more" dropdown reuses the exact handlers of the desktop buttons
function handleMoreCommand(command) {
  switch (command) {
    case 'versions':
      openVersions()
      break
    case 'ingest':
      ingestWiki()
      break
    case 'library':
      libraryVisible.value = true
      break
    case 'ai-image':
      openAiImage()
      break
    case 'health':
      runHealthCheck()
      break
    case 'import':
      triggerImport()
      break
    case 'export':
      exportMarkdown()
      break
    case 'view-public':
      openPublicPage()
      break
    case 'save':
      save(false)
      break
  }
}

const saving = ref(false)
const dirty = ref(false)
const fileInput = ref(null)
let autosaveTimer = null

// --- 服务端自动保存：3 秒防抖 + 30 秒兜底；带乐观锁，避免覆盖别处的修改 ---
const CODE_EDIT_CONFLICT = 8 // 与后端 global.CodeBlogEditConflict 对应
const AUTOSAVE_DEBOUNCE_MS = 3000
const serverUpdateTime = ref('')
const autosaveState = ref('idle') // idle | saving | saved | error | conflict
const lastAutosaveAt = ref(null)
let autosaveDebounceTimer = null
let autosaveInFlight = false
let autosavedHash = ''
let forceOverwrite = false

function formatClock(date) {
  return `${String(date.getHours()).padStart(2, '0')}:${String(date.getMinutes()).padStart(2, '0')}`
}

const autosaveShort = computed(() => {
  switch (autosaveState.value) {
    case 'saving':
      return '保存中'
    case 'saved':
      return '已保存'
    case 'error':
      return '保存失败'
    case 'conflict':
      return '已暂停'
    default:
      return ''
  }
})

const autosaveLabel = computed(() => {
  switch (autosaveState.value) {
    case 'saving':
      return '自动保存中…'
    case 'saved':
      return lastAutosaveAt.value ? `已自动保存 ${formatClock(lastAutosaveAt.value)}` : '已自动保存'
    case 'error':
      return '自动保存失败'
    case 'conflict':
      return '自动保存已暂停'
    default:
      return ''
  }
})
const seriesList = ref([])
const tagOptions = ref([])
const customThemes = ref([])
const codeThemes = CODE_THEMES
const codeThemeGroups = computed(() => [
  {
    label: '',
    options: codeThemes.map((theme) => ({ ...theme, dot: 'var(--el-text-color-placeholder)' }))
  }
])
const versionsVisible = ref(false)
const seriesOrderItems = ref([])
const seriesOrderLoading = ref(false)
const seriesOrderListRef = ref(null)
let seriesOrderSortable = null
const seriesOrderHasPending = computed(() => seriesOrderItems.value.some((item) => item.pending))
const libraryVisible = ref(false)
const aiImageVisible = ref(false)
const aiImageConfigured = ref(true)
const aiImageSelection = ref(null)
const aiLoading = ref('')
const titlesVisible = ref(false)
const titleCandidates = ref([])
const polishVisible = ref(false)
const polishInput = ref('')
const polishResult = ref('')
const polishing = ref(false)
const editorRef = ref(null)
const rewriteVisible = ref(false)
const rewriteSelection = ref('')
const rewriteInstruction = ref('')
const rewriteLoading = ref(false)
const rewritePending = ref(false)
const lastRewriteInstruction = ref('')
let rewriteApply = null
// 请求序号：弹窗关闭（取消）后，旧响应不得再生效
// request sequence: closing the dialog invalidates any in-flight response
let rewriteSeq = 0
let editorUnmounting = false
// 保存/导出触发的自动拒绝会自行提示，抑制 apply() 的通用结果 Toast
// auto-reject from save/export shows its own toast; suppress the generic apply toast
let suppressRewriteResultToast = false
const MAX_REWRITE_CHARS = 8000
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
  aiImageStyle: '',
  allowIngest: false,
  featured: false,
  tags: [],
  status: '',
  views: 0
})

// 实时字数与预计阅读时长（与后端 countWords / readingMinutes 同规则）
const wordCount = computed(() => countBlogWords(form.contentMd))
const readMinutes = computed(() => readingMinutes(wordCount.value))

// 版本对比里的“当前稿”取编辑器内存值，不是服务器副本
// the version-diff "current draft" is the in-memory editor value, not the server copy
const currentArticle = computed(() => ({
  title: form.title,
  summary: form.summary,
  contentMd: form.contentMd
}))

// 与桌面端「汇入知识库」按钮的显示条件保持一致
// mirrors the desktop ingest button visibility
const canIngest = computed(
  () => isEdit.value && form.status === 'published' && form.visibility === 'public'
)

const themeGroups = computed(() => [
  {
    label: '内置主题',
    options: BUILT_IN_THEMES.map((theme) => ({ ...theme, dot: getThemeDotColor(theme.key) }))
  },
  {
    label: '掘金主题',
    options: JUEJIN_THEMES.map((theme) => ({ ...theme, dot: getThemeDotColor(theme.key) }))
  },
  ...(customThemes.value.length
    ? [{
        label: '自定义主题',
        options: customThemes.value.map((t) => ({
          key: t.key,
          name: t.name,
          dot: getThemeDotColor(t.key, t.css)
        }))
      }]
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

// 用「基线快照」判断是否有未保存修改：
// bytemd 挂载时会把同一份内容回传一次 change，直接用标记会让编辑器永远显示“未保存”，
// 进而让版本对比误以为当前稿有未保存修改。
// compare against a baseline snapshot: bytemd emits a no-op change on mount, which
// would otherwise flag the editor dirty forever and mislead the version diff.
const baselineSnapshot = ref('')

function snapshotOfForm() {
  return JSON.stringify({
    title: form.title,
    slug: form.slug,
    summary: form.summary,
    coverUrl: form.coverUrl,
    contentMd: form.contentMd,
    visibility: form.visibility,
    password: form.password,
    seriesId: form.seriesId,
    seriesOrder: form.seriesOrder,
    themeKey: form.themeKey,
    codeTheme: form.codeTheme,
    aiImageStyle: form.aiImageStyle,
    allowIngest: form.allowIngest,
    featured: form.featured,
    tags: [...form.tags]
  })
}

function syncBaseline() {
  baselineSnapshot.value = snapshotOfForm()
  dirty.value = false
}

function markDirty() {
  dirty.value = baselineSnapshot.value ? snapshotOfForm() !== baselineSnapshot.value : true
  scheduleAutosave()
}

function goBack() {
  router.push('/admin/blog')
}

// 抽屉打开时锁 body 滚动，关闭/离开路由时精确复位
// lock body scroll while the drawer is open; restore it on close / route leave
// 用独立锁标记：断点从窄屏切回桌面时 isMobile 已先变 false，若按 isMobile 判断会漏掉解锁
// independent lock flag: on resize to desktop isMobile flips first, so gating on it would leak the lock
let bodyLocked = false
watch(sideOpen, (open) => {
  if (open) {
    if (!isMobile.value || bodyLocked) return
    bodyOverflowBefore = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    bodyLocked = true
  } else if (bodyLocked) {
    document.body.style.overflow = bodyOverflowBefore
    bodyOverflowBefore = ''
    bodyLocked = false
  }
})

// 断点回到桌面时自动收起抽屉，避免 fixed 面板残留在桌面布局上
watch(isMobile, (mobile) => {
  if (!mobile) closeSide()
})

// Esc 关闭抽屉（EP 抽屉自带，这里是自绘抽屉的键盘可达性）
function onWindowKeydown(event) {
  // Ctrl/Cmd+S 保存草稿：与浏览器「保存网页」冲突，这里显式接管
  if ((event.metaKey || event.ctrlKey) && !event.altKey && event.key.toLowerCase() === 's') {
    event.preventDefault()
    if (saving.value) return
    if (rewritePending.value) {
      ElMessage.warning('请先处理完 AI 改写（Alt+Y / Alt+N）')
      return
    }
    save(false)
    return
  }
  if (event.key === 'Escape' && sideOpen.value) closeSide()
}

// 关闭/刷新页签：有未保存改动时交给浏览器确认，并先把本地草稿落盘
function onBeforeUnload(event) {
  if (!dirty.value || saving.value) return
  saveLocalDraft()
  event.preventDefault()
  event.returnValue = ''
}

// 站内路由离开：明确询问一次，避免误点返回丢掉刚写的内容
onBeforeRouteLeave(async () => {
  if (!dirty.value || saving.value) return true
  saveLocalDraft()
  try {
    await ElMessageBox.confirm(
      '有未保存的修改。本地草稿已保留，下次打开这篇可以恢复；仍要离开吗？',
      '离开编辑器',
      { confirmButtonText: '离开', cancelButtonText: '继续编辑', type: 'warning' }
    )
    return true
  } catch {
    return false
  }
})

// 发布前检查：只提示影响展示效果的缺项，不阻止「仍然发布」
// 内容体检：只做离线可判断的项，不阻断有意的发布
function inspectArticle() {
  const issues = []
  const content = form.contentMd || ''
  const title = form.title.trim()
  const summary = form.summary.trim()

  if (!content.trim()) issues.push('正文还是空的')
  if (!summary) issues.push('还没有摘要（首页卡片、RSS 与搜索结果会用到）')
  else if (summary.length > 160) {
    issues.push(`摘要 ${summary.length} 字，超过 160 字在列表与分享预览里会被截断`)
  }
  if (!form.coverUrl) issues.push('还没有封面')
  if (title.length > 60) {
    issues.push(`标题 ${title.length} 字，超过 60 字在搜索结果里容易被截断`)
  }

  const images = [...content.matchAll(/!\[([^\]]*)\]\(([^)\s]+)/g)]
  const noAlt = images.filter((m) => !m[1].trim()).length
  if (noAlt > 0) issues.push(`${noAlt} 张图片没有 alt 文字（读屏与图片加载失败时不可读）`)

  const fences = (content.match(/^\s*```/gm) || []).length
  if (fences % 2 === 1) issues.push('代码块围栏是奇数个，可能有未闭合的代码块')

  const firstLine = content.split('\n').find((line) => line.trim())
  if (firstLine && /^#\s+/.test(firstLine)) {
    issues.push('正文开头又写了一次文章标题（页面头部已显示标题，正文会自动去重）')
  }
  return issues
}

// 站内链接检查：走公开接口判断目标是否存在（SPA 路由本身对任意路径都返回 200）
async function checkInternalLinks(content) {
  const links = [...content.matchAll(/\]\((\/(?:blog|wiki)\/[^)\s]+)\)/g)]
    .map((m) => m[1].split('#')[0])
  const unique = [...new Set(links)].slice(0, 8)
  const broken = []
  for (const link of unique) {
    const apiPath = link.startsWith('/blog/')
      ? `/api/blog/articles/${link.slice('/blog/'.length)}`
      : `/api/wiki/pages/${link.slice('/wiki/'.length)}`
    try {
      const res = await fetch(apiPath)
      const data = await res.json().catch(() => ({}))
      if (res.status === 404 || (data && typeof data.code === 'number' && data.code !== 0)) {
        broken.push(link)
      }
    } catch {
      // 网络波动不作为内容问题
    }
  }
  return broken.map((link) => `站内链接 ${link} 指向的文章/页面不存在`)
}

async function collectIssues() {
  const issues = inspectArticle()
  if (form.contentMd.trim()) issues.push(...(await checkInternalLinks(form.contentMd)))
  return issues
}

function issuesHtml(issues) {
  return (
    '<div class="publish-check"><p>以下内容会影响展示或阅读体验：</p><ul>' +
    issues.map((item) => `<li>${item}</li>`).join('') +
    '</ul></div>'
  )
}

async function runHealthCheck() {
  if (!form.title.trim() && !form.contentMd.trim()) {
    ElMessage.warning('先写点内容再检查')
    return
  }
  healthIssues.value = await collectIssues()
  healthVisible.value = true
}

// --- AI 校对（B2）：全文错别字/语病/标点/用词，结果走行内 diff 审阅 ---
const healthVisible = ref(false)
const healthIssues = ref([])
const proofreading = ref(false)
let proofreadSeq = 0

async function runProofread() {
  if (rewritePending.value) {
    ElMessage.warning('请先接受或拒绝当前改写')
    return
  }
  const content = form.contentMd || ''
  if (!content.trim()) {
    ElMessage.warning('正文还是空的')
    return
  }
  const reqId = ++proofreadSeq
  proofreading.value = true
  let res
  try {
    res = await blogApi.aiProofread(form.title.trim(), content)
  } catch (e) {
    if (reqId === proofreadSeq) {
      console.error('[blog-editor] ai proofread failed', e)
      ElMessage.error('网络异常，请重试')
    }
    return
  } finally {
    if (reqId === proofreadSeq) proofreading.value = false
  }
  if (reqId !== proofreadSeq) return
  if (res.code !== 0) {
    ElMessage.error(res.msg || 'AI 校对失败')
    return
  }

  const findings = Array.isArray(res.data?.findings) ? res.data.findings : []
  if (!findings.length) {
    healthVisible.value = false
    ElMessage.success('AI 校对完成：没有发现错别字或语病')
    return
  }

  // 锚点定位：按建议逐个替换；AI 引用的片段找不到时跳过并在结果里说明
  let text = content
  let applied = 0
  let skipped = 0
  for (const f of findings) {
    const original = String(f?.original || '')
    const suggestion = String(f?.suggestion || '')
    if (!original || suggestion === original) {
      skipped++
      continue
    }
    const idx = text.indexOf(original)
    if (idx < 0) {
      skipped++
      continue
    }
    text = text.slice(0, idx) + suggestion + text.slice(idx + original.length)
    applied++
  }
  if (!applied) {
    ElMessage.info('AI 给出的建议无法定位到正文，已全部跳过')
    return
  }

  healthVisible.value = false
  let result
  try {
    result = await editorRef.value.startFullReview(text, 'AI 校对')
  } catch (e) {
    console.error('[blog-editor] apply proofread failed', e)
    ElMessage.error('应用校对结果失败，请重试')
    return
  }
  if (editorUnmounting) return
  if (suppressRewriteResultToast) {
    suppressRewriteResultToast = false
    return
  }
  const skippedNote = skipped ? `；${skipped} 处建议无法定位已跳过` : ''
  if (result?.mode === 'accepted') {
    dirty.value = true
    const rejected = Number(result.rejected) || 0
    ElMessage.success(
      `AI 校对完成：接受 ${Number(result.accepted) || 0} 处${rejected ? `，拒绝 ${rejected} 处` : ''}${skippedNote}`
    )
  } else if (result?.noop) {
    ElMessage.info('AI 没有产生改动')
  } else if (!result?.busy) {
    ElMessage.info('已拒绝全部校对建议，正文未改动' + skippedNote)
  }
}

// 发布：先让作者选择是否同时发到第三方平台（当前只有掘金）
const publishOptionsVisible = ref(false)
const publishingAll = ref(false)
const publishTargets = ref([])
const SYNC_PREF_KEY = 'blog_publish_sync_targets'

function publishWithCheck() {
  if (saving.value) return
  if (!form.title.trim()) {
    ElMessage.warning('请先填写标题')
    return
  }
  if (!juejinConnected.value) {
    // 未连接平台：直接走原有「检查并发布」流程
    runSitePublish()
    return
  }
  try {
    const saved = JSON.parse(localStorage.getItem(SYNC_PREF_KEY) || '[]')
    publishTargets.value = Array.isArray(saved)
      ? saved.filter((p) => connectedSyncPlatforms.value.some((c) => c.platform === p))
      : []
  } catch {
    publishTargets.value = []
  }
  if (publishTargets.value.includes('juejin') && !juejinRecord.value?.postId) ensureTaxonomy()
  publishOptionsVisible.value = true
}

// 勾选/取消发布目标平台；首次发布掘金时才需要加载分类/标签
async function togglePublishTarget(platform, checked) {
  const set = new Set(publishTargets.value)
  if (checked) set.add(platform)
  else set.delete(platform)
  publishTargets.value = [...set]
  if (platform === 'juejin' && checked && !juejinRecord.value?.postId) await ensureTaxonomy()
}

// 首次发布到掘金才需要选择分类与标签
const needJuejinTaxonomy = computed(
  () => publishTargets.value.includes('juejin') && !juejinRecord.value?.postId
)

// 站点发布（含发布前检查）；返回是否成功
async function runSitePublish() {
  const issues = await collectIssues()
  if (issues.length) {
    try {
      await ElMessageBox.confirm(issuesHtml(issues), '发布前检查', {
        dangerouslyUseHTMLString: true,
        confirmButtonText: '仍然发布',
        cancelButtonText: '去补充',
        type: 'warning'
      })
    } catch {
      return false
    }
  }
  return await save(true)
}

async function confirmPublishAll() {
  if (publishingAll.value) return
  const targets = [...publishTargets.value]
  const needTax = needJuejinTaxonomy.value
  if (needTax) {
    if (!publishCategory.value) {
      ElMessage.warning('请选择掘金分类')
      return
    }
    if (!publishTags.value.length) {
      ElMessage.warning('请至少选择一个掘金标签')
      return
    }
  }

  publishingAll.value = true
  try {
    const ok = await runSitePublish()
    if (!ok) return
    try {
      localStorage.setItem(SYNC_PREF_KEY, JSON.stringify(targets))
    } catch {
      // 忽略
    }
    if (!targets.length) {
      publishOptionsVisible.value = false
      return
    }
    // 站点已发布，再逐个平台同步；单平台失败不回滚站点发布
    const results = []
    for (const platform of targets) {
      const payload = { mode: 'publish' }
      if (platform === 'juejin' && !juejinRecord.value?.postId) {
        payload.categoryId = publishCategory.value
        payload.tagIds = publishTags.value
      }
      try {
        const res = await blogApi.pushArticleSync(articleId.value || lastSavedArticleId.value, platform, payload)
        if (res.code === 0) results.push(`${platformName(platform)}：已发布`)
        else results.push(`${platformName(platform)}：失败（${res.msg || '未知原因'}）`)
      } catch {
        results.push(`${platformName(platform)}：失败（网络异常）`)
      }
    }
    await loadSyncStatus()
    const failed = results.filter((r) => r.includes('失败'))
    if (failed.length) {
      ElMessage.warning(`本站已发布；${failed.join('；')}`)
    } else {
      ElMessage.success(`已发布，并同步到：${targets.map(platformName).join('、')}`)
    }
    publishOptionsVisible.value = false
  } finally {
    publishingAll.value = false
  }
}

async function loadOptions() {
  try {
    const [seriesRes, tagsRes, themesRes] = await Promise.all([
      blogApi.adminSeries(),
      blogApi.tags(),
      blogApi.adminThemes()
    ])
    if (seriesRes.code === 0) seriesList.value = seriesRes.data || []
    if (tagsRes.code === 0) tagOptions.value = (tagsRes.data || []).map((t) => t.name)
    if (themesRes.code === 0) customThemes.value = themesRes.data || []
  } catch (e) {
    console.error('[blog-editor] load options failed', e)
  }
}

// --- 系列内排序：列出系列文章，拖拽或 ↑↓ 调整；新文章先占位，保存后落库 ---
function destroySeriesSortable() {
  if (seriesOrderSortable) {
    seriesOrderSortable.destroy()
    seriesOrderSortable = null
  }
}

async function initSeriesSortable() {
  destroySeriesSortable()
  await nextTick()
  if (!seriesOrderListRef.value) return
  seriesOrderSortable = Sortable.create(seriesOrderListRef.value, {
    handle: '.series-drag',
    animation: 150,
    onEnd: ({ oldIndex, newIndex }) => {
      if (oldIndex === newIndex || oldIndex == null || newIndex == null) return
      const list = [...seriesOrderItems.value]
      const [moved] = list.splice(oldIndex, 1)
      list.splice(newIndex, 0, moved)
      seriesOrderItems.value = list
      afterSeriesReorder()
    }
  })
}

async function loadSeriesArticles() {
  const seriesId = Number(form.seriesId) || 0
  if (!seriesId) {
    seriesOrderItems.value = []
    destroySeriesSortable()
    return
  }
  seriesOrderLoading.value = true
  try {
    const res = await blogApi.adminSeriesArticles(seriesId)
    const rows = res.code === 0 ? res.data || [] : []
    const items = rows.map((row) => ({
      key: `a-${row.id}`,
      id: row.id,
      title: row.title,
      current: row.id === articleId.value,
      pending: false
    }))
    const hasCurrent = items.some((item) => item.current)
    if (!hasCurrent) {
      const desired = Math.min(
        Math.max(0, (Number(form.seriesOrder) || items.length + 1) - 1),
        items.length
      )
      items.splice(desired, 0, {
        key: 'pending',
        id: 0,
        title: form.title.trim() || '本文（未保存）',
        current: true,
        pending: true
      })
    } else {
      form.seriesOrder = items.findIndex((item) => item.current) + 1
    }
    seriesOrderItems.value = items
  } finally {
    seriesOrderLoading.value = false
  }
  initSeriesSortable()
}

async function persistSeriesOrder() {
  const ids = seriesOrderItems.value.map((item) => item.id)
  if (ids.some((id) => !id)) return
  try {
    const res = await blogApi.reorderSeriesArticles(form.seriesId, ids)
    if (res.code !== 0) ElMessage.error(res.msg || '排序保存失败')
  } catch (e) {
    console.error('[blog-editor] reorder series failed', e)
    ElMessage.error('排序保存失败')
  }
}

function afterSeriesReorder() {
  const index = seriesOrderItems.value.findIndex((item) => item.current)
  if (index >= 0) form.seriesOrder = index + 1
  markDirty()
  if (!seriesOrderHasPending.value) persistSeriesOrder()
}

function moveSeriesItem(index, delta) {
  const target = index + delta
  if (target < 0 || target >= seriesOrderItems.value.length) return
  const list = [...seriesOrderItems.value]
  const [moved] = list.splice(index, 1)
  list.splice(target, 0, moved)
  seriesOrderItems.value = list
  afterSeriesReorder()
}

function onSeriesChange(seriesId) {
  if (!seriesId) {
    form.seriesOrder = 0
    seriesOrderItems.value = []
    destroySeriesSortable()
  } else {
    loadSeriesArticles()
  }
  markDirty()
}

// 新文章保存成功后：把占位替换成真实 id 再统一落库
async function persistPendingSeriesOrder(savedId) {
  if (!form.seriesId || !savedId) return
  if (!seriesOrderHasPending.value) return
  const ids = seriesOrderItems.value.map((item) => (item.pending ? savedId : item.id))
  try {
    await blogApi.reorderSeriesArticles(form.seriesId, ids)
  } catch (e) {
    console.error('[blog-editor] reorder after save failed', e)
  }
  await loadSeriesArticles()
}

async function loadArticle() {
  if (!isEdit.value) {
    syncBaseline()
    autosavedHash = autosaveHash()
    return
  }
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
      aiImageStyle: data.aiImageStyle || '',
      allowIngest: Boolean(data.allowIngest),
      featured: Boolean(data.featured),
      tags: (data.tags || []).map((t) => t.name),
      status: data.status || '',
      views: data.views || 0
    })
    syncBaseline()
    serverUpdateTime.value = data.updateTime || ''
    if (form.seriesId) loadSeriesArticles()
    autosavedHash = autosaveHash()
    autosaveState.value = 'idle'
    forceOverwrite = false
  } catch (e) {
    console.error('[blog-editor] load article failed', e)
    ElMessage.error('加载文章失败')
  }
}

// 保存 / 发布 / 导出前：未处理改写自动按“拒绝”收尾，再继续原操作
// auto-reject pending hunks before save/publish/export, then continue the operation
function autoRejectPendingRewrite(messageFn) {
  if (!rewritePending.value) return 0
  const count = editorRef.value?.rejectPendingRewrite() || 0
  if (!count) return 0
  suppressRewriteResultToast = true
  ElMessage.info(messageFn(count))
  return count
}

function buildPayload({ includePassword = true } = {}) {
  const payload = {
    title: form.title.trim(),
    slug: form.slug.trim() || undefined,
    summary: form.summary,
    coverUrl: form.coverUrl,
    contentMd: form.contentMd,
    visibility: form.visibility,
    seriesId: form.seriesId || 0,
    seriesOrder: form.seriesOrder || 0,
    themeKey: form.themeKey,
    codeTheme: form.codeTheme,
    aiImageStyle: form.aiImageStyle,
    allowIngest: form.allowIngest,
    featured: form.featured,
    tags: form.tags
  }
  if (includePassword && form.password) payload.password = form.password
  return payload
}

function autosaveHash() {
  return JSON.stringify([
    form.title,
    form.slug,
    form.summary,
    form.coverUrl,
    form.contentMd,
    form.visibility,
    form.seriesId,
    form.seriesOrder,
    form.themeKey,
    form.codeTheme,
    form.aiImageStyle,
    form.allowIngest,
    form.featured,
    form.tags
  ])
}

function scheduleAutosave() {
  if (autosaveState.value === 'conflict') return
  if (autosaveDebounceTimer) clearTimeout(autosaveDebounceTimer)
  destroySeriesSortable()
  autosaveDebounceTimer = setTimeout(autosaveDraft, AUTOSAVE_DEBOUNCE_MS)
}

async function autosaveDraft() {
  if (saving.value || rewritePending.value || autosaveInFlight) return
  if (autosaveState.value === 'conflict') return
  if (!dirty.value) return
  // 新建文章必须先把标题写上才能入库；密码文章没有密码时后端会拒绝创建
  if (!isEdit.value && !form.title.trim()) return
  if (!isEdit.value && form.visibility === 'password' && !form.password) return
  const hash = autosaveHash()
  if (hash === autosavedHash) return

  autosaveInFlight = true
  autosaveState.value = 'saving'
  try {
    const payload = buildPayload({ includePassword: false })
    if (isEdit.value && !forceOverwrite && serverUpdateTime.value) {
      payload.baseUpdateTime = serverUpdateTime.value
    }
    const res = isEdit.value
      ? await blogApi.update(articleId.value, payload)
      : await blogApi.create(payload)
    if (res.code !== 0) {
      autosaveState.value = res.code === CODE_EDIT_CONFLICT ? 'conflict' : 'error'
      return
    }
    autosavedHash = hash
    lastAutosaveAt.value = new Date()
    autosaveState.value = 'saved'
    // 内容已经落到服务端草稿，不再显示「未保存」，离开也不再提示
    dirty.value = false
    if (res.data?.updateTime) serverUpdateTime.value = res.data.updateTime
    if (res.data?.slug) form.slug = res.data.slug
    if (!isEdit.value && res.data?.id) {
      // 首次自动保存把「新建」变成「编辑」，后续走 update
      autosaveArticleId.value = Number(res.data.id) || 0
      await router.replace(`/admin/blog/editor/${res.data.id}`)
    }
  } catch (e) {
    console.error('[blog-editor] autosave failed', e)
    autosaveState.value = 'error'
  } finally {
    autosaveInFlight = false
  }
}

async function reloadRemote() {
  forceOverwrite = false
  autosaveState.value = 'idle'
  await loadArticle()
  dirty.value = false
  autosavedHash = autosaveHash()
  ElMessage.success('已加载服务器上的最新版本')
}

async function overwriteRemote() {
  // 用户明确选择用自己的版本覆盖：本次保存不带 baseUpdateTime
  forceOverwrite = true
  autosaveState.value = 'idle'
  const ok = await save(false)
  if (!ok) {
    autosaveState.value = 'conflict'
    forceOverwrite = false
  }
}

// 已发布且非私密：可打开用户端公开页（密码文章需在用户端输入访问密码）
const publicViewable = computed(
  () => form.status === 'published' && form.visibility !== 'private' && Boolean(form.slug)
)

function openPublicPage() {
  if (!form.slug) {
    ElMessage.warning('文章还没有生成链接标识')
    return
  }
  const href = router.resolve({ name: 'BlogDetail', params: { slug: form.slug } }).href
  window.open(href, '_blank', 'noopener')
}

// 发布成功提示带「前往查看」动作：既告知结果，也提供一步到用户端的入口
// 发布成功后询问是否立即汇入知识库编译（公开 + 开启汇入的文章才询问；不 await，不阻塞平台同步）
async function askIngestAfterPublish(id) {
  if (!id || !form.allowIngest || form.visibility !== 'public') return
  try {
    await ElMessageBox.confirm(
      '是否立即把本文汇入博客知识库？AI 会编译出知识页草稿，完成后需要你审核发布。',
      '立即汇入知识库？',
      { confirmButtonText: '立即汇入', cancelButtonText: '暂不', type: 'info' }
    )
  } catch {
    return
  }
  try {
    const res = await blogApi.ingestWiki(id)
    if (res.code === 0) {
      if (res.data?.skipped) ElMessage.info(res.data?.message || '内容未变化，知识库已是最新')
      else ElMessage.success('已提交知识库编译，完成后到知识库后台审核草稿')
    } else {
      ElMessage.warning(res.msg || '汇入失败')
    }
  } catch (e) {
    console.error('[blog-editor] ingest after publish failed', e)
    ElMessage.error('汇入失败')
  }
}

function notifyPublished() {
  if (!publicViewable.value) {
    ElMessage.success('已保存并发布')
    return
  }
  ElNotification({
    title: '发布成功',
    duration: 8000,
    message: h(
      'div',
      { style: 'display:flex;align-items:center;gap:12px;flex-wrap:wrap;line-height:1.5' },
      [
        h('span', { style: 'font-size:13px;color:var(--el-text-color-regular)' }, '文章已上线，可前往用户端查看效果。'),
        h(ElButton, { size: 'small', type: 'primary', round: true, onClick: openPublicPage }, () => '前往查看')
      ]
    )
  })
}

// 返回 true/false：版本恢复的“先保存再恢复”需要知道保存是否成功
// return a boolean so the version-restore flow can abort when saving fails
async function save(publish) {
  if (!form.title.trim()) {
    ElMessage.warning('请先填写标题')
    return false
  }
  if (form.visibility === 'password' && !isEdit.value && !form.password) {
    ElMessage.warning('密码文章需要设置访问密码')
    return false
  }
  // 校验通过后再收尾，避免“校验失败却丢弃了未审阅的改写”
  // reject only after validation so a failed save never discards the pending review
  autoRejectPendingRewrite(
    (count) => `已自动拒绝 ${count} 处未处理改写，内容按原文保存`
  )
  saving.value = true
  try {
    const payload = buildPayload()
    if (isEdit.value && !forceOverwrite && serverUpdateTime.value) {
      payload.baseUpdateTime = serverUpdateTime.value
    }
    const res = isEdit.value ? await blogApi.update(articleId.value, payload) : await blogApi.create(payload)
    if (res.code !== 0) {
      if (res.code === CODE_EDIT_CONFLICT) {
        autosaveState.value = 'conflict'
        ElMessage.error('这篇文章在别处被修改，已暂停保存')
      } else {
        ElMessage.error(res.msg || '保存失败')
      }
      return false
    }
    const id = res.data?.id || articleId.value
    let final = res.data
    if (publish && id) {
      const publishRes = await blogApi.publish(id)
      if (publishRes.code !== 0) {
        ElMessage.error(publishRes.msg || '发布失败，已保存为草稿')
        return false
      }
      final = publishRes.data
    }
    form.status = final?.status || (publish ? 'published' : 'draft')
    form.slug = final?.slug || form.slug
    form.password = ''
    syncBaseline()
    // 手动保存成功后重置自动保存状态与基线
    if (final?.updateTime || res.data?.updateTime) {
      serverUpdateTime.value = final?.updateTime || res.data.updateTime
    }
    autosavedHash = autosaveHash()
    autosaveState.value = 'idle'
    forceOverwrite = false
    try {
      localStorage.removeItem(autosaveKey.value)
    } catch {
      // 忽略
    }
    if (publish) {
      notifyPublished()
      askIngestAfterPublish(id)
    } else {
      ElMessage.success('已保存')
    }
    if (id) {
      lastSavedArticleId.value = Number(id) || 0
    }
    if (!isEdit.value && id) {
      autosaveArticleId.value = Number(id) || 0
      router.replace(`/admin/blog/editor/${id}`)
    }
    await persistPendingSeriesOrder(id)
    return true
  } catch (e) {
    console.error('[blog-editor] save failed', e)
    ElMessage.error('保存失败')
    return false
  } finally {
    saving.value = false
  }
}

// 版本恢复的“先保存当前稿再恢复”直接复用保存草稿
// the restore flow reuses the normal draft save; true means persisted
const saveCurrentDraft = () => save(false)

// --- 同步推送（多平台：掘金 / CSDN） ---
const syncPlatformList = ref([]) // 平台连接状态
const activePlatform = ref('juejin')
const syncRecords = ref({}) // platform -> record
const syncMetricsMap = ref({}) // platform -> metrics
const syncLoading = ref(false)
const syncWarnings = ref([])

const PLATFORM_NAMES = { juejin: '稀土掘金', csdn: 'CSDN' }
const platformName = (p) => PLATFORM_NAMES[p] || p

const connectedSyncPlatforms = computed(() => syncPlatformList.value.filter((p) => p.credentialSaved && p.enabled))
const activeSyncPlatform = computed(() => connectedSyncPlatforms.value.find((p) => p.platform === activePlatform.value) || null)
const activeRecord = computed(() => syncRecords.value[activePlatform.value] || null)
const activeMetrics = computed(() => syncMetricsMap.value[activePlatform.value] || null)
// 兼容旧模板里掘金相关命名（发布弹窗使用）
const juejinRecord = computed(() => syncRecords.value.juejin || null)
const juejinConnected = computed(() => Boolean(connectedSyncPlatforms.value.find((p) => p.platform === 'juejin')))

function formatSyncTime(value) {
  if (!value) return ''
  const d = new Date(value)
  const pad = (n) => String(n).padStart(2, '0')
  return `${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}

function selectSyncPlatform(platform) {
  activePlatform.value = platform
  syncWarnings.value = []
}

async function loadSyncStatus() {
  try {
    const platRes = await blogApi.syncPlatforms()
    if (platRes.code === 0) {
      syncPlatformList.value = platRes.data || []
      const connected = connectedSyncPlatforms.value
      if (connected.length && !connected.some((p) => p.platform === activePlatform.value)) {
        activePlatform.value = connected[0].platform
      }
    }
    if (!isEdit.value) return
    const [recRes, metricRes] = await Promise.all([
      blogApi.syncArticleStatus(articleId.value),
      blogApi.syncArticleMetrics({ platform: 'juejin', articleIds: [articleId.value] })
    ])
    const records = {}
    if (recRes.code === 0) {
      for (const r of recRes.data || []) records[r.platform] = r
    }
    const metrics = {}
    if (metricRes.code === 0) {
      const m = (metricRes.data || [])[0]
      if (m) metrics.juejin = m
      // 导入/映射到平台文章时补 postId，显示「重新发布（覆盖）」
      if (m?.postId && !records.juejin?.postId) {
        records.juejin = { ...(records.juejin || {}), platform: 'juejin', status: m.status || 'published', postId: m.postId, url: m.url || '' }
      }
    }
    // CSDN 单独取指标（接口按平台查询）
    if (connectedSyncPlatforms.value.some((p) => p.platform === 'csdn')) {
      try {
        const m2 = await blogApi.syncArticleMetrics({ platform: 'csdn', articleIds: [articleId.value] })
        const item = (m2.data || [])[0]
        if (item) {
          metrics.csdn = item
          if (item.postId && !records.csdn?.postId) {
            records.csdn = { ...(records.csdn || {}), platform: 'csdn', status: item.status || 'published', postId: item.postId, url: item.url || '' }
          }
        }
      } catch {
        // CSDN 指标可选
      }
    }
    syncRecords.value = records
    syncMetricsMap.value = metrics
  } catch {
    // 同步是可选能力，状态加载失败不打扰写作
  }
}

async function pushToPlatform(platform) {
  if (syncLoading.value || !isEdit.value) return
  if (rewritePending.value) {
    ElMessage.warning('请先接受或拒绝当前改写')
    return
  }
  const saved = await saveCurrentDraft()
  if (!saved) return
  syncLoading.value = true
  syncWarnings.value = []
  try {
    const res = await blogApi.pushArticleSync(articleId.value || lastSavedArticleId.value, platform, { mode: 'draft' })
    if (res.code === 0) {
      syncWarnings.value = res.data?.warnings || []
      await loadSyncStatus()
      ElMessage.success(
        syncWarnings.value.length ? '已推送（部分图片未能转存，见右侧提示）' : `已推送到${platformName(platform)}草稿箱`
      )
    } else {
      await loadSyncStatus()
      ElMessage.error(res.msg || '推送失败')
    }
  } catch {
    ElMessage.error('网络异常，请重试')
  } finally {
    syncLoading.value = false
  }
}

function pushToActivePlatform() {
  return pushToPlatform(activePlatform.value)
}

// 打开平台编辑器（目前仅掘金支持草稿编辑链接）
function openJuejinDraft() {
  const url = juejinRecord.value?.url
  if (!url) {
    ElMessage.warning('还没有可打开的草稿，请先推送到草稿箱')
    return
  }
  window.open(url, '_blank', 'noopener')
}

// 已发布文章：一键重新发布（覆盖同一篇）；分类/标签由后端复用平台侧配置
const republishing = ref(false)
async function republishToActive() {
  if (republishing.value || !isEdit.value) return
  if (rewritePending.value) {
    ElMessage.warning('请先接受或拒绝当前改写')
    return
  }
  try {
    await ElMessageBox.confirm(
      `会更新${platformName(activePlatform.value)}上的同一篇文章（链接与阅读/互动数据保留）。你在平台后台的修改将被本站内容覆盖。`,
      `重新发布到${platformName(activePlatform.value)}`,
      { confirmButtonText: '确认重新发布', cancelButtonText: '取消', type: 'warning' }
    )
  } catch {
    return
  }
  const saved = await saveCurrentDraft()
  if (!saved) return
  republishing.value = true
  try {
    const res = await blogApi.pushArticleSync(articleId.value || lastSavedArticleId.value, activePlatform.value, { mode: 'publish' })
    if (res.code === 0) {
      await loadSyncStatus()
      ElMessage.success('已重新发布，平台文章已更新')
    } else {
      await loadSyncStatus()
      ElMessage.error(res.msg || '发布失败')
    }
  } catch {
    ElMessage.error('网络异常，请重试')
  } finally {
    republishing.value = false
  }
}

// --- 首次直接发布（分类 + 标签） ---
const publishVisible = ref(false)
const publishing = ref(false)
const taxonomyLoading = ref(false)
const tagLoading = ref(false)
const taxonomy = ref({ categories: [], tags: [] })
const publishCategory = ref('')
const publishTags = ref([])
const PUBLISH_PREF_KEY = 'blog_sync_juejin_publish_pref'

// 分类/标签字典：只加载一次，发布入口与同步卡片复用
async function ensureTaxonomy() {
  if (taxonomy.value.categories.length || taxonomyLoading.value) return
  taxonomyLoading.value = true
  try {
    const res = await blogApi.syncTaxonomy('juejin')
    if (res.code === 0) {
      taxonomy.value = { categories: res.data?.categories || [], tags: res.data?.tags || [] }
    } else {
      ElMessage.error(res.msg || '加载掘金分类/标签失败')
    }
  } catch {
    ElMessage.error('加载掘金分类/标签失败')
  } finally {
    taxonomyLoading.value = false
  }
}

async function openPublish() {
  if (rewritePending.value) {
    ElMessage.warning('请先接受或拒绝当前改写')
    return
  }
  try {
    const pref = JSON.parse(localStorage.getItem(PUBLISH_PREF_KEY) || '{}')
    if (!publishCategory.value && pref.categoryId) publishCategory.value = pref.categoryId
    if (!publishTags.value.length && Array.isArray(pref.tagIds)) publishTags.value = pref.tagIds
  } catch {
    // 本地偏好损坏忽略
  }
  publishVisible.value = true
  await ensureTaxonomy()
}

async function searchTags(keyword) {
  tagLoading.value = true
  try {
    const res = await blogApi.syncSearchTags('juejin', keyword || '')
    if (res.code === 0) taxonomy.value.tags = res.data?.tags || []
  } catch {
    // 保留上次结果
  } finally {
    tagLoading.value = false
  }
}

async function confirmPublish() {
  if (publishing.value) return
  if (!publishCategory.value) {
    ElMessage.warning('请选择掘金分类')
    return
  }
  if (!publishTags.value.length) {
    ElMessage.warning('请至少选择一个掘金标签')
    return
  }
  const saved = await saveCurrentDraft()
  if (!saved) return
  publishing.value = true
  try {
    const res = await blogApi.pushArticleSync(articleId.value, 'juejin', {
      mode: 'publish',
      categoryId: publishCategory.value,
      tagIds: publishTags.value
    })
    if (res.code === 0) {
      localStorage.setItem(PUBLISH_PREF_KEY, JSON.stringify({ categoryId: publishCategory.value, tagIds: publishTags.value }))
      publishVisible.value = false
      await loadSyncStatus()
      ElMessage.success('已提交发布，掘金审核通过后公开可见')
    } else {
      await loadSyncStatus()
      ElMessage.error(res.msg || '发布失败')
    }
  } catch {
    ElMessage.error('网络异常，请重试')
  } finally {
    publishing.value = false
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
      // 弹窗要盖在抽屉之上，先收起侧栏（桌面端无副作用）
      // close the drawer first so the dialog is not layered underneath it
      closeSide()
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

function onRewritePending(value) {
  rewritePending.value = !!value
}

function openAiRewrite(payload) {
  // 存在未处理改写时不得静默丢弃旧 diff
  if (rewritePending.value) {
    ElMessage.warning('请先接受或拒绝当前改写')
    return
  }
  if (payload?.empty) {
    ElMessage.warning('请先在编辑器中选中要修改的文本')
    return
  }
  // 与后端 polishMaxRunes 对齐：超长选中会被静默截断，前端先拦截
  const charCount = [...String(payload.text || '')].length
  if (charCount > MAX_REWRITE_CHARS) {
    ElMessage.warning(`选中内容约 ${charCount} 字，超过单次上限 ${MAX_REWRITE_CHARS} 字，请分段改写`)
    return
  }
  rewriteSelection.value = payload.text
  rewriteApply = payload.apply
  // 预填最后一次成功提交的指令，用户可直接修改
  rewriteInstruction.value = lastRewriteInstruction.value
  rewriteVisible.value = true
}

async function runRewrite() {
  // 双提交守卫：加载期间只允许一个请求
  if (rewriteLoading.value) return
  const instruction = rewriteInstruction.value.trim()
  if (!instruction) {
    ElMessage.warning('请填写修改要求')
    return
  }
  const applyFn = rewriteApply
  if (!applyFn) return

  const reqId = ++rewriteSeq
  rewriteLoading.value = true
  let res
  try {
    res = await blogApi.aiRewrite({
      text: rewriteSelection.value,
      instruction,
      title: form.title
    })
  } catch (e) {
    if (reqId === rewriteSeq) {
      console.error('[blog-editor] ai rewrite failed', e)
      ElMessage.error('网络异常，请重试')
    }
    return
  } finally {
    // loading 只覆盖网络阶段；进入审阅后立即复位
    if (reqId === rewriteSeq) rewriteLoading.value = false
  }
  // 弹窗已关闭 → 视为取消，响应不得再生效
  if (reqId !== rewriteSeq) return
  if (res.code !== 0) {
    ElMessage.error(res.msg || '改写失败')
    return
  }

  const text = String(res.data?.text || '')
  if (!text.trim()) {
    ElMessage.error('AI 未返回内容，请重试')
    return
  }

  lastRewriteInstruction.value = instruction
  rewriteVisible.value = false

  let result
  try {
    result = await applyFn(text)
  } catch (e) {
    console.error('[blog-editor] apply rewrite failed', e)
    ElMessage.error('应用改写失败，请重试')
    return
  }
  if (editorUnmounting) return
  // 保存/导出已用“自动拒绝”提示替代通用结果 Toast
  if (suppressRewriteResultToast) {
    suppressRewriteResultToast = false
    return
  }

  if (result?.noop) {
    ElMessage.info('AI 未产生改动，可换个要求重试')
    return
  }
  if (result?.mode === 'accepted') {
    dirty.value = true
    const rejected = Number(result.rejected) || 0
    ElMessage.success(
      `已应用改写：接受 ${Number(result.accepted) || 0} 处${rejected ? `，拒绝 ${rejected} 处` : ''}`
    )
  } else {
    ElMessage.info(`已拒绝本次改写：${Number(result?.rejected) || 0} 处，原文已还原`)
  }
}

// 关闭弹窗（取消 / Esc / 遮罩）视为取消请求：作废在途响应
// closing the dialog cancels the in-flight request; stale responses are ignored
watch(rewriteVisible, (visible) => {
  if (visible || rewriteVisible.value) return
  rewriteSeq++
  rewriteLoading.value = false
  rewriteApply = null
})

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
  editorRef.value?.rejectPendingRewrite()
  form.contentMd = `${form.contentMd.trimEnd()}\n\n${polishResult.value}\n`
  dirty.value = true
  polishVisible.value = false
  ElMessage.success('已插入正文')
}

async function openDraft() {
  // 同上：先收起侧栏抽屉，避免弹窗被 fixed 面板盖住
  closeSide()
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
      editorRef.value?.rejectPendingRewrite()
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

function openVersions() {
  // pending 的正文是红绿合并文本，不能当作“当前稿”参与对比
  // a pending rewrite would expose the red/green merged text as the current draft
  if (rewritePending.value) {
    ElMessage.warning('请先处理完 AI 改写（Alt+Y / Alt+N）')
    return
  }
  versionsVisible.value = true
}

// 恢复成功后：重载文章、清 dirty、清本地草稿，并给出准确提示
// after restore: reload, clear dirty and the stale local draft, then toast
async function onVersionRestored({ version }) {
  editorRef.value?.rejectPendingRewrite()
  await loadArticle()
  dirty.value = false
  try {
    localStorage.removeItem(autosaveKey.value)
  } catch {
    // 忽略
  }
  ElMessage.success(`已恢复到 v${version.version}；恢复前的内容已存为新快照`)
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

// --- AI 配图 ---
async function loadAiImageStatus() {
  try {
    const res = await blogApi.aiImageQuota()
    if (res.code === 0) aiImageConfigured.value = res.data?.configured !== false
  } catch {
    aiImageConfigured.value = false
  }
}

function openAiImage() {
  if (!articleId.value) {
    ElMessage.warning('请先保存文章（草稿）再使用 AI 配图')
    return
  }
  if (!aiImageConfigured.value) {
    ElMessage.warning('还没有可用的生图模型，请先在后台配置')
    return
  }
  // 打开面板前抓取编辑器选区：抽屉获得焦点后 CodeMirror 选区不可再可靠读取
  aiImageSelection.value = readEditorSelection()
  aiImageVisible.value = true
}

// 读取编辑器选中的任意内容（含起止偏移，插入时优先按偏移定位）
function readEditorSelection() {
  const cm = document.querySelector('.editor-main .CodeMirror')?.CodeMirror
  if (!cm) return null
  const raw = cm.getSelection()
  if (!raw || !raw.trim()) return null
  const from = cm.indexFromPos(cm.getCursor('from'))
  const to = cm.indexFromPos(cm.getCursor('to'))
  return { text: raw.trim(), raw, from: Math.min(from, to), to: Math.max(from, to) }
}

function onAiImageStyleChange(style) {
  form.aiImageStyle = String(style || '').slice(0, 32)
  markDirty()
}

// 按小节标题 + 引文定位插入点：引文所在段落后；定位不到则小节第一段后
function findAIImageInsertIndex(markdown, heading, quote) {
  const lines = String(markdown || '').split('\n')
  let start = -1
  for (let i = 0; i < lines.length; i++) {
    const match = /^#{1,3}\s+(.+?)\s*#*\s*$/.exec(lines[i])
    if (match && match[1].trim() === String(heading || '').trim()) {
      start = i
      break
    }
  }
  if (start < 0) {
    // 选中内容可能位于无标题引言，或小节标题已改名：按引文在全文定位
    const quoteText = String(quote || '').trim()
    if (!quoteText) return markdown.length
    const anchorIndex = markdown.indexOf(quoteText)
    if (anchorIndex < 0) return markdown.length
    const paragraphEnd = markdown.indexOf('\n\n', anchorIndex + quoteText.length)
    return paragraphEnd >= 0 ? paragraphEnd + 1 : markdown.length
  }

  let end = lines.length
  for (let i = start + 1; i < lines.length; i++) {
    if (/^#{1,3}\s+/.test(lines[i].trim())) {
      end = i
      break
    }
  }
  const section = lines.slice(start + 1, end).join('\n')
  const baseOffset = lines.slice(0, start + 1).join('\n').length + 1

  const quoteText = String(quote || '').trim()
  let anchorIndex = quoteText ? section.indexOf(quoteText) : -1
  let offset
  if (anchorIndex >= 0) {
    const paragraphEnd = section.indexOf('\n\n', anchorIndex + quoteText.length)
    offset = paragraphEnd >= 0 ? paragraphEnd + 1 : section.length
  } else {
    const firstEnd = section.indexOf('\n\n')
    offset = firstEnd >= 0 ? firstEnd + 1 : section.length
  }
  return baseOffset + offset
}

// 选中内容模式：插到选区结尾所在段落之后（选区期间正文未变时使用）
function selectionInsertIndex(markdown, selection) {
  if (!selection) return -1
  if (markdown.slice(selection.from, selection.to) !== selection.raw) return -1
  const paragraphEnd = markdown.indexOf('\n\n', selection.to)
  return paragraphEnd >= 0 ? paragraphEnd + 1 : markdown.length
}

function insertAIImage({ item, result }) {
  if (!item || !result) return
  const isDiagram = item.kind === 'diagram'
  const source = isDiagram ? result.mermaidSource || item.mermaid : result.url
  if (!source) return
  const alt = String(item.alt || '').replace(/[\[\]\n]/g, ' ')
  const snippet = isDiagram
    ? `\n\n\`\`\`mermaid\n${source}\n\`\`\`\n\n`
    : `\n\n![${alt}](${source})\n\n`
  const cm = document.querySelector('.editor-main .CodeMirror')?.CodeMirror
  const value = cm ? cm.getValue() : form.contentMd
  let index = -1
  if (item.scope === 'selection') {
    index = selectionInsertIndex(value, aiImageSelection.value)
  }
  if (index < 0) {
    index = findAIImageInsertIndex(value, item.sectionHeading, item.anchorQuote)
  }
  if (cm) {
    cm.replaceRange(snippet, cm.posFromIndex(index))
    cm.focus()
  } else {
    form.contentMd = value.slice(0, index) + snippet + value.slice(index)
  }
  markDirty()
  ElMessage.success(isDiagram ? '示意图已插入' : '配图已插入')
}

function replaceAIImageUrl({ oldUrl, result }) {
  if (!oldUrl || !result?.url) return
  const cm = document.querySelector('.editor-main .CodeMirror')?.CodeMirror
  const value = cm ? cm.getValue() : form.contentMd
  const index = value.indexOf(oldUrl)
  if (index < 0) {
    ElMessage.warning('正文里没找到旧图，可能已被修改')
    return
  }
  if (cm) {
    cm.replaceRange(result.url, cm.posFromIndex(index), cm.posFromIndex(index + oldUrl.length))
  } else {
    form.contentMd = value.slice(0, index) + result.url + value.slice(index + oldUrl.length)
  }
  markDirty()
  ElMessage.success('已替换为新配图')
}

// AI 配图设为封面：写入 coverUrl（保存时后端 coverKey 归一化为 COS key，读取时现签）
function onAiImageSetCover({ url } = {}) {
  if (!url) return
  form.coverUrl = url
  markDirty()
  ElMessage.success('已设为封面，保存草稿后生效')
}

// 从图片库插入：优先插到光标处，拿不到编辑器实例时追加到末尾
function insertLibraryImage(item) {
  const alt = (item.name || 'image').replace(/\.[^.]+$/, '')
  const snippet = `![${alt}](${item.url})\n`
  const cm = document.querySelector('.editor-main .CodeMirror')?.CodeMirror
  if (cm) {
    cm.focus()
    cm.replaceSelection(snippet)
  } else {
    const sep = form.contentMd.endsWith('\n') || !form.contentMd ? '' : '\n'
    form.contentMd = `${form.contentMd}${sep}${snippet}`
  }
  markDirty()
  ElMessage.success('已插入图片')
}

function saveLocalDraft() {
  // pending 期间正文是两版合并文本，绝不能写入 localStorage
  if (rewritePending.value) return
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
  // 服务器已有更新的版本：本地草稿是旧的，直接清掉，避免把旧内容盖回去
  if (serverUpdateTime.value && parsed.savedAt && parsed.savedAt <= Date.parse(serverUpdateTime.value)) {
    try {
      localStorage.removeItem(autosaveKey.value)
    } catch {
      // 忽略
    }
    return
  }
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
    // 替换正文前先收尾行内 diff，避免标记悬空
    editorRef.value?.rejectPendingRewrite()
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
  // 导出前同样按“拒绝”收尾，避免把红绿合并文本写进 .md
  autoRejectPendingRewrite(
    (count) => `已自动拒绝 ${count} 处未处理改写，已按原文导出`
  )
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
  mobileMq = window.matchMedia('(max-width: 960px)')
  isMobile.value = mobileMq.matches
  mobileMq.addEventListener('change', onMobileMqChange)
  window.addEventListener('keydown', onWindowKeydown)
  window.addEventListener('beforeunload', onBeforeUnload)
  await loadOptions()
  await loadArticle()
  await restoreLocalDraft()
  loadAiImageStatus()
  loadSyncStatus()
  autosaveTimer = setInterval(() => {
    saveLocalDraft()
    // 防抖可能因持续输入一直推迟，这里每 30 秒兜底一次
    if (dirty.value) autosaveDraft()
  }, 30000)
})

onBeforeUnmount(() => {
  editorUnmounting = true
  mobileMq?.removeEventListener('change', onMobileMqChange)
  window.removeEventListener('keydown', onWindowKeydown)
  window.removeEventListener('beforeunload', onBeforeUnload)
  // 路由离开时复位滚动锁（不能依赖 watch：卸载后 watcher 已失效）
  // reset the scroll lock on route leave (the watcher no longer runs after unmount)
  if (isMobile.value && sideOpen.value) {
    document.body.style.overflow = bodyOverflowBefore || ''
    bodyOverflowBefore = ''
    sideOpen.value = false
  }
  if (autosaveTimer) clearInterval(autosaveTimer)
  if (autosaveDebounceTimer) clearTimeout(autosaveDebounceTimer)
  // 父 beforeUnmount 早于子：先按“拒绝”收尾（正文回到原文），再存本地草稿
  // parent beforeUnmount runs before the child unmounts → reject pending first,
  // then persist the local draft so localStorage never gets the red+green merge
  editorRef.value?.rejectPendingRewrite()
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
  height: 56px;
  padding: 0 20px;
  background: var(--el-bg-color);
  border-bottom: 1px solid var(--el-border-color-lighter);
}

.topbar-left {
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 0;
}

/* 返回：与工具区同一套幽灵按钮规格 */
.back-btn.el-button {
  height: 30px;
  padding: 0 8px;
  border-radius: 8px;
  font-size: 13px;
  color: var(--el-text-color-regular);
  transition: background-color 0.18s ease, color 0.18s ease;
}

.back-btn.el-button.is-text:not(.is-disabled):hover {
  background: color-mix(in srgb, var(--el-color-primary) 8%, transparent);
  color: var(--el-color-primary);
}

.back-btn .arrow-icon {
  margin-right: 4px;
}

.back-btn:hover .arrow-icon {
  transform: translateX(-3px);
}

.topbar-title {
  font-size: 15px;
  font-weight: 600;
  color: var(--el-text-color-primary);
  white-space: nowrap;
}

.dirty-dot {
  font-size: 12px;
  color: var(--el-color-warning);
}

.autosave-status {
  font-size: 12px;
  color: var(--el-text-color-secondary);
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}

.autosave-status.is-error,
.autosave-status.is-conflict {
  color: var(--el-color-warning);
}

.autosave-short {
  display: none;
}

.autosave-conflict {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 10px 20px;
  background: var(--el-color-warning-light-9);
  border-bottom: 1px solid var(--el-color-warning-light-7);
  color: var(--el-color-warning-dark-2);
  font-size: 13px;
}

.autosave-conflict-actions {
  display: flex;
  gap: 8px;
}

.word-count {
  font-size: 12px;
  color: var(--el-text-color-secondary);
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}

.topbar-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

/* 取消 EP 相邻按钮的默认 12px 外边距，间距交给 flex gap 控制 */
.topbar-actions .el-button + .el-button {
  margin-left: 0;
}

/* 工具区：图标 + 文字的轻量按钮，悬停才浮出底色，避免一排胶囊糊成一片 */
/* tool area: icon + label ghost buttons; surfaces only on hover */
.tool-group {
  display: flex;
  align-items: center;
  gap: 1px;
  min-width: 0;
}

.tool-btn.el-button {
  height: 30px;
  padding: 0 7px;
  border-radius: 8px;
  font-size: 13px;
  font-weight: 500;
  color: var(--el-text-color-regular);
  transition: background-color 0.18s ease, color 0.18s ease;
}

.tool-btn.el-button.is-text:not(.is-disabled):hover {
  background: color-mix(in srgb, var(--el-color-primary) 8%, transparent);
  color: var(--el-color-primary);
}

.tool-btn.el-button.is-text:not(.is-disabled):active {
  background: color-mix(in srgb, var(--el-color-primary) 14%, transparent);
}

.tool-btn.el-button.is-disabled {
  background: transparent;
  color: var(--el-text-color-placeholder);
}

.tool-btn .tool-icon {
  flex: none;
  margin-right: 5px;
  color: var(--el-text-color-regular);
  transition: color 0.18s ease;
}

.tool-btn.el-button:not(.is-disabled):hover .tool-icon {
  color: var(--el-color-primary);
}

.tool-btn.el-button.is-disabled .tool-icon {
  color: var(--el-text-color-placeholder);
}

.tool-label {
  white-space: nowrap;
}

.tool-sep {
  flex: none;
  width: 1px;
  height: 16px;
  margin: 0 5px;
  background: var(--el-border-color-lighter);
}

/* 工具区与「查看文章 / 保存」组之间加一条分隔，层级更清楚 */
.topbar-divider {
  width: 1px;
  height: 18px;
  margin: 0 8px;
  background: var(--el-border-color-lighter);
}

.commit-group {
  display: flex;
  align-items: center;
  gap: 8px;
}

.view-public-btn.el-button {
  height: 30px;
  padding: 0 8px;
  border-radius: 8px;
  font-size: 13px;
  font-weight: 500;
  color: var(--el-text-color-regular);
}

.view-public-btn.el-button.is-text:not(.is-disabled):hover {
  background: color-mix(in srgb, var(--el-color-primary) 8%, transparent);
  color: var(--el-color-primary);
}

.view-public-icon {
  margin-right: 5px;
  font-size: 15px;
}

.btn-icon {
  margin-right: 5px;
  font-size: 15px;
}

.save-draft-btn,
.publish-btn {
  height: 32px;
  padding: 0 14px;
  font-size: 13px;
  font-weight: 500;
}

.save-draft-btn.el-button {
  border-color: var(--el-border-color);
  color: var(--el-text-color-regular);
  transition: border-color 0.18s ease, color 0.18s ease, background-color 0.18s ease;
}

.save-draft-btn.el-button:not(.is-disabled):hover {
  border-color: color-mix(in srgb, var(--el-color-primary) 45%, var(--el-border-color));
  color: var(--el-color-primary);
  background: color-mix(in srgb, var(--el-color-primary) 4%, transparent);
}

.publish-btn {
  box-shadow: 0 2px 8px color-mix(in srgb, var(--el-color-primary) 26%, transparent);
  transition: box-shadow 0.18s, transform 0.18s;
}

.publish-btn:hover {
  box-shadow: 0 4px 12px color-mix(in srgb, var(--el-color-primary) 34%, transparent);
  transform: translateY(-1px);
}

/* 窄屏菜单项图标 */
.menu-item {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}

.menu-item .el-icon,
.menu-item .menu-icon {
  font-size: 15px;
  color: var(--el-text-color-regular);
}

/* tooltip 需要包一层非 disabled 元素，disabled 的 button 不触发 hover */
.ingest-btn-wrap,
.version-btn-wrap {
  display: inline-flex;
}

/* 中等宽度：底栏已有字数统计，这里先让出字数信息，保住工具文字标签 */
/* medium width: drop the inline word count (the footer already has it) to keep tool labels */
@media (max-width: 1439px) {
  .word-count {
    display: none;
  }

  /* 已保存状态收成两字，把宽度留给工具文字标签 */
  .autosave-full {
    display: none;
  }

  .autosave-short {
    display: inline;
  }
}

/* 再窄：工具区收成纯图标（hover 有原生 title 提示），把宽度让给标题与保存操作 */
/* narrower: tools collapse to icons so the title and save actions keep their space */
@media (max-width: 1240px) {
  .tool-label {
    display: none;
  }

  .tool-btn.el-button {
    padding: 0 7px;
  }

  .tool-btn .tool-icon {
    margin-right: 0;
  }

  .topbar-actions {
    gap: 8px;
  }
}

/* 满幅：编辑区与侧栏直接贴住视口四边，中间只用一条分割线 */
.editor-body {
  flex: 1;
  min-height: 0;
  display: flex;
  gap: 0;
  padding: 0;
  overflow: hidden;
  background: var(--el-bg-color);
}

.editor-main {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 0;
  overflow: hidden;
  background: var(--el-bg-color);
}

/* 标题单独一条带，提供呼吸感；下方编辑器直接铺满 */
.editor-title-bar {
  flex-shrink: 0;
  padding: 12px 16px 8px;
  border-bottom: 1px solid var(--el-border-color-extra-light);
}

/* 编辑器占满标题以下的剩余高度：长文在容器内滚动，页面底部不再留白 */
.editor-canvas {
  flex: 1;
  min-height: 320px;
  display: flex;
  min-width: 0;
}

/* 满幅模式下编辑器去掉圆角和外描边，由容器负责边界 */
.editor-canvas :deep(.markdown-input .bytemd) {
  border-radius: 0;
  border-color: transparent;
}

.title-input :deep(.el-input__wrapper) {
  padding: 0 12px;
  border-radius: 10px;
  background: transparent;
  box-shadow: none;
  transition: background 0.2s ease, box-shadow 0.2s ease;
}

.title-input :deep(.el-input__wrapper:hover) {
  background: color-mix(in srgb, var(--el-text-color-primary) 3%, transparent);
}

.title-input :deep(.el-input__wrapper.is-focus) {
  background: color-mix(in srgb, var(--el-color-primary) 4%, transparent);
  box-shadow: 0 0 0 2px color-mix(in srgb, var(--el-color-primary) 22%, transparent);
}

.title-input :deep(.el-input__inner) {
  height: 52px;
  font-size: 24px;
  font-weight: 600;
  letter-spacing: -0.02em;
}

.editor-side {
  width: 330px;
  flex-shrink: 0;
  overflow-y: auto;
  padding: 16px;
  background: var(--el-bg-color);
  border-left: 1px solid var(--el-border-color-lighter);
}

.side-card {
  border-radius: 14px;
  margin-bottom: 14px;
  border: 1px solid var(--el-border-color-lighter);
  box-shadow: 0 2px 10px rgba(15, 23, 42, 0.04);
}

.side-card :deep(.el-card__header) {
  padding: 12px 16px;
  border-bottom-color: var(--el-border-color-extra-light);
}

.side-card :deep(.el-card__body) {
  padding: 14px 16px;
}

.side-title {
  position: relative;
  padding-left: 9px;
  font-size: 14px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.side-title::before {
  content: '';
  position: absolute;
  left: 0;
  top: 3px;
  bottom: 3px;
  width: 3px;
  border-radius: 2px;
  background: var(--el-color-primary);
}

.series-order {
  width: 100%;
}

.series-order-hint {
  margin: 0;
  font-size: 12px;
  color: var(--el-text-color-placeholder);
}

.series-order-list {
  margin: 0;
  padding: 0;
  list-style: none;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 10px;
  overflow: hidden;
}

.series-order-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 7px 10px;
  background: var(--el-bg-color);
  border-bottom: 1px solid var(--el-border-color-extra-light);
  font-size: 13px;
}

.series-order-item:last-child {
  border-bottom: none;
}

.series-order-item.is-current {
  background: color-mix(in srgb, var(--el-color-primary) 6%, var(--el-bg-color));
}

.series-order-item.is-pending {
  border-top: 1px dashed var(--el-color-primary);
  border-bottom: 1px dashed var(--el-color-primary);
}

.series-drag {
  cursor: grab;
  color: var(--el-text-color-placeholder);
  font-size: 12px;
  line-height: 1;
  user-select: none;
}

.series-drag:active {
  cursor: grabbing;
}

.series-index {
  width: 16px;
  flex-shrink: 0;
  text-align: right;
  font-variant-numeric: tabular-nums;
  color: var(--el-text-color-placeholder);
  font-size: 12px;
}

.series-item-title {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--el-text-color-primary);
}

.series-actions {
  display: flex;
  gap: 2px;
  flex-shrink: 0;
}

.series-actions button {
  width: 22px;
  height: 22px;
  padding: 0;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 6px;
  background: var(--el-bg-color);
  color: var(--el-text-color-secondary);
  font-size: 12px;
  line-height: 1;
  cursor: pointer;
}

.series-actions button:hover:not(:disabled) {
  border-color: var(--el-color-primary);
  color: var(--el-color-primary);
}

.series-actions button:disabled {
  opacity: 0.4;
  cursor: not-allowed;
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

.hint kbd {
  display: inline-block;
  padding: 0 4px;
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 11px;
  line-height: 16px;
  color: var(--el-text-color-regular);
  /* 暗色主题里 --el-fill-color / --el-border-color-lighter 不会反转，改用会反转的变量
     fill-color / border-color-lighter do not invert in this project's dark theme */
  background: var(--el-fill-color-light);
  border: 1px solid var(--el-border-color-light);
  border-radius: 4px;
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

/* 体检弹窗里的 AI 校对说明 */


.sync-link-btn {
  margin-top: 2px;
  font-size: 12px;
}

.category-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.category-chip {
  padding: 6px 18px;
  border: none;
  border-radius: 6px;
  background: var(--el-fill-color-light);
  color: var(--el-text-color-regular);
  font-size: 13px;
  line-height: 1.5;
  cursor: pointer;
  transition: background-color 0.18s ease, color 0.18s ease;
}

.category-chip:hover {
  color: var(--el-color-primary);
}

.category-chip.is-active {
  background: color-mix(in srgb, var(--el-color-primary) 12%, transparent);
  color: var(--el-color-primary);
  font-weight: 600;
}

.category-loading {
  font-size: 12px;
  color: var(--el-text-color-placeholder);
}

.sync-options {
  display: flex;
  flex-direction: column;
  gap: 2px;
  margin: 4px 0 6px;
}

.sync-option {
  margin-right: 0;
  height: 28px;
}

.publish-extra {
  margin-top: 10px;
  padding-top: 12px;
  border-top: 1px dashed var(--el-border-color-lighter);
}

.publish-extra-label {
  margin: 10px 0 8px;
  font-size: 12.5px;
  font-weight: 600;
  color: var(--el-text-color-regular);
}

.publish-extra-label:first-child {
  margin-top: 0;
}

.tag-hint {
  margin: 6px 0 0;
  font-size: 12px;
  color: var(--el-text-color-placeholder);
}

.publish-tip {
  margin: 0 0 14px;
  padding: 10px 12px;
  border-radius: 10px;
  background: var(--el-fill-color-lighter);
  font-size: 12px;
  line-height: 1.6;
  color: var(--el-text-color-secondary);
}

.sync-overwrite-hint {
  margin-top: 8px;
  color: var(--el-color-warning);
}

.sync-actions {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.sync-actions .el-button {
  margin-left: 0;
}

/* 同步卡内的平台互动数据 */
.sync-metrics {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin: 8px 0 4px;
  font-size: 11.5px;
  color: var(--el-text-color-secondary);
}

.sync-metrics b {
  color: var(--el-text-color-primary);
  font-weight: 600;
}

/* 同步推送卡片 */
.sync-platform-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.sync-platform-name {
  font-size: 13px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.sync-platform-state {
  font-size: 12px;
}

.sync-platform-state.is-ok {
  color: var(--el-color-success);
}

.sync-platform-state.is-empty {
  color: var(--el-text-color-placeholder);
}

.sync-record {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin: 8px 0;
  font-size: 12px;
}

.sync-link {
  color: var(--el-color-primary);
  text-decoration: none;
}

.sync-link:hover {
  text-decoration: underline;
}

.sync-time {
  color: var(--el-text-color-placeholder);
}

.sync-error {
  color: var(--el-color-danger);
}

.sync-warnings {
  margin-top: 8px;
  padding: 8px 10px;
  border-radius: 8px;
  background: var(--el-fill-color-light);
}

.sync-warnings p {
  margin: 2px 0;
  font-size: 11.5px;
  line-height: 1.5;
  color: var(--el-text-color-secondary);
}

.proofread-tip {
  margin: 12px 0 0;
  padding: 10px 14px;
  border-radius: 10px;
  background: color-mix(in srgb, var(--el-color-primary) 6%, transparent);
  font-size: 12.5px;
  line-height: 1.6;
  color: var(--el-text-color-secondary);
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

/* ---------- 窄屏（≤960px）：顶栏收纳 + 侧栏抽屉 + 底部保存条 ---------- */
@media (max-width: 960px) {
  .editor-topbar {
    height: 56px;
    padding: 0 12px;
    gap: 8px;
  }

  .topbar-left {
    gap: 8px;
    flex: 1;
    min-width: 0;
  }

  .topbar-title {
    font-size: 15px;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  /* 窄屏顶栏优先保标题：字数与自动保存时间隐藏，保存状态仍由「未保存」点与抽屉提示体现 */
  .word-count,
  .autosave-status {
    display: none;
  }

  .topbar-actions--mobile {
    flex-shrink: 0;
    gap: 6px;
  }

  .mobile-icon-btn {
    width: 32px;
    height: 32px;
    padding: 0;
  }

  /* 侧栏退出 flex 布局，改为右侧抽屉 */
  /* the sidebar leaves the flex layout and becomes a right-hand drawer */
  .editor-body {
    flex-direction: column;
    padding: 0 0 76px;
    overflow-y: auto;
  }

  .editor-main {
    overflow: visible;
    min-height: calc(100vh - 56px - 76px);
  }

  .editor-title-bar {
    padding: 10px 12px 8px;
  }

  .editor-canvas {
    flex: 1;
    min-height: calc(100vh - 56px - 130px);
  }

  .editor-side {
    position: fixed;
    top: 0;
    right: 0;
    bottom: 0;
    z-index: 2000;
    width: min(88vw, 380px);
    max-width: 100%;
    padding: 16px 14px calc(20px + env(safe-area-inset-bottom));
    background: var(--el-bg-color);
    box-shadow: -8px 0 32px rgba(0, 0, 0, 0.2);
    overflow-y: auto;
    visibility: hidden;
    transform: translateX(100%);
    transition: transform 0.26s ease, visibility 0.26s ease;

    &.is-open {
      visibility: visible;
      transform: translateX(0);
    }
  }

  .editor-side-backdrop {
    position: fixed;
    inset: 0;
    z-index: 1999;
    background: rgba(0, 0, 0, 0.42);
    opacity: 0;
    pointer-events: none;
    transition: opacity 0.24s ease;

    &.is-open {
      opacity: 1;
      pointer-events: auto;
    }
  }

  /* 固定底部操作条：z-index 低于抽屉/弹窗，打开设置时被遮罩覆盖 */
  /* fixed bottom bar sits below the drawer/dialogs */
  .mobile-save-bar {
    position: fixed;
    left: 0;
    right: 0;
    bottom: 0;
    z-index: 1900;
    display: flex;
    gap: 10px;
    padding: 10px 12px calc(10px + env(safe-area-inset-bottom));
    background: var(--el-bg-color);
    border-top: 1px solid var(--el-border-color-light);
  }

  /* 必须写在嵌套之外：纯 CSS scoped 里嵌套的 :deep() 会被编译成后代选择器，
     命中不了作为子组件根元素的 el-button（实测按钮不撑满、间距多出 12px） */
  /* keep :deep() out of nesting: pure-CSS scoped nesting compiles it into a
     descendant selector that misses the el-button root */
  .mobile-save-bar :deep(.el-button) {
    flex: 1;
    margin-left: 0;
  }
}
</style>
