# QA：知识库公开搜索（正文覆盖 + 通配符转义 + 标题优先）

- 结论：**PASS**（6/6，无 P0–P2）
- spec：`.claude/team/specs/wiki-search.md`
- 日期：2026-11-08
- 方式：API 实测（8083，新二进制）+ 浏览器验收（CDP 9223 / 5174）

---

## 1. API

`GET /api/wiki/pages?keyword=…&pageSize=10`：

| 关键词 | 改造前（推断） | 改造后 | 说明 |
|---|---|---|---|
| `3.13-management` | 0（仅正文含） | 3（Docker 部署 / RabbitMQ / RabbitMQ management 镜像） | 正文参与匹配 |
| `%` | 全部页面（通配符） | 0 | 通配符已转义 |
| `Docker` | 按更新时间 | 8，首条标题为「Docker」 | 标题命中优先 |
| `RAG` | 0 | 0 | 空结果正常 |
| `25672` | 2（摘要含） | 2 | 原有能力不退化 |

## 2. 浏览器

- 1440 `/wiki`：搜索 `3.13-management` → 3 张卡片，标题与 API 一致。
- 搜索 `%` → 0 卡片 + 空态「没有找到匹配的知识页」。
- 控制台（error + unhandledrejection 采集）0 error；无横向溢出。
- 证据：`.claude/team/reports/evidence/wiki-search-content-1440-light.png`。

## 3. 工程

- `go build ./...` 通过；`gofmt` 无新增差异；后端已用新二进制重启（8083）。
- 前端无改动，无需重新构建。

## 4. 观察项（P3）

1. 正文 LIKE 为全表扫描，页数上千需换 FULLTEXT（`sql/wiki_fulltext.sql`）。
2. 多词按整体子串匹配，未接布尔短语。
