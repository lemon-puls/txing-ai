# Spec：编辑器图片库（复用已上传图片）

> 状态：`done`（2026-11-08，浏览器验收 PASS；报告 `.claude/team/reports/blog-media-library-qa.md`）
> 日期：2026-11-08
> 来源：老板选定「B1 图片库复用」

---

## 1. 问题

编辑器插图只能现传现用：同一张图在多篇文章里使用要反复上传，封面用过的图也无法在正文复用。

## 2. 方案

### 2.1 后端

- `utils.COSClient.ListObjects(prefix, marker, limit)`：基于 COS `Bucket.Get`（`Prefix/Marker/MaxKeys`）列出对象，返回 key/大小/修改时间与续页游标。
- `blog.Service.ListMedia(prefix, marker, limit)`：
  - 只允许 `blog/`（编辑器插图）、`media/`（封面/站点图）、`image/`（通用图片）三个目录，避免把整个桶暴露给后台；
  - 只保留图片扩展名（jpg/jpeg/png/gif/webp/svg/avif/bmp），列表里混入的非图片对象最多多扫 4 页补齐；
  - 每项现签下载 URL，后台缩略图可直接预览。
- 新接口 `GET /api/admin/blog/media?prefix=blog/&marker=&limit=48`（管理端）。

### 2.2 前端

- 新增 `MediaLibraryDialog.vue`：目录切换（文章插图 / 站点图片）、文件名筛选、缩略图网格、加载更多、空态。
- 编辑器顶栏新增「图片库」按钮（移动端在「更多」下拉里），选择图片后：
  - 通过 CodeMirror `replaceSelection` 插入到**光标位置**（拿不到编辑器实例时追加到末尾）；
  - 插入的是 `![文件名](现签 URL)`，保存时由正文图片规则自动转成稳定地址。

## 3. 验收标准与结果

| # | 标准 | 结果 |
|---|---|---|
| 1 | 图片库能列出已上传图片（两个目录） | PASS：`blog/` 返回 2 张（png/jpg），`media/` 返回多张（含封面） |
| 2 | 切换目录重新加载 | PASS：「站点图片」列出 `media/` 下图片 |
| 3 | 选择图片后插入到正文 | PASS：正文出现 `![1783157738532-21625](https://static.ai.txing.vip/media/…q-sign…)`，对话框关闭（overlay `display:none`） |
| 4 | 空态 / 筛选 | 目录无图片时显示「这个目录还没有图片」；筛选框按文件名过滤（本次目录有图，空态由代码路径覆盖） |
| 5 | 目录白名单 | `prefix` 非白名单值返回错误（仅 blog//media//image/） |
| 6 | 构建与清理 | PASS：`go build`、`pnpm build` 33.51s；测试后未新增文章（总数仍 13），本地草稿已清理 |

## 4. 变更记录

| 日期 | 变更 |
|---|---|
| 2026-11-08 | 新增 COS 列表能力与 `/api/admin/blog/media`；新增图片库对话框与编辑器入口；插入走光标位置；完成浏览器验收。 |

## 5. 观察项（P3）

1. 缩略图直接使用原图 URL（无缩略图服务）：大图目录会多耗流量，后续可接 COS 图片处理参数。
2. 「加载更多」用 COS marker 续页，跨页去重未做（同一图不会重复，除非翻页时目录变化）。
3. 封面仍走上传组件，暂未接入图片库；后续可复用同一对话框。
