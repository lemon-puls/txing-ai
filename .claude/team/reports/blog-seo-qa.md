# QA：SEO 收尾（robots / sitemap / meta / JSON-LD）

- 结论：**PASS**（6/6，无 P0–P2）
- spec：`.claude/team/specs/blog-seo.md`
- 日期：2026-11-08
- 方式：curl（8083）+ 浏览器（CDP 9223 / 5174）

---

## 1. robots.txt

```
User-agent: *
Allow: /
Disallow: /admin

Sitemap: http://127.0.0.1:8083/sitemap.xml
```

状态 200；`/api/robots.txt` 404（未污染 API 前缀）。

## 2. sitemap.xml

- 状态 200，共 **50** 条 URL（原 41 条）。
- 新增 9 条知识库地址：`/wiki` 与 8 个 `/wiki/{slug}`。
- 博客部分（首页、归档、系列、标签、13 篇文章）保持原样。

## 3. 页面 head（浏览器实测）

| 页面 | title | description | canonical | JSON-LD |
|---|---|---|---|---|
| `/blog/rag-retrieval-quality` | RAG 的检索质量：从分块到重排 - 博客 | 摘要原文 | `…/blog/rag-retrieval-quality` | BlogPosting（可解析；image/url/datePublished/author 正确） |
| `/blog` | 博客 - Txing AI | 站点简介 | `…/blog` | — |
| `/wiki/docker-rabbitmq-deploy` | Docker 部署 RabbitMQ… - 知识库 | 摘要原文 | `…/wiki/docker-rabbitmq-deploy` | Article（可解析） |
| `/wiki` | 知识库 - Txing AI | 站点简介 | `…/wiki` | — |
| `/about` | 🐴 Txing AI（页面自身） | — | — | — |

- `og:image` 与 JSON-LD `image` 均为绝对地址（`http://127.0.0.1:5174/covers/ai-engineering.svg`）。
- 离开 SEO 页面后 `[data-seo-owner]` 节点数为 **0**，无残留。
- 控制台（error + unhandledrejection）0 error。

## 4. 工程

- `go build ./...`、`pnpm build`（32.99s）通过。
- 后端已用新二进制重启（8083）。

## 5. 观察项（P3）

1. 客户端注入的 og:* 对社交平台抓取不可见，需要服务端渲染才能生成分享卡片。
2. COS 封面对应的 image 是 1 小时签名 URL，长期稳定需公有读 + CDN。
3. 站内 SVG 封面在部分社交平台不被支持，可后续补位图。
