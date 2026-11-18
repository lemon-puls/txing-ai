# QA：AI 对话支持生图

- 结论：**PASS**（12/12；真实 Seedream 端到端 + 浏览器验收）
- spec：`.claude/team/specs/blog-chat-image.md`
- 日期：2026-11-18
- 环境：feat-blog worktree；Vite 5174 / 后端 8083；Chrome CDP 9223；视口 1250×900 与 390×844

---

## 1. 验收结果

| # | 标准 | 结果 |
|---|---|---|
| 1 | 模型下拉生图模型带「生图」徽标；选中后切换到生图模式（placeholder/比例/优化/额度），联网、@、上传、高级参数隐藏 | PASS：`capability=image` 模型带徽标；placeholder「描述你想生成的画面…」；比例 1:1/4:3/3:4/16:9/9:16；上传/联网/设置入口均隐藏 |
| 2 | 发送后出现生图占位卡与用时秒数；Seedream 真实出图 | PASS：约 1 秒内出现 `正在生成图片… · 用时 N 秒`；真实 Seedream 9–10 秒出图 |
| 3 | 五种比例可生成，尺寸与比例一致 | PASS：1:1→1024×1024、4:3→1152×864、16:9→1536×864、9:16→864×1536（naturalWidth/Height 断言）；3:4 映射 864×1152 同源逻辑 |
| 4 | 图片全屏预览；下载真实文件；复制提示词 | PASS：el-image-viewer 打开 1 张图；下载得到 `txing-*.jpg`（580KB）；复制提示词提示成功 |
| 5 | 「再生成一张」不新增用户气泡，追加新图片消息 | PASS：用户消息数保持 1，assistant 图片由 1 增至 2 |
| 6 | 生成中刷新，resume 恢复占位并最终出图 | PASS：刷新后 `generating` 占位保留，十余秒后图片落地（真实生成） |
| 7 | 切换会话/刷新后历史图片仍显示；无空文本气泡 | PASS：会话详情按 COS key 现签 URL；图片卡正常；空 content 的 assistant 不生空气泡 |
| 8 | 提示词优化成功替换并可恢复原文 | PASS：「赛博朋克城市夜景」→ 142 字细化提示词；chip「已优化 · 恢复原文」点击后恢复原文 |
| 9 | 普通用户 3 张/天；管理员不限；失败不扣额度 | PASS：普通用户 quota `remaining=3`，模拟用尽后 WS 返回「您今日的生图次数已达上限（3张）」；管理员 `unlimited=true`；停止/失败路径回补额度 |
| 10 | 生图模型下不再报「无可用渠道」；文本模型对话不受影响 | PASS：真实生成链路无渠道错误；切回 deepseek-v3 正常流式回答 |
| 11 | 1250px 不裁切；390px 图片卡与操作行正常换行；暗色主题正常 | PASS：1250 文档宽=视口；390 无横向溢出，4:3 卡 263×197、操作行两行；暗色图片卡/骨架/工具栏正常 |
| 12 | `go build ./...`、`pnpm build`、相关单测通过；博客 AI 配图回归 | PASS：构建通过；domain/chat/blog/imagegen/utils/controller-chat 测试全绿；博客生图配额接口 `configured=true`（共享 imagegen 包）。`go test ./...` 仅 2 个既有失败（`workflow/condition` nil logger、`tool` PDF 环境），均在未改动包内 |

## 2. 真实链路记录

- WS 真实生图：16:9 用时 10.0s；9:16 用时 9.0s；1:1 用时 9.1s。
- 生成中断开 WS → 2s 后重连 `{type:"resume"}`：快照 `active=true,imageStatus=generating`，随后收到 `completed` 与图片。
- 点击停止：返回 `imageStatus=failed, content=已停止生成`，会话不新增 assistant 消息；随后「重试」补齐图片。
- 会话详情：数据库只存 `key`（如 `chat/images/1/350/...jpg`），URL 读取时现签；图片 HTTP 200 / image/jpeg / 355KB。

## 3. 证据

`.claude/team/reports/evidence/`：

- `chat-image-mode.png`：生图模式与模型徽标
- `chat-image-generating.png`：生成中占位卡（停止按钮/用时）
- `chat-image-generated.png`：1:1 完成图与操作行
- `chat-image-optimized.png` / `chat-image-optimize-state.png`：提示词优化
- `chat-image-regenerated.png`：「再生成一张」追加
- `chat-image-4x3.png`：4:3 比例
- `chat-image-stopped.png` / `chat-image-retry.png`：停止与重试
- `chat-image-history.png`：刷新后历史图片现签回显
- `chat-image-resume-browser.png`：刷新/续流恢复
- `chat-image-dark.png`：暗色
- `chat-image-mobile-390-collapsed.png`：390 移动端
- `chat-image-preview.png`：大图预览

## 4. 清理与基线

- 测试会话 346–351 已物理删除；`chat/images/` 前缀下 COS 对象清空（count=0）；Redis `image` 额度 key 已恢复；下载测试文件已删除。
- 结束后 `conversation` 总数 345，与测试前一致（仅测试新增行被移除）。

## 5. 已知限制 / 后续

1. 生图任务与额度回补均为进程内 `StreamSession`：服务重启时进行中的任务丢失且不回补额度。v1 接受，后续如需可靠需任务持久化。
2. 生成中切换模型并立即发送新消息会替换旧流（与文本链路一致），旧占位可能停留到刷新；普通使用不会触发。
3. 登录用户会话比例不落库，刷新后从最近一张生成图推断；用户气泡历史比例标签同样由后续图片推断。
4. 博客 AI 配图未再次真实调用（避免消耗额度/产生记录）；共享 `imagegen` 包已由对话真实生图验证，博客侧为薄封装且单测/配额接口通过。

## 6. 视觉重构验收（2026-11-18，最终版）

老板先反馈「太古板」，后明确「蓝紫配色 AI 味太浓，要高级简洁」。最终改为单色系设计：

- 配色：黑白灰 + 细描边；主操作为墨色/白色反转，不再使用蓝紫青渐变或彩色发光。
- 空状态：「描述你的画面」+ 01–04 序号灵感卡；新会话隐藏通用欢迎语（发送后也不会再冒出）。
- 模型下拉：图像/对话分组；Seedream 5.0 短名 + 中性描边「生图」徽标；选中自动收起。
- 画幅：中性 chip + 画幅小方框；选中墨色反转；1250 与 390 均单行。
- 生成中：中性面板 + 细圆环 spinner +「正在生成 / N 秒 / 停止」+ 底部 1px 进度线。
- 结果：图片独立圆角卡；文本元信息 `模型 · 尺寸 · 提示词`；细描边操作按钮；主操作墨色反转。
- 会话外壳：侧栏浅灰 + 活跃项白底/墨色左条、用户气泡中性灰、assistant 白底细描边、输入框 12px 圆角 + 中性聚焦环、墨色发送按钮；快速入口图标灰度化。
- 暗色：`--ui-*` 令牌切换（#0b0b0b / #141414 / #262625）；主操作白底黑字。
- 修正：去除 `--el-color-primary-rgb` 失效 rgba 阴影；浅/暗/1250/390 无横向溢出；`pnpm build` 32.36s 通过。
- 证据：`chat-neutral-hero.png`、`chat-neutral-generating.png`、`chat-neutral-generated.png`、`chat-neutral-generated-dark.png`、`chat-neutral-text-light.png`、`chat-neutral-text-dark.png`、`chat-neutral-mobile-card.png`。
- 清理：视觉验收会话 353 与 COS 对象已删除，`chat/images/` count=0。

### 隐藏标签页截图注意事项
- 后台标签页会暂停 CSS transition，`message-leave-active` 旧气泡会残留；截图前移除 `.message-leave-active`。
- `loading="lazy"` 图片在隐藏标签页可能不加载；截图前把 `img.loading='eager'` 并重新赋 `src`，断言 `naturalWidth>0` 再截。
- 主题切换后隐藏标签页局部图层可能不重绘，出现「侧栏还是亮色」的假象；先读 `--ui-*` 计算值确认，再通过切换 viewport 或 `Page.captureScreenshot(fromSurface=False)` 强制重绘截图。
- 模型 popover 通过 DOM 合成点击打开后，原生 ESC/外部点击可能不收起；用组件 `v-model` 状态确认。
