# Spec：文章「复制链接」入口

> 状态：`done`（2026-11-08，QA 通过 PASS 6 / FAIL 0，无 P0-P2；报告 `.claude/team/reports/blog-share-link-qa.md`）
> 负责人：`blog-director`
> 实施：`blog-ux-engineer`
> QA：`blog-qa-verifier`
> 日期：2026-11-08
> 来源：博客模块持续打磨（导演自选）；对齐主流博客「分享/复制链接」阅读动作

---

## 1. 范围

仅博客公开文章页 `views/blog/Detail.vue` 顶栏工具簇（`.article-actions-tools`）：

- 在「正文主题」胶囊与「Aa」之后新增第三枚图标胶囊按钮：链接图标，点击复制当前文章 URL。
- 成功：图标切为对勾 1.6s，`title` / `aria-label` 变为「链接已复制」；失败：短暂显示「复制失败」，保持链接图标。
- 不新增依赖；不弹全局 toast（阅读端保持安静，沿用按钮自身反馈）。

非目标：Web Share API / 社交平台分享 / 二维码 / 分享统计 / 后台 / 其他页面。

## 2. 交互与实现

- 复制内容：`window.location.href`（当前地址即文章 URL；不拼接、不追加追踪参数）。
- `navigator.clipboard.writeText` 优先；不可用或 reject 时回退临时 `<textarea>` + `document.execCommand('copy')`。
- 成功后 1.6s 复位；连续点击重置计时器（清理旧 timer，`onBeforeUnmount` 兜底）。
- 原生 `<button type="button">`，图标 `Link` / `Check`（EP 全局注册，亦可在本文件显式 import）。
- 视觉与 Aa / 主题胶囊同族：`reader-pill-btn` 尺寸（桌面 32 / ≤720 36）、`currentColor` 图标、hover 提亮、`:focus-visible` 轮廓、暗色可辨。
- 复制失败不抛错、不写控制台 error（`console.warn` 可）。

## 3. 验收标准

1. 三个视口（390/768/1440）点击后剪贴板内容严格等于 `location.href`；图标变对勾、`aria-label=链接已复制`，1.6s 后复位。
2. 模拟 `navigator.clipboard.writeText` reject：走 textarea 回退仍能复制（或显示「复制失败」且页面无报错），状态可复位。
3. 375/390/768/1024/1440 顶栏工具簇不换行溢出、不横向滚动；暗色下按钮与图标可辨；`title` 悬浮提示正常。
4. 键盘可达：Tab 聚焦可见轮廓，Enter/Space 触发复制。
5. `pnpm build` 通过；控制台 0 error；文章首屏请求数不增加（纯前端）。

## 4. 变更记录

| 日期 | 变更 |
|---|---|
| 2026-11-08 | 立项；spec 就绪，派工 `blog-ux-engineer`。 |
| 2026-11-08 | 实现 `143167b`；QA 通过（PASS 6 / FAIL 0，无 P0-P2；报告 `.claude/team/reports/blog-share-link-qa.md`）。首屏基线更正：非系列 4 个 API（themes/detail/view/recommendations）、系列 5 个；点击复制前后请求数 +0。 |
