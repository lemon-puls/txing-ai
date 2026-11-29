# QA 报告：侧边阅读进度「小书虫」（替换顶部横线）

- 日期：2026-11-08
- 工作区：`/home/lemon/orca/workspaces/txing-ai/feat-blog`（worktree，分支 `feat/blog`）
- 被测实现：`72fde09 feat(blog): 侧边阅读进度小书虫——替换顶部横线`
- 评审基线：`.claude/team/specs/blog-reading-buddy.md` §4 验收 1–6 + 设计评审接受的 5 项偏差
- 结论：**不通过（Conditional）**。规格点名的 390/768/1024/1440 矩阵全部通过；但真实视口宽度 **1025–1080px** 出现轨道/小虫遮挡正文首字（P1），违反「不遮挡正文文字」，需修复后复验。

## 1. 环境

| 项 | 值 |
|---|---|
| 前端 | `http://127.0.0.1:5174`（Vite dev） |
| 后端 | `8083` |
| 浏览器 | `BU_CDP_URL=http://127.0.0.1:9223`，`BU_NAME=reading-buddy-qa` |
| 视口 | CDP `Emulation.setDeviceMetricsOverride`，DPR 1；每次改宽后 reload |
| 长文 | `/blog/sse-streaming-chat-api`（有 TOC、系列、推荐） |
| 短文 | `/blog/design-system-dark-mode`（1440×3000 视口下仍无可滚动高度） |
| 主题 | `localStorage.theme=light|dark` + reload；文章主题 `blog_theme=warm` |
| 测试数据 | 未写数据库；灯箱用 data-URI 图片注入 DOM，reload 后消失 |

## 2. 结论与逐项结果

| # | 验收项 | 结果 | 关键证据 |
|---|---|---|---|
| 1 | 顶部横线彻底移除；0–100% 平滑跟随，位置精度 ≤0.5% | PASS | 源码无 `.reading-progress`；DOM 数量 0；1440 下 0/25/50/75/100% 位置比例误差 ≤0.00015（约 0.015 个百分点），390 与 reduced-motion 同样通过；`reading-buddy-qa-{390,768,1024,1440}-*-{0,50,100}.png` |
| 2 | 可爱细节；100% 完成态；可回放；reduced-motion 关闭动画 | PASS | 摇摆 ±3°、眨眼 scaleY 0.12、腮红、叶子均可见；100% 开花+笑脸+3 星各闪 1 次，停留 2.4s 不重复；回退再回 100% 可重播；`reading-buddy-qa-zoom-{390,768}-{light,dark}-{sway-left,sway-right,blink-open,blink-closed,done,done-stars}.png`、`reading-buddy-qa-reduced-motion-{390,1440}.png` |
| 3 | 390/768/1024/1440 亮/暗：不与正文、页头、TOC FAB、AI FAB、灯箱、抽屉重叠；无横向滚动；不越界 | **FAIL（部分）** | 规格 4 个宽度全部通过；**1025–1080px 额外宽度出现正文首字遮挡**（P1-1）。4 个规格宽度下功能元素重叠面积均为 0；`overflowX=0`；轨道与虫体均在视口内 |
| 4 | 纯展示：`pointer-events:none`、`aria-hidden=true`、不插入 Tab 焦点、文本选择/链接正常 | PASS | 根节点 `aria-hidden=true`；组件子树可聚焦元素 0；`elementFromPoint` 命中正文；拖选 69 字符成功；系列卡链接可点击跳转 |
| 5 | reduced-motion：摆动/眨眼/星星关闭，位置仍精确 | PASS | `animationName` 对 `.rb-sway/.rb-eyes/.rb-star` 均为 `none`；花朵静态 `opacity:1`；位置比例误差 ≤0.00015。观察：嘴部 `opacity` 过渡 0.25s 未移除（终值 1） |
| 6 | 回归：TOC FAB/抽屉、AI 伴侣、灯箱、系列卡/上下篇、阅读设置、主题切换、顶栏明暗；控制台 0 error；首屏请求不增加 | PASS | 功能均正常；控制台 error 0；API 基线 5 个（themes/detail/series/view/recommendations），滚动期间新增 0；抽屉 z-index 2001、灯箱 3000，均高于小虫 9；证据见 §5 |
| 7 | 性能与构建：单个 passive scroll、无 timer/rAF 泄漏；`pnpm build` 通过 | PASS | 滚动监听数量 1 且 `passive=true`；idle 与滚动中 `setTimeout/setInterval/requestAnimationFrame` 计数 0；`pnpm build` 退出码 0（38.20s，仅既有 chunk 体积提示）；`go build ./...` 通过 |

汇总：**6 项 PASS / 1 项部分 FAIL**；P0 = 0，P1 = 1，P2 = 0，P3 观察项若干。

## 3. 缺陷

### P1-1：1025–1080px 视口下轨道/小虫遮挡正文首字

- 严重级：**P1**（真实用户可见的正文遮挡，直接违反验收标准「不遮挡正文文字」；窄区间、易通过缩放窗口规避，故不是 P0）
- 复现步骤：
  1. CDP 设置视口 `1050×900`，reload。
  2. 打开 `http://127.0.0.1:5174/blog/sse-streaming-chat-api`（亮/暗均可）。
  3. `window.scrollTo(0, 706)`，等待 ≥300ms。
  4. 观察左侧：轨道位于 x≈30.8–33.8，小虫头部右缘≈37.8；正文首字「流」起始 x=24。
- 实际结果：小虫头部与首字重叠约 **11.48px × 11.68px**；轨道与字形重叠约 3px。亮色、暗色均复现；1050 处同样压到文章封面左缘。
- 期望结果：轨道与小虫完全落在正文左侧空白区，任意视口宽度均不遮挡文本/封面。
- 宽度扫描（首字 x / 头部右缘 / 重叠）：

| 宽度 | 首字 x | 头部右缘 | 头部-文本重叠 |
|---|---|---|---|
| 1024 | 149.2 | 37.72 | 0（无 TOC 侧栏，正文居中） |
| 1025 | 24.0 | 37.77 | 11.03px |
| 1040 | 24.0 | ≈37.8 | 11.0px |
| 1060 | 29.2 | ≈37.8 | 9.62px |
| 1070 | 34.4 | ≈39.2 | 4.75px |
| 1075 | 36.8 | ≈39.3 | 2.46px |
| 1080 | 39.2 | ≈39.4 | 0.22px |
| 1090+ | — | — | 0 |

- 根因定位：桌面 TOC 侧栏在 `1025px` 出现，正文容器从居中切换为左对齐（padding 24px，首字 x 从 149.2 骤降到 24）；现有缩小规则只覆盖 `≤820px`，未覆盖 1025–1080 区间。
- 建议（QA 不修代码）：把缩小/左移规则扩展到约 1100px，或为 1025–1090 增加定向规则；更稳的做法是按正文左槽宽度定位并在槽宽 <44px 时隐藏/缩小。
- 证据：`reading-buddy-qa-1050-light-text-overlap.png`、`reading-buddy-qa-1050-light-text-overlap-zoom.png`、`reading-buddy-qa-1050-dark-text-overlap.png`、`reading-buddy-qa-1050-dark-text-overlap-zoom.png`、`reading-buddy-qa-1050-light-50-overlap.png`、`reading-buddy-qa-1080-light-text-overlap.png`、`reading-buddy-qa-1080-light-text-overlap-zoom.png`

## 4. 观察项（不阻塞）

- P3 浅色轨道底点线偏淡：对比度约 **1.30:1**（装饰元素，`aria-hidden`，截图可辨；若老板觉得“看不见”可提一档）。
- 对比度估算：暗色轨道底 **2.78:1**；暗色虫体描边 **8.75:1**；暗色眼睛/虫体 **13.08:1**；浅色虫体描边 **4.01:1**；浅色填充 **2.66:1**。
- P3 reduced-motion 下 `.rb-mouth` 仍有 `opacity 0.25s` 过渡（最终 1）；spec 只要求关闭摆动/眨眼/星星，功能无影响。
- 已接受偏差复核：100% 时虫体下半身伸出轨道约 **17px**（1440）、390 完成态星星探入正文 em-box **1.13px**、1440 虫体 22×34 偏精致、`z-index:9` 低于页头——均与 spec 变更记录一致。
- 矮视口（高度 <约 430px）0% 时虫体顶部会落到页头下方，靠 `z-index:9` 被页头盖住；这是偏差 ② 的预期行为，未发现视觉冲突。
- 100% 判定阈值为 `pct>=99.5`，会提前约 2px 进入完成态；对位置与观感无可见影响。

## 5. 证据

目录：`.claude/team/reports/evidence/`

- 主矩阵（24 张）：`reading-buddy-qa-{390,768,1024,1440}-{light,dark}-{0,50,100}.png`
- 细节/完成态（20 张）：`reading-buddy-qa-zoom-{390,768}-{light,dark}-{sway-left,sway-right,blink-open,blink-closed,done,done-stars}.png`
- reduced-motion：`reading-buddy-qa-reduced-motion-390.png`、`reading-buddy-qa-reduced-motion-1440.png`
- 短文章（max=0）：`reading-buddy-qa-short-1440x3000-0.png`
- 遮挡回归：`reading-buddy-qa-390-light-toc-drawer.png`、`reading-buddy-qa-390-light-ai-drawer.png`、`reading-buddy-qa-390-light-lightbox.png`
- 阅读设置/主题：`reading-buddy-qa-1440-light-reading-settings.png`、`reading-buddy-qa-390-dark-via-header-toggle.png`
- 缺陷证据：`reading-buddy-qa-1050-{light,dark}-text-overlap.png`、`reading-buddy-qa-1050-*-zoom.png`、`reading-buddy-qa-1050-light-50-overlap.png`、`reading-buddy-qa-1080-light-text-overlap*.png`

关键测量摘要：

- 位置精度：1440 下 0/25/50/75/100% 与 390、reduced-motion，比例误差 ≤0.00015；`top` 过渡 140ms。
- 快速甩动：20ms 时位置比例 0，220ms 时到 1（过渡 140ms 内完成，无落后）。
- 功能元素重叠：390/768/1024/1440 × 页头、TOC FAB、AI FAB、TOC 侧栏均为 **0 px²**。390 下 TOC 抽屉 `x=70.4, w=320`，不触及 x≈8–10 的轨道；AI 抽屉全宽覆盖小虫属弹层在上，正常。
- 横向滚动：所有测试宽度 `documentElement.scrollWidth == clientWidth`。
- 短文章：max=0 时 progress 恒 0、填充 0%、无 `is-done`，连续 10 次滚动尝试内联样式无变化、无闪烁。
- 请求：首屏 5 个业务 API，滚动期间新增 0。
- 定时器：idle 与滚动中 rAF/setTimeout/setInterval 计数均为 0。
- Tab/命中：组件子树可聚焦元素 0；`elementFromPoint` 在轨道处命中 `.blog-article`；文本拖选 69 字符；系列卡链接跳转成功。
- 控制台：干净 reload + 全流程交互后 `console.error` / `unhandledrejection` / `window.onerror` 均为 0。

## 6. 清理

- 未新增/修改文章、系列、标签、知识库数据；未写入 `blog_qa_logs`、`blog_views`。
- 灯箱测试图片为 DOM 注入的 data-URI，reload 后已消失；未写入 `public/`。
- localStorage 保持 `theme=light`、`blog_theme=warm`、`blog_reading=null`；未留下测试键。
- 已清除设备仿真（视口恢复 2048×1018 实际尺寸）。

## 7. P1 修复复验（2026-11-08，commit 3aa795c）

- 复验报告：**[`blog-reading-buddy-reverify.md`](./blog-reading-buddy-reverify.md)**
- 结论：**PASS**。亮/暗 23 个宽度 × 0/50/100%（100% 动画 9 帧）与正文文字、封面、TOC、顶栏、TOC FAB、AI FAB 的可见重叠均为 0；1025–1100 缩小档最小水平余量 4.92px，原始复现点（1050、scrollY=706）文字重叠 0；1100↔1101、1024↔1025 边界实时来回 resize 无重叠；390/768/1440 布局比例、reduced-motion、短文 max=0、完成态重放、请求数、控制台、`pnpm build` 均通过。
- 本报告 §3 P1-1 已关闭；§4 的 P3 观察项维持。复验另记录 2 条**存量** P3 观察（非本提交引入）：390 中间滚动档存在行盒级相交但像素级 0 字形覆盖；1101 去掉缩放后余量 3.5–4.4px 偏紧但无遮挡。
