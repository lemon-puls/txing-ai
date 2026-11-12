# QA：编辑器 AI 配图（Mock 阶段）

- 结论：**PASS**（9/9，无 P0–P2；真实生图待 Key）
- spec：`.claude/team/specs/blog-ai-image.md`
- 日期：2026-11-12
- 方式：API 实测 + 浏览器验收（CDP 9223 / 5174）

---

## 1. 基础设施

- 新增 `model.capability` 与图像渠道类型；后台模型卡片 `mock-image` 显示「生图」标签，编辑弹窗能力单选为「生图」。
- 数据库迁移：`blog_articles.ai_image_style`、`blog_ai_images` 均存在。
- 生图适配器：`mock-image`（SVG 占位）、`image-openai`（OpenAI 兼容）已实现；Mock 渠道下生成 → COS `blog/ai/...` → 现签 URL。

## 2. 计划

- 接口 `/ai/image/plan`：约 6 秒返回 4 项（3 插画 + 1 示意图），跳过已有图片的小节（「最小方案」）。
- 锚点均为「某段原文之后」，无 fallback。
- 二次计划（含已插入图/示意图的文章）返回 2 项且全部跳过已处理小节。

## 3. 生成与插入

| 场景 | 结果 |
|---|---|
| 插画（Mock） | 成功写入 COS，返回签名 URL；正文第 6 行（首段后）出现 `![alt](url)` |
| 示意图（有效 Mermaid） | `mermaid.parse` 通过、预览渲染成 SVG；插入 ` ```mermaid ` 代码块 |
| 示意图（`not a diagram {{{`） | 条目标红「Mermaid 语法错误：No diagram type detected」，**正文无变化** |
| 重新生成并替换 | 旧 URL 从正文消失、新 URL 出现 |
| 风格持久化 | 面板修改风格 → 自动保存 → 库中 `ai_image_style` 生效；测试后已清空 |

## 4. 入口与配额

- 禁用 mock 渠道后重载编辑器：「AI 配图」按钮消失；恢复后出现。
- 配额接口返回 `{used:0,limit:20,unlimited:true,configured:true}`。

## 5. 回归与清理

- 测试文章 920050/920051 已软删除；`blog_ai_images` 记录清零；COS 测试对象 2 个已删除；文章 920031 的 `ai_image_style` 已恢复空、正文与系列顺序未变。
- `go build ./...`、`pnpm build`（33.92s）通过。

## 6. 环境问题（需运维/后续）

1. **证书已续期**（notBefore 2026-11-12 14:00 GMT / notAfter 2027-02-10）：实测 `/blog` 列表 COS 封面恢复加载（`naturalWidth=280`）。
   **方舟生图模型未开通**：API Key 可用、模型列表可见 Seedream 5.5/5.0-flash/4.5，但调用返回 `ModelNotOpen`；已在库里预建模型与停用渠道，待控制台开通后启用。
2. Vite 依赖缓存损坏导致 `mermaid` 动态导入 500（仅 `deps_temp_*` 目录），重启 Vite 并清理 `.vite` 后恢复；期间「Mermaid 语法错误」提示会误报为导入失败，已确认重启后正常。
3. 开发库保留 `mock-image` 与「Mock 生图渠道」以便试玩，上线前需停用。

## 6.1 真实生图验收（2026-11-12，Seedream 5.0 Flash）

| 场景 | 结果 |
|---|---|
| 直连 API | `1536x864` + `response_format=b64_json` 返回 b64；不带 response_format 返回 TOS URL；均 200 |
| 后端生成 | 11.2s，文件落 COS `blog/ai/920052/...`；**修复**：方舟返回 JPEG 字节，改为 `http.DetectContentType` 探测类型/扩展名（此前硬编码 .png） |
| 编辑器生成 | 计划 3 项 → 单张生成 12s → 自动插入锚点段落之后；预览 `naturalWidth=1536`，图片正常显示 |
| 文字质量 | 提示词含 `V1/V2/V3` 中文场景标签，渲染准确、风格与「极简线稿」一致 |
| 清理 | 测试文章 920052 软删除、记录清零、2 个 COS 对象已删除；公开文章数回到 13 |

## 6.2 批量生成修复（2026-11-12）

- 现象：点「生成选中 N 项」无反应，单张「生成并插入」正常。
- 根因：`generateOne` 的守卫 `if (busy.value && !item.loading) return` 在批量循环里恒为真（`runSelected` 先把 `busy=true`），每项直接返回。
- 修复：新增 `fromBatch` 参数，单张入口仍防重复点击，批量循环不再被拦截。
- 复验（Mock）：计划 4 项 → 点「生成选中 4 项」→ 4 项全部 `is-done`，正文新增 2 张图片 + 2 个 Mermaid 代码块；测试结束后记录、COS 对象、临时文章均已清理，渠道恢复（Seedream 启用 / Mock 停用）。

## 6.3 选中任意内容配图（2026-11-13）

| 场景 | 结果 |
|---|---|
| 无标题引言选区 | 选中 37 字 → 面板显示「已选中 37 字」与预览 → 计划 1 条（插画）→ 真实 Seedream 生成 10s → 插在引言段落之后、`## 发布流程` 之前 |
| 有标题小节选区 | 选中「发布前需要…发布流程。」→ 计划 1 条「示意图 选中内容」→ 生成并插入在选中段落之后、`## 另一节` 之前；预览 `mermaid-chart svg` = 1，源码块 0 |
| 清除选区 | 卡片消失，全文计划回到按小节（发布流程 / 另一节 2 条），无报错 |
| 小节选择器层级 | 混合标题文章（#/##/###/####）：下拉按级别缩进 H1=0、H2=14px、H3=28px，四级不入选项；仍以标题文本作为 `onlySection` 值，接口按标题精确匹配 |
| 定位兜底 | 无标题内容按全文引文定位；正文与选区偏移不一致时回退引文定位；选区已变化时后端返回「选中内容已变化，请重新选择后再试」 |
| 清理 | 测试文章 920054 软删除、`blog_ai_images` 记录 2 条删除、COS 对象 1 个删除；用户文章 920031 回归 4 张图表不变 |
| 构建 | `go build ./...`、`pnpm build`（32.36s）通过 |

## 7. 证据

`.claude/team/reports/evidence/`：`ai-image-panel.png`、`ai-image-plan.png`、`ai-image-generated.png`、`ai-image-mermaid.png`、`ai-image-mermaid-invalid.png`、`ai-image-panel-390.png`、`ai-image-panel-dark.png`、`ai-image-model-capability.png`、`ai-image-real-seedream.png`（真实生成样图）、`ai-image-real-ui.png`（编辑器真实生成与插入）、`ai-image-batch-fixed.png`（批量生成）、`ai-image-selection-panel.png`（选中内容卡片）、`ai-image-selection-inserted.png`（选区图插入并渲染）。
