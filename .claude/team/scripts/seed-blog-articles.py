"""一次性种子脚本：创建 3 个系列 + 12 篇测试文章并发布。

前置：
  1. 后端运行在 :8083，且已把管理员 JWT 写入 /tmp/blog-admin-token
     （HS256 secret 见 runtime/config.yaml jwt_secret，claims: userId/role=1/iss=txing-ai/exp）；
  2. 系列/文章 slug 唯一 —— 本脚本不可重复执行，重跑前先删除测试系列与文章。
封面素材：static/frontend/public/covers/*.svg（随仓库提交）。
发布时间、浏览量、阅读时长在脚本执行后用 SQL 调整为分散值（见 README/提交说明）。
"""
import json, urllib.request, time

BASE = "http://localhost:8083"
TOKEN = open("/tmp/blog-admin-token").read().strip()

def api(path, method="GET", body=None):
    data = json.dumps(body).encode() if body is not None else None
    req = urllib.request.Request(BASE + path, data=data, method=method)
    req.add_header("Authorization", "Bearer " + TOKEN)
    if data:
        req.add_header("Content-Type", "application/json")
    with urllib.request.urlopen(req) as r:
        return json.loads(r.read().decode())

# --- 系列 ---
series_defs = [
    ("ai-engineering", "AI 工程实践", "从接口、路由到可观测性，记录把 AI 能力做成产品的工程细节。", 1),
    ("knowledge-notes", "知识库笔记", "关于笔记、双链与个人知识管理的实践与思考。", 2),
    ("product-design", "产品与设计", "信息架构、设计系统与克制的视觉表达。", 3),
]
series_ids = {}
for slug, title, desc, order in series_defs:
    res = api("/api/admin/blog/series", "POST", {"title": title, "slug": slug, "description": desc, "sortOrder": order})
    series_ids[slug] = res["data"]["id"]
    print("series", slug, series_ids[slug])

C = {
    "ai": "/covers/ai-engineering.svg",
    "notes": "/covers/knowledge-notes.svg",
    "design": "/covers/product-design.svg",
    "obs": "/covers/observability.svg",
}

articles = [
    {
        "slug": "sse-streaming-chat-api",
        "title": "用 SSE 构建可靠的流式对话接口",
        "summary": "流式输出已经是 AI 产品的默认体验。相比 WebSocket，SSE 更轻：它建立在普通 HTTP 之上，天然适配网关、鉴权和日志体系。本文整理一套可落地的实现与四个生产细节。",
        "series": "ai-engineering", "order": 1, "theme": "technical", "cover": C["ai"],
        "tags": ["AI", "工程实践", "SSE"], "featured": True,
        "content": """# 用 SSE 构建可靠的流式对话接口

流式输出已经是 AI 产品的默认体验。相比 WebSocket，SSE 更轻：它建立在普通 HTTP 之上，天然适配网关、鉴权和日志体系。

## 为什么是 SSE

- 单向：服务端到客户端，够用；
- 自动重连：浏览器原生 `EventSource` 支持；
- 可穿透代理：只要允许长连接即可。

> 需要双向实时控制时再考虑 WebSocket，不要为了“技术先进”增加复杂度。

## 一个最小实现

```go
func stream(c *gin.Context) {
    c.Header("Content-Type", "text/event-stream")
    c.Header("Cache-Control", "no-cache")
    c.Header("Connection", "keep-alive")

    for chunk := range upstream {
        fmt.Fprintf(c.Writer, "data: %s\\n\\n", chunk)
        c.Writer.Flush()
    }
}
```

## 生产环境的四个细节

1. **心跳**：每 15 秒发一次注释行，避免中间设备因空闲断开；
2. **取消**：监听 `ctx.Done()`，客户端离开后立刻停止上游请求；
3. **错误帧**：用 `event: error` 区分业务错误与网络错误；
4. **重放**：给事件加 `id`，断线后可用 `Last-Event-ID` 续传。

## 结语

流式接口的难点不在协议，而在错误处理与资源释放。把这些边界处理干净，SSE 足以支撑绝大多数对话场景。
""",
    },
    {
        "slug": "multi-model-routing-fallback",
        "title": "多模型路由：优先级、权重与降级策略",
        "summary": "一个模型不够用，十几个模型又会把调用逻辑弄乱。路由层要解决的是：在成本、延迟和成功率之间做动态取舍，并且在失败时优雅降级。",
        "series": "ai-engineering", "order": 2, "theme": "minimal", "cover": C["ai"],
        "tags": ["AI", "工程实践", "架构"], "featured": False,
        "content": """# 多模型路由：优先级、权重与降级策略

一个模型不够用，十几个模型又会把调用逻辑弄乱。路由层要解决的是：在成本、延迟和成功率之间做动态取舍，并且在失败时优雅降级。

## 路由的三层结构

1. **渠道层**：同一模型可能来自多个供应商，按优先级和权重分组；
2. **模型层**：业务只声明能力（长上下文、工具调用、视觉），不关心具体实现；
3. **回退层**：主渠道失败后按顺序尝试备用渠道，并记录失败原因。

## 权重与优先级

优先级决定“先试谁”，权重决定“同优先级怎么分流”。一个常见的组合是：

| 优先级 | 渠道 | 权重 |
| --- | --- | --- |
| 1 | 主供应商 | 80 |
| 1 | 备用供应商 A | 20 |
| 2 | 备用供应商 B | 100 |

主供应商稳定时，80% 的流量走它；出现连续错误后自动熔断，把流量整体切到下一优先级。

## 失败处理顺序

- 超时：立即重试同优先级的下一个渠道；
- 429：退避后重试，同时降低该渠道权重；
- 5xx：熔断 30 秒，记录到可观测面板；
- 鉴权失败：直接跳过，不重试。

## 结语

路由不是静态配置，而是一套运行时策略。把每次选择与结果记录下来，才有依据持续调整权重。
""",
    },
    {
        "slug": "observable-agent-workflow",
        "title": "从零设计一个可观测的 Agent 工作流",
        "summary": "工作流跑起来容易，出了问题难查。本文从节点执行、事件流与耗时统计三个角度，拆解一套能够回答“为什么慢、为什么错”的可观测设计。",
        "series": "ai-engineering", "order": 3, "theme": "technical", "cover": C["obs"],
        "tags": ["Agent", "可观测性", "工程实践"], "featured": False,
        "content": """# 从零设计一个可观测的 Agent 工作流

工作流跑起来容易，出了问题难查。本文从节点执行、事件流与耗时统计三个角度，拆解一套能够回答“为什么慢、为什么错”的可观测设计。

## 每个节点都要有身份

节点执行日志至少包含：`nodeId`、类型、开始时间、耗时、输入摘要、输出摘要、错误信息。没有这些字段，回放只能靠猜。

```json
{
  "nodeId": "llm-3",
  "type": "llm",
  "startedAt": "2026-11-01T10:12:03Z",
  "durationMs": 1820,
  "status": "ok",
  "tokens": { "input": 640, "output": 212 }
}
```

## 事件流而不是只存结果

把执行过程拆成事件（started / chunk / completed / failed），前端可以实时展示进度，事后也能按时间线还原。结果是事件流的最后一帧，而不是唯一的数据源。

## 三个必看指标

- **首字延迟**：用户实际感知的等待；
- **节点失败率**：按节点类型拆分，定位是模型问题还是代码问题；
- **重试次数**：重试突然升高，往往意味着上游开始不稳定。

## 结语

可观测性的目标不是“日志多”，而是遇到问题时能在五分钟内定位到具体节点。先设计字段，再谈面板。
""",
    },
    {
        "slug": "rag-retrieval-quality",
        "title": "RAG 的检索质量：从分块到重排",
        "summary": "大多数 RAG 效果不佳，问题不在模型，而在检索。分块策略、查询改写与重排，是提升答案质量的三个杠杆。",
        "series": "ai-engineering", "order": 4, "theme": "editorial", "cover": C["ai"],
        "tags": ["RAG", "AI", "检索"], "featured": False,
        "content": """# RAG 的检索质量：从分块到重排

大多数 RAG 效果不佳，问题不在模型，而在检索。分块策略、查询改写与重排，是提升答案质量的三个杠杆。

## 分块：按语义而不是按字数

固定 500 字切分简单，但会把一个论点劈成两半。更稳的做法是先按标题层级切，再对超长段落做二次切分，并保留相邻块的引用关系。

## 查询改写

用户的问题往往口语化、缺少上下文。把最近两轮对话压缩成一个独立查询，再检索，召回率通常会有明显提升。

## 重排：小模型解决大问题

先粗排召回 30 条，再用轻量 cross-encoder 重排取前 5 条。成本增加有限，但答案相关性提升明显。

> 如果检索结果本身不相关，再强的模型也只能“一本正经地胡说”。

## 评测

建立一组 50 条左右的问题与标准答案，每次调整分块或重排策略都跑一遍。没有评测的优化，只是在赌运气。
""",
    },
    {
        "slug": "prompt-version-management",
        "title": "把提示词当代码：Prompt 版本管理实践",
        "summary": "提示词散落在代码、文档和数据库里，是很多 AI 团队的通病。本文给出一套最小可用的版本管理方案：结构化、可回滚、可对比。",
        "series": "ai-engineering", "order": 5, "theme": "minimal", "cover": C["ai"],
        "tags": ["Prompt", "AI", "工程实践"], "featured": False,
        "content": """# 把提示词当代码：Prompt 版本管理实践

提示词散落在代码、文档和数据库里，是很多 AI 团队的通病。本文给出一套最小可用的版本管理方案：结构化、可回滚、可对比。

## 提示词也是产品资产

它决定了模型的行为边界。既然代码要评审、要版本、要回滚，提示词也应该如此。

## 最小方案

1. 提示词存表：`key`、`version`、`content`、`notes`、`created_at`；
2. 发布时快照：每次上线生成不可变版本，运行中的会话固定引用某一版；
3. 对比：新版本上线前，用同一组输入对比输出差异；
4. 回滚：一行配置切回上一版，不需要发版。

## 变更要留下原因

每条版本记录都写一句“为什么改”。三个月后回看，这行字比 diff 更有价值。

## 结语

版本管理不是为了流程，而是为了在效果回退时，能在几分钟内找到变化点。
""",
    },
    {
        "slug": "bidirectional-links-notes",
        "title": "双向链接：让笔记长出网络",
        "summary": "文件夹是树，链接是网。真正有用的笔记系统，往往不是分类得最整齐的那个，而是连接最充分的那个。",
        "series": "knowledge-notes", "order": 1, "theme": "warm", "cover": C["notes"],
        "tags": ["知识管理", "笔记", "双链"], "featured": True,
        "content": """# 双向链接：让笔记长出网络

文件夹是树，链接是网。真正有用的笔记系统，往往不是分类得最整齐的那个，而是连接最充分的那个。

## 从“存放”到“连接”

传统笔记的问题是：写完就沉底。双向链接改变的是检索路径——你从任意一个概念出发，都能沿着链接走到相关的上下文。

## 一条链接的三种价值

1. **回顾**：打开一条旧笔记时，能看到后来哪些想法指向它；
2. **发现**：两个看似无关的主题之间，出现意外的连接；
3. **写作**：文章不再从空白页开始，而是从一组已经存在的链接里长出来。

## 实践建议

- 链接要具体：`[[向量检索的召回率]]` 比 `[[AI]]` 有用；
- 定期清理孤立笔记：没有入链也没有出链的笔记，要么补齐连接，要么删掉；
- 不要追求完美分类，先追求连接密度。

> 笔记的价值不在数量，而在任意两条笔记之间能否走通。

## 结语

当你开始用“它和什么有关”而不是“它属于哪个文件夹”来组织笔记，知识库才真正开始生长。
""",
    },
    {
        "slug": "knowledge-base-cold-start",
        "title": "个人知识库的冷启动：先写 20 张卡片",
        "summary": "新建知识库最大的敌人是空白。与其设计复杂的分类体系，不如先写 20 张卡片，让结构从内容里自然长出来。",
        "series": "knowledge-notes", "order": 2, "theme": "minimal", "cover": C["notes"],
        "tags": ["知识管理", "笔记"], "featured": False,
        "content": """# 个人知识库的冷启动：先写 20 张卡片

新建知识库最大的敌人是空白。与其设计复杂的分类体系，不如先写 20 张卡片，让结构从内容里自然长出来。

## 为什么是 20 张

少于 20 张，连接太少，看不出结构；多于 20 张，容易陷入“整理”而不是“思考”。20 张刚好能让你看到主题的轮廓。

## 卡片怎么写

- 一张卡片只讲一个概念；
- 用自己的话写，不复制原文；
- 标题要能被链接：名词短语优先；
- 至少链接到一张已有卡片。

## 先别分类

分类是事后总结，不是事前设计。写完 20 张再回头看，主题会自己浮现。

## 结语

知识库不是仓库，而是工作台。先让它能运转，再让它变整齐。
""",
    },
    {
        "slug": "notes-to-article-pipeline",
        "title": "从笔记到文章：我的写作流水线",
        "summary": "写作最耗时的不是打字，而是从零开始组织思路。把笔记、链接和素材串成一条流水线，文章会自己浮出来。",
        "series": "knowledge-notes", "order": 3, "theme": "editorial", "cover": C["notes"],
        "tags": ["写作", "知识管理"], "featured": False,
        "content": """# 从笔记到文章：我的写作流水线

写作最耗时的不是打字，而是从零开始组织思路。把笔记、链接和素材串成一条流水线，文章会自己浮出来。

## 四步流水线

1. **积累**：日常笔记只记“值得再想一次”的内容；
2. **聚类**：每周把相关笔记链接到一起，形成一个候选主题；
3. **搭骨架**：先写三个小标题，再决定每个部分放哪些笔记；
4. **成文**：把笔记改写成连贯段落，删掉重复与过渡生硬的地方。

## 让 AI 参与哪一步

我最常用的是第二步和第四步：让 AI 帮忙归类候选主题，或者把零散笔记整理成初稿。但骨架必须自己搭，否则文章会失去观点。

## 一个小习惯

每篇文章完成后，把新增的概念补回知识库。写作不是知识库的终点，而是它的一次重组。
""",
    },
    {
        "slug": "knowledge-base-vector-search",
        "title": "知识库问答：什么时候该上向量检索",
        "summary": "关键词检索够用的时候，向量检索是成本；关键词检索不够用的时候，向量检索才是答案。判断标准其实很具体。",
        "series": "knowledge-notes", "order": 4, "theme": "technical", "cover": C["obs"],
        "tags": ["RAG", "知识管理", "检索"], "featured": False,
        "content": """# 知识库问答：什么时候该上向量检索

关键词检索够用的时候，向量检索是成本；关键词检索不够用的时候，向量检索才是答案。判断标准其实很具体。

## 关键词检索失效的三个信号

- 用户问法和文档用词不一致，同义词召回不到；
- 问题跨越多篇文档，需要“语义相近”而不是“字面匹配”；
- 文档大量是自然语言，缺少稳定的关键词。

## 向量检索的代价

- 需要 embedding 模型与向量存储；
- 索引更新有延迟，删除与权限要额外处理；
- 相似度阈值难调，容易召回“看起来相关”的噪声。

## 混合检索更实际

先用关键词保证精确命中，再用向量补召回，最后用重排统一排序。两套索引并不冲突。

> 不要因为“向量”听起来先进就上它；先问：我的用户到底怎么提问？

## 结语

技术选型应该由问题形态决定。知识库规模不大时，一个可靠的全文索引往往比向量库更划算。
""",
    },
    {
        "slug": "tech-minimal-design",
        "title": "科技极简不是少，而是克制",
        "summary": "极简经常被误解为“少放东西”。真正难的是克制：在信息密度、层级与留白之间，做出有意识的取舍。",
        "series": "product-design", "order": 1, "theme": "minimal", "cover": C["design"],
        "tags": ["设计", "产品思考"], "featured": True,
        "content": """# 科技极简不是少，而是克制

极简经常被误解为“少放东西”。真正难的是克制：在信息密度、层级与留白之间，做出有意识的取舍。

## 少 ≠ 极简

一个页面可以元素很少，但仍然显得廉价：字号随意、间距不统一、强调色到处出现。极简的前提是秩序。

## 三个可执行的约束

1. **一套间距刻度**：4 / 8 / 12 / 16 / 24 / 32 / 48 / 64 / 96；
2. **一套字重层级**：正文、次要、标题、展示，不超过四级；
3. **一个强调色**：主色只用于交互与少量标识，不用于装饰。

## 留白是内容的一部分

把元素排满，读者需要自己划重点；留出呼吸空间，层级就由版式替你完成。

> 克制不是什么都不加，而是每加一样东西，都能说出它为什么必须存在。

## 结语

科技感来自精确：对齐、节奏、对比度。把这些做到位，页面自然显得高级。
""",
    },
    {
        "slug": "design-system-dark-mode",
        "title": "设计系统落地：从变量表到暗色可读",
        "summary": "设计系统最容易死在“只有设计稿”。本文记录一次真实落地：变量如何命名、暗色如何验证、组件如何复用同一套 token。",
        "series": "product-design", "order": 2, "theme": "technical", "cover": C["design"],
        "tags": ["设计系统", "暗色", "工程实践"], "featured": False,
        "content": """# 设计系统落地：从变量表到暗色可读

设计系统最容易死在“只有设计稿”。本文记录一次真实落地：变量如何命名、暗色如何验证、组件如何复用同一套 token。

## 变量命名

按“用途”而不是“外观”命名：`--surface`、`--text-muted`、`--line`，而不是 `--gray-100`。外观会变，用途不会。

## 暗色不是反色

暗色需要重新定义对比关系：

- 页面底与表面的差值要足够，但不能刺眼；
- 细线在深色底上要提亮，否则整页会糊成一块；
- 强调色在深底上需要更高的亮度，正文里的小字尤其明显。

## 验证方式

不要靠目测。用计算样式取色，算对比度，抽样检查正文、次要文字、按钮与链接。低于 4.5:1 的组合就是问题。

## 组件复用

卡片、标签、分页、弹层全部消费同一套 token。新页面不写颜色值，只写语义变量，暗色适配自然完成。

## 结语

设计系统的价值不在 Figma，而在实现层能否稳定复现同一套决策。
""",
    },
    {
        "slug": "ai-product-information-architecture",
        "title": "一个 AI 产品的第一版信息架构",
        "summary": "第一版 AI 产品最容易犯的错，是把所有能力平铺在首页。信息架构要回答的是：用户第一次进来，应该先看到什么。",
        "series": "product-design", "order": 3, "theme": "warm", "cover": C["design"],
        "tags": ["产品思考", "信息架构", "AI"], "featured": False,
        "content": """# 一个 AI 产品的第一版信息架构

第一版 AI 产品最容易犯的错，是把所有能力平铺在首页。信息架构要回答的是：用户第一次进来，应该先看到什么。

## 先定义主任务

对话、助手、工作流、知识库——这些是能力，不是任务。用户真正要做的是“问一个问题”“整理一份资料”“自动完成一段流程”。主任务决定首页的主入口。

## 三层结构

1. **入口层**：一个主要输入框 + 少量快捷方式；
2. **工作层**：会话、任务与工作流的运行界面；
3. **资产层**：历史记录、知识库与产出物。

## 导航不要按技术分

“模型管理”“渠道设置”是管理能力，不应该出现在普通用户的一级导航里。按用户心智分组，而不是按系统模块分组。

## 结语

第一版不需要面面俱到。把主任务做到顺手，其他能力可以慢慢长出来。
""",
    },
]

created = []
for a in articles:
    body = {
        "title": a["title"],
        "slug": a["slug"],
        "summary": a["summary"],
        "contentMd": a["content"],
        "coverUrl": a["cover"],
        "seriesId": series_ids[a["series"]],
        "seriesOrder": a["order"],
        "themeKey": a["theme"],
        "featured": a["featured"],
        "tags": a["tags"],
        "allowIngest": False,
    }
    res = api("/api/admin/blog/articles", "POST", body)
    if res.get("code") != 0:
        print("FAIL create", a["slug"], res)
        continue
    aid = res["data"]["id"]
    pub = api(f"/api/admin/blog/articles/{aid}/publish", "POST")
    created.append((aid, a["slug"]))
    print("created", aid, a["slug"], "publish:", pub.get("code"))

print(json.dumps(created))
