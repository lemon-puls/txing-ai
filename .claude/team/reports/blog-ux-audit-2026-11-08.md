# 博客公开阅读端体验审计（2026-11-08）

- 审计人：`blog-director`（产品/设计视角，独立审计）
- 工作区：`/home/lemon/orca/workspaces/txing-ai/feat-blog`（worktree，分支 `feat/blog`）
- 范围：博客公开阅读端（`/blog`、文章详情、归档、标签、系列、`/wiki` 列表与详情）
- 不在范围：后台编辑器/管理页、AI 回答质量、服务端压测、真实手机与读屏器
- 结论：**未发现 P0**。发现 3 个 P1、7 个 P2、5 个 P3；其中 3 个 P1 都是“局部改动能立刻见效”的问题。下一轮建议先做「正文标题去重 + 桌面目录粘性/高亮 + 封面失败兜底」三个无需产品决策的修复，再和老板确认「首页精选收敛」与「搜索可信度」。

---

## 1. 方法与证据口径

| 项 | 值 |
|---|---|
| 前端 | `http://127.0.0.1:5174`（Vite dev） |
| 后端 | `8083` |
| 浏览器 | `BU_CDP_URL=http://127.0.0.1:9223`，Chrome 156，DPR 1 |
| 视口 | 390×844、768×1024、1440×900；CDP `Emulation.setDeviceMetricsOverride`，改宽后 reload |
| 主题 | 亮：`html` 无 `dark`；暗：`html.dark` + reload；文章主题 `blog_theme=warm` |
| 长文 | `/blog/sse-streaming-chat-api` |
| 短文 | `/blog/design-system-dark-mode` |
| 数据 | 公开已发布文章 13 篇，其中 `featured=1` 8 篇 |
| 方法 | 真实页面浏览 + 滚动/筛选/搜索/键盘操作 + DOM 几何测量 + API 响应核对 + 对比度计算 |
| 证据 | `.claude/team/reports/evidence/blog-audit-*.png`；DOM/API 数据在本文对应条目内注明 |

说明：

- 截图中的 Vue Devtools 白色胶囊与页签标记 `🐴` 是测试态产物，已从后续截图隐藏，不计入缺陷。
- 未写数据库、未改文章/系列/标签/知识库数据；筛选与搜索均为只读。
- 对比度按 WCAG 相对亮度公式估算；非文本控件按 3:1、正文按 4.5:1 参考。

---

## 2. 逐页结论（先看整体）

| 页面 | 整体观感 | 主要问题 |
|---|---|---|
| `/blog` 首页 | 设计语言统一，Hero 有产品感，列表行易扫读 | 精选 8 篇压满首屏与后续 3–4 屏；空筛选统计变 0；移动端搜索收起后状态不可见 |
| 文章详情（长文） | 排版、主题、系列卡、推荐阅读都成熟；小书虫有记忆点 | 正文重复大标题；桌面右侧目录滚两屏就消失；目录无当前章节 |
| 文章详情（短文） | 干净，无多余控件 | 同上标题重复；短文下小书虫仍占左槽（可接受） |
| `/blog/archive` | 年份分组清楚，节奏好 | 无明显问题；移动端年份行可再增大点击区（P3） |
| `/blog/tags/*`、`/blog/series/*` | 与首页同一套卡片/行，信息完整 | 系列页在 390 下标题换行略挤，但可读 |
| `/wiki` 列表 | 分组清晰，搜索空态明确 | 单卡分组在 1440 留 2 个空列，显稀疏（P3） |
| `/wiki` 详情 | 阅读宽度与博客一致，返回路径清楚 | 无明显问题 |
| 404 | 文案与视觉完整 | 左侧仍渲染小书虫轨道（P2） |

对标结论（掘金 / Medium / GitHub Blog / Linear / Vercel）：

- 掘金的“右侧粘性目录 + 当前章节高亮”是长文阅读的基线能力，本项目缺这两点；代码块复制、系列进度卡已经对齐。
- Medium 的克制值得保留：阅读页只有正文、目录与必要控件；本项目已有小书虫、目录 FAB、AI FAB，**不要再加悬浮物**。
- Linear/Vercel 的产品感来自“少而准”的外壳；本项目头部、筛选条、卡片已经一致，问题集中在内容呈现的几处硬伤，而不是缺少功能。

---

## 3. 问题清单

### P0

无。未发现阻断阅读、数据错误或安全问题。

### P1

#### P1-1 文章正文重复渲染同名 H1（每篇文章）

- 现象：详情页头部已有 `<h1 class="article-title">`，正文 Markdown 又以 `# 同名标题` 开头，封面之后再次出现一个大标题。1440 亮色下头部 H1 位于 y≈291.6，正文 H1 位于 y≈934，两个 `<h1>` 同时在 DOM。
- 数据核对：`sse-streaming-chat-api`、`rag-retrieval-quality`、`design-system-dark-mode` 三篇的 `contentMd` 首行都精确等于文章标题。
- 影响：读者在同一屏前后看到两次标题，像“正文没删模板”；也破坏“编辑式阅读”的节奏。屏幕阅读器会读出两个一级标题。
- 根因：`views/blog/Detail.vue` 头部 H1 + `MarkdownViewer` 原样渲染正文；没有“首行 H1 与标题相同则跳过”的归一化。
- 证据：`blog-audit-detail-1440-light-top.png`、`blog-audit-detail-1440-light-articleh1.png`、`blog-audit-detail-1440-light-mid.png`；DOM 测量见上。
- 建议：在 Markdown 渲染层做一次展示归一化，仅在“首个块级 H1 文本与 `article.title` 归一化后相等”时跳过该 H1；不相等则保留（作者可能用 H1 做副标题）。不改数据库、不改作者原文。
- 验收：全部 13 篇详情页只有 1 个 `<h1>`；正文从摘要/首段开始；TOC 锚点不新增/不丢失；亮暗、390/1440 无布局跳变；`pnpm build` 通过。

#### P1-2 桌面右侧目录不粘性，滚过两屏即离开视口

- 现象：`.toc-aside` 写了 `position: sticky; top: 96px`，但实际不生效。1440 下目录 y 坐标随滚动变为：scrollY 0 → 120；400 → -280；800 → -680；1200 → -1080。读者读到第二节时，右侧目录已经消失。
- 根因：`App.vue` 的 `#app { overflow: auto; }` 创建了一个“高度随内容增长、实际不滚动”的滚动容器；真正的滚动发生在 document 上，sticky 以 `#app` 为 scrollport，因此永远不粘。注释里写 `auto` 是为了避免幻影滚动条，说明这是历史权衡。
- 影响：长文阅读的章节导航在桌面端基本不可用；读者只能回到顶部或滚到底找目录。与掘金/Medium 的长文体验差距最大的就是这一点。
- 证据：`blog-audit-detail-1440-light-mid.png`（滚动到正文中段，右侧目录已不见）；源码 `static/frontend/src/App.vue:26`、`views/blog/Detail.vue:1637`。
- 建议：优先用 `overflow: clip`（不创建滚动容器）替代 `#app` 的 `auto`，并回归全站幻影滚动条；若风险不可控，再评估把 sticky 容器下移到页面级 wrapper。当前目录也没有 scrollspy，建议同轮加 `IntersectionObserver` 当前章节高亮与 `aria-current="location"`，否则“粘住但不知道读到哪”仍然不够。
- 验收：1025/1280/1440 下从 scrollY 0 到文末，目录始终在视口内；当前章节高亮与滚动位置一致（误差不超过 1 个标题）；点击目录项滚动落点保留 96px 顶部偏移；亮暗/390（抽屉）/1024 边界无回归；`overflowX=0`；首页、wiki、后台不出现幻影滚动条；`pnpm build` 通过。

#### P1-3 封面签名 URL 失效后渲染破图与 alt 文本

- 现象：首页精选/Docker 文章的封面 `naturalWidth=0`，卡片左上出现浏览器破图图标与标题 alt 文本；详情页“推荐阅读”同卡同样破图。当前 `ArticleCard.vue` 只有 `v-if="article.coverUrl"`，没有 `@error`/兜底。
- 影响：首屏最显眼的位置出现破图，直接损伤“这是个认真维护的博客”的信任；移动端更明显。
- 证据：`blog-audit-home-1440-light-broken-cover.png`；`ArticleCard.vue:7-9`。
- 建议：`img` 增加 `@error` 状态，失败时切换到品牌占位块（保持原 aspect-ratio，避免 CLS），不要显示破图图标与重复 alt；卡片标题已提供语义，封面可视为装饰，建议 `alt=""`。后端/运维侧再确认 COS 签名 URL 的 TTL 与公开博客是否应使用长期 URL；这是运营策略，不在前端修复里硬扛。
- 验收：人为把封面 URL 改成 404，首页/详情推荐位不出现破图图标、不出现 alt 文本、无布局跳动；亮暗占位风格一致；正常 URL 不增加请求；390/1440 通过。

### P2

#### P2-1 首页精选过载：8/13 篇精选，移动端要滚 4.5 屏才到“全部文章”

- 现象：`FEATURED_MAX = 9`，当前 8 篇 featured。1440 精选区高 1685px，“全部文章”从 y=2101 开始；768 精选区 2908px、列表 y=3319；390 精选区 3435.8px、列表 y=3840、整页 5984px。移动端读者要滚约 4.5 个视口才能看到归档列表，而精选里的文章马上又在列表里重复一次。
- 影响：“精选”本是编辑判断，8/13 等于没有筛选；首屏之后的内容节奏被拉长，回访读者（更想看最新/全部）成本高。
- 证据：`blog-audit-home-1440-light.png`、`blog-audit-home-768-light-top.png`、`blog-audit-home-390-light-top.png`、`blog-audit-home-390-light-allposts.png`；`index.vue:296,303,315`。
- 建议：把“展示上限”和“featured 标记”解耦。桌面建议 1 hero + 3 卡（最多 4），移动端最多 3；列表仍保留全部文章（重复可接受，但首屏必须尽快出现）。这会改变首页信息架构，需老板拍板。
- 验收：1440 “全部文章”在 1.5 屏内出现，390 在 2.5 屏内出现；featured 数量为 0/1/2/3/4/8 时无空洞、无单卡拉伸异常；亮暗/390/768/1440 通过。

#### P2-2 搜索相关性弱：关键词 `SSE` 返回 3 篇，其中 2 篇正文不含 `SSE`

- 数据：`GET /api/blog/articles?page=1&pageSize=20&keyword=SSE` → total 3：
  - `用 SSE 构建可靠的流式对话接口`（相关）
  - `Docker 部署 RabbitMQ 并启用管理界面与延时队列插件`（`contentMd` 不含 `SSE`/`sse`）
  - `RAG 的检索质量：从分块到重排`（`contentMd` 不含 `SSE`/`sse`）
- 根因定位：`internal/service/blog/service.go:86` 使用 MySQL ngram FULLTEXT 的 `NATURAL LANGUAGE MODE`，对 `SSE` 这种短英文词会做宽松 token 匹配；`service.go:113` 排序固定为 `published_at DESC, id DESC`，没有按 `MATCH` 相关度排序。结果既“多召回”又“不按相关性排”。
- 影响：读者搜一个明确技术词，前三条有两条不相干，会直接怀疑搜索坏了；移动端尤其明显，因为结果区没有关键词高亮或解释。
- 证据：API 响应与两篇正文核对（本文 §1 口径）；无单独截图，数据可复现。
- 建议：产品侧先定“搜索范围”（只搜标题+摘要，还是全文）；技术侧至少改为 `BOOLEAN MODE` + 短语/全词约束，或按相关度分数排序后再按时间。若继续全文搜索，应把“命中位置/摘要高亮”纳入结果卡，否则读者无法理解为什么命中。
- 验收：`keyword=SSE` 时 SSE 文章排第 1，正文不含该词的文章不出现（或明确标注命中来自正文并展示片段）；空结果/单结果/多结果三态正确；p95 不高于当前基线；不新增首屏请求。

#### P2-3 移动端搜索收起后，筛选状态不可见

- 现象：390 下点击搜索图标输入 `SSE`，结果变为 3 篇；再点收起，搜索框隐藏，但 3 篇结果仍在，页面上没有任何“当前搜索 SSE”的可见提示，也没有清除入口。读者会以为列表被“卡住”了。
- 影响：筛选状态不可见是可恢复性缺陷；用户只能重新展开搜索才知道发生了什么。
- 证据：`blog-audit-search-390-light-open.png`、`blog-audit-search-390-light-closed.png`；首页筛选条 DOM 中无 active keyword chip。
- 建议：筛选条常驻一个可清除的关键词 chip（`搜索：SSE ×`），即使输入框收起也可见；清除后回到全部并恢复统计；键盘焦点回到搜索按钮。
- 验收：390 下搜索后收起，chip 可见且可点击清除；统计与结果同步；清除后 URL/状态不残留；亮暗/键盘通过。

#### P2-4 空筛选时 Hero 统计变成“0 篇文章”

- 现象：选择 1999 年（无文章），Hero 统计显示“0 篇文章”，但站点实际有 13 篇。原因是 `index.vue:279` 使用筛选后的 `total.value` 作为 Hero 统计。
- 影响：Hero 是“站点自我介绍”，不是“筛选结果”；显示 0 会让读者误以为博客空了。空态本身有文案，但统计与空态语义冲突。
- 证据：`blog-audit-blog-empty-year-1440-light.png`、`blog-audit-blog-empty-year-390-light.png`；`index.vue:279`。
- 建议：Hero 统计固定为站点总量（首次全量请求的 total），筛选结果数量放到筛选条/空态里（“1999 年没有文章，共 13 篇可读”）。若不想加请求，复用首次加载的全量 total。
- 验收：year=1999 时 Hero 仍显示 13，筛选条显示 0，空态提供“清除年份”；正常筛选时两处数字语义一致；无新增首屏请求。

#### P2-5 404 页残留小书虫轨道

- 现象：`/blog/nonexistent-slug` 页面左侧仍渲染轨道与小虫；`AiCompanion`、`ImgLightbox` 都有 `v-if="article"`，唯独 `ReadingBuddy` 在模板第 4 行、没有任何 guard。
- 影响：404 是错误态，出现“阅读进度 0%”的装饰会让人觉得页面没加载完；也是明显的实现疏漏。
- 证据：`blog-audit-blog-404-1440-light.png`；`Detail.vue:4`、`:411`、`:420`。
- 建议：`<ReadingBuddy v-if="article" :progress="progress" />`，或移入文章内容块；同时避免加载态闪一下 0%。
- 验收：404 无轨道/小虫；正常文章页行为不变；加载中不闪；亮暗/390/1440 通过。

#### P2-6 阅读控件弹层键盘焦点不进入面板

- 现象：键盘 Enter 打开「Aa」后，焦点仍停在触发器上；下一次 Tab 跳到“复制链接”、系列卡、标签，而不是弹层内的字号/行距选项。弹层在 DOM 末尾，`role="dialog"`，没有初始焦点与焦点陷阱。
- 影响：键盘用户无法顺畅调整阅读设置；这是阅读页的核心控件，不能只服务鼠标。
- 证据：DOM 焦点序列测量（Enter 打开 Aa → activeElement 仍为触发器；Tab 后为复制链接）；`blog-audit-detail-1440-light-type-panel.png`。
- 建议：打开时把焦点移到第一个可选项（或面板容器），Esc 关闭并归还焦点；方向键在 radio 组内移动；触发器补 `aria-expanded`/`aria-controls`；若采用非模态 disclosure，可不做完整 focus trap，但必须保证 Tab 能进入面板。
- 验收：Enter/Space 打开后焦点进入面板；Tab 在面板内循环或自然走到关闭；Esc 关闭并回到触发器；读屏可播报当前字号/行距；鼠标行为不变。

#### P2-7 移动端「问博客」FAB 遮挡卡片标题

- 现象：390 下 `问博客` 触发器约 103.7×48，在某一滚动位置与卡片标题相交 222px²；视觉上按钮压住文字。
- 影响：遮挡正文/标题，且 FAB 无法避让；虽然面积不大，但在列表页会反复出现。
- 证据：DOM 求交测量；`blog-audit-home-390-light-allposts.png`。
- 建议：滚动向下时收缩/隐藏 FAB，停止滚动后恢复；或给列表底部增加 safe-area padding，并确保 FAB 不覆盖可点击标题。不要简单右移，移动端右侧仍是内容区。
- 验收：390 下任意滚动位置 FAB 与标题/正文可见重叠为 0；点击 FAB 仍可打开；键盘/读屏可访问；亮暗通过。

### P3

- **P3-1 语义与 alt**：页面没有 `<main>` landmark；卡片封面 `alt=文章标题` 与相邻标题重复，建议装饰性封面 `alt=""`。影响读屏效率，不影响视觉。
- **P3-2 移动点击区偏小**：筛选项高度约 31px、头部导航链接约 19px、精选区“全部文章”链接约 14px，低于 44px 推荐值；建议用 padding 扩大命中区，不改变视觉字号。
- **P3-3 wiki 单卡分组稀疏**：1440 下只有一个词条的分组仍占 3 列，右侧留 2 个空列；可让单卡跨列或按内容自适应，减少“没加载完”的错觉。
- **P3-4 小书虫浅色轨道对比度 1.30:1**：装饰性元素、`aria-hidden`，不构成 WCAG 失败；但作为“进度”可读性偏弱。若老板希望更醒目，可提一档（见 §4）。
- **P3-5 目录无当前章节高亮**：与 P1-2 同源；若本轮只修粘性不修 scrollspy，长文仍缺少“读到哪”的反馈。

---

## 4. ReadingBuddy 设计评审

结论：**保留，微调；1440 放大一档，390 保持尺寸但避开卡片边缘。** 不建议重做，也不建议加点击/拖拽。

| 维度 | 实测/观察 | 判断 |
|---|---|---|
| 尺寸与存在感（1440） | 轨道 x=36、宽 3px、高 504px；小虫 22×34；正文左槽宽 219px | 太克制，像装饰而不是进度；在 1440 大屏上容易被忽略 |
| 轨道可读性 | 浅色轨道底对比度约 1.30:1，暗色约 2.78:1；填充 3px | 暗色可辨，浅色偏淡；作为装饰可接受，作为进度偏弱 |
| 与左右栏关系 | 左侧空白区，不与右侧 TOC、右下 AI FAB、目录 FAB 冲突 | 位置正确，不要移到右侧 |
| 移动端（390） | 轨道 x=8、宽 2.55px、高 344px；小虫 18.7×28.9，x≈-0.08；部分滚动档与卡片左缘/行盒相交 2.6–3.7px，但像素差分字形覆盖 0 | 尺寸可保留；贴边偏紧，建议右移 2–3px 或把摇摆收窄到 ±2° |
| 完成反馈 | 开花 + 3 星 + 笑脸，可重放；reduced-motion 下静态花朵 | 有记忆点、不廉价；1440 下偏小，建议随虫体一起放大 |
| 行为 | `pointer-events:none`、`aria-hidden`、无 Tab 焦点、单 passive scroll | 正确，保持纯展示 |

具体建议：

- **≥1200px**：小虫 22×34 → **28×42**（约 +27%），轨道 3px → 4px，浅色轨道底对比度提到约 2:1；完成态花朵/星星同步 +20%。理由：左槽 219px 足够，放大后仍不压正文；当前尺寸在 1440 下“可爱但看不见”。
- **390–1100px**：保持现有尺寸与缩放档；390 下右移 2–3px，或把摇摆从 ±3° 收到 ±2°，消除与卡片左缘的贴边。不建议再整体缩小，像素复核已证明没有盖住字形。
- **不改**：不加入点击跳转、拖拽、tooltip、数字百分比；这些会把“可爱进度”变成第三个悬浮控件，违背克制原则。
- 此项属于老板视觉口味决策：是否接受 1440 放大一档；工程实现前需复跑 1025–1101 遮挡矩阵。

---

## 5. 候选事项（按价值/成本排序）

> 成本口径：极低 = 单组件/单文件、半天内；低 = 1–2 天含回归；中 = 3 天左右或需后端配合。
> “需决策”指需要老板拍产品口径；技术方案评审不算产品决策，但涉及全局滚动容器时单独标注。

| # | 候选 | 用户价值 | 成本 | 需决策 | 关键 spec 点 | 验收摘要 |
|---|---|---|---|---|---|---|
| C1 | 正文标题去重 | 高：每篇文章都少一次“标题重复”的突兀 | 极低 | 否 | 仅在首个 H1 与标题归一化相等时跳过；不改原文/DB；TOC 不变 | 13 篇均只有 1 个 `<h1>`；正文从首段开始；无布局跳变；build 通过 |
| C2 | 桌面目录粘性 + 当前章节高亮 | 高：长文导航从“不可用”变“可用” | 低 | 否（若改 `#app` 需全站滚动回归） | 修 scrollport；sticky top 96；IntersectionObserver 高亮；`aria-current`；锚点偏移 | 1025/1280/1440 全程可见；高亮误差 ≤1 节；首页/wiki/后台无幻影滚动条 |
| C3 | 封面失败兜底 | 中高：消除首屏破图与信任损伤 | 极低 | 否（占位样式可设计确认） | `@error` 状态；固定 aspect-ratio；`alt=""`；正常 URL 零额外请求 | 404 封面无破图/无 alt/无 CLS；亮暗占位一致；390/1440 通过 |
| C4 | 首页精选收敛 | 高：移动端首屏更快到达全部文章；精选恢复“编辑判断” | 低 | **是**：精选上限、是否保留列表重复、移动端是否更少 | 展示上限与 `featured` 解耦；桌面 4（1+3），移动 3；列表锚点上移 | 1440 列表 ≤1.5 屏；390 列表 ≤2.5 屏；featured 0–8 无空洞；亮暗通过 |
| C5 | 搜索与筛选可信度 | 中高：搜索从“看起来坏了”变“可解释” | 中 | **是**：搜索范围（标题/摘要 vs 全文）与相关性投入 | 后端按相关度排序或收紧召回；移动端常驻关键词 chip；Hero 用站点总量；空筛选文案 | `SSE` 首条相关且无无关结果；chip 可见可清除；1999 年 Hero 仍为 13；p95 不退化 |

推荐顺序：

1. **C1 + C2 + C3 一起做**：三个都是“无需产品决策、局部改动、立刻提升可信度”的修复，适合作为下一轮 P1 批次；C1/C3 可以顺手带上 P2-5（404 小书虫）。
2. **C4 单独和老板确认**：它决定首页第一屏给读者看什么，价值最高但属于产品口径；确认后实现成本很低。
3. **C5 放到 C4 之后**：搜索涉及后端排序与产品范围，先定“搜什么”，再谈“怎么排”。

---

## 6. 待老板确认 / 需工程评审

### 待老板确认（产品）

1. **首页精选上限**：4 篇（1 hero + 3）还是 6 篇？移动端是否固定 3 篇？列表是否继续包含精选文章（当前会重复）？
2. **封面 URL 策略**：公开博客是否继续使用会过期的 COS 签名 URL？是否需要改为长期公开 URL 或 CDN？这决定“兜底”是临时方案还是长期方案。
3. **搜索范围**：只搜标题+摘要，还是保留全文搜索？若保留全文，是否接受“按相关度排序 + 命中片段”带来的实现成本？
4. **ReadingBuddy 1440 放大**：是否接受 28×42、轨道 4px、完成态更明显？390 是否接受右移 2–3px 的微调？
5. **Hero 统计语义**：站点总量固定，还是随筛选变化？当前实现是后者，已确认会造成“0 篇文章”的误解。

### 需工程评审（技术，非产品决策）

1. `#app { overflow: auto }` 改为 `overflow: clip` 的全站回归范围（幻影滚动条、后台布局、移动端抽屉）。
2. 搜索排序方案：`BOOLEAN MODE` 短语约束 vs `MATCH` 分数排序 vs 只搜标题/摘要；需评估现有 ngram 索引与数据量。
3. 移动端 FAB 的避让策略：滚动隐藏 vs 列表底部 padding；需确认不与目录 FAB、AI FAB 的既有层级冲突。

---

## 7. 证据索引

目录：`.claude/team/reports/evidence/`

- 首页：`blog-audit-home-1440-light.png`、`-viewport.png`、`-broken-cover.png`、`blog-audit-home-1440-dark-top.png`、`blog-audit-home-768-light-top.png`、`blog-audit-home-768-dark-top.png`、`blog-audit-home-390-light-top.png`、`blog-audit-home-390-dark-top.png`、`blog-audit-home-390-light-allposts.png`、`blog-audit-home-390-dark-allposts.png`
- 详情（长文）：`blog-audit-detail-1440-light-top.png`、`-articleh1.png`、`-mid.png`、`-bottom.png`、`-bottom2.png`、`-theme-panel.png`、`-type-panel.png`、`blog-audit-detail-1440-dark-top.png`、`-mid.png`
- 详情（移动/短文）：`blog-audit-detail-390-light-top.png`、`-top2.png`、`-mid.png`、`-bottom.png`、`blog-audit-detail-390-dark-top.png`、`-toc-drawer.png`、`-type-panel.png`、`blog-audit-short-1440-light-top.png`、`-bottom.png`
- 归档/标签/系列：`blog-audit-archive-1440-light.png`、`-390-light.png`、`blog-audit-tag-1440-light.png`、`blog-audit-series-1440-light.png`、`-390-light.png`
- 空态/错误态：`blog-audit-blog-empty-year-1440-light.png`、`-390-light.png`、`blog-audit-blog-404-1440-light.png`、`blog-audit-wiki-search-empty-1440-light.png`
- 搜索：`blog-audit-search-390-light-open.png`、`-closed.png`
- wiki：`blog-audit-wiki-1440-light.png`、`-mid.png`、`-mid2.png`、`blog-audit-wiki-390-light.png`、`-dark.png`、`blog-audit-wiki-detail-1440-light.png`、`-390-light.png`
- 小书虫细节：`blog-audit-buddy-1440-light-mid-crop.png`、`-mid-zoom.png`、`-done-crop.png`、`-done-zoom.png`、`blog-audit-buddy-1440-dark-top-crop.png`、`-done-zoom.png`、`blog-audit-buddy-390-light-mid-crop.png`、`-mid-wide-zoom.png`、`-done-crop.png`、`-done-zoom.png`、`blog-audit-buddy-390-dark-top-crop.png`、`-done-zoom.png`

关键测量摘要：

- 重复 H1：头部 y≈291.6、正文 y≈934；3 篇正文首行均以 `# 标题` 开头。
- 目录：scrollY 0/400/800/1200 → y=120/-280/-680/-1080；`#app` 为 `overflow:auto`。
- 精选：8/13；1440 精选区 1685px、列表 y=2101；768 为 2908/3319；390 为 3435.8/3840、整页 5984。
- 搜索：`keyword=SSE` total=3；Docker/RabbitMQ 与 RAG 两篇 `contentMd` 不含 `SSE`/`sse`。
- 统计：year=1999 total=0，全站 total=13。
- 破图：Docker 封面 `naturalWidth=0`。
- 对比度：正文亮 12.47:1、暗 19.8:1；元信息亮 4.6–6.1:1、暗 5.8–7.8:1；小书虫浅色轨道 1.30:1、暗色 2.78:1。
- 小书虫：1440 22×34、轨道 3px/504px；390 18.7×28.9、轨道 2.55px/344px。
- FAB：390 下 103.7×48，与标题相交 222px²。

---

## 8. 审计边界与后续

- 本轮只审计公开阅读端，未覆盖后台、编辑器、AI 问答质量、真实设备与读屏器；键盘部分为启发式 DOM 检查，不等于完整 WCAG 审计。
- 未做服务端压测；首屏请求基线为首页 4 个、详情 5 个，滚动无新增，封面为 lazy，未发现明显请求浪费。
- 若下一轮先做 C1/C2/C3，建议合并为一个 `blog-reading-polish` 小批次，由 `blog-ux-engineer` 实现、`blog-qa-verifier` 按本文验收点复验；C4/C5 等老板确认后再各自立 spec。
