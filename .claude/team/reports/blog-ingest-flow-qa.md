# 博客后台「知识库流转」自动化 — QA 报告

- 日期：2026-11-06（第三轮 UI 补验）
- 分支：`feat/blog`（HEAD `e1457fe`）
- 验收人：blog-qa-verifier（第三轮由主会话执行并记录）
- Spec：`.claude/team/specs/blog-ingest-flow.md`

## 结论

**PASS**（2026-11-06 第三轮管理员 UI 实机验收后）

- 构建、单测、公开回归、数据隔离、后端状态机、前端代码审查均通过。
- 上一轮 1 个 P1 与 4 个 P2（P2-1/2/3/5）已修复并复核；P0/P1 清零。
- 管理员 UI 已补验：知识库列 7 态中的 `stored` / `pending_review`、行内「去审核」深链、博客知识库预选、草稿 Tab、`sourceId` 筛选条、筛选态禁用「全部确认」、清除筛选、375 宽度与暗色卡片均正常。
- P2-4（编辑器 tooltip 包裹层空 gap）未修复，属视觉瑕疵，不阻断。

## 环境

| 项 | 值 |
|---|---|
| worktree | `/home/lemon/orca/workspaces/txing-ai/feat-blog` |
| 后端 | `http://localhost:8083`（`/tmp/txing-blog-test -port 8083`，已用最新代码重建并重启，含本轮全部修复） |
| 前端 dev | `5174` 经老板授权重启，`VITE_PROXY_TARGET=http://localhost:8083`，复用已登录会话 |
| 数据库 | `mysql -h127.0.0.1 -uroot -p123456 txing_ai`（只读） |
| 浏览器 | browser-use / CDP `127.0.0.1:9223`，复用已有 tab，仅访问公开页 |
| 8083 页面 | `/dash/blog`、`/dash/wiki`（后端内嵌 dist；公开回归可用。该二进制内嵌的是上一轮构建，本轮修复后 `pnpm build` 产物哈希已变化，未重新嵌入） |

## 步骤与结果

### 1. 构建与单测 — PASS

| 命令 | 结果 |
|---|---|
| `go build ./...` | 退出码 0 |
| `go test ./internal/service/blog/ -count=1` | `ok txing-ai/internal/service/blog 0.015s` |
| `cd static/frontend && pnpm build` | 退出码 0，`built in 33.77s`；仅有 chunk > 500kB 的既有警告 |

单测覆盖：汇入资格三种原因码、7 态中的无 source/编译中/失败/待审核优先于内容变化/内容有更新/已入库、私有文章保留 reason、sha256 变更判定。

### 2. 公开回归（8083）— PASS

| 检查 | 实际结果 | 期望 |
|---|---|---|
| `GET /dash/blog` | 200，渲染 1 篇文章卡片、标签、侧栏 | 正常渲染 |
| `GET /dash/wiki` | 200，渲染 8 张卡片（概览 1 + 实体 1 + 概念 6） | 正常渲染 |
| 两个公开页 JS 运行时 | 注入 error/unhandledrejection 探针后均为 `[]` | 无 error |
| `GET /api/blog/articles` | `total=1, records=1`，`anyIngest=false` | 不含 ingest 字段 |
| `GET /api/wiki/pages` | `total=8`，无 `status`/`kbId` 字段；未返回 personal 库内容 | 只返回公开库已发布页 |
| 公开详情 | `/api/wiki/pages/docker`、`/api/blog/articles/<slug>` 均 200 | 详情可用 |
| 草稿同名 slug | `/api/wiki/pages/docker-rabbitmq-deploy` 返回已发布页 157，未泄露草稿 | 草稿不可见 |
| 管理端无 token | `/api/admin/blog/articles`、`/api/admin/wiki/drafts/list` 均 401 `not login` | 鉴权生效 |

截图：
- `/home/lemon/orca/workspaces/txing-ai/feat-blog/.claude/team/reports/evidence/blog-public-8083.png`
- `/home/lemon/orca/workspaces/txing-ai/feat-blog/.claude/team/reports/evidence/wiki-public-8083.png`

### 3. 只读 DB 检查 — PASS

| 检查 | 实际结果 | 期望 |
|---|---|---|
| `wiki_kbs` | id=1 `personal` 私有/personal；id=2 `blog` 公开/blog | personal 私有、blog 公开 |
| blog 库已发布页 | kb_id=2 + published = **8** | 与 `/api/wiki/pages total=8`、`/wiki` 卡片 8 一致 |
| `wiki_sources` id=6 | kb_id=2、source_type=blog、source_ref_id=8、status=ingested、error_msg 空、content_hash=`0edf6691…cea8` | 与文章 8 绑定在 blog 库 |
| contentChanged | `SHA2(blog_articles.content_md,256)` 与 source 6 `content_hash` 相等（1） | `contentChanged=false` |
| source 6 草稿数（kb2） | 未删除草稿 = **0**；152/153/154 三条草稿 `delete_time` 非空（软删） | `draftCount=0` → `stored` |
| 跨库隔离 | kb1 中包含 source 6 的草稿 = 0 | 不串库 |
| `JSON_CONTAINS` 语义 | 对已发布行 `JSON_CONTAINS(source_refs, JSON_OBJECT('sourceId',6))` 返回 1 | 验证 ListDrafts SQL 写法可用 |

注：GORM `BaseModel.DeleteTime` 为 `gorm.DeletedAt`，`draftCountsBySource` 与 `ListDrafts` 都会自动排除软删草稿，所以 152–154 不计入，与主会话 API 证据 `draftCount=0` 一致。

### 4. 代码审查

#### 4.1 BlogList.vue

| 检查项 | 结果 |
|---|---|
| 7 态映射 | 通过：`not_ingested`→未汇入、`not_eligible`→「—」+原因、`compiling`→旋转图标+编译中、`failed`→红色失败、`pending_review`→`待审核 N`、`outdated`→内容有更新、`stored`→已入库 |
| 操作资格 | 通过：汇入/重试/重新汇入要求 `eligible`，禁用时 tooltip 给原因；`pending_review` 的「去审核 →」不受资格限制 |
| 缺失 ingest 降级 | 通过：`ingestState()` 缺省 `not_eligible`，渲染「—」 |
| 4s 轮询 / 15 分钟上限 | 通过：`POLL_INTERVAL=4000`、`POLL_MAX_MS=15*60*1000`，超时停止并保留手动刷新 |
| 卸载清理 | **不通过（P1）**：`onBeforeUnmount(stopPolling)` 只清 interval；若卸载瞬间仍有在途请求，其 `finally` 会调用 `syncPolling()` 重新 `setInterval` |
| 手动刷新 | 通过：重置 `pollStopped/pollDeadline` 并重新拉取 |
| 重复点击/进行中 | 请求级 `ingestLoadingIds` + 按钮 loading；但「进行中错误降级」实际失效（P2 #2） |
| 即时反馈 | 通过：成功后原地把 row 置为 compiling 并启动轮询 |
| 移动端/暗色 | 代码通过：文字 `nowrap`、纵向排布、全部 EP 语义变量；无真机（BLOCKED） |

细节行号：轮询 209–210、281–307、547；错误降级 330。

#### 4.2 WikiAdmin.vue

| 检查项 | 结果 |
|---|---|
| `kb` 深链 | 通过：`listKBs()` 后按 `key` 选中，找不到回退 personal |
| `tab` 深链 | 通过：白名单 `sources|drafts|pages|graph` |
| `sourceId` | 通过：仅 `tab=drafts` 解析，正整数，传给 DraftPanel |
| `articleTitle` | 通过：截 60 字，仅展示 |
| kb 就绪后再传 sourceId | 通过：`:source-id="kbId ? sourceFilter : null"` |
| 切库清筛选 | 通过：`handleKbChange → clearDraftFilter` |
| 切 Tab 清筛选 | 通过：离开 drafts 时清除并 `router.replace` |
| URL 同步/刷新保持 | 通过：`syncQuery()` 写入 `{kb, tab}` |
| 后续 query 变化 | **P2 #3**：只在 setup 读一次 `route.query`，同一路由内 query-only 跳转（浏览器前进/后退、已在 wiki 页再次点击深链）不会更新 kb/tab/筛选 |

#### 4.3 DraftPanel.vue

| 检查项 | 结果 |
|---|---|
| sourceId 筛选 | 通过：第 6 参数透传，`sourceId || undefined` |
| 筛选条 | 通过：「仅看《标题》本次汇入的草稿」+「查看全部草稿」+ 关闭按钮 |
| 筛选空态 | 通过：「该文章本次汇入的草稿已全部处理」+「查看全部草稿」，不显示通用空态 |
| 筛选态禁用全部确认 | 通过：`:disabled="total === 0 || hasSourceFilter"` + tooltip |
| 请求序号守卫 | 通过：`fetchSeq` 丢弃过期响应，且只让最新请求清 loading |
| 切库/清筛选重新拉取 | 通过：watch `[kbId, sourceId]` 回第 1 页 |
| 首屏预取 | **P2 #4**：tab 非 lazy，kbId 未就绪时先按默认 personal 拉一次，再按 blog+sourceId 拉；序号守卫保证最终正确，但可能闪一次错误数据/错误 toast |

#### 4.4 BlogEditor.vue — 通过

- 开关文案「允许汇入个人知识库」→「允许汇入博客知识库」已改。
- `allowIngest=false` 时按钮 disabled，tooltip 说明；外层 span 解决 disabled button 不触发 hover。
- 确认文案与成功提示补「可回到文章列表查看进度并去审核」。
- P2 #5：外层 `.ingest-btn-wrap` 始终是 flex item，按钮隐藏时仍占一个 gap（约 8px 空白），纯视觉。

#### 4.5 api/wiki.js — 通过

- `listDrafts(page, pageSize, keyword, pageType, kbId, sourceId)` 第 6 参数，仅 truthy 时拼入 query。

#### 4.6 后端 — 通过（含 1 个 P2）

- `ingest.go` 状态机与 spec 2.2 完全对应；`pending_review` 优先于 `outdated`；未知 source 状态回落 `not_ingested`。
- 批量查询无 N+1：固定 ResolveKBID + 本页最新 source 一次 + 本库草稿 source_refs 一次，Go 内聚合。
- kb 隔离：source/草稿查询均带 `kb_id=blog`。
- `contentChanged` 用本页已加载 `content_md` 与 source hash 比较，不额外查文章；与 `CreateWikiSourceForArticle` 的 sha256 计算一致（DB 已验证相等）。
- `ListDrafts`：`JSON_CONTAINS(source_refs, JSON_OBJECT('sourceId', ?))`，SQL 错误直接向上返回，不静默返回全部草稿；controller 对非法 sourceId 返回业务错误「无效的 sourceId」。
- `AdminList` 对 `fillIngestStatus` 失败降级为 `ingest=nil` 并记日志（spec Open Q7 原文是整表失败，此处是改进，需同步 spec 口径）。
- P2 #6：`draftCountsBySource` 只要有一条草稿 `source_refs` JSON 解析失败，整页 ingest 全部降级为「—」；建议跳过坏行并记日志。

### 5. 主会话 API 证据交叉核对 — 一致

- 文章 8：sourceId=6、sourceStatus=ingested、draftCount=0、contentChanged=false → `stored`：与 DB（软删草稿不计）一致。
- 临时插入 `source_refs=[{"sourceId":6}]` 草稿后 `draftCount=1` → `pending_review`：与聚合逻辑一致。
- `kbId=2&sourceId=6` total=1、`kbId=1&sourceId=6` total=0：与 kb 隔离逻辑一致（当前真实数据下 source 6 的非删除草稿为 0，临时数据已清理）。
- `sourceId=abc` → code=1「无效的 sourceId」：与 controller 329 行一致（无 token 时先被 401 拦截，无法现场复现，依赖提供证据）。
- 公开列表无 ingest：已现场复验。

## 第二轮修复复核（2026-11-05 晚）

复核方式：逐项读代码 + `go build ./...` + `go test ./internal/service/blog/ -count=1` + `pnpm build`。运行中 8083 二进制构建于 23:03:52，修复文件时间 23:14，**未重新部署**，故修复项只能做代码级复核，无法做 UI/接口现场复测。

| 项 | 修复实现 | 复核结论 |
|---|---|---|
| P1 卸载后轮询复活 | `BlogList.vue` 增加 `let unmounted=false`；`syncPolling()` 首行 `if (unmounted) return`；`onBeforeUnmount` 先 `unmounted=true` 再 `stopPolling()` | **通过**。卸载后 interval 被清，在途请求 `finally` 进 `syncPolling()` 立即短路；4s/15 分钟/手动刷新逻辑未受影响 |
| P2-1 进行中错误降级 | `AdminIngestToWiki` 改为 `utils.ErrorWithMsg(ctx, err.Error(), err)` | **通过**。`该源正在编译中` / `该源已完成编译，无需重复编译` 进入 `res.msg`，前端 `/正在编译\|无需重复编译\|已完成编译/` 可命中并走 info + 刷新；底层错误仍写日志 |
| P2-2 query-only 深链 | `WikiAdmin.vue` 新增 `watch(() => route.query, ..., {deep:true})`，值未变化短路；同步 tab/kb/sourceId/title 并触发面板刷新 | **通过**。前进/后退或外部 query 变化会同步；内部 `router.replace` 后值相同直接 return，无 replace 循环。仅 query-only 改 sourceId 时可能与 DraftPanel 自身 watch 各触发一次请求，见残余观察 |
| P2-3 kb 未就绪预取 | `SourcePanel`/`DraftPanel`/`PagePanel`/`GraphPanel` 的 fetch 首行判断 `!props.kbId`：清空列表或停止 loading 后返回 | **通过**。四面板均有 `watch(() => props.kbId)`，kb 就绪后正常拉取；初始不再按默认 personal 库请求 |
| P2-5 坏 JSON 拖垮整页 | `draftCountsBySource` 单条 `json.Unmarshal` 失败改为 `continue` 并注明原因 | **通过**。仅跳过脏草稿，其他文章状态不受影响；DB 错误仍向上返回 |

复核结果：**无 P0、无残留 P1**。P2-4 未修；新增残余观察均为低风险。

## 问题分级

### P0

无。

### P1

**P1-1 卸载后轮询可能被在途请求重新拉起 — 已修复（第二轮复核通过）**

**状态：已修复（第二轮复核通过）**：`unmounted` 标记 + `syncPolling()` 首行短路 + `onBeforeUnmount` 先置位再 stopPolling。

- 文件：`static/frontend/src/views/admin/blog/BlogList.vue`
- 位置：`syncPolling()`（289 行）、`stopPolling()`（282 行）、`onBeforeUnmount`（550–552 行）、`loadList` 的 `finally → syncPolling()`（453 行）
- 复现路径：列表存在 `compiling` 行 → 4s 轮询发起 silent 请求 → 用户在该请求返回前离开页面 → `onBeforeUnmount` 清掉 interval（`pollTimer=null`，但 `pollStopped` 仍为 false）→ 请求返回，`finally` 调用 `syncPolling()` → 检测到仍有 compiling 行、`pollTimer` 为空 → 重新 `setInterval`
- 实际：组件卸载后最长仍会继续轮询 15 分钟，产生后台请求并持有组件闭包
- 期望：卸载后不再发起任何轮询（spec 2.2「组件卸载时清理定时器」）
- 建议（已按此修复）：`unmounted` 标记 + `syncPolling()` 首行短路

### P2

**P2-1 「进行中错误」降级实际不生效 — 已修复（复核通过）**

- 文件：`BlogList.vue` 330 行；`internal/controller/blog/controller.go` 751–753；`internal/utils/httpresp.go` 23–42
- 原问题：前端用 `/正在编译|无需重复编译|已完成编译/` 匹配 `res.msg`，但 `AdminIngestToWiki` 用 `utils.ErrorWithMsg(ctx, "触发知识库编译失败", err)` 返回，`msg` 字段是包装文案，底层 `该源正在编译中` 只进日志；因此永远匹配不到，会弹红色错误。
- 复核：已改为 `utils.ErrorWithMsg(ctx, err.Error(), err)`，前端可命中并降级为 info；见第二轮修复复核
- 可达性：当前 `CreateWikiSourceForArticle` 对同 hash 非 failed 源返回 `skipped=true` 并提前返回，正常点击很难走到该分支；属低概率路径
- 期望：按 spec 2.2 走「进行中」处理（刷新状态、不弹红错）
- 建议：后端把底层错误作为 msg 返回（或附带 errorCode），前端同时匹配包装文案

**P2-2 WikiAdmin 不监听后续 route.query 变化 — 已修复（复核通过）**

- 文件：`WikiAdmin.vue` 102–119
- 实际：同一路由内 query-only 跳转（浏览器前进/后退、已在 wiki 页时再次打开深链）不会更新 kb/tab/sourceId
- 期望：任何深链变化都应生效
- 说明：主流程（从 `/admin/blog` 点「去审核」）是不同路由，组件会重新挂载，不受影响
- 复核：已新增 `watch(() => route.query)` 并做值相同短路；见第二轮修复复核

**P2-3 DraftPanel 首屏按默认 kb 预取一次 — 已修复（复核通过，四个面板统一加 kb 守卫）**

- 文件：`DraftPanel.vue` 295（`onMounted(fetchList)`）+ `WikiAdmin.vue` 38（kb 未就绪传 null）
- 原问题：先请求默认 personal kb 的未筛选草稿，kb 就绪后再请求 blog+sourceId；序号守卫保证最终结果正确，但可能闪一次错误数据或错误 toast（若首个请求先失败返回）
- 复核：SourcePanel/DraftPanel/PagePanel/GraphPanel 均已在 `!kbId` 时短路，不再按默认库预取；见第二轮修复复核
- 建议：kbId 为空时跳过首次 fetch，或给 el-tab-pane 增加 lazy

**P2-4 编辑器 tooltip 包裹层留下空 gap — 未修复（保留）**

- 文件：`BlogEditor.vue` 17、903–906
- 实际：按钮 `v-if` 不满足时，空 `span.ingest-btn-wrap` 仍是 flex item，topbar 多约 8px 间距
- 建议：`v-if` 提到 tooltip 或 span 上

**P2-5 单条坏 source_refs 导致整页 ingest 降级 — 已修复（复核通过）**

- 文件：`internal/service/blog/ingest.go` 127–134
- 原问题：任一草稿 `source_refs` JSON 解析失败 → 返回错误 → `AdminList` 整页 `ingest=nil`，所有行显示「—」
- 复核：已改为跳过单条脏草稿；见第二轮修复复核
- 建议：跳过坏行并记日志，不影响其他文章

### 残余观察（不新增 P 级）

- `AdminIngestToWiki` 现在把 `err.Error()` 直接下发；仅管理员可见，但 DB 类错误可能出现技术性文案（如 `源不存在: record not found`），建议后续加错误码映射。
- query-only 修改 `sourceId` 时，`WikiAdmin` 的 route watcher 与 `DraftPanel` 的 props watcher 可能各触发一次 `listDrafts`；`fetchSeq` 保证结果正确，仅一次冗余请求。
- `GraphPanel` 在 `kbId` 置空时只停 loading、不清旧图；当前 UI 不会把已选库置空，属防御性小瑕疵。

## 第三轮管理员 UI 实机验收（2026-11-06，授权后）— PASS

环境：`5174` 重启并代理到 `8083` 最新后端；复用老板已登录会话（老板明确授权重启）。

| 检查项 | 结果 |
|---|---|
| 文章列表「知识库」列 | PASS：文章 8 显示「已入库」 |
| `pending_review` 状态 | PASS：临时草稿存在时显示「待审核 1 / 去审核 →」 |
| 「去审核」深链 | PASS：`/admin/wiki?kb=blog&tab=drafts&sourceId=6&articleId=8&articleTitle=...` |
| WikiAdmin 落点 | PASS：自动选中「博客知识库 · 公开」、草稿审核 Tab |
| 草稿筛选 | PASS：筛选条「仅看《Docker 部署 RabbitMQ…》本次汇入的草稿」，临时草稿可见 |
| 筛选态批量操作 | PASS：「全部确认」disabled |
| 清除筛选 | PASS：点「查看全部草稿」后筛选条消失、URL 去掉 sourceId、批量按钮恢复 |
| 移动端 375 | PASS：页面无横向溢出，状态标签 `white-space: nowrap` |
| 暗色 | PASS：切 dark 后卡片背景 `rgb(20,20,20)`（截图 `/tmp/admin-blog-dark.png`） |
| 数据清理 | PASS：临时草稿 `qa-ui-draft-test` 已删除 |

备注：
- 在**后台标签页**中，Vue `<transition mode="out-in">` 依赖 rAF，后台标签会被浏览器暂停，导致路由已变但旧组件停留；`activate_tab` 后正常。这是浏览器自动化环境现象，不是前台用户可复现的缺陷。
- 本轮临时草稿已清理；文章 8 恢复 `stored`。

## BLOCKED 项

无（第三轮授权后管理员 UI 已补验）。

## 可复用命令

```bash
cd /home/lemon/orca/workspaces/txing-ai/feat-blog
go build ./...
go test ./internal/service/blog/ -count=1
(cd static/frontend && pnpm build)

# 公开回归
curl -s -o /dev/null -w '%{http_code}\n' http://localhost:8083/dash/blog
curl -s -o /dev/null -w '%{http_code}\n' http://localhost:8083/dash/wiki
curl -s 'http://localhost:8083/api/blog/articles?page=1&pageSize=100' \
  | python3 -c "import sys,json;d=json.load(sys.stdin);print(d['data']['total'], any('ingest' in r for r in d['data']['records']))"
curl -s 'http://localhost:8083/api/wiki/pages?page=1&pageSize=100' \
  | python3 -c "import sys,json;d=json.load(sys.stdin);print(d['data']['total'])"

# 数据核对（只读）
mysql -h127.0.0.1 -uroot -p123456 txing_ai -e "SELECT id,kb_key,scenario,visibility FROM wiki_kbs;"
mysql -h127.0.0.1 -uroot -p123456 txing_ai -e "SELECT kb_id,status,COUNT(*) FROM wiki_pages GROUP BY kb_id,status;"
mysql -h127.0.0.1 -uroot -p123456 txing_ai -e "SELECT id,kb_id,status,content_hash FROM wiki_sources WHERE id=6;"
mysql -h127.0.0.1 -uroot -p123456 txing_ai -e "SELECT (SELECT SHA2(content_md,256) FROM blog_articles WHERE id=8)=(SELECT content_hash FROM wiki_sources WHERE id=6) AS hash_equal;"
mysql -h127.0.0.1 -uroot -p123456 txing_ai -e "SELECT COUNT(*) FROM wiki_pages WHERE kb_id=2 AND status='draft' AND delete_time IS NULL AND JSON_CONTAINS(source_refs, JSON_OBJECT('sourceId',6));"
```

## 证据路径

- 报告：`.claude/team/reports/blog-ingest-flow-qa.md`
- 博客公开页截图：`.claude/team/reports/evidence/blog-public-8083.png`
- 知识库公开页截图：`.claude/team/reports/evidence/wiki-public-8083.png`
