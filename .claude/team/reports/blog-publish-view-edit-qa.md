# QA：发布后前往查看看 + 公开页作者编辑入口

- 结论：**PASS**（7/7）
- spec：`.claude/team/specs/blog-publish-view-edit-entry.md`
- 日期：2026-11-13
- 方式：API 实测 + 浏览器验收（CDP 9223 / 5174 / 8083）

---

## 1. 接口

| 场景 | 结果 |
|---|---|
| 匿名 `GET /api/blog/articles/:slug` | `canEdit` 字段缺失（omitempty），正文与原有字段不变 |
| 管理员 Token（lemon id=2）请求 920031（`author_id=1`，旧账号） | `canEdit: true`（历史作者已非管理员，视为当前管理员作品） |
| 管理员请求自己创建的文章 920056 | `canEdit: true` |
| 无效/过期 Token | 按匿名放行，不影响公开读 |
| 公开读可读性 | 匿名与登录返回的正文、封面、标签、系列等一致 |

## 2. 用户端公开页

| 场景 | 结果 |
|---|---|
| 管理员访问 920031 | 顶栏工具簇出现「编辑」胶囊（铅笔图标），位于主题选择器左侧 |
| 点击「编辑」 | 同标签跳转 `/admin/blog/editor/920031` |
| 匿名（临时移除 localStorage token/refreshToken/user-store 后刷新） | 按钮不渲染；恢复登录态后重新出现 |
| 暗色 | 主色 `rgb(64,158,255)`、深色底、可见描边，与阅读工具同族但不混淆 |
| 390 宽度 | 工具簇换行后「编辑」位于首行首位，高 36px，`scrollWidth=390` 无横向滚动 |
| 控制台 | 0 error |

## 3. 后台编辑器

| 场景 | 结果 |
|---|---|
| 已发布文章 920031 | 顶栏分隔线前常驻「查看文章」；点击新标签打开 `/blog/prompt-version-management` |
| 新文章点击「保存并发布」（有缺封面提示，选「仍然发布」） | 右上角通知「发布成功 / 文章已上线，可前往用户端查看效果。」+「前往查看」按钮 |
| 点击通知「前往查看」 | 新标签打开 `/blog/view-public-e2e-test`，标题、正文正确 |
| 发布后状态 | 状态标签「已发布」，顶栏出现「查看文章」 |
| 窄屏「更多」下拉 | 新增「查看文章」项（条件同顶栏） |
| 私密/草稿/归档 | 不显示查看文章入口（条件渲染） |

## 4. 清理

- 临时文章 920056 已软删除（`delete_time` 已写），公开接口不再返回；`blog_views` 对应行已清理。
- 浏览器登录态已恢复；主题恢复亮色；临时设备模拟已清除。
- 用户文章 920031 正文、状态与图表未受影响（仅重新发布临时文章，未触碰 920031）。

## 5. 构建

- `go build ./...`：通过（含 gofmt）。
- `pnpm build`：通过（35.81s，仅有既有 chunk 体积提示）。

## 6. 证据

`.claude/team/reports/evidence/`：
- `blog-public-edit-entry.png`（公开页「编辑」入口）
- `blog-public-edit-entry-dark.png`（暗色）
- `blog-public-edit-entry-390.png`（窄屏）
- `blog-publish-view-notice.png`（发布成功通知 + 前往查看）
