---
name: blog-backend
description: 博客后端实现经验包。做博客 API、数据模型、知识库联动、AI 链路时使用，记录约定、命令与坑。
---

# 博客后端经验包

## 代码落点

- 控制器：`internal/controller/blog/{controller.go,route.go}`
- 服务：`internal/service/blog/{service.go,ai.go,links.go,feed.go,render.go}`
- 模型：`internal/domain/blog.go`、`internal/domain/wiki.go`
- 工具：`internal/tool/blog/tools.go`、`internal/tool/wiki/tools.go`

## 命令

```bash
go build ./...
make gen       # Swagger
go test ./...
```

## 约定

- 管理端路径必须在 `/api/admin/...` 下（超管校验依赖前缀）。
- 公开接口不挂 `AuthMiddleware`。
- 响应：`utils.OkWithData` / `utils.ErrorWithMsg`。
- SSE 参考 `controller/wiki/controller.go`；聊天是 WebSocket。
- 全文检索：FULLTEXT 失败降级 LIKE。
- 知识库：所有 wiki 数据按 `kb_id` 隔离；工具、index、日志都要带 KBID。
- 私有/密码文章不得进入搜索、RSS、sitemap、公开问答、公开知识库。

## 版本快照接口（blog_article_versions）

- 列表 `GET /api/admin/blog/articles/:id/versions` 显式挑字段，**不返回 `content_md`**；正文按需走详情 `GET /api/admin/blog/articles/:id/versions/:versionId`，避免一次拉全部历史正文。
- 详情查询条件必须是 `id = ? AND article_id = ?`（`First`），跨文章的快照一律 `ErrNotFound`，不能只按 `id` 查。
- 详情 VO 用 `ContentMD string \`json:"contentMd"\``；`createTime` 可直接取 `BaseModel.CreateTime`。
- 新增 GET 子路径与已有 `.../versions/:versionId/restore` 不冲突；注册顺序无要求，但统一放在 `adminRouter` 组内。
- 快照生成/恢复语义本轮不动：`Publish` 存“本次发布内容”，`RestoreVersion` 先存当前内容再覆盖；不要顺手加裁剪。

## 精选标记与推荐阅读

- `blog_articles.featured`（tinyint(1) default 0）由 AutoMigrate 加列；实体 `Featured bool`，保存 DTO 同名布尔，VO 用 `json:"featured,omitempty"`（false 不序列化，前端按缺省 false 处理）。
- 公开列表 `featured=1` 直接走 `BlogListReq.Featured bool`（gin form 绑定支持 `1`），与 tag/series/year/keyword 条件在同一 query builder 内叠加。
- `Recommendations(exclude, limit)` 的做法：先一次查出全部 `published + public` 候选（Select 只取列表列），再一次查 `blog_article_tags`（`article_id IN (候选+exclude)`）得到标签集；内存打 rank（0 featured / 1 共享标签或同系列 / 2 其余），`sort.SliceStable` 内按 rank → `published_at DESC` → `id DESC`，截断后再 `toBriefList`。全程 3 条查询，勿逐篇查。
- exclude 按 slug 查时**不带** status/visibility 条件（密码/私密详情页也要能推荐），仅用于取 id/series_id/tags，不返回任何 exclude 数据；slug 不存在则退化为“精选 → 最新”。
- limit 归一：`<=0 → 3`，`>10 → 10`；候选为空返回 `[]vo.BlogArticleBriefVO{}`（非 nil）。
- 冒烟要覆盖：`featured=1` 只含公开精选、草稿/私密 featured=true 不泄露、推荐排除当前、共享标签/同系列补位、limit 上限、exclude 不存在。测试文章用 SQL 硬删（连同 `blog_article_tags`/`blog_links`/`blog_article_versions`），不要留软删残影。

## AI 对话生图（共享 imagegen + StreamSession 通用 producer）

- 生图能力统一在 `internal/service/imagegen`：`ResolveProvider`（capability=image + 渠道 models 匹配 + priority）、`ResolveProviderForModel`（指定模型，仍要求 capability=image）、`NormalizeRatio/SizeForRatio`（1:1/4:3/3:4/16:9/9:16，非法回退 1:1）、`Generate/GenerateWithRetry`、`DetectImageMeta`。博客 `blog/imagegen.go` 只保留薄封装，行为不变；新增生图入口一律复用共享包，不要再复制 provider 解析。
- `StreamSession` 用 `StartWithProducer(db, conv, imageMode, producer)` 承载非文本任务；文本 `Start` 只是把 LLM chunk 包成 `streamEvent`。`streamEvent{Chunk, Content, Images, ImageStatus}` 会写入 `ChatRespBuffer` 并广播；`Attach` 快照与终态 End 帧都带 `images/imageStatus`。生图终态：completed 带 images；failed/停止带 `imageStatus=failed` + 文案；空内容判定必须包含 images（`ChatRespBuffer.IsEmpty` 已处理），否则成功图片会被默认错误文案覆盖。
- 额度：`utils.BusinessTypeImage`（3 张/天）+ `MessageLimiter.Refund`（管理员 noop，count>0 才减）。provider/存储未配置时先回补；生图完成前失败或用户 stop 也在 `<-session.Done()` 后按 snapshot 无图片回补。
- 落库：assistant 消息只存 `global.GeneratedImage.Key`，`URL` 清空；会话详情读取时按 Key 现签。WS 字段是 `images`，历史 VO 字段是 `generatedImages`。
- `regenerate=true` 不保存用户消息、不改会话名；未带 prompt/ratio 时从历史最后一条 user 文本与最近生成图片回退。模型能力校验放在保存用户消息之前，避免非生图模型留下半条会话。
- 测试生图链路用 mock provider 或 producer 注入，禁止触发真实 Seedream/方舟额度。

## 坑

- `(kb_id, slug)` 不能做唯一索引：草稿与已发布页可并存；用应用层 upsert。
- 已 `ingested` 的源再次触发编译要拒绝；原子状态更新防并发。
- 知识库 index 是 `wiki_kv` 里每库一条缓存，不是 `wiki_pages` 页面。
- 博客 AI 只检索配置的 `blog.wiki_kb_key`。
- 软删除计数用 `delete_time IS NULL` 过滤。
- `wiki_pages.source_refs` 是 JSON 列，经 GORM `serializer:json` 写入时 key 取自 `domain.WikiSourceRef` 的 json tag（`sourceId`/`note`）。SQL 过滤用 `JSON_CONTAINS(source_refs, JSON_OBJECT('sourceId', ?))`；已用真实 MySQL 验证对象包含语义（`[{"sourceId":128}]` 命中，其他 id 不命中）。筛选 SQL 报错要向上返回，不要静默退化成全量。
- 管理端列表汇总知识库状态时禁止 N+1：`wiki_sources` 用 `source_ref_id IN (...)` 一次取回后按 `ORDER BY id DESC` + Go 内“首次出现即最新”；`wiki_pages` 草稿只 `SELECT source_refs`（用 `*string` 接，避免 NULL 扫描报错），Go 内反序列化聚合。整页文章正文已在列表记录里，`contentChanged` 直接对 `content_md` 做 sha256 比较，不额外查库。
- 汇入状态推导只读现有表（`blog_articles.status/visibility/allow_ingest` + `wiki_sources.status/content_hash/error_msg` + `wiki_pages` 草稿），不新增表列；状态常量与原因码放在 service 层，VO 用 `omitempty` 只在管理端填充，公开列表保持 nil。
- 公开图谱（`GET /api/wiki/graph`→`ListPublicGraph`）：handler 必须走 `newPublicService`（校验 `visibility=public`，kb 隔离硬前提——个人知识库有简历/雇主信息）；悬空节点（被链但无已发布页）对读者是负面信号，公开版过滤并按保留边重算度数，管理版保留用于补链提示。相关页推荐（`ListRelatedPublished`）：出链+反链都 JOIN 限定已发布、同 slug 方向合并（both>out>back），查询失败降级空数组不阻断正文。
- 查 `wiki_links` 不要给它起 SQL 别名（GORM 按模型表名注入软删除条件），JOIN 的对侧页表用别名（如 `wiki_pages p`）并显式带上 `kb_id`/`status`/`delete_time` 条件——`ListGraph`/`ListRelatedPublished` 均如此。
- 草稿确认（`ConfirmDraft`）两个易错点：① 同 slug 只有 archived 行时必须**复活该行**（status→published、version+1、archive_reason 清空）而不是新建，否则同 slug 双行会干扰恢复补偿判断、页面 id 变化断开引用；② `published.SourceRefs = draft.SourceRefs` 是整体覆盖——runIngest 落草稿前必须先解析目标页（published 优先，其次 archived）并用 `mergeRefsUnion` 继承其 refs，否则多来源页每确认一次更新就丢一批其他文章的溯源（自动溯源断层、删除联动漏判）。prune 草稿路径**不能**做这个继承（它的 refs 是显式剥离后的剩余，是减法语义）。
- 博客↔知识页关联展示（`links.go`）：人工双链（`blog_links`，正文 `[[wiki:slug]]`）优先，自动溯源（`wiki_pages.source_refs`）补充，合并去重限 8。反查 source_refs 用 `*string` 接原始 JSON + Go 内 `json.Unmarshal` 过滤（页面量级小），不要对数组对象拼多条件 `JSON_CONTAINS OR`；溯源查询失败静默降级，不阻断人工双链。排障注意：软删除测试文章会留下孤儿 `blog_links` 行（links 不随文章软删），按 slug 查不到人工关联时先查文章 `delete_time`。
- 文章删除/下线联动知识库（`service/wiki/prune.go`）：`HandleArticleDeleted`（删草稿+联动）/`HandleArticleWithdrawn`（只联动，下线可逆）→ 唯一来源页 archived+`archive_reason=source_withdrawn`，多来源页 `engine.Prune` 出修订草稿；`RestoreArchivedPagesForArticle` 在文章重新发布/恢复公开时恢复「来源独占 + source_withdrawn」页。**恢复是"忠实撤销可见性"**（不校验内容 hash）：若正文已改，恢复的页面内容对应旧版本，这与未下线页面的既有语义一致（列表标「已过时」），闭环靠发布弹窗「立即汇入」→ hash 不同不跳过 → 更新编译草案。已与用户确认按此行为（不做"内容变了就不恢复"的保守分支）。**审查踩过的 4 个坑**：① 受影响分类提前 return 会跳过草稿清理（文章刚汇入、草稿未确认就删 → 孤儿草稿复活），清理必须放在 job 为空判断之前；② 联动入口的 service 常未 WithKB（kbID=0），而 wiki_pages 只有 (kb_id,slug) 联合索引——runPrune 必须 `s.WithKB(task.kbID)`，`archivePageWithReason` 显式传 kbID，否则误下线个人库同 slug 页（实测事故）；③ 恢复入口必须校验文章仍「已发布+公开」（AdminPublish 不校验 visibility，私密文章发布会泄漏已下线的知识页）；④ 恢复前检查同 slug 是否已有已发布行（草稿确认会生成新行），否则同 slug 双发布行。另：`CreateWikiSourceForArticle` 的 hash 去重必须叠加「文章仍有已发布知识页」条件，否则下线/删除后恢复的文章重汇入被 skip、页面永不上线。**零命中必须跳过**：曾因漏判把 refs 完全无关的页面（如 refs=[{6}] vs 被删 sources={9,10}）当多来源页送修剪，引擎面对不相关页面会误判并 drop 整个知识库（真实事故）。第二道防线：引擎返回的修订/下线 slug 必须在本次 affected 列表内，越界忽略告警。更新编译同风格：`IngestTask.PrevAffected` 驱动「外科手术式修订」prompt；更新编译也带 `wiki_drop_page`，`archiveIngestDrops` 落地（双围栏：affected 范围 + 来源独占）。扫描 source_refs 时 `Select` 里不要嵌 `domain.WikiPage` 结构体（模型自带 serializer 的 source_refs 与外层 `*string` 同列冲突，GORM 扫描歧义）——用平铺字段行；但按 slug 整模型 `First` 时 serializer 已反序列化，直接用 `page.SourceRefs`。被删文章正文要 `Unscoped` 读。end-to-end smoke 用临时文章+手工 source_refs 造数，完事物理清理三张表；**必须断言无关真实页面（含其他知识库同 slug 页）零变动**。
- 服务层测试：状态机是纯函数（`buildIngestStatus`），可零依赖单测；涉及 JSON_CONTAINS 的路径用本地 MySQL 跑一次性 smoke（构造 kb 隔离草稿后 `Unscoped().Delete` 清理），不要留下测试数据。
- 需要真实 DB 的只读服务 smoke：用临时程序 `tx := db.Begin(); defer tx.Rollback()`，`blogsvc.NewService(tx)` 传入事务 DB，造数或复用后断言，最后删掉临时目录并用 SQL 确认无残留。注意 `Service` 内部都用 `s.db.WithContext`，事务连接可用。
- 新增接口后验证 Swagger：`make gen` 后 `grep "versions/{versionId}" docs/swagger.yaml`，并确认 definitions 里有对应 VO。
- `go build ./...` 通过不代表路由可用：gin 同一 method + 静态/参数段冲突会在注册时 panic，新增 `:param` 路由后跑一次服务启动或至少补路由 smoke。

## 多平台导入去重口径
- 平台内去重：`blog_import_records(platform, platform_post_id)` 唯一键，重复导入同一平台文章直接跳过。
- 跨平台去重：同一篇文章可能同时发在 CSDN/掘金。导入时按**标题归一化（去掉所有空白）**比对站内文章；命中则只登记该平台的映射记录并跳过，不建重复文章。
- 排查重复：`SELECT REPLACE(TRIM(title),' ','') t, COUNT(*) FROM blog_articles GROUP BY t HAVING COUNT(*)>1;`
- 注意：不要用 slug 判断（相同标题会生成 `-2` 后缀），也不要把跨平台映射当成重复（一条文章可有多条 `blog_import_records`）。

## 第三方导入：图片必须转存本站 COS
- 平台图床（juejin byteimg / csdn csdnimg）会防盗链或失效，导入后不能直接引用。
- 导入时：正文 Markdown/HTML 图片与封面 → 下载（限制大小）→ `COSClient.PutObject` 上传到 `blog/import/<platform>/<sha1>.<ext>` → 引用改成本站稳定地址（`CanonicalObjectURL`，不带签名，读取时由 `presignContent` 现签）。
- 代码围栏内不改写；单张失败保留原链接并返回警告（不阻断导入），后台导入结果里展示。
- 封面存 key（`coverKey` 会从本桶 URL 提取），正文存稳定 URL（库内不得出现 `q-sign`）。

## 软删除与唯一索引（踩坑）
- 项目软删除列是 `delete_time`（`gorm.DeletedAt`），**软删除行仍占用唯一索引**。
- 任何唯一性检查（slug、平台文章 ID 等）必须用 `Unscoped()`，否则会漏掉已删行，插入时撞唯一键报 `Duplicate entry`（曾导致「删掉再导入」失败）。
- 导入同标题文章时，若命中**软删除**的同标题文章：恢复该行（`delete_time` 置 NULL）→ `Update` 覆盖内容 → 状态重置为 `draft`，保留原 id/slug，避免产生 `-2` 后缀与孤儿版本数据。

## 技术热点采集（hotspot）
- 两阶段：采集 agent 带 `hotspot_search`/`hotspot_fetch` 工具产出候选 → 写作阶段**不绑工具**只写介绍，后端拼装正文；抓取内容是不可信数据，提示词明确禁止执行其中指令。
- 工具调用计数必须在 `ExecuteLLM` 返回**之后**回填（工具在引擎内执行，调用前读取恒为 0）。
- 并发保护用**包级** `atomic.Bool`：Service 按请求构造，字段级标志跨请求无效（曾导致手动连点可并发、状态 running 误报 false）。
- 同日重跑：`first_seen` 为当日的已有条目仍进当日小节（只更新热度）；更早的才进「持续关注」。
- 详情页渲染 `content_md`，所以日报锚点必须同时写进 Markdown（`<a id="hotspot-<id>"></a>`），不能只写 HTML。
- 公开列表游标用 `date|heat|id` 复合游标；纯日期游标在同日条目多于页容量时会丢数据。
- AI 日报的分发边界要全链路排除：ListPublic、featured、recommendations、ListTags、ListSeries、ListArchive、RSS、sitemap、blog_search_articles；详情页补 `X-Robots-Tag: noindex`。
- DeepSeek 工具 API：`POST /v1/tools/search`（query≤128、count 1-50、need_content、rerank_score 0-3、authority -1~4）与 `/v1/tools/fetch`；¥5/1000 次成功请求，408/429/5xx 可重试，其余 4xx 不重试，402 余额不足。

## 博客 AI 写作模型（改写/润色/校对/摘要/阅读伴侣）
- 模型名来自 `BlogConfig.QAModel`（config.yaml `blog.qa_model`），留空回退 `defaultAIModel`（现为 `deepseek-flash`）。
- 逻辑模型名需在**渠道设置的 models + mappings** 中存在，否则 `ChannelModelResolver.Resolve` 失败，`ExecuteLLM` 会**静默回退默认 OpenAI 配置**（错误表现为 api.openai.com），不会明确报“模型未配置”——改完必须真实调用一次验证。
- DeepSeek 2026-11 官方只保留 `deepseek-flash`（V4.1-Flash-1017 等）与 `deepseek-v4-pro`；`deepseek-chat`/`deepseek-reasoner`/`deepseek-v4-flash` 是旧名（更新日志称 2026-07-24 停用，实测仍可用但随时下线）。`deepseek-v3` 已从官方文档移除。
- 排查实际模型：在 resolver 临时打日志（channelId/Name + mappedModel），真实调用后回滚；或看渠道映射推断。

### 热点采集质量调优（真实 DeepSeek 实测）
- 热度阈值不要拍脑袋：DeepSeek rerank 常见 1–2.5，`min_heat=60` 会把大量合格条目挡掉（实测一次只剩 3 条）；默认 45 更合理，后台可调。
- 检索窗口用最近 3 天（`after:{date}`），只查昨天在周末/低频领域候选太少。
- 提示词必须写覆盖要求（每个启用领域、news/project 都有、12–25 条候选、禁止重复查询），并明确禁止编造仓库/链接。
- LLM 输出 URL 常与搜索返回不一致：用标题归一化做观测兜底；观测缺失（rerank=0）的候选热度极低，会被阈值过滤，这是反编造的安全网。
- `news/project` 任一类型为空时补入该类型 heat 最高且 rerank>0 的真实候选，保证两栏不空。
- 同日重跑正文必须覆盖**当天全部 active 条目**，否则列表里旧条目锚点丢失。

### 热点：GitHub Trending 直连（2026-11-15）
- 官方没有 Trending API，直接抓 `https://github.com/trending?since=daily`（`article.Box-row`：h2 a、p.col-9、span[itemprop=programmingLanguage]、a[href$=/stargazers]、span.float-sm-right）。
- 该抓取必须与 LLM 采集**并行**（LLM 通常几十秒）；客户端 30s 超时 + 重试一次，主流程最多等 5s，失败只用搜索候选。
- 榜单候选：title 只保留 `owner/repo`（描述放 SummaryHint），domain=opensource/kind=project，rerank=3、authority=4、sources=2，heat 可达 86–94，稳定进日报。
- 同日重跑：上一轮被归档的当日条目本轮重新入选时必须把 `status` 设回 active（否则正文有条目、列表看不到）；未入选的当日条目归档，避免正文与列表漂移。
- 写作阶段 402/限流时降级：用候选的 SummaryHint/Snippet 当介绍继续发布，运行状态标 partial 并记录原因。
- 采集输出可能被 token 截断：JSON 整体解析失败时按对象逐个抢救（字符串感知的括号扫描）。

### 热点项目信息增强（2026-11-15）
- 项目元信息（中文名/分类/示例）不要塞进长 intro 的同一次输出：实测模型会漏字段。拆成独立一次轻量 LLM（4096 tokens），输入带 stars/今日增速/语言/描述，输出 `{items:[{url,cn_name,tags,examples}]}`。
- GitHub API `GET /repos/{owner}/{repo}` 可补 `created_at/stargazers_count/language`；未鉴权 60 次/小时，10 条/天足够，失败静默（字段留空）。
- 标签存 JSON 数组；公开筛选用 `JSON_VALID(tags) AND JSON_CONTAINS(tags, JSON_QUOTE(?))`。
- 卡片标题「中文名 · owner/repo」，仓库指标行展示 ★ 总数 / 今日 +N / 创建时间 / 语言；文章正文追加「能做什么：」示例列表。
- 项目元信息写作也要覆盖**同日已存在的榜单条目**，不能只处理 fresh 候选。

### 阅读伴侣联网搜索（2026-11-15）
- AskCompanion 需要工具循环：`AllTools` + `ToolNames` + `MaxToolRounds`（3），否则模型只能看文章上下文。
- 优先复用热点设置里的 DeepSeek provider（`hotspot.ProvideTools`，每次 5 搜/3 抓）；未配置时回退 `web_search_tool`。现有 SearchAPI 可能 429，DeepSeek 搜索更稳。
- 提示词要求先看本文、信息不足才搜索；本文注明小节，联网给出 Markdown 来源链接，并区分来源；抓取内容不可信。
- 项目示例：prompt 要 3-5 条、每条 50-100 字，写清「场景→操作→结果」；normalize 上限 5 条/180 字，小节标题「能做什么（具体场景）：」。

### 热点数据口径一致性
- 动态指标（stars/今日增速）会随抓取刷新，但写作若只处理新条目，同日已有条目会保留旧 intro → 卡片与正文数字冲突。
- 修复模式：写作输入覆盖**全部本次入选条目**（含同日已有），回填时同时更新 `summary`；降级写作同样覆盖全部入选。
- 提示词加硬规则：引用 star/增速/创建时间必须原样使用输入值，禁止估算、四舍五入或换口径。
- 验收脚本：逐条比对 `stars_today` 与 intro 里的「今日 +N」，应为 0 处不一致。

### 阅读伴侣 SSE：工具事件必须透传
- ExecuteLLM 会产生 ToolCallId/ShowMsg 的 Chunk；controller 的 callback 若只转发 content/show_msg，前端永远看不到工具过程。
- AskCompanion 与 AskBlog 使用同一套 SSE 帧：tool_call（toolCallId/toolName/toolParams/status=运行）与 tool_result（toolResult/status=completed|failed），之后再转发 content 与 end。
- 验证：真实提问后日志出现 `LLM 节点工具调用 nodeId=blog-companion`，SSE 里能看到 tool_call/tool_result 帧，最后才是 content 增量。

### 公开 AI 端点：超管豁免与限流失败
- 公开 SSE 路由可用 `OptionalAuthMiddleware`，前端请求必须带 `Authorization: Bearer <token>`；后端先用 `GetUIDFromContextAllowEmpty` 判断是否登录，再调用 `GetIsAdminFromContext`（匿名直接调用会因 role 不存在 panic）。
- 超管跳过 `CheckQALimit`；非超管超限返回 **HTTP 429 JSON**（`utils.Response`），不再用 200 包装失败。
- 前端 SSE 客户端要带登录 token，否则超管也会被限流。
- 失败响应不是 SSE，前端 `postSSE` 会 parse JSON 抛错，必须立即结束流式 UI。

### 过期 token 的 SSE 静默降级（2026-11-15 修复）
- OptionalAuth 路由对过期 token 会静默按匿名处理：超管被限流时只会看到 429，无法自愈。
- 修复：控制器里检测「带 Authorization 但 userId 不存在」→ 返回 **401 JSON**「登录已过期」，让前端走刷新重试；匿名（无 Authorization）才真正走限流。
- 前端 SSE 客户端必须处理 401：调 `authService.handle401Error` 刷新 token 后重试一次（payload 加 `__retried` 标记防死循环）。
- 不要只依赖 localStorage 里 token 的有效期判断，后端也可能因时钟/重启失效，必须以 401 响应驱动刷新。

### 热点领域模型（2026-11-16 重整）
- Tab（kind=news/project）= 内容形态；domain = 技术分类（ai/fullstack/itnews/cloudnative/other）。**opensource 不是领域**，只是开源项目采集源 key（设置里保留其查询）。
- 项目领域归类：项目元信息 LLM 输出 `domain` 字段回填；GitHub Trending 候选先占位 other；存量 opensource 条目由调度器启动时关键词迁移（幂等）。
- meta chips：启用领域（排除 opensource）+ other；两个 Tab 共用领域 chips，分类 tags chips 仅项目 Tab。
- 新增领域 key 时必须同步 `normalizeHotspotDomain` 的白名单，否则会被归为 other。

### nil map panic 排查（2026-11-16 热点案例）
- 「assignment to entry in nil map」出现在**多个分散的 map 初始化点**时，逐个补初始化不如先加 panic 堆栈：recover 里用 `zap.String("stack", string(debug.Stack()))`，一次定位。
- 本次真实根因链：写作失败降级路径 `HotspotWriteResult` 只初始化了 2 个 map → 后来给结构体新增 `Domains` 字段时，**项目元信息函数的 res 初始化漏了它**（另一个初始化点）→ 运行时 panic。
- 教训：给返回聚合结果的 struct **新增 map/slice 字段时，grep 所有构造点**逐一补初始化；或在构造函数里集中初始化。
- 测试注意：降级路径会 log.Warn，单测需先 `logging.InitLogger(&global.LogConfig{Level:"error", FileName:"stdout"}, "test")`，否则 zap nil 再 panic 干扰定位。

### GitHub OAuth 身份线（2026-11-18）
- 身份线与内容源线是两件事：OAuth App 免费自助注册，无企业认证/审核；scope 起步只要 `read:user user:email`，仓库类 scope 等具体功能落地再增量授权。
- GORM 会把 `UserOAuthAccount` 拆成 `user_o_auth_account`：必须显式 `TableName() = "user_oauth_accounts"`，否则表名不可读且难排查。
- state 与 ticket 都存 Redis 且一次性（Get+Del）：state 10 分钟、ticket 2 分钟；ticket 换 JWT，避免把 token 放进跳转 URL。
- 绑定入口不能复用 GET 302：整页跳转带不了 Authorization 头。做法是先 `POST /api/auth/github/bind`（鉴权）拿到授权 URL，再由前端 `location.href`。
- 自动建号密码为空串完全可行（`not null` 允许空串）；但必须补三条：登录时空密码返回「请使用第三方登录」（否则 `VerifyPasswd` 打出 password format error 噪音）、改密允许空旧密码、解绑前必须已有密码。
- 解绑用**物理删除**：软删会一直占用 `(provider,provider_uid)` / `(user_id,provider)` 唯一索引，导致重新绑定同一账号失败。
- 邮箱合并只采信 `verified=true`；`/user` 的 email 可能为 null，`/user/emails` 才可靠；**admin 账号不自动合并**（防邮箱回收认领超管），合并写审计日志。
- 令牌 AES-256-GCM 加密落库，key 缺省回退 `auth.jwt_secret`；raw 用户信息存 JSON 便于以后接其他平台；provider 用字符串而非枚举，表结构对未来平台零改动。
- 本地联调：把 `authorize_url/token_url/api_base` 指向假 GitHub 服务即可跑通全链路，生产默认端点靠空值回退——**端点可配置是设计点，不要写死**。
- 假服务踩坑：Python `http.server` 单线程 + keep-alive 会被 urllib 卡死（一个连接占用整个 server）；用 `ThreadingHTTPServer` 并回 `Connection: close`。
- `make gen` 可以跑，但 `pnpm generate-api` 被既有 swagger 注解问题挡住（`/api/admin/blog/series/{id}/articles` 的 path 参数未声明）；后端新路由沿用 wiki/blog 的手工 `apiClient.callApi` 封装。
