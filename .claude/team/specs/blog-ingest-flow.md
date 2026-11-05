# Spec：博客后台「知识库流转」自动化

> 状态：`review`（等待老板确认关键决策）
> 负责人：`blog-director`
> 实施：`blog-backend-engineer` + `blog-ux-engineer`，QA：`blog-qa-verifier`
> 日期：2026-11-05
> 关联 backlog：P0 — 博客后台「知识库流转」自动化

---

## 1. 背景 / 用户问题

### 1.1 现状链路（代码事实）

1. 作者在博客编辑器点击「汇入知识库」，调用 `POST /api/admin/blog/articles/:id/ingest-wiki`，后端在 `CreateWikiSourceForArticle` 中以文章正文 sha256 登记 `wiki_sources`（`kb_id=blog`、`source_type=blog`、`source_ref_id=article.id`），再异步 `TriggerIngest`。
2. 编译完成后草稿写入 `wiki_pages`（`status=draft`），草稿的 `source_refs[]` 记录 `sourceId`；作者需要到 `/admin/wiki`：
   - 把知识库从默认的「个人知识库」切换为「博客知识库」；
   - 手动切到「草稿审核」Tab；
   - 在全部草稿里凭标题找刚才那篇文章产出的草稿。
3. 博客文章列表 `BlogList.vue` 目前只有状态/可见性/系列/阅读/操作列，**没有任何汇入状态或入口**；编辑器是唯一触发点，且触发后没有“去审核”的下一步。
4. `WikiAdmin.vue` 默认选中 `personal` 库、`sources` Tab，不读取路由 query；`DraftPanel.vue` 只能按关键词/类型筛选，不能按来源文章筛选。
5. `wiki_sources` 已有 `pending / ingesting / ingested / failed` 状态与 `error_msg`，但作者在文章上下文里完全看不到。

### 1.2 作者痛点

- **步骤多且易漏**：发布文章 → 进编辑器 → 汇入 → 离开编辑器 → 进知识库后台 → 换库 → 换 Tab → 找草稿，共 5～7 步；中途离开就忘。
- **等待不可见**：编译是异步的（`ingestTimeout` 30 分钟），作者不知道“编译完了没有”，只能反复去后台翻。
- **失败不可恢复**：编译失败只在源管理列表里能看到 `error_msg`，文章列表没有任何提示，作者以为已经汇入。
- **状态不可信**：文章汇入后又改了正文，旧 source 仍是 `ingested`；作者无法知道“当前正文是否已同步到知识库”。

### 1.3 读者影响（为什么这是读者问题而不只是作者问题）

公开 `/wiki` 浏览、博客详情「相关知识页」、博客+知识库联合问答都只消费**已发布的 wiki 页**。作者一旦漏掉审核这一步，读者侧的知识页就是空的，联合问答的回答也会变薄。修好作者闭环，是让读者侧 AI 能力真正有内容可用的前置条件。

### 1.4 为什么本轮选它，而不是另一个 P0

另一个 P0「公开知识库空态与入料引导」解决的是“空态文案”，但当前 blog 库为空的**根因**是作者汇入/审核链路割裂。先把入料闭环做顺，空态才有内容可引导；空态优化放到下一轮。

### 1.5 对标

- Linear / Vercel：状态 chip + 行内“下一步”主操作，状态变化原地刷新，不打断列表浏览。
- GitHub Actions：从提交/PR 一跳直达本次运行的日志，而不是让人去全局列表里找。
- 掘金后台：文章状态与审核动作在同一行内完成。

借鉴交互与信息架构，不照搬视觉。

---

## 2. 方案（含交互细节）

### 2.1 目标

在**博客文章列表**内完成知识库流转的“看见状态 → 触发汇入 → 等待结果 → 一键去审核 / 失败重试”，作者不需要理解 `kb_id`、`source`、`ingest` 等内部概念。

### 2.2 文章列表新增「知识库」列

位置：`static/frontend/src/views/admin/blog/BlogList.vue`，放在「可见性」之后、「系列」之前，宽度约 170px。操作列保持现状，不把汇入动作塞进已经拥挤的右上角按钮组。

#### 状态机

设 `S` = 该文章在 blog 知识库中**最新的一条** `wiki_sources`（`source_type=blog`、`source_ref_id=article.id`，按 `id DESC` 取第一条）。
设 `D` = blog 知识库内 `status=draft` 且 `source_refs` 包含 `S.id` 的 `wiki_pages` 数量。
设 `changed` = `sha256(article.content_md) != S.content_hash`。

汇入资格 `eligible = status=published && visibility=public && allow_ingest=true`。

| 条件 | `ingest.state` | 列表展示 | 主操作 |
|---|---|---|---|
| 无 `S` 且 `eligible` | `not_ingested` | 灰色标签「未汇入」 | `汇入` |
| 无 `S` 且非 `eligible` | `not_eligible` | 灰色「—」+ tooltip 原因 | 无 |
| `S.status` 为 `pending` / `ingesting` | `compiling` | 旋转图标 +「编译中」 | 无（禁用） |
| `S.status=failed` | `failed` | 红色「失败」+ tooltip 显示 `error_msg` | `重试`（仅 `eligible`） |
| `S.status=ingested` 且 `D>0` | `pending_review` | 橙色「待审核 N」 | `去审核 →` |
| `S.status=ingested` 且 `D=0` 且 `changed` | `outdated` | 橙色「内容有更新」 | `重新汇入`（仅 `eligible`） |
| `S.status=ingested` 且 `D=0` 且 `!changed` | `stored` | 绿色「已入库」 | 无 |

补充规则：

- `pending_review` 即使文章当前已改为私有/下线，也保留「去审核」入口——草稿已经存在，作者至少可以审核或丢弃，不应被藏起来；但 `汇入/重试/重新汇入` 仍要求 `eligible`。
- `not_eligible` 的原因码与文案：`not_published` →「文章发布后可汇入」；`not_public` →「仅公开文章可汇入」；`ingest_disabled` →「请在编辑器的发布设置中开启「允许汇入知识库」」。
- 内部概念不外露：不展示 `sourceId`、`kb_id`、`ingest` 等词；统一说「知识库」「编译」「草稿审核」。

#### 行内操作与反馈

- `汇入 / 重新汇入`：`ElMessageBox.confirm`：
  「将《{title}》汇入博客知识库？AI 会把它整理成知识页草稿，可能需要几分钟，完成后需要你审核发布。」
  确认后按钮进入 loading，调用现有 `POST /api/admin/blog/articles/:id/ingest-wiki`。
- `重试`：确认文案「重新提交《{title}》的知识库编译？」。后端现有逻辑在最新 source 为 `failed` 时会新建一条 source 并触发编译，无需新增重试接口。
- 成功响应：
  - `skipped=true`：「内容未变化，无需重复汇入」，刷新列表；
  - 正常：「已提交编译，完成后这里会出现「去审核」」，立即把该行状态置为 `编译中` 并启动轮询。
- 并发/重复点击：按钮 loading + 后端 `TriggerIngest` 的状态防呆；若后端返回「该源正在编译中」，前端按“进行中”处理（刷新状态、不弹红色错误）。
- `去审核`：`router.push` 到
  `/admin/wiki?kb=<wikiKbKey>&tab=drafts&sourceId=<sourceId>&articleId=<articleId>&articleTitle=<encodeURIComponent(title)>`
  `articleTitle` 仅用于展示（裁剪到 60 字），不参与权限判断。

#### 自动刷新

- 列表中只要存在 `compiling` 行，每 4 秒**静默**刷新一次（不显示 loading 遮罩、不因偶发网络错误弹 toast）。
- 无 `compiling` 行时停止；组件卸载时清理定时器；最长轮询 15 分钟后停止（避免页面长期挂后台）。
- 筛选卡片增加一个小号「刷新」按钮（`Refresh` 图标 + tooltip），用于轮询停止或从其他端操作后手动同步。

### 2.3 知识库后台深链

改动文件：`static/frontend/src/views/admin/wiki/WikiAdmin.vue`、`DraftPanel.vue`、`static/frontend/src/api/wiki.js`。

1. `WikiAdmin` 读取 `route.query`：
   - `kb`：知识库 `key`（如 `blog`）。等 `listKBs()` 返回后按 `key` 选中；找不到则回退到 `personal`（保持现有默认）。
   - `tab`：仅接受 `sources|drafts|pages|graph`，默认 `sources`。
   - `sourceId`：仅 `tab=drafts` 时生效，转成 `number` 后传给 `DraftPanel`。
   - `articleTitle`：展示用。
2. 用户在页面内切换知识库或 Tab 时，用 `router.replace` 同步 `{ kb, tab }`；切换知识库或离开 drafts Tab 时清掉 `sourceId/articleTitle`，避免筛选状态串库。刷新浏览器后仍停留在同一库/同一 Tab/同一筛选。
3. `DraftPanel` 新增 props：`sourceId`、`articleTitle`；`listDrafts` 透传 `sourceId`。
4. 筛选态 UI：表格上方显示一条可关闭的筛选条：
   「仅看《{articleTitle}》本次汇入的草稿」+ 链接按钮「查看全部草稿」；关闭或点击后清空 `sourceId` 与 `articleTitle`，并重新拉取全部草稿。
5. 空态：筛选态下 `total=0` 时显示「该文章本次汇入的草稿已全部处理」+「查看全部草稿」；不显示通用「暂无草稿」，避免作者以为出错。
6. 草稿确认/丢弃后仍沿用现有 `fetchList()`；若筛选下已无草稿，自动落到上述空态。

### 2.4 编辑器一致性修正（小改动，同属本轮）

文件：`static/frontend/src/views/admin/blog/BlogEditor.vue`。

- 发布设置里的开关文案「允许汇入个人知识库」是**错的**：博客汇入绑定的是公开的 `blog` 知识库。改为「允许汇入博客知识库」。
- 顶部「汇入知识库」按钮：当 `form.allowIngest === false` 时禁用，并用 tooltip 说明「请先在右侧发布设置中开启「允许汇入博客知识库」」，避免点了才报错。
- 汇入成功提示补充下一步：「已提交编译，可回到文章列表查看进度并去审核。」

### 2.5 空态 / 失败态 / 移动端 / 暗色

- 失败态：标签 + tooltip 展示后端 `errorMsg`（列表内截断，tooltip 完整）；重试入口始终可见（仅资格不满足时禁用并说明）。
- 移动端：后台表格允许横向滚动，但状态标签与操作按钮不得换行挤压；用 `white-space: nowrap`，单元格最小宽度固定。
- 暗色：全部使用 Element Plus 语义变量（`--el-text-color-*`、`--el-color-*`、`--el-bg-color`），不引入页面级主题变量。
- 不使用 emoji；状态以标签色 + 文案表达。

### 2.6 实现分工

| 角色 | 范围 |
|---|---|
| `blog-backend-engineer` | 管理端列表返回 `ingest` 状态；`/api/admin/wiki/drafts/list` 增加 `sourceId` 过滤；补 Swagger |
| `blog-ux-engineer` | 列表知识库列/轮询/行内操作；WikiAdmin 深链；DraftPanel 筛选条与空态；编辑器文案与按钮禁用 |
| `blog-qa-verifier` | 全链路（汇入→编译→降级模拟→审核）+ 移动端/暗色 + 跨库隔离；报告写 `.claude/team/reports/blog-ingest-flow-qa.md` |

---

## 3. 数据 / API 变更

### 3.1 数据模型

**不新增表、不新增列、不改迁移。** 状态全部由 `blog_articles` + `wiki_sources` + `wiki_pages` 现有字段推导。

### 3.2 管理端文章列表新增 `ingest` 对象

`GET /api/admin/blog/articles` 的 `records[]` 增加（仅管理端填充，公开列表不返回）：

```json
{
  "ingest": {
    "state": "pending_review",
    "eligible": true,
    "reason": "",
    "sourceId": 128,
    "sourceStatus": "ingested",
    "errorMsg": "",
    "draftCount": 2,
    "contentChanged": false,
    "wikiKbKey": "blog",
    "wikiKbId": 2
  }
}
```

- `state` 枚举：`not_ingested | not_eligible | compiling | failed | pending_review | outdated | stored`
- `reason` 枚举：`not_published | not_public | ingest_disabled`
- `sourceId/sourceStatus` 在无 source 时省略。
- 类型建议新增 `vo.BlogIngestStatusVO`，挂在 `vo.BlogArticleBriefVO` 上（`json:"ingest,omitempty"`），由 `AdminList` 组装后批量填充；公开列表路径（`admin=false`）保持 `nil`。
- 详情接口 `GET /api/admin/blog/articles/:id` 可选择同样填充，供编辑器后续复用；本轮不强制。

**批量查询要求（禁止 N+1）：**

1. 解析 blog 知识库 ID：`wikisvc.ResolveKBID(ctx, s.db, wikisvc.BlogKBKey())`。
2. 对本页文章 ID 一次性查出 `wiki_sources`（`source_type='blog'`、`source_ref_id IN (...)`，按 `id DESC`），Go 内取每篇最新一条。
3. 一次性查出该库所有 `status=draft` 的 `wiki_pages`（只取 `id/source_refs`），Go 内按 `source_refs[].sourceId` 聚合出每篇最新 source 的 `draftCount`。草稿量级可控；若后续增长，再考虑 JSON 聚合或加索引。
4. `contentChanged` 直接用本页已加载的 `content_md` 计算 sha256 与 `S.content_hash` 比较，不额外查文章。

> 说明：`ConfirmDraft` 会把同 slug 草稿并入已发布页并删除草稿，`DeleteDraft` 为软删，因此 `draftCount` 会随审核动作自然下降；“已入库”只代表本次编译的草稿已处理完，不代表页面一定已发布——文案保持“已入库”而非“已发布”。

### 3.3 草稿列表增加 `sourceId` 过滤

`GET /api/admin/wiki/drafts/list` 新增可选 query：

| 参数 | 类型 | 说明 |
|---|---|---|
| `sourceId` | int | 只看 `source_refs` 包含该 source 的草稿 |

- 后端：`ListDrafts(ctx, page, pageSize, keyword, pageType, sourceID)`；在 `Count` 与分页前加条件：
  `JSON_CONTAINS(source_refs, JSON_OBJECT('sourceId', ?))`（MySQL JSON 函数；`source_refs` 已是 `type:json`）。
- 若 SQL 报错，直接返回错误，不静默返回全部草稿（避免作者误以为筛选生效）。
- 现有 `kbId` scoping 不变，sourceId 只在当前 kb 内生效。
- 补 Swagger `@Param sourceId query int false`。

### 3.4 汇入触发接口

复用 `POST /api/admin/blog/articles/:id/ingest-wiki`，**不改契约**。`skipped=true` 的现有语义（内容未变化）保留；失败重试时后端会新建 source 并触发编译，满足列表「重试」。

### 3.5 前端 API 封装

- `static/frontend/src/api/blog.js`：`adminList` 无需改动（响应多一个字段）。
- `static/frontend/src/api/wiki.js`：`listDrafts(page, pageSize, keyword, pageType, kbId, sourceId)` 增加第 6 个参数并拼入 query。
- `static/frontend/src/api/blog.js` 可新增 `ingestWiki` 不变；深链由页面直接构造，不需要新接口。

---

## 4. 非目标

- 不做发布文章时自动汇入（`blog.auto_ingest` 仍默认关闭）。
- 不做批量汇入、批量重试或“全部文章一键同步”。
- 不做后台侧边栏「待审核 N」全局角标 / 通知中心。
- 不改 wiki 编译引擎、提示词、草稿合并规则。
- 不改公开 `/wiki`、博客详情、阅读伴侣、联合问答的读者侧展示（下一个 P0 处理空态）。
- 不新增“已入库 → 具体知识页”的深链（需要对已发布页增加 source 过滤，列入 Open Questions）。
- 不做 source 卡死（服务重启导致长期 `ingesting`）的自动恢复；本轮只记录风险。
- 不修改 `docs/blog_design.md`。

---

## 5. 关键决策（待老板确认）

1. **深链是否精确到 `sourceId`？**
   推荐：是。`/admin/wiki?kb=blog&tab=drafts&sourceId=<id>` 只展示该文章本次汇入产出的草稿，并提供「查看全部草稿」。备选：只预选 blog 库 + drafts Tab，不筛选（实现更小，但多篇文章同时编译时仍需人工找）。

2. **是否引入「内容有更新」第五态？**
   推荐：是。文章汇入后又改正文时，用 sha256 对比最新 source 的 `content_hash`，展示「内容有更新」+「重新汇入」，避免作者误以为已同步。备选：只做 4 态（未汇入/编译中/待审核/已入库/失败），实现更简单但状态会说谎。

3. **文章列表是否直接提供「汇入 / 重试」动作？**
   推荐：是。列表内直接触发可少一次进编辑器的往返；代价是后台列表会触发 LLM 成本，因此需要确认弹窗、按钮 loading 与后端防呆。备选：列表只展示状态与「去审核」，汇入仍只在编辑器触发。

---

## 6. 验收标准

1. **汇入闭环**：对“已发布 + 公开 + 开启汇入”且无 source 的文章，列表显示「未汇入」；点击「汇入」并确认后，无需刷新页面即变为「编译中」；后端状态变化后 5 秒内自动变为「待审核 N / 已入库 / 失败」；双击不会重复触发。
2. **一键到审核**：`pending_review` 行点击「去审核」一次跳转，落在 `blog` 知识库的「草稿审核」Tab，且只显示该文章本次 source 产出的草稿；数量与列表 `draftCount` 一致；浏览器刷新后筛选仍在；点「查看全部草稿」恢复全量。
3. **失败可恢复**：`failed` 行展示失败原因（tooltip），点击「重试」回到「编译中」；并发触发返回“正在编译中”时不弹红色错误。
4. **状态与隔离正确**：私有/未发布/未开启汇入的文章不出现可用的汇入动作，并给出具体原因；`personal` 库与 `blog` 库数据不串；公开文章列表响应不包含 `ingest` 字段；公开 `/wiki` 与联合问答行为不变。
5. **质量门禁**：`go build ./...` 与 `pnpm build` 通过；1440 桌面与 375 移动端、亮/暗色下状态列与操作可用、不破版；列表请求无逐行 N+1；QA 报告落盘。

---

## 7. Open Questions

1. 「已入库」是否需要提供「查看已发布知识页」深链？需要给 `GET /api/admin/wiki/pages/list` 增加 `sourceId` 过滤（已发布页保留 `source_refs`），可作为下一个 P1。
2. 编译长期卡在 `ingesting`（服务重启/进程被杀）时如何恢复？是否把超过 45 分钟的 `ingesting` 视为失败并允许重新汇入？涉及 `CreateWikiSourceForArticle` 的 skipped 判定，需单独评估。
3. 多篇文章汇入产出同一 `slug` 草稿时（`mergeSourceRefs` 合并），按 `sourceId` 筛选会让同一草稿出现在多篇文章下；是否需要在草稿行展示“来源文章”或在列表中提示合并关系？
4. 列表轮询 4 秒、最长 15 分钟是否合适？是否需要指数退避？
5. 是否需要在 `AdminLayout` 侧边栏增加“知识库待审核 N”角标？本轮明确不做，保留讨论。
6. **筛选态下的「全部确认」语义（实现期发现）**：`confirm_all` 只接受 `kbId`，在 `sourceId` 筛选态点击会确认整个知识库的草稿，与界面展示的筛选数量不一致。本轮前端在筛选态禁用「全部确认」并提示“请先查看全部草稿”，避免误操作。若希望“仅确认本次汇入的草稿”，需后端给 `confirm_all` 增加可选 `sourceId`（下一轮评估）。
7. **`AdminList` 对 `fillIngestStatus` 失败的容错**：当前任一状态填充错误（blog 库缺失、瞬时 DB 错误）会让整个文章列表接口失败。建议后端降级为 `ingest=nil` 并记录日志，列表仍可使用；本轮前端已对 `ingest` 缺失做「—」降级。
8. **文案口径**：2.2 中 `ingest_disabled` 的原因文案写「允许汇入知识库」，2.4 已把开关改名为「允许汇入博客知识库」。前端统一按「允许汇入博客知识库」展示，spec 2.2 文案待同步。
6. `eligible=false` 但已有 source 时（例如文章已转私有但 source 仍为 `failed`），状态仍按 `S.status` 推导为 `failed/pending_review/...`，spec 未定义此时 `reason` 是否填充。当前实现是 **只要 `eligible=false` 就填充 `reason`**（状态不变），以便前端在禁用「重试/重新汇入」时展示原因。需确认这是否作为契约固定。
7. `AdminList` 解析 blog 知识库 ID 失败时（`wiki_kb_key` 配置错误 / 库未初始化）当前**直接返回错误**（整个文章列表 500），以保证 ingest 状态不静默缺失。备选：跳过 ingest 字段、列表照常返回。需确认取舍，或改为“只在响应中保留字段但标记异常”。
