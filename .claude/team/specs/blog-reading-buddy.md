# Spec：侧边阅读进度「小书虫」（替换顶部横线）

> 状态：`in-progress`
> 负责人：`blog-director`
> 实施：`blog-ux-engineer`
> QA：`blog-qa-verifier`
> 日期：2026-11-08
> 来源：老板反馈（附截图）——「文章查看进度不要用顶部横线的方式，影响美观，可以在侧边（左或右）加一个进度动画插件，可以是可爱风格的，可以到网上找现成的。」

---

## 1. 范围

仅博客公开文章页 `views/blog/Detail.vue`：

- **删除**顶部固定横线进度条（`.reading-progress` 的模板、CSS、≤720 覆盖）。
- **新增**左侧边缘的纵向阅读进度组件 `components/blog/ReadingBuddy.vue`：一条细轨道 + 可爱小书虫随滚动下移，起点 0%、文末 100%。
- 复用现有 `progress`（0–100）状态与 `updateProgress`，不新增滚动监听、不改阅读布局。

非目标：点击轨道跳转/拖拽、其他页面、引入第三方依赖、改动 TOC/AI 悬浮钮、阅读进度数值语义变化。

## 2. 视觉与交互

### 2.1 轨道（左侧）

- 固定在视口左侧：`left: clamp(10px, 3vw, 36px)`；垂直居中偏上（`top: 18vh`），高度 `56vh`（≤720 用 `48vh`、`top: 22vh`）。
- 宽 3px、圆角；轨道底为「缝线感」点线（`repeating-linear-gradient`，低透明度 `--el-border-color-lighter` 或 `color-mix`），进度填充为 `--bp-accent` 渐变（末端混白/混主色），带柔和 glow。
- `pointer-events: none;`（纯展示），`aria-hidden="true"`。
- 暗色：轨道/填充走 EP 反转变量，保证可辨。

### 2.2 小书虫（cute mascot）

- 内联 SVG（不新增依赖；造型自研，参考社区 scroll-buddy 的「跟随提示物」思路，不复制受版权代码）。
- 结构：头部朝下的圆润小虫（3–4 节圆形身体 + 头部），头部有两只圆眼、粉色腮红、头顶一片小叶子；整体 ~22×34px（≤720 缩放 0.85）。
- 位置：轨道上的 `progress%` 处，`translateY(-50%)`；跟随滚动用 `top` 过渡（120–160ms linear），不抖动。
- 动画：
  - 轻微左右摇摆（±3°，2.4s ease-in-out 循环）；
  - 每 ~4s 眨眼一次（眼睛 scaleY 0.1 → 1，120ms）；
  - 到达 100% 时：小叶开出小花 / 出现 2–3 颗星星一闪（CSS），并保持「完成」笑脸；
  - `prefers-reduced-motion: reduce` 时关闭摇摆/眨眼/星星，只保留位置跟随。
- 亮色身体用暖白 + accent 描边，暗色可辨；阴影轻，不抢正文。

### 2.3 断点与遮挡

- 390/768/1024/1440 均显示；不入侵正文文字（只占左侧 padding 区）；与 TOC FAB、AI FAB（右下）无重叠。
- 页面无横向滚动；长文滚到底时小虫不越出轨道；短文章（无滚动）进度按 0% 处理，不闪烁。

## 3. 实现约束

- 新组件 props：`progress: Number`（0–100）；内部只做展示与 CSS 动画，不自己监听滚动。
- `Detail.vue` 模板移除顶部横线，挂 `<ReadingBuddy :progress="progress" />`（或等价）。
- 不新增依赖；不改 `blogMarkdown`/TOC/主题逻辑；控制台无新增 error。
- 现有 `updateProgress` 保持 passive 监听与既有逻辑；如需节流沿用 rAF 现有节奏。

## 4. 验收标准

1. 顶部横线彻底移除（模板/CSS 无 `.reading-progress`）；文章页滚动时左侧轨道与小虫从 0% 平滑到 100%，文末到顶。
2. 可爱细节可见：摇摆、眨眼、腮红、叶子；到 100% 有完成反馈；`prefers-reduced-motion` 下动画关闭且位置正确。
3. 390/768/1024/1440 亮/暗：小虫与轨道清晰可辨，不遮挡正文文字与顶栏、不与其他悬浮钮重叠，无横向滚动。
4. 纯展示：点击/拖选正文不受影响（`pointer-events:none`）；键盘/Tab 不被插入额外焦点。
5. 回归：TOC 悬浮钮/抽屉、AI 伴侣、图片灯箱、系列卡/上下篇、阅读设置与主题切换正常；控制台 0 error；首屏请求不增加。
6. `pnpm build` 通过。

## 5. 变更记录

| 日期 | 变更 |
|---|---|
| 2026-11-08 | 立项（老板截图反馈）；方案：左侧「小书虫」跟随进度，删除顶栏横线；派工 `blog-ux-engineer`。 |
