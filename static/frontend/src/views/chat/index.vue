<template>
  <div class="chat-container" :class="[
    { 'dark-theme': isDarkTheme },
    { 'page-hidden': pageHidden },
    `bg-pattern-${currentBgPattern}`
  ]">
    <!-- 左侧会话列表 -->
    <div class="sidebar" :class="{ 'sidebar-collapsed': isSidebarCollapsed }">
      <!-- 新建会话按钮 -->
      <div class="action-buttons">
        <el-tooltip content="返回首页" placement="right">
          <el-button circle class="home-button" @click="goToHome">
            <el-icon>
              <HomeFilled/>
            </el-icon>
          </el-button>
        </el-tooltip>
        <el-tooltip content="新建会话" placement="right">
          <el-button type="primary" circle class="new-chat-button" @click="createNewChat('')">
            <el-icon>
              <Plus class="icon-bounce"/>
            </el-icon>
          </el-button>
        </el-tooltip>
      </div>

      <!-- 会话列表 -->
      <div class="chat-list custom-scrollbar">
        <TransitionGroup name="chat-item">
          <div
            v-for="chat in chatList"
            :key="chat.id"
            class="chat-item"
            :class="{
              active: currentChat?.id === chat.id,
              selected: selectedChats.includes(chat.id)
            }"
            @click="handleChatClick(chat)"
          >
            <div class="chat-item-content">
              <el-checkbox
                v-if="showCheckboxes"
                v-model="selectedChats"
                :value="chat.id"
                @click.stop
              />
              <div class="chat-icon-wrapper">
                <el-avatar
                  :size="40"
                  :src="chat.avatar"
                >
                  {{ chat.model?.charAt(0) }}
                </el-avatar>
              </div>
              <div class="chat-info">
                <div class="chat-title" :title="chat.name || chat.messages?.[0]?.content || ''">
                  {{ chat.name || chat.messages?.[0]?.content }}
                </div>
              </div>
            </div>
            <div class="chat-actions">
              <el-dropdown trigger="hover" @command="handleChatAction($event, chat)">
                <el-icon>
                  <More/>
                </el-icon>
                <template #dropdown>
                  <el-dropdown-menu>
                    <el-dropdown-item command="rename">重命名</el-dropdown-item>
                    <el-dropdown-item command="delete" divided>删除会话</el-dropdown-item>
                  </el-dropdown-menu>
                </template>
              </el-dropdown>
            </div>
          </div>
        </TransitionGroup>
      </div>

      <!-- 批量操作栏（底部固定，批量模式下显示） -->
      <transition name="batch-bar-fade">
        <div class="batch-actions-bar" v-if="showCheckboxes">
          <el-button type="danger" size="small" class="batch-btn" @click="batchDelete">
            <el-icon><Delete /></el-icon>
            删除
          </el-button>
          <el-button size="small" class="batch-btn cancel-btn" @click="showCheckboxes = false">
            <el-icon><Close /></el-icon>
            取消
          </el-button>
        </div>
      </transition>

      <!-- 底部操作区 -->
      <div class="sidebar-footer">
        <div class="footer-actions">
          <el-tooltip content="切换主题" placement="top">
            <div class="action-btn" @click="toggleTheme">
              <SvgIcon icon="theme" size="20" hover click/>
            </div>
          </el-tooltip>
          <el-tooltip content="切换背景" placement="top">
            <div class="action-btn" @click="showBgPatternSelector">
              <SvgIcon icon="pic" color="#1890ff" size="20" hover click/>
            </div>
          </el-tooltip>
          <el-tooltip content="批量操作" placement="top">
            <div class="action-btn" @click="toggleBatchMode">
              <SvgIcon icon="deletebatch" size="18" hover click/>
            </div>
          </el-tooltip>
        </div>
        <div class="sidebar-toggle" @click="toggleSidebar">
          <el-icon>
            <Fold/>
          </el-icon>
        </div>
      </div>
    </div>

    <!-- 右侧聊天区域 -->
    <div class="chat-main" :class="{ 'is-image-mode': isImageMode }">
      <!-- 添加展开按钮 -->
      <div
        class="sidebar-expand"
        :class="{ show: isSidebarCollapsed }"
        @click="toggleSidebar"
      >
        <el-icon>
          <Fold class="expand-icon"/>
        </el-icon>
      </div>

      <template v-if="currentChat">
        <!-- 聊天头部 -->
        <div class="chat-header">
          <div class="chat-title">
            <span class="chat-title-text" :title="currentChat.name">{{ currentChat.name }}</span>
            <span v-if="isImageMode" class="chat-mode-pill">
              <el-icon><MagicStick/></el-icon>
              AI 绘图
            </span>
            <!--            <el-tag size="small" effect="plain" class="ml-2 model-tag">{{ currentChat.model }}</el-tag>-->
          </div>
          <div class="chat-settings">
            <el-tooltip v-if="!isImageMode" content="模型设置" placement="bottom">
              <el-button circle @click="showSettings = true">
                <el-icon>
                  <Setting/>
                </el-icon>
              </el-button>
            </el-tooltip>
            <UserAvatar/>
          </div>
        </div>

        <!-- 聊天消息区域 -->
        <div class="chat-messages custom-scrollbar" ref="messagesContainer">
          <TransitionGroup name="message">
            <div
              v-for="message in visibleMessages"
              :key="message.id"
              class="message-item"
              :class="message.role"
            >
              <div class="message-avatar">
                <el-avatar
                  :size="40"
                  :src="message.role === 'user' ? userAvatar : (currentChat.preset?.avatar || aiAvatar)"
                >
                  {{ message.role === 'user' ? 'U' : (currentChat.preset?.name?.charAt(0) || 'AI') }}
                </el-avatar>
              </div>
              <div class="message-main" :class="{
                'has-workflow': getMessageWorkflow(message),
                'has-image-result': isImageResultMessage(message)
              }">
                <div class="message-content" :class="{ 'has-workflow': getMessageWorkflow(message) }">
                  <!-- 应用标签 -->
                  <div v-if="message.appName" class="message-app-tag">
                    <el-icon><Share /></el-icon>
                    <span>{{ message.appName }}</span>
                  </div>
                  <!-- 生图请求的比例标签（历史消息按后续图片推断） -->
                  <div
                    v-if="message.role === 'user' && userMessageRatio(message)"
                    class="message-ratio-tag"
                    :title="`图片比例 ${userMessageRatio(message)}`"
                  >{{ userMessageRatio(message) }}</div>
                  <!-- 多模态图片显示 -->
                  <div v-if="message.images && message.images.length > 0" class="message-images">
                    <div v-for="(imgUrl, idx) in message.images" :key="idx" class="image-item" @click="previewMessageImage(message.images, idx)">
                      <img :src="imgUrl" :alt="`图片 ${idx + 1}`" />
                      <div class="image-overlay">
                        <el-icon><ZoomIn /></el-icon>
                      </div>
                    </div>
                  </div>
                  <!-- 多模态附件显示 -->
                  <div v-if="message.attachments && message.attachments.length > 0" class="message-attachments">
                    <div v-for="(att, idx) in message.attachments" :key="idx" class="attachment-item" @click="downloadAttachment(att)">
                      <div class="attachment-icon" :class="getAttachmentClass(att.fileType)">
                        <el-icon><Document /></el-icon>
                      </div>
                      <div class="attachment-info">
                        <div class="attachment-name">{{ att.fileName }}</div>
                        <div class="attachment-size">{{ formatFileSize(att.fileSize) }}</div>
                      </div>
                      <el-icon class="download-icon"><Download /></el-icon>
                    </div>
                  </div>
                  <!-- 文件附件 -->
                  <div v-if="message.files && message.files.length > 0" class="message-files">
                    <div v-for="(fileName, idx) in message.files" :key="idx" class="file-chip">
                      <el-icon><Document /></el-icon>
                      <span>{{ fileName }}</span>
                    </div>
                  </div>
                  <!-- 生图结果：生成中占位卡 / 失败重试卡 / 图片卡 -->
                  <div v-if="isImageResultMessage(message)" class="generated-image-block">
                    <div
                      v-if="imageStatusOf(message) === 'generating'"
                      class="image-generating-card"
                      :style="imageCardStyle(message.imageRatio)"
                      role="status"
                      aria-live="polite"
                    >
                      <div class="image-aurora" aria-hidden="true">
                        <span class="aurora-blob blob-a"></span>
                        <span class="aurora-blob blob-b"></span>
                        <span class="aurora-blob blob-c"></span>
                      </div>
                      <div class="image-skeleton" aria-hidden="true">
                        <span class="image-skeleton-shimmer"></span>
                      </div>
                      <div class="image-generating-overlay">
                        <span class="image-generating-orb">
                          <el-icon><MagicStick/></el-icon>
                        </span>
                        <span class="image-generating-title">
                          正在绘制
                          <span class="generating-dots" aria-hidden="true"><i></i><i></i><i></i></span>
                        </span>
                        <span class="image-generating-meta">
                          用时 {{ imageElapsedSeconds(message) }} 秒
                        </span>
                        <button
                          v-if="isTyping"
                          type="button"
                          class="image-stop-btn"
                          @click="stopGeneration"
                        >
                          <el-icon><CircleClose/></el-icon>
                          停止
                        </button>
                      </div>
                    </div>

                    <div
                      v-else-if="imageStatusOf(message) === 'failed'"
                      class="image-failed-card"
                    >
                      <div class="image-failed-glow" aria-hidden="true"></div>
                      <div class="image-failed-icon">
                        <el-icon><CircleClose/></el-icon>
                      </div>
                      <div class="image-failed-text" :title="message.content || '图片生成失败，请重试'">
                        {{ message.content || '图片生成失败，请重试' }}
                      </div>
                      <button
                        type="button"
                        class="image-retry-btn"
                        :disabled="isTyping"
                        @click="retryImageGeneration(message)"
                      >
                        <el-icon><RefreshRight/></el-icon>
                        重试
                      </button>
                    </div>

                    <template v-else>
                      <div
                        v-for="(img, idx) in generatedImagesOf(message)"
                        :key="img.key || img.url || idx"
                        class="generated-image-item"
                      >
                        <div
                          class="generated-image-card"
                          :style="imageCardStyle(img.ratio || message.imageRatio)"
                        >
                          <button
                            v-if="img.url"
                            type="button"
                            class="generated-image-button"
                            :aria-label="`查看大图：${img.prompt || '生成图片'}`"
                            @click="previewGeneratedImage(message, idx)"
                          >
                            <img
                              :src="img.url"
                              :alt="img.prompt || 'AI 生成的图片'"
                              loading="lazy"
                              @load="onGeneratedImageLoad"
                            />
                            <span class="image-card-overlay" aria-hidden="true">
                              <span class="image-card-hint">
                                <el-icon><ZoomIn/></el-icon>
                                查看大图
                              </span>
                              <span class="image-card-ratio">{{ img.ratio || message.imageRatio || '1:1' }}</span>
                            </span>
                          </button>
                          <div v-else class="generated-image-missing" title="图片地址已失效">
                            图片地址已失效
                          </div>
                        </div>
                        <div class="generated-image-meta">
                          <span class="image-meta-chip image-meta-model">
                            <el-icon><MagicStick/></el-icon>
                            {{ imageModelLabel(img.model) }}
                          </span>
                          <span v-if="img.size" class="image-meta-chip">{{ formatImageSize(img.size) }}</span>
                          <span v-if="img.prompt" class="image-meta-prompt" :title="img.prompt">
                            {{ img.prompt }}
                          </span>
                        </div>
                        <div class="generated-image-actions">
                          <button
                            type="button"
                            class="image-action-btn"
                            :disabled="!img.url"
                            @click="previewGeneratedImage(message, idx)"
                          >
                            <el-icon><ZoomIn/></el-icon>
                            <span>查看大图</span>
                          </button>
                          <button
                            type="button"
                            class="image-action-btn"
                            :disabled="!img.url"
                            @click="downloadGeneratedImage(img)"
                          >
                            <el-icon v-if="isDownloadingImage(img)" class="is-spinning"><Loading/></el-icon>
                            <el-icon v-else><Download/></el-icon>
                            <span>下载</span>
                          </button>
                          <button
                            type="button"
                            class="image-action-btn image-action-primary"
                            :disabled="isTyping"
                            @click="regenerateImage(message, img)"
                          >
                            <el-icon><RefreshRight/></el-icon>
                            <span>再生成一张</span>
                          </button>
                          <button
                            type="button"
                            class="image-action-btn image-action-ghost"
                            @click="copyGeneratedPrompt(message, img)"
                          >
                            <el-icon><CopyDocument/></el-icon>
                            <span>复制提示词</span>
                          </button>
                        </div>
                      </div>
                    </template>
                  </div>
                  <!-- 添加思考过程组件 -->
                  <div v-if="message.reasoningContent" class="thought-process">
                    <div class="thought-header" @click="toggleThought(message)">
                      <el-icon :class="{ 'is-fold': !message.showThought }">
                        <ArrowRight/>
                      </el-icon>
                      <span>已深度思考 {{
                          isCurrentStreamingMessage(message) ?
                            `(用时${messageThoughtTimes.get(message.id)?.duration || 0}秒)` :
                            messageThoughtTimes.has(message.id) ?
                              `(用时${messageThoughtTimes.get(message.id).duration}秒)` :
                              ''
                        }}</span>
                    </div>
                    <div v-show="message.showThought" class="thought-content">
                      {{ message.reasoningContent }}
                    </div>
                  </div>
                  <WorkflowMessage
                    v-if="getMessageWorkflow(message)"
                    :app-name="message.appName || ''"
                    :workflow="getMessageWorkflow(message)"
                    :artifacts="parseJsonField(message.artifacts)"
                    :node-logs="parseJsonField(message.executionLogs)"
                  />
                  <div
                    v-if="shouldRenderMessageText(message)"
                    class="message-text"
                    v-html="renderMessage(message.content)"
                  ></div>
                </div>
                <div v-if="!isImageResultMessage(message)" class="message-actions">
                  <el-button text size="small" @click="copyMessage(message)">
                    <template #icon>
                      <CopyDocument/>
                    </template>
                    复制
                  </el-button>
                  <el-button text size="small" @click="regenerateMessage(message)"
                             v-if="message.role === 'assistant'">
                    <template #icon>
                      <RefreshRight/>
                    </template>
                    重新生成
                  </el-button>
                </div>
              </div>
            </div>
          </TransitionGroup>

          <!-- 生图空状态：灵感提示（仅新会话、尚未提问时显示） -->
          <div v-if="showImageHero" class="image-hero">
            <div class="image-hero-orb">
              <span class="image-hero-orb-ring"></span>
              <el-icon><MagicStick/></el-icon>
            </div>
            <h2 class="image-hero-title">把想象变成画面</h2>
            <p class="image-hero-subtitle">描述场景、光线与风格，AI 为你绘制</p>
            <div class="image-idea-grid">
              <button
                v-for="idea in imageIdeas"
                :key="idea.title"
                type="button"
                class="image-idea-card"
                :class="`tone-${idea.tone}`"
                @click="applyImageIdea(idea)"
              >
                <span class="image-idea-icon">
                  <el-icon><component :is="idea.icon"/></el-icon>
                </span>
                <span class="image-idea-info">
                  <span class="image-idea-title">{{ idea.title }}</span>
                  <span class="image-idea-text">{{ idea.prompt }}</span>
                </span>
              </button>
            </div>
          </div>

          <!-- 点点加载动画，紧贴下一个 assistant 消息顶部左侧 -->
          <div v-if="currentChat && messageLoadingMap.get(currentChat.id) && !isImageMode" class="dot-loading-indicator">
            <div class="dot-typing">
              <span class="dot"></span>
              <span class="dot"></span>
              <span class="dot"></span>
            </div>
          </div>

          <!-- 输入提示 -->
          <div v-if="isTyping && !isImageMode" class="typing-indicator">
            <div class="typing-dot"></div>
            <div class="typing-dot"></div>
            <div class="typing-dot"></div>
          </div>
        </div>

        <!-- 聊天输入区域 -->
        <div class="chat-input" :class="{ 'is-image-mode': isImageMode }">
          <div class="resize-handle" @mousedown="startResize"></div>
          <div class="quick-settings">
            <div class="model-selector">
              <el-popover
                v-model:visible="modelPopoverVisible"
                placement="top"
                :width="320"
                trigger="click"
                popper-class="model-popover"
              >
                <template #reference>
                  <div class="current-model" :class="{ 'is-image': isImageMode }">
                    <div class="model-icon">
                      <el-avatar :size="24" :src="currentModel?.avatar">
                        {{ modelDisplayName(currentModel).charAt(0) }}
                      </el-avatar>
                    </div>
                    <span class="model-name" :title="currentModel?.name" v-text="modelDisplayName(currentModel)"></span>
                    <span v-if="isImageMode" class="model-mode-badge">生图</span>
                    <el-icon class="arrow-icon">
                      <ArrowDown/>
                    </el-icon>
                  </div>
                </template>
                <div class="model-list">
                  <el-empty v-if="availableModels.length === 0 && !loadingModels" description="暂无可用模型"/>
                  <el-skeleton v-else-if="loadingModels" :rows="3" animated/>
                  <template v-else>
                    <template v-if="imageModelOptions.length > 0">
                      <div class="model-section-label">
                        <el-icon><MagicStick/></el-icon>
                        图像生成
                      </div>
                      <div
                        v-for="model in imageModelOptions"
                        :key="model.name"
                        class="model-item model-item-image"
                        :class="{ active: currentChat.model === model.name }"
                        @click="selectModel(model)"
                      >
                        <div class="model-item-icon image-icon" :class="model.tag">
                          <el-avatar :size="24" :src="model.avatar">
                            {{ modelDisplayName(model).charAt(0) }}
                          </el-avatar>
                        </div>
                        <div class="model-item-info">
                          <div class="model-item-name">
                            <span :title="model.name">{{ modelDisplayName(model) }}</span>
                            <span class="model-mode-badge">生图</span>
                          </div>
                          <div class="model-item-desc" :title="model.description">{{ model.description }}</div>
                        </div>
                        <el-icon v-if="currentChat.model === model.name">
                          <Check/>
                        </el-icon>
                      </div>
                    </template>
                    <template v-if="textModelOptions.length > 0">
                      <div class="model-section-label">对话模型</div>
                      <div
                        v-for="model in textModelOptions"
                        :key="model.name"
                        class="model-item"
                        :class="{ active: currentChat.model === model.name }"
                        @click="selectModel(model)"
                      >
                        <div class="model-item-icon" :class="model.tag">
                          <el-avatar :size="24" :src="model.avatar">
                            {{ model.name.charAt(0) }}
                          </el-avatar>
                        </div>
                        <div class="model-item-info">
                          <div class="model-item-name">
                            <span :title="model.name">{{ model.name }}</span>
                          </div>
                          <div class="model-item-desc" :title="model.description">{{ model.description }}</div>
                        </div>
                        <el-icon v-if="currentChat.model === model.name">
                          <Check/>
                        </el-icon>
                      </div>
                    </template>
                  </template>
                </div>
              </el-popover>
            </div>
            <div class="quick-actions">
              <el-tooltip content="AI 助手市场" placement="top">
                <div class="action-btn" @click="showPresetMarket = true" v-permission:login>
                  <SvgIcon icon="ai" size="30" hover click/>
                </div>
              </el-tooltip>
              <div class="feature-toggles" v-if="!isImageMode && currentModel?.tag?.includes('联网搜索')">
                <el-tooltip content="联网搜索" placement="top">
                  <div
                    class="feature-toggle"
                    @click="toggleWebSearch"
                  >
                    <SvgIcon v-if="currentChat.webSearch" icon="network-active" size="28" hover click/>
                    <SvgIcon v-else icon="network" size="24" hover click/>
                  </div>
                </el-tooltip>
              </div>
            </div>
          </div>
          <!-- 生图模式工具栏：比例 / 提示词优化 / 今日额度 -->
          <div v-if="isImageMode" class="image-toolbar">
            <div class="image-toolbar-main">
              <span class="image-ratio-label">画幅</span>
              <div class="ratio-picker" role="radiogroup" aria-label="图片比例">
                <button
                  v-for="option in imageRatioOptions"
                  :key="option.value"
                  type="button"
                  role="radio"
                  class="ratio-chip"
                  :class="{ active: imageRatio === option.value }"
                  :aria-checked="imageRatio === option.value"
                  :title="`${option.label} 画幅`"
                  @click="imageRatio = option.value"
                >
                  <span
                    class="ratio-glyph"
                    :style="{ aspectRatio: ratioAspect(option.value) }"
                    aria-hidden="true"
                  ></span>
                  <span class="ratio-text">{{ option.label }}</span>
                </button>
              </div>
            </div>
            <div class="image-toolbar-actions">
              <el-button
                class="optimize-btn"
                size="small"
                :loading="optimizeLoading"
                :disabled="optimizeLoading || isTyping || !messageInput.trim()"
                :title="isTyping ? '图片生成中，暂不能优化提示词' : '用 AI 润色当前提示词'"
                @click="optimizePrompt"
              >
                <el-icon v-if="!optimizeLoading"><MagicStick /></el-icon>
                优化提示词
              </el-button>
              <el-tooltip :content="imageQuotaTip" placement="top">
                <span class="image-quota">{{ imageQuotaText }}</span>
              </el-tooltip>
            </div>
          </div>
          <div class="input-wrapper" style="position: relative;">
            <!-- @ 应用选择浮层（生图模式关闭） -->
            <AppMentionPopup
              v-if="!isImageMode"
              ref="appMentionPopup"
              :visible="showAppMention"
              @select="handleAppSelect"
              @close="showAppMention = false"
            />
            <!-- 应用文件上传区域 -->
            <div v-if="!isImageMode && selectedApp && hasFileField" class="app-file-upload">
              <div v-for="field in fileFields" :key="field.name" class="file-field">
                <div v-if="appUploadedFiles[field.name]" class="uploaded-file">
                  <el-icon class="file-icon"><Document /></el-icon>
                  <span class="file-name">{{ appUploadedFiles[field.name].name }}</span>
                  <span class="file-size">{{ formatFileSize(appUploadedFiles[field.name].size) }}</span>
                  <el-icon class="remove-file" @click="removeAppFile(field.name)"><Close /></el-icon>
                </div>
                <div v-else class="upload-trigger" @click="triggerAppFileInput(field.name)">
                  <el-icon><Upload /></el-icon>
                  <span>{{ field.label || '上传文件' }}<span v-if="field.required" class="required-mark">*</span></span>
                  <span class="upload-hint" v-if="field.accept">{{ field.accept }}</span>
                </div>
              </div>
            </div>
            <!-- 提示词优化结果 chip -->
            <div v-if="isImageMode && optimizedActive" class="optimize-chip-row">
              <button
                type="button"
                class="optimize-chip"
                title="恢复优化前的提示词"
                @click="restoreOriginalPrompt"
              >
                <el-icon><MagicStick /></el-icon>
                已优化 · 恢复原文
              </button>
            </div>
            <!-- 多模态文件预览 -->
            <ChatFileUpload
              v-if="!isImageMode"
              :files="chatFiles"
              @remove="removeChatFile"
            />
            <!-- 拖拽上传区域（生图模式禁用） -->
            <div
              ref="textareaWrapperRef"
              class="textarea-wrapper"
              :class="{ 'is-dragging': !isImageMode && isDragging }"
              @drop="handleDrop"
              @dragover.prevent
              @dragenter="handleDragEnter"
              @dragleave="handleDragLeave"
            >
              <!-- 文件上传按钮（生图模式隐藏） -->
              <div v-if="!isImageMode" class="multimodal-actions">
                <el-tooltip v-if="isMultimodalModel" content="上传图片" placement="top">
                  <div class="upload-btn" @click="triggerFileInput('image')">
                    <el-icon><Picture /></el-icon>
                  </div>
                </el-tooltip>
                <el-tooltip content="上传文件" placement="top">
                  <div class="upload-btn" @click="triggerFileInput('file')">
                    <el-icon><Paperclip /></el-icon>
                  </div>
                </el-tooltip>
              </div>
              <div class="input-area" ref="inputAreaRef">
                <div
                  ref="editorRef"
                  class="editor-div"
                  contenteditable="true"
                  :data-placeholder="getInputPlaceholder()"
                  @input="handleEditorInput"
                  @keydown="handleInputKeydown"
                  @paste="handlePaste"
                  spellcheck="false"
                ></div>
              </div>
              <!-- 拖拽提示 -->
              <div v-if="!isImageMode && isDragging" class="drag-overlay">
                <el-icon class="drag-icon"><Upload /></el-icon>
                <span>拖拽文件到此处上传</span>
              </div>
            </div>
            <div class="input-actions">
              <el-button-group>
                <el-tooltip content="停止生成" placement="top" v-if="isTyping">
                  <el-button circle @click="stopGeneration">
                    <el-icon>
                      <CircleClose/>
                    </el-icon>
                  </el-button>
                </el-tooltip>
                <el-tooltip content="发送消息" placement="top">
                  <el-button type="primary" circle @click="sendMessage" class="send-button">
                    <el-icon>
                      <Position/>
                    </el-icon>
                  </el-button>
                </el-tooltip>
              </el-button-group>
            </div>
          </div>
        </div>
      </template>

      <!-- 空状态 -->
      <div v-else class="chat-empty">
        <el-empty description="选择或创建一个会话开始聊天">
          <el-button type="primary" @click="createNewChat('')" class="create-button">
            <template #icon>
              <Plus/>
            </template>
            新建会话
          </el-button>
        </el-empty>
      </div>
    </div>

    <!-- 设置对话框 -->
    <el-dialog
      v-model="showSettings"
      title="高级参数设置"
      width="560px"
      destroy-on-close
      class="settings-dialog"
    >
      <div class="settings-content">
        <div class="settings-tip">
          <el-icon class="settings-tip-icon"><InfoFilled /></el-icon>
          <span>参数仅对当前会话生效，点击「确认」后立即生效并持久化，刷新页面不丢失。不同模型/渠道对参数的支持程度不同，部分参数可能被渠道忽略。</span>
        </div>
        <el-form label-position="top">
          <el-form-item label="最大Token数">
            <div class="token-input-row">
              <el-input-number
                v-model="currentChat.maxTokens"
                :min="1"
                :max="65536"
                class="w-full"
              />
              <span class="token-k-badge">{{ formatTokensK(currentChat.maxTokens) }}</span>
            </div>
            <div class="param-desc">本次回答最多生成的 token 数（含思考过程）。推理模型（如 DeepSeek-R1）会把大量配额消耗在「思考」上，配额不足会导致回答被截断甚至没有正文。默认 8192（8K）已适配 DeepSeek 官方上限；Claude 4 / Gemini 2.5 等支持最高 65536（64K）。若回答中途被截断，请调大此值。</div>
          </el-form-item>
          <el-form-item label="温度 (Temperature)">
            <el-slider
              v-model="currentChat.temperature"
              :min="0"
              :max="2"
              :step="0.1"
              :default-value="0"
              show-input
            />
            <div class="param-desc">控制输出的随机性与创造性：值越低回答越确定、严谨，越高越发散、有创意。代码/数学等精确任务建议 0.2~0.7，创意写作建议 0.8~1.5。</div>
          </el-form-item>
          <el-form-item label="Top-P 采样 (top_p)">
            <el-slider
              v-model="currentChat.topP"
              :min="0"
              :max="1"
              :step="0.05"
              show-input
            />
            <div class="param-desc">核采样：仅从累计概率达到该值的 token 中采样。与温度共同控制多样性，建议两者只调其一，避免效果互相抵消。</div>
          </el-form-item>
          <el-form-item label="Top-K 采样 (top_k)">
            <el-input-number
              v-model="currentChat.topK"
              :min="1"
              :max="100"
              class="w-full"
            />
            <div class="param-desc">仅从概率最高的 K 个 token 中采样（部分模型忽略此参数）。设为 1 时完全确定（贪婪解码）。</div>
          </el-form-item>
          <el-form-item label="存在惩罚 (presence_penalty)">
            <el-slider
              v-model="currentChat.presencePenalty"
              :min="-2"
              :max="2"
              :step="0.1"
              show-input
            />
            <div class="param-desc">对已出现过的 token 施加惩罚，鼓励模型谈论新内容、减少重复。正值提高话题多样性，负值使输出更稳定。</div>
          </el-form-item>
          <el-form-item label="频率惩罚 (frequency_penalty)">
            <el-slider
              v-model="currentChat.frequencyPenalty"
              :min="-2"
              :max="2"
              :step="0.1"
              show-input
            />
            <div class="param-desc">按 token 出现频率成比例惩罚，抑制逐字重复。正值抑制重复，负值允许更多重复。</div>
          </el-form-item>
          <el-form-item label="重复惩罚 (repetition_penalty)">
            <el-slider
              v-model="currentChat.repetitionPenalty"
              :min="1"
              :max="2"
              :step="0.1"
              show-input
            />
            <div class="param-desc">对重复内容进行整体惩罚（部分渠道专属参数，如字节豆包/Volcengine）。1.0 表示不惩罚，值越高越不易重复。</div>
          </el-form-item>
        </el-form>
      </div>
      <template #footer>
        <el-button @click="resetSettings">
          <el-icon><RefreshLeft /></el-icon>
          <span>恢复默认</span>
        </el-button>
        <el-button @click="showSettings = false">取消</el-button>
        <el-button type="primary" @click="saveSettings">确认</el-button>
      </template>
    </el-dialog>

    <!-- 背景切换对话框 -->
    <el-dialog
      v-model="showBgPatternDialog"
      title="选择背景样式"
      width="360px"
      class="bg-patterns-dialog"
    >
      <div class="patterns-grid">
        <div
          v-for="pattern in bgPatterns"
          :key="pattern.value"
          class="pattern-item"
          :class="[
            `pattern-${pattern.value}`,
            { active: currentBgPattern === pattern.value }
          ]"
          @click="selectBgPattern(pattern.value)"
        >
          <div class="pattern-name">{{ pattern.label }}</div>
        </div>
      </div>
    </el-dialog>

    <!-- AI 助手市场 -->
    <PresetMarket
      v-model:visible="showPresetMarket"
      @select="handlePresetSelect"
    />

    <!-- @ 应用提及（已通过 input-wrapper 内联渲染） -->

    <!-- Theme Drawer -->
    <ThemeDrawer
      v-model="showThemeDrawer"
    />

    <!-- 聊天图片预览器 -->
    <el-image-viewer
      v-if="imagePreviewVisible"
      :url-list="imagePreviewList"
      :initial-index="imagePreviewIndex"
      @close="imagePreviewVisible = false"
    />
  </div>
</template>

<script setup name="ChatView">
import {ref, computed, onMounted, nextTick, onUnmounted, watch} from 'vue'
import {useRouter, useRoute} from 'vue-router'
import {ElMessage, ElMessageBox, ElCheckbox} from 'element-plus'
import {useConversationStore} from '@/stores/conversation'
import {useUserStore} from '@/stores/user'
import {useThemeStore} from '@/stores/theme'
import {
  ArrowDown,
  ArrowRight,
  Check,
  CircleClose,
  CopyDocument,
  Delete,
  Document,
  Download,
  HomeFilled,
  InfoFilled,
  Loading,
  MagicStick,
  Moon,
  Paperclip,
  Picture,
  Plus,
  Position,
  RefreshLeft,
  RefreshRight,
  Setting,
  More,
  Close,
  Share,
  Sunrise,
  Upload,
  ZoomIn,
} from '@element-plus/icons-vue'
import {marked} from 'marked';
// lib/common：35 个常用语言（go/js/ts/sql/bash/yaml…），较全量包省 ~250KB gzip；
// 未收录语言走 getLanguage 守卫降级纯文本，highlightAuto 同样受支持
import hljs from 'highlight.js/lib/common';
import 'highlight.js/styles/atom-one-dark.css';
import javascript from 'highlight.js/lib/languages/javascript'
import typescript from 'highlight.js/lib/languages/typescript'
import python from 'highlight.js/lib/languages/python'
import java from 'highlight.js/lib/languages/java'
import cpp from 'highlight.js/lib/languages/cpp'
import csharp from 'highlight.js/lib/languages/csharp'
import go from 'highlight.js/lib/languages/go'
import rust from 'highlight.js/lib/languages/rust'
import sql from 'highlight.js/lib/languages/sql'
import xml from 'highlight.js/lib/languages/xml'
import css from 'highlight.js/lib/languages/css'
import scss from 'highlight.js/lib/languages/scss'
import json from 'highlight.js/lib/languages/json'
import yaml from 'highlight.js/lib/languages/yaml'
import markdown from 'highlight.js/lib/languages/markdown'
import bash from 'highlight.js/lib/languages/bash'
import shell from 'highlight.js/lib/languages/shell'
import dockerfile from 'highlight.js/lib/languages/dockerfile'
import PresetMarket from '@/components/chat/PresetMarket.vue'
import AppMentionPopup from '@/components/chat/AppMentionPopup.vue'
import WorkflowMessage from '@/components/chat/WorkflowMessage.vue'
import ChatFileUpload from '@/components/chat/ChatFileUpload.vue'
import 'github-markdown-css/github-markdown-light.css'
import 'github-markdown-css/github-markdown-dark.css'
import UserAvatar from '@/components/common/UserAvatar.vue'
import ThemeDrawer from '@/components/common/ThemeDrawer.vue'
import SvgIcon from "@/components/common/SvgIcon.vue";
import wsManager from '@/utils/websocket/manager'
import {createChatMessage, createImageMessage, createStopMessage} from '@/utils/websocket/types'
import {defaultApi} from '@/api'
import {getAuthHeaders} from '@/api/auth'
import aiAvatar from '@/assets/images/ai_avatar.png'

// 注册语言
hljs.registerLanguage('javascript', javascript)
hljs.registerLanguage('typescript', typescript)
hljs.registerLanguage('python', python)
hljs.registerLanguage('java', java)
hljs.registerLanguage('cpp', cpp)
hljs.registerLanguage('csharp', csharp)
hljs.registerLanguage('go', go)
hljs.registerLanguage('rust', rust)
hljs.registerLanguage('sql', sql)
hljs.registerLanguage('xml', xml)
hljs.registerLanguage('css', css)
hljs.registerLanguage('scss', scss)
hljs.registerLanguage('json', json)
hljs.registerLanguage('yaml', yaml)
hljs.registerLanguage('markdown', markdown)
hljs.registerLanguage('bash', bash)
hljs.registerLanguage('shell', shell)
hljs.registerLanguage('dockerfile', dockerfile)

// 配置 marked
marked.setOptions({
  highlight: function (code, lang) {
    if (lang && hljs.getLanguage(lang)) {
      try {
        return hljs.highlight(lang, code).value;
      } catch (err) {
        console.warn('Language highlight error:', err);
      }
    }
    try {
      return hljs.highlightAuto(code).value;
    } catch (err) {
      console.warn('Auto highlight error:', err);
      return code;
    }
  },
  langPrefix: 'hljs language-',
  breaks: true,
  gfm: true,
  headerIds: false,
  mangle: false
})

// 渲染消息内容（带内容缓存）：
// 流式更新时消息内容变化频繁，仅内容真正变化时才重新解析 markdown，
// 避免每条消息在每次重渲染时都全量解析导致抖动
const renderedContentCache = new Map()
const RENDER_CACHE_MAX = 200
const renderMessage = (content) => {
  const key = String(content || '')
  const cached = renderedContentCache.get(key)
  if (cached !== undefined) {
    return cached
  }

  let result
  try {
    // 自定义代码块渲染
    const renderer = new marked.Renderer();
    renderer.code = ({text, lang}) => {
      // 确保 code 是字符串类型
      const codeStr = String(text || '');
      const validLang = hljs.getLanguage(lang) ? lang : 'plaintext';

      let highlightedCode;
      try {
        highlightedCode = hljs.highlight(codeStr, {language: validLang}).value;
      } catch (err) {
        console.warn('Language highlight error:', err);
        highlightedCode = hljs.highlight(codeStr, {language: 'plaintext'}).value;
      }

      // 生成唯一ID用于复制功能
      const blockId = `code-block-${Date.now()}-${Math.random().toString(36).substr(2, 9)}`;

      return `
        <pre class="code-block" id="${blockId}">
          <div class="code-header">
            <div class="lang-info">
              <span class="code-lang">${validLang.toUpperCase()}</span>
            </div>
            <button class="copy-button" onclick="(() => {
              const codeBlock = document.getElementById('${blockId}');
              const code = codeBlock.querySelector('code').textContent;
              const button = codeBlock.querySelector('.copy-button');
              navigator.clipboard.writeText(code)
                .then(() => {
                  button.innerHTML = '<span>已复制</span>';
                  setTimeout(() => {
                    button.innerHTML = '<span>复制</span>';
                  }, 2000);
                })
                .catch(() => {
                  button.innerHTML = '<span>复制失败</span>';
                  setTimeout(() => {
                    button.innerHTML = '<span>复制</span>';
                  }, 2000);
                });
            })()">
              <span>复制</span>
            </button>
          </div>
          <code class="hljs language-${validLang}">${highlightedCode}</code>
        </pre>
      `.trim();
    };

    marked.use({renderer});
    const rendered = marked(key);
    result = `<div class="markdown-body">${rendered}</div>`;
  } catch (err) {
    console.error('Markdown rendering error:', err);
    result = key;
  }

  // 缓存渲染结果；超过上限时清空，防止内存膨胀
  renderedContentCache.set(key, result)
  if (renderedContentCache.size > RENDER_CACHE_MAX) {
    renderedContentCache.clear()
  }
  return result
}

// 使用主题 store
const themeStore = useThemeStore()
const userStore = useUserStore()
const conversationStore = useConversationStore()

// 状态
const isDarkTheme = computed(() => themeStore.isDark)
const isSidebarCollapsed = ref(false)
const showSettings = ref(false)
const messageInput = ref('')
const messagesContainer = ref(null)

// 使用 conversationStore 管理会话
const chatList = computed(() => conversationStore.conversations)
const currentChat = computed({
  get: () => conversationStore.currentConversation,
  set: (value) => conversationStore.setCurrentConversation(value)
})


// 头像
const userAvatar = userStore.avatar
// const aiAvatar = '@/assets/images/ai-avatar.png'

// 可用模型列表
const availableModels = ref([])
const loadingModels = ref(false)
// 模型下拉分组：生图模型置顶，避免与一长串文本模型混在一起
const imageModelOptions = computed(() => availableModels.value.filter(model => model.capability === 'image'))
const textModelOptions = computed(() => availableModels.value.filter(model => model.capability !== 'image'))
// 当前选中模型
const currentModel = ref(null)
// 模型下拉显隐：选中后立即收起，避免浮层遮住对话
const modelPopoverVisible = ref(false)

// ---- 生图模式状态 ----
// 由当前模型的 capability 驱动，不新增独立开关
const isImageMode = computed(() => currentModel.value?.capability === 'image')
const imageRatioOptions = [
  {label: '1:1', value: '1:1'},
  {label: '4:3', value: '4:3'},
  {label: '3:4', value: '3:4'},
  {label: '16:9', value: '16:9'},
  {label: '9:16', value: '9:16'}
]

// 生图空状态灵感：点击直接填入提示词（不自动发送，允许用户再改）
const imageIdeas = [
  {
    icon: Moon,
    tone: 'violet',
    title: '霓虹都市',
    prompt: '雨夜的赛博朋克城市，霓虹灯牌倒映在积水路面，电影感广角，蓝紫冷色调'
  },
  {
    icon: Sunrise,
    tone: 'amber',
    title: '治愈插画',
    prompt: '一只橘猫在洒满阳光的窗台上打盹，旁边有一盆绿植，水彩插画，柔和光线'
  },
  {
    icon: Picture,
    tone: 'cyan',
    title: '电影风景',
    prompt: '雪山之巅的孤独灯塔，极光夜空，竖版电影海报，冷冽空气感'
  },
  {
    icon: MagicStick,
    tone: 'pink',
    title: '极简海报',
    prompt: '极简 3D 科技产品海报，蓝紫渐变背景，柔和体积光，留白构图'
  }
]

// 生图模型显示名：完整模型名太长，chip 与下拉使用友好短名
const imageModelLabel = (name) => {
  const value = String(name || '')
  if (!value) return 'AI 绘图'
  if (/seedream-5-0/i.test(value)) return 'Seedream 5.0'
  if (/mock-image/i.test(value)) return 'Mock 生图'
  return value.replace(/^doubao-/i, '')
}

const modelDisplayName = (model) => {
  if (!model) return ''
  if (model.capability === 'image') return imageModelLabel(model.name)
  return model.name
}

// 比例 → CSS aspect-ratio（自定义比例控件的小方框）
const ratioAspect = (ratio) => {
  const map = {
    '1:1': '1 / 1',
    '4:3': '4 / 3',
    '3:4': '3 / 4',
    '16:9': '16 / 9',
    '9:16': '9 / 16'
  }
  return map[ratio] || '1 / 1'
}

const formatImageSize = (size) => String(size || '').replace(/x/i, ' × ')
const imageRatio = ref('1:1')
const imageQuota = ref(null)
const imageQuotaLoading = ref(false)
let imageQuotaSeq = 0
const optimizeLoading = ref(false)
const optimizedActive = ref(false)
const optimizedSource = ref('')
const downloadingImageKeys = ref(new Set())

// 生成中用时秒数：按 imageStartedAt 与当前时钟差计算，后台标签页节流也不影响真实用时
const nowTick = ref(Date.now())
let imageClockTimer = null

// 页面隐藏时暂停骨架微光动画（避免后台标签页持续动画）
const pageHidden = ref(document.visibilityState === 'hidden')
const handleVisibilityChange = () => {
  pageHidden.value = document.visibilityState === 'hidden'
}

const imageQuotaText = computed(() => {
  if (imageQuota.value?.configured === false) return '生图服务未配置'
  if (imageQuota.value?.unlimited) return '管理员不限'
  if (imageQuota.value && typeof imageQuota.value.remaining === 'number') {
    return `今日剩余 ${imageQuota.value.remaining} 张`
  }
  return imageQuotaLoading.value ? '额度加载中…' : '额度暂不可用'
})

const imageQuotaTip = computed(() => {
  const quota = imageQuota.value
  if (!quota) {
    return imageQuotaLoading.value ? '正在查询今日生图额度' : '生图额度信息暂时不可用'
  }
  if (quota.configured === false) return '后台尚未配置生图渠道'
  if (quota.unlimited) return '管理员账号不限制生图次数'
  const used = typeof quota.used === 'number' ? quota.used : 0
  const limit = typeof quota.limit === 'number' ? quota.limit : 0
  return `今日已用 ${used} 张，每日上限 ${limit} 张`
})

// 切换/删除会话后同步头部模型显示（只更新展示 ref，不修改会话的 model 字段）
watch(
  () => currentChat.value?.id,
  () => {
    if (!currentChat.value) {
      imageRatio.value = '1:1'
      optimizedActive.value = false
      optimizedSource.value = ''
      return
    }
    currentModel.value = availableModels.value.find(m => m.name === currentChat.value.model) || null
    // 生图比例按会话恢复：优先本地记忆，其次最近一张生成图，最后 1:1
    imageRatio.value = currentChat.value.imageRatio || lastGeneratedRatioForChat() || '1:1'
    optimizedActive.value = false
    optimizedSource.value = ''
  }
)

// 比例按会话记忆（游客写入本地存储；登录用户在当前会话生命周期内保留）
watch(imageRatio, (ratio) => {
  if (!currentChat.value) return
  currentChat.value.imageRatio = ratio
  if (!userStore.isLoggedIn) {
    conversationStore.saveToLocalStorage()
  }
})

// 加载模型列表
const loadModels = async () => {
  try {
    loadingModels.value = true
    const response = await defaultApi.apiModelListGet(1, 999, {
      orderBy: 'id',
      order: 'desc'
    })

    if (response.code === 0 && response.data) {
      availableModels.value = response.data.records.map(model => ({
        ...model,
        tag: model.tag ? model.tag.split(',')[0] : 'default',
      }))

      // 找到默认模型并自动选中
      const defaultModel = availableModels.value.find(model => model.default)
      if (defaultModel) {
        selectModel(defaultModel)
      }
    } else {
      ElMessage.error(response.msg || '获取模型列表失败')
    }
  } catch (error) {
    console.error('Load models error:', error)
    ElMessage.error(error.body?.msg || '获取模型列表失败')
  } finally {
    loadingModels.value = false
  }
}

// 背景相关
const bgPatterns = [
  {label: '渐变青绿', value: '1'},
  {label: '渐变橙粉', value: '2'},
  {label: '渐变紫蓝', value: '3'},
  {label: '渐变粉红', value: '4'},
  {label: '渐变紫粉', value: '5'},
  {label: '无背景', value: 'none'}
]
const currentBgPattern = ref('none')
const showBgPatternDialog = ref(false)

// AI 助手市场
const showPresetMarket = ref(false)

// @ 应用提及
const showAppMention = ref(false)
const selectedApp = ref(null)
const appMentionPopup = ref(null)
const appInputSchema = ref([]) // 选中应用的 inputSchema
const appUploadedFiles = ref({}) // 选中应用上传的文件 { fieldName: File }
const textareaWrapperRef = ref(null)
const editorRef = ref(null)
const inputAreaRef = ref(null)
const appFileInputRef = ref(null)

// 多模态文件上传相关
const chatFiles = ref([]) // 当前待上传的文件列表
const isDragging = ref(false) // 拖拽状态
const chatFileInputRef = ref(null) // 文件输入引用

// 移除未使用的变量
// const streamingMessage = ref(null)
const messageThoughtTimes = ref(new Map())
const showThemeDrawer = ref(false)

// 添加计算属性来获取当前会话的流式消息
// const streamingMessage = computed({
//   get: () => {
//     if (!currentChat.value) return null
//     return conversationStore.getStreamingMessage(currentChat.value.id)
//   },
//   set: (value) => {
//     if (!currentChat.value) return
//     conversationStore.setStreamingMessage(currentChat.value.id, value)
//   }
// })

// 添加计算属性来获取当前会话的打字状态
const isTyping = computed(() => {
  if (!currentChat.value) return false
  return conversationStore.getTypingStatus(currentChat.value.id)
})

// 当前模型是否支持多模态
const isMultimodalModel = computed(() => {
  return currentModel.value?.multimodal === true
})

// 支持的文件类型
const supportedImageTypes = ['image/jpeg', 'image/png', 'image/gif', 'image/webp']
const supportedFileTypes = [
  'application/pdf',
  'application/msword',
  'application/vnd.openxmlformats-officedocument.wordprocessingml.document',
  'application/vnd.ms-excel',
  'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
  'text/plain',
  'text/markdown',
  'text/html',
  'text/csv'
]
const maxImageSize = 10 * 1024 * 1024 // 10MB
const maxFileSize = 20 * 1024 * 1024 // 20MB
const maxFiles = 10

// 检查文件类型是否支持
const isSupportedFileType = (file) => {
  return supportedImageTypes.includes(file.type) || supportedFileTypes.includes(file.type)
}

// 检查文件大小是否符合限制
const isValidFileSize = (file) => {
  if (supportedImageTypes.includes(file.type)) {
    return file.size <= maxImageSize
  }
  return file.size <= maxFileSize
}

// 获取文件类型分类
const getFileCategory = (type) => {
  if (supportedImageTypes.includes(type)) return 'image'
  return 'file'
}

// 处理文件选择
const handleFileSelect = (event) => {
  const files = Array.from(event.target.files)
  processFiles(files)
  // 清空 input 以允许重复选择同一文件
  event.target.value = ''
}

// 处理拖拽文件
const handleDrop = (event) => {
  event.preventDefault()
  isDragging.value = false
  if (isImageMode.value) return
  const files = Array.from(event.dataTransfer.files)
  processFiles(files)
}

// 处理拖拽进入
const handleDragEnter = (event) => {
  event.preventDefault()
  if (isImageMode.value) return
  isDragging.value = true
}

// 处理拖拽离开
const handleDragLeave = (event) => {
  event.preventDefault()
  isDragging.value = false
}

// 处理粘贴事件
const handlePaste = (event) => {
  if (isImageMode.value) return
  const items = Array.from(event.clipboardData.items)
  const files = items
    .filter(item => item.kind === 'file')
    .map(item => item.getAsFile())
    .filter(Boolean)

  if (files.length > 0) {
    event.preventDefault()
    processFiles(files)
  }
}

// 处理文件列表
const processFiles = (files) => {
  // 非多模态模型过滤掉图片文件，只保留文档
  if (!isMultimodalModel.value) {
    files = files.filter(file => {
      if (supportedImageTypes.includes(file.type)) {
        return false
      }
      // 通过扩展名判断是否为图片
      const ext = file.name.split('.').pop().toLowerCase()
      const imageExts = ['jpg', 'jpeg', 'png', 'gif', 'webp']
      if (imageExts.includes(ext)) {
        return false
      }
      return true
    })
    if (files.length === 0) {
      ElMessage.warning('当前模型不支持上传图片，请切换到支持多模态的模型')
      return
    }
  }

  if (chatFiles.value.length + files.length > maxFiles) {
    ElMessage.warning(`最多只能上传 ${maxFiles} 个文件`)
    return
  }

  // 用 let：循环体内可能用推断的 MIME 重建 File 并回写 / let: the loop body may rebind `file` after MIME inference
  for (let file of files) {
    console.log('处理文件:', file.name, 'MIME type:', file.type, '扩展名:', file.name.split('.').pop())

    if (!isSupportedFileType(file)) {
      // 尝试通过扩展名判断
      const ext = file.name.split('.').pop().toLowerCase()
      const extToMime = {
        'jpg': 'image/jpeg', 'jpeg': 'image/jpeg', 'png': 'image/png',
        'gif': 'image/gif', 'webp': 'image/webp',
        'pdf': 'application/pdf', 'doc': 'application/msword',
        'docx': 'application/vnd.openxmlformats-officedocument.wordprocessingml.document',
        'xls': 'application/vnd.ms-excel',
        'xlsx': 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
        'txt': 'text/plain', 'md': 'text/markdown', 'html': 'text/html', 'csv': 'text/csv'
      }
      const inferredType = extToMime[ext]
      if (inferredType) {
        console.log('通过扩展名推断类型:', inferredType)
        file = new File([file], file.name, { type: inferredType })
      } else {
        ElMessage.warning(`不支持的文件类型: ${file.name} (${file.type})`)
        continue
      }
    }

    if (!isValidFileSize(file)) {
      const maxSize = supportedImageTypes.includes(file.type) ? '10MB' : '20MB'
      ElMessage.warning(`文件 ${file.name} 大小超过限制 (${maxSize})`)
      continue
    }

    const category = getFileCategory(file.type)
    console.log('文件分类:', file.name, '->', category)

    const fileObj = {
      file,
      name: file.name,
      size: file.size,
      type: file.type,
      category: category,
      preview: null,
      uploading: false,
      progress: 0,
      uploaded: false,
      url: null
    }

    // 为图片生成预览（同步创建 blob URL，确保首帧渲染即回显；
    // 原 FileReader 异步回写普通对象不触发响应式更新，导致破图）
    if (fileObj.category === 'image') {
      fileObj.preview = URL.createObjectURL(file)
    }

    chatFiles.value.push(fileObj)
  }
}

// 移除文件
const removeChatFile = (index) => {
  revokeFilePreview(chatFiles.value[index])
  chatFiles.value.splice(index, 1)
}

// 释放图片预览的 blob URL，避免内存泄漏
const revokeFilePreview = (fileObj) => {
  if (fileObj?.preview?.startsWith('blob:')) {
    URL.revokeObjectURL(fileObj.preview)
  }
}

// 触发文件选择
const triggerFileInput = (type) => {
  const input = document.createElement('input')
  input.type = 'file'
  input.multiple = true

  if (type === 'image') {
    input.accept = supportedImageTypes.join(',')
  } else {
    input.accept = [...supportedImageTypes, ...supportedFileTypes].join(',')
  }

  input.onchange = handleFileSelect
  input.click()
}

// 上传文件到 COS
const uploadFilesToCOS = async () => {
  const uploadedImages = []
  const uploadedAttachments = []

  for (const fileObj of chatFiles.value) {
    if (fileObj.uploaded && fileObj.url) {
      // 已上传的文件直接使用
      if (fileObj.category === 'image') {
        uploadedImages.push(fileObj.url)
      } else {
        uploadedAttachments.push({
          fileName: fileObj.name,
          fileUrl: fileObj.url,
          fileType: fileObj.type,
          fileSize: fileObj.size
        })
      }
      continue
    }

    try {
      fileObj.uploading = true
      fileObj.progress = 0

      // 生成随机文件名
      const ext = fileObj.name.split('.').pop() || 'bin'
      const fileName = `chat/${Date.now()}-${Math.floor(Math.random() * 1000)}.${ext}`

      // 获取预签名 URL
      const res = await defaultApi.apiCosPresignedUrlPost({
        type: 'upload',
        key: fileName
      })

      if (res.code !== 0) {
        throw new Error(res.msg || '获取上传地址失败')
      }

      // 上传文件
      const response = await fetch(res.data.url, {
        method: 'PUT',
        body: fileObj.file,
        headers: {
          'Content-Type': fileObj.type
        }
      })

      if (!response.ok) {
        throw new Error('上传失败')
      }

      // 获取下载 URL
      const downloadRes = await defaultApi.apiCosPresignedUrlPost({
        key: fileName,
        type: 'download'
      })

      if (downloadRes.code !== 0) {
        throw new Error(downloadRes.msg || '获取访问地址失败')
      }

      fileObj.uploaded = true
      fileObj.url = downloadRes.data.url
      fileObj.progress = 100

      if (fileObj.category === 'image') {
        uploadedImages.push(downloadRes.data.url)
      } else {
        uploadedAttachments.push({
          fileName: fileObj.name,
          fileUrl: downloadRes.data.url,
          fileType: fileObj.type,
          fileSize: fileObj.size
        })
      }
    } catch (error) {
      console.error('文件上传失败:', error)
      ElMessage.error(`文件 ${fileObj.name} 上传失败`)
      throw error
    } finally {
      fileObj.uploading = false
    }
  }

  return { images: uploadedImages, attachments: uploadedAttachments }
}

// 发送消息
const sendMessage = async () => {
  // 应用列表弹出中，Enter 用于选中应用而非发送（生图模式不使用 @ 应用）
  if (showAppMention.value && !isImageMode.value) return
  // 同步编辑器内容（processInput 用了 rAF 节流，快速输入时可能还没同步）
  const el = editorRef.value
  if (el) {
    messageInput.value = el.innerText || ''
  }
  // 生图模式走独立链路：不处理 @ 应用、附件与文本参数
  if (isImageMode.value) {
    await sendImageMessage()
    return
  }
  if ((!messageInput.value.trim() && chatFiles.value.length === 0) || !currentChat.value) return

  // 校验 @ 应用的必填输入项
  if (selectedApp.value && appInputSchema.value.length > 0) {
    // 检查必填的文件字段
    const requiredFileFields = appInputSchema.value.filter(f => f.type === 'file' && f.required)
    for (const field of requiredFileFields) {
      if (!appUploadedFiles.value[field.name]) {
        ElMessage.warning(`请上传 ${field.label || field.name}`)
        return
      }
    }

    // 检查必填的文本字段（排除 @应用名 前缀后的内容）
    const requiredTextFields = appInputSchema.value.filter(f => f.type === 'text' && f.required)
    if (requiredTextFields.length > 0) {
      // 获取实际输入内容（去掉 @应用名 前缀）
      let actualContent = messageInput.value
      if (selectedApp.value) {
        const mentionPrefix = '@' + selectedApp.value.name + ' '
        actualContent = actualContent.replace(mentionPrefix, '').trim()
      }
      if (!actualContent) {
        ElMessage.warning('请输入内容')
        return
      }
    }
  }

  // 获取用户ID (如果登录的话)
  const userId = userStore.userId || '0'
  await NewChatConnectionIfNeed(currentChat.value, userId, currentChat.value.presetId);

  // 如果是会话的第一条消息，就把该消息设置为会话的名称（剥离 @应用名 前缀）
  let displayMessage = messageInput.value
  if (selectedApp.value) {
    const mentionPrefix = '@' + selectedApp.value.name + ' '
    displayMessage = displayMessage.replace(mentionPrefix, '')
  }
  if (displayMessage.trim()) {
    conversationStore.updateCurrentChatName(displayMessage)
  } else if (selectedApp.value) {
    // 首条消息只有 @应用名（如仅上传文件的应用）：用应用名作为会话名称
    conversationStore.updateCurrentChatName(`与 ${selectedApp.value.name} 对话`)
  }

  // 上传多模态文件（如果有）
  let uploadedImages = []
  let uploadedAttachments = []
  if (chatFiles.value.length > 0) {
    try {
      const result = await uploadFilesToCOS()
      uploadedImages = result.images
      uploadedAttachments = result.attachments
    } catch (e) {
      console.error('多模态文件上传失败:', e)
      ElMessage.warning('文件上传失败，请重试')
      return
    }
  }

  // 上传应用文件（如果有）
  let uploadedFileRefs = []
  if (selectedApp.value && Object.keys(appUploadedFiles.value).length > 0) {
    try {
      const authHeaders = getAuthHeaders()
      for (const [fieldName, file] of Object.entries(appUploadedFiles.value)) {
        const formData = new FormData()
        formData.append('file', file)
        const response = await fetch('/api/file/upload', {
          method: 'POST',
          headers: { 'Authorization': authHeaders.Authorization || '' },
          body: formData
        })
        const result = await response.json()
        if (result.code === 0 && result.data) {
          uploadedFileRefs.push({
            fieldName,
            fileUrl: result.data.fileUrl,
            fileName: result.data.fileName || file.name
          })
        } else {
          ElMessage.error(result.msg || '文件上传失败')
          return
        }
      }
    } catch (e) {
      console.error('文件上传失败:', e)
      ElMessage.warning('文件上传失败，请重试')
      return
    }
  }

  // 添加用户消息
  const userMsg = {
    id: Date.now(),
    role: 'user',
    content: messageInput.value
  }
  // 如果有上传的多模态文件，在消息中记录
  if (uploadedImages.length > 0) {
    userMsg.images = uploadedImages
  }
  if (uploadedAttachments.length > 0) {
    userMsg.attachments = uploadedAttachments
  }
  // 如果 @ 了应用，在消息中记录
  if (selectedApp.value) {
    userMsg.appName = selectedApp.value.name
    userMsg.workflowId = selectedApp.value.id
    if (uploadedFileRefs.length > 0) {
      userMsg.files = uploadedFileRefs.map(f => f.fileName)
    }
  }
  currentChat.value.messages.push(userMsg)

  // 发送到后端的消息剥离 @应用名 前缀（后端通过 workflowId 路由）
  let message = messageInput.value
  if (selectedApp.value) {
    const mentionPrefix = '@' + selectedApp.value.name + ' '
    message = message.replace(mentionPrefix, '')
  }
  messageInput.value = ''
  // 同步清空 contenteditable DOM
  const editorEl = editorRef.value
  if (editorEl) {
    editorEl.innerText = ''
    editorEl.style.height = 'auto'
  }
  chatFiles.value.forEach(revokeFilePreview)
  chatFiles.value = [] // 清空文件列表
  showAppMention.value = false
  await scrollToBottom()

  // 设置正在输入状态
  conversationStore.setTypingStatus(currentChat.value.id, true)

  // 新增：设置当前会话的 loading 状态为 true
  messageLoadingMap.value.set(currentChat.value.id, true)

  try {
    // 准备消息选项
    const options = {
      model: availableModels.value.find(m => m.value === currentChat.value.model)?.label || currentChat.value.model.toString(),
      enableWeb: currentChat.value.webSearch,
      maxTokens: currentChat.value.maxTokens,
      temperature: currentChat.value.temperature,
      topP: currentChat.value.topP,
      topK: currentChat.value.topK,
      presencePenalty: currentChat.value.presencePenalty,
      frequencyPenalty: currentChat.value.frequencyPenalty,
      repetitionPenalty: currentChat.value.repetitionPenalty
    }

    // 如果有上传的多模态文件，添加到选项中
    if (uploadedImages.length > 0) {
      options.images = uploadedImages
    }
    if (uploadedAttachments.length > 0) {
      options.attachments = uploadedAttachments
    }

    // 如果 @ 了应用，添加 workflowId 和 files
    if (selectedApp.value) {
      options.workflowId = selectedApp.value.id
      if (uploadedFileRefs.length > 0) {
        options.files = uploadedFileRefs
      }
    }

    // 确定使用哪个连接ID发送消息
    // 如果是新会话(没有真实ID)，则使用"-1"
    const connectionId = currentChat.value.id.toString()

    // 通过 WebSocket 发送消息
    wsManager.sendMessage(
      connectionId,
      createChatMessage(message, options)
    )

    // 发送后清除应用状态
    removeSelectedApp()

    // 第一次发送后标记已经不是新会话
    // if (!currentChat.value.realId) {
    //   currentChat.value.realId = false
    // }
  } catch (error) {
    console.error('Failed to send message:', error)
    ElMessage.error('发送消息失败')
    conversationStore.setTypingStatus(currentChat.value.id, false)
  }
}

// ---- 流式更新节流 ----
// LLM 分块到达极快（每秒数十个），若每个 chunk 都直接更新 message.content，
// 会触发整条消息 markdown 全量重渲染并强制滚动，导致严重抖动、内容看不清。
// 这里合并高频更新，按固定间隔刷新（约 15fps），兼顾流畅与可读
const STREAM_FLUSH_INTERVAL = 66 // ms
let streamFlushTimer = null
let pendingStreamState = null

// 清空待刷新的流式更新（流结束/出错时调用，避免迟到刷新覆盖最终内容）
const clearPendingStreamUpdate = () => {
  if (streamFlushTimer != null) {
    clearTimeout(streamFlushTimer)
    streamFlushTimer = null
  }
  pendingStreamState = null
}

// 应用合并后的最新流式状态
const applyStreamState = () => {
  streamFlushTimer = null
  if (!pendingStreamState) return
  const { msg, content, reasoning, artifacts, chatId } = pendingStreamState
  pendingStreamState = null

  msg.content = content
  msg.reasoningContent = reasoning
  if (artifacts) msg.artifacts = artifacts

  // 同步更新 lastMessageMap 中的消息（仅限登录用户）
  const userStore = useUserStore()
  if (userStore.isLoggedIn) {
    const lastMessage = conversationStore.lastMessageMap[chatId]
    if (lastMessage) {
      lastMessage.content = content
      lastMessage.reasoningContent = reasoning
      if (artifacts) lastMessage.artifacts = artifacts
    }
  }

  // 更新思考时间
  if (reasoning) {
    const currentTime = Date.now()
    const startTime = messageThoughtTimes.value.get(msg.id)?.startTime || currentTime
    messageThoughtTimes.value.set(msg.id, {
      startTime,
      endTime: currentTime,
      duration: Math.floor((currentTime - startTime) / 1000)
    })
  }

  // 仅当用户接近底部时才自动滚动，避免打断阅读
  if (currentChat.value && currentChat.value.id === chatId) {
    scrollToBottom(false)
  }
}

// 调度一次流式内容刷新（合并高频 chunk，只保留最新状态）。
// 注意：工作流进度（节点/工具状态）不走此节流，在 handleWebSocketMessage 中立即落地，
// 否则工具完成/失败状态在窗口内会被紧随其后的 chunk（如"继续思考"标记）覆盖丢失
const scheduleStreamUpdate = (chatId, msg, data) => {
  pendingStreamState = {
    msg,
    content: data.partialContent,
    reasoning: data.partialReasoning,
    artifacts: data.artifacts,
    chatId
  }
  if (streamFlushTimer == null) {
    streamFlushTimer = setTimeout(applyStreamState, STREAM_FLUSH_INTERVAL)
  }
}

// 处理 WebSocket 消息
const handleWebSocketMessage = (chatId, data) => {
  // 关闭 loading 动画
  messageLoadingMap.value.set(chatId, false)

  if (data.type === 'chat') {
    // 完整的消息响应
    conversationStore.setTypingStatus(chatId, false)

    // 生图终态：images/imageStatus 仅在生图链路出现
    const incomingImages = Array.isArray(data.data.images) ? data.data.images : null
    const incomingImageStatus = data.data.imageStatus || ''
    const isImagePayload = !!incomingImageStatus || !!(incomingImages && incomingImages.length > 0)

    // 流已结束：先冲刷待刷新的流式状态，再清空。
    // 节点/工具的最终状态 chunk 与结束消息几乎同时到达，若仍停留在节流窗口内
    // 会被清空丢弃，导致工具调用一直显示转圈；先 applyStreamState 让其落地
    applyStreamState()
    clearPendingStreamUpdate()

    // 如果存在流式消息，则更新它而不是创建新消息
    let currentStreamingMessage = conversationStore.getStreamingMessage(chatId)
    if (!currentStreamingMessage && isImagePayload) {
      // 兜底：流式映射丢失但末尾仍是生图占位卡时复用它，避免追加重复气泡
      const targetChat = currentChat.value && currentChat.value.id === chatId
        ? currentChat.value
        : chatList.value.find(c => c.id === chatId)
      const trailing = targetChat?.messages?.[targetChat.messages.length - 1]
      if (isReusableImagePlaceholder(trailing)) {
        currentStreamingMessage = trailing
        conversationStore.setStreamingMessage(chatId, trailing)
      }
    }
    if (currentStreamingMessage) {
      // 工作流消息的最终正文以终态消息的 content 为准（正文可能经 resume
      // 快照/实时增量分片到达，累积拼接会重复）；普通消息用累积内容
      if (isImagePayload) {
        // 成功时 content 为空，失败时 content 是错误文案
        currentStreamingMessage.content = data.data.content || ''
        currentStreamingMessage.imageStatus = incomingImageStatus ||
          (incomingImages && incomingImages.length > 0 ? 'completed' : currentStreamingMessage.imageStatus)
        if (incomingImages) currentStreamingMessage.generatedImages = incomingImages
        if (!currentStreamingMessage.imagePrompt) {
          currentStreamingMessage.imagePrompt = incomingImages?.[0]?.prompt || lastUserPromptForChat()
        }
        if (incomingImages?.[0]?.ratio) currentStreamingMessage.imageRatio = incomingImages[0].ratio
        if (incomingImages?.[0]?.model) currentStreamingMessage.imageModel = incomingImages[0].model
      } else {
        currentStreamingMessage.content = data.data.workflow ? data.data.content : data.data.partialContent
      }
      currentStreamingMessage.reasoningContent = data.data.partialReasoning
      // 更新工作流最终状态和产物
      if (data.data.workflow) {
        currentStreamingMessage.workflow = data.data.workflow
      }
      if (data.data.artifacts) {
        currentStreamingMessage.artifacts = data.data.artifacts
      }
      // 记录最终的思考时间
      if (data.data.reasoningContent) {
        const endTime = Date.now()
        const startTime = messageThoughtTimes.value.get(currentStreamingMessage.id)?.startTime || endTime
        messageThoughtTimes.value.set(currentStreamingMessage.id, {
          startTime,
          endTime,
          duration: Math.floor((endTime - startTime) / 1000)
        })
      }
      // 消息完成时重置流式消息
      conversationStore.setStreamingMessage(chatId, null)
      // 消息完成时从 lastMessageMap 中删除
      conversationStore.removeLastMessage(chatId)
    } else {
      const message = {
        id: Date.now(),
        role: 'assistant',
        content: data.data.content,
        reasoningContent: data.data.reasoningContent,
        showThought: true,
        workflow: data.data.workflow || null,
        artifacts: data.data.artifacts || null
      }
      if (isImagePayload) {
        message.imageStatus = incomingImageStatus ||
          (incomingImages && incomingImages.length > 0 ? 'completed' : 'failed')
        message.generatedImages = incomingImages || []
        message.imagePrompt = incomingImages?.[0]?.prompt || lastUserPromptForChat()
        message.imageRatio = incomingImages?.[0]?.ratio || lastUserImageRatioForChat() || '1:1'
        message.imageModel = incomingImages?.[0]?.model || ''
      }
      conversationStore.addMessage(message)
    }

    // 更新最后一条消息预览（生图消息不改会话列表预览，避免被空 content 清空）
    if (!isImagePayload) {
      conversationStore.updateLastMessage(chatId, data.data.content)
    } else {
      // 生图结束后刷新今日剩余额度（失败时后端会回补）
      loadImageQuota()
    }
    scrollToBottom()
  } else if (data.type === 'stream') {
    // 流式响应更新
    const streamImages = Array.isArray(data.data.images) ? data.data.images : null
    const streamImageStatus = data.data.imageStatus || ''
    const isImageStream = !!streamImageStatus || !!(streamImages && streamImages.length > 0)

    let currentStreamingMessage = conversationStore.getStreamingMessage(chatId)
    if (!currentStreamingMessage && isImageStream) {
      // 兜底：流式映射丢失时复用末尾仍为生成中的生图气泡
      const targetChat = currentChat.value && currentChat.value.id === chatId
        ? currentChat.value
        : chatList.value.find(c => c.id === chatId)
      const trailing = targetChat?.messages?.[targetChat.messages.length - 1]
      if (isReusableImagePlaceholder(trailing)) {
        currentStreamingMessage = trailing
        conversationStore.setStreamingMessage(chatId, trailing)
      }
    }
    if (!currentStreamingMessage) {
      // 创建新的流式消息
      currentStreamingMessage = {
        id: Date.now(),
        role: 'assistant',
        content: '',
        reasoningContent: '',
        showThought: true,
        workflow: null,
        artifacts: null
      }
      if (isImageStream) {
        currentStreamingMessage.imageStatus = streamImageStatus || 'generating'
        currentStreamingMessage.generatedImages = streamImages || []
        currentStreamingMessage.imagePrompt = streamImages?.[0]?.prompt || lastUserPromptForChat()
        currentStreamingMessage.imageRatio = streamImages?.[0]?.ratio || lastUserImageRatioForChat() || '1:1'
        currentStreamingMessage.imageModel = streamImages?.[0]?.model || ''
        currentStreamingMessage.imageStartedAt = Date.now()
      }
      // 记录思考开始时间
      if (!messageThoughtTimes.value.has(currentStreamingMessage.id)) {
        messageThoughtTimes.value.set(currentStreamingMessage.id, {
          startTime: Date.now(),
          endTime: null,
          duration: 0
        })
      }

      // 保存到当前会话
      if (currentChat.value && currentChat.value.id === chatId) {
        currentChat.value.messages.push(currentStreamingMessage)
      } else {
        // 如果不是当前会话，则直接添加到对应会话的消息列表中
        const chat = chatList.value.find(c => c.id === chatId)
        if (chat && chat.messages) {
          chat.messages.push(currentStreamingMessage)
        }
      }

      // 设置会话的流式消息
      conversationStore.setStreamingMessage(chatId, currentStreamingMessage)

      // 将正在进行中的消息保存到 lastMessageMap 中（仅限登录用户，生图消息不进预览）
      const userStore = useUserStore()
      if (userStore.isLoggedIn && !isImageStream) {
        conversationStore.setLastMessage(chatId, currentStreamingMessage)
      }
    }

    if (isImageStream) {
      // 生图字段立即落地（低频），正文保持为空以避免占位卡被节流内容覆盖
      if (streamImageStatus) {
        currentStreamingMessage.imageStatus = streamImageStatus
      } else if (!currentStreamingMessage.imageStatus) {
        currentStreamingMessage.imageStatus = 'generating'
      }
      if (streamImages) currentStreamingMessage.generatedImages = streamImages
      if (!currentStreamingMessage.imagePrompt) {
        currentStreamingMessage.imagePrompt = streamImages?.[0]?.prompt || lastUserPromptForChat()
      }
      if (!currentStreamingMessage.imageStartedAt) {
        currentStreamingMessage.imageStartedAt = Date.now()
      }
      if (streamImages?.[0]?.ratio) currentStreamingMessage.imageRatio = streamImages[0].ratio
      if (streamImages?.[0]?.model) currentStreamingMessage.imageModel = streamImages[0].model
    } else {
      // 工作流进度（节点/工具状态）立即落地，不参与内容节流：
      // 工具完成/失败状态若延迟合并，会被紧随其后的"继续思考"等标记 chunk 覆盖，
      // 导致工具行一直显示执行中；状态更新本身很小且低频，直接替换对象即可
      if (data.data.workflow) {
        currentStreamingMessage.workflow = data.data.workflow
      }

      // 节流更新流式消息内容：合并高频 chunk，避免整条消息 markdown 全量重渲染导致抖动
      scheduleStreamUpdate(chatId, currentStreamingMessage, data.data)
    }
  } else if (data.type === 'resume') {
    // 续流应答：复用历史最后一条助手消息作为续流消息
    const rd = data.data
    let chat = currentChat.value && currentChat.value.id === chatId ? currentChat.value : null
    if (!chat) chat = chatList.value.find(c => c.id === chatId)
    if (!chat || !chat.messages) return

    const rdImages = Array.isArray(rd.images) ? rd.images : []
    const rdImageStatus = rd.imageStatus || ''
    const isImageSnapshot = !!rdImageStatus || rdImages.length > 0
    const applySnapshotImages = (target) => {
      if (!target) return
      if (rdImageStatus) {
        target.imageStatus = rdImageStatus
      } else if (rdImages.length > 0) {
        target.imageStatus = 'completed'
      }
      if (rdImages.length > 0) target.generatedImages = rdImages
      if (target.imageStatus === 'completed') {
        target.content = ''
      } else if (rd.content) {
        target.content = rd.content
      }
      if (!target.imagePrompt) {
        target.imagePrompt = rdImages[0]?.prompt || lastUserPromptForChat()
      }
      if (rdImages[0]?.ratio) {
        target.imageRatio = rdImages[0].ratio
      } else if (!target.imageRatio) {
        target.imageRatio = lastUserImageRatioForChat() || '1:1'
      }
      if (rdImages[0]?.model) target.imageModel = rdImages[0].model
    }

    // 流已结束：用最终内容更新最后一条助手消息（内容可能比数据库更新）
    if (!rd.active) {
      // 若仍残留流式消息（如终态消息因网络等原因未送达），用服务端快照收尾，
      // 避免界面停留在"生成中"；同时清空打字状态
      const streamingMsg = conversationStore.getStreamingMessage(chatId)
      if (streamingMsg) {
        if (isImageSnapshot) {
          applySnapshotImages(streamingMsg)
        } else if (rd.content && (rd.content.length > (streamingMsg.content || '').length)) {
          streamingMsg.content = rd.content
          streamingMsg.reasoningContent = rd.reasoningContent || streamingMsg.reasoningContent
        }
        conversationStore.setStreamingMessage(chatId, null)
        conversationStore.removeLastMessage(chatId)
      }
      conversationStore.setTypingStatus(chatId, false)

      if (isImageSnapshot) {
        // 快照里没有对应气泡时补一条，避免刷新后完成态图片丢失
        let target = streamingMsg || null
        if (!target) {
          const last = chat.messages[chat.messages.length - 1]
          if (last && last.role === 'assistant' &&
              (last.imageStatus || generatedImagesOf(last).length > 0 || isReusableImagePlaceholder(last))) {
            target = last
          }
        }
        if (!target && rdImageStatus === 'completed' && rdImages.length > 0) {
          target = {
            id: Date.now(),
            role: 'assistant',
            content: '',
            showThought: true,
            imageStatus: 'completed',
            generatedImages: rdImages,
            imagePrompt: rdImages[0]?.prompt || lastUserPromptForChat(),
            imageRatio: rdImages[0]?.ratio || lastUserImageRatioForChat() || '1:1',
            imageModel: rdImages[0]?.model || ''
          }
          chat.messages.push(target)
        } else if (!target && rdImageStatus === 'failed' && rd.content) {
          target = {
            id: Date.now() + 1,
            role: 'assistant',
            content: rd.content,
            showThought: true,
            imageStatus: 'failed',
            generatedImages: [],
            imagePrompt: lastUserPromptForChat(),
            imageRatio: lastUserImageRatioForChat() || '1:1',
            imageModel: ''
          }
          chat.messages.push(target)
        }
        applySnapshotImages(target)
        if (rdImageStatus === 'completed' || rdImageStatus === 'failed') {
          loadImageQuota()
        }
        return
      }

      if (rd.content || rd.reasoningContent) {
        const last = chat.messages[chat.messages.length - 1]
        if (last && last.role === 'assistant' && (rd.content || '').startsWith(last.content || '')) {
          last.content = rd.content
          last.reasoningContent = rd.reasoningContent
        }
      }
      return
    }

    // 流仍在进行：复用或创建流式消息
    const msgs = chat.messages
    const last = msgs[msgs.length - 1]
    const currentStreaming = conversationStore.getStreamingMessage(chatId)
    let msg = null

    if (isImageSnapshot) {
      // 只复用真正的生图占位/进行中气泡；上一轮的已完成图片不能复用
      const canReuseLast = last && last.role === 'assistant' &&
        ((currentStreaming && currentStreaming.id === last.id) ||
          (!currentStreaming && isReusableImagePlaceholder(last)))
      if (canReuseLast) {
        msg = last
      } else {
        msg = {
          id: Date.now(),
          role: 'assistant',
          content: '',
          showThought: true,
          imageStatus: rdImageStatus || 'generating',
          generatedImages: rdImages,
          imagePrompt: rdImages[0]?.prompt || lastUserPromptForChat(),
          imageRatio: rdImages[0]?.ratio || lastUserImageRatioForChat() || '1:1',
          imageModel: rdImages[0]?.model || '',
          imageStartedAt: Date.now()
        }
        msgs.push(msg)
      }
      applySnapshotImages(msg)
      if (!msg.imageStartedAt) msg.imageStartedAt = Date.now()
      if (!msg.imageRatio) msg.imageRatio = rdImages[0]?.ratio || lastUserImageRatioForChat() || '1:1'

      if (msg.imageStatus === 'generating') {
        conversationStore.setStreamingMessage(chatId, msg)
        conversationStore.setTypingStatus(chatId, true)
      } else {
        conversationStore.setStreamingMessage(chatId, null)
        conversationStore.setTypingStatus(chatId, false)
        conversationStore.removeLastMessage(chatId)
        loadImageQuota()
      }

      if (currentChat.value && currentChat.value.id === chatId) {
        scrollToBottom()
      }
      return
    }

    if (last && last.role === 'assistant' &&
        ((currentStreaming && currentStreaming.id === last.id) || (rd.content || '').startsWith(last.content || ''))) {
      // 最后一条正是进行中的流式消息（切换会话切回后恢复的那条），直接复用
      msg = last
    } else {
      msg = {
        id: Date.now(),
        role: 'assistant',
        content: '',
        reasoningContent: '',
        showThought: true,
        workflow: null,
        artifacts: null
      }
      msgs.push(msg)
    }
    msg.content = rd.content
    msg.reasoningContent = rd.reasoningContent
    conversationStore.setStreamingMessage(chatId, msg)
    conversationStore.setTypingStatus(chatId, true)

    if (currentChat.value && currentChat.value.id === chatId) {
      scrollToBottom()
    }
  } else if (data.type === 'error') {
    // 错误消息
    ElMessage.error(data.data?.message || '接收消息出错')
    conversationStore.setTypingStatus(chatId, false)
    conversationStore.setStreamingMessage(chatId, null)

    // 出错时清空待刷新的流式状态
    clearPendingStreamUpdate()

    // 出错时也需要从 lastMessageMap 中删除
    conversationStore.removeLastMessage(chatId)
  }
}

// 停止生成
const stopGeneration = () => {
  if (!currentChat.value) return
  const chatId = currentChat.value.id
  wsManager.sendMessage(
    chatId.toString(),
    createStopMessage()
  )
  conversationStore.setTypingStatus(chatId, false)
  messageLoadingMap.value.set(chatId, false)

  // 立即把应用执行的流式消息标记为"已中断"（节点/工具停止转圈），
  // 不等后端终态消息，界面即时反馈；后端随后下发的终态消息会同步权威内容。
  // 普通聊天消息无 workflow，保持原行为（由终态消息用已生成内容收尾）
  const streamingMsg = conversationStore.getStreamingMessage(chatId)
  if (streamingMsg && streamingMsg.workflow) {
    streamingMsg.workflow = { status: 'interrupted' }
  }
  // 生图占位卡：立即切换为失败态（可重试），后端终态消息到达后会覆盖为权威文案
  if (streamingMsg && streamingMsg.imageStatus === 'generating') {
    streamingMsg.imageStatus = 'failed'
    streamingMsg.content = '已停止生成'
  }
}

// 主题切换
const toggleTheme = () => {
  showThemeDrawer.value = true
}

// 方法
const toggleSidebar = () => {
  isSidebarCollapsed.value = !isSidebarCollapsed.value
}

const router = useRouter()
const route = useRoute()

const goToHome = () => {
  router.push('/')
}

// 尝试恢复进行中的流式输出（客户端刷新页面重连后调用）。
// 服务端无进行中的流时返回 active=false，前端无需处理
async function tryResumeChat(chat) {
  if (!chat) return
  if (chat.id && chat.id.toString().startsWith('tmp-')) return
  try {
    await NewChatConnectionIfNeed(chat, userStore.userId, chat.presetId || '')
    wsManager.sendMessage(chat.id.toString(), { type: 'resume' })
  } catch (error) {
    console.error('Failed to resume chat stream:', error)
  }
}

// 已注册 WS 消息处理器的会话 id 集合：
// 连接可能因数量上限被淘汰后重建，避免重复注册处理器导致消息被处理两次
const registeredWsHandlerChats = new Set()

// 若没有连接，则创建连接
async function NewChatConnectionIfNeed(newChat, userId, presetId) {

  let connCreated = await wsManager.hasConnection(newChat.id);

  if (connCreated) {
    console.log("Connection already created", newChat.id);
    return;
  }

  // 创建 WebSocket 连接
  try {
    const connected = await wsManager.createConnection(newChat.id, userId, presetId);
    if (connected) {
      console.log('WebSocket connection established successfully');
    } else {
      console.error('Failed to establish WebSocket connection');
      ElMessage.error('与服务器建立连接失败')
      return;
    }
  } catch (error) {
    console.error('Failed to establish WebSocket connection:', error);
    ElMessage.error('与服务器建立连接失败')
    return;
  }

  // 连接可能被淘汰后重建：处理器已注册过则跳过，避免重复注册
  if (registeredWsHandlerChats.has(newChat.id)) {
    return;
  }
  registeredWsHandlerChats.add(newChat.id)

  // 添加消息处理器
  wsManager.on(newChat.id, 'message', (data) => {

    // 如果收到的消息包含会话ID，更新当前会话ID
    if (data.conversationId) {
      const actualChatId = data.conversationId.toString()

      // 如果这是第一条消息，且ID与当前不同，需要更新会话ID
      if (newChat.realId === false && newChat.id.toString() !== actualChatId) {
        // 更新会话对象的ID
        let oldId = newChat.id
        newChat.id = parseInt(actualChatId)
        newChat.realId = true

        // 同步处理器注册记录（旧 id 已不存在）
        registeredWsHandlerChats.delete(oldId)
        registeredWsHandlerChats.add(newChat.id)

        // 更新会话ID
        conversationStore.updateConversationId(oldId, newChat.id)

        // 迁移以临时 id 登记的进行中状态，否则首条生图占位卡会与真实会话脱钩
        const pendingStreaming = conversationStore.getStreamingMessage(oldId)
        if (pendingStreaming) {
          conversationStore.setStreamingMessage(newChat.id, pendingStreaming)
          conversationStore.setStreamingMessage(oldId, null)
        }
        if (conversationStore.getTypingStatus(oldId)) {
          conversationStore.setTypingStatus(newChat.id, true)
          conversationStore.setTypingStatus(oldId, false)
        }
        if (conversationStore.lastMessageMap[oldId]) {
          conversationStore.setLastMessage(newChat.id, conversationStore.lastMessageMap[oldId])
          conversationStore.removeLastMessage(oldId)
        }
        if (messageLoadingMap.value.has(oldId)) {
          messageLoadingMap.value.set(newChat.id, true)
          messageLoadingMap.value.delete(oldId)
        }

        // 更新连接映射
        wsManager.updateConnectionId(oldId, actualChatId)

        // 保存到本地存储
        conversationStore.saveToLocalStorage()
      }
    }

    handleWebSocketMessage(newChat.id, data)
  })

  wsManager.on(newChat.id, 'error', (error) => {
    console.error('WebSocket error:', error)
    ElMessage.error('连接发生错误')
  })

  wsManager.on(newChat.id, 'close', () => {
    console.log('WebSocket connection closed')
  })
}

const createNewChat = async (assistantId) => {
  let preset = {};
  if (assistantId) {
    // 获取助手详情
    const res = await defaultApi.apiPresetIdGet(Number(assistantId));
    if (res.code === 0) {
      preset = res.data;
    } else {
      ElMessage.error('获取助手详情失败')
    }
  }

  // 找到默认模型并自动选中
  const defaultModel = availableModels.value.find(model => model.default)

  const newChat = {
    id: "tmp-" + Date.now(),
    // 标记这是一个还没有真实ID的新会话
    realId: false,
    name: preset.name ? `与 ${preset.name} 对话` : '新对话',
    model: defaultModel?.name || 'gpt-3.5-turbo',
    presetId: preset.id,
    webSearch: false,
    maxTokens: 8192,
    temperature: 1,
    topP: 0.7,
    topK: 50,
    presencePenalty: 0,
    frequencyPenalty: 0,
    repetitionPenalty: 1,
    lastMessage: preset.description || '你好！我是 AI 助手，有什么我可以帮你的吗？',
    avatar: preset.avatar || defaultModel?.avatar || aiAvatar,
    messages: [
      {
        id: 1,
        role: 'assistant',
        content: preset.description
          ? `你好！我是 ${preset.name}，${preset.description}`
          : '你好！我是 AI 助手，有什么我可以帮你的吗？'
      }
    ],
    preset: preset,
  }

  try {

    await conversationStore.addConversation(newChat)

    if (defaultModel) {
      // 选中默认模型
      selectModel(defaultModel)
    }
  } catch (error) {
    console.error('Failed to create chat:', error)
    ElMessage.error('创建会话失败')
  }
}

// 通用 JSON 字段解析（兼容字符串和已解析的数组格式）
const parseJsonField = (value) => {
  if (!value) return []
  if (Array.isArray(value)) return value
  try { return JSON.parse(value) } catch { return [] }
}

// 获取输入框占位文本
const getInputPlaceholder = () => {
  if (isImageMode.value) {
    return '描述你想生成的画面，越具体越好…'
  }
  if (selectedApp.value) {
    return `向 ${selectedApp.value.name} 提问...`
  }
  return '输入消息，支持拖拽/粘贴文件，Enter 发送，Shift + Enter 换行  输入 @ 可引用应用'
}

// 获取消息的工作流状态对象（兼容原始 API 格式和已持久化格式）
const getMessageWorkflow = (message) => {
  if (message.workflow) return message.workflow
  if (message.workflowStatus) return { status: message.workflowStatus, error: message.workflowError || '' }
  return null
}

// 预览消息中的图片（页内查看器，支持左右切换，不打开新标签页）
const imagePreviewVisible = ref(false)
const imagePreviewList = ref([])
const imagePreviewIndex = ref(0)
const previewMessageImage = (images, index) => {
  imagePreviewList.value = images
  imagePreviewIndex.value = index
  imagePreviewVisible.value = true
}

// ---- 生图结果展示与操作 ----
const IMAGE_RATIO_CSS = {
  '1:1': '1 / 1',
  '4:3': '4 / 3',
  '3:4': '3 / 4',
  '16:9': '16 / 9',
  '9:16': '9 / 16'
}
// 占位卡与图片卡共用同一比例盒，生成完成时不产生布局跳动
const IMAGE_CARD_WIDTH = {
  '1:1': 440,
  '4:3': 586,
  '3:4': 330,
  '16:9': 782,
  '9:16': 247
}

const generatedImagesOf = (message) => {
  const list = message?.generatedImages || message?.generated_images
  return Array.isArray(list) ? list : []
}

// 最近一张已生成图片的比例（登录用户会话不落库比例，刷新后据此恢复）
const lastGeneratedRatioForChat = () => {
  const msgs = currentChat.value?.messages || []
  for (let i = msgs.length - 1; i >= 0; i--) {
    const images = generatedImagesOf(msgs[i])
    if (images.length > 0 && images[0]?.ratio) return images[0].ratio
  }
  return ''
}

const imageStatusOf = (message) => {
  if (!message) return ''
  if (message.imageStatus) return message.imageStatus
  return generatedImagesOf(message).length > 0 ? 'completed' : ''
}

const isImageResultMessage = (message) => {
  return message?.role === 'assistant' &&
    (!!message.imageStatus || generatedImagesOf(message).length > 0)
}

// 末尾的可复用生图气泡：生成中，或无正文/图片的空 assistant（后端历史占位）
const isReusableImagePlaceholder = (message) => {
  if (!message || message.role !== 'assistant') return false
  if (message.imageStatus === 'generating') return true
  return !String(message.content || '').trim() && generatedImagesOf(message).length === 0
}

const shouldRenderMessageText = (message) => {
  if (!message?.content || !String(message.content).trim()) return false
  // 生图消息的正文要么为空（成功），要么是错误文案（失败卡内展示）
  return !isImageResultMessage(message)
}

// 隐藏没有任何可展示内容的 assistant 空气泡（后端历史/占位消息可能出现 content 为空）
const shouldRenderMessageItem = (message) => {
  if (!message) return false
  if (message.role !== 'assistant') return true
  if (message.content && String(message.content).trim()) return true
  return !!(
    (message.images && message.images.length) ||
    (message.attachments && message.attachments.length) ||
    (message.files && message.files.length) ||
    message.appName ||
    message.reasoningContent ||
    getMessageWorkflow(message) ||
    generatedImagesOf(message).length > 0 ||
    message.imageStatus
  )
}

// 生图空状态：只在生图模式、尚未提问、且没有生成任务时显示
const hasUserPrompt = computed(() => {
  return (currentChat.value?.messages || []).some(message => message.role === 'user')
})
const showImageHero = computed(() => {
  return isImageMode.value && !hasUserPrompt.value && !isTyping.value
})

const hideWelcomeForImageHero = (message) => {
  if (!showImageHero.value) return false
  if (message?.role !== 'assistant') return false
  if (generatedImagesOf(message).length > 0 || message.imageStatus || getMessageWorkflow(message)) return false
  return /^你好！我是/.test(String(message.content || ''))
}

const visibleMessages = computed(() => {
  const messages = currentChat.value?.messages || []
  return messages.filter(message => {
    if (hideWelcomeForImageHero(message)) return false
    return shouldRenderMessageItem(message)
  })
})

// 点击灵感卡片：填入提示词并聚焦，不自动发送
const applyImageIdea = (idea) => {
  if (!idea?.prompt) return
  messageInput.value = idea.prompt
  syncEditorText(idea.prompt)
  optimizedActive.value = false
  optimizedSource.value = ''
  nextTick(() => editorRef.value?.focus())
}

const imageCardStyle = (ratio) => {
  const key = IMAGE_RATIO_CSS[ratio] ? ratio : '1:1'
  return {
    width: `min(100%, ${IMAGE_CARD_WIDTH[key]}px)`,
    aspectRatio: IMAGE_RATIO_CSS[key]
  }
}

const imageElapsedSeconds = (message) => {
  const start = Number(message?.imageStartedAt || 0)
  if (!start) return 0
  return Math.max(0, Math.floor((nowTick.value - start) / 1000))
}

const generatedImageDownloadKey = (img) => img?.key || img?.url || ''
const isDownloadingImage = (img) => downloadingImageKeys.value.has(generatedImageDownloadKey(img))

const lastUserPromptForChat = () => {
  const msgs = currentChat.value?.messages || []
  for (let i = msgs.length - 1; i >= 0; i--) {
    const item = msgs[i]
    if (item.role === 'user' && item.content && String(item.content).trim()) {
      return String(item.content).trim()
    }
  }
  return ''
}

// 服务端 resume 快照不保证带比例，生成中的占位卡需要从最近一条生图用户消息推断
// 历史用户消息不落库比例：先从后续图片卡推断，再回退到本地发送记录
const IMAGE_RATIO_HISTORY_KEY = 'chat-image-ratio-history'

const hashImagePrompt = (prompt) => {
  const text = String(prompt || '')
  let hash = 0
  for (let i = 0; i < text.length; i++) {
    hash = ((hash << 5) - hash + text.charCodeAt(i)) | 0
  }
  return String(hash)
}

const readImageRatioHistory = () => {
  try {
    const list = JSON.parse(localStorage.getItem(IMAGE_RATIO_HISTORY_KEY) || '[]')
    return Array.isArray(list) ? list : []
  } catch {
    return []
  }
}

// 只存提示词哈希与比例，不落原始提示词
const rememberImageRequest = ({prompt, ratio}) => {
  if (!prompt || !ratio) return
  const h = hashImagePrompt(prompt)
  const list = readImageRatioHistory().filter(item => item && item.h !== h)
  list.unshift({h, ratio})
  try {
    localStorage.setItem(IMAGE_RATIO_HISTORY_KEY, JSON.stringify(list.slice(0, 20)))
  } catch {
    // 隐私模式/配额满时忽略，比例推断退回 1:1
  }
}

const recallImageRatio = (prompt) => {
  if (!prompt) return ''
  const h = hashImagePrompt(prompt)
  return readImageRatioHistory().find(item => item && item.h === h)?.ratio || ''
}

const lastUserImageRatioForChat = () => {
  const msgs = currentChat.value?.messages || []
  for (let i = msgs.length - 1; i >= 0; i--) {
    const item = msgs[i]
    if (item.role === 'user' && item.imageRatio) return item.imageRatio
  }
  return recallImageRatio(lastUserPromptForChat())
}

// 历史会话的用户气泡没有持久化比例：从紧随其后的生图消息推断
const userMessageRatio = (message) => {
  if (!message || message.role !== 'user') return ''
  if (message.imageRatio) return message.imageRatio
  const msgs = currentChat.value?.messages || []
  const start = msgs.indexOf(message)
  if (start < 0) return ''
  for (let i = start + 1; i < msgs.length; i++) {
    const next = msgs[i]
    if (next.role === 'user') break
    if (next.role !== 'assistant') continue
    const images = generatedImagesOf(next)
    if (images.length > 0) {
      return images[0]?.ratio || next.imageRatio || recallImageRatio(message.content) || ''
    }
    if (next.imageStatus) {
      return next.imageRatio || recallImageRatio(message.content) || ''
    }
  }
  return ''
}

const previewGeneratedImage = (message, index) => {
  const urls = generatedImagesOf(message).map(img => img.url).filter(Boolean)
  if (urls.length === 0) return
  previewMessageImage(urls, Math.max(0, Math.min(index, urls.length - 1)))
}

// 图片解码完成后再淡入，避免占位区突然“跳”出图片
const onGeneratedImageLoad = (event) => {
  event?.target?.classList?.add('is-loaded')
}

const copyTextWithFallback = async (text) => {
  if (navigator.clipboard && window.isSecureContext) {
    try {
      await navigator.clipboard.writeText(text)
      return
    } catch {
      // fall through to execCommand fallback
    }
  }
  const textarea = document.createElement('textarea')
  textarea.value = text
  textarea.setAttribute('readonly', '')
  textarea.style.position = 'fixed'
  textarea.style.opacity = '0'
  textarea.style.pointerEvents = 'none'
  document.body.appendChild(textarea)
  textarea.select()
  try {
    if (!document.execCommand('copy')) throw new Error('execCommand copy failed')
  } finally {
    textarea.remove()
  }
}

const copyGeneratedPrompt = async (message, img) => {
  const prompt = img?.prompt || message?.imagePrompt || lastUserPromptForChat()
  if (!prompt) {
    ElMessage.warning('没有可复制的提示词')
    return
  }
  try {
    await copyTextWithFallback(prompt)
    ElMessage.success('提示词已复制')
  } catch (e) {
    console.warn('Copy prompt failed:', e)
    ElMessage.error('复制失败')
  }
}

const downloadGeneratedImage = async (img) => {
  const url = img?.url
  if (!url) return
  const key = generatedImageDownloadKey(img)
  downloadingImageKeys.value = new Set([...downloadingImageKeys.value, key])
  try {
    const response = await fetch(url)
    if (!response.ok) throw new Error(`HTTP ${response.status}`)
    const blob = await response.blob()
    const type = (blob.type || '').toLowerCase()
    let ext = ''
    if (type.includes('jpeg')) ext = 'jpg'
    else if (type.includes('png')) ext = 'png'
    else if (type.includes('webp')) ext = 'webp'
    else if (type.includes('gif')) ext = 'gif'
    if (!ext) {
      try {
        ext = new URL(url, window.location.href).pathname.split('.').pop().toLowerCase()
      } catch {
        ext = ''
      }
      if (!/^(png|jpe?g|webp|gif)$/.test(ext || '')) ext = 'png'
      if (ext === 'jpeg') ext = 'jpg'
    }
    const objectUrl = URL.createObjectURL(blob)
    const anchor = document.createElement('a')
    anchor.href = objectUrl
    anchor.download = `txing-${Date.now()}.${ext}`
    document.body.appendChild(anchor)
    anchor.click()
    anchor.remove()
    setTimeout(() => URL.revokeObjectURL(objectUrl), 2000)
    ElMessage.success('已开始下载')
  } catch (e) {
    // CDN 未开放 CORS 时 fetch 会失败，回退到新窗口打开
    console.warn('Download generated image failed, fallback to open:', e)
    window.open(url, '_blank', 'noopener')
  } finally {
    const next = new Set(downloadingImageKeys.value)
    next.delete(key)
    downloadingImageKeys.value = next
  }
}

// ---- 生图配额 / 提示词优化 ----
const loadImageQuota = async () => {
  if (!isImageMode.value) return
  const seq = ++imageQuotaSeq
  imageQuotaLoading.value = true
  try {
    const response = await fetch('/api/chat/image/quota', {
      headers: getAuthHeaders()
    })
    const payload = await response.json().catch(() => null)
    if (seq !== imageQuotaSeq) return
    if (!response.ok || !payload || (payload.code !== undefined && payload.code !== 0)) {
      throw new Error(payload?.msg || `HTTP ${response.status}`)
    }
    imageQuota.value = payload.data || null
  } catch (e) {
    if (seq !== imageQuotaSeq) return
    // 未登录/接口未就绪时不打扰用户，仅降级展示「额度暂不可用」
    console.warn('Load image quota failed:', e)
    imageQuota.value = null
  } finally {
    if (seq === imageQuotaSeq) imageQuotaLoading.value = false
  }
}

const isImageQuotaExhausted = () => {
  const quota = imageQuota.value
  return !!quota && quota.unlimited !== true && typeof quota.remaining === 'number' && quota.remaining <= 0
}

const syncEditorText = (text) => {
  const el = editorRef.value
  if (!el) return
  el.innerText = text
  el.style.height = 'auto'
  autoResizeEditor()
}

const optimizePrompt = async () => {
  if (!isImageMode.value || optimizeLoading.value || isTyping.value) return
  if (editorRef.value) {
    messageInput.value = editorRef.value.innerText || ''
  }
  const original = (messageInput.value || '').trim()
  if (!original) return
  optimizeLoading.value = true
  try {
    const response = await fetch('/api/chat/image/optimize', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        ...getAuthHeaders()
      },
      body: JSON.stringify({
        // 提交前截断到 1000 字，避免超长提示词浪费额度
        prompt: original.slice(0, 1000),
        ratio: imageRatio.value
      })
    })
    const payload = await response.json().catch(() => null)
    if (!response.ok || !payload || (payload.code !== undefined && payload.code !== 0)) {
      throw new Error(payload?.msg || '提示词优化失败，请稍后重试')
    }
    const optimized = payload.data?.prompt || payload.prompt
    if (typeof optimized !== 'string' || !optimized.trim()) {
      throw new Error('提示词优化失败，请稍后重试')
    }
    optimizedSource.value = original
    optimizedActive.value = true
    messageInput.value = optimized
    syncEditorText(optimized)
    nextTick(() => editorRef.value?.focus())
    ElMessage.success('提示词已优化')
  } catch (e) {
    console.warn('Optimize prompt failed:', e)
    const message = e?.message && !/Failed to fetch|NetworkError|Load failed/i.test(e.message)
      ? e.message
      : '提示词优化失败，请稍后重试'
    ElMessage.error(message)
  } finally {
    optimizeLoading.value = false
  }
}

const restoreOriginalPrompt = () => {
  if (!optimizedActive.value) return
  messageInput.value = optimizedSource.value
  syncEditorText(optimizedSource.value)
  optimizedActive.value = false
  optimizedSource.value = ''
  nextTick(() => editorRef.value?.focus())
}

// ---- 生图请求 ----
const createImagePlaceholder = ({prompt, ratio, model}) => ({
  id: `img-${Date.now()}-${Math.random().toString(36).slice(2, 8)}`,
  role: 'assistant',
  content: '',
  showThought: true,
  imageStatus: 'generating',
  generatedImages: [],
  imagePrompt: prompt,
  imageRatio: ratio,
  imageModel: model,
  imageStartedAt: Date.now()
})

const startImageRequest = async ({prompt, ratio, model, regenerate = false, reuseMessage = null}) => {
  const chat = currentChat.value
  if (!chat || !prompt) return false
  if (isImageQuotaExhausted()) {
    ElMessage.warning('今日生图额度已用完，请明天再试')
    return false
  }
  if (isTyping.value && !reuseMessage) {
    ElMessage.warning('当前图片仍在生成，请稍候或先停止生成')
    return false
  }

  const chatId = chat.id
  let target = reuseMessage
  try {
    await NewChatConnectionIfNeed(chat, userStore.userId || '0', chat.presetId || '')
    const connected = await wsManager.hasConnection(chat.id)
    if (!connected) throw new Error('WebSocket connection not ready')

    if (target) {
      target.imageStatus = 'generating'
      target.imageStartedAt = Date.now()
      target.generatedImages = []
      target.content = ''
      target.imagePrompt = prompt
      target.imageRatio = ratio
      target.imageModel = model
    } else {
      target = createImagePlaceholder({prompt, ratio, model})
      chat.messages.push(target)
    }

    conversationStore.setStreamingMessage(chatId, target)
    conversationStore.setTypingStatus(chatId, true)
    await scrollToBottom()

    // 记录比例供刷新后 resume 还原占位卡（后端快照不保证带比例）
    rememberImageRequest({prompt, ratio})

    wsManager.sendMessage(
      chatId.toString(),
      createImageMessage(prompt, {model, imageRatio: ratio, regenerate})
    )
    return true
  } catch (e) {
    console.error('Failed to send image message:', e)
    if (target) {
      target.imageStatus = 'failed'
      target.content = '发送失败，请重试'
    }
    conversationStore.setTypingStatus(chatId, false)
    conversationStore.setStreamingMessage(chatId, null)
    ElMessage.error('发送生图请求失败，请重试')
    return false
  }
}

const sendImageMessage = async () => {
  const chat = currentChat.value
  if (!chat) return
  if (editorRef.value) {
    messageInput.value = editorRef.value.innerText || ''
  }
  const prompt = (messageInput.value || '').trim()
  if (!prompt) return
  if (optimizeLoading.value) {
    ElMessage.warning('提示词优化中，请稍候')
    return
  }
  if (isTyping.value) {
    ElMessage.warning('当前图片仍在生成，请稍候或先停止生成')
    return
  }
  if (isImageQuotaExhausted()) {
    ElMessage.warning('今日生图额度已用完，请明天再试')
    return
  }

  const ratio = imageRatio.value || '1:1'
  const model = chat.model

  // 首条消息用提示词作为会话名（与文本链路一致）
  conversationStore.updateCurrentChatName(prompt)
  chat.messages.push({
    id: `img-user-${Date.now()}-${Math.random().toString(36).slice(2, 8)}`,
    role: 'user',
    content: prompt,
    imageRatio: ratio
  })

  messageInput.value = ''
  if (editorRef.value) {
    editorRef.value.innerText = ''
    editorRef.value.style.height = 'auto'
  }
  chatFiles.value.forEach(revokeFilePreview)
  chatFiles.value = []
  showAppMention.value = false
  optimizedActive.value = false
  optimizedSource.value = ''

  await startImageRequest({prompt, ratio, model, regenerate: false})
  await scrollToBottom()
}

const regenerateImage = async (message, img) => {
  if (isTyping.value) return
  const prompt = img?.prompt || message?.imagePrompt || lastUserPromptForChat()
  if (!prompt) {
    ElMessage.warning('缺少原始提示词，无法再生成')
    return
  }
  const ratio = img?.ratio || message?.imageRatio || '1:1'
  const model = img?.model || message?.imageModel || currentChat.value?.model
  await startImageRequest({prompt, ratio, model, regenerate: true})
}

const retryImageGeneration = async (message) => {
  if (!message || isTyping.value) return
  const prompt = message.imagePrompt || generatedImagesOf(message)[0]?.prompt || lastUserPromptForChat()
  if (!prompt) {
    ElMessage.warning('原提示词已丢失，请重新输入')
    return
  }
  const ratio = message.imageRatio || '1:1'
  const model = message.imageModel || currentChat.value?.model
  await startImageRequest({
    prompt,
    ratio,
    model,
    regenerate: true,
    reuseMessage: message
  })
}

// 生成中才跑时钟；后台标签页里 setInterval 被节流，但用时按时间戳差值计算仍然准确
const hasGeneratingImage = computed(() => {
  const messages = currentChat.value?.messages || []
  return messages.some(message => message.imageStatus === 'generating')
})

const syncImageClock = () => {
  if (isImageMode.value && hasGeneratingImage.value) {
    if (!imageClockTimer) {
      imageClockTimer = setInterval(() => {
        nowTick.value = Date.now()
      }, 1000)
    }
  } else if (imageClockTimer) {
    clearInterval(imageClockTimer)
    imageClockTimer = null
  }
}

watch([isImageMode, hasGeneratingImage], syncImageClock, {immediate: true})

// 切入生图模式时清理不适用的文本输入状态并刷新额度
watch(isImageMode, (imageMode) => {
  if (imageMode) {
    showAppMention.value = false
    selectedApp.value = null
    appInputSchema.value = []
    appUploadedFiles.value = {}
    chatFiles.value.forEach(revokeFilePreview)
    chatFiles.value = []
    isDragging.value = false
    loadImageQuota()
  } else {
    optimizedActive.value = false
    optimizedSource.value = ''
  }
})


// 下载附件
const downloadAttachment = (attachment) => {
  window.open(attachment.fileUrl, '_blank')
}

// 获取附件类型样式类
const getAttachmentClass = (fileType) => {
  if (!fileType) return 'file-default'
  if (fileType.includes('pdf')) return 'file-pdf'
  if (fileType.includes('word') || fileType.includes('document')) return 'file-word'
  if (fileType.includes('excel') || fileType.includes('spreadsheet')) return 'file-excel'
  if (fileType.includes('text') || fileType.includes('markdown')) return 'file-text'
  if (fileType.includes('html')) return 'file-html'
  return 'file-default'
}

const switchChat = async (chat) => {
  try {
    // 检查当前会话是否是新会话且没有消息
    if (currentChat.value &&
        currentChat.value.id.toString().startsWith('tmp-') &&
        (!currentChat.value.messages || currentChat.value.messages.filter(m => m.role === 'user').length === 0)) {
      // 删除当前空会话
      conversationStore.batchDeleteConversations([currentChat.value.id])
    }

    // 加载会话详情
    await conversationStore.loadConversationDetail(chat.id)

    // 根据会话的 model 字段查找并选中对应的模型
    const model = availableModels.value.find(m => m.name === chat.model)
    selectModel(model)

    // if (model) {
    //   // 更新会话列表中的显示
    //   const chatInList = chatList.value.find(c => c.id === chat.id)
    //   if (chatInList) {
    //     chatInList.avatar = model.avatar
    //     // chatInList.name = model.name
    //   }
    //   console.log("Switching model", model)
    //   // 更新当前选中模型
    //   currentModel.value = model
    // }
    //
    // console.log("Switching chat", currentChat.value)

    // 建立 WebSocket 连接
    // await NewChatConnectionIfNeed(chat, userStore.userId || '0', "")
    await scrollToBottom()

    // 切换到其他会话时，尝试恢复该会话可能进行中的流式输出
    tryResumeChat(chat)
  } catch (error) {
    console.error('Failed to switch chat:', error)
    ElMessage.error('切换会话失败')
  }
}

const handleChatAction = async (command, chat) => {
  if (command === 'delete') {
    try {
      await conversationStore.batchDeleteConversations([chat.id])
    } catch (error) {
      console.error('Failed to delete chat:', error)
      ElMessage.error('删除会话失败')
    }
  }
}

const copyMessage = async (message) => {
  try {
    await navigator.clipboard.writeText(message.content)
    ElMessage.success('已复制到剪贴板')
  } catch {
    ElMessage.error('复制失败')
  }
}

const regenerateMessage = () => {
  if (!currentChat.value) return
  conversationStore.setTypingStatus(currentChat.value.id, true)
  // 模拟重新生成
  setTimeout(() => {
    conversationStore.setTypingStatus(currentChat.value.id, false)
  }, 2000)
}

// 滚动到底部。
// force=false 时仅当用户接近底部才跟随滚动，避免流式更新把阅读位置拽回底部
const scrollToBottom = async (force = true) => {
  await nextTick()
  const el = messagesContainer.value
  if (!el) return
  if (!force) {
    const distance = el.scrollHeight - el.scrollTop - el.clientHeight
    if (distance > 80) return
  }
  el.scrollTop = el.scrollHeight
}

// 持久化会话高级参数：登录用户写入后端，游客写入本地存储，刷新页面后不丢失
const persistChatParams = async (chat) => {
  if (!chat) return
  const userStore = useUserStore()

  // 同步本地状态（游客写入 localStorage，同时保持列表响应式）
  conversationStore.updateConversation({
    id: chat.id,
    model: chat.model,
    maxTokens: chat.maxTokens,
    temperature: chat.temperature,
    topP: chat.topP,
    topK: chat.topK,
    presencePenalty: chat.presencePenalty,
    frequencyPenalty: chat.frequencyPenalty,
    repetitionPenalty: chat.repetitionPenalty,
    webSearch: chat.webSearch
  })

  // 登录用户写入后端（仅真实会话 id；tmp- 新会话首条消息发送后才落库）
  if (userStore.isLoggedIn && /^\d+$/.test(String(chat.id))) {
    const res = await defaultApi.apiChatConversationsIdParamsPut(chat.id, {
      max_tokens: chat.maxTokens,
      temperature: chat.temperature,
      top_p: chat.topP,
      top_k: chat.topK,
      presence_penalty: chat.presencePenalty,
      frequency_penalty: chat.frequencyPenalty,
      repetition_penalty: chat.repetitionPenalty,
      enableWeb: chat.webSearch
    })
    // 后端错误以 HTTP 200 + code 字段返回，需显式检查
    if (!res || res.code !== 0) {
      throw new Error((res && res.msg) || '保存失败')
    }
  }
}

const saveSettings = async () => {
  showSettings.value = false
  try {
    await persistChatParams(currentChat.value)
    ElMessage.success('设置已保存')
  } catch (error) {
    console.error('Failed to save chat params:', error)
    ElMessage.error('参数保存失败，请重试')
  }
}

// 将 token 数格式化为 K 单位（如 8192 → 8K、32768 → 32K、20000 → 19.5K）
const formatTokensK = (tokens) => {
  if (!tokens || tokens <= 0) return '—'
  const k = tokens / 1024
  const rounded = k >= 100 ? Math.round(k) : Math.round(k * 10) / 10
  return `${rounded}K`
}

// 恢复默认高级参数
const resetSettings = () => {
  if (!currentChat.value) return
  currentChat.value.maxTokens = 8192
  currentChat.value.temperature = 1.0
  currentChat.value.topP = 0.7
  currentChat.value.topK = 50
  currentChat.value.presencePenalty = 0
  currentChat.value.frequencyPenalty = 0
  currentChat.value.repetitionPenalty = 1.0
  ElMessage.success('已恢复默认参数')
}

// 选择模型
const selectModel = (model) => {

  // 如果当前没有选中会话，则直接返回即可
  if (!currentChat.value) {
    return
  }

  currentChat.value.model = model?.name;
  // currentChat.value.name = model.name;

  // 更新当前会话在列表中的头像
  const chatInList = chatList.value.find(chat => chat.id === currentChat.value.id);
  if (chatInList && !currentChat.value?.preset?.id) {
    chatInList.avatar = model?.avatar;
    // chatInList.name = model.name;
    conversationStore.updateConversation(chatInList)

    currentChat.value.avatar = model?.avatar;
  }
  // 设置当前选中模型，并收起模型下拉
  currentModel.value = model;
  modelPopoverVisible.value = false;

  // 生图模型：按会话恢复比例，并确保额度已加载（重复选中同一模型时 watch 不会再次触发）
  if (model?.capability === 'image') {
    if (!currentChat.value.imageRatio) {
      imageRatio.value = lastGeneratedRatioForChat() || imageRatio.value || '1:1'
    }
    if (!imageQuota.value && !imageQuotaLoading.value) {
      loadImageQuota()
    }
  }

  // 保存到本地存储
  conversationStore.saveToLocalStorage();
}

// 切换联网搜索（同步持久化，刷新后保留）
const toggleWebSearch = () => {
  if (!currentChat.value) return
  currentChat.value.webSearch = !currentChat.value.webSearch
  persistChatParams(currentChat.value).catch((error) => {
    console.error('Failed to save web search setting:', error)
  })
}

// 切换思考过程的显示/隐藏
const toggleThought = (message) => {
  if (!message.showThought) {
    message.showThought = true;
  } else {
    message.showThought = false;
  }
}

// 判断消息是否为当前会话的流式消息
const isCurrentStreamingMessage = (message) => {
  if (!currentChat.value) return false
  const currentStreamingMessage = conversationStore.getStreamingMessage(currentChat.value.id)
  return currentStreamingMessage && currentStreamingMessage.id === message.id
}

// 欢迎页预填后是否需要聚焦编辑器（initEditor 中消费，一次性）
// Whether to focus the editor after a welcome-prompt prefill (consumed once in initEditor)
let welcomePromptFocus = false
// 欢迎页带来的提示词是否需要自动发送（编辑器就绪后消费，一次性）
// Whether the welcome-page prompt should be auto-sent (consumed once after the editor is ready)
let welcomePromptAutoSend = false

// 监听系统主题变化
onMounted(async () => {
  hljs.highlightAll()

  // 后台标签页暂停骨架微光动画
  document.addEventListener('visibilitychange', handleVisibilityChange)

  // 欢迎页带来的预填提示词（必须在下方 router.replace 清空 query 前读取；vue-router 已自动解码，勿再 decodeURIComponent）
  // Prefill prompt handed over from the welcome page (must be read before router.replace clears the query; vue-router already decoded it)
  const welcomePrompt = route.query.prompt
  if (typeof welcomePrompt === 'string' && welcomePrompt.trim()) {
    messageInput.value = welcomePrompt
    welcomePromptFocus = true
    // 首页「问问 Txing AI...」发起的对话：进入聊天页即自动发送，无需再按回车
    // Conversations started from the home search box are sent automatically
    welcomePromptAutoSend = true
  }

  // 清空进行中消息缓存
  conversationStore.clearLastMessageMap()

  // 重置所有会话的打字状态和流式消息
  conversationStore.resetAllTypingStatus()
  conversationStore.resetAllStreamingMessages()

  try {
    // 加载会话列表
    await conversationStore.loadConversations()

    // 加载可用模型列表
    await loadModels()

    // 检查是否需要创建新对话
    if (route.query.newChat === 'true') {
      const presetId = route.query.presetId
      await createNewChat(presetId)
      // 清除 URL 参数，否则用户只要刷新页面就会再次创建新对话
      router.replace({ query: {} })
    } else if (chatList.value.length > 0) {
      await conversationStore.loadConversationDetail(chatList.value[0].id)

      // 刷新页面后尝试恢复可能进行中的流式输出
      tryResumeChat(chatList.value[0])

      // await NewChatConnectionIfNeed(chatList.value[0], userStore.userId, "");
    }

    const savedPattern = localStorage.getItem('chatBgPattern')
    if (savedPattern) {
      currentBgPattern.value = savedPattern
    }

    // 初始化主题
    themeStore.initTheme()

    // 设置当前选中模型
    if (currentChat.value) {
      currentModel.value = availableModels.value.find(m => m.name === currentChat.value.model) || availableModels.value[0]
      selectModel(currentModel.value)
    }
  } catch (error) {
    console.error('Failed to initialize chat:', error)
    ElMessage.error('初始化聊天失败')
  } finally {
    // 最后初始化编辑器内容
    nextTick(() => {
      initEditor()
      // 欢迎页带提示词进入：编辑器就绪后自动发送（等价于用户按下回车）
      // Arriving with a welcome prompt: send it once the editor is ready (same as pressing Enter)
      if (welcomePromptAutoSend) {
        welcomePromptAutoSend = false
        if (currentChat.value) {
          // 自动发送失败不应阻塞页面，仅记录日志（sendMessage 内部已有用户可见的错误提示）
          // A failed auto-send must not block the page; sendMessage surfaces its own errors
          sendMessage().catch(err => console.error('自动发送首页提示词失败:', err))
        }
      }
    })
  }
})

// 添加输入框高度相关的状态和方法
const textareaRows = ref(3)
let startY = 0
let startHeight = 0
const minRows = 3
const maxRows = 15
const lineHeight = 22.4 // 14px * 1.6

// 新增：每个会话的"AI 正在思考中"动画状态 Map
// Map<chatId, boolean>
const messageLoadingMap = ref(new Map())

const startResize = (e) => {
  startY = e.clientY
  startHeight = textareaRows.value

  document.addEventListener('mousemove', handleResize)
  document.addEventListener('mouseup', stopResize)
}

const handleResize = (e) => {
  const delta = startY - e.clientY
  const rowHeight = 24 // 每行大约的高度
  const rowDelta = Math.round(delta / rowHeight)

  let newRows = startHeight + rowDelta
  newRows = Math.max(minRows, Math.min(maxRows, newRows))
  textareaRows.value = newRows
}

const stopResize = () => {
  document.removeEventListener('mousemove', handleResize)
  document.removeEventListener('mouseup', stopResize)
}

const showBgPatternSelector = () => {
  showBgPatternDialog.value = true
}

const selectBgPattern = (pattern) => {
  currentBgPattern.value = pattern
  showBgPatternDialog.value = false
  localStorage.setItem('chatBgPattern', pattern)
}

const handlePresetSelect = (preset) => {
  createNewChat(preset.id)
}

// @ 应用相关
const handleInputKeydown = (e) => {
  if (showAppMention.value) {
    appMentionPopup.value?.handleKeydown(e)
    return
  }
  // Enter 发送，Shift+Enter 换行
  if (e.key === 'Enter' && !e.shiftKey) {
    e.preventDefault()
    sendMessage()
  }
}

const handleAppSelect = async (app) => {
  selectedApp.value = app
  showAppMention.value = false
  // 将 @ 替换为 @应用名
  const atIndex = messageInput.value.lastIndexOf('@')
  if (atIndex >= 0) {
    messageInput.value = messageInput.value.slice(0, atIndex) + '@' + app.name + ' '
  }
  // 同步更新 contenteditable DOM，避免 processInput 从 innerText 读到旧内容
  const el = editorRef.value
  if (el) {
    el.innerText = messageInput.value
  }
  // 加载应用的 inputSchema
  await loadAppInputSchema(app.id)
  // 聚焦到编辑器末尾
  nextTick(() => {
    if (el) {
      el.focus()
      // 将光标移到末尾
      const range = document.createRange()
      const sel = window.getSelection()
      range.selectNodeContents(el)
      range.collapse(false)
      sel.removeAllRanges()
      sel.addRange(range)
    }
  })
}

// 处理编辑器输入
let inputRafId = 0
const processInput = () => {
  inputRafId = 0
  const el = editorRef.value
  if (!el) return
  // 去掉 HTML 标签，只保留纯文本（浏览器原生渲染，不做任何 DOM 替换）
  const text = el.innerText || ''
  messageInput.value = text
  autoResizeEditor()
  // 生图模式不启用 @ 应用入口
  if (isImageMode.value) {
    if (showAppMention.value) showAppMention.value = false
    return
  }
  // @ 检测逻辑
  const atIndex = text.lastIndexOf('@')
  // 防止 autoResizeEditor 等副作用触发的递归 input 事件在显示弹窗时错误关闭它
  const typingMention = atIndex >= 0 && !selectedApp.value
  if (selectedApp.value) {
    const mentionText = '@' + selectedApp.value.name + ' '
    if (!text.includes(mentionText)) {
      selectedApp.value = null
      appInputSchema.value = []
      appUploadedFiles.value = []
      appUploadedFiles.value = {}
    }
  } else if (atIndex >= 0) {
    showAppMention.value = true
  } else if (showAppMention.value && !typingMention) {
    // 延迟关闭：autoResizeEditor 等副作用可能在下一次 input 之前临时让 innerText 变空，
    // 推迟到下一个 microtask 看是否真要把弹窗关掉。
    Promise.resolve().then(() => {
      const cur = (editorRef.value && editorRef.value.innerText) || ''
      if (cur.lastIndexOf('@') < 0 && !selectedApp.value) {
        showAppMention.value = false
      }
    })
  }
}

const handleEditorInput = () => {
  if (inputRafId) return
  inputRafId = requestAnimationFrame(processInput)
}

// 初始化编辑器内容（仅在挂载/切换会话时调用一次）
let editorInitialized = false
const initEditor = () => {
  const el = editorRef.value
  if (!el) return
  if (messageInput.value) {
    el.innerText = messageInput.value
  }
  editorInitialized = true
  // 欢迎页带 prompt 进入时聚焦编辑器并把光标移到末尾（选区模式同 handleAppSelect）
  // Focus and move the caret to the end when arriving with a welcome prompt (same selection pattern as handleAppSelect)
  if (welcomePromptFocus) {
    welcomePromptFocus = false
    el.focus()
    const range = document.createRange()
    const sel = window.getSelection()
    range.selectNodeContents(el)
    range.collapse(false)
    sel.removeAllRanges()
    sel.addRange(range)
  }
}

// 自动调整编辑器高度
const autoResizeEditor = () => {
  const el = editorRef.value
  if (!el) return
  el.style.height = 'auto'
  el.style.height = Math.min(el.scrollHeight, maxRows * lineHeight) + 'px'
}

// 加载应用的 inputSchema
const loadAppInputSchema = async (appId) => {
  try {
    const res = await defaultApi.apiWorkflowPublicIdGet(appId)
    if (res.code === 0 && res.data && res.data.topology) {
      const topo = JSON.parse(res.data.topology)
      if (topo.config && Array.isArray(topo.config.inputSchema)) {
        appInputSchema.value = topo.config.inputSchema
      } else {
        appInputSchema.value = []
      }
    }
  } catch (e) {
    console.error('加载应用配置失败:', e)
    appInputSchema.value = []
  }
}

// 移除选中的应用
const removeSelectedApp = () => {
  if (selectedApp.value) {
    const mentionText = '@' + selectedApp.value.name + ' '
    messageInput.value = messageInput.value.replace(mentionText, '')
  }
  selectedApp.value = null
  appInputSchema.value = []
  appUploadedFiles.value = {}
}

// 应用文件上传
const hasFileField = computed(() => {
  return appInputSchema.value.some(f => f.type === 'file')
})

const fileFields = computed(() => {
  return appInputSchema.value.filter(f => f.type === 'file')
})

const triggerAppFileInput = (fieldName) => {
  // 动态创建 input 元素
  const input = document.createElement('input')
  input.type = 'file'
  const field = appInputSchema.value.find(f => f.name === fieldName)
  if (field && field.accept) {
    input.accept = field.accept
  }
  input.onchange = (e) => {
    const file = e.target.files[0]
    if (file) {
      if (file.size > 10 * 1024 * 1024) {
        ElMessage.warning('文件大小不能超过 10MB')
        return
      }
      appUploadedFiles.value[fieldName] = file
    }
  }
  input.click()
}

const removeAppFile = (fieldName) => {
  delete appUploadedFiles.value[fieldName]
}

const formatFileSize = (bytes) => {
  if (bytes < 1024) return bytes + ' B'
  if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB'
  return (bytes / (1024 * 1024)).toFixed(1) + ' MB'
}

// 在组件销毁时关闭所有连接
onUnmounted(() => {
  document.removeEventListener('visibilitychange', handleVisibilityChange)
  if (imageClockTimer) {
    clearInterval(imageClockTimer)
    imageClockTimer = null
  }

  // 重置所有会话的打字状态和流式消息
  conversationStore.resetAllTypingStatus()
  conversationStore.resetAllStreamingMessages()

  // 关闭当前聊天的连接
  if (currentChat.value) {
    wsManager.closeConnection(currentChat.value.id.toString())
  }

  // 关闭所有聊天的连接
  chatList.value.forEach(chat => {
    if (chat.id !== currentChat.value?.id) {
      wsManager.closeConnection(chat.id.toString())
    }
  })
})

// 批量操作相关
const showCheckboxes = ref(false)
const selectedChats = ref([])

// 切换批量操作模式
const toggleBatchMode = () => {
  showCheckboxes.value = !showCheckboxes.value
  if (!showCheckboxes.value) {
    selectedChats.value = []
  }
}

// 清除选择
const clearSelection = () => {
  selectedChats.value = []
}

// 处理会话点击
const handleChatClick = (chat) => {
  if (showCheckboxes.value) {
    // 批量操作模式下，切换选中状态
    const index = selectedChats.value.indexOf(chat.id)
    if (index === -1) {
      selectedChats.value.push(chat.id)
    } else {
      selectedChats.value.splice(index, 1)
    }
  } else {
    // 普通模式下，切换会话
    switchChat(chat)
  }
}

// 批量删除
const batchDelete = async () => {
  if (selectedChats.value.length === 0) {
    ElMessage.warning('请选择要删除的会话')
    return
  }

  try {
    await ElMessageBox.confirm(
      `确定要删除选中的 ${selectedChats.value.length} 个会话吗？`,
      '批量删除',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    // 调用批量删除方法
    await conversationStore.batchDeleteConversations(selectedChats.value)

    // 清空选择
    selectedChats.value = []
    // 关闭批量操作模式
    showCheckboxes.value = false
  } catch (error) {
    if (error !== 'cancel') {
      console.error('Failed to batch delete:', error)
      ElMessage.error('删除失败')
    }
  }
}
</script>

<style scoped lang="scss">
// 移除本地主题变量定义，使用全局变量
.chat-container {
  display: flex;
  height: 100vh;
  background: var(--el-bg-color);
  color: var(--el-text-color-primary);
  transition: all 0.3s ease;
  position: relative;
  overflow: hidden;

  &::before {
    content: '';
    position: absolute;
    top: 0;
    left: 0;
    right: 0;
    bottom: 0;
    opacity: 0.1;
    z-index: 0;
    transition: opacity 0.3s ease;
    background: var(--chat-bg-pattern);
    pointer-events: none;
  }

  &.bg-pattern-1 {
    --chat-bg-pattern: linear-gradient(120deg, #84fab0 0%, #8fd3f4 100%);
  }

  &.bg-pattern-2 {
    --chat-bg-pattern: linear-gradient(to right, #fa709a 0%, #fee140 100%);
  }

  &.bg-pattern-3 {
    --chat-bg-pattern: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  }

  &.bg-pattern-4 {
    --chat-bg-pattern: linear-gradient(45deg, #ff9a9e 0%, #fad0c4 99%, #fad0c4 100%);
  }

  &.bg-pattern-5 {
    --chat-bg-pattern: linear-gradient(to top, #a18cd1 0%, #fbc2eb 100%);
  }

  &.bg-pattern-none {
    --chat-bg-pattern: none;
  }
}

// 自定义滚动条
.custom-scrollbar {
  &::-webkit-scrollbar {
    width: 6px;
    height: 6px;
  }

  &::-webkit-scrollbar-thumb {
    background: var(--scrollbar-thumb);
    border-radius: 3px;
  }

  &::-webkit-scrollbar-track {
    background: var(--scrollbar-track);
  }
}

.sidebar {
  width: 300px;
  background: var(--el-bg-color);
  position: relative;
  display: flex;
  flex-direction: column;
  transition: all 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  border-right: 1px solid var(--el-border-color-light);

  &::after {
    content: '';
    position: absolute;
    right: 0;
    top: 0;
    bottom: 0;
    width: 1px;
    background: linear-gradient(180deg,
      rgba(var(--divider-rgb), 0) 0%,
      rgba(var(--divider-rgb), 0.1) 15%,
      rgba(var(--divider-rgb), 0.2) 30%,
      rgba(var(--divider-rgb), 0.3) 50%,
      rgba(var(--divider-rgb), 0.2) 70%,
      rgba(var(--divider-rgb), 0.1) 85%,
      rgba(var(--divider-rgb), 0) 100%
    );
    box-shadow: 1px 0 2px rgba(0, 0, 0, 0.05);
  }

  &.sidebar-collapsed {
    width: 0;
    overflow: hidden;
  }
}

.action-buttons {
  padding: 16px;
  border-bottom: 1px solid var(--border-color);
  background: linear-gradient(180deg,
    var(--bg-primary) 0%,
    var(--bg-secondary) 100%
  );
  display: flex;
  gap: 12px;
  align-items: center;

  .home-button {
    transition: all 0.3s ease;
    background: var(--bg-primary);
    border: 1px solid var(--border-color);
    height: 40px;
    width: 40px;
    color: var(--text-primary);

    &:hover {
      color: var(--el-color-primary);
      border-color: var(--el-color-primary);
      background: var(--el-color-primary-light-9);
      transform: translateY(-2px);
    }

    .el-icon {
      font-size: 18px;
    }
  }

  .new-chat-button {
    transition: all 0.3s ease;
    background: linear-gradient(135deg, var(--el-color-primary) 0%, var(--el-color-primary-light-3) 100%);
    border: none;
    height: 30px;
    width: 30px;
    box-shadow: 0 6px 16px -8px color-mix(in srgb, var(--el-color-primary) 70%, transparent);

    &:hover {
      transform: translateY(-2px);
      box-shadow: 0 10px 22px -10px color-mix(in srgb, var(--el-color-primary) 85%, transparent);
    }

    .icon-bounce {
      animation: iconBounce 1s infinite;
      font-size: 18px;
    }
  }
}

.chat-list {
  flex: 1;
  overflow-y: auto;
  padding: 8px;
}

.chat-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px;
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.3s ease;
  margin-bottom: 4px;
  border: 1px solid transparent;

  &:hover {
    background: var(--el-fill-color-light);
    border-color: var(--border-color);
    transform: translateX(4px);
  }

  &.active {
    //background: var(--el-color-primary-light-9);
    border-color: var(--border-color);
  }

  .chat-icon-wrapper {
    width: 40px;
    height: 40px;
    display: flex;
    align-items: center;
    justify-content: center;
    border-radius: 10px;
    overflow: hidden;

    .el-avatar {
      width: 100%;
      height: 100%;
      border-radius: 10px !important;
    }
  }

  .chat-item-content {
    display: flex;
    align-items: center;
    gap: 12px;
    flex: 1;
    min-width: 0;
  }

  .chat-info {
    flex: 1;
    min-width: 0;
  }

  .chat-title {
    font-weight: 500;
    margin-bottom: 4px;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .chat-preview {
    font-size: 12px;
    color: var(--el-text-color-secondary);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .chat-actions {
    opacity: 0;
    transition: opacity 0.3s ease;
  }

  &:hover .chat-actions {
    opacity: 1;
  }
}

.sidebar-footer {
  padding: 16px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  border-top: 1px solid var(--border-color);

  .footer-actions {
    display: flex;
    gap: 12px;
  }
}

.chat-main {
  flex: 1;
  display: flex;
  flex-direction: column;
  background: var(--bg-primary);
  position: relative;

  // 添加固定的展开按钮
  .sidebar-expand {
    position: absolute;
    left: 0;
    top: 50%;
    transform: translateY(-50%);
    padding: 12px 8px;
    background: var(--bg-primary);
    border: 1px solid var(--border-color);
    border-left: none;
    border-radius: 0 8px 8px 0;
    cursor: pointer;
    z-index: 10;
    transition: all 0.3s ease;
    opacity: 0;
    pointer-events: none;

    &.show {
      opacity: 1;
      pointer-events: auto;
    }

    &:hover {
      background: var(--hover-bg);
      transform: translateY(-50%) translateX(2px);
    }

    .expand-icon {
      transition: transform 0.3s ease;
      transform: rotate(180deg);
    }
  }
}

.chat-header {
  padding: 16px 24px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  background: var(--bg-primary);
  z-index: 1;
  position: relative;

  &::after {
    content: '';
    position: absolute;
    left: 10%;
    right: 10%;
    bottom: 0;
    height: 1px;
    background: linear-gradient(90deg,
      rgba(var(--divider-rgb), 0) 0%,
      rgba(var(--divider-rgb), 0.15) 20%,
      rgba(var(--divider-rgb), 0.25) 50%,
      rgba(var(--divider-rgb), 0.15) 80%,
      rgba(var(--divider-rgb), 0) 100%
    );
  }

  .chat-title {
    display: flex;
    align-items: center;
    font-size: 16px;
    font-weight: 500;

    .model-tag {
      background: linear-gradient(135deg, #4158D0, #C850C0);
      color: white;
      border: none;
    }
  }
}

.chat-messages {
  flex: 1;
  overflow-y: auto;
  padding: 24px;
  scroll-behavior: smooth;
  position: relative;
  margin: 0 auto;
  width: 100%;
  max-width: 1200px;

  @media screen and (max-width: 768px) {
    padding: 16px;
  }

}

.message-item {
  display: flex;
  align-items: flex-start;
  gap: 16px;
  margin-bottom: 24px;
  opacity: 0;
  transform: translateY(20px);
  animation: message-fade-in 0.3s ease forwards;

  &.user {
    flex-direction: row-reverse;

    .message-content {
      background: var(--message-bg-user);
      border-radius: 14px 4px 14px 14px;
      color: var(--text-primary);
      border: 1px solid rgba(64, 158, 255, 0.15);
      box-shadow: 0 1px 3px rgba(64, 158, 255, 0.08);
      transition: box-shadow 0.2s ease;

      &:hover {
        box-shadow: 0 4px 16px rgba(64, 158, 255, 0.16);
      }
    }

    .message-actions {
      align-self: flex-start;
    }
  }

  &.assistant {
    .message-content {
      background: var(--message-bg-assistant);
      border-radius: 4px 14px 14px 14px;
      border: 1px solid var(--el-border-color-lighter);
      box-shadow: 0 1px 3px var(--shadow-color);
      transition: box-shadow 0.2s ease;

      &:hover {
        box-shadow: 0 4px 16px var(--shadow-color);
      }
    }

    .message-actions {
      align-self: flex-end;
    }

    .message-avatar {
      .el-avatar {
        background: transparent;

        img {
          object-fit: contain;
          padding: 4px;
        }
      }
    }
  }

  .message-avatar {
    flex-shrink: 0;

    .el-avatar {
      box-shadow: none;
      transition: transform 0.3s ease;

      &:hover {
        transform: translateY(-2px);
      }
    }
  }

  // 消息主体：气泡 + 下方操作按钮（复制/重新生成）
  .message-main {
    display: flex;
    flex-direction: column;
    max-width: 85%;
    min-width: 0;

    @media screen and (min-width: 1200px) {
      max-width: 900px;
    }

    @media screen and (min-width: 1600px) {
      max-width: 1000px;
    }

    @media screen and (max-width: 768px) {
      max-width: 90%;
    }

    // 包含 WorkflowMessage 时撑满最大宽度（置于媒体查询之后，确保优先）
    &.has-workflow {
      width: 100%;
      max-width: 100%;
    }

    // 图片卡需要确定宽度，否则 width:min(100%, Npx) 在自动宽度的气泡里会坍缩
    &.has-image-result {
      width: 100%;
    }

    // 操作按钮不放进气泡内部，悬停消息时在气泡下方展开
    .message-actions {
      margin-top: 0;
      display: inline-flex;
      gap: 2px;
      max-height: 0;
      opacity: 0;
      overflow: hidden;
      transform: translateY(-4px);
      transition: max-height 0.25s ease, opacity 0.2s ease,
                  transform 0.25s ease, margin-top 0.25s ease;

      .el-button {
        padding: 3px 10px;
        height: 26px;
        font-size: 12px;
        border-radius: 6px;
        color: var(--el-text-color-secondary);
        --el-button-hover-bg-color: var(--el-fill-color-light);
        --el-button-hover-text-color: var(--el-color-primary);

        .el-icon {
          margin-right: 2px;
          font-size: 13px;
        }
      }
    }

    &:hover .message-actions {
      max-height: 38px;
      margin-top: 6px;
      opacity: 1;
      transform: translateY(0);
    }
  }
}

.message-content {
  width: 100%;
  min-width: 0;
  padding: 14px 16px;
  font-size: 16px;
  line-height: 1.6;
  color: var(--text-primary);
  -webkit-font-smoothing: antialiased;
  -moz-osx-font-smoothing: grayscale;
  word-break: break-word;

  // 包含 WorkflowMessage 时撑满最大宽度
  &.has-workflow {
    width: 100%;
  }

  // WorkflowMessage 撑满宽度
  .workflow-message {
    margin-left: -16px;
    margin-right: -16px;
    padding-left: 16px;
    padding-right: 16px;
    width: calc(100% + 32px);

    .workflow-card {
      border-radius: 0;
      border-left: none;
      border-right: none;
    }
  }

  .message-app-tag {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    padding: 2px 8px;
    margin-bottom: 8px;
    background: rgba(25, 118, 210, 0.06);
    border-radius: 12px;
    font-size: 11px;
    color: #1976d2;

    .el-icon {
      font-size: 12px;
    }
  }

  .message-images {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    margin-bottom: 12px;

    .image-item {
      position: relative;
      width: 120px;
      height: 120px;
      border-radius: 8px;
      overflow: hidden;
      cursor: pointer;
      border: 1px solid var(--el-border-color-lighter);
      transition: all 0.2s;

      &:hover {
        transform: translateY(-2px);
        box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);

        .image-overlay {
          opacity: 1;
        }
      }

      img {
        width: 100%;
        height: 100%;
        object-fit: cover;
      }

      .image-overlay {
        position: absolute;
        top: 0;
        left: 0;
        right: 0;
        bottom: 0;
        background: rgba(0, 0, 0, 0.3);
        display: flex;
        align-items: center;
        justify-content: center;
        opacity: 0;
        transition: opacity 0.2s;

        .el-icon {
          color: #fff;
          font-size: 24px;
        }
      }
    }
  }

  .message-attachments {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    margin-bottom: 12px;

    .attachment-item {
      display: flex;
      align-items: center;
      gap: 10px;
      padding: 10px 14px;
      background: var(--el-fill-color-light);
      border: 1px solid var(--el-border-color-lighter);
      border-radius: 8px;
      cursor: pointer;
      transition: all 0.2s;
      min-width: 180px;
      max-width: 260px;

      &:hover {
        background: var(--el-fill-color);
        border-color: var(--el-color-primary-light-7);
        transform: translateY(-1px);
      }

      .attachment-icon {
        width: 36px;
        height: 36px;
        border-radius: 6px;
        display: flex;
        align-items: center;
        justify-content: center;
        flex-shrink: 0;

        .el-icon {
          font-size: 18px;
          color: #fff;
        }

        &.file-pdf {
          background: linear-gradient(135deg, #ff4757, #ff6b81);
        }

        &.file-word {
          background: linear-gradient(135deg, #2b7de9, #5f9ee9);
        }

        &.file-excel {
          background: linear-gradient(135deg, #2ed573, #7bed9f);
        }

        &.file-text {
          background: linear-gradient(135deg, #a4b0be, #ced6e0);
        }

        &.file-html {
          background: linear-gradient(135deg, #ff6348, #ff7979);
        }

        &.file-default {
          background: linear-gradient(135deg, #747d8c, #a4b0be);
        }
      }

      .attachment-info {
        flex: 1;
        min-width: 0;

        .attachment-name {
          font-size: 13px;
          font-weight: 500;
          color: var(--el-text-color-primary);
          white-space: nowrap;
          overflow: hidden;
          text-overflow: ellipsis;
        }

        .attachment-size {
          font-size: 11px;
          color: var(--el-text-color-secondary);
          margin-top: 2px;
        }
      }

      .download-icon {
        flex-shrink: 0;
        font-size: 16px;
        color: var(--el-text-color-secondary);
        transition: color 0.2s;
      }

      &:hover .download-icon {
        color: var(--el-color-primary);
      }
    }
  }

  .message-files {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    margin-bottom: 8px;

    .file-chip {
      display: inline-flex;
      align-items: center;
      gap: 4px;
      padding: 3px 8px;
      background: rgba(103, 194, 58, 0.06);
      border: 1px solid rgba(103, 194, 58, 0.15);
      border-radius: 12px;
      font-size: 11px;
      color: #67c23a;

      .el-icon { font-size: 12px; }
    }
  }

  .thought-process {
    margin-bottom: 16px;
    border-radius: 6px;
    background: var(--el-bg-color);
    overflow: hidden;

    .thought-header {
      display: flex;
      align-items: center;
      gap: 8px;
      padding: 8px 12px;
      font-size: 13px;
      color: var(--el-text-color-secondary);
      cursor: pointer;
      transition: all 0.3s ease;
      user-select: none;

      &:hover {
        background: var(--el-fill-color);
      }

      .el-icon {
        font-size: 16px;
        transition: transform 0.3s ease;

        &.is-fold {
          transform: rotate(90deg);
        }
      }
    }

    .thought-content {
      padding: 12px 16px;
      font-size: 14px;
      line-height: 1.6;
      color: var(--el-text-color-regular);
      border-top: 1px solid var(--el-border-color-light);
      background: var(--el-bg-color);
      white-space: pre-wrap;
    }
  }

  .message-text {
    :deep(.markdown-body) {
      background: transparent !important;
      font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Helvetica, Arial, sans-serif;
      font-size: 16px;
      line-height: 1.6;
      text-rendering: optimizeLegibility;
      color: var(--el-text-color-primary) !important;

      pre.code-block {
        background: #282c34;
        margin: 1em 0;
        padding: 0;
        border-radius: 8px;
        overflow: hidden;
        box-shadow: 0 2px 8px rgba(0, 0, 0, 0.15);
        display: flex;
        flex-direction: column;

        .code-header {
          display: flex;
          justify-content: space-between;
          align-items: center;
          padding: 8px 12px;
          background: #21252b;
          border-bottom: 1px solid rgba(255, 255, 255, 0.05);
          height: 40px;

          .lang-info {
            display: flex;
            align-items: center;
            gap: 8px;

            .code-lang {
              color: #abb2bf;
              font-size: 12px;
              font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
              font-weight: 500;
              background: rgba(255, 255, 255, 0.1);
              padding: 2px 8px;
              border-radius: 4px;
              letter-spacing: 0.5px;
            }
          }

          .copy-button {
            display: flex;
            align-items: center;
            gap: 4px;
            background: transparent;
            border: 1px solid rgba(255, 255, 255, 0);
            color: #abb2bf;
            padding: 4px 12px;
            height: 28px;
            font-size: 12px;
            border-radius: 4px;
            cursor: pointer;
            transition: all 0.2s ease;
            font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;

            .copy-icon {
              font-size: 14px;
            }

            &:hover {
              background: rgba(255, 255, 255, 0.05);
              border-color: rgba(255, 255, 255, 0.2);
              color: #fff;
            }

            &:active {
              transform: translateY(1px);
            }
          }
        }

        code {
          font-family: 'JetBrains Mono', 'Fira Code', Consolas, Monaco, monospace;
          font-size: 14px;
          background: transparent;
          text-shadow: 0 1px rgba(0, 0, 0, 0.3);
          padding: 16px;
          display: block;
          overflow-x: auto;
          line-height: 1.6;
        }
      }

      table {

        tr {
          background-color: var(--var-bg-color);
        }
      }
    }
  }
}

.chat-input {
  padding: 12px 24px 16px;
  background: var(--el-bg-color);
  position: relative;

  &::before {
    content: '';
    position: absolute;
    left: 10%;
    right: 10%;
    top: 0;
    height: 1px;
    background: linear-gradient(90deg,
      rgba(var(--divider-rgb), 0) 0%,
      rgba(var(--divider-rgb), 0.15) 20%,
      rgba(var(--divider-rgb), 0.25) 50%,
      rgba(var(--divider-rgb), 0.15) 80%,
      rgba(var(--divider-rgb), 0) 100%
    );
    z-index: 1;
  }

  .resize-handle {
    position: absolute;
    left: 0;
    right: 0;
    top: 0;
    cursor: row-resize;
    z-index: 2;
    background: transparent;
    transition: background 0.2s ease;

    &:hover {
      background: linear-gradient(180deg,
        rgba(var(--divider-rgb), 0.2) 0%,
        rgba(var(--divider-rgb), 0) 100%
      );
    }

    &::before {
      content: '';
      position: absolute;
      left: 50%;
      top: 50%;
      transform: translate(-50%, -50%);
      width: 48px;
      height: 4px;
      border-radius: 2px;
      background: linear-gradient(90deg,
        rgba(var(--divider-rgb), 0) 0%,
        rgba(var(--divider-rgb), 0.3) 20%,
        rgba(var(--divider-rgb), 0.5) 50%,
        rgba(var(--divider-rgb), 0.3) 80%,
        rgba(var(--divider-rgb), 0) 100%
      );
      opacity: 0;
      transition: opacity 0.2s ease;
    }

    &:hover::before {
      opacity: 1;
    }
  }
}

.quick-settings {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 8px 16px;
  margin: 0;
  //background: var(--el-fill-color-light);
  border-radius: 6px;
  position: relative;

}

.model-selector {
  .current-model {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 6px 12px;
    border-radius: 8px;
    cursor: pointer;
    transition: all 0.3s ease;
    border: 1px solid var(--border-color);
    background: var(--bg-primary);

    &:hover {
      border-color: var(--el-color-primary);
      background: var(--el-color-primary-light-9);
    }

    .model-icon {
      display: flex;
      align-items: center;
      justify-content: center;
      width: 24px;
      height: 24px;
      border-radius: 8px;
      //background: linear-gradient(135deg, #4158D0, #C850C0);
      color: white;

      .el-avatar {
        border-radius: 8px !important;
      }
    }

    .model-name {
      font-size: 14px;
      font-weight: 500;
    }

    .arrow-icon {
      font-size: 12px;
      color: var(--text-secondary);
      transition: transform 0.3s ease;
    }

    &:hover .arrow-icon {
      transform: rotate(180deg);
    }
  }
}

.model-list {
  max-height: 400px;
  overflow-y: auto;
  padding: 8px;

  .el-empty {
    padding: 24px;
  }

  .el-skeleton {
    padding: 16px;
  }
}

.model-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px;
  cursor: pointer;
  border-radius: 6px;
  transition: all 0.3s ease;

  &:hover {
    background: var(--el-color-primary-light-9);
  }

  &.active {
    background: var(--el-color-primary-light-8);
  }

  .model-item-icon {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 32px;
    height: 32px;
    border-radius: 8px;
    overflow: hidden;
    background: var(--el-fill-color-light);
    transition: all 0.3s ease;

    .el-avatar {
      width: 100%;
      height: 100%;
      font-size: 14px;
      background: linear-gradient(135deg, var(--el-color-primary), var(--el-color-primary-light-3));
      color: white;
      font-weight: 500;
      overflow: initial;
      border-radius: 8px;
    }

    &.通用 .el-avatar {
      background: linear-gradient(135deg, #409EFF, #2B5EFF);
    }

    &.对话 .el-avatar {
      background: linear-gradient(135deg, #67C23A, #409EFF);
    }

    &.编程 .el-avatar {
      background: linear-gradient(135deg, #E6A23C, #F56C6C);
    }

    &.创意 .el-avatar {
      background: linear-gradient(135deg, #9C27B0, #E6A23C);
    }

    &.分析 .el-avatar {
      background: linear-gradient(135deg, #F56C6C, #9C27B0);
    }

    &.default .el-avatar {
      background: linear-gradient(135deg, #909399, #606266);
    }
  }

  .model-item-info {
    flex: 1;
    min-width: 0;

    .model-item-name {
      font-size: 14px;
      font-weight: 500;
      margin-bottom: 2px;
    }

    .model-item-desc {
      font-size: 12px;
      color: var(--text-secondary);
      white-space: nowrap;
      overflow: hidden;
      text-overflow: ellipsis;
    }
  }
}

.feature-toggles {
  display: flex;
  gap: 8px;

  .feature-toggle {
    width: 32px;
    height: 32px;
    border-radius: 6px;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition: all 0.3s ease;
    border: 1px solid var(--border-color);
    color: var(--text-secondary);
    background: var(--bg-primary);

    &:hover {
      border-color: var(--el-color-primary);
      color: var(--el-color-primary);
      background: var(--el-color-primary-light-9);
    }

    //&.active {
    //  background: var(--el-color-primary);
    //  border-color: var(--el-color-primary);
    //  color: white;
    //}
  }
}

:deep(.model-popover) {
  padding: 8px !important;

  .el-popper__arrow::before {
    background: var(--bg-primary) !important;
    border-color: var(--border-color) !important;
  }
}

.input-wrapper {
  position: relative;

  .app-file-upload {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    margin-bottom: 8px;

    .file-field {
      .uploaded-file {
        display: flex;
        align-items: center;
        gap: 6px;
        padding: 6px 10px;
        background: rgba(103, 194, 58, 0.06);
        border: 1px solid rgba(103, 194, 58, 0.2);
        border-radius: 8px;
        font-size: 12px;
        color: #67c23a;

        .file-icon { font-size: 14px; }
        .file-name { max-width: 120px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
        .file-size { color: var(--el-text-color-secondary); }
        .remove-file {
          cursor: pointer;
          border-radius: 50%;
          transition: all 0.15s;
          &:hover { background: rgba(103, 194, 58, 0.15); }
        }
      }

      .upload-trigger {
        display: flex;
        align-items: center;
        gap: 6px;
        padding: 6px 10px;
        background: rgba(25, 118, 210, 0.04);
        border: 1px dashed rgba(25, 118, 210, 0.3);
        border-radius: 8px;
        font-size: 12px;
        color: #1976d2;
        cursor: pointer;
        transition: all 0.15s;

        &:hover {
          background: rgba(25, 118, 210, 0.08);
          border-color: #1976d2;
        }

        .upload-hint { color: var(--el-text-color-secondary); }
        .required-mark { color: var(--el-color-danger); margin-left: 2px; }
      }
    }
  }

  .textarea-wrapper {
    position: relative;

    &.is-dragging {
      .editor-div {
        border-color: var(--el-color-primary);
        background: var(--el-color-primary-light-9);
      }
    }

    .multimodal-actions {
      display: flex;
      gap: 4px;
      margin-bottom: 8px;

      .upload-btn {
        width: 32px;
        height: 32px;
        border-radius: 6px;
        display: flex;
        align-items: center;
        justify-content: center;
        cursor: pointer;
        transition: all 0.3s ease;
        border: 1px solid var(--border-color);
        color: var(--text-secondary);
        background: var(--bg-primary);

        &:hover {
          color: var(--el-color-primary);
          border-color: var(--el-color-primary);
          background: var(--el-color-primary-light-9);
          transform: translateY(-1px);
        }

        .el-icon {
          font-size: 16px;
        }
      }
    }

    .drag-overlay {
      position: absolute;
      top: 0;
      left: 0;
      right: 0;
      bottom: 0;
      background: color-mix(in srgb, var(--el-color-primary) 10%, transparent);
      border: 2px dashed var(--el-color-primary);
      border-radius: 8px;
      display: flex;
      flex-direction: column;
      align-items: center;
      justify-content: center;
      gap: 8px;
      z-index: 10;
      pointer-events: none;

      .drag-icon {
        font-size: 32px;
        color: var(--el-color-primary);
      }

      span {
        font-size: 14px;
        color: var(--el-color-primary);
        font-weight: 500;
      }
    }
  }

  .input-area {
    position: relative;
  }

  .editor-div {
    width: 100%;
    min-height: 60px;
    max-height: 360px;
    overflow-y: auto;
    padding: 5px 90px 5px 11px;
    line-height: 1.6;
    font-size: 14px;
    font-family: inherit;
    color: var(--el-text-color-primary);
    background: var(--el-bg-color);
    border: 1px solid var(--el-border-color);
    border-radius: 8px;
    outline: none;
    box-sizing: border-box;
    word-wrap: break-word;
    white-space: pre-wrap;
    overflow-wrap: break-word;
    scrollbar-width: thin;
    scrollbar-color: var(--el-scrollbar-bar-color) transparent;

    &:focus {
      border-color: var(--el-color-primary);
      box-shadow: 0 0 0 2px var(--el-color-primary-light-8);
    }

    &:empty::before {
      content: attr(data-placeholder);
      color: var(--el-text-color-placeholder);
      pointer-events: none;
    }

    :deep(.mention-highlight) {
      color: var(--el-color-primary);
      background: var(--el-color-primary-light-9);
      border-radius: 3px;
      padding: 0 2px;
      font-weight: 500;
    }
  }

  .input-actions {
    position: absolute;
    right: 8px;
    bottom: 8px;

    .el-button {
      transition: all 0.3s ease;

      &:hover {
        transform: translateY(-2px);
      }
    }

    .send-button {
      background: var(--el-color-primary);
      border: none;

      &:hover {
        background: var(--el-color-primary-light-3);
      }
    }
  }
}

.quick-actions {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-left: 12px;
  padding-left: 12px;
  border-left: 1px solid var(--border-color);

  .action-btn {
    width: 32px;
    height: 32px;
    border-radius: 6px;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition: all 0.3s ease;
    border: 1px solid var(--border-color);
    color: var(--text-secondary);
    background: var(--bg-primary);

    &:hover {
      color: var(--el-color-primary);
      border-color: var(--el-color-primary);
      background: var(--el-color-primary-light-9);
      transform: translateY(-2px);
    }

    .el-icon {
      font-size: 16px;
    }
  }
}

// 动画
@keyframes message-fade-in {
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

@keyframes typing {
  0%, 100% {
    transform: translateY(0);
  }
  50% {
    transform: translateY(-4px);
  }
}

@keyframes iconBounce {
  0%, 100% {
    transform: translateY(0);
  }
  50% {
    transform: translateY(-4px);
  }
}

.chat-item-enter-active,
.chat-item-leave-active {
  transition: all 0.3s ease;
}

.chat-item-enter-from,
.chat-item-leave-to {
  opacity: 0;
  transform: translateX(-20px);
}

.message-enter-active,
.message-leave-active {
  transition: all 0.3s ease;
}

.message-enter-from,
.message-leave-to {
  opacity: 0;
  transform: translateY(20px);
}

// 响应式设计
@media screen and (max-width: 768px) {
  .sidebar {
    position: absolute;
    height: 100%;
    z-index: 2;
  }

  .chat-main {
    width: 100%;
  }
}

// 触屏设备（无 hover 能力）：操作按钮常显，保证复制/重新生成可用
@media (hover: none) {
  .message-item .message-actions {
    max-height: 38px;
    margin-top: 6px;
    opacity: 1;
    transform: translateY(0);
  }
}

.bg-patterns-dialog {
  .patterns-grid {
    display: grid;
    grid-template-columns: repeat(2, 1fr);
    gap: 16px;
    padding: 16px;

    .pattern-item {
      height: 80px;
      border-radius: 12px;
      cursor: pointer;
      transition: all 0.3s ease;
      position: relative;
      overflow: hidden;
      border: 2px solid transparent;
      display: flex;
      align-items: flex-end;
      padding: 12px;

      &:hover {
        transform: translateY(-4px);
        box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
      }

      &.active {
        border-color: var(--el-color-primary);
      }

      .pattern-name {
        color: #fff;
        font-size: 14px;
        text-shadow: 0 1px 3px rgba(0, 0, 0, 0.3);
        z-index: 1;
      }

      &.pattern-1 {
        background: linear-gradient(120deg, #84fab0 0%, #8fd3f4 100%);
      }

      &.pattern-2 {
        background: linear-gradient(to right, #fa709a 0%, #fee140 100%);
      }

      &.pattern-3 {
        background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
      }

      &.pattern-4 {
        background: linear-gradient(45deg, #ff9a9e 0%, #fad0c4 99%, #fad0c4 100%);
      }

      &.pattern-5 {
        background: linear-gradient(to top, #a18cd1 0%, #fbc2eb 100%);
      }

      &.pattern-none {
        background: var(--bg-secondary);
        border: 1px dashed var(--border-color);

        .pattern-name {
          color: var(--text-primary);
          text-shadow: none;
        }
      }
    }
  }
}

.chat-settings {
  display: flex;
  align-items: center;
  gap: 12px;

  .user-avatar {
    display: flex;
    align-items: center;
    gap: 4px;
    cursor: pointer;
    padding: 2px;
    border-radius: 50%;
    transition: all 0.3s ease;

    &:hover {
      background: var(--hover-bg);
      transform: translateY(-1px);
    }

    .el-icon--right {
      font-size: 12px;
      color: var(--text-secondary);
      transition: transform 0.3s ease;
    }

    &:hover .el-icon--right {
      transform: rotate(180deg);
    }
  }
}

// 点点加载动画样式，仿微信气泡打字动画，左侧对齐
.dot-loading-indicator {
  display: flex;
  align-items: flex-start;
  margin: 0 0 12px 56px; // 与 assistant 头像左对齐
  min-height: 24px;
}

.dot-typing {
  display: flex;
  align-items: center;
  height: 24px;
}

.dot {
  width: 8px;
  height: 8px;
  margin-right: 4px;
  border-radius: 50%;
  background: var(--el-color-primary);
  opacity: 0.7;
  animation: dot-bounce 1.2s infinite both;
}

.dot:nth-child(2) {
  animation-delay: 0.2s;
}

.dot:nth-child(3) {
  animation-delay: 0.4s;
}

@keyframes dot-bounce {
  0%, 80%, 100% { transform: scale(0.7); opacity: 0.5; }
  40% { transform: scale(1.2); opacity: 1; }
}

.batch-actions {
  padding: 8px;
  display: flex;
  gap: 8px;
  border-bottom: 1px solid var(--border-color);
  background: var(--el-bg-color);
  position: sticky;
  top: 0;
  z-index: 1;
}

.chat-item {
  &.selected {
    background: var(--el-color-primary-light-9);
    border-color: var(--el-color-primary);
  }
}

.batch-toggle {
  width: 32px;
  height: 32px;
  border-radius: 6px;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: all 0.3s ease;
  border: 1px solid var(--border-color);
  color: var(--text-secondary);
  background: var(--bg-primary);

  &:hover {
    color: var(--el-color-primary);
    border-color: var(--el-color-primary);
    background: var(--el-color-primary-light-9);
  }

  &.active {
    background: var(--el-color-primary);
    border-color: var(--el-color-primary);
    color: white;
  }
}

// 批量操作栏美化
.batch-actions-bar {
  position: absolute;
  left: 0;
  bottom: 0;
  width: 100%;
  background: var(--el-bg-color);
  box-shadow: 0 -2px 16px rgba(0,0,0,0.06);
  border-top: 1.5px solid var(--el-border-color-light);
  border-radius: 16px 16px 0 0;
  display: flex;
  justify-content: space-around;
  align-items: center;
  padding: 10px 8px 10px 8px;
  z-index: 10;
  gap: 10px;
  animation: batch-bar-in 0.25s;
}

.batch-btn {
  font-size: 14px;
  min-width: 90px;
  height: 32px;
  box-shadow: 0 2px 8px rgba(0,0,0,0.04);
  transition: all 0.2s;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  border-radius: 16px;
  &.el-button--danger {
    background: linear-gradient(90deg, #f56c6c 60%, #f78989 100%);
    color: #fff;
    border: none;
    &:hover {
      background: linear-gradient(90deg, #f56c6c 80%, #f78989 100%);
      box-shadow: 0 4px 16px rgba(245,108,108,0.15);
      transform: translateY(-2px) scale(1.04);
    }
  }
  &.cancel-btn {
    background: #f4f4f5;
    color: #909399;
    border: none;
    &:hover {
      background: #e4e7ed;
      color: #606266;
      transform: translateY(-2px) scale(1.04);
    }
  }
}

@keyframes batch-bar-in {
  from { opacity: 0; transform: translateY(40px); }
  to { opacity: 1; transform: translateY(0); }
}

.batch-bar-fade-enter-active, .batch-bar-fade-leave-active {
  transition: opacity 0.2s, transform 0.2s;
}
.batch-bar-fade-enter-from, .batch-bar-fade-leave-to {
  opacity: 0;
  transform: translateY(40px);
}

// 移除顶部批量操作栏样式
.batch-actions {
  display: none;
}

// ---- 高级参数设置面板 ----
.settings-tip {
  display: flex;
  align-items: flex-start;
  gap: 6px;
  padding: 10px 12px;
  margin-bottom: 16px;
  font-size: 12px;
  line-height: 1.6;
  color: var(--el-text-color-secondary);
  background: var(--el-fill-color-light);
  border-radius: 8px;

  .settings-tip-icon {
    flex-shrink: 0;
    margin-top: 2px;
  }
}

.param-desc {
  width: 100%;
  margin-top: 6px;
  font-size: 12px;
  line-height: 1.6;
  color: var(--el-text-color-secondary);
}

// 最大Token数输入行：输入框 + K 单位徽标
.token-input-row {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
}

.token-k-badge {
  flex-shrink: 0;
  min-width: 52px;
  padding: 2px 10px;
  font-size: 13px;
  font-weight: 600;
  text-align: center;
  color: var(--el-color-primary);
  background: var(--el-color-primary-light-9);
  border: 1px solid var(--el-color-primary-light-7);
  border-radius: 999px;
}

/* ---------- 生图模式 ---------- */
.model-mode-badge {
  --model-badge-text: color-mix(in srgb, var(--el-color-primary) 62%, #0a0a0a);
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  height: 18px;
  padding: 0 6px;
  margin-left: 6px;
  font-size: 11px;
  font-weight: 600;
  line-height: 1;
  white-space: nowrap;
  color: var(--model-badge-text);
  background: color-mix(in srgb, var(--el-color-primary) 12%, transparent);
  border: 1px solid color-mix(in srgb, var(--el-color-primary) 30%, transparent);
  border-radius: 999px;

  html.dark & {
    --model-badge-text: var(--el-color-primary);
  }

  .dark-theme & {
    --model-badge-text: var(--el-color-primary);
  }
}

.image-toolbar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px 16px;
  padding: 4px 16px 8px;

  .image-toolbar-main {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 8px;
    min-width: 0;
  }

  .image-ratio-label {
    flex-shrink: 0;
    font-size: 12px;
    /* 亮色下 secondary(#909399) 小字号对比度不足，用 regular */
    color: var(--el-text-color-regular);
  }

  .ratio-segmented {
    max-width: 100%;
  }

  .ratio-segmented :deep(.el-segmented__item-label) {
    padding: 0 9px;
    font-size: 12px;
  }

  .image-toolbar-actions {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 10px;
    margin-left: auto;
  }

  .optimize-btn {
    border-radius: 999px;
  }

  .image-quota {
    flex-shrink: 0;
    font-size: 12px;
    color: var(--el-text-color-regular);
    white-space: nowrap;
  }
}

.optimize-chip-row {
  display: flex;
  margin-bottom: 8px;
}

.optimize-chip {
  --optimize-chip-text: color-mix(in srgb, var(--el-color-primary) 62%, #0a0a0a);
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 10px;
  font-size: 12px;
  line-height: 1.4;
  color: var(--optimize-chip-text);
  background: color-mix(in srgb, var(--el-color-primary) 10%, transparent);
  border: 1px solid color-mix(in srgb, var(--el-color-primary) 28%, transparent);
  border-radius: 999px;
  cursor: pointer;
  transition: background-color 0.2s ease, border-color 0.2s ease;

  &:hover {
    background: color-mix(in srgb, var(--el-color-primary) 16%, transparent);
    border-color: color-mix(in srgb, var(--el-color-primary) 46%, transparent);
  }

  &:focus-visible {
    outline: 2px solid var(--el-color-primary);
    outline-offset: 1px;
  }

  html.dark & {
    --optimize-chip-text: var(--el-color-primary);
  }

  .dark-theme & {
    --optimize-chip-text: var(--el-color-primary);
  }
}

.message-ratio-tag {
  --ratio-tag-text: color-mix(in srgb, var(--el-color-primary) 62%, #0a0a0a);
  display: inline-flex;
  align-items: center;
  align-self: flex-start;
  margin-bottom: 8px;
  padding: 1px 8px;
  font-size: 11px;
  line-height: 18px;
  color: var(--ratio-tag-text);
  background: color-mix(in srgb, var(--el-color-primary) 10%, transparent);
  border: 1px solid color-mix(in srgb, var(--el-color-primary) 26%, transparent);
  border-radius: 999px;

  html.dark & {
    --ratio-tag-text: var(--el-color-primary);
  }

  .dark-theme & {
    --ratio-tag-text: var(--el-color-primary);
  }
}

.generated-image-block {
  display: flex;
  flex-direction: column;
  gap: 10px;
  max-width: 100%;
  margin-top: 2px;
}

.generated-image-item {
  display: flex;
  flex-direction: column;
  gap: 4px;
  max-width: 100%;
}

.generated-image-card {
  position: relative;
  max-width: 100%;
  box-sizing: border-box;
  overflow: hidden;
  background: var(--el-fill-color-light);
  border: 1px solid var(--el-border-color-light);
  border-radius: 12px;
}

.generated-image-button {
  position: absolute;
  inset: 0;
  display: block;
  width: 100%;
  height: 100%;
  padding: 0;
  margin: 0;
  background: transparent;
  border: 0;
  cursor: zoom-in;

  img {
    display: block;
    width: 100%;
    height: 100%;
    /* 等比完整展示，不裁切 */
    object-fit: contain;
  }

  &:focus-visible {
    outline: 2px solid var(--el-color-primary);
    outline-offset: -2px;
  }
}

.generated-image-missing {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  height: 100%;
  padding: 16px;
  font-size: 13px;
  color: var(--el-text-color-regular);
  text-align: center;
}

.generated-image-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 2px 4px;

  .el-button {
    height: 28px;
    padding: 2px 8px;
    font-size: 12px;
    color: var(--el-text-color-regular);

    &:hover {
      color: var(--el-color-primary);
      background: var(--el-fill-color-light);
    }
  }
}

.image-generating-card {
  position: relative;
  max-width: 100%;
  box-sizing: border-box;
  overflow: hidden;
  background: var(--el-fill-color-light);
  border: 1px solid var(--el-border-color-light);
  border-radius: 12px;
}

.image-skeleton {
  position: absolute;
  inset: 0;
  background:
    linear-gradient(135deg,
      color-mix(in srgb, var(--el-color-primary) 6%, var(--el-fill-color-light)) 0%,
      var(--el-fill-color-light) 55%,
      color-mix(in srgb, var(--el-color-primary) 10%, var(--el-fill-color-light)) 100%);
}

.image-skeleton-shimmer {
  position: absolute;
  inset: 0;
  background: linear-gradient(100deg,
    transparent 20%,
    color-mix(in srgb, var(--el-color-primary) 16%, transparent) 50%,
    transparent 80%);
  transform: translateX(-100%);
  animation: image-shimmer 1.6s ease-in-out infinite;
}

/* 后台标签页暂停微光动画，避免持续耗电 */
.page-hidden .image-skeleton-shimmer {
  animation-play-state: paused;
}

.image-generating-overlay {
  position: absolute;
  inset: 0;
  z-index: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 8px;
  box-sizing: border-box;
  padding: 16px;
  text-align: center;
}

.image-generating-title {
  font-size: 14px;
  font-weight: 500;
  color: var(--el-text-color-regular);
}

.image-generating-meta {
  font-size: 12px;
  color: var(--el-text-color-secondary);
  font-variant-numeric: tabular-nums;
}

.image-stop-btn {
  margin-top: 2px;
  color: var(--el-text-color-regular) !important;

  &:hover {
    color: var(--el-color-primary) !important;
  }
}

.image-failed-card {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 8px;
  max-width: 100%;
  box-sizing: border-box;
  padding: 14px 16px;
  background: color-mix(in srgb, var(--el-color-danger) 7%, var(--el-bg-color));
  border: 1px solid color-mix(in srgb, var(--el-color-danger) 28%, var(--el-border-color-light));
  border-radius: 12px;
}

.image-failed-icon {
  display: flex;
  font-size: 18px;
  color: var(--el-color-danger);
}

.image-failed-text {
  display: -webkit-box;
  width: 100%;
  overflow: hidden;
  font-size: 13px;
  line-height: 1.6;
  color: var(--el-text-color-regular);
  word-break: break-word;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 3;
}

.image-retry-btn {
  margin-top: 2px;
}

html.dark .generated-image-card,
html.dark .image-generating-card,
.dark-theme .generated-image-card,
.dark-theme .image-generating-card {
  border-color: var(--el-border-color);
}

html.dark .image-skeleton-shimmer,
.dark-theme .image-skeleton-shimmer {
  background: linear-gradient(100deg,
    transparent 20%,
    color-mix(in srgb, var(--el-color-primary) 22%, transparent) 50%,
    transparent 80%);
}

@keyframes image-shimmer {
  0% {
    transform: translateX(-100%);
  }
  100% {
    transform: translateX(100%);
  }
}

@media (prefers-reduced-motion: reduce) {
  .image-skeleton-shimmer {
    animation: none;
  }
}

@media screen and (max-width: 768px) {
  .image-toolbar {
    gap: 8px;
    padding: 2px 12px 8px;

    .image-toolbar-actions {
      width: 100%;
      justify-content: space-between;
      margin-left: 0;
    }
  }

  .generated-image-card,
  .image-generating-card {
    border-radius: 10px;
  }

  .generated-image-actions {
    gap: 2px;

    .el-button {
      padding: 2px 6px;
    }
  }
}

@media screen and (max-width: 390px) {
  .image-toolbar {
    .image-toolbar-main {
      width: 100%;
    }

    .ratio-segmented :deep(.el-segmented__item-label) {
      padding: 0 7px;
    }
  }
}

/* ==================================================================
   生图视觉升级（2026-11-18）
   设计语言：柔和渐变 + 玻璃质感 + 轻量微动效
   ================================================================== */
$ai-gradient: linear-gradient(135deg, var(--el-color-primary) 0%, #7c5cff 58%, #22d3ee 120%);
$ai-gradient-soft: linear-gradient(135deg,
  color-mix(in srgb, var(--el-color-primary) 12%, var(--el-bg-color)) 0%,
  color-mix(in srgb, #7c5cff 10%, var(--el-bg-color)) 100%);

.chat-main.is-image-mode {
  background:
    radial-gradient(900px 460px at 86% -14%, color-mix(in srgb, var(--el-color-primary) 10%, transparent), transparent 64%),
    radial-gradient(680px 420px at -10% 110%, color-mix(in srgb, #7c5cff 8%, transparent), transparent 66%),
    var(--bg-primary, var(--el-bg-color));
}

/* ---------- 头部模式标识 ---------- */
.chat-header .chat-title {
  min-width: 0;
  gap: 10px;
}

.chat-title-text {
  min-width: 0;
  max-width: min(64ch, 66vw);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.chat-mode-pill {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  flex-shrink: 0;
  height: 22px;
  padding: 0 9px;
  border-radius: 999px;
  font-size: 11px;
  font-weight: 600;
  letter-spacing: .02em;
  color: #fff;
  background: $ai-gradient;
  box-shadow: 0 6px 16px -8px color-mix(in srgb, var(--el-color-primary) 80%, transparent);

  .el-icon {
    font-size: 12px;
  }
}

/* ---------- 模型选择器 ---------- */
.model-selector .current-model {
  padding: 5px 12px 5px 6px;
  border-radius: 999px;
  border: 1px solid color-mix(in srgb, var(--el-color-primary) 14%, var(--el-border-color-light));
  background: color-mix(in srgb, var(--el-bg-color) 86%, transparent);
  box-shadow: 0 6px 18px -14px rgba(15, 23, 42, .45);
  transition: border-color .2s ease, box-shadow .2s ease, transform .2s ease;

  &:hover {
    transform: translateY(-1px);
    border-color: color-mix(in srgb, var(--el-color-primary) 38%, transparent);
    background: color-mix(in srgb, var(--el-color-primary) 6%, var(--el-bg-color));
  }

  &.is-image {
    border-color: color-mix(in srgb, var(--el-color-primary) 34%, transparent);
    background: $ai-gradient-soft;
    box-shadow: 0 10px 26px -16px color-mix(in srgb, var(--el-color-primary) 60%, transparent);
  }

  .model-icon {
    width: 26px;
    height: 26px;
    border-radius: 50%;
    background: $ai-gradient;
    box-shadow: 0 4px 10px -6px color-mix(in srgb, var(--el-color-primary) 80%, transparent);

    .el-avatar {
      border-radius: 50% !important;
      font-weight: 600;
    }
  }

  .model-name {
    max-width: 220px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .model-mode-badge {
    margin-left: 0;
    color: #fff;
    background: $ai-gradient;
    border-color: transparent;
    box-shadow: 0 3px 8px -4px color-mix(in srgb, var(--el-color-primary) 80%, transparent);
  }
}

.model-list {
  padding: 10px 8px;
}

.model-section-label {
  display: flex;
  align-items: center;
  gap: 5px;
  padding: 8px 10px 5px;
  font-size: 11px;
  font-weight: 600;
  letter-spacing: .06em;
  color: var(--el-text-color-secondary);

  .el-icon {
    font-size: 12px;
    color: var(--el-color-primary);
  }
}

.model-item {
  border-radius: 12px;
  padding: 10px;

  &.model-item-image {
    background: linear-gradient(135deg,
      color-mix(in srgb, var(--el-color-primary) 7%, transparent),
      transparent 72%);

    &:hover {
      background: linear-gradient(135deg,
        color-mix(in srgb, var(--el-color-primary) 12%, transparent),
        color-mix(in srgb, #7c5cff 7%, transparent));
    }

    &.active {
      background: linear-gradient(135deg,
        color-mix(in srgb, var(--el-color-primary) 16%, transparent),
        color-mix(in srgb, #7c5cff 10%, transparent));
    }
  }

  .model-item-icon.image-icon .el-avatar {
    background: $ai-gradient;
    box-shadow: 0 5px 12px -6px color-mix(in srgb, var(--el-color-primary) 80%, transparent);
  }

  .model-mode-badge {
    color: #fff;
    background: $ai-gradient;
    border-color: transparent;
    box-shadow: 0 3px 8px -4px color-mix(in srgb, var(--el-color-primary) 80%, transparent);
  }
}

/* ---------- 生图工具栏 ---------- */
.chat-input.is-image-mode {
  background:
    linear-gradient(180deg, transparent 0%, color-mix(in srgb, var(--el-color-primary) 3%, var(--el-bg-color)) 46%),
    var(--el-bg-color);

  .quick-settings {
    padding: 6px 16px 4px;
  }
}

.chat-input.is-image-mode .image-toolbar {
  margin: 0 16px 10px;
  padding: 8px 12px;
  border-radius: 14px;
  border: 1px solid color-mix(in srgb, var(--el-color-primary) 12%, var(--el-border-color-lighter));
  background: color-mix(in srgb, var(--el-bg-color) 74%, transparent);
  box-shadow: 0 12px 32px -26px color-mix(in srgb, var(--el-color-primary) 55%, rgba(15, 23, 42, .35));
}

.ratio-picker {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}

.ratio-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 30px;
  padding: 0 10px;
  border-radius: 9px;
  border: 1px solid color-mix(in srgb, var(--el-color-primary) 12%, var(--el-border-color-lighter));
  background: color-mix(in srgb, var(--el-bg-color) 82%, transparent);
  color: var(--el-text-color-regular);
  font-size: 12px;
  font-weight: 500;
  cursor: pointer;
  transition: transform .18s ease, border-color .18s ease, background .18s ease, box-shadow .18s ease;

  .ratio-glyph {
    display: block;
    width: auto;
    height: 12px;
    border: 1.5px solid currentColor;
    border-radius: 3px;
    opacity: .72;
    transition: opacity .18s ease, border-color .18s ease;
  }

  &:hover {
    transform: translateY(-1px);
    border-color: color-mix(in srgb, var(--el-color-primary) 42%, transparent);
    color: var(--el-color-primary);
  }

  &.active {
    color: #fff;
    border-color: transparent;
    background: $ai-gradient;
    box-shadow: 0 7px 18px -10px color-mix(in srgb, var(--el-color-primary) 90%, transparent);

    .ratio-glyph {
      opacity: 1;
      border-color: #fff;
    }
  }
}

.image-toolbar .optimize-btn.el-button {
  height: 30px;
  padding: 0 12px;
  border-radius: 999px;
  border: 1px solid color-mix(in srgb, var(--el-color-primary) 26%, transparent);
  background: $ai-gradient-soft;
  color: color-mix(in srgb, var(--el-color-primary) 76%, var(--el-text-color-primary));
  font-weight: 600;
  box-shadow: 0 6px 16px -12px color-mix(in srgb, var(--el-color-primary) 60%, transparent);
  transition: transform .18s ease, box-shadow .18s ease, border-color .18s ease;

  .el-icon {
    color: var(--el-color-primary);
    transition: transform .3s ease;
  }

  &:hover:not(.is-disabled) {
    transform: translateY(-1px);
    border-color: color-mix(in srgb, var(--el-color-primary) 48%, transparent);
    box-shadow: 0 10px 22px -12px color-mix(in srgb, var(--el-color-primary) 70%, transparent);

    .el-icon {
      transform: rotate(-12deg) scale(1.08);
    }
  }
}

.image-toolbar .image-quota {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 26px;
  padding: 0 10px;
  border-radius: 999px;
  border: 1px solid color-mix(in srgb, var(--el-color-primary) 14%, transparent);
  background: color-mix(in srgb, var(--el-color-primary) 7%, transparent);
  color: color-mix(in srgb, var(--el-color-primary) 72%, var(--el-text-color-regular));
  font-size: 11.5px;

  &::before {
    content: '';
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: currentColor;
    box-shadow: 0 0 0 3px color-mix(in srgb, var(--el-color-primary) 12%, transparent);
  }
}

/* ---------- 输入区（生图模式） ---------- */
.chat-input.is-image-mode .textarea-wrapper {
  border-radius: 18px;
  border: 1px solid color-mix(in srgb, var(--el-color-primary) 18%, var(--el-border-color-light));
  background: color-mix(in srgb, var(--el-bg-color) 88%, transparent);
  box-shadow:
    0 18px 44px -32px color-mix(in srgb, var(--el-color-primary) 70%, transparent),
    inset 0 1px 0 rgba(255, 255, 255, .45);
  transition: border-color .2s ease, box-shadow .2s ease;

  &:focus-within {
    border-color: color-mix(in srgb, var(--el-color-primary) 46%, transparent);
    box-shadow:
      0 20px 48px -30px color-mix(in srgb, var(--el-color-primary) 80%, transparent),
      inset 0 1px 0 rgba(255, 255, 255, .5);
  }
}

.chat-input.is-image-mode .editor-div {
  min-height: 52px;
  font-size: 15px;
}

.chat-input.is-image-mode .send-button.el-button {
  width: 36px;
  height: 36px;
  border: none;
  background: $ai-gradient;
  box-shadow: 0 10px 24px -12px color-mix(in srgb, var(--el-color-primary) 90%, transparent);
  transition: transform .18s ease, box-shadow .18s ease;

  &:hover {
    transform: translateY(-1px) scale(1.04);
    box-shadow: 0 14px 28px -12px color-mix(in srgb, var(--el-color-primary) 95%, transparent);
  }
}

/* ---------- 生图空状态 / 灵感 ---------- */
.image-hero {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 8px;
  width: 100%;
  padding: clamp(32px, 11vh, 110px) 12px 24px;
  text-align: center;
  animation: image-hero-in .45s ease both;
}

.image-hero-orb {
  position: relative;
  display: grid;
  place-items: center;
  width: 58px;
  height: 58px;
  margin-bottom: 6px;
  border-radius: 20px;
  color: #fff;
  font-size: 25px;
  background: $ai-gradient;
  box-shadow: 0 20px 44px -18px color-mix(in srgb, var(--el-color-primary) 85%, transparent);

  .el-icon {
    position: relative;
    z-index: 1;
    animation: image-orb-float 4.5s ease-in-out infinite;
  }
}

.image-hero-orb-ring {
  position: absolute;
  inset: -8px;
  border-radius: 26px;
  border: 1px solid color-mix(in srgb, var(--el-color-primary) 28%, transparent);
  animation: image-ring-breathe 4s ease-in-out infinite;
}

.image-hero-title {
  margin: 0;
  font-size: 24px;
  font-weight: 700;
  letter-spacing: -.02em;
  background: $ai-gradient;
  -webkit-background-clip: text;
  background-clip: text;
  color: transparent;
}

.image-hero-subtitle {
  margin: 0 0 12px;
  font-size: 13px;
  color: var(--el-text-color-secondary);
}

.image-idea-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
  width: min(100%, 560px);
}

.image-idea-card {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  min-width: 0;
  padding: 12px;
  text-align: left;
  border-radius: 14px;
  border: 1px solid color-mix(in srgb, var(--el-color-primary) 10%, var(--el-border-color-lighter));
  background: color-mix(in srgb, var(--el-bg-color) 80%, transparent);
  cursor: pointer;
  transition: transform .2s ease, border-color .2s ease, box-shadow .2s ease, background .2s ease;

  &:hover {
    transform: translateY(-2px);
    border-color: color-mix(in srgb, var(--el-color-primary) 34%, transparent);
    background: color-mix(in srgb, var(--el-color-primary) 5%, var(--el-bg-color));
    box-shadow: 0 16px 34px -24px color-mix(in srgb, var(--el-color-primary) 60%, rgba(15, 23, 42, .3));
  }
}

.image-idea-icon {
  display: grid;
  place-items: center;
  flex-shrink: 0;
  width: 32px;
  height: 32px;
  border-radius: 10px;
  color: #fff;
  font-size: 16px;
  box-shadow: 0 6px 14px -8px rgba(15, 23, 42, .45);
}

.image-idea-card.tone-violet .image-idea-icon {
  background: linear-gradient(135deg, #6366f1, #a855f7);
}

.image-idea-card.tone-amber .image-idea-icon {
  background: linear-gradient(135deg, #f59e0b, #f472b6);
}

.image-idea-card.tone-cyan .image-idea-icon {
  background: linear-gradient(135deg, #0891b2, #22d3ee);
}

.image-idea-card.tone-pink .image-idea-icon {
  background: linear-gradient(135deg, #db2777, #f97316);
}

.image-idea-info {
  display: flex;
  flex-direction: column;
  gap: 2px;
  min-width: 0;
}

.image-idea-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.image-idea-text {
  display: -webkit-box;
  overflow: hidden;
  font-size: 11.5px;
  line-height: 1.45;
  color: var(--el-text-color-secondary);
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
}

/* ---------- 生成中占位卡 ---------- */
.image-generating-card {
  position: relative;
  overflow: hidden;
  border-radius: 20px;
  border: 1px solid color-mix(in srgb, var(--el-color-primary) 22%, transparent);
  background: linear-gradient(145deg,
    color-mix(in srgb, var(--el-color-primary) 12%, var(--el-bg-color)) 0%,
    color-mix(in srgb, #7c5cff 10%, var(--el-bg-color)) 52%,
    var(--el-bg-color) 100%);
  box-shadow:
    0 26px 64px -36px color-mix(in srgb, var(--el-color-primary) 75%, transparent),
    inset 0 1px 0 rgba(255, 255, 255, .35);
}

.image-aurora {
  position: absolute;
  inset: -22%;
  filter: blur(38px);
  opacity: .55;
  pointer-events: none;
}

.aurora-blob {
  position: absolute;
  width: 46%;
  aspect-ratio: 1;
  border-radius: 50%;
  background: radial-gradient(circle, color-mix(in srgb, var(--el-color-primary) 62%, transparent), transparent 70%);
  animation: image-aurora-drift 9s ease-in-out infinite alternate;
}

.aurora-blob.blob-a {
  top: -6%;
  left: -8%;
}

.aurora-blob.blob-b {
  right: -6%;
  bottom: -12%;
  background: radial-gradient(circle, color-mix(in srgb, #7c5cff 52%, transparent), transparent 70%);
  animation-delay: -3s;
}

.aurora-blob.blob-c {
  top: 30%;
  right: 18%;
  width: 34%;
  background: radial-gradient(circle, color-mix(in srgb, #22d3ee 42%, transparent), transparent 70%);
  animation-delay: -6s;
}

.image-generating-card .image-skeleton {
  background: color-mix(in srgb, var(--el-bg-color) 34%, transparent);
}

.image-generating-overlay {
  position: absolute;
  inset: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 8px;
  padding: 20px;
  text-align: center;
}

.image-generating-orb {
  display: grid;
  place-items: center;
  width: 46px;
  height: 46px;
  border-radius: 16px;
  color: #fff;
  font-size: 21px;
  background: $ai-gradient;
  box-shadow: 0 14px 30px -14px color-mix(in srgb, var(--el-color-primary) 90%, transparent);
  animation: image-orb-pulse 2.6s ease-in-out infinite;
}

.image-generating-title {
  display: inline-flex;
  align-items: center;
  gap: 2px;
  font-size: 14px;
  font-weight: 600;
  letter-spacing: .01em;
  color: var(--el-text-color-primary);
}

.generating-dots {
  display: inline-flex;
  gap: 3px;
  margin-left: 2px;

  i {
    width: 4px;
    height: 4px;
    border-radius: 50%;
    background: currentColor;
    opacity: .5;
    animation: image-dot-bounce 1.2s ease-in-out infinite;

    &:nth-child(2) {
      animation-delay: .15s;
    }

    &:nth-child(3) {
      animation-delay: .3s;
    }
  }
}

.image-generating-meta {
  padding: 2px 9px;
  border-radius: 999px;
  border: 1px solid color-mix(in srgb, var(--el-color-primary) 10%, transparent);
  background: color-mix(in srgb, var(--el-bg-color) 58%, transparent);
  color: var(--el-text-color-secondary);
  font-size: 11.5px;
}

.image-stop-btn {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  height: 28px;
  margin-top: 2px;
  padding: 0 12px;
  border-radius: 999px;
  border: 1px solid color-mix(in srgb, var(--el-color-primary) 22%, transparent);
  background: color-mix(in srgb, var(--el-bg-color) 72%, transparent);
  color: var(--el-text-color-regular);
  font-size: 12px;
  cursor: pointer;
  transition: color .18s ease, border-color .18s ease, background .18s ease;

  &:hover {
    color: var(--el-color-danger);
    border-color: color-mix(in srgb, var(--el-color-danger) 38%, transparent);
    background: color-mix(in srgb, var(--el-color-danger) 7%, var(--el-bg-color));
  }
}

/* ---------- 失败卡 ---------- */
.image-failed-card {
  position: relative;
  overflow: hidden;
  gap: 8px;
  padding: 16px 18px;
  border-radius: 16px;
  border: 1px solid color-mix(in srgb, var(--el-color-danger) 24%, transparent);
  background: linear-gradient(135deg,
    color-mix(in srgb, var(--el-color-danger) 6%, var(--el-bg-color)),
    var(--el-bg-color));
  box-shadow: 0 16px 36px -30px rgba(15, 23, 42, .4);
}

.image-failed-glow {
  position: absolute;
  top: -60px;
  right: -40px;
  width: 150px;
  height: 150px;
  border-radius: 50%;
  background: radial-gradient(circle, color-mix(in srgb, var(--el-color-danger) 20%, transparent), transparent 70%);
  filter: blur(10px);
  pointer-events: none;
}

.image-retry-btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 30px;
  padding: 0 14px;
  border-radius: 999px;
  border: 1px solid color-mix(in srgb, var(--el-color-primary) 30%, transparent);
  background: color-mix(in srgb, var(--el-color-primary) 8%, var(--el-bg-color));
  color: var(--el-color-primary);
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
  transition: transform .18s ease, background .18s ease, box-shadow .18s ease;

  &:hover:not(:disabled) {
    transform: translateY(-1px);
    background: color-mix(in srgb, var(--el-color-primary) 13%, var(--el-bg-color));
    box-shadow: 0 8px 18px -12px color-mix(in srgb, var(--el-color-primary) 70%, transparent);
  }

  &:disabled {
    opacity: .5;
    cursor: not-allowed;
  }
}

/* ---------- 生成结果卡 ---------- */
.message-main.has-image-result .message-content {
  padding: 0;
  border: none;
  border-radius: 0;
  background: transparent;
  box-shadow: none;

  &:hover {
    box-shadow: none;
  }
}

.generated-image-block {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.generated-image-item {
  display: flex;
  flex-direction: column;
  gap: 9px;
}

.generated-image-card {
  position: relative;
  overflow: hidden;
  border-radius: 20px;
  border: 1px solid color-mix(in srgb, var(--el-color-primary) 12%, var(--el-border-color-lighter));
  background: var(--el-fill-color-light);
  box-shadow:
    0 18px 44px -28px rgba(15, 23, 42, .45),
    0 2px 8px -2px rgba(15, 23, 42, .10);
  transition: transform .25s ease, box-shadow .25s ease, border-color .25s ease;

  &:hover {
    transform: translateY(-3px);
    border-color: color-mix(in srgb, var(--el-color-primary) 30%, transparent);
    box-shadow: 0 30px 64px -34px color-mix(in srgb, var(--el-color-primary) 45%, rgba(15, 23, 42, .35));
  }
}

.generated-image-button {
  position: absolute;
  inset: 0;
  display: block;
  width: 100%;
  height: 100%;
  padding: 0;
  border: 0;
  background: transparent;
  cursor: zoom-in;
}

.generated-image-card img {
  display: block;
  width: 100%;
  height: 100%;
  object-fit: cover;
  opacity: 0;
  transform: scale(1.03);
  filter: blur(6px);
  transition:
    opacity .45s ease,
    transform .65s cubic-bezier(.2, .7, .2, 1),
    filter .45s ease;

  &.is-loaded {
    opacity: 1;
    transform: scale(1);
    filter: blur(0);
  }
}

.image-card-overlay {
  position: absolute;
  inset: 0;
  opacity: 0;
  background: linear-gradient(180deg,
    rgba(8, 12, 24, .12) 0%,
    transparent 34%,
    rgba(8, 12, 24, .52) 100%);
  transition: opacity .22s ease;
}

.generated-image-button:hover .image-card-overlay,
.generated-image-button:focus-visible .image-card-overlay {
  opacity: 1;
}

.image-card-hint {
  position: absolute;
  top: 50%;
  left: 50%;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 8px 14px;
  border-radius: 999px;
  border: 1px solid rgba(255, 255, 255, .24);
  background: rgba(15, 23, 42, .52);
  color: #fff;
  font-size: 12px;
  font-weight: 500;
  backdrop-filter: blur(10px);
  opacity: 0;
  transform: translate(-50%, -46%);
  transition: opacity .2s ease, transform .2s ease;
}

.generated-image-button:hover .image-card-hint,
.generated-image-button:focus-visible .image-card-hint {
  opacity: 1;
  transform: translate(-50%, -50%);
}

.image-card-ratio {
  position: absolute;
  left: 12px;
  bottom: 12px;
  padding: 3px 9px;
  border-radius: 999px;
  border: 1px solid rgba(255, 255, 255, .18);
  background: rgba(15, 23, 42, .46);
  color: #fff;
  font-size: 11px;
  font-weight: 500;
  backdrop-filter: blur(8px);
}

.generated-image-meta {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  padding: 0 2px;
}

.image-meta-chip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  height: 22px;
  padding: 0 8px;
  border-radius: 999px;
  border: 1px solid var(--el-border-color-lighter);
  background: color-mix(in srgb, var(--el-bg-color) 72%, transparent);
  color: var(--el-text-color-secondary);
  font-size: 11px;

  .el-icon {
    font-size: 12px;
  }
}

.image-meta-model {
  border-color: color-mix(in srgb, var(--el-color-primary) 16%, transparent);
  background: color-mix(in srgb, var(--el-color-primary) 7%, transparent);
  color: color-mix(in srgb, var(--el-color-primary) 72%, var(--el-text-color-primary));
}

.image-meta-prompt {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  font-size: 11.5px;
  color: var(--el-text-color-secondary);
  text-overflow: ellipsis;
  white-space: nowrap;
}

.generated-image-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}

.image-action-btn {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  height: 30px;
  padding: 0 11px;
  border-radius: 999px;
  border: 1px solid color-mix(in srgb, var(--el-color-primary) 10%, var(--el-border-color-lighter));
  background: color-mix(in srgb, var(--el-bg-color) 78%, transparent);
  color: var(--el-text-color-regular);
  font-size: 12px;
  cursor: pointer;
  transition: transform .18s ease, color .18s ease, border-color .18s ease, background .18s ease, box-shadow .18s ease;

  .el-icon {
    font-size: 13px;
  }

  &:hover:not(:disabled) {
    transform: translateY(-1px);
    color: var(--el-color-primary);
    border-color: color-mix(in srgb, var(--el-color-primary) 38%, transparent);
    background: color-mix(in srgb, var(--el-color-primary) 8%, var(--el-bg-color));
  }

  &:disabled {
    opacity: .45;
    cursor: not-allowed;
  }
}

.image-action-primary {
  color: #fff;
  border-color: transparent;
  background: $ai-gradient;
  box-shadow: 0 9px 20px -12px color-mix(in srgb, var(--el-color-primary) 90%, transparent);

  &:hover:not(:disabled) {
    color: #fff;
    border-color: transparent;
    background: $ai-gradient;
    box-shadow: 0 14px 26px -12px color-mix(in srgb, var(--el-color-primary) 95%, transparent);
  }
}

.image-action-ghost {
  border-color: transparent;
  background: transparent;
  color: var(--el-text-color-secondary);

  &:hover:not(:disabled) {
    background: var(--el-fill-color-light);
    border-color: transparent;
    color: var(--el-color-primary);
  }
}

.is-spinning {
  animation: image-spin 1s linear infinite;
}

/* 用户气泡上的比例标签 */
.message-ratio-tag {
  display: inline-flex;
  align-items: center;
  height: 18px;
  padding: 0 7px;
  border-radius: 999px;
  border: 1px solid color-mix(in srgb, var(--el-color-primary) 20%, transparent);
  background: color-mix(in srgb, var(--el-color-primary) 10%, transparent);
  color: color-mix(in srgb, var(--el-color-primary) 74%, var(--el-text-color-primary));
  font-size: 10px;
  font-weight: 600;
  letter-spacing: .02em;
}

/* ---------- 暗色适配 ---------- */
html.dark .chat-main.is-image-mode,
.dark-theme .chat-main.is-image-mode {
  background:
    radial-gradient(900px 460px at 86% -14%, color-mix(in srgb, var(--el-color-primary) 16%, transparent), transparent 64%),
    radial-gradient(680px 420px at -10% 110%, color-mix(in srgb, #7c5cff 14%, transparent), transparent 66%),
    var(--bg-primary, var(--el-bg-color));
}

html.dark .chat-input.is-image-mode .image-toolbar,
.dark-theme .chat-input.is-image-mode .image-toolbar {
  background: color-mix(in srgb, var(--el-bg-color) 78%, transparent);
  border-color: color-mix(in srgb, var(--el-color-primary) 20%, transparent);
}

html.dark .chat-input.is-image-mode .textarea-wrapper,
.dark-theme .chat-input.is-image-mode .textarea-wrapper {
  background: color-mix(in srgb, var(--el-bg-color) 92%, transparent);
  border-color: color-mix(in srgb, var(--el-color-primary) 24%, transparent);
  box-shadow:
    0 20px 50px -30px rgba(0, 0, 0, .8),
    inset 0 1px 0 rgba(255, 255, 255, .06);
}

html.dark .ratio-chip:not(.active),
.dark-theme .ratio-chip:not(.active) {
  background: color-mix(in srgb, var(--el-bg-color) 70%, transparent);
}

html.dark .image-idea-card,
.dark-theme .image-idea-card {
  background: color-mix(in srgb, var(--el-bg-color) 76%, transparent);
}

html.dark .image-failed-card,
.dark-theme .image-failed-card {
  background: linear-gradient(135deg,
    color-mix(in srgb, var(--el-color-danger) 12%, var(--el-bg-color)),
    var(--el-bg-color));
}

html.dark .generated-image-card,
.dark-theme .generated-image-card {
  border-color: color-mix(in srgb, var(--el-color-primary) 18%, transparent);
  box-shadow:
    0 22px 52px -30px rgba(0, 0, 0, .85),
    0 2px 10px -2px rgba(0, 0, 0, .5);
}

html.dark .image-meta-chip:not(.image-meta-model),
.dark-theme .image-meta-chip:not(.image-meta-model) {
  background: color-mix(in srgb, var(--el-bg-color) 82%, transparent);
  border-color: color-mix(in srgb, var(--el-text-color-primary) 12%, transparent);
}

html.dark .image-action-btn:not(.image-action-primary):not(.image-action-ghost),
.dark-theme .image-action-btn:not(.image-action-primary):not(.image-action-ghost) {
  background: color-mix(in srgb, var(--el-bg-color) 84%, transparent);
}

html.dark .image-generating-card,
.dark-theme .image-generating-card {
  border-color: color-mix(in srgb, var(--el-color-primary) 30%, transparent);
}

/* ---------- 动效 ---------- */
@keyframes image-hero-in {
  from {
    opacity: 0;
    transform: translateY(10px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

@keyframes image-orb-float {
  0%, 100% {
    transform: translateY(0) rotate(-3deg);
  }
  50% {
    transform: translateY(-4px) rotate(3deg);
  }
}

@keyframes image-ring-breathe {
  0%, 100% {
    opacity: .35;
    transform: scale(1);
  }
  50% {
    opacity: .75;
    transform: scale(1.06);
  }
}

@keyframes image-aurora-drift {
  0% {
    transform: translate3d(0, 0, 0) scale(1);
  }
  50% {
    transform: translate3d(6%, -4%, 0) scale(1.08);
  }
  100% {
    transform: translate3d(-5%, 5%, 0) scale(.96);
  }
}

@keyframes image-orb-pulse {
  0%, 100% {
    transform: scale(1);
    box-shadow: 0 14px 30px -14px color-mix(in srgb, var(--el-color-primary) 90%, transparent);
  }
  50% {
    transform: scale(1.06);
    box-shadow: 0 18px 38px -14px color-mix(in srgb, var(--el-color-primary) 100%, transparent);
  }
}

@keyframes image-dot-bounce {
  0%, 60%, 100% {
    opacity: .35;
    transform: translateY(0);
  }
  30% {
    opacity: 1;
    transform: translateY(-3px);
  }
}

@keyframes image-spin {
  to {
    transform: rotate(360deg);
  }
}

@media (prefers-reduced-motion: reduce) {
  .image-hero,
  .image-hero-orb .el-icon,
  .image-hero-orb-ring,
  .aurora-blob,
  .image-generating-orb,
  .generating-dots i,
  .is-spinning {
    animation: none !important;
  }

  .generated-image-card img {
    transition: none;
    opacity: 1;
    transform: none;
    filter: none;
  }
}

.page-hidden {
  .aurora-blob,
  .image-generating-orb,
  .generating-dots i,
  .image-hero-orb .el-icon,
  .image-hero-orb-ring {
    animation-play-state: paused;
  }
}

/* ---------- 移动端 ---------- */
@media screen and (max-width: 768px) {
  .chat-header .chat-title {
    gap: 8px;
  }

  .chat-title-text {
    max-width: 48vw;
  }

  .model-selector .current-model .model-name {
    max-width: 36vw;
  }

  .chat-input.is-image-mode .image-toolbar {
    margin: 0 12px 8px;
    padding: 8px 10px;
  }

  .image-toolbar .image-toolbar-actions {
    width: 100%;
    justify-content: space-between;
    margin-left: 0;
  }

  .image-hero {
    padding: 14px 4px 26px;
  }

  .image-hero-title {
    font-size: 21px;
  }

  .image-idea-grid {
    grid-template-columns: 1fr;
    width: 100%;
  }

  .generated-image-meta .image-meta-prompt {
    flex-basis: 100%;
  }

  .image-action-btn {
    height: 28px;
    padding: 0 10px;
    font-size: 11.5px;
  }

  .image-card-ratio {
    left: 9px;
    bottom: 9px;
  }
}

@media screen and (max-width: 430px) {
  .image-toolbar-main {
    gap: 6px;
  }

  .image-ratio-label {
    font-size: 11px;
  }

  .ratio-picker {
    gap: 3px;
  }

  .ratio-chip {
    height: 28px;
    padding: 0 6px;
    gap: 4px;
    font-size: 11px;
  }

  .ratio-chip .ratio-glyph {
    height: 10px;
  }

  .image-toolbar .image-toolbar-actions {
    gap: 6px;
  }
}

/* ==================================================================
   会话外壳统一美化（2026-11-18）
   目标：侧栏 / 气泡 / 输入框与生图区同一套柔和、轻盈的视觉语言
   ================================================================== */
.chat-main {
  background:
    radial-gradient(1200px 620px at 84% -12%, color-mix(in srgb, var(--el-color-primary) 4%, transparent), transparent 62%),
    var(--bg-primary);
}

.sidebar {
  background:
    linear-gradient(180deg,
      color-mix(in srgb, var(--el-color-primary) 4%, var(--el-bg-color)) 0%,
      var(--el-bg-color) 30%),
    var(--el-bg-color);
}

.action-buttons {
  border-bottom-color: color-mix(in srgb, var(--el-text-color-primary) 8%, transparent);
}

.chat-list {
  padding: 10px 8px;
}

.chat-item {
  position: relative;
  padding: 10px 12px;
  margin-bottom: 3px;
  border-radius: 12px;
  border-color: transparent;
  transition: background .18s ease, border-color .18s ease, transform .18s ease, box-shadow .18s ease;

  &:hover {
    transform: translateX(2px);
    background: color-mix(in srgb, var(--el-color-primary) 6%, var(--el-bg-color));
    border-color: transparent;
  }

  &.active {
    background: linear-gradient(135deg,
      color-mix(in srgb, var(--el-color-primary) 11%, var(--el-bg-color)),
      color-mix(in srgb, #7c5cff 6%, var(--el-bg-color)));
    border-color: color-mix(in srgb, var(--el-color-primary) 18%, transparent);
    box-shadow: 0 10px 24px -20px color-mix(in srgb, var(--el-color-primary) 60%, transparent);

    &::before {
      content: '';
      position: absolute;
      left: 0;
      top: 22%;
      bottom: 22%;
      width: 3px;
      border-radius: 0 3px 3px 0;
      background: $ai-gradient;
    }

    .chat-title {
      color: color-mix(in srgb, var(--el-color-primary) 78%, var(--el-text-color-primary));
    }
  }

  .chat-icon-wrapper .el-avatar {
    background: linear-gradient(135deg,
      color-mix(in srgb, var(--el-color-primary) 70%, #fff),
      color-mix(in srgb, #7c5cff 55%, var(--el-color-primary)));
    color: #fff;
    font-weight: 600;
  }

  .chat-title {
    font-size: 13.5px;
    font-weight: 600;
    letter-spacing: -.01em;
  }
}

.message-item.user .message-content {
  border: 1px solid color-mix(in srgb, var(--el-color-primary) 18%, transparent);
  border-radius: 18px 6px 18px 18px;
  background: linear-gradient(135deg,
    color-mix(in srgb, var(--el-color-primary) 13%, var(--el-bg-color)),
    color-mix(in srgb, var(--el-color-primary) 7%, var(--el-bg-color)));
  box-shadow: 0 10px 26px -22px color-mix(in srgb, var(--el-color-primary) 70%, transparent);
}

.message-item.assistant .message-content {
  border: 1px solid color-mix(in srgb, var(--el-text-color-primary) 8%, transparent);
  border-radius: 6px 18px 18px 18px;
  background: color-mix(in srgb, var(--el-bg-color) 95%, var(--el-color-primary) 2%);
  box-shadow: 0 12px 28px -26px rgba(15, 23, 42, .4);
}

/* 生图结果不套气泡，让图片自己成为卡片 */
.message-item.assistant .message-main.has-image-result .message-content {
  padding: 0;
  border: none;
  border-radius: 0;
  background: transparent;
  box-shadow: none;
}

/* 输入框：文本 / 生图统一圆角与聚焦光晕 */
.chat-input .textarea-wrapper {
  border-radius: 18px;
  border: 1px solid color-mix(in srgb, var(--el-color-primary) 12%, var(--el-border-color-light));
  background: color-mix(in srgb, var(--el-bg-color) 90%, transparent);
  box-shadow:
    0 16px 38px -32px rgba(15, 23, 42, .4),
    inset 0 1px 0 rgba(255, 255, 255, .35);
  transition: border-color .2s ease, box-shadow .2s ease;

  &:focus-within {
    border-color: color-mix(in srgb, var(--el-color-primary) 38%, transparent);
    box-shadow:
      0 18px 42px -30px color-mix(in srgb, var(--el-color-primary) 40%, rgba(15, 23, 42, .3)),
      inset 0 1px 0 rgba(255, 255, 255, .4);
  }
}

.chat-input .send-button.el-button {
  border: none;
  background: $ai-gradient;
  box-shadow: 0 8px 20px -12px color-mix(in srgb, var(--el-color-primary) 85%, transparent);
  transition: transform .18s ease, box-shadow .18s ease;

  &:hover {
    transform: translateY(-1px) scale(1.03);
    box-shadow: 0 12px 24px -12px color-mix(in srgb, var(--el-color-primary) 95%, transparent);
  }
}

/* 暗色外壳 */
html.dark .sidebar,
.dark-theme .sidebar {
  background:
    linear-gradient(180deg,
      color-mix(in srgb, var(--el-color-primary) 6%, var(--el-bg-color)) 0%,
      var(--el-bg-color) 30%),
    var(--el-bg-color);
}

html.dark .message-item.user .message-content,
.dark-theme .message-item.user .message-content {
  border-color: color-mix(in srgb, var(--el-color-primary) 26%, transparent);
}

html.dark .message-item.assistant .message-content,
.dark-theme .message-item.assistant .message-content {
  background: color-mix(in srgb, var(--el-bg-color) 92%, #fff 2%);
  border-color: color-mix(in srgb, var(--el-text-color-primary) 12%, transparent);
  box-shadow: 0 14px 30px -28px rgba(0, 0, 0, .9);
}

html.dark .message-item.assistant .message-main.has-image-result .message-content,
.dark-theme .message-item.assistant .message-main.has-image-result .message-content {
  background: transparent;
  border-color: transparent;
  box-shadow: none;
}
</style>
