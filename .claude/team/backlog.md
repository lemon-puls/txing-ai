# 博客模块 Backlog

> 更新时间：2026-11-18
> 状态：`todo` / `doing` / `review` / `done`

## 进行中

### P1 — 生图与聊天界面视觉重构（单色高级感） · `done`（2026-11-18；光/暗/1250/390 浏览器验收）
- 老板反馈：先「太古板」，后明确「蓝紫配色 AI 味太浓，要高级简洁」。
- 做法：放弃渐变/发光/彩色图标，改为黑白灰单色系；`--ui-*` 设计令牌统一浅/暗色；序号灵感卡；模型下拉分组与中性徽标；自绘画幅 chip；中性 spinner 生成态；结果图去气泡成细描边卡片 + 文本元信息；主操作墨色/白色反转；侧栏/气泡/输入框/发送按钮统一细描边与小圆角；工具图标灰度化；修正失效的 `--el-color-primary-rgb` 阴影。
- 验收：`chat-neutral-*` 证据；1250 无裁切、390 无横向溢出、暗色正常；`pnpm build` / `go build` 通过。

### P1 — AI 对话支持生图（模型内置 + 比例 + 提示词优化） · `done`（2026-11-18；真实 Seedream 端到端 + 浏览器验收）
- 需求：/chat 支持生图，交互参考豆包/ChatGPT/即梦；老板拍板模型选择器内置生图模型、首版文生图+比例选择+提示词智能优化、普通用户 3 张/天（管理员不限）。
- 实现：共享 `internal/service/imagegen`（provider 解析/mock/image-openai/尺寸映射/字节探测/重试，博客配图改为薄封装）；WS 新增 `image` 类型与 `images/imageStatus`，复用 StreamSession 支持 stop/resume；生图结果存 COS `chat/images/{userId}/{convId}/`，落库只存 key、详情现签；新增 `GET /api/chat/image/quota`、`POST /api/chat/image/optimize`；前端生图模式（徽标/比例/优化/额度/占位卡/图片卡/预览/下载/再生成/重试）、暗色与 390 适配；生图会话切文本模型时把生图消息换成文本占位，避免空 assistant 进入 LLM 上下文。
- 验收：12/12 PASS；报告 `.claude/team/reports/blog-chat-image-qa.md`；测试会话与 COS 对象已清理。

### P0 — 热点生成失败「assignment to entry in nil map」 · `done`（2026-11-16；重跑成功 15 条）
- 现象：11-16 生成失败，错误「内部错误: assignment to entry in nil map」。
- 根因（堆栈定位）：项目元信息 LLM 的结果初始化漏了新增的 `Domains` map，写入 `res.Domains[norm]` panic。此前修的降级路径 nil map 是同类问题的另一处。
- 修复：元信息 res 初始化补 `Domains`；降级路径初始化全部 4 个 map；meta 合并前防御性初始化；recover 加 `debug.Stack()` 便于下次定位。
- 验收：新增 2 个回归测试；重跑 11-16 采集 success（15 条，领域分布 ai/itnews/cloudnative/fullstack 无 opensource 残留），日报 `hotspot-2026-11-16` 生成（11 个锚点）。

### P2 — 热点条目去掉「AI 生成」标签 · `done`（2026-11-16）
- 老板反馈：热点条目上的「AI 生成」标没必要（页面头部与日报详情已有 AI 说明）。
- 修改：卡片 tag 行移除 AI 生成标签与对应样式；详情页徽标、作者「AI 助手」、noindex 等披露保持不变。
- 验收：`/dash/hotspot` 卡片 0 个 AI 生成标，tag 行只含领域/分类。

### P1 — 热点领域重整：opensource 退化为采集源，项目按技术领域归类 · `done`（2026-11-16；真实运行验收）
- 老板反馈：开源项目已有独立 Tab，新闻 Tab 下还有「开源项目」领域，混乱。
- 新模型：Tab=内容形态（news/project），domain=技术分类（ai/fullstack/itnews/cloudnative/other）；opensource 仅作为采集源标识（设置名改为「开源项目（采集源）」）。
- 实现：采集提示词区分「领域分类」与「查询清单」，项目按技术领域归类；GitHub Trending 候选占位 other；项目元信息 LLM 新增 domain 输出并回填（含同日已有条目）；调度器启动时一次性迁移存量（20 条：新闻→itnews，项目按关键词→cloudnative/ai/fullstack/other）；meta chips 排除 opensource 并追加「其他」。
- 验收：真实运行 15 条（8 新闻 ai/itnews + 9 项目 ai + 1 项目 cloudnative），无 opensource 领域残留；两个 Tab 领域 chips 一致（AI/全栈/IT新闻/云原生/其他）；分类 tags chips 仅项目 Tab；迁移日志确认 20 条完成。

### P2 — 热点开源项目收藏 + 左侧悬浮入口 · `done`（2026-11-15；浏览器验收）
- 需求：热点开源项目支持收藏，左侧悬浮入口查看。
- 实现：`utils/hotspotStarred.js`（localStorage，上限 100，事件广播）；`HotspotStarredDock.vue` 左侧 dock + 抽屉面板（中文名/star/语言/标签/发现日期 + 日报锚点/原文/移除/清空）；项目卡片「☆ 收藏/★ 已收藏」按钮（仅 kind=project）。
- 验收：收藏 2 个项目 → dock 徽标 2、面板展示完整、刷新后保留；取消收藏实时同步；新闻卡无按钮；`/dash` 重新 embed 后生效。
- 证据：`hotstar-panel.png`。


### P1 — 超管问答再次限流：过期 token 静默降级为匿名 · `done`（2026-11-15）
- 现象：超管又被「提问次数已达上限」拦截；SSE 请求无自动刷新 token。
- 根因：qa 路由用 OptionalAuth，access token 过期后静默当匿名 → 命中限流 429；前端 SSE 客户端（postSSE）也没有 401 刷新逻辑，普通 apiClient 的刷新流程覆盖不到它。
- 修复：① 后端检测「带 Bearer 但验证失败」返回 401 JSON「登录已过期」；② postSSE 收到 401 时走 `authService.handle401Error` 刷新并重试一次（`__retried` 防循环）。
- 验收：伪造过期 token curl → 401；有效超管 token → 200 SSE；`pnpm build` 通过。

### P2 — AI 问答历史本地持久化 · `done`（2026-11-15）
- 需求确认：老板选择本地保存方案（不做服务端会话）。
- 实现：按 `article:<slug>` / `global` 分别写 localStorage，保留最近 30 条消息与会话 ID；发送时先存问题，完成/失败/停止/卸载时存最终回答；切换文章自动切 key；空回答过滤、历史不以 assistant 开头。
- 验收：提问后刷新页面，抽屉恢复 2 条消息（用户问题 + 91 字回答），sessionId 复用；不同文章历史隔离。
- 说明：服务端 `blog_qa_logs` 仍只用于审计，不作为对话回放；换设备不同步。

### P1 — 划词提问对长选区不生效 · `done`（2026-11-15）
- 现象：选中多段内容后没有浮出「问 AI 这段」。
- 根因：划词上限写死 500 字，跨段选择普遍超过上限被静默隐藏；追问引用又只保留 500 字。
- 修复：选择上限放宽到 8–2000 字；追问引用截断到 1200 字；保留按钮位置/选区校验逻辑。
- 验收：自动化选中 1158 字跨段文本，按钮正常浮出并打开抽屉，quote chip 1143 字。

### P1 — 超管问答免限流 + 限流失败 UI 卡死 · `done`（2026-11-15）
- 现象：超管也被「提问次数已达上限」拦截；限流时回答气泡一直显示「…」和「停止」按钮。
- 修复：公开 qa 路由加 OptionalAuth；先判断 userId 再判断 role（避免匿名 panic）；超管跳过 CheckQALimit，非超管返回 HTTP 429 JSON；前端 SSE 请求带 Authorization，并在失败时取消揭示队列、复位 streaming/pending、移除空回答气泡。
- 验收：临时把单 IP 限制调为 1 后，匿名 curl 返回 429 JSON；超管 token curl 返回 200 SSE；浏览器匿名失败后仅保留提问消息、无「停止」、错误文案在底部；恢复超管 token 后正常流式回答。测试配置已恢复默认。

### P1 — 阅读伴侣流式不生效 & 抽屉拖拽卡顿 · `done`（2026-11-15）
- 现象：回答一次性出现；拖拽调宽卡顿。
- 根因：① 流式内容写在 push 前的原始对象上，Vue 未追踪，只在结束时整体渲染；② SSE 网络块一次 300+ 字，即使响应式正常也会成段跳；③ 拖拽每个 pointermove 都改 Vue ref，整棵消息树重渲染，且 EP drawer width 有 transition。
- 修复：改用数组返回的响应式代理；增加 30ms 揭示队列（积压自适应步长）；滚动仅在接近底部时执行；拖拽改为 rAF 节流直接改 DOM width，拖动期间禁用 transition，pointerup 再同步 ref/localStorage，setPointerCapture 容错。
- 验收：rAF 采样出现 162 个递增档位（修复前 3 个）；拖拽过程中 inline width 连续变化（640→800px），结束后宽度与 localStorage 一致；`/dash` 重新 build+embed+重启后同样生效（本地 QA 限流已恢复默认）。

### P1 — AI 阅读伴侣流式工具过程 + 抽屉拖拽调宽 · `done`（2026-11-15；浏览器验收）
- 老板需求：阅读伴侣要流式输出并展示工具调用信息；抽屉支持左右拖动调宽。
- 实现：AskCompanion 的 SSE 回调补齐 tool_call/tool_result（与 AskBlog 一致）；前端在每个回答气泡内渲染工具步骤（联网搜索/抓取网页，运行中脉冲、完成/失败状态），底部 hint 同步「正在…」；抽屉左侧 10px 拖拽手柄，宽度 clamp 320–min(900,视口-80)，localStorage 持久化，双击恢复 420，移动端隐藏并 100% 宽。
- 验收：真实提问 plannotator，SSE 先出现「联网搜索进行中」「抓取网页进行中」→ 完成 → 正文逐字流式输出；拖拽后 drawer inline width 640px 且 localStorage 记录，刷新后保持。
- 证据：`companion-stream-tools2.png`、`companion-resized.png`。


### P1 — 热点卡片与正文数字口径冲突 · `done`（2026-11-15；全量比对 0 不一致）
- 现象（老板反馈）：univer 条目头部「今日 +1041」，正文写「今日新增约 495」。
- 根因：同日重跑会刷新 stars_today，但写作只处理新条目，同日已有条目沿用旧 intro。
- 修复：写作覆盖全部入选条目（含同日已有，使用最新指标）；回填已有条目 summary；降级写作同样覆盖；提示词要求数字原样使用输入值。复跑后 univer 正文为「今日 +1041 stars，总计 25296 stars」，全部 active 项目卡片/正文比对 0 处不一致。


### P1 — 详情页 AI 阅读伴侣接入联网搜索 + 项目示例细化 · `done`（2026-11-15；真实问答验收）
- 老板反馈：问 AI 只用文章内容，缺联网能力；项目「能做什么」示例太少太短。
- 实现：AskCompanion 绑定工具循环（优先 DeepSeek 搜索/抓取，5 搜/3 抓上限；未配置回退 web_search_tool）；提示词要求先本文后联网、给出可点击来源并区分「本文/联网」；前端文案改为「优先基于本文，必要时联网检索补充」。项目示例升级为 3-5 条 ×50-100 字（场景→操作→结果），小节标题「能做什么（具体场景）」。
- 验收：真实提问「univer 支持哪些 AI 能力」，模型 3 轮工具调用后引用 univer.ai / docs.univer.ai / GitHub 链接作答，并先说明“本文没有写清楚”；日报项目示例变为 3 条具体场景（嵌入 SaaS、协同、批量转换等）。

### P1 — 开源项目信息增强（star/增速/创建时间/中文名/分类/示例） · `done`（2026-11-15；真实运行验收）
- 老板需求：卡片直接显示 star 数、增速、起始时间；标题在 owner/repo 基础上加 AI 中文名；项目分类标签便于筛选；文章里用通俗例子说明项目能干嘛。
- 实现：条目表新增 `cn_name/tags/examples/stars/stars_today/repo_created_at/language`；GitHub API 补创建时间；独立的项目元信息 LLM 调用（中文名 4-12 字、1-3 标签、2-3 条 ≤40 字示例，覆盖全部入选项目）；卡片标题「中文名 · owner/repo」+ 指标行 + 分类标签；开源 Tab 增加分类 chips；文章 H3 用中文名、元信息行、正文后「能做什么：」列表；公开接口支持 `tag` 过滤 + meta 返回 `projectTags`；后台条目表增加分类/仓库列。
- 验收：真实运行 15 条（5 新闻 + 10 项目）；项目中文名/标签/star/今日增速/创建时间/语言/示例全部落库；`tag=AI Agent` 过滤 6 条；文章展示中文名、仓库指标与示例列表；前台卡片与分类 chips 正常；1250 无横向滚动。
- 证据：`hotspot-project-rich.png`、`admin-hotspot-rich.png`。
- 补修：/hotspot 路由未套 HeaderLayout 导致顶部导航缺失；复制博客首页时误带「问博客」FAB。已改为 HeaderLayout 包裹并移除 FAB（2026-11-15）。页头右侧「归档 / 知识库」链接同样为复制残留，已移除，仅保留「← 博客」返回（2026-11-16）。


### P1 — 热点开源项目改为 GitHub Trending 直连 + 稳定性修复 · `done`（2026-11-15；真实运行 10 项目全部命中当日榜单）
- 老板反馈：开源项目没有一个是 GitHub 当日热门榜的，问是否实现有问题/应直连。
- 根因：此前只依赖 DeepSeek 搜索，覆盖 Trending 不稳定；且多次运行出现「只有项目没有新闻」「正文有条目列表却看不到」。
- 修复：① 新增 GitHub Trending 直连采集（无官方 API，抓 HTML，goquery 解析；与 LLM 采集并行、30s 超时+重试；title=owner/repo，描述进 SummaryHint，rerank=3/authority=4）；② 同日重跑：重新入选的归档条目恢复 active，未入选的当日条目归档，正文与列表一致；③ 写作 402/限流降级为检索摘要，状态 partial；④ 采集输出截断时逐对象抢救候选；⑤ 采集 MaxTokens 8192→16384。
- 验收：真实运行 15 条（5 新闻 + 10 项目），项目与 GitHub Trending 当日榜前五完全一致（modern-web-guidance、plannotator、chrome-devtools-mcp、open-code-review、claude-trading-skills）；日报两节 + 15 个锚点；前台两 Tab 分别 5/10 条。
- 证据：`hotspot-final-projects.png`。


### P1 — 热点采集条数偏少 / 开源项目缺失修复 · `done`（2026-11-15；真实 DeepSeek 验收 12 条含 4 个项目）
- 现象（老板反馈）：真实运行只生成 3 条、没有热点开源项目。
- 根因：① `min_heat=60` 在真实 rerank 分布下过严；② 检索窗口只有昨天，周末候选少；③ 采集提示词没有覆盖/类型要求，LLM 候选集中在 AI 新闻；④ 部分 LLM 候选 URL 与搜索结果不一致，观测缺失导致 heat≈0 被过滤；⑤ 同日重跑正文只含本次入选，旧条目锚点丢失。
- 修复：热度默认降至 45；检索回看 3 天；提示词增加每领域/双类型覆盖、12–25 条候选、禁止重复查询与编造；标题归一化兜底观测；news/project 类型覆盖保障（仅补 rerank>0 真实候选）；同日正文覆盖当天全部 active 条目；默认开源查询改为 `site:github.com` / HN。
- 验收：最终真实运行 12 条（8 新闻 + 4 项目），status success，Search 12 / ¥0.06；`/hotspot` 两 Tab 分别 8/4 条，日报两类小节与 12 个锚点齐全；单测通过。
- 证据：`hotspot-public-real.png`、`hotspot-projects-real.png`。生产库若已有旧设置，需要在「热点管理」把最低热度改为 45（或重建 settings 行）。


### P1 — 博客 AI 写作模型从 deepseek-v3 切到 deepseek-flash · `done`（2026-11-15；真实改写验收）
- 现象：编辑器 AI 改写实际请求 `deepseek-v3`（默认值），6/6 命中 Eino DeepSeek 渠道并映射为 `deepseek-chat`（已过官方停用日期的兼容别名）；DeepSeek 官方现仅推荐 `deepseek-flash` / `deepseek-v4-pro`。
- 修改：① `defaultAIModel` 改为 `deepseek-flash`；② `config.yaml.sample` 的 `blog.qa_model` 默认写 `deepseek-flash`；③ 本机 runtime 配置新增 `blog.enabled/qa_model`；④ 渠道「Eino DeepSeek」models 与 mappings 增加 `deepseek-flash → deepseek-flash`。
- 验收：真实调用改写 2 次，请求 `deepseek-flash` → 渠道 11 → 上游 `deepseek-flash`，均成功；单测通过。
- 注意：渠道模型是数据库配置，**生产库需同样添加 `deepseek-flash`**；否则 resolver 失败会静默回退默认 OpenAI 端点。规则已写入 blog-backend skill。


### P0 — 技术热点收集/展示（AI 日报 + /hotspot） · `done`（2026-11-15；mock 全链路 + 真实 DB 集成测试 + 浏览器验收）
- 需求确认：grill 10+ 轮，定稿 `docs/hotspot_design.md`；列表按条目、每日整篇日报、点击条目跳文章锚点、DeepSeek 搜索/抓取以工具暴露给 agent 且供应商可换、独立 `/hotspot`、自动发布并标记 AI、分发边界排除、只生成当天不支持历史回填、URL 去重 + 90 天保留。
- 后端：3 张表 + 文章 `ai_generated/source_type`；两阶段采集/写作；热度综合分；工具+token 上限；进程内调度（到点/失败重试 2 次/清理）；8 个 API；mock/deepseek 双 provider（key AES-GCM 加密、不回显）；分发边界全链路过滤 + 服务端 noindex。
- 前端：公开 `/hotspot`（双 Tab、领域 chips、日期分组、滚动加载、详情锚点/原文双入口）、博客导航「热点」、详情页 AI 徽标/作者/锚点高亮、后台「热点管理」（设置/运行记录/条目/立即生成 + 菜单红点）。
- 验收：mock 生成 4 条（两新闻两项目）、run success、搜索/抓取计数与成本正确；同日重跑复用文章；持续关注路径验证；翻页 `limit=1` 不丢同日条目；并发第二次触发被拒且 running=true；RSS/sitemap/列表/推荐/标签/系列/归档均排除 AI 日报；1250/1582、暗色、移动端无横向滚动。真实 DeepSeek 生成待老板在后台填入 Key 后验收（不把 Key 发到对话里）。
- 证据：`.claude/team/reports/evidence/hotspot-*.png`、`admin-hotspot-*.png`。


### P1 — 同步筛选组合化 + 批量推送多平台 · `done`（2026-11-15；浏览器 + 接口验收）
- 老板反馈：批量推送不应单选平台；筛选需支持「所有平台均同步 / 均未同步 / 只同步指定平台」等组合。
- 实现：① 每个平台三态（任意/已同步/未同步），条件之间 AND，面板内含「全部已同步 / 全部未同步 / 重置」快捷；参数 `syncFilters=csdn:synced,juejin:unsynced`；② 批量条平台改为多选下拉，逐平台调用批量推送并汇总结果，按钮文案「批量推送到 N 个平台草稿箱」。
- 验收：`csdn:synced`=1、`csdn:synced,juejin:unsynced`=0、`csdn:unsynced,juejin:unsynced`=63、`csdn:synced,juejin:synced`=1；UI 组合筛选与批量多选正常；`pnpm build` 与后端测试通过。
- 二轮（老板反馈「不要只显示 +1」）：多选下拉去掉 `collapse-tags`，宽度 210px 并加标签间距，已选平台（CSDN + 稀土掘金）全部平铺展示。
- 规则更新到 blog-ux skill。


### P1 — 文章管理列表多平台适配 · `done`（2026-11-15；浏览器验收 1582/1250；证据 `.claude/team/reports/evidence/list-multi-platform*.png`）
- 老板反馈：列表页仍按单平台（掘金）做，需针对多平台调整。
- 实现：① 筛选改为「同步平台 + 同步状态」两级（切换平台清空状态，避免串平台）；后端筛选改 `EXISTS/NOT EXISTS`；② 每个已连接平台一列（状态标签 + 阅读数，悬浮看互动数据）；③ 列宽重排（文章 220 / 状态 88 / 可见性 84 / 知识库 128 / 系列 88 / 平台 108 / 阅读 72 / 更新时间 104 / 操作 172），宽屏 1582 零溢出；④ ≤1399px 合并为单个「同步」列（平台名+状态堆叠）并收起系列/阅读/更新时间，1250 零溢出；⑤ 批量推送增加目标平台选择，按钮文案带平台名。
- 验收：1582/1250 均无横向滚动；筛选平台切换后状态重置；批量条出现平台下拉；`pnpm build` 与后端测试通过。
- 规则写入 blog-ux skill。


### P1 — 修复「删掉后再导入」撞 slug 唯一键 · `done`（2026-11-15；真实账号验收）
- 现象（老板反馈）：删除《ElasticSearch 读写 更新 批量操作执行原理》后重新导入报 `Duplicate entry ... for key blog_articles_idx_blog_articles_slug`。
- 根因：项目用 `delete_time` 软删除，唯一索引仍占用；`uniqueSlug` 只统计未删除行 → 分配了已被占用的 slug。
- 修复：① `uniqueSlug` 改 `Unscoped()`，软删除行一并计入（影响所有新建文章，避免 500）；② 导入时若命中同标题的软删除文章 → 恢复该行、覆盖内容、状态重置 `draft`，保留原 id/slug（无 `-2` 后缀、不产生孤儿版本）。
- 验收：重新导入同一篇 → 返回「已恢复此前删除的同标题文章并导入最新内容」，articleId=920187，slug 保持原值，状态 draft，4 张图均在本站 COS；规则写入 blog-backend skill。


### P1 — 导入文章时把平台图片转存到本站 COS · `done`（2026-11-15；真实账号验收）
- 问题（老板反馈）：从三方平台导入后，正文图片仍指向平台图床（juejin byteimg / csdn csdnimg），可能失效或防盗链。
- 实现：新增 `sync_import_images.go`——正文 Markdown/HTML 图片与封面逐张下载（5MB 限制）→ `PutObject` 到 `blog/import/<platform>/<sha1>.<ext>`（内容哈希去重）→ 引用改为本站稳定地址（`CanonicalObjectURL`，无签名；读取时 `presignContent` 现签）；代码围栏内不改写；单张失败保留原链接并记录警告，导入结果面板展示。
- 验收：从 CSDN 导入含图文章（21 张）全部转存本站 COS、0 张残留平台链接；库内正文无 `q-sign`、封库存 key；测试文章与 21 个 COS 对象已清理；单测与构建通过。


### P2 — 平台凭据自动续期（浏览器扩展 + 失效提醒） · `done`（2026-11-15；接口/UI/扩展语法验收）
- 背景：后台部署云端，作者在本地 Win 浏览器登录 CSDN/掘金，Cookie 过期需手填。
- 方案（老板确认 A+D）：Chrome 扩展在本地读 Cookie（`chrome.cookies`，含 HttpOnly）→ 变化即时（10s 防抖）+ 30 分钟 alarm 兜底 → HTTPS 推送云端 `/api/blog/sync/agent/credential`。
- 安全：独立接入令牌（`bgsync_` 前缀，库存 SHA-256，明文仅显示一次），只允许写凭据、可吊销；服务端复用手动粘贴的 AES-GCM 加密链路；扩展权限仅 cookies + 平台域名，服务器域名用 optional_host_permissions 由用户手势授权。
- 后台 UI：账号卡新增「自动续期（浏览器扩展）」区块 → 生成/复制/吊销令牌、最近自动同步时间；每日自动校验凭据，失败在账号卡显示「凭据校验失败：原因」。
- 扩展：`tools/sync-extension/`（MV3：background/options/popup + README 安装步骤）。
- 验收：令牌生成/列表/吊销、无效令牌拒绝、无效 Cookie 校验失败不覆盖；扩展 JS 语法检查通过；`pnpm build` 与后端测试通过。真实端到端需老板在本地 Chrome 加载扩展并填地址+令牌（部署后）。
- 规则已沉淀到 `.claude/skills/blog-ux/SKILL.md`。


### P1 — 同步平台「账号与导入」页重构 · `done`（2026-11-15；浏览器验收 1582/亮暗；证据 `.claude/team/reports/evidence/sync-refactor-*.png`）
- 按老板反馈重构：① 顶部平台切换器（一次只显示一个平台），账号卡与导入卡改为**上下布局**；② 平台头像改用官方 logo（掘金 SVG、CSDN PNG，落盘 `src/assets/logos/`）；③ 导入默认只显示「导入文章」按钮，点击后展开列表卡片，支持收起；④ 「全量同步」加二次确认（写明上限与跳过规则）；⑤ 去掉「加载更多」按钮，改为滚动到底自动加载（监听 `.main` 容器，加载后若哨兵仍在视口内继续加载）。
- 平台状态保持按平台隔离（切换不串台），CSDN/掘金导入折叠态各自独立。
- 验收：平台切换与 logo 正常；导入展开→自动加载 10→20→61 篇；全量同步确认弹窗文案正确；`pnpm build` 通过。
- 全局规则沉淀：多平台顶部切换/官方 logo/状态隔离、长列表自动加载（真实滚动容器）、批量操作二次确认、导入面板默认收起 → 写入 `.claude/skills/blog-ux/SKILL.md`。


### P1 — 导入去重补跨平台维度 · `done`（2026-11-15；真实账号验收）
- 问题（老板反馈）：同一篇文章从 CSDN 与掘金各导入一次，站内出现两份（920133/920134）。
- 原有口径：`blog_import_records(platform, platform_post_id)` 只做**平台内**去重。
- 修复：导入前按**标题归一化（去除所有空白）**查站内文章；命中则只登记该平台映射并跳过（reason「同标题文章已存在（跨平台去重）」），不再建重复文章。
- 数据修复：保留内容更全的掘金版 920134（6041 字），删除 CSDN 重复文章 920133；重新导入 CSDN 同篇后，CSDN/juejin 两条映射均指向 920134。
- 规则已沉淀到 `.claude/skills/blog-backend/SKILL.md`（去重口径与排查 SQL）。
- 验收：重新导入返回 skipped + articleId=920134；库中仅一条文章、两条平台映射；单测与构建通过。


### P1 — CSDN 全链路打通 + 导入状态按平台隔离 · `done`（2026-11-14；真实 Cookie 端到端）
- 修复（老板反馈「点 CSDN 刷新列表，掘金也显示」）：导入列表/勾选/结果原是全局状态，改为 `importStates[platform]` 按平台隔离；两个平台互不串台（实测：CSDN 17 行、掘金 0 行）。
- 编辑器同步卡升级为多平台：连接平台 Tab 切换（掘金/CSDN）、各自状态/指标/记录与操作；发布弹窗改为「同时发布到 CSDN / 稀土掘金」多选，掘金首次发布才要求分类标签，CSDN 用文章标签自动填分类。
- 后端补齐：`saveArticle` 需要 `content` HTML（复用 renderMarkdownHTML）+ `type/creation_statement/level/id` 等字段；标签/分类用文章标签名（新增 SyncPost.TagNames 与 articleTagNames 查询）；新增 `PlatformTaxonomyRequirer` 能力接口——掘金发布强制分类标签，CSDN 自由文本不强制。
- 实测（真实账号）：CSDN 草稿推送成功（draftId 170781057）；直接发布成功（同 id，status published），文章已出现在 CSDN 列表页（标题可检索）；重复推送更新同一篇（覆盖语义与掘金一致）。
- 注意：验证时把《把提示词当代码》发布到了老板 CSDN 账号（id 170781057），如需移除请在 CSDN 内容管理删除；其余测试数据已清理。
- 验收：单测（签名/列表解析/HTML→Markdown/保存 payload/cookie）全过；`go build ./...` + `pnpm build` 通过；UI 截图证据 `sync-per-platform-import.png`、`editor-csdn-sync-card.png`。


### P1 — 接入 CSDN 平台（第二个平台，验证适配器抽象） · `done`（2026-11-14；接口形态取自 Articli 验证实现；单测 + UI + 未配置错误路径验收；证据 `.claude/team/reports/evidence/sync-csdn-platform.png`）
- 后端：`sync_csdn.go` 适配器——`bizapi.csdn.net` + 阿里云 API 网关签名（X-Ca-Key/X-Ca-Signature，AppKey 为 CSDN Web 端公开常量；stdlib 移植签名算法）；凭据验证（`/community-personal/v1/get-personal-info` 取昵称）；发布/存草稿同一端点 `mdeditor/saveArticle`（status=0 发布 / 2 草稿，带 id 即更新覆盖，payload 含 markdown+html、Description≤256、tags/categories 逗号分隔、cover）；图床转存（imgservice，**未验证**，失败降级保留原链接）；反向导入列表/详情（**未验证**，形态差异会透传错误）；分类/标签为自由文本，Taxonomy 返回不支持。
- 前端：平台徽标/名称/Cookie 占位/获取指引（blog.csdn.net）平台化；未连接平台账号卡占满单列（原双栏左空）。
- 修复：外链封面曾被误签成坏链（coverKeyValue 仅本桶提 key，CSDN 导入的封面直接受益）。
- 验收（真实 Cookie 端到端）：凭据验证返回「Lemon 程序馆」；**文章列表**改为抓公开列表页 `blog.csdn.net/{username}/article/list/{n}`（管理 API 列表端点实测 404，且无头浏览器被 WAF 403，后端直连可用），解析出 17 篇（id/标题/日期/阅读数）；**向导入**单篇成功（5696 字、26 个代码块、0 残留 HTML），借助新增的 HTML→Markdown 转换（标题/段落/代码块/图片/链接/列表/引用/表格简式）；重复导入仍走既有去重。**图床转存与发布（saveArticle）仍未验证**——CSDN 的图床/发布接口需要 Cookie 里的 UserName 与更多登录态，等老板实测后再修。
- 标记：CSDN Cookie 通常含 UserName 与登录态，过期时间较长但同样需要定期更新。


### P3 — 文章详情页不再展示封面图 · `done`（2026-11-14；老板要求）
- 详情页移除 `.article-cover-wrap` 封面块及 `coverFailed` 状态、相关样式；正文内插图不受影响，列表卡片/分享卡片/OG 仍使用封面。
- 验收：文章页无 `.article-cover` 元素，标题摘要后直接进入正文；`pnpm build` 通过。


### P3 — 截断文本补悬停全文 + 全局规则落 skill · `done`（2026-11-14；老板反馈「系列内顺序标题看不全」并定全局规则）
- 修复：编辑器「系列内顺序」标题加 `:title`；同时全量排查博客模块的截断文本（`text-overflow: ellipsis` / `line-clamp`），补齐：文章列表卡片标题、版本历史标题、AI 配图小节名、图片库文件名、数据看板 Top10/未同步清单/动态、阅读伴侣 chips、文章卡片标题与摘要、列表行摘要、主题选择器、系列卡/上下篇标题、阅读器主题名、搜索关键词 chip、高频提问与排行标题等。
- 全局规则（已写入 `.claude/skills/blog-ux/SKILL.md`「全局 UI 规则」+ `.claude/skills/blog-qa/SKILL.md`「必测」）：**凡动态文本被截断（ellipsis/nowrap/line-clamp），必须有 `title` 或 tooltip 可查看全文**；新页面/组件评审与验收逐项检查，纯装饰文本豁免。适用于全站，不止博客模块。
- 验收：DevTools 逐项断言 `title` 非空（系列 5 条全部命中）；`pnpm build` 通过。


### P1 — 掘金发布与覆盖更新 · `done`（2026-11-14；真实账号端到端验收：首次发布、覆盖重发均成功）
- 老板追问「编辑器发布不也是调接口吗」→ 正确。抓包定位到真正差异：**`encrypted_word_count` 不是正文字数，而是 `(origin ^ 538942) + 538942` 的混淆值**（来自编辑器 `maskCount` 实现；实测 real=332 → 1077680 与抓包完全一致）。此前两个字段填同一个数，服务端静默返回 `data=null`（表现为「发布成功但拿不到文章 ID」）。
- 另一实测口径：**正文/摘要过短也会被静默拒绝**（返回 null，不报错）；补足内容后同一请求即成功。
- 能力（已实测）：**首次一键发布**（分类 + 标签弹窗）成功返回 article_id 与 `/post/{id}`；**已发布文章重新发布**返回原 article_id（覆盖正文、保留阅读/互动，平台后台手动修改会被覆盖，按钮有二次确认与警示）。
- 后端：发布 payload 完整（origin/encrypted 双字段按公式）、CSRF token 自动获取（`HEAD /user_api/v1/sys/token` + `x-secsdk-csrf-token`）、重发自动复用平台分类/标签（tag_ids 数字容错）、失败给出可操作原因；`article/delete` 可用于清理。
- 前端：未发布 → 「更新掘金草稿 + 直接发布（分类/标签弹窗）+ 或去掘金编辑器发布」；已发布 → 「更新掘金草稿 + 重新发布（覆盖）」；发布前自动保存、并发防抖、覆盖警示。
- 验收：UI 首次发布返回 postId 并可在掘金打开；重发返回同一 article_id；单测 12 项全过；测试文章、掘金测试草稿与测试发布文（article/delete）均已清理。
- 四轮（老板需求「发布时可选择同时同步到第三方平台，按钮简化为发布」）：顶栏与窄屏底栏按钮「保存并发布」→「发布」；点发布先弹发布选项：可勾选「同时发布到稀土掘金」（记住上次选择），未在掘金发布过时展开分类胶囊 + 标签选择，已发布过则提示将覆盖原文章；确认后先完成站点发布（含发布前检查，失败不继续），再同步平台，平台失败不回滚站点发布并单独提示原因。实测：新建文章 → 勾选同步 → 发布，站点 published、掘金 published（postId/链接回填），提示「已发布，并已提交掘金审核」。修复新文章保存后路由异步导致 articleId 为 0 的竞态（记录 lastSavedArticleId）。
- 三轮（老板问「必须先推草稿才能发布吗」）：**不需要**。去掉「直接发布」按钮上多余的「已有草稿」禁用条件——发布时会自动创建/更新草稿再发布（实测 920130：无任何推送记录，直接发布成功）。同时补上导入文章的映射复用：导入/标题映射到平台文章的文章，发布走「更新原文章草稿再发布」，不会在掘金产生重复文章；编辑器也会把平台映射的 postId 合并进同步状态，正确显示「重新发布（覆盖）」。修复 `v-else` 误绑导致按钮重复显示的问题。
- 二轮（老板反馈「标签列表与掘金不一致、分类样式统一」）：标签默认列表差异根因是 `query_tag_list` 未传 `sort_type`——掘金面板用 `{cursor,key_word,limit,sort_type:1}` 取热门/推荐列表（0=字母序冷门、2=AI 专题）；已按 1 修正，默认列表变为「前端/后端/JavaScript/面试/GitHub/Vue.js/Java/架构…」与掘金一致。分类从下拉改为掘金同款胶囊按钮（选中主色浅底），标签下方加「还能添加 N 个标签」提示。证据 `.claude/team/reports/evidence/publish-dialog-juejin-style.png`、`publish-tags-juejin.png`。

### P1 — 重构「同步平台」页视觉 · `done`（2026-11-14；老板反馈「太丑了」；浏览器验收 1582/1250、亮暗、列表/重绑定/看板；证据 `.claude/team/reports/evidence/sync-redesign-*.png`）
- 旧问题：内容区锁 860px、右侧大片空白；默认下划线 Tab 生硬；连接卡把大空 Cookie 文本框当主角（重新绑定是低频操作）；导入区按钮零散；看板 5 张同款白盒、图表区空洞。
- 重构：① 视图切换改分段胶囊（替代下划线 Tab）；② 页面宽度 1180px，标题/描述/操作重新排版；③ 账号卡收敛为「平台徽标 + 名称 + 已连接 chip + 昵称/验证时间」，凭据表单默认收起，仅未连接或点「重新绑定」时展开；获取 Cookie 指引收进 details，3 步编号；④ 导入区独立整宽面板：标题+说明+主按钮，列表工具条合并（全选/已选/加载更多/全量/同步选中），空态换成引导文案；⑤ 看板：5 张卡合并为一条分栏统计带（首项主色强调）、覆盖率改环形图 + 未同步 chips、趋势柱状加渐变、图表轴/网格/图例配色随亮暗主题切换。
- 验收：连接态不再出现大文本框；展开重绑定正常；列表 10 行与工具条对齐；看板统计带/环形图/Top10/动态正常；暗色可读；1250px 无横向溢出；`pnpm build` 与后端测试通过。
- 二轮（老板反馈「还是丑，为啥不占满宽度」）：去掉 1180px 上限，页面占满内容区；宽屏下账号卡改右侧 340px 粘性竖排（导入区主列），账号卡内补「推送/图片/重推/导入」工作说明；窄屏（≤1100）回落单列、账号卡在上；趋势只有当天基线时改为「今日已记录基线」说明块，不再画一整块空图；统计带改 `auto-fit` 自适应列宽。验收 1760/1250/390 无横向溢出，列表与看板均占满。


### P1 — 三方平台运营看板与批量同步 · `done`（2026-11-14；老板确认「并入同步平台页 Tab + 每日快照 + 看板/文章级/批量全做」；真实账号端到端验收；证据 `.claude/team/reports/evidence/platform-*.png`）
- 数据层：`blog_platform_articles`（平台文章缓存，6h TTL，含阅读/点赞/评论/收藏）、`blog_platform_stat_daily`（每日累计快照，趋势图数据源）；新增每小时快照协程（缺当日则补，单平台失败不影响其它）。
- 关联回填：平台文章 ↔ 本站文章按「同步记录 → 导入记录 → 唯一标题」三级匹配；标题唯一匹配成功时把平台文章 ID 回填到同步记录，后续精确匹配。
- 看板（同步平台页 Tab 2）：5 张概览卡（平台文章/总阅读/总点赞/总评论/总收藏）、同步覆盖率（本站已发布 vs 已同步 + 未同步清单 + 快捷跳转）、每日新增趋势（新增阅读柱 + 新增点赞线，7/30/90 天）、阅读 Top10、最近同步动态（含失败原因）；平台数据 6h 缓存 + 「刷新平台数据」强制刷新。
- 文章级：文章列表新增「掘金」列（未同步 / 已推草稿 / 已发布 + 阅读数，悬浮显示点赞/评论/收藏/失败原因）；筛选「未同步到平台 / 已同步到平台」；表格多选 + 批量推送到平台草稿箱；编辑器同步卡显示该文平台互动数据。
- 验收：真实账号 dashboard（59 篇 / 总阅读 15924 / 赞 42 / 评论 2 / 收藏 45、Top10、趋势基线、动态）；未同步筛选 13 条、已同步 6 条；批量推送 2 篇成功；编辑器显示「阅读 353 · 点赞 0 · 评论 0 · 收藏 4」；双端构建与单测通过。
- 说明：验收过程中向掘金推送了 3 篇测试草稿（含此前图片转存验证的 1 篇），均在草稿箱，可自行删除；`已同步` 统计口径为「平台文章列表中能对应到本站文章」。


### P1 — 修复代码块行号把 SQL 等代码拆错行 · `done`（2026-11-14；老板反馈导入文章 SQL 块预览错乱；编辑器预览 + 公开页双端验收；证据 `.claude/team/reports/evidence/code-line-numbers-fix-*.png`）
- 现象：`SET GLOBAL ...` 等语句在预览里被拆成「SET」独占一行、其余文本全部挤回第 1 行。
- 根因（存量 bug，非导入引入）：`blogMarkdown.addCodeLineNumbers` 遍历高亮 DOM 时用变量 `current` 记录「第一行」；每结束一个行内 `<span>`（hljs 的 `SET` / 注释等）就把 `currentParent` 重置回第一行，导致 span 之后的文本回到第 1 行。任何「换行后紧跟高亮片段」的代码块都会中招（SQL 最明显）。
- 修复：引入随换行更新的 `currentLine`，span 结束后回到当前行；跨行 span 的 clone 逻辑不变。编辑器 bytemd 预览与公开文章页共用该函数，一处修复双端生效。
- 验收：该 SQL 块 11 行逐行正确（`-- 开启慢查询日志` / `SET GLOBAL slow_query_log = ON;` / 空行 / …）且行号 1–11 对齐、hljs 高亮保留；公开页同样正确；Go 代码块 10 行无回归；`pnpm build` 通过。


### P1 — 反向同步：从第三方平台导入文章（掘金先行） · `done`（2026-11-14；老板需求「全量同步已存在跳过 + 列文章勾选同步」；真实账号端到端验收；证据 `.claude/team/reports/evidence/sync-import-*.png`）
- 架构：`PlatformImporter` 可选接口（ListArticles / FetchArticle）+ 类型断言——新平台实现即出现在导入面板，未实现的平台自动隐藏入口，推送能力互不影响；编排层（分页枚举、去重、建草稿、记录落库）完全平台无关。
- 去重：新增 `blog_import_records(platform, platform_post_id)` 唯一键；导入前查记录 + 文章存在性，已存在直接 skipped；文章被手动删除后清旧记录可重新导入；记录写入失败会回滚刚建的文章，避免下次重复。
- 后端：`GET /api/admin/blog/sync/platforms/:platform/articles`（分页 + 已导入标记）、`POST .../import`（勾选 articleIds 或 all 全量，最多 20 页×20 条）；导入为本站草稿（public/physical 直存）、正文剥离掘金 frontmatter、封面外链保留。
- 顺手修复：`coverKey` 对**外链封面**误提取 key 会导致现签成坏链——新增 `coverKeyValue`，只有本桶 URL 提取 key，外链原样保留（`resolveCoverURL` 同步）。
- 前端：同步平台页新增「从XX导入文章」区：获取/刷新列表、全选、逐行勾选（已导入行禁用并显示「已导入」标签 + 去编辑）、加载更多、同步选中、全量同步（跳过已存在）、结果摘要与失败原因。
- 验收：真实账号列表（10 条/页、cursor 分页、阅读量/发布时间正确）；勾选导入 1 篇成功并可在编辑器打开（正文 13.9k 字、13 张图、无 frontmatter 残留）；同篇重复导入 skipped；全量同步 58 篇成功、1 篇已存在跳过、0 失败；UI 端到端（列表→勾选→同步→结果摘要→已导入标记）通过；单测 9 项（列表分页/详情 payload 含 client_type/frontmatter 剥离等）全过；测试导入数据已全部清理。
- 踩坑记录：① 掘金详情接口必须传 `client_type: 2608`，否则 err_code=0 但 data=null、err_msg=参数错误；② `blog_articles` 无软删除列，去重 SQL 里加 `deleted_at IS NULL` 会让计数恒为 0 → 误判文章已删 → 重复导入（已修）。


### P1 — 多平台同步推送（掘金先行） · `done`（2026-11-14；老板确认「默认推草稿箱 + 图片自动转存」；接口形态取自开源实现逆向验证，不引 MCP 运行时；单测 + 真实接口错误路径 + UI 验收；证据 `.claude/team/reports/evidence/sync-settings-juejin.png`、`editor-sync-card.png`）
- 架构（老板要求抽象解耦、易于扩展）：`PlatformAdapter` 接口（VerifyCredential / Push / UploadImage / Taxonomy）+ `init()` 注册表；编排层（双链展开、图片下载→图床→重写、封面转存、同步记录）全部平台无关——新增平台 = 一个适配器文件 + 注册一行。调研结论：现有掘金 MCP（unomcp/JueJin-MCP 等）要么是无头浏览器方案（需常驻 Chrome、XPath 脆弱、不支持封面）要么只读，故只复用其验证过的端点知识，不引运行时。
- 后端：`blog_sync_accounts`（凭据 AES-GCM 加密落库，接口永不回传原文）+ `blog_sync_records`（文章×平台唯一，幂等重推=更新同一草稿）；7 个管理端接口（平台列表/凭据保存·删除·验证/推送/记录/分类标签字典）；推送流程：`[[双链]]`展开为站内链接（导流）→ 本站图片 presign 下载 → 转存掘金图床重写（单张失败降级保留原链+警告，≤12 张/5MB）→ 封面转存 → 创建/更新草稿 → 失败落记录（保留 draft id 供下次继续更新）。
- 前端：后台菜单新增「同步平台」设置页（Cookie 粘贴 + 验证并保存显示昵称 + 验证连接/断开，含获取方式指引与风险提示）；编辑器右栏新增「同步推送」卡（连接状态/推送/更新草稿/平台链接/失败原因/警告列表），推送前自动保存草稿。
- 验收：单测 6 项（双链展开/图片转存降级/凭据加解密/掘金草稿 payload/更新幂等/错误透传/gen_token 字段形态）全过；真实链路（老板 Cookie）端到端验证：草稿创建成功（draftId 7707644271260352522）、**5 张正文图全部转存掘金 CDN、旧签名链接 0 残留**、重复推送更新同一草稿；设置页与编辑器卡片 UI 正常；`go build ./...` + `pnpm build` 通过。
- 图片上传修复（2026-11-14 二轮）：首版按猜测实现 `image_api/v1/upload` multipart，真实接口 404。拉多平台发布工具源码确认掘金图床实为**火山引擎 veImageX**（service `k3u1fbpfcp`）：`GET /imagex/gen_token`（Cookie）→ ApplyImageUpload（AWS4-HMAC-SHA256 签名）→ PUT 字节（auth + CRC32）→ CommitImageUpload → `get_img_url` 换 CDN 地址。已在适配器内用 stdlib 移植（无新依赖），并修正两个形态坑：gen_token 返回嵌套 `token.AccessKeyId`（小写 d）、`content_api` 与 `image_api` 是不同信封。
- 风险知情：掘金无官方 API，Cookie 约 1~3 个月过期需重贴；接口变更会以错误信息透传。


### D 追加 — 「我的阅读」改为左侧悬浮入口 · `done`（2026-11-14；老板反馈首页区块改为悬浮入口；浏览器验收 1582/1250/390、亮暗、交互；证据 `.claude/team/reports/evidence/my-reading-dock-*.png`）
- 做法：新增 `components/blog/MyReadingDock.vue`（首页 + 文章页挂载）：左下角圆形悬浮钮（书签图标 + 主色数量角标，与右侧「问博客」FAB 对称），点击从左侧滑出抽屉面板（继续阅读卡带进度条/已读完/单条移除、稍后再读 chips、清除历史、空态）；无数据时整钮隐藏。存储层每次写入广播 `blog:reading-changed`，文章页点收藏时角标即时刷新；面板 teleport 到 body，样式统一用 EP 变量（暗色自适应）；打印 CSS 同步隐藏。首页原「我的阅读」区块及其脚本/样式全部移除。
- 验收：角标计数（继续阅读有进度 + 收藏数）正确且实时（文章页收藏 → 4）；与左中小书虫无重叠（dock 底部 28px / 书虫垂直居中）；面板移除、清除历史、空态渲染正常；390 暗色抽屉正常；1250 无溢出；打印媒体隐藏；`pnpm build` 通过。


### D — 阅读端细节（阅读历史 / 稍后再读；RSS 入口确认已有） · `done`（2026-11-14；浏览器验收 1582/1250/390、亮暗、交互与清空；证据 `.claude/team/reports/evidence/my-reading-*.png`）
- 做法：新增 `utils/readingList.js`（localStorage：历史 30 条、稍后再读 50 条，全部 try/catch 容错；进度只增不减；存储仅 slug/标题/进度，不上报）。文章页顶栏第 6 枚胶囊「稍后再读」（已加入变主色 + 对勾 + `aria-pressed`），滚动时按 4s/5% 节流记录进度，离开前强制落一次；首页新增「我的阅读」区块：继续阅读最多 4 张卡（标题两行 + 进度条 + 读到 N%/已读完，可单条移除）、稍后再读 chip 列表（可移除），全空时整块不渲染，另有「清除历史」。RSS 入口首页 hero 本已存在，未改动。
- 验收：打开文章即入历史、滚到 60% 落 60%（只增不减）；收藏/取消往返正确；首页卡片与 chip 数量、移除、清除历史、空态隐藏全部通过；`已读完` 文案在 100% 生效；暗色可读；390 单列、触摸端移除按钮常显；1250 顶栏 6 胶囊无溢出（打印 CSS 隐藏顶栏不受影响）；打印/首页互不干扰（「我的阅读」不进打印稿）；`pnpm build` 通过。

### C2 — 打印 / 导出 PDF 版式 · `done`（2026-11-14；CDP 打印媒体仿真截图验收；证据 `.claude/team/reports/evidence/print-media-*.png`）
- 做法：文章顶栏新增打印机图标胶囊（第 5 枚，`window.print()`）；`public.scss` 追加全局 `@media print`：隐藏站点头部/顶栏工具/系列卡与上下篇/目录侧栏/小书虫/AI 伴侣/推荐阅读/关系图谱/页脚，正文白底黑字（覆盖暗色与掘金/自定义主题变量兜底），代码块浅色底+细边框，标题 `break-after: avoid`、引用/表格/图片/mermaid `break-inside: avoid`，外链打印附 URL，正文列占满纸面。
- 验收：打印媒体仿真下 chrome 全部退场、标题/正文黑字白底；代码块浅色可读（go 语法色保留）；**暗色主题打印修复**（发现标题浅色不可读 → 强制结构性文字回深色，不碰代码 token）；mermaid 图干净输出；1250px 顶栏 5 胶囊无溢出；`pnpm build` 通过。

### B3 — AI 封面图（配图面板「设为封面」） · `done`（2026-11-14；真实生图端到端验收；DB 落库验证）
- 做法：配图计划项操作行新增「设为封面」（`item.done && item.url` 才显示——mermaid 示意图无图 URL 自然不出现）；emit `set-cover` → BlogEditor 写入 `form.coverUrl` 并标脏，保存走既有 `coverKey()` 归一化（实测 DB 落 `blog/ai/920058/xxx.jpg` key，读取现签展示）。
- 验收：真实生图链路（Seedream）出插画 → 设为封面 → 封面预览亮 → 保存草稿 → DB 存 key；测试文章已删除。备注：QA 中发现抽屉关闭过渡在后台标签页会挂起（动画冻结），激活标签页即恢复——自动化测试已知现象，非产品 bug。

### B2 — AI 校对（错别字/语病/标点/用词 → 行内 diff 逐处采纳） · `done`（2026-11-14；真实 LLM 端到端验收；证据 `.claude/team/reports/evidence/proofread-*.png`）
- 后端：`POST /api/admin/blog/ai/proofread`（复用 ExecuteLLM 链路）；长文按段落边界分块（≤8000 字/块、最多 8 块）逐块送检；建议以「原文逐字片段」为锚点（original/suggestion/reason/type），容错解析 JSON（剥围栏、过滤空/无改动/超长锚点），单篇上限 40 条；`proofread_test.go` 覆盖解析与切块。
- 前端：体检弹窗由 MessageBox 改为 el-dialog（规则问题列表 + 「AI 校对」按钮）；建议按锚点在正文中定位替换后，经 `MarkdownInput.startFullReview(text, label)` 复用选区改写的整条行内 diff 管线（Alt+Y/N、逐处/全部接受拒绝、一级撤销），审阅条文案随来源切换（AI 校对预览/撤销本次校对）；锚点定位失败的建议跳过并在结果 Toast 中说明。
- 验收：埋 3 个错别字（段路/问提/决解）走真实 LLM，全部命中且锚点精准；浏览器端到端：体检弹窗 → AI 校对 → 行内 diff「AI 校对预览 · 剩余 3 处」→ 接受全部 → 正文修正 + 撤销条「接受 3 处 · 拒绝 0 处」→ 8 秒可撤销；测试文章已删除；`pnpm build` + `go test` 通过。

### A3 — 构建分包与首屏瘦身 · `done`（2026-11-14；vite preview + Network 缓存禁用实测，全站 icon/警告扫描通过）
- 基线：单 entry 1.4MB（EP 全量 JS + 全量 280 图标 + app 代码），**每页**强制 453KB gzip 基座；文章/列表页懒块里另藏 highlight.js 全语言包（190+ 语言，296KB gzip）。
- 做法：① `manualChunks` 拆 vue-vendor/echarts（刻意不合并 EP——交给 Rollup 按引用图切共享子集，公开页只载用到的组件）；② 图标全量注册 → 按需清单 144 枚（`plugins/element-icons.js`，脚本核对模板/字符串 props/菜单配置三来源）；③ `unplugin-vue-components` + ElementPlusResolver 组件按需（locale 移 `App.vue` 的 el-config-provider；v-loading 在 main.js 手动注册；保留全量 CSS 兜底脚本侧 ElMessage 样式）；④ highlight.js 全量 → `lib/common`（4 个文件：blogMarkdown/MarkdownInput/chat/test）；⑤ 顺手修两个存量 bug：菜单 `Robot` 非 EP 图标渲染为空 → `MagicStick`；`Github` 自定义图标 template 字符串在 runtime-only 构建不编译 → render function（iconResolver + about 页）。
- 实测（gzip、缓存禁用）：欢迎页 453→355KB（-22%）；无图文章页 ≈810→466KB（-42%）；博客列表 ≈780→402KB（-48%）；mermaid 栈（elk 441KB gzip 等 ~660KB）只在含图文章加载——预存问题，此前文章页无条件加载。
- 验证：admin 侧栏 16 图标/编辑器/助手/工作流/about 双端/wiki 全站 `.el-icon` 空渲染 = 0；console 无 "Failed to resolve component"；v-loading mask+spinner 捕获 + 指令注册表确认；ElMessageBox 中文「取消/删除」（locale 生效）；go 代码块高亮 span + 行号正常；mermaid 4 图渲染、无图文章零 mermaid 加载；`pnpm build` 通过。

### A2 — 分享卡片服务端化补完（og:image 现签 / twitter:card / wiki·系列·标签页） · `done`（2026-11-14；单测 + 8086 实例 curl 七路验证）
- 背景：M3 已有 SPA fallback 注入（`static/static.go`），但有四个缺口：① og:image 直接用库值——新封面存的是 COS key，卡片图全是坏链；② 无 `twitter:card`，X 不渲染大图；③ `/wiki`、系列/标签聚合页、`/dash/wiki` 列表页无 meta；④ X/微信抓取不到客户端 og 的已知限制由本机制兜底（外部前置把 `/blog/*`、`/wiki/*` 映射到 Go `/dash/*`）。
- 实现：`blog.Service.CoverDisplayURL` 导出「存 key + 读取现签」复用入口；文章 og:image 经现签（历史存量签名 URL 提取 key 后重签）、静态路径与裸 key 补全为绝对地址；`buildMetaTags` 补 `og:site_name` + `twitter:card`（有图 `summary_large_image` / 无图 `summary`）+ `twitter:image`；新增 `wikiPageMeta`（blog 库 + published，范围与公开浏览一致）、`seriesPageMeta`（系列名+描述）、`tagPageMeta`（标签名）；新增 `static/static_test.go`（meta 完整性/转义、注入区间、截断）。
- 验证：`go build ./...` + `go test ./static/... ./internal/service/blog/...` 通过；8086 独立实例 curl：带封面文章 og:image 为现签绝对地址、docker 存量 URL 篇重签成功、wiki 页 title/description/canonical 注入、系列/标签页命名 meta、`/dash/wiki` 默认 meta、不存在 slug 回退原始 index、非博客路由零改动。

### P0 — 接下来开发队列（老板 2026-11-14 拍板） · `todo`
- 顺序：**本轮队列已全部完成（A2/A3/B2/B3/C2/D）**；A1 环境三件事留在部署提醒；B1 搜索词记录、C1 定时发布待下一轮评估。

### P3 — 系列目录标题放宽到两行（修「看不全」） · `done`（2026-11-14，浏览器验收 1474/1025/390、亮暗、长系列滚动；证据 `.claude/team/reports/evidence/series-toc-2line-*.png`）
- 来源：老板反馈「系列目录需要优化下，看不全」（文章详情页右侧栏系列目录）。
- 做法：`.series-toc-name` / `.drawer-series-name` 由单行省略号改为 `-webkit-line-clamp: 2` 两行截断，序号改 `align-items: baseline` 贴首行；router-link 加 `:title` 悬停可看全称；`.toc-aside` 220→260px（720 文章 + 56 间距 + 260 = 1036 ≤ 1120 容器，正文仍满 720 不被挤窄）。
- 验收：该系列 5 篇标题全部完整显示（`scrollHeight ≤ clientHeight` 逐条断言）；≥1084px 视口正文恒 720px；1025px 无横向溢出（正文 655px，属窄桌面既有压缩行为）；长系列（模拟 13 篇）内部滚动正常且当前篇自动滚入可见；暗色一致；390px 抽屉五条全显不截断；`pnpm build` 通过。

### P3 — 知识库列改为单行（状态 + 操作同一行） · `done`（2026-11-14，浏览器验收 1250/1582、六种标签组合；证据 `.claude/team/reports/evidence/blog-list-ingest-inline*.png`）
- 来源：老板反馈「知识库列换行了 不好看」。
- 做法：`.ingest-cell` 由 `flex-direction: column` 改为横向单行（`align-items: center`、gap 10），状态标签与「汇入 / 重试 / 重新汇入 / 去审核」同排，行高由两行回到一行。
- 兼容：逐项量过「未汇入 / 内容有更新 / 待审核 128 / 已入库 / 失败」与对应操作的组合，列内容宽 146px 内均单行不溢出；窄屏卡片列表已有横排规则（`.post-card-ingest`）不受影响。

### P3 — 顶栏密度/层级/质感精修 · `done`（2026-11-14，浏览器验收 1440/1366/1280/390、亮暗/悬浮；证据 `.claude/team/reports/evidence/editor-toolbar-refined*.png`）
- 来源：老板反馈「样式还得优化下」，并选定问题为「间距与密度 / 视觉层级 / 颜色与质感」、方向为「精修当前排版」。
- 间距与密度：顶栏 60→56px；工具按钮 32→30px 高、字号 14→13、内边距 8、圆角 8；标题 16→15；左侧分组间距 12→10；纯图标模式按钮由 34 宽收到 30 宽。
- 视觉层级：工具区统一 13px/500 中性色，与右侧「查看文章 + 保存草稿 + 保存并发布」胶囊组拉开；保存草稿补描边与主色悬停，保存并发布投影收敛（0 2px 8px · 26%）。
- 颜色与质感：图标由 secondary 提到 regular、与文字同色；悬浮底色由灰改为主色 8% 浅底并加 0.18s 过渡，图标同步变主色；新增按下态 14% 主色；分隔线 22→18px、边距 8。
- 响应式重排：工具文字标签保留到 1241px（原来 1361px 就收成纯图标）；≤1439px 顶栏字数让位（底部状态栏仍有字数/行数）、自动保存状态收成「已保存/保存中/保存失败」两字提示；≤1240px 才切纯图标模式。工具内边距 7、组内间距 1，为 1250px 笔记本留出安全余量。
- 验收：1440（完整信息）/1366/1280（标签 + 紧凑状态）/1250（纯图标）均无横向溢出；暗色自适应；390 下拉项与底部保存条正常；`pnpm build` 通过。

### P3 — 编辑器顶栏功能入口重设计 · `done`（2026-11-14，浏览器验收 1440/1366/1280/1024/390、亮暗；证据 `.claude/team/reports/evidence/editor-toolbar-redesign*.png`）
- 来源：老板反馈「重新设计、美化这些功能入口，可以结合图标」。
- 方向：7 个工具入口改为「图标 + 文字」幽灵按钮，悬停才浮出圆角底色，取消 EP 相邻按钮 12px 默认外边距；「查看/保存」组保留胶囊并加图标，保存并发布加主色投影。图标统一用已注册的 Element Plus 内联 SVG（currentColor，无额外字体/网络）。
- 响应式：≤1360px 工具文字收起为纯图标（`title` + `aria-label` 提示），保存组保持文字；≤960px 的「更多」下拉与底部保存条同步补图标。
- 验收：1440 标题不折行、顶栏无横向溢出；1280/1024 纯图标模式正常；亮/暗、390 下拉与底部条渲染正常；图片库/配图入口点击可用；`pnpm build` 通过。

### P3 — 顶栏图标换成 iconfont 矢量图标 · `done`（2026-11-14，浏览器验收 1440/1366/1280/1024/390、亮暗/悬浮；证据 `.claude/team/reports/evidence/editor-toolbar-iconfont*.png`）
- 来源：老板反馈「为啥不上 iconfont.cn 找图标，这上面的图标好看」。
- 做法：从 iconfont.cn 搜索结果内联 SVG 中筛出 10 枚线性图标（版本=历史时钟、知识库=摊开书、AI 配图=魔杖星光、图片库=带框风景、体检=听诊器、导入=文档+入箭头、导出=方框+出箭头、查看=眼睛、保存=文档、发布=方框+上箭头），落盘为 `src/assets/icons/editor-*.svg`，根节点 `fill="currentColor"`、清除 `p-id`/`id`，经全局 `SvgIcon`（vite-plugin-svg-icons 雪碧图）渲染。
- 一致性：统一 16px（工具区/查看文章）、15px（保存组与移动端菜单），颜色走 `currentColor`，悬停由 CSS `color` 驱动变主色；亮暗主题自动跟随，无需 second set。
- 验收：图标在 1366 文字模式与 1280/1024 纯图标模式下均清晰可辨；暗色下自动反色；390 下拉与底部保存条图标对齐正常；`pnpm build` 通过。

### P3 — AI 配图抽屉头部重设计 · `done`（2026-11-14，浏览器验收亮/暗/390/选中态；证据 `.claude/team/reports/evidence/ai-image-panel-redesign*.png`）
- 来源：老板反馈「这块样式有点丑了 需要重新设计」。
- 方向：标题加主色图标徽章 + 自绘关闭按钮；风格输入与额度合并为浅底配置卡（额度胶囊）；主 CTA 改大号圆角带图标；小节选择与「只配这一节」等高并用「或按小节」分隔；默认 `el-empty` 换为紧凑自定义空态；去掉抽屉 body 与内容区双层内边距，计划卡圆角与留白同步收敛。
- 验收：亮/暗/390 无横向溢出，选中内容卡、CTA、空态渲染正常；`pnpm build` 通过。

### P2 — 发布后前往查看看 + 公开页作者编辑入口 · `done`（浏览器验收 7/7 PASS，2026-11-13；报告 `.claude/team/reports/blog-publish-view-edit-qa.md`）
- spec：`.claude/team/specs/blog-publish-view-edit-entry.md`
- 来源：老板需求「发布完支持点击前往用户端查看」「公开页看到自己的文章显示编辑并跳后台」。
- 方向：公开详情接口加可选鉴权，管理员为作者（含作者已非管理员的存量文章）时返回 `canEdit`；公开页顶栏首位出现「编辑」胶囊回编辑器；编辑器发布成功弹「前往查看」通知，已发布文章顶栏/窄屏更多常驻「查看文章」，均新标签打开公开页。
- 验收：匿名无按钮/无字段，管理员看到并可跳转；发布通知与顶栏入口均能打开公开页；暗色、390 宽度无溢出；build 通过。

### P2 — 首页精选收敛 + Hero 统计语义 + 小书虫 1440 放大 · `done`（浏览器验收 7/7 PASS，2026-11-08；报告 `.claude/team/reports/blog-home-converge-qa.md`）
- spec：`.claude/team/specs/blog-home-converge.md`；来源审计 P2-1 / P2-4 / P3-4
- 口径（老板 2026-11-08 拍板）：精选桌面 4（1 hero + 3 横向卡）/ 窄屏 3；Hero 恒显示站点总量，筛选数下移到「全部文章」与空态；小书虫 ≥1200 放大到 28×42、轨道 4px、对比度约 2:1，≤720 摇摆收窄到 ±2°。
- 版式：两轮评审后定为「hero 7 列 + 右侧 3 张横向卡竖排」，侧排卡放大到缩略图 160px、标题 18px 两行、保留一行摘要、隐藏标签、三行等高（hero 643×568，侧卡 453×179）。
- 验收：1440 全部文章 1.17 屏、768 1.39、390 1.92（原 4.5）；featured 0–4 无空洞；year=1999 Hero 仍 13；1025–1440 小书虫全滚动位零重叠；搜索 chip/暗色/0 error/build 通过。

### P2 — 阅读交互补漏（搜索关键词 chip / 弹层键盘焦点 / 移动 FAB 避让） · `done`（浏览器验收 PASS，2026-11-08；报告 `.claude/team/reports/blog-reading-interactions-qa.md`）
- spec：`.claude/team/specs/blog-reading-interactions.md`；来源审计 P2-3/P2-6/P2-7
- 方向：移动端搜索收起后常驻可清除关键词 chip；Aa/主题面板打开时焦点移入、Esc 归还、方向键选档；「问博客」FAB 滚动方向避让（下滚隐藏、停止/上滚无遮挡恢复）。
- 验收：390 搜索→收起→chip→清除（结果/统计/URL/焦点）通过；Aa/主题键盘链路通过；390 27 位 FAB 实际 rect 0×0、理论重叠处均隐藏，上滚恢复、1440 常显、点击开抽屉；TOC/搜索/鼠标路径回归、0 error、build 通过。接受 P3：页底 FAB 因距分页 4px 保持隐藏。

### P1 — 阅读端体验修复批次（标题去重 / TOC 粘性 / 封面兜底） · `done`（QA PASS 6/6，2026-11-08；报告 `.claude/team/reports/blog-reading-polish-qa.md`）
- spec：`.claude/team/specs/blog-reading-polish.md`；来源审计 `.claude/team/reports/blog-ux-audit-2026-11-08.md`
- 方向：正文首个同名/高相似 H1 去重（展示层，Dice ≥ 0.7）；移除 `#app` overflow 恢复 TOC sticky + IntersectionObserver 当前章节高亮 + 88px 锚点偏移；封面失败统一占位（alt 置空）；文章错误/密码态隐藏小书虫。
- 验收：13 篇单 H1 + 反例夹具保留；TOC 150 位点零误差、aria-current 正确；18 路由滚动回归无幻影滚动条；破图 0/占位 CLS=0（首测 +0.05 为 build 争用假象）；`/admin` 未实机（无登录态，代码证据佐证独立滚动容器）。接受 P3：占位高差 0.75px；Dice 阈值可能吞掉部分改写标题（内容侧知悉）。

### P1 — 侧边阅读进度「小书虫」（替换顶部横线） · `done`（QA PASS，2026-11-08；报告 `.claude/team/reports/blog-reading-buddy-qa.md` + `-reverify.md`）
- spec：`.claude/team/specs/blog-reading-buddy.md`
- 背景：老板反馈顶部横线进度影响美观，要求侧边可爱风进度动画。
- 方向：删除顶部横线；左侧固定细轨道 + 可爱小书虫随滚动下移（摇摆/眨眼/腮红/叶子，100% 完成反馈）；复用现有 `progress`，纯展示不拦截点击，支持 reduced-motion。
- 验收：初验 6 PASS / 1 FAIL（1025–1080 正文左槽遮挡 P1），修复 `3aa795c` 后复验 PASS：亮 16 宽 + 暗 7 宽 × 0/50/100% 重叠全 0；390/768/1440 档位、边界 1024↔1025/1100↔1101、reduced-motion、短文、完成态重放、请求数、build 全部通过。接受观察：390 中间档行盒相交但字形墨迹 0 覆盖；1440 尺寸保持 22×34，可按老板观感放大一档。

### P1 — UI 文本箭头图标化补完（wiki 公开页 + 后台） · `done`（QA PASS，2026-11-08；报告 `.claude/team/reports/blog-arrow-sweep-qa.md`）
- spec：`.claude/team/specs/blog-arrow-sweep.md`
- 背景：老板追问「← → 图标没有替换吗」；上一轮只覆盖博客公开页，wiki 公开页与后台仍有文本箭头；且旧 SVG 与字符同形被判“没换”。
- 方向：`BlogArrow` 改名 `components/common/ArrowIcon.vue`，造型改无横线 chevron（›/‹）；替换 wiki 列表/详情、博客后台列表/编辑器/版本弹窗、wiki 四个后台面板的导航箭头；图关系标签与注释保留字符。
- 验收：6/6 PASS、子项 34 PASS，无 P0/P1；模板层无残留（图关系标签除外）；hover ±3px；真实 pending_review 与四面板空态复验；390–1440 无溢出；build 通过。

### P2 — 文章「复制链接」入口 · `done`（QA PASS，2026-11-08；报告 `.claude/team/reports/blog-share-link-qa.md`）
- spec：`.claude/team/specs/blog-share-link.md`
- 方向：文章顶栏工具簇新增链接图标胶囊，点击复制当前 URL；对勾/失败态自反馈，clipboard 失败回退 textarea；不弹全局 toast、不加依赖。
- 验收：PASS 6 / FAIL 0，无 P0-P2；复制内容严格等于 `location.href`；回退与失败态、键盘 Enter/Space、375–1440 无溢出、亮暗对比度均通过；点击前后首屏请求 +0。

### P1 — 阅读控件视觉升级（主题/字号选择器）+ 箭头图标化 · `done`（QA PASS，2026-11-08；报告 `.claude/team/reports/blog-reader-controls-qa.md`）
- spec：`.claude/team/specs/blog-reader-controls.md`
- 方向：主题 el-select → 双色圆点胶囊 + 分组/搜索/色点/选中态面板；字号 el-segmented → 「Aa」胶囊 + 可视化 A 阶梯与行距线条图标（radio 语义）；模板文本箭头 `→/←` 全部换共享 SVG（`BlogArrow`，hover 微动效）。
- 验收：6 条验收 PASS 4 / 部分通过 2 / FAIL 0，无 P0/P1；自定义主题异步圆点（Fetch 延迟 2s）复现修复通过；首屏请求无新增。P2×5 已修复：390 面板贴边、ARIA、Aa 打开态、亮色小字对比度；字面偏差（A 阶梯/标注/移动触发器 36px）评审接受并记入 spec。

### P1 — 博客公开页视觉重构（科技极简）+ 推荐阅读 · `done`（QA 7/8 + 修复后通过，2026-11-08；报告 `.claude/team/reports/blog-visual-redesign-qa.md`）
- spec：`.claude/team/specs/blog-visual-redesign.md`
- 方向：科技极简设计系统（tokens/共享组件）；首页 Hero + 精选区 + 统一列表行 + 筛选条；详情新头部 + 文末推荐阅读 3 卡；系列/标签/归档统一；后台「推荐」开关（featured），推荐=精选优先 + 相关/最新补位。
- 验收：视觉/响应式/推荐接口/全功能回归 7 项 PASS；首屏请求 +2 经评审修订为可接受（推荐 P95 14ms）；P2×8 已修复或评审接受。

### P1 — 暗色可读性修复 · `done`（QA PASS，2026-11-08；报告 `.claude/team/reports/dark-readability-qa.md`）
- spec：`.claude/team/specs/dark-readability.md`
- 方向：文章页 `html.dark` 正文可读覆盖（p/li/引用/表格/行内码，标题链接保留主题色）；控制台硬编码换 EP 变量 + 暗色分支 + ECharts computed；`theme.js` 暗色 `light-*` 改与 `#141414` 混合；表格 hover 权重、按钮语义色、EP zh-cn。
- 验收：7/7 PASS（正文 15.26:1、plain primary 5.80:1、亮色逐值不变）；P2-1 profile hover、P2-4 404 暗色、P2-3 编辑器 CM 语法色/分栏线/预览正文均已修复；P2-2/2-5 列为已知限制。

### P2 — 全站暗色变量补齐 · `done`（QA PASS，2026-11-08；报告 `.claude/team/reports/dark-vars-qa.md`）

### P2 — 阅读端移动体验 · `done`（QA PASS，2026-11-08；报告 `.claude/team/reports/blog-reader-mobile-qa.md`）
- spec：`.claude/team/specs/blog-reader-mobile.md`
- 方向：≤1024 目录改右下悬浮钮 + 右抽屉（系列+文章双目录）；字号四档/行距三档（「标准」=站点基线零注入，默认态逐像素一致；授权掘金主题绝对 px 字号经 calc 换算跟随）；图片灯箱（多图翻页/计数/三路关闭/滚动锁）
- 验收：7/7 PASS + P2×2 修复复验（主题字号缩放、jj h1 长标题窄屏换行）

### P1 — 系列连载阅读体验 · `done`（QA PASS，2026-11-07；报告 `.claude/team/reports/blog-series-reading-qa.md`）
- spec：`.claude/team/specs/blog-series-reading.md`
- 方向：文章顶部系列卡（N/M 进度）+ 文末上一篇/下一篇 + 桌面右侧系列目录（当前篇高亮/滚动定位）；纯前端复用公开列表接口
- 验收：7/7 PASS（含密码篇实测、18 篇长系列滚动定位、暗色、390/768/1440 零溢出）；观察项 O1（接口失败静默降级）与 O2（读者主题全局记忆，仅显式换主题持久化）已修复复验

### P2 — 后台（AdminLayout）移动端可用性 · `done`（QA PASS，2026-11-07；报告 `.claude/team/reports/blog-admin-mobile-qa.md`）
- spec：`.claude/team/specs/blog-admin-mobile.md`
- 方向：≤960 侧栏改抽屉（菜单单源）、博客列表 ≤768 卡片化、编辑器顶栏收纳 + 设置抽屉 + 底部保存条 + 正文默认单栏（工具栏切编辑/预览）；弹窗宽统一 `min(Npx, 92vw)`
- 验收：390/768/960/961/1440 五档无横向滚动；抽屉导航高亮；卡片可操作；编辑器保存流程可用；暗色可辨；`pnpm build` 通过
- 附带修复：编辑器 `blogApi.themes` 错名导致系列/标签/主题选项全空（遗留 P1）

### P2 — 文章版本对比视图 · `done`（QA PASS，2026-11-07；报告 `.claude/team/reports/blog-version-diff-qa.md`）
- spec：`.claude/team/specs/blog-version-diff.md`
- 用户问题：版本弹窗只有 `vN/标题/时间/恢复`，作者看不到当前稿与历史快照差在哪；只能盲恢复，而恢复会让已发布文章立即生效、未保存修改丢失，确认框却承诺“当前内容会先保存为快照”。
- 方向：编辑器内宽幅「版本历史」弹窗，左侧列表 + 右侧统一 diff；旧/新双下拉默认「最新快照 → 当前稿」，点行即对比、支持任意两版；行级 + 词级高亮（复用 `diff@8.0.4` + `Intl.Segmenter`）；恢复前必须看到差异，`dirty` 时三选一（取消/先保存再恢复/放弃并恢复）；新增版本详情接口返回 `content_md`，列表保持轻量。
- 非目标：并排双栏、语义 diff、草稿自动版本、版本裁剪、部分恢复、独立页面/路由、新依赖。
- 待确认：1）编辑器内宽弹窗 + 统一视图；2）A/B 双下拉对比模型（当前稿取内存值）；3）新增版本详情接口、不改快照生成/保留策略。

### P1 — 编辑器 AI 改写 · 词级 diff · `done`（QA PASS，2026-11-07）
- spec：`.claude/team/specs/blog-ai-word-diff.md`
- 用户问题：中文正文常“一段一行”，行级 diff 改一个词就把整段红绿复制；右侧预览按合并文本渲染，同一段出现两次，作者必须逐字比对才能判断改得对不对，审阅形同虚设。
- 方向：保留行级 hunk 与接受/拒绝/撤销语义，只把行内高亮细化到词元（`Intl.Segmenter` 分词 + jsdiff `diffArrays`，每 hunk 限额、超限自动退化为行级）；新增行内深色 span（删除线/下划线，不单靠颜色）；审阅期间隐藏预览（`mode="editor"` 全宽，收尾恢复），避免预览出现两版；fenced code block 内只做行级。
- 非目标：统一合并视图、子行级接受/拒绝、Markdown AST diff、字符级逐字动画、跨段语义 diff、流式、改后端。
- 待确认：1）`Intl.Segmenter` 词元（备选字符级）；2）审阅期间隐藏预览（备选显示新文）；3）新增 `diff@^8.0.4` 依赖（备选手写 Myers）。

### P1 — 编辑器 AI 改写体验 · `done`（QA PASS，2026-11-07；词级 diff/流式另立项）
- spec：`.claude/team/specs/blog-ai-rewrite-ux.md`
- 用户问题：已有 选区→弹窗→行内 diff→逐块接受/拒绝，但审阅效率与安全性停在 demo 级：无快捷键、多改动块只能鼠标逐处悬停、接受后无可靠撤销、并发生成会把红绿两版留在正文、预览期间保存/自动保存会把两版一起写进草稿。
- 方向：`Alt+Y/Alt+N` 接受/拒绝当前改动块、`Alt+↑↓` 循环定位与当前块高亮；状态条显示剩余数与位置；最近一次改写的一级撤销（8 秒或下次手动编辑失效）；记住上次指令 + 收尾恢复选区实现连续改写；并修掉幽灵文本、取消后仍生效、双提交、保存/自动保存污染。
- 非目标：流式、词级 diff、完整历史、指令预设、后台编辑器移动端（P2）。
- 待确认：1）本轮只做前端交互层；2）Alt 快捷键方案；3）pending 期间阻止保存并在离开时自动拒绝收尾。

### P1 — 移动端顶部导航与暗色验收 · `done`（QA PASS，2026-11-06）
- spec：`.claude/team/specs/blog-mobile-nav.md`
- 用户问题：HeaderLayout 8 项导航无折叠、无移动端断点，390/375 下导航总宽约 900–920px，右侧登录/头像被推出视口并产生横向滚动；用户从分享链接直达 `/blog`、`/wiki`、`/about` 时，已保存的深色主题不生效（这些页面从未调用 `initTheme()`）。
- 方向：`≤960px` 汉堡 + 右侧抽屉（复用 `el-drawer`，`append-to-body`），导航项抽成单一数据源，抽屉内当前项高亮；登录/头像保留在头部条；HeaderLayout setup 阶段补 `initTheme()` 修复暗色直达；可选新增紧凑明暗切换按钮。
- 待确认：1）是否只改 HeaderLayout（AdminLayout 移动端留 P2）；2）断点 960 + 右侧抽屉；3）是否新增公开站明暗切换入口。

### P0 — 博客后台「知识库流转」自动化 · `done`（QA PASS，2026-11-06）
- spec：`.claude/team/specs/blog-ingest-flow.md`
- 用户问题：文章汇入知识库后，作者要手动切换到“博客知识库”、找草稿、审核，步骤多且容易漏；编译中/失败在文章上下文不可见。
- 方向：文章列表直接显示知识库状态（未汇入/编译中/待审核/已入库/内容有更新/失败），行内提供「汇入/重试」，提供「去审核」深链（预选 blog 知识库 + 草稿 Tab + 按 sourceId 筛选）。
- 验收：作者从文章列表 1 次点击到达待审核草稿；不再需要手动找库/找 Tab。
- 待确认：深链是否按 sourceId 精确筛选；是否引入「内容有更新」第五态；列表是否直接触发汇入/重试。

### P0 — 公开知识库空态与入料引导 · `done`（QA PASS，2026-11-06）
- spec：`.claude/team/specs/blog-public-empty-state.md`
- 用户问题：公开 `/wiki` 真空态、搜索无结果、加载失败三种状态混用同一句文案；作者在空的知识库后台没有下一步；文章「相关知识页」为空时作者不知道关联来自 `[[wiki:slug]]` 显式链接；联合问答在知识库为空时仍承诺「个人知识库」并建议总结知识库。
- 方向：`/wiki` 三态分离（真空 / 搜索空 / 失败），真空态按读者/管理员区分入口；文章详情空相关仅作者可见提示；问博客按公开库是否为空自适应欢迎语与建议；后台博客知识库四个面板补 blog 专属空态。有内容时不出现任何新增提示。
- 待确认：公开页是否显示管理员作者入口；文章详情空相关是否对读者可见；后台博客库空态是否本轮一起做。

## 待办

### P1 — 封面与正文插图改为「存稳定地址 + 读取时现签」 · `done`（单测 + 集成测试 + API PASS，2026-11-08；报告 `.claude/team/reports/blog-cover-storage-qa.md`）
- 问题：编辑器把 1 小时过期的 COS 签名 URL 落库（`cover_url` 与正文 Markdown 插图），过期后 403；实测 Docker 篇封面存量为已过期 6 天的签名。
- 实现：封面保存 `coverKey()` 归一化为 key、读取 `resolveCoverURL()` 现签；正文 `canonicalContent()` 去签名、`presignContent()` 现签（详情/版本/RSS）；Service 注入 COS 客户端，历史数据无需迁移。
- 验收：封面单测 6 类输入 + API 现签；正文单测 + 事务内集成测试（落库无 `q-sign`、详情带签名、回滚无残留）；RSS 200/13 条；浏览器文章页与首页 0 error。

### P2 — 知识库公开搜索补正文 · `done`（API + 浏览器 PASS，2026-11-08；报告 `.claude/team/reports/wiki-search-qa.md`）
- 问题：`/wiki` 搜索只匹配标题/slug/摘要；`%` 未转义会返回全部页面；无标题优先排序。
- 实现：`applyPageFilters` 扩展 `content` 并转义通配符；公开列表改为标题命中优先、其余按更新时间。
- 验收：`3.13-management` 3 条（正文命中）、`%` 0 条空态、`Docker` 首条为标题命中页、控制台 0 error。

### P3 — AI 站内检索工具同源问题 · `done`（集成测试 + API + 浏览器 PASS，2026-11-08；报告 `.claude/team/reports/blog-ai-search-qa.md`）
- 问题：博客工具仍是 NATURAL LANGUAGE 旧写法；知识库工具只排序不过滤（等价返回库内任意 8 页）；模型的多词查询被 AND 短语判零命中。
- 实现：新增 `internal/utils/searchtext` 共享包；两个工具改「AND 短语 → OR 短语 → LIKE」三档召回 + Go 侧按命中字段排序；知识库工具补上关键词过滤；公开列表搜索同步复用共享包。
- 验收：两个集成测试通过（`BLOG_DB_DSN` 开启）；`/api/blog/ask` 问 RAG 正确给出文章、问 SSE 无夹带；浏览器「问博客」回答正常；公开搜索五项回归一致。

### P2 — 搜索可信度：布尔短语召回 + 相关度排序 + 命中片段 · `done`（浏览器验收 6/6 PASS，2026-11-08；报告 `.claude/team/reports/blog-search-relevance-qa.md`）
- 来源审计 P2-2：`keyword=SSE` 返回 3 篇，其中 2 篇正文不含 SSE，且按发布时间而非相关度排序。
- 实现：MySQL `BOOLEAN MODE` 短语召回（ngram 二元组相邻=整词）；字段优先级（标题>摘要>正文）+ `MATCH` 相关度 + 时间排序；正文命中返回 `matchSnippet` 并在结果行展示高亮片段；ngram 停用词导致的短术语（RAG/AI/API）零结果时回退 LIKE。
- 验收：`SSE` 3→1、`RAG` 1、`检索` 标题 2 + 正文 1（带片段）、多词 AND、单字 LIKE、空结果提示；查询 8–10ms 与基线一致；亮暗/390/1440 通过，build 通过。
### P3 — 可访问性补完（`<main>` landmark、移动端点击区 44px、wiki 单卡跨列） · `done`（浏览器验收 6/6 PASS，2026-11-08；报告 `.claude/team/reports/blog-a11y-polish-qa.md`）
- 实现：HeaderLayout 内容区改 `<main>`（6 条公开路由各 1 个）；7 类小目标用伪元素把命中区补到 43–45px（视觉不变）；wiki 单卡分组在 ≥721px 跨 2 列。
- 验收：命中测试逐项通过、390 点击回归正常、无横向溢出、0 error、build 33.94s。
### P3 — 封面公有读 + CDN · `wontfix`（2026-11-08 老板决定不公开，避免被盗刷；继续用「存 key + 读取现签」）
### P3 — 知识库 FULLTEXT 迁移 · `done`（2026-11-09 已在本地库执行并验证）
- 执行：`ALTER TABLE wiki_pages ADD FULLTEXT INDEX ft_wiki_pages_title_content (title, content) WITH PARSER ngram`（InnoDB，161 行，耗时 1.4s）。
- 验证：索引存在（title,content）；`+"Docker"` 命中 27 行、`+"检索"` 命中 2 行并返回 MySQL 相关度分数；知识库检索集成测试通过且日志不再出现 `Can't find FULLTEXT index`（迁移前累计 10 条，最后一条 2026-11-08 23:17）。
- 部署提醒：生产/其他环境仍需按 `sql/wiki_fulltext.sql` 各执行一次（重复执行报 Duplicate key name 可忽略）。
### P2 — SEO 收尾 · `done`（curl + 浏览器 PASS，2026-11-08；报告 `.claude/team/reports/blog-seo-qa.md`）
- 实现：根路径 `robots.txt`；sitemap 追加 `/wiki` 与 8 个知识页（41→50 条）；新增 `utils/seo.js`，博客列表/文章/知识库列表/知识页接入 description、canonical、og:*、JSON-LD，离开页面自动清理，封面转绝对地址。
- 验收：robots 200；文章页 BlogPosting 可解析；`/about` 残留 0；0 error、build 32.99s。
- 已知限制：客户端 og:* 对社交平台抓取不可见，需服务端渲染。
### P2 — 后台写作体验 · `done`（浏览器验收 7/7 PASS，2026-11-08；报告 `.claude/team/reports/blog-editor-ux-qa.md`）
- 痛点：无 Ctrl/Cmd+S；离开无提示；无实时字数/阅读时长；发布不检查摘要与封面。
- 实现：接管 Ctrl+S 保存草稿；beforeunload + 路由离开守卫（脏稿提示并落本地草稿）；顶栏实时字数与阅读时长（与后端同算法）；发布前检查缺项（摘要/封面/正文），可仍然发布或去补充。
- 验收：字数随输入更新；Ctrl+S 保存并跳转 `/editor/920040`；离开确认可停留；发布检查列出缺项且可取消；恢复草稿提示与既有流程不回归；build 与 0 error 通过；测试文章已删除。
### P3 — 可访问性收尾（跳过导航 / 命名 / 键盘标签页 / 播报 / 抽屉焦点）· `done`（浏览器验收 7/7 PASS，2026-11-08；报告 `.claude/team/reports/blog-a11y-focus-qa.md`）
- 实现：HeaderLayout 首个元素「跳到正文」skip link + `main#main-content`；账号头像补 `aria-label`；筛选标签页支持方向键/Home/End；`/blog` 结果数 `aria-live` 播报；目录与 AI 抽屉 `@opened` 聚焦、关闭归还悬浮钮。
- 验收：首个 Tab 为 skip link、回车聚焦 main；未命名交互元素 0；方向键切换并跟随焦点；播报「搜索「SSE」，找到 1 篇文章」；两抽屉焦点进出正确；0 error、build 33.05s。
- 观察：正文图片不可聚焦，键盘仍打不开灯箱（下一轮）。
### P2 — 内容体检（发布前检查二期）+ 质量收口 · `done`（浏览器验收 7/7 PASS，2026-11-08；报告 `.claude/team/reports/blog-content-health-qa.md`）
- 实现：编辑器新增「体检」（摘要/封面缺失、标题>60 字、摘要>160 字、图片缺 alt、代码围栏奇数、正文重复标题、站内死链）；发布前检查复用同一规则；正文图片补 `tabindex/role/aria-label`，Enter/Space 打开灯箱，关闭后焦点归还；知识库搜索加 `aria-live` 播报。
- 验收：体检一次列出 6 项（含两条死链）、66 字标题提示、无 alt 图片来源提示；图片 Enter 开灯箱、Esc 回焦；wiki 播报「搜索「Docker」，找到 8 个知识页」；build 33.15s；测试文章已删。
### P1 — 服务端草稿自动保存（含多端冲突） · `done`（浏览器验收 8/8 PASS，2026-11-08；报告 `.claude/team/reports/blog-server-autosave-qa.md`）
- 问题：草稿只在 localStorage（30s），换设备/清缓存丢稿；连续新建互相覆盖；多标签页无冲突检测。
- 实现：后端 `baseUpdateTime` 乐观锁 + `CodeBlogEditConflict`；前端 3 秒防抖 + 30 秒兜底自动保存（新建先建草稿再切编辑态、不带密码），顶栏状态「已自动保存 HH:mm」；冲突时暂停并给「重新加载远端 / 覆盖保存我的版本」；本地旧草稿在服务端更新后静默清理。
- 验收：新建自动落草稿、dirty 消失；外部修改触发暂停+横幅；重新加载与覆盖保存均生效；旧本地草稿不再打扰；手动保存不回归；测试文章已删。
### P2 — 后台博客数据面板（阅读趋势 + 排行） · `done`（浏览器验收 7/7 PASS，2026-11-08；报告 `.claude/team/reports/blog-admin-stats-qa.md`）
- 现状：overview/排行接口已有但排行未被使用；没有按天趋势。
- 实现：复用 `blog_views`（IP+日期去重）新增 `stats/views-trend`（1–180 天、缺失补零）；新页面 `/admin/blog/stats`：六张卡片 + ECharts 趋势（7/30/90 天）+ Top10 排行（点击进编辑器）；侧栏加「博客数据」。
- 验收：卡片数据正确、趋势与卡片一致、区间切换生效、排行有真实数据、暗色可读、390 无溢出、0 error、build 32.85s。
### P2 — 编辑器图片库（复用已上传图片） · `done`（浏览器验收 6/6 PASS，2026-11-08；报告 `.claude/team/reports/blog-media-library-qa.md`）
- 问题：插图只能现传现用，同一张图在多篇文章要反复上传。
- 实现：COS `ListObjects` + `GET /api/admin/blog/media`（目录白名单 blog//media//image/、图片扩展名过滤、现签预览、marker 续页）；编辑器「图片库」对话框（目录切换/文件名筛选/缩略图/加载更多），选中后插入到光标处。
- 验收：两个目录均可列出图片；选中后正文插入 `![name](现签URL)`、对话框关闭；非白名单前缀被拒；401 鉴权生效；build 33.51s；未新增文章。
### P2 — 划词提问 + 搜索即问答 · `done`（浏览器验收 8/8 PASS，2026-11-10；报告 `.claude/team/reports/blog-ask-integration-qa.md`）
- 问题：读不懂只能复制再贴；问句式搜索返回空列表，而站内有答案。
- 实现：详情页选中正文 8–500 字浮出「问 AI 这段」→ 面板带引用（`关于这段内容：> 引用`）追问；列表页识别问句后调用 `/api/blog/ask`，在筛选条下渲染 AI 回答卡（流式、停止/重答、引用胶囊），无匹配文章时隐藏空列表；深链问句自动回答。
- 验收：选中/过短/滚动/Esc 行为正确；请求携带引用、回答 341 字；问句给出答案+引用，关键词不触发；暗色/390/0 error/build 32.67s。
### P2 — 读者提问 → 知识页草稿 · `done`（浏览器验收 5/5 PASS，2026-11-10；报告 `.claude/team/reports/blog-question-to-wiki-qa.md`）
- 背景：`blog_qa_logs` 已记录问答，但只用于计数；无法把读者高频问题变成内容。
- 实现：`ListQuestions` 聚合（90 天、归一化去空白/标点、按次数与时间排序）；`QuestionDraft` 生成标题/摘要/正文；知识库 `CreateManualDraft`（拼音 slug、重名加后缀、draft/concept）；后台「博客数据」新增「读者高频提问」面板，一键生成并跳审核。
- 验收：12 条聚合、生成草稿 id=170 内容正确、出现在知识库草稿列表、测试草稿已软删除；build 32.91s。
### P2 — 文章关系网络（迷你图谱 + 反向链接） · `done`（浏览器验收 7/7 PASS，2026-11-10；报告 `.claude/team/reports/blog-article-graph-qa.md`）
- 背景：只有出链文字列表，看不到谁引用了本文，也没有整体关系视图。
- 实现：详情 VO 增加 `backlinks`（blog_links 反查、公开已发布、去重上限 6）；新增 `ArticleGraph` SVG 组件（三类节点、去重、点击/键盘跳转、亮暗主题、桌面/窄屏两套坐标系），详情页关系数 ≥2 时展示。
- 验收：A 的图谱三类节点正确、点击与 Enter 跳转、暗色可读、390 viewBox 切换且无溢出；测试文章已删除、build 33.37s。
### P2 — 向量语义检索（需向量库基建） · `deferred`（2026-11-08 老板确认暂无使用场景，先不做）
### P2 — 评论/互动（未定） · `deferred`（2026-11-08 老板确认暂不加入，以后需要再说）

## 最近完成

- 编辑器 AI 配图（模型 capability + 图像渠道 + Mock/OpenAI 兼容适配器；全文计划含 Mermaid 示意图与生图插画、锚点插入、重新生成替换、风格持久化与配额；方舟 Seedream 5.0 Flash 真实生图验收通过；支持选中任意内容配图——含无标题引言与跨段落选区，按选区结尾段落插入）
- 公开列表条目展示封面缩略图（桌面 168×105、窄屏 92×58、失败占位、标签/归档页同步生效）
- 后台博客菜单合并（「博客」子菜单含文章/系列/主题/数据，侧栏与移动抽屉共用，折叠态可弹出）
- 正文主题/代码高亮自定义选择器（分组圆点、搜索、代码主题实时预览、键盘与 ARIA）
- 系列内顺序改为「列出文章 + 拖拽排序」（含新文章占位、↑↓ 键盘兜底，排序即时落库并归一化重复序号）
- 自定义主题 AI 生成/修改（4 个风格预设、`:scope` 作用域与设计变量提示词、深色代码块自动兜底、实时预览与一键保存）
- 后台按钮统一圆角可爱风（胶囊圆角 + 悬浮抬升/按压回弹，主按钮更柔和投影；弹窗内按钮同样生效，文字链接与圆形图标按钮不变）
- 编辑器满幅改版（去掉四周留白与面板间距：编辑区贴左/底、侧栏贴右、标题独立成带、bytemd 去圆角；窄屏顶栏优先显示标题；上传失败提示改为可操作的 CORS 指引）
- 修复后台退出登录 404（退出改为清理用户态并回首页；`/login` 增加重定向兜底）
- 文章关系网络（反向链接 + 迷你 SVG 图谱，点击/键盘跳转，窄屏自适应）
- 读者提问 → 知识页草稿（高频问答聚合、一键生成草稿并跳审核）
- 划词提问（选中正文直接追问，带引用上下文）+ 搜索即问答（问句给 AI 回答与引用）
- 编辑器图片库（COS 列表接口 + 目录白名单 + 光标插入，复用已上传图片）
- 后台博客数据面板（阅读趋势 7/30/90 天、Top10 排行、六项总览卡片，复用 blog_views 去重数据）
- 服务端草稿自动保存（3s 防抖 + 30s 兜底、乐观锁冲突处理、本地草稿时效判断）
- 内容体检（标题/摘要长度、图片 alt、代码块、重复标题、站内死链）+ 正文图片键盘可达 + 知识库搜索播报
- 可访问性收尾（skip link、账号菜单命名、筛选标签页方向键、搜索结果播报、目录/AI 抽屉焦点进出）
- 后台写作体验（Ctrl/Cmd+S 保存、离开保护、实时字数与阅读时长、发布前检查）
- SEO 收尾（robots.txt、sitemap 补知识库页、博客/知识页 description+canonical+OG+JSON-LD 与离页清理）
- 封面存储改为「只存 key + 读取时现签」（修复签名 URL 过期导致封面丢失；历史数据读取时自动重签，无需迁移）
- 知识库公开搜索补正文（正文参与匹配、LIKE 通配符转义、标题命中优先）
- AI 问答站内检索一致性（共享 searchtext 包；博客/知识库工具三档召回 + 命中字段排序；知识库工具补上关键词过滤）
- 可访问性与点按区补完（公开站 `<main>` landmark；筛选/搜索/返回链接等命中区补到 44px；wiki 单卡跨两列）
- 搜索可信度（MySQL 布尔短语召回 + 相关度排序 + 命中片段与高亮；SSE 3→1 篇，RAG/AI 短术语零结果回退 LIKE）
- 首页精选收敛 + Hero 统计语义 + 小书虫 1440 放大（精选桌面 4/窄屏 3、侧列横向卡；Hero 恒为站点总量；≥1200 小虫 28×42、轨道 4px、对比 2:1，390 摇摆 ±2°）
- 阅读交互补漏（移动搜索关键词 chip、Aa/主题弹层完整键盘焦点链路、390「问博客」FAB 滚动避让）
- 阅读端体验修复批次（正文重复 H1 去重含高相似改写；TOC 恢复粘性 + 当前章节高亮；封面失败占位；错误/密码态隐藏小书虫）
- 侧边阅读进度「小书虫」（删除顶部横线；左侧轨道+随滚动小虫，摇摆/眨眼/完成开花；1025–1100 左槽遮挡修复后零重叠）
- UI 箭头图标化补完（全站 chevron 造型；wiki 公开页 + 后台补齐，旧 SVG 同形问题修复）
- 文章「复制链接」入口（顶栏第三枚胶囊，对勾/失败自反馈，clipboard 回退；QA 零缺陷）
- 阅读控件视觉升级（主题胶囊+分组搜索面板、Aa+可视化档位面板、全站文本箭头图标化；P2 修复与 ARIA 补齐）
- 博客公开页视觉重构（科技极简设计系统、首页精选区、统一列表、详情推荐阅读、后台推荐开关）
- 暗色可读性修复（主题正文/控制台/主色浅阶/语义按钮；404 暗色与 profile hover 补修）
- 全站暗色变量补齐（EP 官方 dark css-vars；弹层白底、浅色分割线）
- 阅读端移动体验（目录悬浮钮+抽屉、字号/行距阅读设置、图片灯箱；授权主题字号缩放与长标题换行修复）
- 系列连载阅读体验（顶部进度卡、文末上下篇、桌面系列目录；附带接口失败静默降级与读者主题全局记忆）
- 后台移动端可用性（侧栏抽屉、博客列表卡片化、编辑器设置抽屉与底部保存条、窄屏正文单栏、后台弹窗宽度自适应；附带修复编辑器选项接口错名）
- 文章版本对比视图（版本详情接口 + 统一 diff + 恢复三选一 + 脏标记基线修正）
- 多知识库隔离（personal 私有 / blog 公开）
- 重复编译防呆 + 重复草稿清理
- 编辑器支持工具栏/粘贴/拖拽上传图片
- 博客 + 知识库联合问答
- 掘金社区主题 / 独立代码高亮 / 代码块行号与标题栏
- 公开知识库浏览（已按多库隔离收敛到 blog 库）
