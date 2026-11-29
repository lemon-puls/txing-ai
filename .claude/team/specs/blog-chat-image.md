# 对话生图（/chat 图片生成模式）

> 状态：`done`（2026-11-18；真实 Seedream 端到端 + 浏览器验收，QA 报告 `.claude/team/reports/blog-chat-image-qa.md`）
> 来源：老板需求「AI 对话支持生图，交互与设计参考当前主流平台」
> 已确认决策：模型选择器内置生图模型；首版=文生图+比例选择+提示词智能优化；独立生图日额度（普通用户 3 张/天，管理员不限）

---

## 1. 背景 / 用户问题

- 后台已有 `capability=image` 模型与 `image-openai` 渠道（Seedream 5.0 Flash 真实可用），博客编辑器 AI 配图已跑通「生图 → COS → 现签 URL」。
- 用户端 `/chat` 模型下拉里已经能看到生图模型，但选中后发消息仍走文本链路，报「无可用渠道」，体验断裂。
- 目标：在现有聊天页内提供主流平台（豆包 / ChatGPT / 即梦）式的生图体验：选生图模型 → 写描述 → 选比例 → 出图 → 预览/下载/再生成，历史会话可回看。

## 2. 方案（交互细节）

### 2.1 入口与模式切换

- 模型下拉保持单一列表；`capability=image` 的模型项在名称右侧显示「生图」徽标，当前模型 chip 同样显示徽标。
- 选中生图模型即进入生图模式（由 `currentModel.capability === 'image'` 驱动，不新增开关）：
  - 输入框 placeholder：「描述你想生成的画面，越具体越好…」
  - 输入区工具栏显示比例分段选择：`1:1`（默认）/ `4:3` / `3:4` / `16:9` / `9:16`
  - 显示「✨ 优化提示词」按钮与今日剩余额度（`今日剩余 3 张` / `管理员不限`）
  - 隐藏：联网搜索、@ 应用、文件/图片上传、拖拽上传、高级参数入口（文本模型参数对生图无意义）
- 切回文本模型时恢复原有输入区。

### 2.2 发送与生成

1. 用户发送 → 用户气泡显示提示词 + 比例小标签（如 `16:9`）。
2. 后端立即回 `imageStatus=generating`；前端展示生图占位卡：骨架微光 +「正在生成图片…」+ 已用时秒数 + 可点「停止生成」。
3. 成功后占位卡替换为图片：圆角、等比 contain、点击打开大图预览（复用现有 el-image-viewer）。
4. 图片下方操作行：`查看大图` / `下载` / `再生成一张` / `复制提示词`。
5. 失败：卡片内展示友好错误文案 + `重试`（保留提示词与比例）。
6. 「再生成一张」：不新增用户气泡，直接再生成一张，作为新的 assistant 图片消息追加。
7. 「下载」：fetch 图片 → blob → `<a download="txing-<时间戳>.<ext>">` 保存；失败回退新窗口打开。
8. 刷新/切换会话时若生成仍在进行：复用现有 resume 机制恢复 `generating` 状态；已完成的图片从会话详情回显。

### 2.3 提示词智能优化

- 生图模式下输入区显示「✨ 优化提示词」按钮；输入为空或生成中禁用。
- 点击 → `POST /api/chat/image/optimize`，按钮 loading；成功后用优化结果替换输入框内容，并在输入框上方显示小 chip「已优化 · 恢复原文」，点击恢复原提示词；用户可继续编辑。
- 失败：ElMessage 提示，原输入不变。
- 优化不计入生图额度；输入超过 1000 字时前端截断后再提交。

### 2.4 比例 → 服务端尺寸

| 比例 | size |
|---|---|
| 1:1 | 1024x1024 |
| 4:3 | 1152x864 |
| 3:4 | 864x1152 |
| 16:9 | 1536x864 |
| 9:16 | 864x1536 |

服务端只接受上表比例；非法值回退 `1:1`。比例不进入提示词正文，仅作为 `size` 参数。

## 3. 数据 / API 变更

### 3.1 数据模型（只改 JSON 结构，不新增表/列）

`internal/global/types.go`：

```go
type GeneratedImage struct {
    Key    string `json:"key,omitempty"`    // COS 对象 key（持久化用）
    URL    string `json:"url,omitempty"`    // 现签 URL（仅响应/回显，落库前清空）
    Prompt string `json:"prompt,omitempty"` // 实际使用的提示词
    Ratio  string `json:"ratio,omitempty"`  // 1:1/4:3/3:4/16:9/9:16
    Size   string `json:"size,omitempty"`   // 1024x1024 等
    Model  string `json:"model,omitempty"`  // 实际生图模型名
}

// Message 增加
GeneratedImages []GeneratedImage `json:"generated_images,omitempty"`
```

- assistant 消息保存 `GeneratedImages`（`URL` 清空，只留 `Key`）；`Content` 为空。
- 会话详情读取时用 `Key` 现签出 `URL` 返回；`images` 字段保持原语义（用户上传图）。

### 3.2 WebSocket 协议（`/api/chat/ws`）

请求新增类型 `image`（`global.MessageTypeImage = "image"`）：

```json
{
  "type": "image",
  "content": "赛博朋克城市夜景",
  "model": "doubao-seedream-5-0-flash-260915",
  "imageRatio": "16:9",
  "regenerate": false
}
```

- `regenerate=true` 时不新增用户消息、不改会话名，仅追加 assistant 结果。
- 服务端必须校验 `model` 的 `capability=image`；非生图模型返回错误提示。

响应新增字段（`dto.WsMessageResponse`）：

```go
Images      []global.GeneratedImage `json:"images,omitempty"`       // 生图结果
ImageStatus string                  `json:"imageStatus,omitempty"` // generating/completed/failed
```

时序：
1. `{conversationId, imageStatus:"generating"}`（end=false）
2. 成功：`{conversationId, images:[...], imageStatus:"completed", end=true}`（`content` 为空）
3. 失败：`{conversationId, imageStatus:"failed", content:"友好错误", end=true}`
4. 停止：`{conversationId, imageStatus:"failed", content:"已停止生成", end=true}`

复用 `StreamSession`：新增通用 producer，生图任务同样支持 resume 快照与 stop。

### 3.3 HTTP 接口（`internal/controller/chat`）

- `GET /api/chat/image/quota`（登录）
  → `{used, remaining, limit, unlimited, configured}`；普通用户 limit=3，管理员 unlimited=true。
- `POST /api/chat/image/optimize`（登录）
  请求 `{prompt, ratio}`；响应 `{prompt}`（80–160 字中文提示词，失败返回错误）。
  使用默认文本模型（`model.capability='text' AND default=1`，按 id 兜底）经 `workflow.ExecuteLLM`。

### 3.4 额度

- `internal/utils/message_limit.go` 新增 `BusinessTypeImage = "image"`，`BusinessUseLimits[BusinessTypeImage] = 3`。
- 生成前 `CheckAndIncrement(BusinessTypeImage)`；生成失败/用户停止时 `Refund` 回补（新增方法，管理员 noop，计数 >0 才减）。
- 提示词优化不占额度。

## 4. 非目标

- 参考图 / 垫图 / 图生图（v2）
- 一次多张、四宫格
- 局部重绘、扩图、去背景
- 生图历史独立图库
- 视频生成
- 普通文本对话自动判断调用生图（不做工具化）

## 5. 关键决策（已确认）

| 项 | 决策 |
|---|---|
| 入口 | 模型选择器内置「生图」模型 |
| 首版能力 | 文生图 + 比例选择 + 提示词智能优化 |
| 额度 | 独立 `image` 业务类型，普通用户 3 张/天，管理员不限 |
| 存储 | COS `chat/images/{userId}/{conversationId}/`，存 key、读取现签 |
| 再生成 | 追加新 assistant 消息，不重复用户气泡 |

## 6. 验收标准

| # | 标准 |
|---|---|
| 1 | 模型下拉中生图模型带「生图」徽标；选中后输入区切换为生图模式（placeholder/比例/优化/额度），联网、@、上传入口隐藏 |
| 2 | 发送提示词后 1 秒内出现生图占位卡与用时秒数；Seedream 真实出图后图片正常显示 |
| 3 | 五种比例均可生成，返回图片尺寸与比例一致（通过 COS 元信息/图片 naturalWidth 断言至少 1:1 与 16:9） |
| 4 | 图片点击可全屏预览；下载得到真实图片文件；复制提示词成功 |
| 5 | 「再生成一张」不新增用户气泡，追加一张新图片消息 |
| 6 | 生成中刷新页面，resume 恢复占位状态并最终出图（或完成后详情回显） |
| 7 | 切换会话再切回，历史图片仍可显示（key 现签）；会话列表/详情无空文本气泡 |
| 8 | 提示词优化：按钮出现、成功后替换输入并可「恢复原文」；失败不破坏原输入 |
| 9 | 普通用户第 4 次生图被拦截（HTTP/WS 错误文案）；管理员不限；失败不扣额度 |
| 10 | 生图模型下发送不再报「无可用渠道」；切回文本模型对话功能不受影响 |
| 11 | 视口 1250px 无裁切；390px 移动端图片卡片与操作行正常换行；暗色主题正常 |
| 12 | `go build ./...`、`pnpm build` 通过；博客 AI 配图回归正常（共用 imagegen 包） |

## 7. 实现文件地图

后端：
- 新增 `internal/service/imagegen/imagegen.go`（从 `blog/imagegen.go` 抽取 provider 解析/生成/mock/字节探测；博客改为调用）
- 新增 `internal/service/chat/image.go`（生图 producer、HTTP 优化/额度逻辑）
- 修改 `internal/utils/buffer.go`、`internal/utils/message_limit.go`、`internal/global/types.go`、`internal/global/constant.go`
- 修改 `internal/agent/../session.go`（通用 producer、快照/终态带 images）
- 修改 `internal/dto/chat.go`、`internal/vo/conversation.go`、`internal/controller/chat/controller.go`、`route.go`、`internal/domain/conversation.go`（保存生图消息）

前端：
- `static/frontend/src/views/chat/index.vue`（模式、比例、优化、占位卡、图片卡、操作）
- `static/frontend/src/utils/websocket/worker.js`、`types.js`（透传 images/imageStatus）
- 相关样式与移动端/暗色适配

## 8. Open Questions

1. 生成失败时是否保留失败卡片以便一键重试 —— 按 spec 保留。
2. 提示词优化是否自动执行 —— 首版手动按钮，避免改变用户原意。

## 9. 实现记录（2026-11-18）

- 共享生图包 `internal/service/imagegen`；博客 `GenerateImage`/`resolveImageProvider` 改为薄封装，行为不变。
- `StreamSession` 抽出通用 producer：`imageMode` 终态补 `imageStatus`，快照/增量/终态都带 `images`；生图成功不会被默认错误文案覆盖；stop/resume 复用现有机制。
- `HandleImageChat`：模型能力校验 → 保存用户消息 → `image` 额度检查（3/天）→ provider 解析 → 生成 2 次重试 → COS → 现签 → completed；失败/停止回补额度；`regenerate=true` 不新增用户消息。
- 默认文本模型兜底：提示词优化会跳过「default 但渠道映射不可用」的模型（如 deepseek-r1 仅配置 enableWeb 条件），按 default/id 顺序取第一个可解析渠道的文本模型。
- 生图会话切回文本模型：`GetChatMessages` 把 `GeneratedImages` 转为「（AI 根据「…」生成了一张图片）」文本占位，只影响发送副本。
- 前端：生图模式由 `currentModel.capability` 驱动；占位卡/图片卡共用比例盒避免布局跳动；`worker.js` 透传 `images/imageStatus` 到 stream/chat/resume；首次消息从 `tmp-*` 切换到真实会话 ID 时迁移 typing/streaming/loading 状态；刷新后从最近生成图恢复比例。
- 偏差：失败/停止的生图消息不落库（只保留 UI 卡片），符合“完成后保存”的字面约定；比例未写入用户消息持久化字段，历史标签从后续图片推断。

## 10. 视觉升级（2026-11-18）

老板反馈「样式上需要全面美化，现在太古板了」。在不改交互契约的前提下重做视觉：

- 设计语言：蓝→紫→青渐变（`$ai-gradient`）+ 玻璃质感 + 轻量微动效；所有颜色尽量由 `var(--el-color-primary)` 经 `color-mix` 派生，避免破坏主题色。
- 生图空状态：新增「把想象变成画面」Hero 与 4 张灵感卡（霓虹都市 / 治愈插画 / 电影风景 / 极简海报），点击填入提示词；新会话隐藏通用欢迎语。
- 模型下拉：分「图像生成 / 对话模型」两组；生图模型显示友好短名（Seedream 5.0 / Mock 生图）与渐变「生图」徽标；选中后自动收起。
- 比例控件：Element Plus segmented 换成带画幅小方框的 `ratio-chip`，选中渐变；≤430px 收紧尺寸保证 5 个比例一行。
- 生成中：渐变底 + 极光 blob + 发光魔杖 + “正在绘制”跳动点 + 用时胶囊 + 停止胶囊。
- 生成结果：去掉外层 assistant 气泡，图片成为独立圆角卡；hover 出现「查看大图」玻璃按钮与比例角标；图片加载完成淡入；元信息行显示模型/尺寸/提示词；操作改为胶囊按钮，「再生成一张」渐变主操作。
- 整个会话外壳同步升级：侧栏渐变/活跃项左侧渐变条、用户气泡渐变、assistant 气泡柔和描边、输入框 18px 圆角 + 聚焦光晕 + 渐变发送按钮；修正 `--el-color-primary-rgb` 的失效 rgba 阴影（改 color-mix）。
- 暗色：图片卡/工具栏/气泡/侧栏均有独立暗色表面与主色微光；`prefers-reduced-motion` 与后台标签页暂停动画。
- 验收：光/暗/1250/390 截图；模型选中自动收起；无横向溢出；`pnpm build` / `go build` 通过。证据 `chat-image-redesign-*.png`、`chat-shell-*.png`。
