# QA：封面存储改为「只存 key + 读取时现签」

- 结论：**PASS**（6/6；其中「外部封面在浏览器渲染」受本机网络限制无法肉眼验证，已用等价证据覆盖）
- spec：`.claude/team/specs/blog-cover-storage.md`
- 日期：2026-11-08
- 方式：单元测试 + API 实测（8083）+ 存量数据探针 + 浏览器（5174）

---

## 1. 存量问题确认（探针）

临时测试读取 `blog_articles.cover_url` 中带 `q-sign` 的记录：

```
title=Docker 部署 Rabbit…  expiresAt=2026-11-02T23:23:07+08:00  expired=true  now=2026-11-08T23:51
```

→ 库里存的确实是**已过期 6 天**的签名 URL，原审计结论成立。

私有桶验证：`https://static.ai.txing.vip/media/1793629387003-21778.jpg` → **403**（无签名不可访问）。

## 2. 单元测试

```
go test ./internal/service/blog -run 'TestCoverKey|TestResolveCoverURL'
PASS
```

覆盖：`""`、`/covers/a.svg`、首尾空格、`media/1.jpg`、带 query 的签名 URL、不带 query 的裸 URL、未配置 COS 客户端时的回退。

## 3. API 实测

- `GET /api/blog/articles?pageSize=50`：Docker 篇 `coverUrl` 已变为新签名 URL，`q-sign-time=1794152980;1794156580`，起点等于当前时间（现签，1 小时有效）。
- `GET /api/blog/articles/{slug}`：同样返回新签名 URL。
- 服务端请求该 URL：**200**，`content-length: 3926`。
- 其余文章封面为 `/covers/*.svg`，保持原样。

## 4. 浏览器

- 首页滚动到精选区：`covers/ai-engineering.svg`、`product-design.svg`、`knowledge-notes.svg` 均 `naturalWidth=286` → 前端图片渲染与占位逻辑正常。
- Docker 篇封面在浏览器中加载失败 → 占位生效（无破图、无 alt 文本）。

**环境限制**：本机 CDP Chrome 无法访问任何外网（`https://example.com/favicon.ico` 同样加载失败），因此 COS/CDN 图片无法在浏览器中肉眼验证；签名正确性以 API + 探针为准。真实浏览器环境不受此限制。

## 4.1 正文内插图

- 单测 `TestContentImageCanonicalAndPresign`：签名 URL → 稳定地址（去掉 `q-sign`）；稳定地址 → 现签（带 `q-sign` 且保留对象路径）；外链图片原样返回；未配置 COS 时原样返回。
- 集成测试 `TestContentImagePersistIntegration`（真实 MySQL，事务内执行并回滚）：
  - `Create` 后从库中读回：`content_md` 不含 `q-sign`（落库为稳定地址）
  - `toDetailVO` 返回的 `contentMd` 含 `q-sign`（读取现签）
  - 回滚后线上文章总数仍为 13，未留下测试数据
- RSS：`/api/blog/rss.xml` 200、13 条 item；正文输出前同样现签。
- 浏览器：文章页 1 个 h1、无新增图片、控制台 0 error；首页列表 10 行正常。

## 5. 工程

- `go build ./...` 通过；`gofmt` 无新增差异；后端已用新二进制重启（8083）。
- 前端无改动。

## 6. 观察项（P3）

1. 历史数据无需迁移：读取时自动提取 key 重签；下次在后台保存文章时落库值归一化为 key。
2. 正文内插图已接入同一策略（保存稳定地址 / 读取现签 / 外链不改写），历史正文无需迁移。
3. 若要彻底摆脱「每次现签」，可把封面前缀设为公有读并优先返回 CDN 固定地址（方案 A+B）。
