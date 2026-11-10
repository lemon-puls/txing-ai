# QA：博客菜单合并为同一目录

- 结论：**PASS**（6/6，无 P0–P2）
- spec：`.claude/team/specs/blog-admin-menu.md`
- 日期：2026-11-10
- 方式：浏览器验收（CDP 9223 / 5174，管理员会话）

---

## 1. 展开态（1440）

- 侧栏「博客」子菜单存在且默认展开（`is-opened`），子项：文章管理（`is-active`）、系列管理、主题管理、数据统计。
- 点击「数据统计」：路由 `/admin/blog/stats`，激活项为「数据统计」，面包屑「首页 / 数据统计」。

## 2. 折叠态

- 点击折叠按钮后侧栏宽 64px；hover「博客」弹出子菜单，四项完整显示。

## 3. 移动端（390）

- 打开抽屉导航：「博客」子菜单含四个子项，样式与桌面一致。

## 4. 标题一致性

- `/admin/blog` 面包屑「首页 / 文章管理」，页面标题「文章管理」，与菜单标签一致。
- 路由 meta 标题同步：数据统计 / 系列管理 / 主题管理。

## 5. 工程

- `pnpm build` 34.99s 通过；未改动任何业务数据。

## 6. 证据

`.claude/team/reports/evidence/admin-menu-blog-submenu.png`、`admin-menu-blog-collapsed.png`、`admin-menu-blog-mobile.png`。

## 7. 观察点（P3）

1. 编辑页为沉浸式布局（无侧栏），其菜单激活映射暂不体现。
2. 折叠态弹层为 EP 默认样式。
