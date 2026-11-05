# 移动端顶部导航与暗色验收 — QA 报告

- 日期：2026-11-06
- Spec：`.claude/team/specs/blog-mobile-nav.md`
- 结论：**PASS**（公开站 HeaderLayout；AdminLayout 按老板决策留 P2）

## 环境

| 项 | 值 |
|---|---|
| 前端 | `http://localhost:5174`（Vite，代理 `8083` 最新后端） |
| 浏览器 | Windows Chrome CDP `9223`（共享会话）；375/1440 视口模拟 |
| 数据 | 无写入；仅切换本地主题后已恢复原值 |

## 验证结果

| 检查项 | 结果 |
|---|---|
| 375 宽度 | 无横向滚动（scrollWidth=375=innerWidth）；横排导航隐藏、汉堡显示 |
| 桌面 1440 | 8 项顺序/文案不变，横排 flex、汉堡隐藏 |
| 抽屉 | 打开后有 8 项；当前项「博客」高亮且 `aria-current="page"` |
| 滚动锁 | 打开时 `body.el-popup-parent--hidden` 存在 |
| 关闭 | 关闭按钮/遮罩/Esc 关闭，`aria-expanded=false` |
| 主题切换 | 头部日/月按钮切到深色，`html.dark=true`、`localStorage.theme=dark` |
| 深色直达 | 深色状态下直接刷新 `/blog`，仍为深色且无横向滚动 |
| 控制台 | UX 隔离环境监听 window.error/unhandledrejection/console.error，均为空 |

补充：UX 工程师用独立 headless Chrome（`BU_NAME` + 9224）完成了 320/375/390/960/961/1440、抽屉焦点陷阱、六条关闭路径、嵌套路由高亮等 28 项自测，并已释放环境。

## 遗留 / 环境限制

1. **iOS Safari 真机**（滚动锁、安全区、动态地址栏）未实测，只能桌面模拟。
2. **首帧白闪**：已验证 `html.dark` 在 DOMContentLoaded 前存在且启动页为深色，但未做逐帧截图证明。
3. `--el-border-color-lighter` 在暗色下未映射，本轮在暗色块用 `--el-border-color-light` / 局部变量规避；更彻底修复需改 `stores/theme.js` 或引入 EP dark css-vars，超出本轮范围。
4. 后台 `AdminLayout` 移动端按决策留 P2，未验证。
5. 浏览器自动化在**后台标签**下会因 rAF 暂停导致 Vue 抽屉/路由过渡停留；`activate_tab` 后正常，属自动化环境现象。
