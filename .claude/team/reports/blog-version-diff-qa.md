# 文章版本对比视图 — QA 报告

- 日期：2026-11-07
- Spec：`.claude/team/specs/blog-version-diff.md`
- 结论：**PASS**（验收项全部通过；QA 过程中发现并修复 2 个 P1，见「发现与修复」）

## 环境

| 项 | 值 |
|---|---|
| 后端 | 最新二进制 `/tmp/txing-blog-test`，`-port 8083`；`go build ./cmd/main.go` 通过 |
| 前端 | Vite dev `http://localhost:5174`（`VITE_PROXY_TARGET=http://localhost:8083`）；`pnpm build` 通过（36.26s，仅既有 chunk 体积警告） |
| 浏览器 | Windows Chrome 156 + CDP 9223；页面内直接驱动 |
| 数据 | 文章 8《Docker 部署 RabbitMQ…》已有 v1–v6 六个快照，内容差异集中在 v3→v4（+1 行）与 v1→v2（大改） |
| 鉴权 | 手工铸造 admin JWT 注入 `token` / `refreshToken` / `user-store` |

## API 冒烟

| 检查 | 命令 | 结果 |
|---|---|---|
| 版本列表 | `GET /api/admin/blog/articles/8/versions` | PASS：`code=0`，6 条，不含 `contentMd`（保持轻量） |
| 版本详情 | `GET .../versions/17` | PASS：`data` 含 `id/articleId/title/summary/contentMd/version/createTime`，`contentMd` 2725 字符 |
| 版本不属于该文章 | `GET /api/admin/blog/articles/7/versions/17` | PASS：`{"code":3,"msg":"not found"}` |
| 版本不存在 | `GET .../versions/99999` | PASS：`{"code":3,"msg":"not found"}` |
| 恢复 | `POST .../versions/:id/restore`（经 UI） | PASS：先自动留存当前服务器内容快照，再覆盖标题/摘要/正文 |

## UI 验收

| 检查项 | 结果 |
|---|---|
| 默认对比 | PASS：旧=最新快照 v6、新=当前稿；内容一致时居中「当前稿与此版本内容一致」，不渲染空 diff |
| 点列表行对比 | PASS：选 v4 后 `正文 1 处改动 · +1 行 / −0 行`，1 行 `is-add`，双 gutter 行号正确 |
| 无变化版本 | PASS：v5 与当前稿内容哈希相同（v5/v6 只差发布时间），显示「正文无变化」 |
| ⇄ 交换 | PASS：交换后 `+0 行 / −1 行`，`is-del` 1 行；旧侧变「当前稿」时恢复按钮禁用并提示「先在左侧选择要恢复的版本」 |
| 改动跳转 | PASS：`0/1` → 点 ↓ → `1/1`；Alt+↑/↓ 与按钮一致（焦点在 select/input 时不拦截） |
| 任意两版 | PASS：当前稿 vs v2 显示 `17 处改动 · +9 行 / −32 行`，122 行渲染 |
| 快速切换竞态 | PASS：连续点两行 + ⇄，最终选择与 diff 一致，无旧响应覆盖；错误监听为 0 |
| 恢复确认（dirty=false） | PASS：普通确认，文案含「恢复什么/不恢复什么/已发布立即可见」三要素 |
| 恢复确认（dirty=true） | PASS：三选一（先保存当前稿再恢复·推荐 / 放弃修改并恢复 / 取消）+ 脚注「未保存的修改不会被备份」 |
| 恢复执行 | PASS：Toast「已恢复到 v4；恢复前的内容已存为新快照」；编辑器正文 2725→2724；列表新增 v7 且默认「最新快照 → 当前稿」 |
| 恢复可逆 | PASS：再选 v7 恢复，正文回到 2725；恢复后 `detailCache` 清空、列表刷新 |
| 入口守卫 | PASS（代码+实测）：`rewritePending` 时「版本」按钮 disabled + tooltip；pending 时打开弹窗会被父组件拦截提示 |
| 空态 | PASS（代码路径）：无快照时按发布状态给出两种空态文案，不渲染 diff |
| 暗色 | PASS（修复后）：选中行、翻页按钮、恢复确认框均正常；见证据 |
| ≤900px | PASS：弹窗转 fullscreen、隐藏左列，旧/新下拉仍在，统计条与底部按钮完整 |
| 控制台 | PASS：`error` / `unhandledrejection` / `console.error` 监听均为 0 |

## 发现与修复（本轮 QA 内闭环）

### P1-1 编辑器“未保存”误报，连带版本对比语义错误

- 现象：直接打开文章、未做任何编辑，顶栏就显示「未保存」；版本弹窗把当前稿标成「当前稿 · 含未保存修改」，于是每次恢复都走三选一确认，且副提示声称“取编辑器内存中的内容”。
- 根因：`MarkdownInput`（bytemd）挂载时会把同一份内容回传一次 `update:modelValue`，`@update:model-value="markDirty"` 无条件置脏。实测 `form.contentMd` 与服务器内容 2725 字符完全相等、`dirty=true`。
- 修复：`BlogEditor.vue` 引入**基线快照**（`baselineSnapshot` + `snapshotOfForm()` + `syncBaseline()`），`markDirty()` 改为与基线比较；`loadArticle` / 保存成功 / 新建页初始化时同步基线。
- 复验：打开文章无「未保存」；弹窗显示「当前稿 · 已保存」且无黄色提示条；新建页输入标题→脏、清空→不脏。

### P1-2 暗色下选中版本行与翻页按钮“白底白字”

- 现象：暗色主题下，左侧选中行整行白底 + 白字，`↑ / ↓` 变成两个空白白块。
- 根因：本项目主题把 `--el-color-primary-light-9` 固定为浅色、`--el-fill-color-blank` 为 `#fff`，未随暗色反转；组件直接使用了这两个变量。
- 修复：`VersionHistoryDialog.vue` 增加 `html.dark` 覆盖——选中行改用 `color-mix(primary 18%, transparent)`，翻页按钮改用 `--el-fill-color-light` / `--el-border-color-light`。
- 复验：选中行 `rgba(64,158,255,.18)` + 浅色文字，按钮深色底浅色箭头；恢复确认框同样正常。

## 已知限制 / 备注（不阻塞）

1. 版本列表不做裁剪：仓库现状保留全部快照（spec 1.1 事实 #3），文章 8 已有 6 条；长文多次发布后列表会变长。`LARGE_DOC_LINES` 只控制 diff 折叠，不控制版本数。
2. ≤900px 只做了视口模拟（CDP `Emulation.setDeviceMetricsOverride`）：fullscreen 切换依赖 `matchMedia` change 事件，模拟环境下「变宽还原」事件不稳定，实机窗口缩放不受影响；验证后已 reload 恢复。
3. 后台编辑器页面本身未做移动端适配（顶栏按钮在 800px 会挤成两行），属既定 P2 待办，不是本功能引入。
4. 版本详情接口未做按文章 `status` 的额外限制（管理端鉴权已足够）；草稿文章没有快照，天然不会出现。

## 测试数据清理

QA 的恢复流程会真实产生快照（这是设计行为）。测试后已把文章 8 的当前内容恢复为原 v6 内容（2725 字符），并删除本次 QA 产生的两条重复快照（v7=原 v6 内容、v8=原 v4 内容），版本序列回到 v1–v6。

## 证据

- `.claude/team/reports/evidence/vhd-restore-confirm.png`：dirty 三选一确认（亮色）
- `.claude/team/reports/evidence/vhd-mobile.png`：800px 全屏布局
- `.claude/team/reports/evidence/vhd-dark-before.png` / `vhd-dark-fixed.png`：暗色修复前后
- `.claude/team/reports/evidence/vhd-dark-restore.png`：暗色恢复确认
