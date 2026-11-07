# Spec：编辑器 AI 改写 · 词级 diff

> 状态：`done`（QA PASS，2026-11-07；报告 `.claude/team/reports/blog-ai-word-diff-qa.md`）
>
> 实现备注：bytemd 1.22 无 `mode="editor"`，实装为“任意非 split/auto 模式进入单栏并隐藏其 tab”；恢复前等待 400ms 以避开预览 debounce。
> 负责人：`blog-director`
> 实施：`blog-ux-engineer`；QA：`blog-qa-verifier`
> 日期：2026-11-07
> 关联 backlog：P1 — 编辑器 AI 改写 · 词级 diff
> 前序任务：`.claude/team/specs/blog-ai-rewrite-ux.md`（交互层，done）
> 已知限制来源：`.claude/team/reports/blog-ai-rewrite-ux-qa.md` 已知限制 #1

---

## 1. 背景

上一轮把 AI 改写的**审阅流程**做扎实了（Alt+Y/N、hunk 定位、一级撤销、并发/保存安全），diff 本身仍是**行级**：`MarkdownInput.vue` 的 `diffLines()` 按 `\n` 切片，连续非 eq 行组成一个 hunk，整行套红/绿背景。

中文技术写作的常见排版是“一段一行”。只要 AI 改了段里一个词，行级 diff 就会把**整段**标红 + 整段标绿，两段并排放在正文里；bytemd 右侧预览又按合并文本渲染，于是同一段内容以普通正文出现两次。作者看到的是“正文坏了”，而不是“这里改了一个词”。

这不是新能力缺失，而是**已有能力看不清**：改写结果是可接受/拒绝的，但作者必须逐字比对两段长文才能判断改得对不对。词级 diff 是本模块“可审阅”体验的最后一块短板。

### 1.1 代码事实

| # | 事实 | 影响 |
|---|---|---|
| 1 | `showInlineDiff()` 用 `diffLines(orig.split('\n'), next.split('\n'))`，按整行套 `.blog-rewrite-old/new` | 一段一行时整段红绿复制 |
| 2 | hunk = 连续非 eq 行；接受=删红行、拒绝=删绿行；撤销按选区整段还原 | 语义正确，不应因词级高亮而改变 |
| 3 | 合并文本由各 diff 行的 `start/end` 偏移拼成，行间单个 `\n`、末行不补换行 | 词级标记可复用同一套偏移，不必重写文本模型 |
| 4 | 预览 `Editor :value="modelValue"` 渲染的是**合并文本** | 审阅期间预览必然出现两版；不是样式问题，是数据源问题 |
| 5 | 悬停命中依赖 `.blog-rewrite-old/new` 的 `closest()` | 新增内联 span 后要扩大选择器，否则悬停失效 |
| 6 | `hunkDisplayRange()` / `hunkContainsPos()` 已能按 marker + 行偏移回退 | 内联 marker 是子集，不需要新的定位模型 |

### 1.2 对标

- **Cursor / Trae**：diff 视图保留改前/改后两侧，但**变化的最小单元**被高亮；作者一眼能看出“改的是哪个词”，而不是“哪一段被替换”。
- **GitHub / VS Code**：行背景表示“这一行属于改动”，行内更深的底色表示“具体改了哪些字符”；两种层级同时存在。
- **Google Docs 建议模式**：删除用删除线、新增用下划线——不单靠颜色表达，色觉障碍用户也能读懂。
- 结论：本轮借“两级视觉层级 + 不单靠颜色”的交互，不照搬它们的双栏布局。

---

## 2. 用户问题

作者选中一段中文，让 AI“改得更简洁”：

1. 返回后正文出现两段几乎一样的长文，整段红 + 整段绿；
2. 右侧预览把两段都当正文渲染，排版被打断，作者以为内容重复了；
3. 作者必须逐字比对，才知道 AI 只改了“非常好用 → 很实用”；
4. 改得多时干脆全部接受，审阅形同虚设——这恰恰是 AI 改写最该被审的一步。

**目标**：让作者在 2 秒内回答“AI 到底改了什么”，并保持现有的逐块接受/拒绝/撤销能力不变。

---

## 3. 方案

### 3.0 本项目中“词级 diff”的准确定义

> **行分组的词级高亮**：hunk 仍按“连续变化的行”分组，接受/拒绝/撤销仍以行为单位；只有**行内哪些字词被改变**的呈现，从“整行”细化到“词元（word token）”。

明确边界：

- **不是**统一合并视图（不把新旧两版压成一段）；
- **不是**字符级逐字动画；
- **不是**子行级接受/拒绝（一个 hunk 内的多处词改动仍一起接受或拒绝）。

一次改写后的正文结构不变：

```
[eq 行]                        ← 原样
[old 行]  行背景=红，改动词=深红+删除线（原文）
[new 行]  行背景=绿，改动词=深绿+下划线（改写）
[eq 行]
```

### 3.1 切分规则（中文 / 中英混排）

**推荐：`Intl.Segmenter` 词元 + jsdiff `diffArrays`。**

- 分词器：`new Intl.Segmenter('zh', { granularity: 'word' })`，模块级单例复用。
- 每个 segment 原样成为一个 token，**不再合并标点/空白**。这是为了：
  - `**生成** → **创建**` 只高亮 `生成/创建`，不把 `**` 一起染色（已实测）；
  - 中英混排时英文单词保持完整，不会退化成逐字母；
  - token 按顺序拼接严格等于原文，偏移映射零误差。
- 纯空白 token 参与 diff 对齐，但**不生成内联高亮**（换行/空格变化由行背景表达）。
- 兜底：`Intl.Segmenter` 不可用时（老 Firefox），按 Unicode 码点 `Array.from(text)` 分词，即字符级；结果仍精确，只是高亮更碎。
- **不引入** `diffWords` / `diffWordsWithSpace`：前者在旧版本对 Intl.Segmenter 的空白处理有已知 bug，且其 change object 重建两侧文本并非严格等长（本环境实测 old 侧会多/少一个空格），会让 marker 偏移漂移；`diffArrays` 由我们自己控制 token，重建两侧文本 100% 相等。

**示例（验收以此为准）**

| 原文 | 改写 | 期望高亮 |
|---|---|---|
| 这个功能非常好用，值得推荐。 | 这个功能很实用，非常值得推荐。 | `非常好用` / `很实用`，`非常`（新增） |
| 我们在 2024 年发布了 Txing AI。 | 我们在 2025 年发布了 Txing AI。 | 仅 `2024` / `2025` |
| 点击 **生成** 按钮即可创建。 | 点击 **创建** 按钮即可生成。 | 仅 `生成` / `创建`，不含 `**` |

### 3.2 算法流水线（一次改写，同步计算一次）

1. 行级 LCS 保持现状，得到 `entries`（含合并文本偏移）和 `hunks`。
2. 只为**同时含 del 行和 add 行**的 hunk 计算内联高亮（纯增/纯删 hunk 没有“改动词”）。
3. 从合并文本中截取两个连续子串（已用随机用例验证：同一 hunk 内所有 del 行在 add 行之前，且各自连续）：
   - `oldBlock = combined.slice(delOps[0].start, delOps[last].end)`
   - `newBlock = combined.slice(addOps[0].start, addOps[last].end)`
4. 预算与跳过规则（命中任一 → 仅行级，不报错）：
   - `oldBlock.length + newBlock.length > 4000`（UTF-16 code unit）；
   - hunk 的所有 del 行都位于 fenced code block（``` / ~~~）内；
   - `diffArrays(..., { maxEditLength: 4000 })` 返回 `undefined`（病态输入）；
   - 两侧公共字符占比 `< 20%`（几乎重写，内联高亮只会更吵）。
5. `diffArrays(tokenize(oldBlock), tokenize(newBlock))`，双游标遍历：
   - `removed` 段 → 在 oldBlock 的绝对偏移上建 `.blog-rewrite-old-inline` marker；
   - `added` 段 → 在 newBlock 的绝对偏移上建 `.blog-rewrite-new-inline` marker；
   - `eq` 段跳过；纯空白段跳过。
6. 绝对偏移：`abs = blockStart + cursor`（块内不含被截掉的字符，直接相加）。
7. marker 与 hunk 一起保存（`hunk.inlineMarkers`），在 `applyHunkResolution()` / `finishPending()` / 卸载时统一 `clear()`。

### 3.3 与现有 hunk 的共存

- **hunk 分组不变**：仍按连续非 eq 行；编号、剩余数、Alt+↑↓、全部接受/拒绝完全沿用。
- **接受/拒绝语义不变**：接受=删红行留绿行；拒绝=删绿行留红行。内联 marker 只影响颜色，不影响文本。
- **撤销不变**：仍按“起点书签 + regionLength”整段还原 `orig`；内联 marker 在收尾时已清空，不参与撤销。
- **定位不变**：`hunkDisplayRange()` 继续用行级 marker + 偏移回退。
- **悬停**：`onMouseOver` 的选择器扩展为 `.blog-rewrite-old, .blog-rewrite-new, .blog-rewrite-old-inline, .blog-rewrite-new-inline`（CM5 对重叠 marker 的 span 嵌套方式不保证，不能依赖父节点类名）。
- **当前块高亮**：`addLineClass` 的行背景保持，位于 diff 行背景之上、内联 span 之下；不新增第二套“当前词”概念。

### 3.4 Markdown 语法边界（明确不做语义解析）

- 不解析 Markdown AST：`**`、`` ` ``、`[]()`、列表符号都只是普通 token。
- 跨 token 的语法改动（如 `**加粗**` → `*斜体*`）可能把分隔符纳入或排除高亮区间；**只影响颜色，不影响接受/拒绝后的文本精确性**。
- 代码块：整块代码改写时不做词级高亮（行级已足够，逐 identifier 着色反而更吵）。判定方式：在 `replaceRange` 之前用 `editor.getValue()` 扫描到选区起始行，得到 fenced code 状态，再沿 `orig` 的行推进；hunk 的 del 行全部在 fence 内则跳过内联。选区起点本身在 fence 内时按“无法判定”处理，允许内联（无害）。
- 表格、链接、HTML 块按普通文本处理；不高亮单元格/链接内部结构。
- Emoji / 代理对：Intl.Segmenter 与码点兜底都不会在代理对中间切开。

### 3.5 预览窗格方案：审阅期间**隐藏**

**选择：审阅期间把编辑器切到 `mode="editor"`（仅编辑、全宽），收尾后恢复进入审阅前的模式。**

理由：

1. **数据源决定了预览无法正确**：bytemd 的预览与编辑区共用同一个 `value`。审阅期间 `value` 必然是红绿合并文本，任何渲染结果都会出现两版内容、并可能打断 Markdown 结构。这不是加个 CSS 能修的。
2. **“显示新文”需要第二条渲染管线**：bytemd 不支持“编辑区值 ≠ 预览值”。要显示新文，只能临时把 `value` 换成新文（会毁掉 diff 与选区），或自己再挂一个 Viewer 覆盖预览区（与主题、滚动同步、mermaid/代码块插件全部重做一遍），成本远超本轮。
3. **隐藏是诚实的**：作者明确知道“现在在审阅源码”，不会把渲染结果误当成最终正文；同时编辑区变全宽，长段落更好读，正好服务“看清改了哪个词”。
4. **成本最低**：`mode` 是 bytemd 已有 prop，切换后工具栏的“仅预览/仅编辑”按钮会自动隐藏（`hidden: !split`）；收尾再切回即可。

交互细节：

- 进入审阅前读取当前布局（`.bytemd` 是否有 `bytemd-split`；无 split 时按 `editor` 处理），存为 `pendingRewrite.previousMode`；收尾恢复。若读取失败，恢复为 `split`。
- 切换模式会改变编辑区宽度，必须在 `nextTick` + 两次 `requestAnimationFrame` 后 `cm.refresh()` 并重新 `setActiveHunk(first, { scroll: true })`，否则首屏测量为 0、当前块定位偏。
- 状态条 hint 增加一句「预览已收起，处理完自动恢复」；不改用小弹窗教学。
- 恢复后预览按最终正文重新渲染；不做“审阅中预览新文”的开关。

### 3.6 视觉

两级层级，不单靠颜色：

| 元素 | 亮色 | 暗色 |
|---|---|---|
| old 行背景 | `color-mix(in srgb, var(--el-color-danger) 10%, transparent)` | 同变量 `16%` |
| new 行背景 | `color-mix(in srgb, var(--el-color-success) 12%, transparent)` | 同变量 `18%` |
| `.blog-rewrite-old-inline` | 红底 `28%` + `line-through`（删除线，色 `55%`） | 红底 `34%` |
| `.blog-rewrite-new-inline` | 绿底 `30%` + `underline`（下划线） | 绿底 `36%` |

- 全部由 EP 语义变量派生，禁止 `--el-color-primary-rgb`（已知坏值）。
- 行背景比现状略降（14/16 → 10/12），给内联 span 让出对比空间；删除线/下划线保证不靠颜色也能区分。
- 当前块左侧 3px 主色竖线保持不变。
- 内联 span 只加背景/装饰，不改文字颜色，避免暗色对比度问题。

### 3.7 文案

- `BlogEditor.vue` 侧栏提示由「红=被修改的原文行，绿=新增行」改为「红=原文、绿=改写；深色词为实际改动」。
- 状态条 hint 末尾由「红=原文 绿=改写」改为「红=原文 绿=改写 · 深色=改动词 · 预览已收起」。

### 3.8 分工

| 角色 | 范围 |
|---|---|
| `blog-ux-engineer` | `MarkdownInput.vue`（分词、block 级词 diff、inline markers、hover 选择器、marker 清理、预览 mode 切换、样式）+ `BlogEditor.vue`（两处文案）；不改后端 |
| `blog-backend-engineer` | 无 |
| `blog-qa-verifier` | 中文/中英/Markdown 边界、纯增删/空行、性能、预览恢复、暗色、about 编辑器回归；报告落 `.claude/team/reports/blog-ai-word-diff-qa.md` |

---

## 4. 数据 / API 变更

- 后端：无。接口、DTO、表、路由、Swagger 均不变。
- 前端依赖：新增 `diff`（jsdiff）`^8.0.4`，只 import `diffArrays`。
  - BSD-3-Clause，无传递依赖，`sideEffects: false`，ESM 可 tree-shake；预计 gzip 增量 < 6KB。
  - 选 8.0.4 而非 9.0.0：本用例只用 `diffArrays`，两者 API 一致；8.0.4 是最后一个 v8，规避 9.0.0 的 ES5 支持移除与 patch 解析变更（与本用例无关，但没必要承担）。
  - 用 `pnpm add diff@^8.0.4` 更新 `pnpm-lock.yaml`（Makefile 与 CI 均用 pnpm）。`package-lock.json` 不参与 CI，保持不动。
- 组件契约：无新增 emit / expose；`rewrite-pending`、`rejectPendingRewrite()`、`apply()` 返回值均不变。
- 不新增 URL、本地存储字段或配置项。

---

## 5. 关键决策（已确认，3 条）

> 2026-11-07 老板确认：D1 `Intl.Segmenter` 词元（缺失时字符级兜底）；D2 审阅期间隐藏预览、收尾恢复；D3 新增 `diff@^8.0.4`，只 import `diffArrays`。

### D1 分词粒度：`Intl.Segmenter` 词元（推荐）vs 字符级

- **推荐 A：`Intl.Segmenter` 词元 + `diffArrays`**。中文按词/词组着色，英文单词完整；标点独立成 token，避免把 `**` 一起染色。缺失时自动退化为字符级。
- 备选 B：字符级。实现最简单、跨浏览器完全一致，但中文会出现大量 1–2 字碎片（如“非常好/很实/用”），可读性明显差于词级。
- 备选 C：继续行级。等于本轮不做。
- 影响：分词结果依赖浏览器 ICU 版本，不同浏览器的**高亮边界**可能略有差异，但接受/拒绝后的文本永远精确。QA 只按“改动词被高亮、未改动词不被高亮”判定，不逐浏览器比对切分位置。

### D2 审阅期间的预览面板：隐藏（推荐）vs 显示新文 vs 保持合并

- **推荐 A：隐藏**（强制 `mode="editor"`，收尾恢复）。理由见 3.5。
- 备选 B：显示新文。需要第二条渲染管线或临时偷换 `value`，会破坏 diff/选区，成本高。
- 备选 C：保持现状（合并文本）。明确不推荐，是本轮要解决的问题之一。
- 影响：审阅时看不到渲染效果，但源码全宽更好读；接受完全部改动后预览自动恢复。

### D3 第三方依赖：新增 `diff@^8.0.4`（推荐）vs 手写 Myers vs 不用

- **推荐 A：新增 jsdiff**。主流、维护活跃、无传递依赖、可 tree-shake；只用一个 API。符合团队“优先复用主流开源库”的规则。
- 备选 B：手写 Myers/编辑距离。约 60–100 行，省一个依赖，但边界条件（超时、病态输入、token 重建）要自己背，长期维护成本更高。
- 备选 C：改用已在 lockfile 中传递存在的 `fast-diff`。它只支持字符级，会把 D1 拉回字符级，不推荐。
- 影响：`pnpm-lock.yaml` 变更；构建产物体积略增（预计 gzip < 6KB）。

---

## 6. 非目标

- 不做字符级逐字动画、不做打字机效果。
- 不做统一合并视图（不把新旧两版压成一段）；两版行结构保留。
- 不做跨段/跨文档的语义 diff（不判断“这段被移动了”）。
- 不做子行级接受/拒绝：一个 hunk 内的多处词改动仍整体接受或拒绝。
- 不做 Markdown AST 级 diff，不为代码块/表格/链接做结构化对比。
- 不做“审阅中预览新文”的双渲染管线。
- 不改后端的改写接口、提示词、截断策略。
- 不做流式改写。
- 不改变键盘快捷键、hunk 定位、撤销、保存/离开守卫的任何既有语义。
- 不改 `ProjectEditPanel.vue` / `FeatureEditor.vue` 的行为（它们没有 rewrite handler）。
- 不改 `docs/blog_design.md`；不升级 bytemd。

---

## 7. 验收标准（5 条）

1. **中文单行段落能看清改动词**：对一段一行、只改了一个词的中文选区执行改写，红/绿行内**只有实际改动的词**有深色底 + 删除线/下划线，未改动词只有浅行背景；点「接受」后正文只剩新文，点「拒绝」后只剩原文，字符级一致；「撤销本次改写」能还原到改写前。用 3.1 的三组示例逐一核对。
2. **中英混排与 Markdown 边界**：英文单词、数字、`**加粗**`、`` `code` ``、链接混排时，高亮覆盖合理的词元、不越界、不把无关标点整段染色；纯新增行/纯删除行/空行 hunk 不产生内联标记；fenced code block 内只做行级；Emoji 与中文标点不出错。
3. **预览与布局**：进入审阅时预览自动收起、编辑区全宽，工具栏不再提供“仅预览”入口；处理完所有 hunk 后自动恢复进入前的布局，预览正确渲染最终正文（不出现两版）；亮/暗主题下红绿、删除线/下划线、当前块高亮清晰可辨；状态条与文案与实际行为一致。
4. **交互零回归**：hunk 数量/编号/剩余数、Alt+Y/N/↑↓、悬停小窗、全部接受/拒绝、8 秒撤销、并发/取消/保存守卫、`rejectPendingRewrite()` 行为均与上一轮一致；行数变化（段落拆分/合并、纯增行、纯删行、首尾空行）下 marker 不越界、接受拒绝结果精确；`ProjectEditPanel` / `FeatureEditor` 无 AI 按钮、无快捷键拦截、样式无变化。
5. **性能与构建**：8000 字选中、单个 hunk ≤ 2000 字的实测中，内联计算 ≤ 50ms，整次改写内联总耗时 ≤ 150ms（`performance.now()` 采样），无感知卡顿；超预算或病态输入自动退化为行级高亮且文本结果仍正确；`pnpm build` 通过，`pnpm-lock.yaml` 仅新增 `diff`；控制台无 error。

---

## 8. Open Questions

1. **统一合并视图**：如果老板希望“同一条正文里只出现一版，删除词带删除线、新增词带下划线”，需要重写 hunk 的接受/拒绝模型（从“删整行”变为“删多个 token 区间”）。收益是彻底消除段落的上下两份，成本是重做定位/撤销/空行语义。建议本轮不做，观察词级高亮上线后的实际反馈。
2. **代码块高亮**：本轮代码块内只做行级。若作者反馈“代码里改了哪个标识符也看不清”，下一轮可加“代码行内 character diff”，但要单独处理 `Intl.Segmenter` 对代码无意义的问题（可能需要按标识符/符号切分）。
3. **浏览器 ICU 差异**：不同 Chrome/Edge 版本的词切分可能略有不同，高亮边界会有细微差异。是否需要固定切分规则（例如自建中文词典）？不建议，维护成本过高。
4. **`package-lock.json` 双 lockfile**：仓库同时存在 pnpm 与 npm 的 lockfile，CI 只用 pnpm，Docker 用 `npm install`。本轮只更新 `pnpm-lock.yaml`；是否要清理 `package-lock.json`，另议。
5. **性能阈值**：4000 code unit / hunk 与 `maxEditLength: 4000` 是按实测（2000 字中等改动 ~4ms、重写 ~41ms）定的保守值。QA 若在低端办公机上发现卡顿，下调到 2000/2000，不影响正确性。
6. **`diff` 版本**：若团队统一要求“只用最新大版本”，可改 `^9.0.0`；`diffArrays` 行为一致，仅影响 lockfile 与无关的 patch 解析代码。

---

## 9. 变更记录

- 2026-11-07：创建，状态 `review`，等待决策 D1–D3。
