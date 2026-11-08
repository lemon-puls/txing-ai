# Spec：阅读端体验修复批次（标题去重 / TOC 粘性 / 封面兜底）

> 状态：`done`（2026-11-08，QA PASS 6/6，无 P0–P2；报告 `.claude/team/reports/blog-reading-polish-qa.md`）
> 负责人：`blog-director`
> 实施：`blog-ux-engineer`
> QA：`blog-qa-verifier`
> 日期：2026-11-08
> 来源：`.claude/team/reports/blog-ux-audit-2026-11-08.md` 的三个 P1（均无产品决策依赖）

---

## 1. 范围

1. **正文标题去重**：文章头部已有 `<h1>`，正文 Markdown 又常以同名 `# 标题` 开头，页面出现两个 H1（审计实测 3/3 篇，API 抽查 13 篇均以 `# 标题` 开头）。
2. **桌面右侧目录粘性 + 当前章节高亮**：`.toc-aside { position: sticky; top: 96px }` 因 `#app { overflow: auto }` 失效，滚两屏即消失；且无当前章节状态。
3. **封面失败兜底**：COS 签名 URL 过期后 `naturalWidth=0`，首页精选/详情推荐卡出现破图 + alt 文本（实测 Docker 文章）；`ArticleCard` 无 `@error`。
4. **附带**：文章加载/错误/需要密码状态下不再渲染侧边小书虫（审计 P2「404 页残留小书虫」）。

非目标：首页精选收敛、搜索相关性、Hero 统计语义、COS 签名策略、小书虫尺寸/轨道对比度、评论互动、后台编辑器。

## 2. 方案

### 2.1 标题去重

- `utils/blogMarkdown.js` 新增 `stripLeadingArticleTitle(markdown, title)`：
  - 跳过 BOM/空行后，仅当**首个非空行**是 ATX `# 标题`，且归一化文本（去行内 Markdown 标记、空白折叠、大小写不敏感）与 `article.title` 相等，**或**双方归一化后长度均 ≥ 6 且字符 bigram Dice 系数 ≥ 0.7（高相似改写）时，移除该行及其后的一个空行；否则原样返回。短标题仅做精确匹配。
  - 不做全文 H1 清理；正文中后续 H1（真正的章节）保留。
- `Detail.vue` 以 computed 把处理后的内容传给 `<MarkdownViewer>`；TOC 因此不再重复出现标题。
- 不改数据库、不改编译产物、不改其他渲染入口（wiki 等不动）。

### 2.2 桌面目录粘性 + 当前章节高亮

- 移除 `App.vue` 中 `#app { overflow: auto }`（该规则仅为规避历史 phantom scrollbar；`overflow: scroll` 已不在，`visible` 不会强制滚动条）。若回归发现滚动异常，改用不建立 scrollport 的方案，不得以 JS 固定定位硬贴。
- `.toc-aside` 保持 `position: sticky; top: 96px`，确认在 1025/1280/1440 下全程可见；长系列列表内部滚动不顶出视口。
- 当前章节高亮：
  - 用 `IntersectionObserver`（rootMargin 预留顶栏 + 约 30% 视口）或等价的单次 scroll 计算，维护 `activeHeadingId`；文章卸载时 disconnect。
  - 桌面 TOC 与移动抽屉 TOC 同步高亮；当前项加 `.is-active` 与 `aria-current="location"`，视觉只用文字色/左侧标记，不依赖颜色单通道。
  - 初始（页面顶部）默认高亮第一项；滚到底时高亮最后一节。
- 锚点偏移：正文 `h1–h3` 增加 `scroll-margin-top: 88px`（顶栏 64 + 呼吸），TOC 点击后目标标题不被顶栏遮住；不改 `jump()` 的 smooth 行为。

### 2.3 封面兜底

- `ArticleCard.vue`：`coverFailed` 状态（`@error` 置位，article 变化时重置）；失败时移除 `<img>`，容器保留原比例并渲染统一的占位（柔和主色渐变 + 低透明度书本/图片图标），无破图图标、无 alt 文本；封面为装饰，`alt=""`。
- `Detail.vue` 头部封面同样处理。
- 占位样式亮/暗可辨，不引入新依赖、不请求新资源（图标用 EP 内置）。

## 3. 验收标准

1. 13 篇公开文章页面均只有 1 个 `<h1>`（精确重复和相似改写都去重）；TOC 不再出现与标题重复的条目；正文内容除该重复标题行外逐字不变；真正不同的 H1 样例（如「前言」「写在前面」）保留。
2. 1025/1280/1440：滚动 0/400/800/1200/文末时 TOC 始终可见（顶距约 96px），当前章节高亮随滚动切换、滚到底高亮最后一节；点击任意条目后标题位于顶栏下方约 88px 内、不被遮挡；`aria-current` 正确；无 observer 泄漏。
3. 移除 `#app` overflow 后：博客、wiki、about、404、chat、assistant、ai-market、workflow、admin 各主路由滚动正常，无幻影滚动条、无横向滚动、fixed 顶栏/抽屉行为不变。
4. 过期签名封面与 404 图片：首页精选/列表、详情推荐、文章头部均显示设计占位，无破图图标/alt 文本，容器尺寸不跳（CLS 0）；正常封面不受影响；亮/暗可辨。
5. 文章 loading / 错误 / 需要密码状态下不显示小书虫；正常文章仍显示。
6. 控制台 0 error；首屏与滚动请求数不增加；390–1440 无横向滚动；`pnpm build` 通过。

## 4. 变更记录

| 日期 | 变更 |
|---|---|
| 2026-11-08 | 立项（审计 3 个 P1 + 1 个 P2），派工 `blog-ux-engineer`。 |
| 2026-11-08 | 实现完成：H1 去重 / 目录粘性+高亮 / 封面兜底 / 小书虫状态守卫；`pnpm build` 通过。 |
| 2026-11-08 | 按总监裁决扩展 H1 去重：精确匹配或字符 bigram Dice ≥ 0.7（双方长度 ≥ 6）的高相似改写也移除，Docker 篇变为 1 个 H1；13 篇浏览器复验通过。 |
| 2026-11-08 | QA PASS 6/6（`04385e5`）：H1 13 篇 + 反例夹具、TOC 150 位点零误差高亮、18 路由滚动回归、封面占位（CLS 复盘为测量假象，空闲机失败路径 CLS=0）、小书虫四态守卫、整批回归与 build。接受 P3：占位与成功 img 高差 0.75px；Dice 阈值会吞掉部分确有差异的改写标题（0.741/0.824），内容侧知悉。未覆盖：/admin 实机滚动（无登录态，代码证据佐证独立滚动容器）。 |

## 5. Open Questions（需总监裁决）

1. **Docker 文章的正文首行 H1 与 title 不同（2026-11-08 实测）**
   - 公开文章 `docker-bushu-rabbitmq-bingqiyongguanlijiemianyuyanshiduiliechajian`：`title` =「Docker 部署 RabbitMQ 并启用管理界面与延时队列插件」，正文首个 H1 =「Docker 部署 RabbitMQ：管理界面与延时队列插件一步到位」。
   - 按 §2.1 规则（归一化后不相等则保留）该页仍有 2 个 `<h1>`，与 §3.1「13 篇均只有 1 个 h1」冲突；该页同时等价于 §3.1 要求的「正文首个 H1 与 title 不同不被移除」天然夹具。
   - 现状：保留正文 H1（12/13 篇为 1 个 H1，Docker 为 2 个）。请裁决：
     a) 接受该页 2 个 H1，把验收改为「12 篇去重 + 1 篇差异标题保留」；
     b) 由内容侧删除/改写该文首行 H1（改数据，不属前端批次）。
   - **已裁决（2026-11-08）：方案 c）** 前端展示层把规则扩展为「精确匹配或高相似」去重，不改数据：归一化后字符 bigram Dice ≥ 0.7 且双方长度均 ≥ 6 即视为同一标题；短标题仍只做精确匹配。Docker 两标题 Dice ≈ 0.83，去重后 13 篇均为 1 个 H1。

