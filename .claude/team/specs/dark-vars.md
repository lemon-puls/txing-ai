# Spec：全站暗色变量补齐（EP dark css-vars）

> 状态：`review`（实施完成，QA 回归中）
>
> 负责人：`blog-director`；QA：`blog-qa-verifier`
> 日期：2026-11-08
> 关联 backlog：P2 — 全站暗色变量补齐
> 来源：阅读端移动体验 QA 观察项（`blog-reader-mobile-qa.md` P2 备注：el-popover 暗色白底为全站通病）

---

## 1. 问题

项目未引入 Element Plus 官方暗色变量，而 `stores/theme.js` 手写暗色变量时只覆盖了 bg/text/border-light/fill-light/menu 等少数项，遗漏：

- `--el-bg-color-overlay`（popover/dropdown/dialog 底色）→ 暗色下弹层白底；
- `--el-border-color-lighter`（分割线）→ 暗色下近白细线；
- `--el-mask-color`（遮罩）→ 沿用亮色值。

此前各组件只得逐个打补丁（`VersionHistoryDialog.vue`、`Detail.vue` 阅读设置等）。

## 2. 方案

`static/frontend/src/main.js` 在 `element-plus/dist/index.css` 之后引入：

```js
import 'element-plus/theme-chalk/dark/css-vars.css'
```

- 官方 dark css-vars 仅在 `html.dark` 下生效；`theme.js` 在 `documentElement` 上内联的 `--el-bg-color: #141414`、主色及 `--el-color-primary-light-*` 仍优先，因此既有暗色观感不变；
- 缺失项获得官方暗色值：overlay `#1d1e1f`、border-lighter `#363637`、mask `#000c` 等；
- 亮色模式无 `html.dark`，完全不受影响。

## 3. 非目标

- 不改 `stores/theme.js` 的既有变量与主色算法（`--el-color-primary-light-*` 在暗色下仍为白色混合，历史组件已按 color-mix 规范处理）；
- 不重构 `styles/dark.scss`；
- 不逐个删除组件内的既有暗色补丁（保留无害，后续可清理）。

## 4. 验收标准

1. 暗色：popover / select 下拉 / dialog / message-box / drawer / toast 背景为深色、文字浅色；分割线为 #363637 系；
2. 亮色：以上组件保持原样（overlay 白、边框浅灰）；
3. 主要页面（公开博客列表/详情/知识库、后台控制台/博客列表/编辑器/知识库/用户/渠道）暗色下无白底白字、无浅底浅字；
4. 控制台 0 error；`pnpm build` 通过。

## 5. 变更记录

| 日期 | 变更 |
|---|---|
| 2026-11-08 | 引入官方 dark css-vars（`405e391`）；director 预验暗色 popper `rgb(29,30,31)`、popover `#141414`、下拉项文字 `#e5eaf3`，亮色 overlay `#fff` |
| 2026-11-08 | 派发跨页面亮/暗回归 QA（报告 `.claude/team/reports/dark-vars-qa.md`） |
