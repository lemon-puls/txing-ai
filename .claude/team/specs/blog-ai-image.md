# Spec：编辑器 AI 配图（Mermaid 示意图 + 生图插画）

> 状态：`done`（M0–M2 已完成并用 Mock 验收；真实生图模型待 Key，2026-11-12）
> 日期：2026-11-12
> 来源：老板需求「指定位置按上下文生成配图并插入；一次性为全文配图并插入合适位置」
> 前置决策（grilling 六轮）：图内允许文字；示意图走 Mermaid、插画走生图；模型能力纳入渠道体系；Mock 先行

---

## 1. 范围

- 后台编辑器专属；公开阅读端不改（Mermaid 阅读端原本即支持渲染）。
- 两类产物：**插画**（生图模型 → COS → Markdown 图片）与**示意图**（Mermaid 源码代码块）。
- 配额：插画每日 20 张/账号（管理员不限）、每篇最多 6 张；**Mermaid 不占任何配额、不限张数**（计划默认每小节最多 1 张）。
- 安全：按老板选择，不加二次关键词拦截，依赖模型自身安全策略；提示词层要求不生成真实人物/品牌/敏感内容。

## 2. 数据模型

- `model.capability`：`text`（默认）/ `image`；后台模型表单可切换，卡片显示「生图」标签。
- `channel.type` 新增图像类型：`mock-image`（本地占位）、`image-openai`（OpenAI 兼容 `/images/generations`，可接 Seedream / gpt-image-1）。
- `blog_articles.ai_image_style`：文章级配图风格（空=按正文主题映射）。
- 新表 `blog_ai_images`：文章/小节/类型/意图/prompt/mermaid/alt/模型/渠道/尺寸/cos_key/状态/操作者。
- 生图对象存 COS `blog/ai/{articleId}/`，沿用「存稳定 key、读取现签」。

## 3. 接口（管理端）

- `POST /api/admin/blog/ai/image/plan` `{articleId,title,contentMd,style,onlySection}` → `{items[],skipped[],style}`；文本模型输出严格 JSON，失败重试 1 次；已有图片/Mermaid 的小节跳过；锚点引文校验，失败回退小节首段并标记 `anchorFallback`。
- `POST /api/admin/blog/ai/image/generate`：`diagram` 只落库 Mermaid；`illustration` 走生图渠道 → COS → 记录；扣额仅按成功插画。
- `GET /api/admin/blog/ai/image/quota` → `{used,limit,unlimited,configured}`（前端据此隐藏入口）。
- `GET /api/admin/blog/ai/images?articleId=`、`POST /api/admin/blog/ai/images/:id/regenerate`。

## 4. 编辑器交互

- 顶栏「AI 配图」→ 右侧面板：风格（默认主题映射）、额度、全文计划 / 「只配这一节」、计划列表（类型徽标、意图、可编辑 prompt/Mermaid、锚点说明、勾选）、批量顺序生成与停止。
- 示意图：`mermaid.parse` 校验通过才允许生成/插入；支持「预览示意图」渲染；非法源码条目标红且不插入。
- 插画：`![alt](url)`；示意图：` ```mermaid ` 代码块；插入点按「小节标题 + 引文段落之后」，失效回退小节首段。
- 重新生成默认替换正文旧图（记录与对象保留）；未配置生图模型时入口隐藏。

## 5. 验收（Mock 阶段）

| # | 标准 | 结果 |
|---|---|---|
| 1 | 后台模型可标记 image，卡片显示「生图」 | PASS（mock-image，编辑弹窗「生图」选中） |
| 2 | 未配置时编辑器入口隐藏 | PASS（禁用 mock 渠道后按钮消失，恢复后出现） |
| 3 | 计划生成：跳过已有图小节、锚点正确 | PASS（4 项计划，跳过「最小方案」，锚点均为段落之后） |
| 4 | 插画生成并插入正确位置 | PASS（Mock SVG 写入 COS，图片插到首段后，第 6 行） |
| 5 | 示意图生成/校验/插入 | PASS（有效 Mermaid 渲染预览并插入；`not a diagram {{{` 被拦截、正文不变） |
| 6 | 重新生成并替换 | PASS（正文 URL 被替换，旧 URL 消失） |
| 7 | 风格持久化 | PASS（`ai_image_style` 经自动保存落库，测试后已清空） |
| 8 | 额度与管理端 UI | PASS（管理员不限、configured=true；390 与暗色面板正常） |
| 9 | 构建 | PASS：`go build`、`pnpm build` 33.92s |

## 6. 变更记录

| 日期 | 变更 |
|---|---|
| 2026-11-12 | 完成 M0 基础设施（capability/图像渠道/Mock 与 OpenAI 兼容适配器/记录表/配额/后台模型能力）；M1 单张与 M2 全文计划（含 Mermaid 校验预览、锚点插入、替换、风格持久化）；Mock 全链路验收。 |

## 7. 风险与待办

1. **真实生图待模型开通**：已拿到方舟 API Key，`/api/v3/models` 可见 `doubao-seedream-5-5-261028`、`-5-0-flash-260915`、`-4-5-251128` 等生图模型，但调用返回 `ModelNotOpen`（账号 2105794776 未开通）。已在开发库预建 `doubao-seedream-5-0-flash-260915` 模型与「火山方舟 Seedream」渠道（`status=0` 停用，secret 仅存库），开通后启用即可做真实验收（尺寸、response_format、文字正确率需按实际返回微调）。
2. **CDN 证书已续期**：`static.ai.txing.vip` 新证书有效期至 2027-02-10，实测 COS 封面恢复加载（naturalWidth>0）。
3. 开发库遗留 `mock-image` 模型与「Mock 生图渠道」，上线前应停用或删除。
4. 计划 JSON 依赖文本模型稳定性；已做重试 1 次与字段校验。
