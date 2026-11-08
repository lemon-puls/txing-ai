# QA 报告：阅读控件视觉升级（主题/字号选择器）+ 箭头图标化

> QA：`blog-qa-verifier`；日期：2026-11-08
> 实施提交：`0cc43b3`（主题面板/阅读设置/箭头图标化）+ `505c978`（自定义主题圆点在 css 未就绪时拿到后重算）
> Spec：`.claude/team/specs/blog-reader-controls.md` 第 6 节 6 条
> 结论：**通过**（6 条验收中 4 条 PASS、2 条部分通过；两者均为 P2，无 P0/P1）

## 结论

- 主路径全部可用：主题面板（35 个选项、分组/搜索/色点/选中态/滚动/持久化）、阅读设置（四档字号/三档行距/恢复默认/持久化纪律）、箭头图标化、390/768/1024/1440 响应式、回归与构建。
- 无 P0/P1 缺陷；发现 5 条 P2（2 条为本轮 spec 验收项的部分偏差，3 条为低影响细节/可访问性）。
- 验收统计：**PASS 4 / 部分通过 2 / FAIL 0**；按「无 P0/P1 即通过」口径判定 **通过**。

## 环境

| 项 | 值 |
|---|---|
| 后端 | `127.0.0.1:8083`（feat-blog 工作区，`0cc43b3` + `505c978`） |
| 前端 | Vite `http://127.0.0.1:5174`（`VITE_PROXY_TARGET=http://localhost:8083`） |
| 浏览器 | Windows Chrome，CDP `http://127.0.0.1:9223`（browser-use） |
| 数据库 | MySQL `txing_ai`（127.0.0.1:3306） |
| 构建 | `go build ./...` 通过；`pnpm build` 通过（39.02s，仅既有 chunk 体积警告） |

## 测试数据与恢复

- 临时文章 2 篇：`910500 qa-rc-lightbox-1108`（灯箱）、`910501 qa-rc-password-1108`（密码篇）；临时图片 `qa-rc-img-1.png` / `qa-rc-img-2.png` 放 `static/frontend/public/`。
- 自定义主题场景未写 DB：用 CDP `Fetch` 拦截 `/api/blog/themes`，延迟 2s 返回一条 mock 自定义主题（名称「QA 玫瑰」，css 含 `#e11d48`），验证 `505c978` 的异步重算。
- 恢复核对：
  - `blog_articles` 910500/910501 及其 `blog_views`/`blog_links`/`blog_article_versions`/`blog_qa_logs` 已硬删；SQL 复查 0 行；`GET /api/blog/articles/qa-rc-lightbox-1108` 返回 `{"code":3,"msg":"not found"}`。
  - 两张临时图片已从 `public/` 删除。
  - localStorage 已恢复为 QA 前快照：`theme=dark`、`blog_theme=warm`、`blog_reading` 不存在；`sessionStorage` 中密码文章访问 key 已清；CDP 视口仿真已清。

## 逐项验收结果（对照 spec 第 6 节）

### 验收 #1：主题面板 — PASS

- **触发器**：胶囊按钮显示当前主题色点 + 名称（如 `warm` 的暖棕色点），与「Aa」/「归档」/「RSS」同族；hover 边框提亮。
- **分组**：内置主题 4 个（极简/编辑/技术/暖色）、掘金主题 31 个、自定义主题按 API 返回追加；组名为等宽小字大写风格。
- **色点**：实测 35 个选项、0 个回落灰点、30 个不同色值；选中项为 accent 描边 + 勾。
- **搜索**：子串过滤生效；无匹配显示空态；清空恢复全量。
- **滚动**：内容区 `max-height: 320px` 可滚动；滚到底点击最后一个主题可正常切换。
- **切换与持久化**：点击后正文立即生效（`data-theme` 变化）；reload 后保持；切到另一篇文章仍沿用全局 `blog_theme`。
- **亮暗**：亮色/暗色面板均无白底白字；暗色弹层背景与文字走 EP 暗色变量。
- **自定义主题异步修复（`505c978`）**：拦截并延迟 2s 返回时，首帧触发器圆点为回落灰 `rgb(156,163,175)`、名称为 key；拿到 mock css 后圆点重算为 `rgb(225,29,72)`（`#e11d48`）、名称显示「QA 玫瑰」，自定义分组同步出现并处于选中态。刷新复现同样通过。

证据：`reader-controls-qa-theme-panel-1440-light.png`、`-1440-dark.png`、`-1024-light.png`、`-768-light.png`、`-390-light.png`、`reader-controls-qa-theme-switched-1440-light.png`、`reader-controls-qa-custom-theme-before-api-1440.png`、`-after-api-1440.png`、`-group-1440.png`、`-panel-1440.png`。

### 验收 #2：阅读设置面板 — PASS

- **A 阶梯**：四档字号 小/标准/大/特大，点击切换；选中项 accent 色 + 底部圆点；下方档位标注保留。
- **行距**：三档线条图标（紧凑/标准/宽松），间距随档位变化；选中态一致。
- **功能与旧版一致**（computed 实测）：
  - 桌面基线 17px / 31.45px（=17×1.85）；390 基线 16px / 28.8px（=16×1.8）。
  - 字号：小 15px、标准=基线、大 18.5px、特大 20px；390 下按 1.8 行高换算。
  - 行距：紧凑 1.65、标准=基线、宽松 2.0。
- **恢复默认**：点击后 `blog_reading` key 被删除，正文回到基线；刷新后仍无 key。
- **刷新保持**：显式选择后 reload，档位与正文尺寸原样恢复。
- **持久化纪律**：无快照打开文章、初始化赋值路径均不写盘；只有显式 `@change`/点击才写入；默认态不落盘。
- **作用域**：设置仅作用于 `.article-main` 正文，header/meta/aside 不跟随。

证据：`reader-controls-qa-settings-panel-1440-light.png`、`-1440-dark.png`、`-1024-light.png`、`-768-light.png`、`-390-light.png`、`-390-dark.png`。

### 验收 #3：触发器 — 部分通过（P2-2 / P2-3）

- **主题胶囊**：色点 + 当前主题名 + 下箭头，PASS；与「归档/RSS」链接视觉同族，PASS。
- **「Aa」按钮**：hover 有样式，PASS；面板打开时无 active/open 态（主题触发器有 `.is-open` 光环 + 箭头旋转，Aa 无变化），FAIL（P2-3）。
- **可访问性**：设置面板 `role="radiogroup"` 与每个 `role="radio"` 的 `aria-checked` 可读，PASS；主题面板的 `aria-haspopup="listbox"` 在模板中声明但运行时被 Element Plus `ElPopperTrigger` 移除（role 非 tooltip 时 `ariaHaspopup=undefined` 并 `removeAttribute`），`aria-expanded` 也不存在，FAIL（P2-2）。radiogroup/aria-checked 不受影响。

证据：`reader-controls-qa-triggers-1440-light.png`、`-1440-dark.png`。

### 验收 #4：箭头图标化 — PASS

- `grep` 模板层无残留 UI 文本箭头 `→`/`←`（JS 注释除外）；全部替换为 `BlogArrow` 内联 SVG（`currentColor`）。
- hover 微动效：右箭头 `translateX(+3px)`、左箭头 `translateX(-3px)`，200ms ease-out；颜色随链接变 accent。
- 移动端 390 箭头不换行、不错位；列表行箭头在 ≤720 隐藏，符合既有行为。
- 备注：`ArticleListRow` 的箭头沿用改动前 `translateX(-4px) → 0` 的淡入滑动，不是 spec 的统一 ±3px 悬停位移；视觉一致，记录为差异项 N1。

证据：`reader-controls-qa-arrows-index-1440-light.png`、`-index-390-light.png`、`-archive-1440-light.png`、`-tag-1440-light.png`、`-detail-390-light.png`、`reader-controls-qa-series-nav-1440-light.png`、`-hover-1440-light.png`、`-390-light.png`。

### 验收 #5：响应式 — 部分通过（P2-1）

- **无横向溢出**：390 / 768 / 1024 / 1440 下 `documentElement` 与主要容器 `scrollWidth-clientWidth` 均为 0。
- **主题面板**：390 下 x=16、宽 304，左右均有安全边距，可完整展示。
- **设置面板**：390 下 x=102、宽 288，右边缘恰好 390（0px 边距），圆角贴屏边、视觉上被裁；违反 spec「面板在移动端不贴边」；FAIL（P2-1）。768/1024/1440 正常。
- 两个面板在 390 均不超出视口，内容可完整滚动/点击。

证据：上述 width 各面板截图（含 `reader-controls-qa-settings-panel-390-light.png`）。

### 验收 #6：回归 — PASS

- **构建**：`go build ./...` 通过；`pnpm build` 通过（39.02s）。
- **控制台**：干净刷新后 `__qaErrs=[]`；各页面累计 0 error。
- **首屏请求数**：文章详情首屏业务 API 3 个——详情、阅读计数 `/view`、推荐接口；均为改动前既有端点，本轮未新增首屏请求类型。
- **TOC**：≤1024 FAB 与抽屉正常（390 实测 320×844、10 项、点击跳转/关闭）。
- **灯箱**：打开/翻页/端点/三路关闭/滚动锁恢复正常。
- **系列卡与上下篇**：系列卡、上一篇/下一篇导航正常，箭头方向正确。
- **密码文章**：正确密码可解锁并正常阅读。
- **暗色**：主题面板/设置面板/正文暗色可读，无白底白字。

证据：`reader-controls-qa-toc-drawer-390.png`、`reader-controls-qa-lightbox-1440.png`、`reader-controls-qa-password-unlocked-1440.png`。

## 缺陷分级

### P0 / P1

无。

### P2

**P2-1（验收 #5）390 阅读设置面板贴右边缘**
- 现象：390 视口下设置面板 `x=102, width=288`，右边缘 = 390，圆角/描边贴屏边并被裁切；主题面板正常（x=16, width=304）。
- 期望：移动端两侧留边距、完整展示（spec 第 6.5 条）。
- 影响：视觉瑕疵，不阻塞操作。
- 复现：390 视口打开文章 → 点「Aa」。
- 建议：设置面板定位/宽度计算与主题面板统一（`min(288px, calc(100vw - 32px))` 之外还需约束 popper 左右偏移）。

**P2-2（验收 #3）主题触发器弹出语义对读屏不可读**
- 现象：模板声明 `aria-haspopup="listbox"`，运行时被 Element Plus `ElPopperTrigger` 移除；`aria-expanded` 也不存在。
- 期望：读屏可获知「有弹出层、当前展开/收起」。
- 影响：仅可访问性；鼠标/触屏用户无感。
- 复现：打开文章，检查 `.theme-trigger` 的 ARIA 属性。
- 建议：不要依赖 `ElPopperTrigger` 注入，改为在按钮上自行维护 `aria-haspopup`/`aria-expanded`（或给 popover trigger 指定 role=tooltip 以外的受支持语义）。

**P2-3（验收 #3）「Aa」触发器面板打开时无 active/open 态**
- 现象：主题触发器打开时有 `.is-open` 光环与箭头旋转；Aa 按钮在面板打开期间外观不变。
- 期望：spec 第 6.3 条要求 Aa 具备 hover/active 态。
- 影响：低；仅状态反馈缺失。
- 复现：打开文章 → 点「Aa」。
- 建议：给 Aa 增加与主题触发器一致的 `.is-open` 样式。

**P2-4（视觉/可访问性）亮色次要文字与占位符对比度不足**
- 现象：亮色下面板组名/档位标注/行距名称用 `--el-text-color-placeholder` `#909399` 落在白底，约 3.08:1；搜索框 placeholder `#a8abb2` 约 2.3:1，低于 WCAG AA 4.5:1。暗色对应 5.75 / 4.68，达标。
- 影响：弱视用户阅读困难；普通用户可读。
- 建议：亮色次要文字改用 `--el-text-color-secondary`（`#606266`）或加深；占位符同步加深。

**P2-5（spec 字面偏差，低影响）视觉尺寸与文案字号微差**
- A 阶梯字形实测约 13/15.5/18/20.5px（spec 写 15/16/18.5/20）；档位标注 10.5px（spec 11px）；移动端触发器 36px、桌面 32px（spec 第 3.1 条写桌面/移动同尺寸）。
- 影响：纯视觉，不改变功能；记录供设计裁决。
- 建议：若严格对齐 spec，微调三个值；否则更新 spec 文案。

## 备注（非缺陷）

- **N1**：`ArticleListRow` 行尾箭头沿用改动前的 `-4px → 0` 淡入滑动，不是本轮统一的 ±3px hover 位移；视觉一致，未作为缺陷。
- **N2**：掘金主题共 31 个（内置 4 个，总选项 35），spec 的「~35 个掘金」为近似表述；功能无影响。
- **N3**：既有掘金授权主题在暗色下正文低对比属主题数据问题，非本轮引入。
- **N4**：`Fetch` 拦截被中断时页面可能记录一条 `[blog] load themes failed` 的 console.error；撤销拦截并干净刷新后为 0，属测试手法残留，不计产品缺陷。

## 环境限制（非缺陷）

- **E1**：遮挡窗口会冻结 transition/rAF；截图与 hover 断言前需 `activate_tab` + 连发截图泵帧 + `document.getAnimations().forEach(a=>a.finish())`。
- **E2**：`Emulation.setDeviceMetricsOverride` 不派发 `matchMedia` change；响应式断点断言需 reload 或真实窗口 resize。
- **E3**：共享浏览器 tab 可能被其他会话重挂到 `about:blank`，每次 CLI 调用先 `switch_tab` 到目标 tab。
- **E4**：DB 当前无自定义主题（`GET /api/blog/themes` 返回空），`505c978` 的异步场景用 CDP `Fetch` mock 验证；mock 未写库。

## 证据清单（`.claude/team/reports/evidence/`，前缀 `reader-controls-qa-`）

| 文件 | 内容 |
|---|---|
| reader-controls-qa-theme-panel-1440-light.png | 主题面板 @1440 亮色（分组/色点/选中态） |
| reader-controls-qa-theme-panel-1440-dark.png | 主题面板 @1440 暗色 |
| reader-controls-qa-theme-panel-1024-light.png | 主题面板 @1024 |
| reader-controls-qa-theme-panel-768-light.png | 主题面板 @768 |
| reader-controls-qa-theme-panel-390-light.png | 主题面板 @390（x=16，宽 304） |
| reader-controls-qa-theme-switched-1440-light.png | 切换主题后正文即时生效 |
| reader-controls-qa-custom-theme-before-api-1440.png | 延迟接口首帧：圆点回落灰 |
| reader-controls-qa-custom-theme-after-api-1440.png | 接口返回后：圆点重算为 #e11d48 |
| reader-controls-qa-custom-theme-group-1440.png | 自定义主题分组与选中态 |
| reader-controls-qa-custom-theme-panel-1440.png | 含自定义主题的完整面板 |
| reader-controls-qa-settings-panel-1440-light.png | 阅读设置 @1440 亮色（A 阶梯 + 行距线条） |
| reader-controls-qa-settings-panel-1440-dark.png | 阅读设置 @1440 暗色 |
| reader-controls-qa-settings-panel-1024-light.png | 阅读设置 @1024 |
| reader-controls-qa-settings-panel-768-light.png | 阅读设置 @768 |
| reader-controls-qa-settings-panel-390-light.png | 阅读设置 @390（P2-1：右边缘贴屏） |
| reader-controls-qa-settings-panel-390-dark.png | 阅读设置 @390 暗色 |
| reader-controls-qa-triggers-1440-light.png | 触发器同族视觉 @1440 亮色 |
| reader-controls-qa-triggers-1440-dark.png | 触发器 @1440 暗色 |
| reader-controls-qa-arrows-index-1440-light.png | 首页箭头 @1440 |
| reader-controls-qa-arrows-index-390-light.png | 首页箭头 @390 |
| reader-controls-qa-arrows-archive-1440-light.png | 归档页箭头 @1440 |
| reader-controls-qa-arrows-tag-1440-light.png | 标签页箭头 @1440 |
| reader-controls-qa-arrows-detail-390-light.png | 详情页箭头 @390 |
| reader-controls-qa-series-nav-1440-light.png | 系列上下篇导航 @1440 |
| reader-controls-qa-series-nav-hover-1440-light.png | 系列导航 hover（箭头位移） |
| reader-controls-qa-series-nav-390-light.png | 系列导航 @390 |
| reader-controls-qa-toc-drawer-390.png | TOC 抽屉回归 @390 |
| reader-controls-qa-lightbox-1440.png | 灯箱回归 @1440 |
| reader-controls-qa-password-unlocked-1440.png | 密码文章解锁回归 |

## QA 后修复与复验（导演，2026-11-08）

| 缺陷 | 处理 | 复验 |
|---|---|---|
| P2-1 390 设置面板贴右边缘 | 两个 popover 统一 `:popper-options` 给 `preventOverflow` 左右 padding 16 | 390：设置面板 `x=87, right=375, w=288`（留 15–16px），主题面板 `x=16, right=320`；`scrollWidth=390` 无横滚。1440：主题 `right=889`、设置 `right=939` 正常 |
| P2-2 触发器 ARIA 被 EP 移除 | popover 加 `role="dialog"`，由 EP `ElPopperTrigger` 托管 `aria-haspopup="dialog" / aria-expanded / aria-controls`；移除模板里无效的 `aria-haspopup="listbox"` | 390：主题触发器 `haspopup=dialog, expanded=true, controls=el-id-…`，弹层 `role=dialog`；完整 mousedown/mouseup/click 外部关闭后 `expanded=false`。Aa 同（`haspopup=dialog`，关闭态 `expanded=false`） |
| P2-3 Aa 无打开态 | `v-model:visible` + `:class="{ 'is-open': settingsPanelVisible }"` | Aa 打开时 class 含 `is-open`（桌面/390 均验证） |
| P2-4 亮色小字对比度 | 两个弹层内 `html:not(.dark)` 局部覆盖 `--el-text-color-secondary/placeholder: #6b7280`（≈4.83:1）；暗色不动 | 亮色 `.step-name` 计算色 `rgb(107,114,128)`，占位符变量 `#6b7280` |
| P2-5 spec 字面偏差 | 评审接受现值为准（A 阶梯视觉差、标注 10.5、移动 36px 触摸目标），已记入 spec §7 | 无代码变更 |

另：`getThemeDotColor` 的回落值缓存已在 QA 前由导演修复（`505c978`），QA 用延迟 2s 的 Fetch mock 复现并确认通过。

构建：`pnpm build` 通过（35.8s，仅既有 chunk 体积警告）。
