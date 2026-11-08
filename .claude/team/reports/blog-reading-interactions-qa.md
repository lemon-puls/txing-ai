# QA：阅读交互补漏（搜索 chip / 弹层键盘焦点 / FAB 避让）

- 结论：**PASS**（3 项功能 + 回归全部通过，无 P0–P2）
- 被测实现：`16e6d90`（`views/blog/index.vue`、`views/blog/Detail.vue`、`components/blog/AiCompanion.vue`）
- spec：`.claude/team/specs/blog-reading-interactions.md`
- 审计原问题：`.claude/team/reports/blog-ux-audit-2026-11-08.md` P2-3 / P2-6 / P2-7
- 日期：2026-11-08
- 方式：人工直接浏览器验收（browser-use / CDP 9223；前端 5174、后端 8083）

---

## 0. 测试环境注意

- **隐藏 tab 会冻结 CSS 过渡**：`activate_tab` 后 `document.visibilityState` 仍可能为 `hidden`，导致 popper 停在 `opacity:0` 的 `enter-from` 类、看起来像「关闭后残留透明层」。本报告所有结论均在 `Page.bringToFront` + `Emulation.setFocusEmulationEnabled` 使 `visibilityState=visible` 后取得；实测可见状态下关闭后 `display:none`、尺寸 0×0。
- CDP 键盘事件在非前台 tab 不激活原生 button（Enter/Space 均无 click）；前台状态下 Enter 正常。真实键盘不受影响。
- `/wiki` 无 AiCompanion 实例，FAB 项 N/A。

## 1. 搜索关键词 chip（P2-3）— PASS

| 场景 | 结果 |
|---|---|
| 390 输入 `SSE` + Enter → 收起 | chip `搜索：SSE` 可见（x=207,y=258,101×31），结果 3 篇 |
| 点击 chip（程序化 click；坐标点击在移动仿真下有命中偏差） | 结果 3→13、chip 移除、输入框收起、URL 无 `keyword`、焦点回 `.search-toggle` |
| 键盘聚焦 chip + Enter（前台 tab） | 同清除链路通过，焦点回搜索按钮 |
| 深链 `/blog?keyword=SSE` @390 | chip 直显、结果 3 篇；@768 输入框常驻可见，chip 数量 0 |
| 回归 | year/month 深链与清除逻辑未动；桌面行为不变 |

证据：`reading-interactions-qa-chip-390-light.png`、`-chip-390-dark.png`、`-chip-deeplink-390-light.png`、`-chip-open-390-light.png`、`-chip-ellipsis-390-light.png`、`-chip-longkw-390-light.png`（后四张来自中断 QA 的同一实现自测）。

## 2. Aa / 主题弹层键盘焦点（P2-6）— PASS

1440、前台可见 tab，真实 CDP 键盘事件：

| 步骤 | 结果 |
|---|---|
| Tab 聚焦 Aa → Enter | 焦点进入第一个档位 `.scale-step`（A 小），`aria-expanded=true` |
| ArrowDown | 焦点/选中移至 A 大，正文 `font-size:18.5px`，`blog_reading={"fs":"lg"}` 落盘 |
| End | 移至 A 特大 |
| Esc | 面板 `display:none`、`aria-expanded=false`，焦点回 Aa 触发器 |
| 主题面板 Enter | 焦点进入「搜索主题」输入框 |
| Tab | 焦点进入第一个主题选项「极简」 |
| ArrowDown | 移至「编辑」 |
| Space | 选中 `editorial`（`data-theme` 同步），面板关闭，焦点回主题触发器 |
| 主题面板 Esc | 关闭并归还焦点（可见状态下 `display:none`） |
| 鼠标路径回归 | 点「暖调」正常应用并关闭；Aa 点「特大」应用（面板保持展开，符合非模态行为） |

证据：`reading-interactions-qa-aa-panel-focus-1440-light.png`、`-aa-panel-lg-loose-1440-light.png`。

## 3. 移动端 FAB 避让（P2-7）— PASS

390×844，按 FAB 驻留位矩形（顶部缓存）与 `.ar-title/.ar-summary/.ar-foot/.bp-pagination`（6px 呼吸）求交：

| scrollY | FAB | 实际 rect | 若显示的理论重叠 |
|---|---|---|---|
| 0 / 1000 / 2000 / 3000 | 显示 | 104×48 | 0 |
| 3200 | 隐藏（`is-fab-hidden is-fab-gone`，display:none） | 0×0 | 595px²（摘要） |
| 3400–4600 | 隐藏 | 0×0 | 3824–5325px²（摘要） |
| 4800–5000 | 隐藏 | 0×0 | 3497–3679px² |
| 5140（页底） | 隐藏 | 0×0 | 25px²（分页） |
| 5140→3000 上滚 | 恢复显示 | 104×48 | 0 |
| 3000→3600 下滚 | 再次隐藏 | 0×0 | — |
| 点击 FAB | 抽屉打开（390 宽），Esc 关闭、焦点回触发器、body 解锁 | — | — |

- 1440：scrollY 0/1500/2500/2898（页底）FAB 均保持显示，未参与避让（宽屏探测生效）。
- 页底隐藏为工程已记录的保护性取舍（分页距驻留位 4px），本次复核确认分页可点击、无遮挡。

证据：`reading-interactions-qa-fab-visible-390.png`、`-fab-hidden-390.png`。

## 4. 回归与工程 — PASS

- TOC sticky：1440 scrollY=800 时 aside `position:sticky`、y=96；当前章节高亮 1 项、`aria-current` 1 项；点击目录后标题 top=88（不被顶栏遮挡）。
- 390 TOC 抽屉：可打开（4 项），当前高亮同步，overlay 可关闭。
- 控制台：独立 error/unhandledrejection 采集下，390 搜索/清除/FAB 流程与 1440 主题/Aa/TOC 流程均 0 error。
- 横向溢出：390/768/1440 均为 0（`scrollWidth-innerWidth ≤ 0`）。
- 首屏请求：无新增（纯前端改动）。
- `cd static/frontend && pnpm build`：通过（35.88s，仅既有 chunk 体积提示）。

## 5. 观察项（P3，不阻塞）

1. 页底 FAB 保持隐藏（距分页 4px），与 spec「接近底部保持完整」的取舍已记录；若产品希望页底常显，可把分页移出遮挡列表。
2. FAB 离场 240ms 动画、入场瞬时（工程为规避隐藏 tab 定时器节流所致），实测无闪烁。
3. 主题面板隐藏后 EP 在 `persistent` 下保留 DOM，但可见环境下为 `display:none`、不拦截点击；隐藏 tab 下出现的透明层为测试假象。
4. 搜索 chip 仅窄屏（≤720）渲染；768 输入框常驻，故无 chip 属预期。

## 6. 结论

三项交互补漏均按 spec 实现并通过浏览器验收；键盘链路、移动端滚动避让与既有阅读功能无回归。可以结项。
