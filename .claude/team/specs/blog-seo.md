# Spec：SEO 收尾（robots.txt / sitemap 补知识库 / 页面 meta 与结构化数据）

> 状态：`done`（2026-11-08，API + 浏览器验收 PASS；报告 `.claude/team/reports/blog-seo-qa.md`）
> 日期：2026-11-08
> 来源：老板选定「SEO 收尾」批次

---

## 1. 现状

- `sitemap.xml` 已存在（41 条），但只含博客：文章/系列/标签，**没有任何知识库页面**。
- `robots.txt` 返回 404，没有指向 sitemap。
- 文章页只有 `document.title`，缺 description、canonical、结构化数据（JSON-LD）。

非目标：社交平台分享卡片（微信/Slack/Twitter 的抓取不执行 JS，需要服务端渲染，部署层不在本仓库）；hreflang；图片站点地图。

## 2. 方案

### 2.1 robots.txt（服务端）

根路径新增 `GET /robots.txt`：

```
User-agent: *
Allow: /
Disallow: /admin

Sitemap: {siteURL}/sitemap.xml
```

- `{siteURL}` 复用 `siteBaseURL(ctx)`：优先 `blog.site_url` 配置，否则按请求协议与 Host 推断。
- 与 `/sitemap.xml` 一样注册在根路由（不在 `/api` 前缀下）。

### 2.2 sitemap 补知识库

- 通过 `wikisvc.ResolveKBID(BlogKBKey())` 取公开知识库，再查 `wiki_pages`（`status=published`）。
- 有页面时追加 `/wiki` 与 `/wiki/{slug}`（`lastmod=update_time`）。
- 知识库未建或为空时跳过，不影响博客部分。

### 2.3 页面 meta 与 JSON-LD（客户端）

新增 `utils/seo.js`：`applySeo` / `clearSeo` / `absoluteUrl` / `articleJsonLd`，统一管理 description、canonical、og:* 与 `application/ld+json`，所有注入节点带 `data-seo-owner` 标记，页面卸载时整体清除。

| 页面 | title | description | canonical | JSON-LD |
|---|---|---|---|---|
| `/blog` | 博客 - Txing AI | 站点简介 | `/blog` | — |
| `/blog/:slug` | 文章标题 - 博客 | 摘要 | `/blog/:slug` | BlogPosting（headline/datePublished/dateModified/author/image/url） |
| `/wiki` | 知识库 - Txing AI | 站点简介 | `/wiki` | — |
| `/wiki/:slug` | 页面标题 - 知识库 | 摘要 | `/wiki/:slug` | Article |

相对封面转绝对 URL（og:image 与 JSON-LD 的 image 都要求绝对地址）。

## 3. 验收标准与结果

| # | 标准 | 结果 |
|---|---|---|
| 1 | `/robots.txt` 200，含 Allow/Disallow 与 Sitemap | PASS |
| 2 | sitemap 含知识库索引与页面 | PASS：50 条 URL，其中 9 条 `/wiki*` |
| 3 | 文章页 head 含 description/canonical/og/JSON-LD 且可解析 | PASS：title、desc、canonical、og:title/type/image、BlogPosting 全部正确 |
| 4 | 列表页与知识页同理 | PASS：`/blog`、`/wiki`、`/wiki/docker-rabbitmq-deploy` |
| 5 | 离开 SEO 页面后标签被清理 | PASS：`/about` 上 `data-seo-owner` 节点数 0 |
| 6 | 控制台 0 error、build 通过 | PASS：`pnpm build` 32.99s |

## 4. 变更记录

| 日期 | 变更 |
|---|---|
| 2026-11-08 | 新增 robots 路由、sitemap 补知识库、`utils/seo.js` 与四个页面接入；完成验收。 |

## 5. 观察项（P3）

1. og:* 由客户端注入，社交平台抓取不到；要让分享卡片生效需要服务端按路由渲染 meta（nginx/SSR），属部署侧改造。
2. JSON-LD 的 image 若为 COS 封面，指向的是 1 小时签名 URL；Google 抓取时可用，但长期稳定需要在结构化数据里改用固定地址（公有读/CDN 后即可）。
3. 文章页 og:image 使用站内 SVG 封面：部分平台的卡片不支持 SVG，后续可提供位图版本。
