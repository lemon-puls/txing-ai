# 复验报告：侧边阅读进度「小书虫」P1 修复（1025–1080 正文遮挡）

- 日期：2026-11-08
- 工作区：`/home/lemon/orca/workspaces/txing-ai/feat-blog`（worktree，分支 `feat/blog`）
- 被复验修复：`3aa795c fix(blog): 小书虫避开 1025–1080 正文左槽`
- 原始缺陷：`.claude/team/reports/blog-reading-buddy-qa.md` §3 P1-1（1050 处头部/文字重叠 363.58px²）
- 复验方式：独立复测，不采信工程自测数据；仅报告，未改产品代码
- 结论：**PASS（P1-1 修复有效，未引入回归）**。亮/暗 23 个宽度 × 0/50/100% × 100% 动画 9 帧，小虫/轨道/星星与正文文字、封面、TOC、顶栏、TOC FAB、AI FAB 的**可见遮挡均为 0**。另记录 2 条存量 P3 观察项（非本提交引入，见 §5）。

## 1. 环境

| 项 | 值 |
|---|---|
| 前端 | `http://127.0.0.1:5174`（Vite dev，进程 1028903） |
| 后端 | `8083`（`/tmp/txing-blog-test`，cwd 为本 worktree） |
| 浏览器 | `BU_CDP_URL=http://127.0.0.1:9223`，`BU_NAME=reading-buddy-reverify`，Chrome 156，DPR=1 |
| 视口 | `Emulation.setDeviceMetricsOverride`，每次改宽后 `Page.reload`；DPR 1 |
| 长文 | `/blog/sse-streaming-chat-api`（含封面、正文 TOC、系列、推荐） |
| 短文 | `/blog/design-system-dark-mode`（1440×3000 下 max=0） |
| 主题 | 亮：`html` 无 dark 类；暗：`html.dark`；文章主题 `blog_theme=warm` |
| 测量 | `.rb-worm/.rb-rail/.rb-glow/.rb-sway/.rb-svg/.rb-star` + 正文全部文本节点 `Range.getClientRects()` + `.article-cover/.toc-aside/.nav-header/.toc-fab/.companion-trigger` 求交 |
| 像素复核 | 隐藏/显示 `.reading-buddy` 同 clip 截图（scale=2）差分，区分「行盒相交」与「字形墨迹被盖」 |

## 2. 修复点位确认

`3aa795c` 仅在 `ReadingBuddy.vue` 增加：

```css
@media (min-width: 1025px) and (max-width: 1100px) {
  .reading-buddy { left: 8px; transform: scale(0.82); transform-origin: left top; }
}
```

1025–1100 实测：`left=8px`、`scale .82`、`transform-origin: 0 0`；蠕虫（含 ±3° 摇摆 bbox）右缘 19.15–19.24px，正文左缘 24–49.2px，最小水平余量 **4.92px**（1025 处）。原始复现点 `scrollY=706`（1050）实测文字/功能重叠 **0**，余量 5.16px（亮）/5.18px（暗）。

## 3. 宽度扫描（独立复测）

评分口径：`文字/功能/横滚` = 与正文文本节点相交数 / 与封面·TOC·顶栏·FAB 相交数 / `scrollWidth-clientWidth`。100% 列为星星动画约 1.4s 内 9 帧的最大值。

### 3.1 亮色

| 宽度 | 0% | 50% | 100%（9 帧最大） | gap@50%（虫右→文字左） | 封面左缘 | 虫右缘 | transform |
|---|---|---|---|---|---|---|---|
| 1024 | 0/0/0 | 0/0/0 | 0/0/0 | 105.94 | 149.2 | 44.40 | none |
| 1025 | 0/0/0 | 0/0/0 | 0/0/0 | 4.92 | 24.0 | 19.15 | scale(.82) |
| 1030 | 0/0/0 | 0/0/0 | 0/0/0 | 5.01 | 24.0 | 19.21 | scale(.82) |
| 1040 | 0/0/0 | 0/0/0 | 0/0/0 | 5.04 | 24.0 | 19.21 | scale(.82) |
| **1050** | 0/0/0 | 0/0/0 | 0/0/0 | 5.38 | 24.4 | 19.19 | scale(.82) |
| 1060 | 0/0/0 | 0/0/0 | 0/0/0 | 10.93 | 29.2 | 19.24 | scale(.82) |
| 1070 | 0/0/0 | 0/0/0 | 0/0/0 | 15.38 | 34.4 | 19.19 | scale(.82) |
| 1080 | 0/0/0 | 0/0/0 | 0/0/0 | 20.18 | 39.2 | 19.19 | scale(.82) |
| 1090 | 0/0/0 | 0/0/0 | 0/0/0 | 26.11 | 44.4 | 19.22 | scale(.82) |
| 1100 | 0/0/0 | 0/0/0 | 0/0/0 | 30.93 | 49.2 | 19.24 | scale(.82) |
| 1101 | 0/0/0 | 0/0/0 | 0/0/0 | 4.37 | 50.0 | 46.71 | none |
| 1120 | 0/0/0 | 0/0/0 | 0/0/0 | 12.28 | 59.2 | 47.29 | none |
| 1150 | 0/0/0 | 0/0/0 | 0/0/0 | 27.33 | 74.4 | 48.17 | none |
| 1200 | 0/0/0 | 0/0/0 | 0/0/0 | 50.63 | 99.2 | 49.69 | none |
| 1280 | 0/0/0 | 0/0/0 | 0/0/0 | 90.67 | 139.2 | 49.70 | none |
| 1440 | 0/0/0 | 0/0/0 | 0/0/0 | 169.63 | 219.2 | 49.54 | none |

### 3.2 暗色

| 宽度 | 0% | 50% | 100%（9 帧最大） | gap@50% | 封面左缘 | 虫右缘 |
|---|---|---|---|---|---|---|
| 1024 | 0/0/0 | 0/0/0 | 0/0/0 | 105.13 | 149.2 | 44.40 |
| 1025 | 0/0/0 | 0/0/0 | 0/0/0 | 5.08 | 24.0 | 19.23 |
| **1050** | 0/0/0 | 0/0/0 | 0/0/0 | 5.32 | 24.4 | 19.15 |
| 1080 | 0/0/0 | 0/0/0 | 0/0/0 | 20.87 | 39.2 | 19.21 |
| 1100 | 0/0/0 | 0/0/0 | 0/0/0 | 30.95 | 49.2 | 19.24 |
| 1101 | 0/0/0 | 0/0/0 | 0/0/0 | 3.52 | 50.0 | 46.69 |
| 1440 | 0/0/0 | 0/0/0 | 0/0/0 | 169.88 | 219.2 | 49.69 |

补充：1025/1050/1100/1101/1440 亮色另做 5%–95%（步长 5%）逐档扫描，**全部 0/0/0**；1050 亮色在 worm 与列表项目标（36–40%）逐档截图，列表 marker 位于 x≈40，虫右 18.25，无重叠。控制台 `console.error/unhandledrejection/onerror` 全程 0。

## 4. 边界与回归

### 4.1 断点两侧

| 边界 | 结果 |
|---|---|
| 1024 | 无 TOC 侧栏，正文全宽居中；文字左 149.2，虫右 44.4，余量 105.9；TOC FAB 存在、无重叠 |
| 1025 | 进入缩小档；文字左 24，虫右 19.15，余量 **4.92px**；0 重叠 |
| 1100 | 缩小档；文字左 49.2，虫右 19.24，余量 30.9；0 重叠 |
| 1101 | 去掉缩放；文字左 50，虫右（含摇摆 bbox）46.71，余量 **4.37px**；0 重叠、0 墨迹覆盖 |
| 实时来回 resize | 1100↔1101、1024↔1025 各 6 次（不 reload）逐帧采样：所有帧 0 重叠、`overflowX=0`；断点切换为一次性位置跳变，无闪烁/瞬时重叠 |

结论：1101 去掉缩放后仍有正余量（最小 3.5–4.4px，像素级 0 墨迹覆盖）；1024→1025 与 1100→1101 两侧均无重叠。

### 4.2 回归抽测

| 项 | 结果 |
|---|---|
| 390（390×844） | 尺寸/位置与修复前规则一致：`left:8px; top:22vh; height:48vh; scale(.85)`；无横滚；0/50/100 文字重叠 0（中间档观察见 §5 P3-1） |
| 768（768×1024） | `left:8px; top:18vh(184.32); height:56vh(573.44); scale(.82)`；5%–95% 全部 0 重叠 |
| 1440 | `left:36px; top:18vh; height:56vh; transform:none`，默认布局未变；0 重叠 |
| reduced-motion @1050/1440 | `matchMedia=true`；`.rb-sway/.rb-eyes/.rb-star` 的 `animationName` 均 `none`；50% 位置精确（`50.0208%`），0 重叠；100% 花朵静态 `opacity:1`，0 重叠 |
| 短文 max=0（1440×3000） | `scrollHeight-innerHeight=0`；连续 10 次 `scrollTo` 后 `worm top=0% / fill=0% / is-done=false` 不变、无闪烁 |
| 完成态重放 | 100% → 50% → 100%：`rb-star-pop-*` 动画先出现、退到 50% 移除、再回 100% 重新 `running`（重放成立） |
| 首屏/滚动请求 | 系列文章基线 5 个 API（themes/detail/series/view/recommendations），滚动后仍 5 个，新增 0 |
| 控制台 | 全部宽度/主题/回归流程 `__qaErrs=[]` |
| `pnpm build` | 退出码 0（35.63s；仅既有 chunk >500kB 提示） |

## 5. 残余问题 / 观察项

无新增 P0/P1。以下为**存量**观察项，均非 `3aa795c` 引入：

- **P3-1（存量，390 中间滚动档行盒相交）**：390 下按 5% 步长扫描，20%/25%/60% 出现 `.rb-worm/.rb-sway/.rb-svg` 与正文行盒相交（最多 5 个文本矩形、约 52px²；水平 2.6–3.7px），15% 出现与封面向左缘相交（sway 3.39px×29.6px ≈ 110px²）。用「隐藏/显示小虫」像素差分（冻结动画、scale=2）复核：行盒内虫体 bbox 覆盖的深色字形像素为 8–15 个，但被虫体实际改写的字形像素 **0**——即虫体贴着首字/封面边缘，未盖住字形墨迹；0/50/100 采样未暴露，属原 QA 采样盲区。是否要对 390 再加一档缩小（如 .78）由总监按老板观感决定。
- **P3-2（余量偏紧，1101）**：去掉缩放的 1101 处虫体（含 ±3° 摇摆 bbox）距正文/封面左缘仅 3.5–4.4px；`drop-shadow(0 2px 3px)` 的柔光会再贴近约 1–2px，但像素级 0 墨迹覆盖，未构成遮挡。若后续视觉要求更宽松，可把缩小规则延伸到 1120 或改为按正文左槽宽度自适应。
- 原报告的 P3（浅色轨道对比度 1.30:1、reduced-motion 嘴部 opacity 过渡）不受本次修复影响，维持原结论。

## 6. 证据

目录：`.claude/team/reports/evidence/`

- 主证据：`reading-buddy-reverify-1050-{light,dark}.png`、`reading-buddy-reverify-{1025,1100,1101,1440}-light.png`，同名 `-zoom.png` 为 2× 局部放大。
- 原始复现点（scrollY=706，1050）：`reading-buddy-reverify-1050-{light,dark}-orig706.png`、`-orig706-zoom.png`（小虫在正文左槽外，轨道可辨）。
- 回归：`reading-buddy-reverify-390-light.png`、`reading-buddy-reverify-768-light.png`、`reading-buddy-reverify-{1050,1440}-light-reduced-motion.png`、`reading-buddy-reverify-short-1440x3000.png`。
- 存量观察：`reading-buddy-reverify-390-light-p{20,25,60}-overlap-zoom.png`、`reading-buddy-reverify-390-dark-p25-overlap-zoom.png`、`reading-buddy-reverify-390-light-p15-cover.png`、`reading-buddy-reverify-1050-light-bullet-p{36,37,38,39,40}.png`。

## 7. 清理

- 未新增/修改文章、系列、标签、知识库、草稿、AI 问答；`blog_views` 按 IP+日期去重，复验窗口（19:0x 之后）无新增行（最新行仍为 18:40）。
- localStorage 恢复 `theme=light`、`blog_theme=warm`；`blog_reading` 未触碰；未写 `sessionStorage`。
- 已 `Emulation.clearDeviceMetricsOverride`，恢复真实窗口尺寸。
- 测试脚本仅存 `/tmp/qa-rv/`，未入库。
