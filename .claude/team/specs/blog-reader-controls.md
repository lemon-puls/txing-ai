# Spec：阅读控件视觉升级（主题/字号选择器）+ 箭头图标化

> 状态：`done`（2026-11-08，QA 通过 + P2 修复复验；报告 `.claude/team/reports/blog-reader-controls-qa.md`）
> 负责人：`blog-director`
> 实施：`blog-ux-engineer`
> QA：`blog-qa-verifier`
> 日期：2026-11-08
> 来源：老板反馈（附截图）——①「主题切换、字号选择器比较简陋，需要切换美化，确保好看炫酷」②「多处用到了 ←、→ 这个图标不好看，可以换一个，可以到网上找」

---

## 1. 范围

仅博客公开端：
- `views/blog/Detail.vue`：顶部「主题」el-select + 「字号」el-popover（阅读设置面板）。
- 全部博客页面/组件中的文本箭头 `←` `→`（模板里的 UI 箭头；JS 注释里的 → 不动）。

约束：不新增依赖（`@element-plus/icons-vue` 已在 package.json，可用）；持久化纪律不变（只挂 `@change`，严禁 watch）；既有功能（主题分组/搜索、字号行距档位、恢复默认、移动端）全保留。

## 2. A. 主题选择器 → 视觉化主题面板

### 2.1 触发器（替换 el-select）

- 圆角胶囊按钮（与「字号」按钮同族）：**双色圆点**（主题主色实心 + 细环）+ 当前主题名 + 向下小箭头。
- 不再显示灰底「主题」前缀标签文字（悬浮 tooltip 提示「正文主题」即可）。
- 亮暗两套样式走 `--bp-*` / EP 变量；hover 边框提亮。

### 2.2 面板（el-popover，replace el-dropdown）

- 宽 ~300px，分组展示（内置主题 / 掘金主题 / 自定义主题），组名等宽小字大写风格。
- 每个主题 = 一行项：**主题色圆点**（24px 内的色点，取该主题 CSS 中第一个「有饱和度」的 hex 颜色；掘金主题 CSS 可从 `juejinThemes[key].style` 正则提取并 memoize；提不出则中性灰点）+ 主题名；当前主题打勾 + accent 描边。
- 主题多（~35 个掘金）：面板内容区 `max-height: 320px` 滚动；顶部提供轻量过滤输入（按名称/拼音首字母不做，只做子串匹配即可，placeholder「搜索主题」）。
- 动效：popper 默认过渡 + 选项 hover 底色 + 选中圆点光环（`box-shadow` ring）。
- 搜索逻辑沿用原 el-select `filterable` 的能力等价替换；自定义主题（API 拉取）也参与过滤。

### 2.3 行为不变

- `v-model="theme"` + `onReaderThemeChange` 原样保留（持久化挂 change，纪律同前）。
- 偏好 key `blog_reader_theme` 不变。

## 3. B. 字号/行距面板 → 可视化阅读设置

### 3.1 触发器

- 「字号」文本按钮 → **"Aa" 字形按钮**（同尺寸胶囊，等宽/衬线风格大写 A 小写 a），tooltip「阅读设置」。
- 桌面与移动端尺寸一致（按钮小，不占位）。

### 3.2 面板重设计（宽度 ~264–300px）

- **字号行**：可视化 A 阶梯 —— 四个可选「A」字形按档位字号渲染（15/16/18.5/20 的视觉尺寸），点击选择；选中项 accent 色 + 底部小圆点指示；下方 11px 灰字标注（小/标准/大/特大）。
- **行距行**：三档可视线条图标（三条横线，间距随档位变化 紧凑/标准/宽松），选中态同上；文字标注保留。
- 底部：`仅作用于文章正文` 提示 + 「恢复默认」链接（行为不变：`resetReadingPrefs` 删 key）。
- 触摸目标 ≥ 36px；`el-segmented` 移除，改为自定义 radio 语义（`role="radiogroup"` + `aria-checked`）。
- **持久化纪律**：仍然只在 `@change` 里 `persistReadingPrefs`；初始化赋值不得触发写盘（严禁 watch）。

## 4. C. 箭头图标化

### 4.1 新共享组件 `components/blog/BlogArrow.vue`

- 内联 SVG：水平线 + 箭头头部（如 `M4 12h15` + `m-6-6 6 6-6 6`），`stroke: currentColor`、`stroke-width 1.75`、圆头；`direction: 'left'|'right'`（默认 right）、`size`（默认 14）。
- 父级 hover 时箭头平移微动效（右箭头 +3px / 左箭头 -3px，200ms ease-out），由各使用处的 CSS 实现（`:deep` 或组件内 `transition` + 父 hover 选择器——注意 scoped 嵌套 `:deep()` 坑：规则必须写在顶层）。

### 4.2 替换点（全部 UI 文本箭头）

| 文件 | 位置 |
|---|---|
| `views/blog/index.vue` | 知识库 →、全部文章 →、浏览归档 →、先逛逛知识库 → |
| `views/blog/Detail.vue` | 查看系列 →、← 上一篇、下一篇 →、相关列表项 →、浏览知识库 →×2、← 返回博客 |
| `views/blog/Series.vue` | ← 全部文章、浏览全部文章 → |
| `views/blog/Tag.vue` | ← 全部文章、浏览全部文章 → |
| `views/blog/Archive.vue` | ← 全部文章、浏览博客 → |
| `components/blog/ArticleListRow.vue` | 行尾 ar-arrow → |

- JS 注释里的 `→` 不改。
- 箭头颜色继承文字色；链接 hover 时与文字一起变 accent。

## 5. 非目标

- 不动 AI 伴侣、TOC、灯箱、评论、密码/私密逻辑；不改后台；不做主题收藏/最近使用。

## 6. 验收标准

1. 主题面板：分组+搜索+色点+选中态正确；切换主题后正文立即生效且偏好持久（刷新保持）；~35 个主题滚动可用；亮暗两套无白底白字。
2. 阅读设置面板：A 阶梯与线条图标清晰；四档字号三档行距功能与旧版一致；恢复默认回基线；刷新后偏好保持；持久化纪律不变（默认态不落盘）。
3. 触发器：主题胶囊显示当前主题色点+名称；Aa 按钮 hover/active 态；两者与「归档/RSS」等链接视觉同族。
4. 箭头：全部替换后无残留文本箭头（grep 验证 UI 层）；hover 微动效；移动端不错位。
5. 响应式：390/768/1024/1440 无横向溢出；面板在移动端不贴边、可完整展示。
6. 回归：`pnpm build` 通过；控制台 0 error；文章页首屏请求数不增加。

## 7. 变更记录

| 日期 | 变更 |
|---|---|
| 2026-11-08 | 立项（老板截图反馈）；spec 就绪，派工 `blog-ux-engineer`。 |
| 2026-11-08 | 实现 `0cc43b3`；导演评审补修自定义主题圆点回落值缓存（`505c978`）。 |
| 2026-11-08 | QA 通过（PASS 4 / 部分通过 2 / FAIL 0，无 P0/P1；报告 `.claude/team/reports/blog-reader-controls-qa.md`）。 |
| 2026-11-08 | P2 修复：390 设置面板贴右边缘（Popper `preventOverflow` padding 16）、主题面板 ARIA（popover `role="dialog"` 由 EP 托管 `aria-haspopup/aria-expanded/aria-controls`，模板自绑无效已移除）、Aa 打开态（`is-open`）、亮色弹层次要文字/占位符对比度（局部压深 `#6b7280`，≈4.83:1）。 |
| 2026-11-08 | §2.2/§3.1 字面偏差经评审接受并以此为准：A 字形 13/15.5/18/20.5px（低档拉开视觉差）、档位标注 10.5px、移动端触发器 36px（触摸目标 ≥36，与 §3.2 一致；桌面 32px）。 |
