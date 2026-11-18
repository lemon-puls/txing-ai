---
name: blog-qa
description: 博客验收经验包。做构建、API 冒烟、浏览器回归、数据清理与报告时使用。
---

# 博客 QA 经验包

## 快速冒烟

```bash
go build ./... && (cd static/frontend && pnpm build)
go test ./internal/service/blog/ -count=1
curl -s localhost:<port>/api/blog/articles
curl -s localhost:<port>/api/wiki/pages     # 只应返回公开库
```

## 必测
- 截断文本有 title：抽查所有 `text-overflow: ellipsis` / `line-clamp` 的动态文本元素，`title` 非空；重点：编辑器系列排序、文章卡片标题、版本历史、图片库、看板排行。

- 私密文章：列表/详情/sitemap/RSS/搜索均不可见
- 密码文章：无令牌 403，错误密码拒绝，正确密码可读
- 多知识库：personal 不可公开；blog 公开；draft 不可见
- 重复编译：ingested 源再次触发报错；同 slug 草稿唯一
- AI：SSE start/content/end；限流；引用链接可点

## 知识库汇入流转（ingest）验收

### 先确认环境归属

- 查端口归属：`ps aux | grep -E "txing|vite"`；不同 worktree 的 517x/808x 会互相代理到旧后端。
- 管理端 UI 验收必须有真实授权登录态；**不要借用浏览器已有 token 或其他会话的凭据**。做不到就明确写 BLOCKED，不要伪造通过。
- 后端 `go:embed frontend/dist/*`：运行中的二进制不会因 `pnpm build` 更新。判断“当前服务是否含新前端”：
  1. `curl -s /dash/wiki | grep -oE '/dash/assets/[^"]+\.js'`
  2. 请求该 asset，`grep` 关键新代码（如 `sourceId`）；404 或缺失说明二进制是旧的。

### 状态机数据核对（只读）

```bash
# 库隔离
mysql -h127.0.0.1 -uroot -p123456 txing_ai -e "SELECT id,kb_key,scenario,visibility FROM wiki_kbs;"
# blog 库发布页数（应等于公开 /wiki 卡片数）
mysql -h127.0.0.1 -uroot -p123456 txing_ai -e "SELECT kb_id,status,COUNT(*) FROM wiki_pages GROUP BY kb_id,status;"
# 某篇文章最新 source
mysql -h127.0.0.1 -uroot -p123456 txing_ai -e "SELECT id,kb_id,source_type,source_ref_id,status,content_hash FROM wiki_sources WHERE source_type='blog' AND source_ref_id=<id> ORDER BY id DESC;"
# contentChanged：文章正文 sha256 与 source hash 是否一致
mysql -h127.0.0.1 -uroot -p123456 txing_ai -e "SELECT (SELECT SHA2(content_md,256) FROM blog_articles WHERE id=<id>)=(SELECT content_hash FROM wiki_sources WHERE id=<sid>) AS hash_equal;"
# sourceId 过滤语义 + 草稿数（注意软删）
mysql -h127.0.0.1 -uroot -p123456 txing_ai -e "SELECT COUNT(*) FROM wiki_pages WHERE kb_id=<kb> AND status='draft' AND delete_time IS NULL AND JSON_CONTAINS(source_refs, JSON_OBJECT('sourceId',<sid>));"
```

坑：

- **软删草稿必须加 `delete_time IS NULL`**。GORM `BaseModel.DeleteTime` 会自动过滤，手写 SQL 不加会把已软删草稿算进 `draftCount`，与 API 结果对不上。
- `JSON_CONTAINS(source_refs, JSON_OBJECT('sourceId', ?))` 在当前 MySQL 可用；验证时可对已发布行跑一次，返回 1 即语义正确。
- 同一 slug 的草稿与已发布页可并存；公开详情会返回已发布版，不能拿“按 slug 能查到”误判草稿泄露。

### 前端审查重点（无登录态时主要手段）

- 7 态映射与操作资格：`not_ingested/not_eligible/compiling/failed/pending_review/outdated/stored`；只有 `eligible` 才能汇入/重试/重新汇入，`pending_review` 的「去审核」不受资格限制。
- 轮询：4s、15 分钟上限、手动刷新、**卸载清理**。重点看 `onBeforeUnmount` 后是否还有在途请求的 `finally` 重新拉起 `setInterval`（本轮发现的 P1）。
- 「进行中错误」降级：前端正则匹配的是 `res.msg`；Go 端 `utils.ErrorWithMsg(ctx, "包装文案", err)` 只把包装文案放进 `msg`，底层 error 只进日志。看到前端匹配 `正在编译` 之类，必须核对 controller 的 msg 来源。
- 深链：`/admin/wiki?kb=blog&tab=drafts&sourceId=<id>&articleTitle=<title>`；检查 query 解析、无效 kb 回退、切库/切 Tab 清筛选、kb 就绪后再传 sourceId、刷新后保持。
- 草稿面板：筛选条、筛选空态、筛选态禁用「全部确认」、`fetchSeq` 请求序号守卫。
- 首屏竞态：el-tab-pane 非 lazy 时，DraftPanel 会在 kb 就绪前先按默认库拉一次；序号守卫能纠正最终结果，但可能闪错误数据。

### 浏览器截图坑

- 后台 tab 直接 `capture_screenshot` 可能 60s 超时；先 `activate_tab(current_tab())` + `wait_for_load()` 再截。
- 用 `Page.addScriptToEvaluateOnNewDocument` 注入 error/unhandledrejection 探针，导航后读 `window.__errs` 检查运行时错误。
- 只访问公开页时可用 `http://<host>:<port>/dash/blog`、`/dash/wiki`。

### 公开隔离检查

```bash
curl -s 'http://host:port/api/blog/articles?page=1&pageSize=100' \
  | python3 -c "import sys,json;d=json.load(sys.stdin);print(d['data']['total'], any('ingest' in r for r in d['data']['records']))"
curl -s 'http://host:port/api/wiki/pages?page=1&pageSize=100' \
  | python3 -c "import sys,json;d=json.load(sys.stdin);print(d['data']['total'], any('status' in x for x in d['data']['list']))"
```

## 浏览器

优先 gstack `/browse`；本环境可用 browser-use（CDP `127.0.0.1:9223`）。桌面 1440、移动 390、亮/暗色；控制台无 error。

## 清理

删除测试文章/源/草稿/页面/日志；清 `blog_autosave:*`；不要动真实内容。

## 报告

`.claude/team/reports/<slug>-qa.md`，结论 + 步骤 + 证据 + P0/P1/P2。无登录态的管理端项写 BLOCKED，不写 PASS。

### 热点功能验收
- mock 验收：后台设置 provider=内置模拟数据 → 「立即生成今日」→ 运行记录 success、条目 4 条、文章 `hotspot-<date>` 发布；前台 `/hotspot` 两个 Tab 与领域 chips 正常；详情跳转锚点存在且滚动到位；文章有「AI 生成」标签、`X-Robots-Tag: noindex`。
- 分发边界：博客列表/精选/推荐/标签/系列/归档、RSS、sitemap 均不出现 `hotspot-*`；`GET /api/blog/articles/<slug>` 响应头含 `X-Robots-Tag`。
- 翻页：`limit=1` 逐页拉取，确认同日多条不丢；运行中第二次触发应返回「已有热点采集任务在运行」。
- 清理：`DELETE FROM blog_hotspot_items; DELETE FROM blog_hotspot_runs; DELETE FROM blog_articles WHERE slug LIKE 'hotspot-%';`（软删除行占唯一索引，测试清理用 Unscoped/硬删）。

### 流式/拖拽验收
- 流式：在页面内用 rAF 记录最后一个 assistant 气泡的 innerText 长度，正常应出现几十个递增档位；只有 1→全文 说明响应式或渲染批处理有问题。
- 拖拽：pointermove 过程中读 drawer inline width 应连续变化；pointerup 后宽度与 localStorage 一致；移动端无手柄、宽度 100%。
- 前端改动后若验证 `/dash`（go:embed 构建产物），必须 `pnpm build` → `go build` → 重启，否则仍是旧前端。

### 对话生图验收（2026-11-18）
- **必须把 Chrome 窗口置前**：Vite + contenteditable 的输入同步走 `requestAnimationFrame`，后台标签页 `document.visibilityState=hidden` 时 rAF 不触发，输入框有字但 Vue `messageInput` 仍为空，按钮一直 disabled。用 Windows `WScript.Shell.AppActivate(<chrome pid>)` 激活后确认 `visibilityState=visible` 再操作。
- 截图是 1.25× 物理像素（1250 CSS → 1563 PNG），坐标点击一律用 `getBoundingClientRect()` 的 CSS 坐标，不要按截图估。
- 真实生图用 WS 脚本（Node 22 原生 WebSocket）最稳：`/api/chat/ws?Authorization=Bearer <jwt>&id=-1`，发 `{type:'image',content,model,imageRatio}`；依次断言 `generating` → `completed`（约 9–10s）→ `end`，并下载图片用 `file` 验证 1024×1024 / 1152×864 / 1536×864 / 864×1536。
- 续流：生成 2s 后关闭 WS，重新连接同一会话发 `{type:'resume'}`，应收到 `active=true,imageStatus=generating` 的快照，随后 completed。
- 停止：发 `{type:'stop'}` 后应收到 `imageStatus=failed,content=已停止生成`，且会话详情不新增 assistant 消息。
- 额度：普通用户 token（role=0）调用 `/api/chat/image/quota` 应为 3；没有 redis-cli 时用 Python 裸 RESP 连 Redis（AUTH/SELECT db）写 `message_limit:user:<uid>:image:<date>`，验证第 4 次被拒后 `DEL` 恢复。
- 清理：删除测试 `conversation` 行后，从 `message` JSON 提取 `generated_images[].key`，用临时 Go 程序（`utils.NewCOSClient(global.LoadConfig().CosConfig)`）批量 `DeleteObject`；最后 `ListObjects("chat/images/")` 断言 count=0。临时程序用完即删，别提交。
- 隐藏标签页截图会残留 CSS transition 的旧气泡（`.message-leave-active`），且 `loading="lazy"` 图片不加载；截图前移除 leave 元素、把图片改 eager 并重新赋 src，断言 `naturalWidth>0` 再截。
- 用 DOM 合成点击打开的 EP popover，原生 ESC/外部点击常常不收起；验证收起状态用组件 `v-model` ref 或 `getComputedStyle(popover).display`。
- 主题切换后隐藏标签页可能出现局部图层不重绘（如侧栏仍亮、主区已暗）：先读 `--ui-*` 计算值确认，再用 `Page.captureScreenshot(fromSurface=False)` 或切换 viewport 强制重绘再截图。
- 单色重构的暗色检查点：`--ui-canvas/--ui-panel/--ui-ink/--ui-cta`；主操作应为白底黑字（暗色）/黑底白字（亮色），侧栏与输入框不应残留亮色面板。
