<template>
  <div class="detail-page blog-public">
    <!-- 侧边阅读进度（小书虫）：固定定位、纯展示；loading/错误/密码态不渲染 -->
    <ReadingBuddy v-if="article" :progress="progress" />

    <div v-if="loading" class="detail-container">
      <el-skeleton :rows="8" animated />
    </div>

    <div v-else-if="needsPassword" class="detail-container password-wrap">
      <el-card class="password-card" shadow="never">
        <div class="lock-icon">🔒</div>
        <h2>这篇文章需要访问密码</h2>
        <p>请输入作者提供的密码以继续阅读。</p>
        <el-input
          v-model="passwordInput"
          type="password"
          show-password
          placeholder="访问密码"
          class="password-input"
          @keyup.enter="submitPassword"
        />
        <p v-if="passwordError" class="password-error">{{ passwordError }}</p>
        <el-button type="primary" round class="unlock-btn" :loading="submitting" @click="submitPassword">
          解锁阅读
        </el-button>
      </el-card>
    </div>

    <div v-else-if="error" class="detail-container error-wrap">
      <el-empty :description="error">
        <el-button round type="primary" @click="$router.push('/blog')">返回博客</el-button>
      </el-empty>
    </div>

    <div v-else-if="article" class="detail-container">
      <!-- 读者字号/行距挂在 .article-main 的 CSS 变量上，正文渲染容器消费（见 :deep 规则）；点击委托给图片灯箱 -->
      <article
        class="article-main"
        :style="articleMainStyle"
        @click="onArticleMainClick"
        @keydown="onArticleMainKeydown"
      >
        <div class="article-topbar">
          <nav class="article-breadcrumb" aria-label="面包屑">
            <router-link to="/blog">博客</router-link>
            <span class="crumb-sep" aria-hidden="true">/</span>
            <router-link v-if="article.series" :to="`/blog/series/${article.series.slug}`">
              {{ article.series.title }}
            </router-link>
            <span v-else class="crumb-current">文章</span>
          </nav>

          <div class="article-actions-tools">
            <!-- 作者本人（管理员）读自己的文章：直接回后台编辑；匿名读者不渲染 -->
            <router-link
              v-if="article.canEdit"
              :to="`/admin/blog/editor/${article.id}`"
              class="reader-pill-btn edit-article-btn"
              title="在后台编辑本文"
            >
              <el-icon :size="14"><EditPen /></el-icon>
              <span class="reader-pill-label">编辑</span>
            </router-link>
            <!-- 正文主题：胶囊触发（主题色圆点 + 当前主题名）+ 分组搜索面板；
                 持久化只挂 selectTheme 里的显式选择（onReaderThemeChange），严禁 watch -->
            <el-popover
              v-model:visible="themePanelVisible"
              :placement="tocNarrow ? 'bottom-start' : 'bottom-end'"
              :width="tocNarrow ? 'min(304px, calc(100vw - 32px))' : 304"
              trigger="click"
              role="dialog"
              popper-class="blog-theme-pop"
              :popper-options="panelPopperOptions"
              @hide="themeFilter = ''"
            >
              <template #reference>
                <button
                  ref="themeTriggerRef"
                  type="button"
                  class="reader-pill-btn theme-trigger"
                  :class="{ 'is-open': themePanelVisible }"
                  title="正文主题"
                  :aria-label="`正文主题：${currentThemeOption.name}`"
                >
                  <span class="theme-trigger-dot" :style="{ '--dot-c': currentThemeOption.dot }" aria-hidden="true"></span>
                  <span class="reader-pill-label">{{ currentThemeOption.name }}</span>
                  <el-icon class="reader-pill-chevron" :size="12"><ArrowDown /></el-icon>
                </button>
              </template>
              <div ref="themePanelEl" class="blog-theme-panel" tabindex="-1">
                <div class="theme-panel-search">
                  <el-input v-model="themeFilter" placeholder="搜索主题" clearable :prefix-icon="SearchIcon" />
                </div>
                <div class="theme-panel-groups" role="listbox" aria-label="选择正文主题" @keydown="onThemeListKeydown">
                  <template v-if="filteredThemeGroups.length">
                    <section v-for="group in filteredThemeGroups" :key="group.label" class="theme-group">
                      <div class="theme-group-name">{{ group.label }}</div>
                      <button
                        v-for="item in group.options"
                        :key="item.key"
                        type="button"
                        class="theme-option"
                        :class="{ 'is-active': theme === item.key }"
                        role="option"
                        :aria-selected="theme === item.key ? 'true' : 'false'"
                        @click="selectTheme(item.key)"
                      >
                        <span class="theme-dot" :style="{ '--dot-c': item.dot }" aria-hidden="true"></span>
                        <span class="theme-option-name" :title="item.name">{{ item.name }}</span>
                        <el-icon v-if="theme === item.key" class="theme-option-check" :size="14"><Check /></el-icon>
                      </button>
                    </section>
                  </template>
                  <div v-else class="theme-panel-empty">没有匹配的主题</div>
                </div>
              </div>
            </el-popover>
            <!-- 阅读设置：可视化档位面板；持久化只挂下面各档位按钮的
               setReaderPref（→ persistReadingPrefs）/ 恢复默认，严禁 watch
               （watch 会把默认值初始化写进偏好，系列连载 O2 事故的同款坑） -->
            <el-popover
              v-model:visible="settingsPanelVisible"
              :placement="tocNarrow ? 'bottom-start' : 'bottom-end'"
              :width="tocNarrow ? 'min(288px, calc(100vw - 32px))' : 288"
              trigger="click"
              role="dialog"
              popper-class="reader-settings-pop"
              :popper-options="panelPopperOptions"
            >
              <template #reference>
                <button
                  ref="settingsTriggerRef"
                  type="button"
                  class="reader-pill-btn reader-aa-btn"
                  :class="{ 'is-open': settingsPanelVisible }"
                  title="阅读设置"
                  aria-label="阅读设置"
                >Aa</button>
              </template>
              <div ref="settingsPanelEl" class="reader-settings-panel" tabindex="-1">
                <div class="reader-settings-block" role="radiogroup" aria-label="正文字号">
                  <div class="reader-settings-caption">字号</div>
                  <div class="reader-settings-scale fs-scale" @keydown="onScaleKeydown($event, 'fs')">
                    <button
                      v-for="opt in readerFsOptions"
                      :key="opt.value"
                      type="button"
                      class="scale-step"
                      :class="{ 'is-active': readerPrefs.fs === opt.value }"
                      role="radio"
                      :tabindex="readerPrefs.fs === opt.value ? 0 : -1"
                      :aria-checked="readerPrefs.fs === opt.value ? 'true' : 'false'"
                      @click="setReaderPref('fs', opt.value)"
                    >
                      <span class="step-glyph" :style="{ fontSize: `${fsVisualPx[opt.value]}px` }" aria-hidden="true">A</span>
                      <span class="step-name">{{ opt.label }}</span>
                      <span class="step-dot" aria-hidden="true"></span>
                    </button>
                  </div>
                </div>
                <div class="reader-settings-block" role="radiogroup" aria-label="正文行距">
                  <div class="reader-settings-caption">行距</div>
                  <div class="reader-settings-scale lh-scale" @keydown="onScaleKeydown($event, 'lh')">
                    <button
                      v-for="opt in readerLhOptions"
                      :key="opt.value"
                      type="button"
                      class="scale-step"
                      :class="{ 'is-active': readerPrefs.lh === opt.value }"
                      role="radio"
                      :tabindex="readerPrefs.lh === opt.value ? 0 : -1"
                      :aria-checked="readerPrefs.lh === opt.value ? 'true' : 'false'"
                      @click="setReaderPref('lh', opt.value)"
                    >
                      <span class="lh-glyph" :style="{ rowGap: `${lhVisualGap[opt.value]}px` }" aria-hidden="true"><i></i><i></i><i></i></span>
                      <span class="step-name">{{ opt.label }}</span>
                      <span class="step-dot" aria-hidden="true"></span>
                    </button>
                  </div>
                </div>
                <div class="reader-settings-footer">
                  <span class="reader-settings-hint">仅作用于文章正文</span>
                  <button type="button" class="reader-settings-reset" @click="resetReadingPrefs">恢复默认</button>
                </div>
              </div>
            </el-popover>
            <!-- 复制链接：阅读端保持安静，仅按钮自身反馈（成功对勾 1.6s / 失败短暂提示） -->
            <button
              type="button"
              class="reader-pill-btn reader-share-btn"
              :class="{ 'is-copied': shareState === 'copied', 'is-failed': shareState === 'failed' }"
              :title="shareLabel"
              :aria-label="shareLabel"
              @click="copyArticleLink"
            >
              <el-icon class="reader-share-icon" :size="14">
                <Check v-if="shareState === 'copied'" />
                <Link v-else />
              </el-icon>
            </button>
            <!-- 打印 / 导出 PDF：交给浏览器打印对话框，版式由 @media print 提供 -->
            <button
              type="button"
              class="reader-pill-btn reader-print-btn"
              title="打印 / 导出 PDF"
              aria-label="打印或导出 PDF"
              @click="printArticle"
            >
              <el-icon :size="14"><Printer /></el-icon>
            </button>
            <!-- 稍后再读：本地收藏（不登录、不上报），首页「我的阅读」可继续 -->
            <button
              type="button"
              class="reader-pill-btn reader-save-btn"
              :class="{ 'is-saved': readLaterOn }"
              :title="readLaterOn ? '已加入稍后再读' : '稍后再读'"
              :aria-label="readLaterOn ? '已加入稍后再读，点击移除' : '稍后再读'"
              :aria-pressed="readLaterOn ? 'true' : 'false'"
              @click="toggleReadLater"
            >
              <el-icon :size="14">
                <Check v-if="readLaterOn" />
                <Collection v-else />
              </el-icon>
            </button>
          </div>
        </div>

        <!-- 系列连载卡：有系列且公开列表拉取成功才显示；整卡可点进系列页 -->
        <router-link
          v-if="seriesCardVisible"
          :to="`/blog/series/${article.series.slug}`"
          class="series-card"
        >
          <div class="series-card-row">
            <span class="series-card-title" :title="article.series.title">《{{ article.series.title }}》</span>
            <span class="series-card-more">查看系列 <ArrowIcon :size="12" /></span>
          </div>
          <div class="series-card-meta">
            <span v-if="currentIndex >= 0">第 {{ currentIndex + 1 }} / {{ seriesOutline.length }} 篇</span>
            <span v-else>共 {{ seriesOutline.length }} 篇</span>
          </div>
          <div v-if="currentIndex >= 0" class="series-card-progress" aria-hidden="true">
            <span class="series-card-progress-fill" :style="{ width: seriesProgressWidth }"></span>
          </div>
        </router-link>

        <header class="article-header">
          <div v-if="article.aiGenerated" class="ai-gen-flag">
            <span class="ai-gen-dot" aria-hidden="true"></span>
            AI 生成 · 每日热点
          </div>
          <h1 class="article-title">{{ article.title }}</h1>
          <p v-if="article.summary" class="article-summary">{{ article.summary }}</p>
          <div class="article-meta">
            <span v-if="article.aiGenerated">AI 助手</span>
            <span v-if="article.aiGenerated" class="dot">·</span>
            <span>{{ formatDate(article.publishedAt) }}</span>
            <span class="dot">·</span>
            <span>{{ article.readingMinutes }} 分钟</span>
            <span class="dot">·</span>
            <span>{{ formatViews(article.views) }} 阅读</span>
            <span v-if="article.series" class="series-link">
              <router-link :to="`/blog/series/${article.series.slug}`">{{ article.series.title }}</router-link>
            </span>
          </div>
          <div v-if="article.tags && article.tags.length" class="article-tags">
            <router-link
              v-for="tag in article.tags"
              :key="tag.id"
              :to="`/blog/tags/${tag.slug}`"
              class="article-tag"
            >
              #{{ tag.name }}
            </router-link>
          </div>
        </header>

        <!-- 头部封面为装饰：alt 置空；加载失败时保留占位槽位，不出现破图/alt 文本 -->
        <MarkdownViewer :content="articleContent" :theme="theme" @toc="onToc" />

        <!-- 文末顺序：系列上/下篇 → 推荐阅读 → 相关知识页/相关文章 → footer -->
        <!-- 系列文末导航：当前篇不在公开列表（如密码篇）时整块不渲染；首篇无上一篇、末篇无下一篇 -->
        <nav
          v-if="seriesNavVisible"
          class="series-nav"
          :class="{ single: !prevSeriesPost || !nextSeriesPost }"
          aria-label="系列上一篇/下一篇"
        >
          <router-link v-if="prevSeriesPost" :to="`/blog/${prevSeriesPost.slug}`" class="series-nav-card">
            <span class="series-nav-direction"><ArrowIcon direction="left" :size="12" /> 上一篇</span>
            <span class="series-nav-title" :title="prevSeriesPost.title">{{ prevSeriesPost.title }}</span>
            <span class="series-nav-index">第 {{ currentIndex }} / {{ seriesOutline.length }} 篇</span>
          </router-link>
          <router-link v-if="nextSeriesPost" :to="`/blog/${nextSeriesPost.slug}`" class="series-nav-card is-next">
            <span class="series-nav-direction">下一篇 <ArrowIcon :size="12" /></span>
            <span class="series-nav-title" :title="nextSeriesPost.title">{{ nextSeriesPost.title }}</span>
            <span class="series-nav-index">第 {{ currentIndex + 2 }} / {{ seriesOutline.length }} 篇</span>
          </router-link>
        </nav>

        <RecommendedReading v-if="article.slug" :exclude="article.slug" :limit="3" />

        <!-- 关系网络：出链（知识页/文章）+ 入链（引用本文）的可视化 -->
        <ArticleGraph
          v-if="graphRelationCount >= 2"
          class="article-graph-wrap"
          :title="article.title"
          :wiki="article.relatedWiki || []"
          :posts="article.relatedPosts || []"
          :backlinks="article.backlinks || []"
        />

        <section
          v-if="hasRelated"
          class="related-section"
        >
          <div v-if="hasRelatedWiki" class="related-block">
            <div class="related-title">相关知识页</div>
            <div class="related-chips">
              <router-link
                v-for="item in article.relatedWiki"
                :key="item.slug"
                :to="`/wiki/${item.slug}`"
                class="related-chip"
                :title="item.summary"
              >
                {{ item.title }}
              </router-link>
            </div>
          </div>
          <div v-if="hasRelatedPosts" class="related-block">
            <div class="related-title">相关文章</div>
            <div class="related-posts">
              <router-link v-for="item in article.relatedPosts" :key="item.slug" :to="`/blog/${item.slug}`" class="related-post">
                {{ item.title }} <span><ArrowIcon :size="13" /></span>
              </router-link>
            </div>
          </div>
          <!-- 作者提示：仅在「相关知识页」为空且已有相关文章时追加一行，读者不可见 -->
          <p v-if="showAuthorWikiHint" class="author-related-hint">
            本文还没有关联知识页。在正文中用 [[wiki:slug]] 引用知识页即可建立关联；知识页发布后，读者也能在文末看到。
            <span class="author-related-actions">
              <router-link :to="`/admin/blog/editor/${article.id}`">去编辑</router-link>
              <router-link to="/wiki">浏览知识库 <ArrowIcon :size="12" /></router-link>
            </span>
          </p>
        </section>

        <!-- 「相关文章」也为空时：仅管理员看到的作者专用区块 -->
        <section v-else-if="showAuthorWikiHint" class="related-section author-related-section">
          <div class="related-block">
            <div class="related-title">相关知识页</div>
            <p class="author-related-hint">
              本文还没有关联知识页。在正文中用 [[wiki:slug]] 引用知识页即可建立关联；知识页发布后，读者也能在文末看到。
              <span class="author-related-actions">
                <router-link :to="`/admin/blog/editor/${article.id}`">去编辑</router-link>
                <router-link to="/wiki">浏览知识库 <ArrowIcon :size="12" /></router-link>
              </span>
            </p>
          </div>
        </section>

        <footer class="article-footer">
          <div class="footer-rule"></div>
          <div class="footer-row">
            <router-link to="/blog" class="back-link"><ArrowIcon direction="left" :size="13" /> 返回博客</router-link>
            <span class="footer-note">本文由作者以 Markdown 撰写</span>
          </div>
        </footer>
      </article>

      <!-- 右侧栏：系列目录（有系列）+ 文章目录（有 TOC），两者都无则不渲染 -->
      <aside v-if="toc.length || seriesOutline.length" class="toc-aside">
        <div v-if="seriesOutline.length" class="series-toc" :class="{ 'series-toc-divider': toc.length }">
          <div class="toc-title">系列目录</div>
          <div ref="seriesTocListRef" class="series-toc-list">
            <router-link
              v-for="(item, index) in seriesOutline"
              :key="item.slug"
              :to="`/blog/${item.slug}`"
              class="series-toc-item"
              :class="{ 'is-current': index === currentIndex }"
              :title="item.title"
            >
              <span class="series-toc-index">{{ index + 1 }}</span>
              <span class="series-toc-name">{{ item.title }}</span>
            </router-link>
          </div>
        </div>
        <div v-if="toc.length" class="article-toc">
          <div class="toc-title">目录</div>
          <button
            v-for="item in toc"
            :key="item.id"
            type="button"
            class="toc-item"
            :class="[`level-${item.level}`, { 'is-active': item.id === activeHeadingId }]"
            :aria-current="item.id === activeHeadingId ? 'location' : undefined"
            @click="jump(item.id)"
          >
            {{ item.text }}
          </button>
        </div>
      </aside>
    </div>

    <!-- ≤1024px 目录入口：右下悬浮钮 + 抽屉（系列目录在上、文章目录在下）；桌面 aside 不受影响。
         FAB 位置在 AI 助手悬浮按钮（right:28/bottom:28）上方，避免重叠 -->
    <template v-if="article && (toc.length || seriesOutline.length)">
      <button
        v-if="tocNarrow"
        ref="tocFabRef"
        type="button"
        class="toc-fab"
        :class="{ 'is-hidden': tocFabHidden }"
        aria-label="打开文章目录"
        @click="tocDrawerVisible = true"
      >
        <el-icon :size="20"><Menu /></el-icon>
      </button>

      <el-drawer
        v-model="tocDrawerVisible"
        class="blog-toc-drawer"
        direction="rtl"
        size="min(82vw, 320px)"
        :with-header="false"
        append-to-body
        @close="tocDrawerVisible = false"
        @opened="focusTocDrawer"
      >
        <div class="blog-toc-drawer-inner">
          <div v-if="seriesOutline.length" class="drawer-series-toc" :class="{ 'has-divider': toc.length }">
            <div class="drawer-toc-title">系列目录</div>
            <div class="drawer-series-list">
              <router-link
                v-for="(item, index) in seriesOutline"
                :key="item.slug"
                :to="`/blog/${item.slug}`"
                class="drawer-series-item"
                :class="{ 'is-current': index === currentIndex }"
                :title="item.title"
                @click="tocDrawerVisible = false"
              >
                <span class="drawer-series-index">{{ index + 1 }}</span>
                <span class="drawer-series-name">{{ item.title }}</span>
              </router-link>
            </div>
          </div>
          <div v-if="toc.length" class="drawer-article-toc">
            <div class="drawer-toc-title">目录</div>
            <!-- 先关抽屉再跳转：抽屉过渡会打断 scrollIntoView 的平滑定位 -->
            <button
              v-for="item in toc"
              :key="item.id"
              type="button"
              class="drawer-toc-item"
              :class="[`level-${item.level}`, { 'is-active': item.id === activeHeadingId }]"
              :aria-current="item.id === activeHeadingId ? 'location' : undefined"
              @click="jumpFromDrawer(item.id)"
            >
              {{ item.text }}
            </button>
          </div>
        </div>
      </el-drawer>
    </template>

    <!-- 自定义主题 CSS：用 @scope 限定在对应 data-theme 容器内；不支持的浏览器会安全忽略 -->
    <component :is="'style'" v-if="customThemeCss" v-html="customThemeCss"></component>

    <!-- 正文图片灯箱：事件委托在 .article-main 上，这里只负责渲染 -->
    <ImgLightbox
      v-if="article"
      :visible="lightboxVisible"
      :images="lightboxImages"
      :index="lightboxIndex"
      @close="lightboxVisible = false"
      @update:index="lightboxIndex = $event"
    />

    <!-- 划词提问：选中正文后在选区上方浮出按钮 -->
    <button
      v-if="selectionAsk.visible"
      type="button"
      class="ask-selection-btn"
      :style="{ left: `${selectionAsk.x}px`, top: `${selectionAsk.y}px` }"
      aria-label="问 AI 关于选中的内容"
      @mousedown.prevent
      @click="askSelectedText"
    >
      问 AI 这段
    </button>

    <AiCompanion
      ref="companionRef"
      v-if="article"
      :slug="article.slug"
      :title="article.title"
      :access-token="currentAccessToken"
    />

    <!-- 我的阅读：左侧悬浮入口（本机数据，无内容时不显示） -->
    <MyReadingDock />
  </div>
</template>

<script setup>
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { EditPen, Search, Printer, Collection } from '@element-plus/icons-vue'
import blogApi from '@/api/blog'
import { BUILT_IN_THEMES, formatDate, formatViews } from '@/utils/blogFormat'
import { stripLeadingArticleTitle } from '@/utils/blogMarkdown'
import { JUEJIN_THEMES, buildJuejinThemeCSS, getThemeDotColor, isJuejinTheme, loadCodeThemeCSS } from '@/utils/blogThemes'
import { applySeo, articleJsonLd, absoluteUrl, clearSeo } from '@/utils/seo'
import { isSaved, recordHistory, toggleSaved } from '@/utils/readingList'
import { ElMessage } from 'element-plus'
import ArrowIcon from '@/components/common/ArrowIcon.vue'
import MarkdownViewer from '@/components/blog/MarkdownViewer.vue'
import AiCompanion from '@/components/blog/AiCompanion.vue'
import ImgLightbox from '@/components/blog/ImgLightbox.vue'
import ReadingBuddy from '@/components/blog/ReadingBuddy.vue'
import MyReadingDock from '@/components/blog/MyReadingDock.vue'
import RecommendedReading from '@/components/blog/RecommendedReading.vue'
import ArticleGraph from '@/components/blog/ArticleGraph.vue'
import { useUserStore } from '@/stores/user'

defineOptions({ name: 'BlogDetail' })

const route = useRoute()
const userStore = useUserStore()

const CODE_PASSWORD_REQUIRED = 6
const CODE_PASSWORD_INVALID = 7

const article = ref(null)
const loading = ref(true)
const error = ref('')
const toc = ref([])
const progress = ref(0)
const needsPassword = ref(false)
const passwordInput = ref('')
const passwordError = ref('')
const submitting = ref(false)
const currentAccessToken = ref('')
const customThemes = ref([])
const theme = ref('minimal')
// 封面失败态：签名 URL 失效时显示占位；切篇/解锁重新加载时重置

// 正文展示归一化：头部已有 H1，若正文首个 H1 与标题相同则跳过（不改原文/数据库）
const articleContent = computed(() =>
  article.value ? stripLeadingArticleTitle(article.value.contentMd, article.value.title) : ''
)

watch(articleContent, decorateArticleImages, { flush: 'post' })

// --- 系列连载（纯前端组装，复用公开列表接口；本组件内用完即弃） ---
const seriesOutline = ref([])
const seriesLoadFailed = ref(false)
const seriesTocListRef = ref(null)
let seriesFetchSeq = 0

const SERIES_PAGE_SIZE = 50

const currentIndex = computed(() => {
  if (!seriesOutline.value.length) return -1
  return seriesOutline.value.findIndex((item) => item.slug === route.params.slug)
})

const seriesCardVisible = computed(
  () => Boolean(article.value?.series) && !seriesLoadFailed.value && seriesOutline.value.length > 0
)

const prevSeriesPost = computed(() => {
  const idx = currentIndex.value
  if (idx <= 0) return null
  return seriesOutline.value[idx - 1] || null
})

const nextSeriesPost = computed(() => {
  const idx = currentIndex.value
  if (idx < 0 || idx >= seriesOutline.value.length - 1) return null
  return seriesOutline.value[idx + 1] || null
})

// 密码篇等不在公开列表的场景（currentIndex === -1）整块不渲染，避免错位语义
const seriesNavVisible = computed(
  () => seriesCardVisible.value && currentIndex.value >= 0 && Boolean(prevSeriesPost.value || nextSeriesPost.value)
)

const seriesProgressWidth = computed(() => {
  if (currentIndex.value < 0 || !seriesOutline.value.length) return '0%'
  return `${Math.round(((currentIndex.value + 1) / seriesOutline.value.length) * 100)}%`
})

async function loadSeriesOutline(slug) {
  const seq = ++seriesFetchSeq
  seriesOutline.value = []
  seriesLoadFailed.value = false
  try {
    const records = []
    let total = 0
    // 公开列表 pageSize 上限 50：长系列翻页拉全；页数兜底上限防异常响应死循环
    for (let page = 1; page <= 40; page += 1) {
      const res = await blogApi.list({ page, pageSize: SERIES_PAGE_SIZE, series: slug }, { silent: true })
      if (seq !== seriesFetchSeq) return
      if (res.code !== 0) throw new Error(res.msg || '加载系列文章失败')
      const batch = res.data?.records || []
      total = res.data?.total || 0
      records.push(...batch)
      if (records.length >= total || batch.length === 0) break
    }
    if (seq !== seriesFetchSeq) return
    seriesOutline.value = records.map((item) => ({
      id: item.id,
      slug: item.slug,
      title: item.title,
      readingMinutes: item.readingMinutes,
      publishedAt: item.publishedAt
    }))
  } catch (e) {
    // 静默降级：系列卡/文末导航/系列目录全部不渲染，不影响正文阅读；日志只留一条
    if (seq !== seriesFetchSeq) return
    seriesLoadFailed.value = true
    console.error('[blog] load series outline failed', e)
  }
}

// 进入（切篇）时把当前篇滚动到系列目录可见范围；block:'nearest' 仅在不可见时滚动
watch(seriesOutline, async () => {
  if (currentIndex.value < 0) return
  await nextTick()
  const list = seriesTocListRef.value
  if (!list) return
  list.querySelector('.series-toc-item.is-current')?.scrollIntoView({ block: 'nearest' })
})

const themeGroups = computed(() => [
  { label: '内置主题', options: BUILT_IN_THEMES },
  { label: '掘金主题', options: JUEJIN_THEMES },
  ...(customThemes.value.length
    ? [{ label: '自定义主题', options: customThemes.value.map((t) => ({ key: t.key, name: t.name })) }]
    : [])
])

// --- 主题面板（视觉化选择器）：搜索过滤 + 分组 + 主题色圆点 ---
const themePanelVisible = ref(false)
const settingsPanelVisible = ref(false)
const themeFilter = ref('')
const SearchIcon = Search

// --- 弹层键盘焦点（P2-6）：打开移入面板、关闭归还触发器、Esc 关闭 ---
// EP popover 对 click 触发不管理焦点（离场后还会把焦点丢给 body），行为需自行补齐；
// 非模态 disclosure：不做 focus trap，Tab 自然走出面板。
// 触屏（非精确指针）不把焦点移进主题搜索框，避免点击后立即弹起软键盘——聚焦面板容器兜底。
const themeTriggerRef = ref(null)
const settingsTriggerRef = ref(null)
const themePanelEl = ref(null)
const settingsPanelEl = ref(null)
const finePointerQuery = window.matchMedia('(hover: hover) and (pointer: fine)')

const PANEL_ROOTS = { theme: '.blog-theme-pop', settings: '.reader-settings-pop' }

function panelRootOf(kind) {
  return document.querySelector(PANEL_ROOTS[kind])
}

function focusPanelContent(kind) {
  const root = panelRootOf(kind)
  if (!root) return
  let target = null
  if (kind === 'theme' && finePointerQuery.matches) {
    target = root.querySelector('.theme-panel-search input')
  }
  if (!target && kind === 'theme') target = root.querySelector('.theme-option')
  if (!target && kind === 'settings') target = root.querySelector('.scale-step')
  // 面板内容为空（如搜索无结果）时聚焦容器兜底（容器带 tabindex="-1"）
  if (!target) target = kind === 'theme' ? themePanelEl.value : settingsPanelEl.value
  target?.focus({ preventScroll: true })
}

function restorePanelFocus(kind) {
  const trigger = kind === 'theme' ? themeTriggerRef.value : settingsTriggerRef.value
  if (!trigger) return
  // 仅当焦点还在面板内时归还（点外部关闭时焦点已离开，不抢焦点）
  const root = panelRootOf(kind)
  const active = document.activeElement
  if (root && active instanceof Node && root.contains(active)) {
    trigger.focus({ preventScroll: true })
  }
}

watch(settingsPanelVisible, async (open) => {
  if (open) {
    await nextTick()
    focusPanelContent('settings')
  } else {
    restorePanelFocus('settings')
  }
})

watch(themePanelVisible, async (open) => {
  if (open) {
    await nextTick()
    focusPanelContent('theme')
  } else {
    restorePanelFocus('theme')
  }
})

// EP 未处理 Esc（tooltip/popover 源码无 escape 逻辑）：焦点在面板内或触发器上时关闭并归还
function onPanelEscKeydown(e) {
  if (e.key !== 'Escape') return
  const closeIfHit = (visible, kind, trigger, setter) => {
    if (!visible.value) return false
    const root = panelRootOf(kind)
    const active = document.activeElement
    const hit = (root && active instanceof Node && root.contains(active)) || active === trigger?.value
    if (hit) {
      setter(false)
      return true
    }
    return false
  }
  if (closeIfHit(settingsPanelVisible, 'settings', settingsTriggerRef, (v) => (settingsPanelVisible.value = v))) return
  closeIfHit(themePanelVisible, 'theme', themeTriggerRef, (v) => (themePanelVisible.value = v))
}

// Aa 档位为 radio 语义：roving tabindex + ↑↓/←→ 在组内移动并选中（Home/End 到端点）
function onScaleKeydown(e, key) {
  const options = key === 'fs' ? readerFsOptions : readerLhOptions
  const current = options.findIndex((opt) => opt.value === readerPrefs.value[key])
  let next = -1
  if (e.key === 'ArrowDown' || e.key === 'ArrowRight') next = (current + 1) % options.length
  else if (e.key === 'ArrowUp' || e.key === 'ArrowLeft') next = (current - 1 + options.length) % options.length
  else if (e.key === 'Home') next = 0
  else if (e.key === 'End') next = options.length - 1
  if (next < 0) return
  e.preventDefault()
  const container = e.currentTarget
  setReaderPref(key, options[next].value)
  nextTick(() => {
    container?.querySelector('.scale-step.is-active')?.focus({ preventScroll: true })
  })
}

// 主题列表方向键增强：焦点在选项间循环移动（Enter/Space 由原生 button 语义触发 click）
function onThemeListKeydown(e) {
  if (e.key !== 'ArrowDown' && e.key !== 'ArrowUp') return
  const root = panelRootOf('theme')
  if (!root) return
  const options = Array.from(root.querySelectorAll('.theme-option'))
  if (!options.length) return
  e.preventDefault()
  const idx = options.indexOf(document.activeElement)
  const next = e.key === 'ArrowDown' ? (idx + 1) % options.length : idx <= 0 ? options.length - 1 : idx - 1
  options[next]?.focus({ preventScroll: true })
}

// --- 复制文章链接：仅读 window.location.href，不追加参数；反馈只留在按钮自身 ---
const SHARE_RESET_MS = 1600
const shareState = ref('idle') // idle | copied | failed
const shareLabel = computed(() => {
  if (shareState.value === 'copied') return '链接已复制'
  if (shareState.value === 'failed') return '复制失败'
  return '复制链接'
})
let shareResetTimer = null
let shareSeq = 0

function resetShareTimer() {
  if (shareResetTimer) {
    clearTimeout(shareResetTimer)
    shareResetTimer = null
  }
}

function setShareState(next) {
  shareState.value = next
  resetShareTimer()
  shareResetTimer = setTimeout(() => {
    shareResetTimer = null
    shareState.value = 'idle'
  }, SHARE_RESET_MS)
}

// 非安全上下文 / 权限拒绝时的兜底：临时 textarea + execCommand
function fallbackCopy(text) {
  let ta = null
  try {
    ta = document.createElement('textarea')
    ta.value = text
    ta.setAttribute('readonly', '')
    ta.style.position = 'fixed'
    ta.style.top = '-9999px'
    ta.style.left = '-9999px'
    ta.style.opacity = '0'
    document.body.appendChild(ta)
    ta.select()
    return document.execCommand('copy')
  } catch (e) {
    return false
  } finally {
    ta?.remove()
  }
}

async function writeClipboard(text) {
  if (navigator.clipboard && typeof navigator.clipboard.writeText === 'function') {
    try {
      await navigator.clipboard.writeText(text)
      return true
    } catch (e) {
      // 回退到 execCommand，不在此处输出 error（阅读端保持安静）
    }
  }
  return fallbackCopy(text)
}

async function copyArticleLink() {
  const seq = ++shareSeq
  const ok = await writeClipboard(window.location.href)
  // 连续点击时只认最后一次请求的结果
  if (seq !== shareSeq) return
  if (!ok) console.warn('[blog] copy link failed')
  setShareState(ok ? 'copied' : 'failed')
}

// 打印 / 导出 PDF：版式由 public.scss 的 @media print 提供（隐藏 chrome、黑白正文、断页控制）
function printArticle() {
  window.print()
}

// --- 阅读历史 / 稍后再读（本机 localStorage） ---
const readLaterOn = ref(false)
// 写盘节流：滚动事件每帧都在跑，历史最多每 4 秒落一次
const HISTORY_SAVE_INTERVAL = 4000
let lastHistorySavedAt = 0
let lastSavedProgress = -1

function syncReadLaterState() {
  if (!article.value?.slug) return
  readLaterOn.value = isSaved(article.value.slug)
}

function toggleReadLater() {
  if (!article.value?.slug) return
  readLaterOn.value = toggleSaved({ slug: article.value.slug, title: article.value.title })
  ElMessage.success(readLaterOn.value ? '已加入稍后再读' : '已从稍后再读移除')
}

function saveReadingHistory(force = false) {
  if (!article.value?.slug || needsPassword.value) return
  const now = Date.now()
  const pct = Math.round(progress.value)
  if (!force && now - lastHistorySavedAt < HISTORY_SAVE_INTERVAL && Math.abs(pct - lastSavedProgress) < 5) {
    return
  }
  lastHistorySavedAt = now
  lastSavedProgress = pct
  recordHistory({ slug: article.value.slug, title: article.value.title, progress: pct })
}

// 窄屏弹层与视口左右边保持 16px：EP 默认 preventOverflow padding 为 0，
// 390 下设置面板 bottom-start 对齐 Aa 后右边缘正好压到 390（贴屏、圆角被裁）
const panelPopperOptions = {
  modifiers: [
    { name: 'preventOverflow', options: { padding: { top: 0, right: 16, bottom: 0, left: 16 } } }
  ]
}

// 每个主题附上圆点色：掘金主题从自带 CSS 提取并 memoize，自定义主题用 API 返回的 css，
// 内置主题用静态映射（minimal = 站点主色 CSS 变量），提不出色时回落中性灰
const themeOptionsDotted = computed(() =>
  themeGroups.value.map((group) => ({
    ...group,
    options: group.options.map((item) => ({
      ...item,
      dot: getThemeDotColor(item.key, customThemes.value.find((t) => t.key === item.key)?.css || '')
    }))
  }))
)

const filteredThemeGroups = computed(() => {
  const kw = themeFilter.value.trim().toLowerCase()
  if (!kw) return themeOptionsDotted.value
  return themeOptionsDotted.value
    .map((group) => ({
      ...group,
      options: group.options.filter(
        (item) => item.name.toLowerCase().includes(kw) || item.key.toLowerCase().includes(kw)
      )
    }))
    .filter((group) => group.options.length)
})

// 触发按钮展示当前主题（找不到时按 key 兜底，如作者删了自定义主题）
const currentThemeOption = computed(() => {
  for (const group of themeOptionsDotted.value) {
    const hit = group.options.find((item) => item.key === theme.value)
    if (hit) return hit
  }
  return {
    key: theme.value,
    name: theme.value,
    dot: getThemeDotColor(theme.value, customThemes.value.find((t) => t.key === theme.value)?.css || '')
  }
})

function selectTheme(key) {
  if (theme.value !== key) {
    theme.value = key
    // 持久化只挂显式选择，纪律同前：watch(theme) 会把 load() 的初始化赋值写进全局偏好
    onReaderThemeChange(key)
  }
  themePanelVisible.value = false
}

// 相关知识页来自正文中的 [[wiki:slug]] 显式链接；汇入知识库不会自动建立关联
const graphRelationCount = computed(() => {
  const current = article.value
  if (!current) return 0
  return (current.relatedWiki?.length || 0) + (current.relatedPosts?.length || 0) + (current.backlinks?.length || 0)
})

const hasRelatedWiki = computed(() => Boolean(article.value?.relatedWiki?.length))
const hasRelatedPosts = computed(() => Boolean(article.value?.relatedPosts?.length))
const hasRelated = computed(() => hasRelatedWiki.value || hasRelatedPosts.value)
// 读者不显示空关系提示，避免覆盖绝大多数文章造成噪音
const showAuthorWikiHint = computed(
  () => userStore.isAdmin && Boolean(article.value) && !hasRelatedWiki.value
)

// 授权掘金主题用绝对 px 钉死字号（如 p{14px}、h1{30px}），读者字号档无法通过根字号生效。
// 注入前把主题里的 font-size:Npx 改写成 calc(Npx * var(--reader-text-scale, 1))：
// 标准档 scale 恒为 1 → 与历史基线逐像素一致；其它档整体缩放，标题层级不变。
// 只作用于文章页注入的主题 CSS，不影响编辑器的同主题预览（共享 blogThemes.js 不动）。
// licensed Juejin themes pin absolute px font sizes; rewrite them to scale with the
// reader's font-size preference (scale=1 at standard → pixel-identical baseline)
const scalePinnedFontSizes = (css) =>
  css.replace(
    /font-size\s*:\s*([0-9]+(?:\.[0-9]+)?)px/g,
    (_, n) => `font-size:calc(${n}px * var(--reader-text-scale, 1))`
  )

const customThemeCss = computed(() => {
  if (isJuejinTheme(theme.value)) return scalePinnedFontSizes(buildJuejinThemeCSS(theme.value))
  const custom = customThemes.value.find((t) => t.key === theme.value)
  if (!custom?.css) return ''
  return `@scope (.blog-article[data-theme="${custom.key}"]) { ${custom.css} }`
})

// 读者主题偏好是全站 key：在任一文章选择的主题带到其它文章（含系列连读切篇，不再跳变）；
// 旧版按文章存储的 blog_theme:<slug> 仅作迁移期读取兜底，不再写入
// reader theme preference is global: the chosen theme carries across articles (incl. series nav);
// legacy per-article keys are read as a migration fallback but no longer written
const READER_THEME_KEY = 'blog_theme'
const storageKey = computed(() => `blog_theme:${route.params.slug}`)
const accessStorageKey = computed(() => `blog_access:${route.params.slug}`)

// 代码高亮主题：作者在后台选择，读者切换正文主题时重新作用域注入
let codeThemeSeq = 0
async function applyArticleCodeTheme() {
  const codeKey = article.value?.codeTheme || ''
  const themeKey = theme.value || ''
  const id = 'blog-code-theme-article'
  const seq = ++codeThemeSeq
  document.getElementById(id)?.remove()
  if (!codeKey) return
  const css = await loadCodeThemeCSS(codeKey)
  if (seq !== codeThemeSeq) return
  if (!css) return
  const styleEl = document.createElement('style')
  styleEl.id = id
  // 追加到 body 末尾，保证在正文主题样式之后生效（作者选择的代码主题优先）
  styleEl.textContent = `[data-theme="${themeKey}"] {\n${css}\n}`
  document.body.appendChild(styleEl)
}

watch([theme, () => article.value?.codeTheme], () => nextTick(applyArticleCodeTheme))

function onToc(items) {
  toc.value = items
  setupTocObserver()
}

// --- 目录当前章节高亮（IntersectionObserver 触发 + 单次几何计算；无新增 scroll 监听） ---
// 命中线 = 顶栏下沿 96px：取最后一个已越过该线的标题；顶部无命中时保持第一项，
// 文末由 updateProgress 兜到最后一节。几何计算只在 IO 回调与既有 passive scroll 节奏里做。
const activeHeadingId = ref('')
let headingEls = []
let tocObserver = null

function teardownTocObserver() {
  tocObserver?.disconnect()
  tocObserver = null
  headingEls = []
}

function syncActiveHeading() {
  if (!headingEls.length) return
  let candidate = headingEls[0].id
  for (const el of headingEls) {
    if (el.getBoundingClientRect().top <= 96) candidate = el.id
    else break
  }
  activeHeadingId.value = candidate
}

function setupTocObserver() {
  teardownTocObserver()
  // level-1 条目在目录里是 display:none（作者保留的差异标题），高亮只用可见条目
  const items = toc.value.filter((item) => item.level !== 1)
  if (!items.length) {
    activeHeadingId.value = ''
    return
  }
  // 页面顶部默认高亮第一项；滚到底由 updateProgress 兜到最后一节
  activeHeadingId.value = items[0].id
  headingEls = items.map((item) => document.getElementById(item.id)).filter(Boolean)
  if (!headingEls.length || typeof IntersectionObserver === 'undefined') return
  tocObserver = new IntersectionObserver(syncActiveHeading, {
    rootMargin: '-88px 0px -70% 0px',
    threshold: 0
  })
  headingEls.forEach((el) => tocObserver.observe(el))
}

function jump(id) {
  document.getElementById(id)?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

function updateProgress() {
  const doc = document.documentElement
  const max = doc.scrollHeight - window.innerHeight
  progress.value = max > 0 ? Math.min(100, Math.max(0, (window.scrollY / max) * 100)) : 0
  // 阅读历史：与滚动同节奏，内部按 4s / 5% 节流
  saveReadingHistory()
  // 复用现有 passive scroll 节奏同步当前章节（纯几何读，不写样式）
  syncActiveHeading()
  // 滚到文末固定高亮最后一节（短文/不可滚动页面不触发）
  if (max > 8 && window.scrollY >= max - 2 && headingEls.length) {
    activeHeadingId.value = headingEls[headingEls.length - 1].id
  }
  updateTocFabVisibility()
}

async function loadThemes() {
  try {
    const res = await blogApi.themes()
    if (res.code === 0) customThemes.value = res.data || []
  } catch (e) {
    console.error('[blog] load themes failed', e)
  }
}

// --- AI 生成（每日热点日报）标记：动态 robots noindex，卸载/切篇时移除 ---
const NOINDEX_META_ID = 'blog-ai-noindex'

function syncNoindexMeta() {
  const ai = Boolean(article.value?.aiGenerated)
  let el = document.getElementById(NOINDEX_META_ID)
  if (ai && !el) {
    el = document.createElement('meta')
    el.id = NOINDEX_META_ID
    el.setAttribute('name', 'robots')
    el.setAttribute('content', 'noindex')
    document.head.appendChild(el)
  } else if (!ai && el) {
    el.remove()
  }
}

function removeNoindexMeta() {
  document.getElementById(NOINDEX_META_ID)?.remove()
}

// --- 热点锚点跳转（/hotspot → 日报对应条目）：内容渲染完成后定位 + 2s 渐隐高亮 ---
let anchorFlashTimer = null

// 空锚点 <a> 不可见（marked 还会把它包进空 <p>）：向上/向后走找到最近的可视块做定位与高亮
function visibleAnchorTarget(el) {
  if (el.offsetHeight > 0) return el
  let node = el
  for (let i = 0; i < 10 && node && node.offsetHeight === 0; i += 1) {
    node = node.nextElementSibling || node.parentElement
  }
  return node || el
}

async function jumpToHotspotAnchor() {
  const hash = route.hash || ''
  if (!hash.startsWith('#hotspot-')) return
  await nextTick()
  // 正文与主题样式注入后再定位，避免字体/图片回流导致偏移
  await new Promise((resolve) => setTimeout(resolve, 350))
  if (!article.value || needsPassword.value) return
  let el = null
  try {
    el = document.getElementById(decodeURIComponent(hash.slice(1)))
  } catch {
    el = null
  }
  if (!el) return
  const target = visibleAnchorTarget(el)
  target.scrollIntoView({ block: 'center' })
  target.classList.add('hotspot-anchor-flash')
  clearTimeout(anchorFlashTimer)
  anchorFlashTimer = setTimeout(() => target.classList.remove('hotspot-anchor-flash'), 2200)
}

async function load() {
  loading.value = true
  error.value = ''
  article.value = null
  toc.value = []
  activeHeadingId.value = ''
  teardownTocObserver()
  seriesOutline.value = []
  seriesLoadFailed.value = false
  needsPassword.value = false
  try {
    const accessToken = sessionStorage.getItem(accessStorageKey.value) || ''
    currentAccessToken.value = accessToken
    const res = await blogApi.get(route.params.slug, accessToken)
    if (res.code === CODE_PASSWORD_REQUIRED) {
      sessionStorage.removeItem(accessStorageKey.value)
      currentAccessToken.value = ''
      needsPassword.value = true
      document.title = '需要密码 - 博客'
      return
    }
    if (res.code !== 0) {
      // 公开接口对不存在/私密统一返回英文 "not found"，读者侧中文化
      // the public API returns "not found" for missing/private articles → localize for readers
      error.value = res.msg === 'not found' ? '文章不存在或已被移除' : (res.msg || '文章不存在')
      return
    }
    article.value = res.data
    syncNoindexMeta()
    if (article.value.series) loadSeriesOutline(article.value.series.slug)
    syncReadLaterState()
    // 打开即计入历史（progress=0），滚动再持续更新
    saveReadingHistory(true)
    const saved = localStorage.getItem(READER_THEME_KEY) || localStorage.getItem(storageKey.value)
    theme.value = saved || article.value.themeKey || 'minimal'
    const articleUrl = absoluteUrl(`/blog/${article.value.slug}`)
    applySeo({
      title: `${article.value.title} - 博客`,
      description: article.value.summary || '',
      canonical: articleUrl,
      image: article.value.coverUrl || '',
      type: 'article',
      jsonLd: articleJsonLd({
        title: article.value.title,
        description: article.value.summary || '',
        image: article.value.coverUrl || '',
        publishedAt: article.value.publishedAt || undefined,
        updatedAt: article.value.updateTime || undefined,
        url: articleUrl
      })
    })
    blogApi.recordView(route.params.slug, accessToken).catch(() => {})
    jumpToHotspotAnchor()
  } catch (e) {
    console.error('[blog] load article failed', e)
    error.value = '加载文章失败，请稍后重试'
  } finally {
    loading.value = false
    requestAnimationFrame(updateProgress)
  }
}

async function submitPassword() {
  if (!passwordInput.value) {
    passwordError.value = '请输入访问密码'
    return
  }
  submitting.value = true
  passwordError.value = ''
  try {
    const res = await blogApi.access(route.params.slug, passwordInput.value)
    if (res.code === 0) {
      sessionStorage.setItem(accessStorageKey.value, res.data.token)
      passwordInput.value = ''
      needsPassword.value = false
      await load()
      return
    }
    if (res.code === CODE_PASSWORD_INVALID) {
      passwordError.value = '密码错误，请重试'
    } else {
      passwordError.value = res.msg || '验证失败'
    }
  } catch (e) {
    console.error('[blog] access failed', e)
    passwordError.value = '验证失败，请稍后重试'
  } finally {
    submitting.value = false
  }
}

// 只在读者显式换主题时持久化：watch(theme) 会把 load() 里按文章 themeKey 的
// 初始化赋值也写进全局偏好，读者访问任何文章都会污染全局选择，覆盖其它文章的作者主题
// persist only on explicit reader change: a plain watcher would also capture the
// per-article themeKey assigned in load(), contaminating the global preference
function onReaderThemeChange(value) {
  try {
    localStorage.setItem(READER_THEME_KEY, value)
  } catch {
    // localStorage 不可用时忽略
  }
}

// --- 阅读设置（字号 + 行距）：全局偏好 key `blog_reading`，全站文章生效 ---
// 持久化只挂设置控件的 change / 恢复默认按钮，绝不挂 watch：
// watch 会把默认值初始化写进偏好（默认值语义=不落盘，与 READER_THEME_KEY 同款）
const READING_KEY = 'blog_reading'
// 「标准」= 站点基线（themes.scss 的 --blog-font-size/--blog-line-height），
// 选择标准时不注入任何覆盖变量 → 默认态与历史版本逐像素一致
// "standard" = site baseline; choosing it binds NO override vars → pixel-identical default
const READING_DEFAULT = { fs: 'md', lh: 'normal' }
const READING_FS = { sm: 15, md: null, lg: 18.5, xl: 20 }
const READING_LH = { tight: 1.65, normal: null, loose: 2 }
const readerFsOptions = [
  { label: '小', value: 'sm' },
  { label: '标准', value: 'md' },
  { label: '大', value: 'lg' },
  { label: '特大', value: 'xl' }
]
const readerLhOptions = [
  { label: '紧凑', value: 'tight' },
  { label: '标准', value: 'normal' },
  { label: '宽松', value: 'loose' }
]

function readReadingPrefs() {
  try {
    const raw = localStorage.getItem(READING_KEY)
    if (!raw) return { ...READING_DEFAULT }
    const parsed = JSON.parse(raw)
    return {
      fs: parsed?.fs in READING_FS ? parsed.fs : READING_DEFAULT.fs,
      lh: parsed?.lh in READING_LH ? parsed.lh : READING_DEFAULT.lh
    }
  } catch {
    return { ...READING_DEFAULT }
  }
}

const readerPrefs = ref(readReadingPrefs())

// 仅正文渲染容器（MarkdownViewer 根节点 .blog-article）消费，不碰摘要/评论区
// 标准档（fs/lh 为 null）不绑定变量：字号行距回退 themes.scss 基线（桌面 17px/1.85、移动 16px/1.8），
// 默认态与历史版本逐像素一致；--reader-text-scale 供绝对 px 主题的 font-size 换算使用
// standard tier binds nothing: baseline from themes.scss applies untouched (no visual shift)
const articleMainStyle = computed(() => {
  const style = {}
  const fs = READING_FS[readerPrefs.value.fs]
  const lh = READING_LH[readerPrefs.value.lh]
  if (fs != null) style['--reader-fs'] = `${fs}px`
  if (lh != null) style['--reader-lh'] = `${lh}`
  if (fs != null) style['--reader-text-scale'] = `${Math.round((fs / 16) * 10000) / 10000}`
  // 掘金主题代码块另有更高优先级的本地规则（见样式区），保持同一比例避免双重缩放
  if (fs != null) style['--reader-code-scale'] = style['--reader-text-scale']
  return style
})

function persistReadingPrefs() {
  try {
    localStorage.setItem(READING_KEY, JSON.stringify({ fs: readerPrefs.value.fs, lh: readerPrefs.value.lh }))
  } catch {
    // localStorage 不可用时忽略
  }
}

// 恢复默认 = 删除偏好 key（而不是把默认值写进去），下次进入仍是「默认态」
function resetReadingPrefs() {
  readerPrefs.value = { ...READING_DEFAULT }
  try {
    localStorage.removeItem(READING_KEY)
  } catch {
    // localStorage 不可用时忽略
  }
}

// --- 阅读设置面板可视化档位（仅面板展示，不影响正文实际取值） ---
// A 字形按档位视觉字号渲染：md 与 lg 档位差 2.5px，避免视觉上过近
const fsVisualPx = { sm: 13, md: 15.5, lg: 18, xl: 20.5 }
// 行距线条图标的行间距（紧凑/标准/宽松）
const lhVisualGap = { tight: 2.5, normal: 4.5, loose: 7 }

// 档位点击：先改值再持久化（persistReadingPrefs 读 readerPrefs 现值），
// 与旧 el-segmented 的 @change 纪律一致：只在显式选择时落盘，全组件无 watch
function setReaderPref(key, value) {
  if (readerPrefs.value[key] === value) return
  readerPrefs.value[key] = value
  persistReadingPrefs()
}

// --- ≤1024px 目录抽屉 + 右下悬浮钮 ---
const tocDrawerVisible = ref(false)
const tocFabRef = ref(null)

// --- 划词提问：选中正文 8–2000 字后，在选区上方浮出「问 AI 这段」 ---
const SELECTION_MIN_RUNES = 8
const SELECTION_MAX_RUNES = 2000
const companionRef = ref(null)
const selectionAsk = reactive({ visible: false, x: 0, y: 0, text: '' })

function hideSelectionAsk() {
  selectionAsk.visible = false
}

function onSelectionEnd() {
  const sel = window.getSelection()
  if (!sel || sel.isCollapsed) {
    hideSelectionAsk()
    return
  }
  const text = sel.toString().replace(/\s+/g, ' ').trim()
  if (text.length < SELECTION_MIN_RUNES || text.length > SELECTION_MAX_RUNES) {
    hideSelectionAsk()
    return
  }
  const root = document.querySelector('.article-main .blog-article')
  if (!root) {
    hideSelectionAsk()
    return
  }
  const range = sel.getRangeAt(0)
  if (!root.contains(range.commonAncestorContainer)) {
    hideSelectionAsk()
    return
  }
  const rect = range.getBoundingClientRect()
  if (!rect || (!rect.width && !rect.height)) {
    hideSelectionAsk()
    return
  }
  selectionAsk.text = text
  selectionAsk.x = Math.min(window.innerWidth - 96, Math.max(12, rect.left + rect.width / 2 - 48))
  selectionAsk.y = Math.max(72, rect.top - 44)
  selectionAsk.visible = true
}

function onSelectionAskKeydown(event) {
  if (event.key !== 'Escape') return
  hideSelectionAsk()
  // Escape 后选区可能仍在，keyup 会再次触发显示；一并清掉
  window.getSelection()?.removeAllRanges()
}

function askSelectedText() {
  const text = selectionAsk.text
  hideSelectionAsk()
  window.getSelection()?.removeAllRanges()
  companionRef.value?.openWithQuote?.(text)
}

const onSelectionTouchEnd = () => {
  // 等系统选中完成后再读取 range
  setTimeout(onSelectionEnd, 60)
}

// 抽屉是无障碍模态：展开完成后把焦点送到第一个目录项，关闭后还给悬浮钮
function focusTocDrawer() {
  const drawer = document.querySelector('.blog-toc-drawer')
  const first = drawer?.querySelector('a, button')
  first?.focus?.()
}

watch(tocDrawerVisible, (open) => {
  if (!open) tocFabRef.value?.focus?.()
})
const tocFabHidden = ref(false)
const tocNarrowQuery = window.matchMedia('(max-width: 1024px)')
const tocNarrow = ref(tocNarrowQuery.matches)

function syncTocNarrow(e) {
  tocNarrow.value = e.matches
  // 放大到桌面时抽屉与悬浮钮一并退场，aside 顶上
  if (!e.matches) tocDrawerVisible.value = false
}

// 点击目录项：先关抽屉（过渡会打断 scrollIntoView）再定位
async function jumpFromDrawer(id) {
  tocDrawerVisible.value = false
  await nextTick()
  jump(id)
}

// 悬浮钮与文末区块（相关推荐/系列上下篇/footer）重叠时淡出，避免遮住正文末尾
function updateTocFabVisibility() {
  if (!tocNarrow.value || !article.value) {
    tocFabHidden.value = false
    return
  }
  const fabBottom = window.innerHeight - 88
  const fabTop = fabBottom - 48
  const zones = document.querySelectorAll('.related-section, .series-nav, .article-footer')
  let hit = false
  zones.forEach((el) => {
    const rect = el.getBoundingClientRect()
    if (rect.top < fabBottom + 8 && rect.bottom > fabTop - 8) hit = true
  })
  tocFabHidden.value = hit
}

// --- 正文图片灯箱：.article-main 点击委托，命中 .blog-article img（不在链接内）才打开 ---
const lightboxVisible = ref(false)
const lightboxImages = ref([])
const lightboxIndex = ref(0)

// 记住触发灯箱的图片，关闭后把焦点还给它（键盘用户不会丢上下文）
let lightboxTrigger = null

function openLightboxWith(img, container) {
  const nodes = Array.from(container.querySelectorAll('.blog-article img')).filter((el) => el.getAttribute('src'))
  const idx = nodes.indexOf(img)
  if (idx < 0) return
  lightboxTrigger = img
  lightboxImages.value = nodes.map((el) => ({ src: el.currentSrc || el.src, alt: el.alt || '' }))
  lightboxIndex.value = idx
  lightboxVisible.value = true
}

function onArticleMainClick(e) {
  const target = e.target
  if (!(target instanceof Element)) return
  const img = target.closest('.blog-article img')
  // a > img 保持原生链接跳转语义，不弹灯箱
  if (!img || img.closest('a')) return
  const container = e.currentTarget
  if (!(container instanceof Element)) return
  openLightboxWith(img, container)
}

// 键盘：正文图片可聚焦，Enter/Space 等同点击
function onArticleMainKeydown(e) {
  if (e.key !== 'Enter' && e.key !== ' ') return
  const target = e.target
  if (!(target instanceof Element)) return
  const img = target.closest('.blog-article img')
  if (!img || img.closest('a')) return
  const container = e.currentTarget
  if (!(container instanceof Element)) return
  e.preventDefault()
  openLightboxWith(img, container)
}

// 渲染后给正文图片补可访问属性（灯箱入口对键盘可见）
async function decorateArticleImages() {
  await nextTick()
  const root = document.querySelector('.article-main .blog-article')
  if (!root) return
  root.querySelectorAll('img').forEach((img) => {
    if (img.closest('a')) return
    if (!img.hasAttribute('tabindex')) img.setAttribute('tabindex', '0')
    img.setAttribute('role', 'button')
    img.setAttribute('aria-label', img.alt ? `查看图片：${img.alt}` : '查看图片')
  })
}

watch(lightboxVisible, async (visible) => {
  if (!visible && lightboxTrigger) {
    await nextTick()
    if (lightboxTrigger.isConnected) lightboxTrigger.focus()
    lightboxTrigger = null
  }
})

watch(() => route.params.slug, () => {
  window.scrollTo({ top: 0 })
  load()
})

onMounted(() => {
  window.addEventListener('scroll', updateProgress, { passive: true })
  document.addEventListener('mouseup', onSelectionEnd)
  document.addEventListener('keyup', onSelectionEnd)
  document.addEventListener('touchend', onSelectionTouchEnd)
  window.addEventListener('keydown', onSelectionAskKeydown, true)
  window.addEventListener('scroll', hideSelectionAsk, { passive: true })
  tocNarrowQuery.addEventListener('change', syncTocNarrow)
  window.addEventListener('keydown', onPanelEscKeydown)
  loadThemes()
  load()
})

onBeforeUnmount(() => {
  window.removeEventListener('scroll', updateProgress)
  // 离开前落一次最终进度（节流窗口内最后一次可能未写）
  saveReadingHistory(true)
  document.removeEventListener('mouseup', onSelectionEnd)
  document.removeEventListener('keyup', onSelectionEnd)
  document.removeEventListener('touchend', onSelectionTouchEnd)
  window.removeEventListener('keydown', onSelectionAskKeydown, true)
  window.removeEventListener('scroll', hideSelectionAsk)
  tocNarrowQuery.removeEventListener('change', syncTocNarrow)
  window.removeEventListener('keydown', onPanelEscKeydown)
  teardownTocObserver()
  // 作废仍在等待的复制结果，避免卸载后再起复位计时器
  shareSeq += 1
  resetShareTimer()
  // AI 日报：卸载时移除动态注入的 robots noindex 与锚点高亮计时器
  clearTimeout(anchorFlashTimer)
  removeNoindexMeta()
  clearSeo()
  document.title = 'Txing AI'
  document.getElementById('blog-code-theme-article')?.remove()
})
</script>

<style scoped>
.detail-page {
  flex: 1;
  min-height: calc(100vh - 64px);
  padding: 56px 24px 120px;
  background-color: var(--bp-bg-page);
  background-image: radial-gradient(
    720px 300px at 50% -8%,
    color-mix(in srgb, var(--el-color-primary) 5%, transparent),
    transparent 72%
  );
}

.detail-container {
  display: flex;
  align-items: flex-start;
  justify-content: center;
  gap: 56px;
  max-width: var(--bp-container);
  margin: 0 auto;
}

.article-main {
  width: 100%;
  max-width: var(--bp-article);
  min-width: 0;
  /* 读者覆盖变量由内联 style 注入；「标准」档不注入，这里不给兜底值，
     让字号/行距回退 themes.scss 基线（17px/1.85），默认态与历史版本逐像素一致 */
  /* reader override vars come from inline style only; the "standard" tier injects
     nothing so font/line-height fall back to the themes.scss baseline untouched */
}

/* 读者偏好仅作用于正文渲染容器；主题内标题/代码块都是 em 相对值，随根字号自然缩放 */
/* 正文图片可聚焦（灯箱入口）：键盘用户需要看得见焦点 */
.article-main :deep(.blog-article img[role='button']:focus-visible) {
  outline: 2px solid var(--bp-accent);
  outline-offset: 4px;
  border-radius: 4px;
}

/* 划词提问按钮：固定定位在选区上方，不参与正文排版 */
.ask-selection-btn {
  position: fixed;
  z-index: 40;
  padding: 6px 12px;
  border: 1px solid var(--bp-accent-line);
  border-radius: 999px;
  background: var(--bp-surface, #fff);
  color: var(--bp-accent-text, var(--el-color-primary));
  font-size: 12.5px;
  cursor: pointer;
  box-shadow: 0 6px 18px rgba(15, 23, 42, 0.14);
  transition: transform var(--bp-ease), box-shadow var(--bp-ease);
}

.ask-selection-btn:hover {
  transform: translateY(-1px);
  box-shadow: 0 10px 24px rgba(15, 23, 42, 0.18);
}

.ask-selection-btn:focus-visible {
  outline: 2px solid var(--bp-accent);
  outline-offset: 2px;
}

.article-main :deep(.blog-article) {
  font-size: var(--reader-fs, var(--blog-font-size, 17px));
  line-height: var(--reader-lh, var(--blog-line-height, 1.85));
}

/* 目录锚点偏移：顶栏 64 + 呼吸 = 88px（只作用于文章页，编辑器预览不受影响） */
.article-main :deep(.blog-article h1),
.article-main :deep(.blog-article h2),
.article-main :deep(.blog-article h3) {
  scroll-margin-top: 88px;
}

/* 掘金主题第三方样式把代码字号钉在 12px：乘以读者字号相对基准的比例跟随缩放（默认档=12px 不变） */
.article-main :deep([data-theme^='jj-'] pre > code) {
  font-size: calc(12px * var(--reader-code-scale, 1));
}

/* 授权主题 h1 用 width:max-content 做居中装饰；长标题在窄屏会超出容器被裁切。
   fit-content + max-width:100% 保留短标题的装饰居中，长标题可换行；伪元素装饰裁到标题框内 */
/* some Juejin themes pin h1 to width:max-content (decorative underline); long titles are
   clipped on narrow screens. fit-content + max-width lets them wrap */
.article-main :deep(.blog-article[data-theme^='jj-'] h1) {
  width: fit-content;
  max-width: 100%;
  overflow: hidden;
}

.error-wrap {
  display: block;
  max-width: 760px;
}

.password-wrap {
  display: block;
  max-width: 460px;
}

.password-card {
  border-radius: 18px;
  text-align: center;
  padding: 18px 8px;
}

.lock-icon {
  font-size: 34px;
  margin-top: 6px;
}

.password-card h2 {
  margin: 12px 0 0;
  font-size: 22px;
  color: var(--el-text-color-primary);
}

.password-card p {
  margin: 10px 0 0;
  font-size: 14px;
  color: var(--el-text-color-secondary);
}

.password-input {
  margin-top: 22px;
}

.password-error {
  color: var(--el-color-danger) !important;
  font-size: 13px !important;
}

.unlock-btn {
  width: 100%;
  margin-top: 20px;
}

/* --- 面包屑 / 头图元信息（科技极简：等宽元信息 + 大标题） --- */
.article-topbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--bp-space-4);
  margin-bottom: var(--bp-space-6);
}

.article-breadcrumb {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  font-family: var(--bp-mono);
  font-size: 11.5px;
  letter-spacing: 0.06em;
  color: var(--bp-text-faint);
}

.article-breadcrumb a {
  color: var(--bp-text-muted);
  text-decoration: none;
  transition: color var(--bp-ease);
}

.article-breadcrumb a:hover {
  color: var(--bp-accent-text);
}

.crumb-sep {
  opacity: 0.55;
}

.crumb-current {
  color: var(--bp-text-faint);
}

.article-header {
  margin-bottom: var(--bp-space-8);
}

/* AI 生成 · 每日热点 标签（与博客卡片标签同一套主色淡染语言） */
.ai-gen-flag {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 12px;
  margin-bottom: var(--bp-space-3);
  border: 1px solid var(--bp-accent-line);
  border-radius: var(--bp-radius-pill);
  background: var(--bp-accent-soft);
  color: var(--bp-accent-text);
  font-family: var(--bp-mono);
  font-size: 11.5px;
  letter-spacing: 0.04em;
}

.ai-gen-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--bp-accent-text);
  box-shadow: 0 0 6px color-mix(in srgb, var(--el-color-primary) 60%, transparent);
}

/* 热点锚点跳转的渐隐高亮：主色淡染 2s 退出，亮暗都用 color-mix 保证可见 */
.article-main :deep(.hotspot-anchor-flash) {
  animation: hotspot-anchor-flash 2s ease-out both;
  border-radius: 6px;
}

@keyframes hotspot-anchor-flash {
  0% {
    background-color: color-mix(in srgb, var(--el-color-primary) 28%, transparent);
    box-shadow: 0 0 0 8px color-mix(in srgb, var(--el-color-primary) 16%, transparent);
  }
  100% {
    background-color: transparent;
    box-shadow: 0 0 0 8px transparent;
  }
}

@media (prefers-reduced-motion: reduce) {
  .article-main :deep(.hotspot-anchor-flash) {
    animation: none;
    background-color: color-mix(in srgb, var(--el-color-primary) 14%, transparent);
  }
}

.article-meta {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: var(--bp-space-3);
  font-family: var(--bp-mono);
  font-size: 12px;
  letter-spacing: 0.02em;
  color: var(--bp-text-faint);
  font-variant-numeric: tabular-nums;
}

.dot {
  opacity: 0.5;
}

.series-link a {
  color: var(--bp-accent-text);
  text-decoration: none;
}

/* 系列连载卡：主色淡背景必须用 color-mix（--el-color-primary-rgb 是坏值），暗色随 --bp-surface 反转 */
.series-card {
  display: block;
  margin-bottom: var(--bp-space-6);
  padding: 14px 18px 12px;
  border-radius: var(--bp-radius-card);
  background: color-mix(in srgb, var(--el-color-primary) 4%, var(--bp-surface));
  border: 1px solid var(--bp-accent-line);
  border-left: 3px solid var(--bp-accent);
  text-decoration: none;
  transition: border-color var(--bp-ease), transform var(--bp-ease);
}

.series-card:hover {
  transform: translateY(-2px);
  border-color: color-mix(in srgb, var(--el-color-primary) 54%, transparent);
  border-left-color: var(--bp-accent);
}

.series-card-row {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 12px;
}

.series-card-title {
  min-width: 0;
  font-size: 15px;
  font-weight: 600;
  color: var(--bp-accent-text);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.series-card-more {
  flex-shrink: 0;
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 13px;
  color: var(--el-text-color-secondary);
  transition: color 0.2s ease;
}

.series-card:hover .series-card-more {
  color: var(--bp-accent-text);
}

.series-card:hover .series-card-more .arrow-icon {
  transform: translateX(3px);
}

.series-card-meta {
  margin-top: 6px;
  font-size: 12.5px;
  color: var(--el-text-color-secondary);
}

.series-card-progress {
  margin-top: 10px;
  height: 4px;
  border-radius: 999px;
  background: color-mix(in srgb, var(--el-color-primary) 12%, transparent);
  overflow: hidden;
}

.series-card-progress-fill {
  display: block;
  height: 100%;
  border-radius: 999px;
  background: var(--el-color-primary);
  transition: width 0.3s ease;
}

.article-title {
  margin: var(--bp-space-4) 0 0;
  font-size: clamp(30px, 4.4vw, 40px);
  line-height: 1.15;
  font-weight: 680;
  letter-spacing: -0.02em;
  color: var(--bp-text);
  overflow-wrap: anywhere;
}

.article-summary {
  margin: var(--bp-space-4) 0 0;
  font-size: 16px;
  line-height: 1.75;
  color: var(--bp-text-muted);
}

.article-tags {
  display: flex;
  flex-wrap: wrap;
  gap: var(--bp-space-3);
  margin-top: var(--bp-space-4);
}

.article-tag {
  font-family: var(--bp-mono);
  font-size: 11.5px;
  letter-spacing: 0.02em;
  color: var(--bp-text-faint);
  text-decoration: none;
  transition: color var(--bp-ease);
}

.article-tag:hover {
  color: var(--bp-accent-text);
}

/* header 右侧工具簇：正文主题 + 阅读设置 + 复制链接，同族胶囊触发按钮 */
.article-actions-tools {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  justify-content: flex-end;
  gap: var(--bp-space-2);
  flex-shrink: 0;
}

/* 胶囊触发按钮：等宽小字 + 细线描边，hover 主色提亮；主题/Aa/复制链接三枚同族 */
.reader-pill-btn {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  height: 32px;
  padding: 0 12px 0 10px;
  border: 1px solid var(--bp-line-strong);
  border-radius: var(--bp-radius-pill);
  background: color-mix(in srgb, var(--bp-surface) 72%, transparent);
  font-family: var(--bp-mono);
  font-size: 12px;
  letter-spacing: 0.02em;
  color: var(--bp-text-muted);
  cursor: pointer;
  transition: border-color var(--bp-ease), color var(--bp-ease), background var(--bp-ease), box-shadow var(--bp-ease);
}

.reader-pill-btn:hover,
.reader-pill-btn.is-open {
  border-color: var(--bp-accent-line);
  color: var(--bp-accent-text);
  background: color-mix(in srgb, var(--el-color-primary) 6%, var(--bp-surface));
}

.reader-pill-btn:focus-visible {
  outline: 2px solid var(--bp-accent);
  outline-offset: 2px;
}

.reader-pill-btn.is-open {
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--el-color-primary) 12%, transparent);
}

/* 主题触发：双色圆点（主题主色实心 + 同色细环） */
.theme-trigger-dot {
  width: 12px;
  height: 12px;
  border-radius: 50%;
  background: var(--dot-c, #9ca3af);
  box-shadow: 0 0 0 2px color-mix(in srgb, var(--dot-c, #9ca3af) 30%, transparent);
}

.reader-pill-chevron {
  color: var(--bp-text-faint);
  transition: transform var(--bp-ease);
}

.reader-pill-btn:hover .reader-pill-chevron,
.reader-pill-btn.is-open .reader-pill-chevron {
  color: var(--bp-accent-text);
}

.reader-pill-btn.is-open .reader-pill-chevron {
  transform: rotate(180deg);
}

/* 「Aa」字形按钮：衬线体，与主题胶囊同尺寸 */
.reader-aa-btn {
  font-family: Georgia, 'Times New Roman', serif;
  font-size: 13.5px;
  font-weight: 600;
  letter-spacing: 0;
  padding: 0 11px;
}

/* 「编辑」：仅作者（管理员）可见，主色细描边与阅读工具区分 */
.edit-article-btn {
  color: var(--bp-accent-text);
  border-color: var(--bp-accent-line);
  background: color-mix(in srgb, var(--el-color-primary) 6%, var(--bp-surface));
}

.edit-article-btn:hover {
  border-color: var(--el-color-primary);
  color: var(--el-color-primary);
  background: color-mix(in srgb, var(--el-color-primary) 11%, var(--bp-surface));
}

.edit-article-btn .el-icon {
  color: currentColor;
}

/* 「复制链接」图标按钮：与 Aa 同尺寸的方形胶囊，图标继承 currentColor */
.reader-share-btn {
  width: 32px;
  padding: 0;
  justify-content: center;
  /* 亮色下用深一档语义色，保证图标与浅底 ≥3:1（EP 默认 success/danger 偏亮） */
  --share-ok: #15803d;
  --share-fail: #b91c1c;
}

.reader-share-icon {
  color: currentColor;
}

/* 成功/失败只在按钮自身短暂换色，不弹全局提示 */
.reader-share-btn.is-copied {
  border-color: color-mix(in srgb, var(--share-ok) 50%, transparent);
  background: color-mix(in srgb, var(--share-ok) 8%, var(--bp-surface));
  color: var(--share-ok);
}

.reader-share-btn.is-failed {
  border-color: color-mix(in srgb, var(--share-fail) 50%, transparent);
  background: color-mix(in srgb, var(--share-fail) 8%, var(--bp-surface));
  color: var(--share-fail);
}

/* 暗色底提升亮度：EP 语义色在 #141414 上对比度更足 */
html.dark .reader-share-btn {
  --share-ok: var(--el-color-success);
  --share-fail: var(--el-color-danger);
}

/* 稍后再读：图标宽度与分享/打印一致；已收藏用主色底，状态一眼可辨 */
.reader-save-btn {
  width: 32px;
  padding: 0;
  justify-content: center;
}

.reader-save-btn.is-saved {
  border-color: color-mix(in srgb, var(--el-color-primary) 45%, transparent);
  background: color-mix(in srgb, var(--el-color-primary) 10%, var(--bp-surface));
  color: var(--el-color-primary);
}



/* 封面失败占位：与本地 1200×630 封面同比例，容器高度稳定（无破图/alt 文本） */


.related-section {
  margin-top: var(--bp-space-16);
  padding-top: var(--bp-space-6);
  border-top: 1px solid var(--bp-line);
  display: flex;
  flex-direction: column;
  gap: var(--bp-space-6);
}

.related-title {
  font-family: var(--bp-mono);
  font-size: 11.5px;
  letter-spacing: 0.12em;
  text-transform: uppercase;
  color: var(--bp-text-faint);
  margin-bottom: 10px;
}

.related-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.related-chip {
  padding: 5px 12px;
  border-radius: var(--bp-radius-pill);
  font-size: 12.5px;
  color: var(--bp-accent-text);
  background: var(--bp-accent-soft);
  border: 1px solid var(--bp-accent-line);
  text-decoration: none;
  transition: background var(--bp-ease), transform var(--bp-ease);
}

.related-chip:hover {
  transform: translateY(-2px);
  background: color-mix(in srgb, var(--el-color-primary) 16%, transparent);
}

.related-posts {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.related-post {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  width: fit-content;
  font-size: 14px;
  color: var(--bp-text-secondary);
  text-decoration: none;
  transition: color var(--bp-ease);
}

.related-post:hover {
  color: var(--bp-accent-text);
}

.related-post span {
  display: inline-flex;
  align-items: center;
  opacity: 0.5;
  transition: opacity var(--bp-ease);
}

.related-post:hover span {
  opacity: 0.9;
}

.related-post:hover .arrow-icon {
  transform: translateX(3px);
}

/* 作者专用提示：低干扰小号文字 */
.author-related-hint {
  margin: 0;
  max-width: 620px;
  font-size: 12.5px;
  line-height: 1.75;
  color: var(--bp-text-faint);
}

.author-related-actions {
  display: inline-flex;
  flex-wrap: wrap;
  gap: 12px;
  margin-left: 8px;
}

.author-related-actions a {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  color: var(--bp-accent-text);
  text-decoration: none;
}

.author-related-actions a:hover {
  text-decoration: underline;
}

.author-related-actions a:hover .arrow-icon {
  transform: translateX(3px);
}

/* 文末上一篇/下一篇：整卡可点、hover 主色描边；仅剩一张卡时居中 */
.series-nav {
  display: flex;
  align-items: stretch;
  gap: var(--bp-space-4);
  margin-top: var(--bp-space-12);
}

.series-nav.single {
  justify-content: center;
}

.series-nav-card {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 6px;
  padding: 14px 18px;
  border-radius: var(--bp-radius-card);
  background: color-mix(in srgb, var(--el-color-primary) 4%, var(--bp-surface));
  border: 1px solid var(--bp-line);
  text-decoration: none;
  transition: border-color var(--bp-ease), transform var(--bp-ease);
}

.series-nav.single .series-nav-card {
  flex: 0 1 420px;
}

.series-nav-card:hover {
  transform: translateY(-2px);
  border-color: var(--bp-accent-line);
}

.series-nav-card.is-next {
  text-align: right;
}

.series-nav-direction {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  font-family: var(--bp-mono);
  font-size: 11.5px;
  letter-spacing: 0.08em;
  color: var(--bp-text-faint);
  transition: color var(--bp-ease);
}

.series-nav-title {
  font-size: 15px;
  font-weight: 600;
  line-height: 1.5;
  color: var(--el-text-color-primary);
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  transition: color 0.2s ease;
}

.series-nav-card:hover .series-nav-direction,
.series-nav-card:hover .series-nav-title {
  color: var(--bp-accent-text);
}

/* 上一篇箭头向左、下一篇箭头向右平移微动效 */
.series-nav-card:not(.is-next):hover .series-nav-direction .arrow-icon {
  transform: translateX(-3px);
}

.series-nav-card.is-next:hover .series-nav-direction .arrow-icon {
  transform: translateX(3px);
}

.series-nav-index {
  font-size: 12px;
  color: var(--el-text-color-placeholder);
}

.article-footer {
  margin-top: var(--bp-space-16);
}

.footer-rule {
  height: 1px;
  background: var(--bp-line);
}

.footer-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding-top: 22px;
}

.back-link {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  color: var(--bp-text-muted);
  text-decoration: none;
  font-size: 14px;
}

.back-link:hover {
  color: var(--bp-accent-text);
}

.back-link:hover .arrow-icon {
  transform: translateX(-3px);
}

.footer-note {
  font-family: var(--bp-mono);
  font-size: 11.5px;
  color: var(--bp-text-faint);
}

.toc-aside {
  position: sticky;
  top: 96px;
  /* 260px 仍满足 720 文章 + 56 间距 + 260 ≤ 1120 容器，正文不会被挤窄 */
  width: 260px;
  flex-shrink: 0;
  padding: 4px 0 4px 20px;
  border-left: 1px solid var(--bp-line);
}

.toc-title {
  font-family: var(--bp-mono);
  font-size: 11.5px;
  letter-spacing: 0.12em;
  text-transform: uppercase;
  color: var(--bp-text-faint);
  margin-bottom: 12px;
}

/* 系列目录：堆在文章目录之上；长系列内部滚动，不把 TOC 顶出视口 */
.series-toc-divider {
  padding-bottom: 16px;
  margin-bottom: 16px;
  border-bottom: 1px solid var(--bp-line);
}

.series-toc-list {
  max-height: min(420px, 45vh);
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.series-toc-item {
  display: flex;
  /* 序号与标题首行基线对齐：两行标题时序号仍贴着第一行 */
  align-items: baseline;
  gap: 8px;
  padding: 6px 8px;
  border-radius: 8px;
  text-decoration: none;
  transition: color var(--bp-ease), background var(--bp-ease);
}

.series-toc-index {
  flex-shrink: 0;
  min-width: 18px;
  font-family: var(--bp-mono);
  font-size: 11.5px;
  color: var(--bp-text-faint);
}

.series-toc-name {
  min-width: 0;
  font-size: 13px;
  line-height: 1.5;
  color: var(--bp-text-muted);
  /* 放宽到两行截断：单行省略号吞掉大半个标题（老板反馈「看不全」），两行基本能放全 */
  display: -webkit-box;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
  overflow: hidden;
  transition: color var(--bp-ease);
}

.series-toc-item:hover .series-toc-index,
.series-toc-item:hover .series-toc-name {
  color: var(--bp-accent-text);
}

.series-toc-item.is-current {
  background: var(--bp-accent-soft);
}

.series-toc-item.is-current .series-toc-index,
.series-toc-item.is-current .series-toc-name {
  color: var(--bp-accent-text);
}

.toc-item {
  position: relative;
  display: block;
  width: 100%;
  padding: 5px 0;
  border: none;
  background: transparent;
  text-align: left;
  font-size: 13px;
  line-height: 1.5;
  color: var(--bp-text-muted);
  cursor: pointer;
  transition: color var(--bp-ease);
}

/* 当前章节：文字色 + 左侧标记（不依赖颜色单通道），并带 aria-current="location" */
.toc-item::before {
  content: '';
  position: absolute;
  left: -12px;
  top: 50%;
  width: 2px;
  height: 0;
  border-radius: 1px;
  background: var(--el-color-primary);
  transform: translateY(-50%);
  transition: height var(--bp-ease);
}

.toc-item.is-active {
  color: var(--bp-accent-text);
  font-weight: 600;
}

.toc-item.is-active::before {
  height: 1.05em;
}

.toc-item:hover {
  color: var(--bp-accent-text);
}

.toc-item.level-1 {
  display: none;
}

.toc-item.level-2 {
  padding-left: 0;
}

.toc-item.level-3 {
  padding-left: 14px;
  font-size: 12.5px;
  color: var(--bp-text-faint);
}

.toc-item.level-3.is-active {
  color: var(--bp-accent-text);
}

/* ≤1024 目录悬浮钮：主色圆钮；与文末区块重叠时淡出（is-hidden 由滚动联动） */
.toc-fab {
  position: fixed;
  right: 16px;
  /* 位于 AI 助手悬浮按钮（right:28 / bottom:28 / 高 48）上方，避免重叠 */
  bottom: 88px;
  z-index: 30;
  width: 48px;
  height: 48px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 0;
  border: none;
  border-radius: 999px;
  cursor: pointer;
  color: #fff;
  background: var(--el-color-primary);
  box-shadow: 0 10px 24px color-mix(in srgb, var(--el-color-primary) 38%, transparent);
  transition: opacity 0.2s ease, visibility 0.2s ease, transform 0.2s ease, box-shadow 0.2s ease;
}

.toc-fab:hover {
  transform: translateY(-2px);
  box-shadow: 0 14px 30px color-mix(in srgb, var(--el-color-primary) 45%, transparent);
}

.toc-fab:focus-visible {
  outline: 2px solid var(--el-color-primary);
  outline-offset: 2px;
}

.toc-fab.is-hidden {
  opacity: 0;
  visibility: hidden;
  pointer-events: none;
}

@media (max-width: 1024px) {
  .toc-aside {
    display: none;
  }
}

@media (max-width: 720px) {
  .detail-page {
    padding: 36px 16px 90px;
  }

  /* 窄屏顶栏工具簇换行，标题占满整行 */
  .article-topbar {
    flex-wrap: wrap;
    gap: var(--bp-space-3);
  }

  .article-actions-tools {
    width: 100%;
    justify-content: flex-start;
  }

  /* 触摸目标 ≥36px：胶囊触发按钮略放大 */
  .reader-pill-btn {
    height: 36px;
  }

  .reader-share-btn {
    width: 36px;
  }

  .article-title {
    font-size: 30px;
  }

  .article-summary {
    font-size: 15px;
  }

  /* 窄屏系列卡与上下篇单列堆叠，避免横向溢出 */
  .series-card {
    margin-bottom: 24px;
    padding: 14px 16px 12px;
  }

  .series-nav {
    flex-direction: column;
    gap: 12px;
    margin-top: 32px;
  }

  .series-nav-card,
  .series-nav.single .series-nav-card {
    flex: none;
    width: 100%;
  }

  .footer-row {
    flex-direction: column;
    align-items: flex-start;
    gap: 8px;
  }
}

</style>

<!-- 抽屉/气泡 teleport 到 body，scoped 样式不可靠：统一非 scoped 前缀类
     （同 HeaderLayout .nav-drawer 模式；暗色用 html.dark & 写法） -->
<style lang="scss">
/* --- ≤1024 目录抽屉 --- */
.blog-toc-drawer {
  // 使用随亮暗反转的 --el-border-color-light（lighter 在项目暗色下不反转）
  --toc-drawer-divider: var(--el-border-color-light);
  // 抽屉 teleport 到 body，无法继承 .blog-public 的 tokens：局部给可读的文本强调色
  --toc-drawer-accent: color-mix(in srgb, var(--el-color-primary) 70%, #0a0a0a);

  background: var(--el-bg-color);

  html.dark & {
    --toc-drawer-accent: var(--el-color-primary);
  }

  .el-drawer__body {
    padding: 0;
    overflow: hidden;
  }

  .blog-toc-drawer-inner {
    height: 100%;
    overflow-y: auto;
    overscroll-behavior: contain;
    padding: 20px 18px calc(24px + env(safe-area-inset-bottom));
  }

  .drawer-toc-title {
    font-size: 12px;
    letter-spacing: 0.14em;
    text-transform: uppercase;
    color: var(--el-text-color-placeholder);
    margin-bottom: 12px;
  }

  .drawer-series-toc.has-divider {
    padding-bottom: 16px;
    margin-bottom: 16px;
    border-bottom: 1px solid var(--toc-drawer-divider);
  }

  .drawer-series-list {
    max-height: min(420px, 45vh);
    overflow-y: auto;
    display: flex;
    flex-direction: column;
    gap: 2px;
  }

  .drawer-series-item {
    display: flex;
    align-items: baseline;
    gap: 8px;
    padding: 7px 8px;
    border-radius: 8px;
    text-decoration: none;
    transition: color 0.2s ease, background 0.2s ease;

    .drawer-series-index {
      flex-shrink: 0;
      min-width: 18px;
      font-family: 'JetBrains Mono', Consolas, monospace;
      font-size: 12px;
      color: var(--el-text-color-placeholder);
    }

    .drawer-series-name {
      min-width: 0;
      font-size: 13px;
      line-height: 1.5;
      color: var(--el-text-color-secondary);
      /* 与桌面 aside 一致：两行截断，避免单行省略号遮住标题 */
      display: -webkit-box;
      -webkit-box-orient: vertical;
      -webkit-line-clamp: 2;
      overflow: hidden;
      transition: color 0.2s ease;
    }

    &:hover,
    &:focus-visible {
      .drawer-series-index,
      .drawer-series-name {
        color: var(--toc-drawer-accent);
      }
    }

    &:focus-visible {
      outline: 2px solid var(--el-color-primary);
      outline-offset: 2px;
    }

    &.is-current {
      background: color-mix(in srgb, var(--el-color-primary) 10%, transparent);

      .drawer-series-index,
      .drawer-series-name {
        color: var(--toc-drawer-accent);
      }
    }
  }

  .drawer-article-toc {
    min-width: 0;
  }

  .drawer-toc-item {
    position: relative;
    display: block;
    width: 100%;
    padding: 6px 0;
    border: none;
    background: transparent;
    text-align: left;
    font-size: 13px;
    line-height: 1.5;
    color: var(--el-text-color-secondary);
    cursor: pointer;
    transition: color 0.2s ease;

    /* 当前章节：文字色 + 左侧标记 + aria-current="location" */
    &::before {
      content: '';
      position: absolute;
      left: -10px;
      top: 50%;
      width: 2px;
      height: 0;
      border-radius: 1px;
      background: var(--toc-drawer-accent);
      transform: translateY(-50%);
      transition: height 0.2s ease;
    }

    &.is-active {
      color: var(--toc-drawer-accent);
      font-weight: 600;

      &::before {
        height: 1.05em;
      }
    }

    &:hover,
    &:focus-visible {
      color: var(--toc-drawer-accent);
    }

    &:focus-visible {
      outline: none;
    }

    &.level-1 {
      display: none;
    }

    &.level-2 {
      padding-left: 0;
    }

    &.level-3 {
      padding-left: 14px;
      font-size: 12.5px;
      color: var(--el-text-color-placeholder);
    }

    &.level-3.is-active {
      color: var(--toc-drawer-accent);
    }
  }
}

/* --- 阅读设置 / 主题面板气泡（el-popover 内容 teleport 到 body，scoped 不可靠：
       统一非 scoped 前缀类；弹层继承不到 .blog-public 的 --bp-* tokens，
       等宽字体直接写字体栈，强调色用局部变量 --pop-accent（亮色压深保对比度）） --- */
.blog-theme-pop,
.reader-settings-pop {
  // 本项目暗色下 --el-bg-color-overlay 未反转（EP 弹层默认底），局部变量映射到已反转的 --el-bg-color
  --pop-accent: color-mix(in srgb, var(--el-color-primary) 72%, #0a0a0a);
  --pop-mono: 'JetBrains Mono', 'SFMono-Regular', Consolas, 'Liberation Mono', Menlo, monospace;

  // 亮色下 EP secondary(#909399 ≈3.08:1) 与 placeholder(#a8abb2 ≈2.3:1) 的小字不达 4.5:1；
  // 弹层内统一压深到 #6b7280(≈4.83:1)，暗色 EP 默认值已达标不动
  html:not(.dark) & {
    --el-text-color-secondary: #6b7280;
    --el-text-color-placeholder: #6b7280;
  }

  html.dark & {
    --el-bg-color-overlay: var(--el-bg-color);
    --pop-accent: var(--el-color-primary);
    border-color: var(--el-border-color-light);
  }
}

/* --- 阅读设置面板：可视化档位（A 阶梯 + 行距线条图标） --- */
.reader-settings-pop {
  .reader-settings-panel {
    display: flex;
    flex-direction: column;
    gap: 16px;
  }

  .reader-settings-caption {
    font-family: var(--pop-mono);
    font-size: 10.5px;
    letter-spacing: 0.14em;
    text-transform: uppercase;
    color: var(--el-text-color-placeholder);
    margin-bottom: 8px;
  }

  .reader-settings-scale {
    display: grid;
    gap: 6px;
  }

  .fs-scale {
    grid-template-columns: repeat(4, 1fr);
  }

  .lh-scale {
    grid-template-columns: repeat(3, 1fr);
  }

  // 档位按钮：纵向 A/图标 + 标注 + 选中圆点；min-height ≥ 触摸目标
  .scale-step {
    position: relative;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: flex-start;
    gap: 3px;
    min-height: 64px;
    padding: 10px 4px 6px;
    border: 1px solid transparent;
    border-radius: 10px;
    background: transparent;
    color: var(--el-text-color-secondary);
    cursor: pointer;
    transition: background 150ms ease-out, color 150ms ease-out, border-color 150ms ease-out;
  }

  .scale-step:hover {
    background: var(--el-fill-color-light);
    color: var(--el-text-color-regular);
  }

  .scale-step:focus-visible {
    outline: 2px solid var(--el-color-primary);
    outline-offset: 1px;
  }

  .scale-step.is-active {
    background: color-mix(in srgb, var(--el-color-primary) 9%, transparent);
    border-color: color-mix(in srgb, var(--el-color-primary) 38%, transparent);
    color: var(--pop-accent);
  }

  .step-glyph {
    line-height: 1;
    font-family: Georgia, 'Times New Roman', serif;
    font-weight: 600;
  }

  // 行距线条图标：三条横线，行间距随档位变化（row-gap 由模板内联给出）
  .lh-glyph {
    display: flex;
    flex-direction: column;
    justify-content: center;
    height: 20px;

    i {
      display: block;
      width: 20px;
      height: 1.6px;
      border-radius: 1px;
      background: currentColor;
    }
  }

  .step-name {
    font-size: 10.5px;
    line-height: 1;
    color: var(--el-text-color-placeholder);
  }

  .scale-step.is-active .step-name {
    color: var(--pop-accent);
  }

  // 选中指示小圆点：占位固定高度，选中才显示，避免布局抖动
  .step-dot {
    width: 4px;
    height: 4px;
    border-radius: 50%;
    background: transparent;
    transition: background 150ms ease-out;
  }

  .scale-step.is-active .step-dot {
    background: var(--pop-accent);
  }

  .reader-settings-footer {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    padding-top: 12px;
    border-top: 1px solid var(--el-border-color-light);
  }

  .reader-settings-hint {
    font-size: 11.5px;
    color: var(--el-text-color-placeholder);
  }

  .reader-settings-reset {
    border: none;
    background: transparent;
    padding: 2px 0;
    font-size: 12.5px;
    color: var(--pop-accent);
    cursor: pointer;
    transition: opacity 150ms ease-out;

    &:hover {
      text-decoration: underline;
      text-underline-offset: 3px;
    }

    &:focus-visible {
      outline: 2px solid var(--el-color-primary);
      outline-offset: 2px;
      border-radius: 4px;
    }
  }
}

/* --- 正文主题面板：搜索 + 分组 + 主题色圆点 --- */
.blog-theme-pop {
  padding: 0;
  overflow: hidden;

  // 暗色下 EP 输入框的 fill-color-blank 未反转（近白底），映射到已反转的浅填充
  html.dark & {
    --el-fill-color-blank: var(--el-fill-color-light);
  }

  .theme-panel-search {
    padding: 12px 14px 10px;
    border-bottom: 1px solid var(--el-border-color-light);
  }

  .theme-panel-groups {
    max-height: 320px;
    overflow-y: auto;
    overscroll-behavior: contain;
    padding: 4px 8px 10px;
  }

  .theme-group-name {
    font-family: var(--pop-mono);
    font-size: 10.5px;
    letter-spacing: 0.14em;
    text-transform: uppercase;
    color: var(--el-text-color-placeholder);
    padding: 12px 8px 6px;
  }

  .theme-option {
    display: flex;
    align-items: center;
    gap: 10px;
    width: 100%;
    min-height: 36px;
    padding: 4px 10px;
    border: 1px solid transparent;
    border-radius: 8px;
    background: transparent;
    text-align: left;
    font-size: 13px;
    color: var(--el-text-color-regular);
    cursor: pointer;
    transition: background 150ms ease-out, border-color 150ms ease-out, color 150ms ease-out;
  }

  .theme-option:hover {
    background: var(--el-fill-color-light);
    color: var(--el-text-color-primary);
  }

  .theme-option:focus-visible {
    outline: 2px solid var(--el-color-primary);
    outline-offset: -2px;
  }

  // 当前主题：accent 描边 + 淡主色底 + 圆点光环
  .theme-option.is-active {
    border-color: color-mix(in srgb, var(--el-color-primary) 42%, transparent);
    background: color-mix(in srgb, var(--el-color-primary) 8%, transparent);
    color: var(--el-text-color-primary);
  }

  .theme-dot {
    flex-shrink: 0;
    width: 14px;
    height: 14px;
    border-radius: 50%;
    background: var(--dot-c, #9ca3af);
    box-shadow: inset 0 0 0 1px rgba(0, 0, 0, 0.08);
    transition: box-shadow 150ms ease-out;
  }

  .theme-option.is-active .theme-dot {
    box-shadow:
      inset 0 0 0 1px rgba(0, 0, 0, 0.08),
      0 0 0 3px color-mix(in srgb, var(--dot-c, #9ca3af) 28%, transparent);
  }

  .theme-option-name {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .theme-option-check {
    flex-shrink: 0;
    color: var(--pop-accent);
  }

  .theme-panel-empty {
    padding: 24px 10px;
    text-align: center;
    font-size: 12.5px;
    color: var(--el-text-color-placeholder);
  }
}
</style>
