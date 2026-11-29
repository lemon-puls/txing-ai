# QA：文章关系网络（迷你图谱 + 反向链接）

- 结论：**PASS**（7/7，无 P0–P2）
- spec：`.claude/team/specs/blog-article-graph.md`
- 日期：2026-11-10
- 方式：浏览器验收（CDP 9223 / 5174）+ 接口核对 + 测试数据自建/清理

---

## 1. 数据准备（临时）

创建并发布三篇互链文章（验收后已删除）：

| slug | 正文引用 |
|---|---|
| relation-test-a | `[[post:relation-test-b]]`、`[[wiki:rabbitmq]]` |
| relation-test-b | `[[wiki:docker]]`、`[[post:relation-test-a]]` |
| relation-test-c | `[[post:relation-test-a]]` |

详情接口返回：

- A：wiki=`[rabbitmq]`、posts=`[b]`、**backlinks=`[b, c]`**
- B：wiki=`[docker]`、posts=`[a]`、backlinks=`[a]`
- C：posts=`[a]`

## 2. 图谱（1440）

- 区块标题「关系网络」，图例：知识页 / 文章 / 引用本文。
- 节点：`知识页：RabbitMQ`（蓝）、`文章：关系图验收文章B`（灰）、`引用本文：关系图验收文章C`（紫、虚线连线），中心为 A。
- 点击「引用本文 C」→ `/blog/relation-test-c`。
- 聚焦第一个节点按 Enter → `/wiki/rabbitmq`。
- 暗色下连线、节点、文字均可辨。

## 3. 窄屏（390）

- SVG `viewBox` 自动切到 `0 0 380 300`，节点文字 11.5px（不再被缩到 5px），标签置于节点正下方。
- `document.scrollWidth - innerWidth = 0`，无横向滚动。

## 4. 清理与工程

- 测试文章 920043/920044/920045 已通过管理接口删除（软删除），公开文章数回到 13。
- `go build ./...`、`pnpm build`（33.37s）通过；后端已用新二进制重启（8083）。

## 5. 证据

`.claude/team/reports/evidence/`：`article-graph-1440-light.png`、`article-graph-1440-dark.png`、`article-graph-390-light.png`。

## 6. 观察点（P3）

1. 图谱依赖保存时抽取的双链，无双链的文章不显示。
2. 与下方文字列表信息重复（视觉概览 vs 文本扫描）。
3. 窄屏节点标题截断为 7 字，悬浮可看全文。
