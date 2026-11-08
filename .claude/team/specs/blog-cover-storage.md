# Spec：封面存储改为「只存 key + 读取时现签」

> 状态：`done`（2026-11-08，API/单元测试 PASS；浏览器受本机网络限制，见 QA）
> 日期：2026-11-08
> 来源：审计 P1-3（封面签名 URL 失效）与老板关于「COS 签名 URL 长期策略」的确认（选 A）

---

## 1. 问题

- 编辑器上传封面时，前端拿到的是**下载预签名 URL**（`sign_expire: 3600`，1 小时），并把它直接存进 `blog_articles.cover_url`。
- 过期后该 URL 失效（桶为私有读，去掉签名参数直接 403），封面丢失，只能靠占位图遮盖。
- 实测存量数据：Docker 篇的封面 URL 签名有效期至 `2026-11-02 23:23`，已过期。
- 对比：about-me 模块的做法是「落库只存 COS key，读取时现签」，博客是唯一把会过期 URL 落库的模块。

## 2. 方案（老板选择 A：只存 key + 读取时现签）

1. **保存归一化** `coverKey(raw)`：
   - `/covers/x.svg` → 原样（仓库静态资源）
   - `https://static.ai.txing.vip/media/a.jpg?...`（历史签名 URL / 裸 URL）→ `COSKeyFromURL` 提取 `media/a.jpg`
   - `media/a.jpg`（已是 key）→ 原样
   在新建与更新文章两处使用。
2. **读取签名** `resolveCoverURL(raw)`：
   - 空 → 空；站内路径 → 原样
   - key → `GenerateDownloadPresignedURL` 现签（有效期沿用 `sign_expire`）
   - 未配置 COS 或签名失败 → 退回存库值，避免把裸 key 返回给前端造成 403
   在 `toBriefList`（列表/推荐/后台列表）与 `toDetailVO`（详情）统一调用。
3. **COS 客户端注入**：`blogsvc.NewService(db, cosClient...)` 变参保留旧调用；controller 从 gin context 的 `cos`（全局中间件已注册）取客户端。
4. **历史数据**：无需 SQL 迁移——读取时自动提取 key 并重签；下一次在后台保存文章时，落库值会被归一化成 key。

非目标：文章正文内插图（Markdown 里的图片 URL 仍可能落签名链接，当前 13 篇均为 0 张，另记跟进）；知识库源文件（已有现签逻辑）；桶策略调整。

## 3. 验收标准与结果

| # | 标准 | 结果 |
|---|---|---|
| 1 | 保存签名 URL / 裸 URL 时落库为 key | PASS：`TestCoverKey`（签名 URL、裸 URL、静态路径、已是 key、空值、首尾空格） |
| 2 | 未配置 COS 时不返回裸 key | PASS：`TestResolveCoverURLWithoutCOS` |
| 3 | 读取时返回新签名 URL | PASS：API 返回 `q-sign-time` 起点 = 当前时间，服务端请求 200 |
| 4 | 历史过期 URL 可恢复 | PASS：Docker 篇存量 URL 签名已过期（2026-11-02），读取后返回新签名 |
| 5 | 私有桶确认 | PASS：去掉签名参数访问返回 403 |
| 6 | 前端静态封面渲染不受影响 | PASS：首页 `covers/*.svg` `naturalWidth=286` |

## 4. 变更记录

| 日期 | 变更 |
|---|---|
| 2026-11-08 | 新增 `service/blog/cover.go`（归一化/现签）；保存与读取路径接入；controller 注入 COS 客户端；补两个单元测试。 |

## 5. 观察项（P3）

1. 本机浏览器无法访问任何外网（`example.com` 图片同样加载失败），因此外部封面无法在浏览器里肉眼验证；签名正确性以 API + 单元测试为准，静态封面渲染已单独验证。
2. 所有封面每次列表请求都会现签（本地 HMAC，无网络开销）；若后续接入 CDN 公有读，可优先返回固定 CDN 地址。
3. 正文内插图仍是签名 URL（当前 0 张）；若开始使用，需要同样的「存 key + 读取时替换」处理。
