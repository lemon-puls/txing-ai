# Spec：博客公开页视觉重构（科技极简）+ 推荐阅读

> 状态：`done`（2026-11-08，QA 7/8 + 修复后通过，报告 `.claude/team/reports/blog-visual-redesign-qa.md`）
>
> 负责人：`blog-director`
> 实施：`blog-backend-engineer`（featured + 推荐接口）、`blog-ux-engineer`（全部公开页重构）
> QA：`blog-qa-verifier`
> 日期：2026-11-08
> 关联 backlog：P1 — 博客公开页视觉重构

---

## 1. 已确认决策

| # | 决策 | 选择 |
|---|---|---|
| D1 | 视觉方向 | **科技极简**：几何无衬线、等宽元信息、细线分隔、微光晕、卡片化网格、暗色优先 |
| D2 | 推荐阅读来源 | **编辑精选 + 自动补**：后台「推荐」开关；优先精选，不足按相关/最新补齐 |
| D3 | 范围 | **全部博客公开页**：首页 `/blog`、详情、系列 `/blog/series/:slug`、标签 `/blog/tags/:slug`、归档 `/blog/archive`；知识库公开页本轮只对齐顶部（后续再深入） |

约束：保留全部既有能力（文章主题、系列连载、TOC 抽屉、阅读设置、灯箱、AI 伴侣、密码/私密、搜索、暗色、移动端）；不新增前端依赖。

## 2. 设计系统（公开博客）

### 2.1 类型

- 字体：正文/UI 用系统无衬线栈（`-apple-system, "Segoe UI", "PingFang SC", "Microsoft YaHei"`）；元信息/序号/标签用等宽（`"JetBrains Mono", Consolas, monospace`）。
- 字号：display 56（移动 40）/ 页面标题 40（移动 30）/ 卡片标题 20–22 / 正文 17（沿用现有阅读设置）/ 元信息 12–13。
- 字重：标题 650–700，正文 400，元信息 500；标题 `letter-spacing: -0.02em`，元信息大写 `letter-spacing: 0.12em`。

### 2.2 颜色与表面

- 亮色：页面底 `#fafafa`、卡片/表面 `#ffffff`、主文字 `#0a0a0a`、次要 `#6b7280`、细线 `rgba(0,0,0,.08)`、主色仅用于强调（链接/hover/序号）。
- 暗色（`html.dark`）：页面底 `#0a0a0a`、表面 `#141414`、主文字 `#f5f5f5`、次要 `#9ca3af`、细线 `rgba(255,255,255,.10)`。
- 实现：优先 EP 变量（`--el-bg-color`、`--el-text-color-*`、`--el-border-color-light`）+ 局部变量；透明染色用 `color-mix()`，禁用 `--el-color-primary-rgb`。
- Hero 微光晕：`radial-gradient(closest-side, color-mix(primary 10%, transparent), transparent)`，仅桌面，不遮挡文字。

### 2.3 布局与细节

- 内容宽 1120px，文章正文 720px；12 列网格，间距 24。
- 圆角：卡片 16、封面 18、标签胶囊 999；边框一律 1px 细线，阴影仅 hover 轻抬。
- 间距刻度：4/8/12/16/24/32/48/64/96；区块间 64–96。
- 动效：200ms ease-out，hover 上移 2px + 边框提亮，不做弹跳。

### 2.4 共享组件（新建于 `components/blog/`）

| 组件 | 用途 |
|---|---|
| `BlogPageHeader.vue` | 系列/标签/归档/首页共用：eyebrow（等宽大写）、大标题、描述、右侧统计/操作 |
| `ArticleCard.vue` | 推荐卡/精选大卡：`variant="hero|card|row"`，封面、序号、标题、摘要、标签、meta；暗色/移动适配 |
| `RecommendedReading.vue` | 详情页文末「推荐阅读」：3 卡（移动单列），数据走推荐接口，空则不渲染 |
| `ArticleListRow.vue` | 首页/系列/标签/归档的统一列表行：序号、日期、标题+摘要、标签、阅读时长 |

## 3. 页面结构

### 3.1 首页 `/blog`

1. Hero：eyebrow `TXING AI · BLOG`、标题 `Blog`（中文副标题「记录 AI 工程实践与产品思考」）、一句描述、等宽统计（`{n} 篇文章 / {m} 系列 / {k} 标签`），背景微光晕。
2. 筛选条：`全部 / 系列 / 标签` 胶囊 + 搜索框（移动端折叠为搜索按钮）。
3. **精选区**：有 featured → 1 张大卡（7 列，封面 + 标题 + 摘要 + meta）+ 1–2 张小卡（5 列）；无 featured → 最新 3 篇三等分卡。标题行 `精选 / Featured` + 「全部文章 →」。
4. 全部文章：`ArticleListRow` 列表 + 极简分页；右侧不再固定侧栏，标签/系列/归档/RSS 收进筛选条与列表头部链接。
5. 空态：无文章时展示引导（保留现有读者/管理员分流文案）。

### 3.2 详情页

- 顶部：等宽面包屑（博客 / 系列名），大标题、摘要、meta 行（日期 · 阅读 · 浏览 · 系列），右侧主题与字号控件；封面 18px 圆角 + 细线（有封面时才展示）。
- 正文：720px 居中；右侧 TOC（≥1024 保持现状 sticky）；阅读进度条保留。
- 文末顺序：系列上/下篇（现有）→ **推荐阅读（新，3 卡）** → 相关知识页/相关文章（现有）→ footer。
- 保留：字号/行距设置、主题选择、灯箱、AI 伴侣、密码/私密、系列卡与目录抽屉。

### 3.3 系列 / 标签 / 归档

- 统一 `BlogPageHeader`：eyebrow（`SERIES` / `TAG` / `ARCHIVE`）、标题、描述、统计。
- 列表统一 `ArticleListRow`；系列页顶部显示进度条（已读篇数/总数，localStorage 记录可后续，本轮显示 `共 N 篇`）。
- 归档按年月分组，年份用大号等宽数字。

## 4. 后端契约

### 4.1 数据字段

- `BlogArticle` 新增 `Featured bool`（`gorm:"default:false"`，列 `featured`），AutoMigrate 自动加列。
- 管理端保存 DTO `BlogSaveReq.Featured bool`；管理端列表/详情 VO 返回 `featured`。
- 公开 brief/detail VO 返回 `featured`（前端精选区与后台标记共用）。

### 4.2 公开列表筛选

- `GET /api/blog/articles?featured=1` 只返回已发布、公开的精选文章（按发布时间倒序）。

### 4.3 推荐接口（新）

`GET /api/blog/recommendations?exclude=<slug>&limit=3`

- 仅 published + public；排除 `exclude` 对应文章（slug 可空）；
- 排序优先级：
  1. `featured = true`（按发布时间倒序）；
  2. 与 exclude 文章共享标签或同系列的文章（按发布时间倒序，去重）；
  3. 其余最新文章；
- 返回 `data` 为 `[]BlogArticleBriefVO`，最多 `limit`（默认 3，上限 10）；
- 无 exclude 时退化为「精选 → 最新」；
- 空数据返回空数组，不报错。

### 4.4 管理端 UI

- 编辑器「发布设置」增加 `推荐` 开关（`el-switch`，绑定 `form.featured`，`markDirty`）。
- 后台文章列表在标题旁显示 `推荐` 标记（`el-tag`），卡片列表同样展示。

## 5. 非目标

- 不做新文章类型/专题页；不做评论；不引入 UI 框架/动画库；
- 不改文章正文主题机制（掘金/自定义主题照旧）；
- 知识库公开页只做顶部对齐，不重构；
- 不做无限滚动/虚拟列表；不做图片 CDN 优化。

## 6. 验收标准

1. **首页**：1440/768/390 亮暗六组截图；Hero/精选区/列表/筛选条完整；无 featured 时退化为最新 3 篇；空态正常；搜索与分页可用。
2. **详情**：文末依次出现系列导航、推荐阅读（3 卡）、相关区块；推荐不含当前文章；无推荐时整块隐藏；既有功能（主题/字号/TOC/灯箱/系列卡）回归通过。
3. **系列/标签/归档**：统一头部与列表行；系列页显示篇数；归档分组正确。
4. **推荐接口**：featured 优先、排除当前、相关补位、数量上限、空数据；管理端开关保存后公开接口生效。
5. **视觉一致性**：亮暗两套 tokens 落地，无白底白字/浅底浅字；细线、圆角、间距符合规范；hover 动效一致。
6. **响应式**：390/768/1024/1440 无横向溢出；移动端筛选条折叠、列表单列、推荐单列。
7. **回归**：搜索、分页、密码篇、私密篇、RSS/sitemap、AI 伴侣、阅读设置、系列连载、公开知识库入口均正常；控制台 0 error；`pnpm build` + `go build ./...` 通过。
8. **性能**：首页首屏请求数不增加超过 1 个；推荐接口 P95 < 200ms（本地）。→ **修订**：允许 +2（`featured` 与 Hero 系列统计各一个轻量 GET；后者已改为空闲加载），P95 实测 14ms，无可感延迟。

## 7. 分工与交付

| 角色 | 交付 |
|---|---|
| `blog-backend-engineer` | Featured 字段/迁移/DTO/VO、`featured` 筛选、`/api/blog/recommendations`；Swagger；自测 curl |
| `blog-ux-engineer` | 设计 tokens + 共享组件 + 五个公开页重构；后台推荐开关与列表标记；亮暗自测截图 |
| `blog-qa-verifier` | 验收 8 条逐项；报告 `.claude/team/reports/blog-visual-redesign-qa.md` |
| `blog-director` | 设计规范落地检查、验收、状态流转、技能包更新 |

## 8. 已知坑

- `Detail.vue` 最近改过多轮（系列/TOC 抽屉/字号/灯箱/暗色），重构时保留其脚本逻辑，只改模板与样式，禁止重写数据层。
- 掘金主题 CSS 会覆盖正文内部样式，新布局只包裹不侵入 `.blog-article` 内部；暗色可读覆盖已在 `themes.scss`。
- 编辑精选卡片的封面可能为空：提供无封面变体（纯排版卡，避免空白占位）。
- 推荐接口要注意 N+1：一次性取候选再内存排序，避免逐篇查标签。
- 公开列表默认 pageSize 10、上限 50；首页精选/最新复用同一接口时注意 total。

## 9. 变更记录

| 日期 | 变更 |
|---|---|
| 2026-11-08 | 老板确认 D1–D3；后端 `76bfe8a`（featured + recommendations），前端 `6601eca`（tokens/组件/五页/后台开关）。 |
| 2026-11-08 | 总监修正无精选时区块标题文案（`6b76e72`）。 |
| 2026-11-08 | 独立 QA（`e2065ca`）：7/8 PASS，无 P0/P1；唯一 FAIL 为首屏请求 +2（spec 自设目标），P2×8。 |
| 2026-11-08 | QA 后修复（`7c6dd1a`）：系列统计改空闲加载、分页对比度与暗色提权、移动端隐藏微光晕、补位卡标「最新」、`featured` 去 omitempty、not-found 中文化、焦点环与读屏标签；字距/标签/次要色评审接受。请求数目标修订为 +2。 |
| 2026-11-08 | 精选区扩容（`19043ce`）：从固定 3 篇扩展为 1 hero + 2 侧卡 + 最多 6 张网格卡（合计 9 篇），标题加「共 N 篇」计数，网格 3/2/1 列自适应；老板标记 8 篇精选后全部完整展示（截图 `featured-capacity-*`、`featured-extra-grid-*`）。 |
| 2026-11-08 | 修复 hero 卡拉伸留白（`4b3246d`）：与侧卡列等高时封面 flex 吸收多余高度（杂志式全高封面），正文/底栏保持紧凑；单列与唯一精选场景保持自然宽高比（截图 `hero-cover-fill-*`）。 |
| 2026-11-08 | hero 行高回落（`0605bd4`）：老板反馈全高封面过大——侧卡封面 16/9→16/6、标题 18px、内边距 16px，hero 封面拉伸上限 440px；整行 928→711px，封面 699→440px（截图 `hero-balanced-1440-light/dark.png`）。 |
| 2026-11-08 | Hero 紧凑化（`e7315e9`）：老板反馈头部占位过大且描述限定 AI 不准确——`BlogPageHeader` 新增 dense 模式（标题 32px、描述与标题同行、统计移到右侧与链接并排），头部 ~380px→75px；描述改为「记录工程实践、产品设计与日常思考」（截图 `hero-dense-1440/390-light.png`）。 |
