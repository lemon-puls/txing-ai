# QA 报告：阅读端移动体验（blog-reader-mobile）

> QA：`blog-qa-verifier`；日期：2026-11-08
> 实施提交：`5284a3c`（Detail.vue 三块功能 + `components/blog/ImgLightbox.vue`）+ `0d0949a`（总监修正：默认态像素一致、「标准」档不注入变量）
> Spec：`.claude/team/specs/blog-reader-mobile.md` 第 4 节 7 条 + 第 7 节裁决口径（字号 小15/标准=基线/大18.5/特大20；行距 紧凑1.65/标准=基线/宽松2.0；FAB bottom:88）

## 结论

**通过**（7/7 验收 PASS）。无 P0/P1 缺陷；2 条 P2 缺陷/观察（其中 1 条为**非本轮引入的现状行为**）+ 2 条备注；4 条环境限制（非缺陷，影响测试手法与证据方式）。

## 环境

| 项 | 值 |
|---|---|
| 后端 | `/tmp/txing-blog-test -port 8083`（feat-blog 代码 @ `0d0949a`） |
| 前端 | Vite `http://localhost:5174`（feat-blog 工作区 = `0d0949a`） |
| 浏览器 | Windows Chrome 156，CDP `http://127.0.0.1:9223`（browser-use，`BU_NAME=rdqa2`；全程未遇 IPC 超时） |
| 数据库 | MySQL `txing_ai`（127.0.0.1:3306） |
| 构建 | `go build ./...` OK；`pnpm build` OK（36.24s，仅既有 chunk 体积警告） |

## 测试数据（全部临时，已完整恢复）

- 文章 8（真实文章）**内容零改动**：本轮全部图片/多级标题/代码块/表格/链接图测试数据来自临时文章。
- 临时系列 `910300 qa-rm-series-1107`（「QA 阅读端移动体验测试系列」）+ 临时文章 `910301 qa-rm-ch1-1107`（order 1，4 张图、h1–h3 三级标题、2 个 bash 代码块、1 个表格、1 张 `a>img` 链接图）与 `910302 qa-rm-ch2-1107`（order 2，1 图），均 public + jj-channing-cyan 主题。
- 临时图片 4 张（qa-img-1..4.png）经两条通道提供：Vite dev public 目录（`/qa-img-*.png`，Chrome 可达）——已从 `static/frontend/public/` 删除；`http://127.0.0.1:18923`（WSL loopback）Chrome 不可达，弃用，进程已停。

### 数据恢复核对（前后对照）

| 状态 | blog_articles（软删除外） | blog_series | blog_views | 文件/浏览器 |
|---|---|---|---|---|
| QA 前 | 仅 id=8 存活（views=5）；11–21、910128 软删残留 | 1、910201 软删 | 8→5 行、22→1、910128→1、910129→1 | `public/` 仅 favicon.ico |
| QA 后 | **逐行一致**（910301/910302 硬删；id=8 views 6→**5** 已复位，QA 期间新增的 1 行 blog_views `2026-11-08 00:05:29.565` 已删） | **逐行一致**（910300 已删） | **与 QA 前逐行一致**（910301→2 行、910302→1 行已删） | qa-img-*.png 已删；http.server 18923 已停；localStorage `blog_reading`/`blog_theme` 已清、`theme=light` 保持；CDP 视口仿真已清、窗口 bounds 复原（1167×1009 normal） |
| API 核对 | `GET /api/blog/articles` total=1（仅 id=8） | `GET /api/blog/series` = `[]` | — | `qa-rm-ch1-1107` 详情 404 ✓ |

## 逐项验收结果（对照 spec 第 4 节 + 第 7 节裁决口径）

### 验收 #1：TOC 抽屉（≤1024 FAB + 双目录 + 跳转 + 滚动锁）— PASS

- **FAB 出现性/位置**：390 `[326,708,48,48]`、768 `[704,888,48,48]`、1024 出现；换算 bottom 均恰为 **88px**、right 16px（裁决值）✓。1025/1440 无 FAB、aside `display:block` ✓（边界 1024 含、1025 不含，正确）。
- **不与 AiCompanion 重叠**：390 下 AI 触发器 rect `[287,768 → 362,816]`，FAB 底 756 < 768，垂直净距 12px ✓。
- **双目录**（ch1，390）：抽屉宽 320（=min(82vw,320px)），标题顺序「系列目录 → 目录」，系列 2 项 + 文章 TOC 7 项 ✓；文章 8（无系列）仅「目录」5 项，无系列区块，与桌面 aside 条件退化一致 ✓。
- **is-current 高亮**：ch1 打开时唯一 `.is-current` 指向 `/blog/qa-rm-ch1-1107`，背景 primary 10% color-mix、序号/文字 primary ✓；点系列第 2 项 SPA 切到 ch2 后重开抽屉，is-current 随之指向 ch2 ✓。
- **点击关抽屉 + 跳转**：点 TOC 项「添加用户」→ 抽屉关闭（`drawerW=0`）+ `scrollY` 2862 ≈ 预期 2868（heading top 2964 − scroll-margin-top 96，smooth 收尾浮点差）✓；ch2 短页跳「二、小结」滚到底 681≈684（maxScroll，锚点不可再上移的正确表现）✓。
- **Esc / 遮罩关闭**：Esc 关闭 + 滚动锁释放 ✓；遮罩以**真实 CDP 点击**验证关闭 ✓（`element.click()` 直呼 `.el-overlay` 不触发 EP 的关层逻辑，见环境限制 E3）。
- **滚动锁无残留**：开抽屉 `body.el-popup-parent--hidden`，Esc/遮罩/点击跳转三条关闭路径后 body class、`body.style.overflow`、`html.style.overflow` 全部复位 ✓。
- **抽屉开着拉宽到 1025 自动关**：真实窗口 resize 786→1386（`Browser.setWindowBounds`，真实 matchMedia change）→ 抽屉自动关闭、FAB 卸载、aside 出现、锁全释放 ✓；缩回 786 不刷新即恢复 FAB/隐藏 aside ✓。（`setDeviceMetricsOverride` 不派发 change，此条必须真实 resize，见 E2。）

证据：`readerqa-ch1-drawer-390-light.png`、`readerqa-ch1-drawer-390-dark.png`、`readerqa-a8-drawer-390-light.png`、`readerqa-a8-drawer-768-light.png`。

### 验收 #2：阅读设置（裁决后档位 + 默认态逐像素）— PASS

**档位 × computed style（1440 桌面，jj-channing-cyan 文章 8）**：

| 档位 | 根字号/行距 | 代码块 | 内联变量 |
|---|---|---|---|
| 默认（无 key） | **17px / 31.45px**（=17×1.85） | **12px** | **null（无）** |
| 小 | 15px / 27.75px | 11.25px | `--reader-fs:15px; --reader-code-scale:0.9375` |
| 大 | 18.5px / 34.225px | **13.8756px**（=12×1.1563）✓ | `--reader-fs:18.5px; --reader-code-scale:1.1563` |
| 特大 | 20px / 37px | **15px**（=12×20/16）✓ | `--reader-fs:20px; --reader-code-scale:1.25` |
| 行距 紧凑/宽松 | 1.65 / 2.0（24.75px / 30px @15px） | — | 仅 `--reader-lh` |

- **标准档不注入变量**：大→标准后 `--reader-fs/--reader-code-scale` 移除；行距标准后 `--reader-lh` 移除；两档全标准时 `style` 属性为空串，刷新后为 null ✓。
- **移动基线**：390 默认 **16px / 28.8px**（=16×1.8）✓；390 特大=20/36（×1.8 基线）+ 代码块 **15px** ✓；768（>720）保持桌面基线 17/31.45 ✓。
- **刷新保持**：大+宽松 → reload → 18.5px/37px/13.8756px 与 `blog_reading={"fs":"lg","lh":"loose"}` 原样恢复，segmented 选中态一致 ✓。
- **恢复默认**：删 key（`localStorage.getItem('blog_reading')=null`）+ UI 即时回 17/31.45/12 + 刷新后仍无 key、无内联变量 ✓。
- **行距不破代码块/表格**：特大+宽松下 pre/code（自带行高 20.4/25.5px）、`.blog-code-block`、列表均无水平泄漏（`scrollWidth-clientWidth=0` 对 pre/table 逐个核对）✓。
- **作用域仅正文**：特大档下 header 标题 48px、meta 13px、aside 13px 不变，仅 `.article-main` 内渲染容器消费变量 ✓。
- **持久化挂点**：仅 `@change`/恢复默认写入；初始化与 watch 路径无写入（无 key 打开文章→key 仍 null，实测）✓。
- **桌面 1440 默认态与 `5284a3c^` 基线一致性**：默认档不注入任何覆盖变量（`inlineStyle=null` 实证），排版完全由 themes.scss 基线决定（17/1.85、代码 12px 与基线逐值相等）；DOM 仅新增功能入口「字号」按钮（验收 #2 本身要求）。同一浏览器无法并跑两个前端版本做像素 diff，一致性由「逻辑等价 + 零变量注入 + computed 逐值相等 + 截图基准」证明（同前轮 QA 方法论）。

备注 N1（非缺陷）：显式点选「标准」会把 `{fs:'md',lh:'normal'}` 写入 `blog_reading`（显式选择语义，渲染与默认逐像素一致）；「默认值不落盘」约束针对的是初始化路径，未被破坏。

**P2-1（缺陷，见缺陷分级）**：DB 授权主题（jj-channing-cyan）正文被主题 CSS 绝对 px 钉死，字号档在该类文章上对段落/标题无视觉效果。

证据：`readerqa-settings-pop-1440-light.png`、`readerqa-a8-xl-loose-1440.png`、`readerqa-a8-lg-loose-restored-1440.png`、`readerqa-a8-xl-loose-scope-1440.png`、`readerqa-a8-xl-390.png`。

### 验收 #3：图片灯箱 — PASS

- **打开**：点正文第 2 图 → `z-index:3000`（高于 EP 抽屉 overlay 实测 2008）、遮罩 `rgba(0,0,0,0.86)`、图片 contain（359×224 ≈ 92vw）、`2 / 4` 计数、`aria-label="图片预览：QA 灯箱测试图二"`、关闭钮 `aria-label="关闭图片预览"` ✓。
- **翻页/端点**：next→3/4；键盘 →→4/4 且**下一张箭头隐藏**；4/4 再按 → no-op ✓；←→3/4、prev 钮→2/4 ✓；第 1 图打开时**上一张箭头隐藏**、计数 1/4 ✓。
- **三路关闭**：Esc ✓、右上 X ✓、遮罩点击 ✓；关闭后 `body.style.overflow`/`html.style.overflow` 全复位，无残留 ✓。
- **键盘 ←/→**：见上，window keydown 生效 ✓。
- **点图片本体/计数不关**：`.blog-lightbox-img` 与 `.blog-lightbox-counter` 上点击均保持打开（exclusion 列表生效）✓。
- **`a > img` 不触发**：点击链接内图片，灯箱不打开、点击事件到达链接本体（测试监听器计数 1，`preventDefault` 由测试注入防止真实跳转）✓。
- **跨断点/组合**：抽屉开着点正文图 → 灯箱盖在抽屉上（3000 > 2008）；Esc 先关灯箱、抽屉保留且锁保持；再 Esc 关抽屉、`bodyClass` 全清 ✓。
- **wiki 详情页回归**（共用 MarkdownViewer）：`/wiki/docker` 渲染正常（603 字符），点击正文段落无灯箱、无 `.toc-fab`/字号按钮/抽屉泄漏、`__qaErrs` 0 ✓（1440 实测）。

证据：`readerqa-ch1-lightbox-390-light.png`、`readerqa-ch1-lightbox-4of4-390.png`、`readerqa-ch1-lightbox-390-dark.png`、`readerqa-wiki-docker-390-regression.png`。

### 验收 #4：溢出与 FAB 遮挡 — PASS（附 P2-2 现状观察）

- **横向溢出**：ch1 @ 390/768/1024/1025/1440，`documentElement`/`body`/`.article-main`/`.detail-container` 四级 `scrollWidth-clientWidth` 全 0 ✓。
- **FAB 不遮文末**：390 滚到底（scroll 事件派发后）`.article-footer`/`.series-nav` 与 FAB 视口相交 → `.is-hidden`（opacity 0 / visibility hidden），footer「← 返回博客」完全可读（截图核对）✓；回到顶部 FAB 恢复 opacity 1 ✓。ch2（有系列上下篇）与文章 8（仅 footer）双样本 ✓。

**P2-2（现状行为，非本轮引入）**：文章 8 的 jj-channing-cyan 授权主题 CSS `[data-theme="jj-channing-cyan"] h1 { font-size:30px; width:max-content; margin:0 auto }` 使正文 H1 恒为 785px 宽：1440 下超出文章容器 25px（泄入 56px 栏间距，视觉无害）；390 下 `.blog-article` 内部 `scrollWidth-clientWidth=427`，H1 在视口右缘被裁切（截图）。默认档不注入变量 → 与基线版本行为逐像素相同，**非本轮功能引入**；文档级溢出恒 0（被祖先裁住）。详见缺陷分级。

证据：`readerqa-ch2-footer-390-fabfade.png`、`readerqa-a8-footer-390-fabfade.png`、`readerqa-a8-mdh1-390-themeclip.png`。

### 验收 #5：暗色 — PASS

`localStorage.theme='dark'` + reload（`html.dark` 确认）：

| 元素 | 390 实测 | 判定 |
|---|---|---|
| 抽屉 | 底 `rgb(20,20,20)`=#141414、区块标题 `rgb(168,171,178)`、当前项 primary、分隔线 `#363637`（`html.dark &` 局部变量映射生效） | 无白底 ✓ |
| 设置 popover | `--el-bg-color-overlay` 局部映射生效：底 #141414、文字 `#E5EAF3`、描边 `rgb(54,54,55)`（390 与 1440 双测） | 无白底白字 ✓ |
| 灯箱 | 0.86 纯黑遮罩（亮暗同款）、白色控件 | ✓ |
| FAB | primary 底 + 白 icon + primary 38% 投影 | ✓ |
| 系列卡（1440） | `color(srgb 0.085 0.100 0.115)` 暗底 | ✓ |

证据：`readerqa-ch1-drawer-390-dark.png`、`readerqa-settings-pop-390-dark.png`、`readerqa-settings-pop-1440-dark.png`、`readerqa-ch1-top-1440-dark.png`。

### 验收 #6：桌面 1440 回归 — PASS

- 默认字号/行距/代码块 = 基线（见验收 #2 表），`0d0949a` 修正实证生效。
- aside 结构不变：`.series-toc.series-toc-divider` + `.article-toc` 两块（ch1：系列链接 2 + TOC 按钮 7），is-current 仍只在系列项 ✓；主题选择、系列卡（「第 1 / 2 篇」+「查看系列 →」）、prev/next 均正常；与上一轮 QA 基准（`series-qa-no-series-1440-light.png`）结构一致，唯一新增为 header 行「字号」按钮（功能入口，预期）✓。

证据：`readerqa-a8-top-1440-default-light.png`、`readerqa-ch1-top-1440-dark.png`。

### 验收 #7：控制台 0 error + 构建 — PASS

- 控制台探针（`addScriptToEvaluateOnNewDocument` 收集 console.error/unhandledrejection/window.onerror，跨全部 reload）**全程累计 0 条** ✓。
- `go build ./...` 通过；`pnpm build` 通过（36.24s，仅既有 chunk >500kB 警告，与本轮无关）✓。

## 缺陷分级

### P0 / P1

无。

### P2

**P2-1 DB 授权主题用绝对 px 钉死正文，字号档在此类文章上部分失效**
- 现象：文章 8（jj-channing-cyan，DB 授权主题 CSS 经 `<style>@scope` 注入）钉死 `p{font-size:14px}`、`h1{font-size:30px}`、`h2{font-size:24px}`。切字号档（小15→特大20）时：根字号/列表/行内代码/代码块正确缩放，但**段落与标题字号纹丝不动**（三档实测 p 恒 14px、h2 恒 24px）；行距经主题 `p{line-height:inherit}` 正常生效。
- 影响面：仅「作者选了 DB 授权主题」的文章；文件型主题（极简/技术等 em 相对值）全量跟随（实测极简 XL：p 20px、h2 31px）。
- 根因：实施假设「主题内标题/代码都是 em 相对值」（Detail.vue 注释）对 DB 授权主题不成立；本轮已对掘金代码块 12px 做了 `calc(12px×scale)` 桥接，但 p/h1/h2 无桥接，而桥接它们会改写授权主题的设计（同类约束）。
- 建议（不修，交回总监裁决）：a) 接受现状，在编辑器/主题文档标注「授权主题建议用 em 相对字号」；b) 或对 `[data-theme] p/h1-h4` 追加与代码块同款的 em 桥接（需产品权衡授权主题保真度）；c) 或阅读设置面板对 px 钉死主题展示「当前主题固定排版」提示。
- 复现：文章 8 → 字号「特大」→ 观察正文段落。

**P2-2（现状行为，非本轮引入）jj 授权主题 H1 `width:max-content` 横向溢出与窄屏裁切**
- 现象与数据见验收 #4。根因为主题数据 `[data-theme="jj-channing-cyan"] h1{width:max-content;margin:0 auto}`（DB `blog_themes.css`），默认档零注入 → 与 `5284a3c^` 基线逐像素一致，非本轮回归。
- 影响：长标题文章在 ≤~800px 视口标题被裁切（本轮截图取证）；桌面渗入栏间距 25px（无害）。文档级溢出恒 0，验收 #4 口径（documentElement + `.article-main`）不受影响。
- 建议（不修）：主题数据侧把该规则改为 `max-width:100%`（或 `width:min(max-content,100%)`），交由主题/内容侧另案处理。

**N1（备注，非缺陷）**：显式选「标准」档会写入 `blog_reading={"fs":"md","lh":"normal"}`（见验收 #2 备注）；与「默认值不写入」语义不冲突（仅显式 change 路径），渲染与无 key 默认态逐像素一致。

**N2（备注，非缺陷）**：`element.click()` 直呼 EP `.el-overlay` 不能关闭抽屉（EP 关层逻辑对合成 click 不响应），真实 CDP 点击正常；灯箱遮罩为自绘组件，`element.click()` 可关。测试手法差异，非产品问题。

### 环境限制（非缺陷，影响证据方式）

- **E1 遮挡窗口冻结渲染管线**：Chrome 被其他窗口完全遮挡（`visibilityState='hidden'`）时 rAF/transition/smooth-scroll 冻结——抽屉关闭过渡停在中途、smooth scrollIntoView 半途挂起。应对：`Page.captureScreenshot` 连发泵帧后再断言（泵帧后关闭过渡完成、滚动落点正确）。这不是产品 bug（真实可见窗口不受影响）。
- **E2 `setDeviceMetricsOverride` 不派发 matchMedia change**：视口仿真的宽度变化不会触发 `syncTocNarrow`。「拉宽到 1025 自动关抽屉」改用 `Browser.setWindowBounds` 真实窗口 resize（会派发真实 change）完成验证；仿真视口仅用于静态布局/样式断言（reload 后生效）。
- **E3 遮挡窗口 `loading=lazy` 图片不加载**：IntersectionObserver 在 hidden 文档不报告相交，正文图片 naturalWidth=0、盒子 0×0。应对：测试脚本将测试图片属性翻为 `loading=eager`（仅影响加载时机；灯箱自身为 eager 加载，不受影响）。
- **E4 WSL loopback 服务对 Windows Chrome 不可达**：`http://127.0.0.1:18923` 图片服务 Chrome 拿不到（fetch 200 但 img 不加载）；改用 Vite dev public 目录提供测试图片。

## 已知限制

- 「默认态与 `5284a3c^` 逐像素一致」由「零变量注入 + computed 逐值相等 + DOM 结构核对 + 截图基准」证明；单浏览器无法并跑两个前端版本做真像素 diff（同前轮 QA 方法论）。
- 灯箱 MVP 未测缩放手势（spec 非目标）；触屏双指手势未覆盖（CDP 无可信 touch 序列）。
- 阅读设置的 e2e 仅覆盖 `blog_reading` 常规路径；`localStorage` 被禁用/抛错的降级分支由代码审查覆盖（try/catch 包裹）。

## 证据清单（`.claude/team/reports/evidence/`，前缀 `readerqa-`）

| 文件 | 内容 |
|---|---|
| readerqa-a8-top-1440-default-light.png | 文章 8 @1440 亮色默认态（回归基准；唯一新增=字号按钮） |
| readerqa-a8-top-390-light.png | 文章 8 @390 亮色顶部（FAB 可见） |
| readerqa-settings-pop-1440-light.png | 设置 popover @1440 亮色（四档+三档+恢复默认） |
| readerqa-a8-xl-loose-1440.png | 特大+宽松 @1440 |
| readerqa-a8-xl-loose-scope-1440.png | 特大+宽松作用域核对（header/aside 不变） |
| readerqa-a8-lg-loose-restored-1440.png | 刷新后大+宽松恢复 + segmented 选中态 |
| readerqa-a8-xl-390.png | 390 特大档（20/36、代码 15px） |
| readerqa-ch1-drawer-390-light.png | ch1 双目录抽屉 @390 亮色（is-current 高亮） |
| readerqa-ch1-drawer-390-dark.png | ch1 抽屉 @390 暗色 |
| readerqa-a8-drawer-390-light.png | 文章 8 仅文章目录抽屉 @390 |
| readerqa-a8-drawer-768-light.png | 抽屉 @768 |
| readerqa-ch1-lightbox-390-light.png | 灯箱 2/4 @390 亮色 |
| readerqa-ch1-lightbox-4of4-390.png | 灯箱 4/4（下一张箭头隐藏） |
| readerqa-ch1-lightbox-390-dark.png | 灯箱 @390 暗色 |
| readerqa-settings-pop-390-dark.png | popover @390 暗色（overlay 变量映射） |
| readerqa-settings-pop-1440-dark.png | popover @1440 暗色 |
| readerqa-ch1-top-1440-dark.png | ch1 @1440 暗色顶部 |
| readerqa-ch2-footer-390-fabfade.png | ch2 文末 FAB 淡出 |
| readerqa-a8-footer-390-fabfade.png | 文章 8 文末 FAB 淡出（footer 可读） |
| readerqa-a8-mdh1-390-themeclip.png | P2-2 证据：jj 主题 H1 @390 视口裁切 |
| readerqa-wiki-docker-390-regression.png | wiki 详情页回归 |

## P2 修复与复验（2026-11-08，director，commit `7b831c4`）

两条 P2 已修复，浏览器实测通过；结论维持 **PASS**。

**P2-1 授权掘金主题钉死 px 导致字号档无效**
- 修复：文章页注入授权主题 CSS 前，把 `font-size:Npx` 统一改写为 `calc(Npx * var(--reader-text-scale, 1))`（仅 `Detail.vue` 注入的主题 CSS，共享 `blogThemes.js` 与编辑器预览不动）；`--reader-text-scale = 读者字号 / 16`，标准档不注入变量 → `var()` 兜底 1，与基线逐像素一致。
- 复验（文章 8，jj-channing-cyan）：默认 `p=14px`（主题原值，与基线一致）；特大 `p=17.5px / h1=30px / li=20px`（×1.25）；小号 `p=13.125px / 行高 21.66`（×0.9375）；三档均无横向溢出（390：body 358/358，document 390/390）。
- 证据：`reader-fix-juejin-xl-390.png`。

**P2-2 主题 `h1{width:max-content}` 长标题窄屏被裁切**
- 修复：`.blog-article[data-theme^='jj-'] h1 { width: fit-content; max-width: 100%; overflow: hidden; }`——短标题保留居中装饰，长标题换行；伪元素装饰裁到标题框内。
- 复验：文章 8 @390 `.blog-article` 内部溢出由 785/358 降为 358/358；文档级 390/390；标题完整可读。

**未做**：自定义主题 CSS 不参与字号换算（作者手写 px 按原样生效，避免改变作者意图）；如需全站缩放另议。
