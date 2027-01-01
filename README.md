# Txing AI

<div align="center">

  <h1>Txing AI</h1>
  <p>多模型 AI 应用平台 · Agent 工作流 · LLM Wiki 知识库 · 博客系统 · 运营助手</p>

  [![Go Version](https://img.shields.io/badge/Go-1.27.2%2B-blue.svg)](https://go.dev/)
  [![Vue Version](https://img.shields.io/badge/Vue-3.5%2B-brightgreen.svg)](https://vuejs.org/)
  [![Element Plus](https://img.shields.io/badge/Element%20Plus-2.x-blue)](https://element-plus.org/)
  [![License](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

  [🚀 快速开始](#-快速开始) |
  [🧩 功能模块](#-功能模块) |
  [🏗️ 系统设计](#️-系统设计) |
  [🛠️ 开发与构建](#️-开发与构建) |
  [🐳 部署与 CI/CD](#-部署与-cicd)

  ---

  [![Stars](https://img.shields.io/github/stars/lemon-puls/txing-ai)](https://github.com/lemon-puls/txing-ai/stargazers)
  [![Forks](https://img.shields.io/github/forks/lemon-puls/txing-ai)](https://github.com/lemon-puls/txing-ai/network/members)
  [![Issues](https://img.shields.io/github/issues/lemon-puls/txing-ai)](https://github.com/lemon-puls/txing-ai/issues)
  [![Pull Requests](https://img.shields.io/github/issues-pr/lemon-puls/txing-ai)](https://github.com/lemon-puls/txing-ai/pulls)
</div>

---

Txing AI 是一个前后端一体的 AI 应用平台，后端基于 Go（Gin + GORM），前端基于 Vue 3（Vite + Element Plus），前端构建产物会通过 `go:embed` 内嵌进单个后端二进制中，部署时只需一个进程。

平台以**多模型统一网关**为底座，向上提供 AI 对话、可视化 Agent 工作流、LLM Wiki 知识库、博客站、运营助手、个人关于页、网站导航与可观测性控制台，并配套完整的后台管理系统。支持多渠道智能路由、WebSocket 流式对话、MCP 工具生态、腾讯云 COS 对象存储、GitHub OAuth 登录与 Prometheus 指标暴露。

## 🧩 功能模块

### 🤖 AI 对话与多模型网关

| 能力 | 说明 |
|------|------|
| 多供应商适配 | 内置 OpenAI 兼容、火山引擎、Polo、Eino-OpenAI 等适配器，统一流式对话接口 |
| 渠道与模型管理 | 多渠道统一管理，支持模型映射（按请求条件动态映射目标模型）、优先级 + 权重选路、渠道级失败重试 |
| 实时对话 | WebSocket 全双工通信，支持流式输出、多轮上下文、会话参数持久化、断线重连 |
| AI 助手预设 | 自定义系统提示词 / 角色 / 标签，预设市场按场景选用 |
| 对话生图 | 对话内文生图，支持今日额度校验与提示词优化 |
| 联网搜索 | 部分模型支持网页搜索增强，支持搜索 API 与图片搜索配置 |
| 会话管理 | 会话列表、详情、批量删除，历史记录完整保存 |
| 认证与安全 | JWT 双令牌（access / refresh）+ 验证码 + Redis 令牌撤销与用户版本号；GitHub OAuth 登录与账号绑定 |

### 🧬 Agent 与可视化工作流

- 基于 Vue Flow 的可视化工作流编排器（节点拖拽、连线、画布执行）
- 节点类型：开始 / 结束、LLM、Agent、条件分支、并行与汇聚、子工作流等（存量工作流兼容工具 / Code / HTTP 节点渲染）
- 工作流引擎：条件分支求值、并行执行上下文、失败重试、执行日志、流式输出
- 拓扑校验与结构验证（含 LLM 辅助校验）
- 版本管理：创建版本、发布、回滚；工作流模板市场与模板克隆
- 公开工作流市场：普通登录用户可浏览并直接运行已发布工作流（如简历优化、旅游攻略等应用）
- MCP 工具集成：支持本地 / 远程 MCP Server 作为 Agent 工具来源

### 📚 LLM Wiki 知识库

- 多知识库管理（公开库 / 私有库），Raw 源支持 Markdown 与 URL 抓取
- Ingest 流程：原始资料 → 生成草稿 → 人工审核 / 批量确认 → 发布上线
- 公开阅读：知识库首页、页面详情、**知识图谱**（节点悬停过滤）
- 公开 AI 问答：`POST /api/wiki/ask`，按 IP 限流 + 日配额 + 总开关，回答基于已发布知识页检索
- 管理端：源管理、草稿审核、已发布页编辑 / 下线、图谱查看、全量 Markdown 导出
- 与博客联动：博客文章可一键汇入 Wiki，Wiki 页面可派生出博客文章草稿

### ✍️ 博客系统

| 能力 | 说明 |
|------|------|
| 阅读体验 | 文章列表 / 详情、推荐阅读、标签、系列、归档、自定义主题、密码访问、RSS、阅读统计、沉浸式阅读与阅读搭子 |
| 写作与发布 | Markdown 编辑器、草稿 / 发布 / 下线、版本历史与回滚、封面与媒体库、文章关系图 |
| AI 写作助手 | 摘要、标签、标题、润色、改写、校对、从 Wiki 生成文章草稿、AI 配图规划与生图（含配额） |
| AI 伴读问答 | 文章级 AI 问答（`/articles/:slug/qa`）、全站博客问答（`/blog/ask`）、读者提问沉淀为草稿 |
| 多平台同步 | 支持掘金 / CSDN 凭据管理（AES-GCM 加密落库）、文章导入 / 批量推送 / 同步状态与数据看板 |
| 凭据自动续期 | 配套浏览器扩展 `tools/sync-extension`，自动同步平台 Cookie；接入令牌可签发 / 吊销 |
| 技术热点 | 定时聚合技术热点（GitHub 等来源），支持手动运行、运行记录、热点条目与配置 |
| SEO | `/sitemap.xml`、`/robots.txt`、RSS 输出 |

### 🧑‍💼 运营助手（管理后台 AI）

- 流式对话与持久化会话管理
- 可配置运营 Skills（增删改查、启停）
- 内置博客运营动作：批量发布文章并汇入知识库（两步执行 + 状态轮询）
- 统一交互协议：回答提问 / 确认或取消写操作，服务端强制校验与执行

### 👤 关于作者页（/dash/about）

- 编辑式个人主页：首屏天空视差 + 自我介绍影片（代码驱动动态影片，自动播放）、AI 问答面板、为什么选择我、精选作品、核心能力、成长轨迹、联系方式
- **全数据驱动**：Hero、理由卡片（含痛点提问与实战案例）、技能、项目、时间线、联系链接、影片内容与截图均由数据库下发，后台可视化维护
- 影片截图与项目媒体存储 COS key，读取时现签临时 URL
- 首页快捷提问、作品宣传片开关等均可在后台配置

### 🌐 其他模块

- **网站导航**：公开网站导航页与后台管理
- **客户端功能开关**：后台按模块控制前台入口（对话、助手、网站导航、关于作者、工作流、知识库、博客、热点等）
- **文件与对象存储**：腾讯云 COS 预签名上传 / 下载、私有读签名 URL、本地临时文件兜底
- **可观测性与控制台**：请求指标、模型 / 助手 / 渠道用量、趋势、时间序列、活动流；可选 `/metrics` 以 Prometheus 格式暴露（支持 Bearer Token 校验）

## 🏗️ 系统设计

### 总体架构

```mermaid
graph TB
    subgraph Frontend["前端 Vue 3 / Vite（构建后内嵌进后端）"]
        Pages["对话 · 工作流 · Wiki · 博客 · 运营助手 · 关于页 · 管理后台"]
    end

    subgraph Gateway["接入层 Gin"]
        API["/api 路由组"]
        Static["/dash 前端静态资源"]
        Swagger["/swagger API 文档"]
        Metrics["/metrics Prometheus 指标"]
        MW["中间件：JWT 鉴权 · CORS · 日志 · 指标采集 · 限流"]
    end

    subgraph Modules["业务模块"]
        Chat["Chat 对话 / 渠道选路"]
        Wf["Workflow 工作流引擎"]
        Wiki["Wiki 知识库 / 检索问答"]
        Blog["Blog 文章 / AI 写作 / 多平台同步 / 热点"]
        Ops["Ops 运营助手 / Skills"]
        About["AboutMe 关于页"]
        Site["Site 功能开关 / 网站导航"]
        Dash["Dashboard 控制台 / 可观测性"]
    end

    subgraph Infra["数据与外部能力"]
        MySQL[("MySQL")]
        Redis[("Redis")]
        COS[("腾讯云 COS")]
        AI["AI Providers（OpenAI / 火山引擎 / Polo 等）"]
        MCP["MCP Servers"]
        OAuth["GitHub OAuth"]
    end

    Pages --> API
    Pages --> Static
    API --> MW
    MW --> Chat & Wf & Wiki & Blog & Ops & About & Site & Dash
    Chat --> AI
    Chat --> Redis
    Wf --> AI
    Wf --> MCP
    Wiki --> AI
    Blog --> AI
    Ops --> AI
    Chat & Wf & Wiki & Blog & Ops & About & Site & Dash --> MySQL
    Chat & Wiki & About & Dash --> Redis
    About & Blog & Chat --> COS
    Chat & Ops --> OAuth
```

### 对话请求链路

```mermaid
sequenceDiagram
    participant Client as 客户端
    participant WS as WebSocket /api/chat/ws
    participant Auth as 鉴权中间件
    participant Chat as Chat Service
    participant Channel as 渠道解析 / 选路
    participant Adapter as 模型适配器
    participant DB as MySQL / Redis
    participant AI as AI 服务商

    Client->>WS: 建立 WebSocket 连接（携带 Token）
    WS->>Auth: 校验 JWT + Redis 撤销状态
    Auth-->>WS: 认证通过
    Client->>WS: 发送消息（可选生图 / 联网搜索 / 预设）
    WS->>Chat: 处理请求
    Chat->>DB: 保存消息 / 检查限流与额度
    Chat->>Channel: 按模型解析渠道（优先级 + 权重 + 条件映射）
    Channel-->>Chat: 选择目标渠道与映射后模型
    Chat->>Adapter: 调用适配器发起流式请求
    Adapter->>AI: 流式请求
    loop 流式响应
        AI-->>Adapter: 响应块
        Adapter-->>Chat: 解析增量内容
        Chat-->>WS: 推送增量 / 工具调用状态
        WS-->>Client: 实时渲染
    end
    Chat->>DB: 保存助手消息与用量统计
    WS-->>Client: 结束帧
```

### 核心概念

#### Channel（渠道）
- 连接不同 AI 服务商的抽象层，同一渠道类型可对接多个兼容厂商（如 OpenAI 兼容协议）
- 配置项：`name`、`type`、`priority`、`weight`、`models`、`mappings`、`endpoint`、`secret`
- 支持条件模型映射：按请求参数动态选择实际模型（如联网开关映射到不同模型版本）

#### Model（模型）
- 定义平台可用的模型及其元信息：名称、描述、标签、头像、是否默认、是否高上下文等

#### Preset（预设）
- 可复用的 AI 助手角色配置：名称、描述、系统提示词、标签、头像

#### Workflow（工作流）
- 由节点与边组成的 DAG 拓扑，支持版本发布与模板复用；运行时可并行执行分支、失败重试并推送执行日志

#### Wiki（知识库）
- 以「Raw 源 → 草稿 → 发布页」为生命周期的结构化知识库，带有页面间链接形成的知识图谱，作为站内 AI 问答的检索数据源

#### 客户端功能开关（Site Features）
- 站点级功能开关保存在 `site_setting`，前台路由与导航按开关动态展示

### 认证与权限

- 访问令牌 + 刷新令牌双令牌机制，登出 / 改密通过 Redis 黑名单与用户版本号使旧令牌失效
- 角色权限：普通用户 / 管理员，后台接口统一走 `AuthMiddleware` 校验
- 图形验证码登录；支持 GitHub OAuth 登录与已有账号绑定 / 解绑
- 前端提供 `v-permission` 指令按角色 / 权限点控制元素显示

### 安全与存储

- 腾讯云 COS 预签名机制：前端上传文件到对象存储，数据库仅保存对象 key，读取时后端现签临时下载 URL
- 博客多平台同步凭据使用 AES-GCM 加密落库，接口不回传明文；浏览器扩展使用可吊销的接入令牌
- 支持按 IP 限流的公开 AI 入口（Wiki 问答等）与配额控制

## 🛠️ 技术栈

### 后端

| 技术 | 版本 / 选型 | 说明 |
|------|-------------|------|
| Go | 1.27.2+ | 主语言 |
| Gin | v1.10 | HTTP 框架与路由 |
| GORM | v1.25 | ORM，启动时自动迁移数据表 |
| MySQL | 5.7+（推荐 8.0） | 主业务存储 |
| Redis | 6.0+ | 缓存、令牌状态、限流、配额 |
| gorilla/websocket | v1.5 | 对话流式通信 |
| golang-jwt | v4 | 访问 / 刷新令牌 |
| CloudWeGo Eino + go-openai + MCP | - | 模型接入、Agent 与 MCP 工具生态 |
| Swag | v1.16 | 由注释生成 Swagger / OpenAPI |
| Zap + lumberjack | - | 结构化日志与滚动归档 |
| Prometheus client | - | 指标采集与暴露 |
| 腾讯云 COS SDK | - | 对象存储 |

### 前端

| 技术 | 选型 | 说明 |
|------|------|------|
| Vue | 3.5（Composition API + `<script setup>`） | 页面框架 |
| Vite | 6.x | 开发服务器与构建（生产 base `/dash/`） |
| Element Plus | 2.x | UI 组件库 |
| Pinia | 2.x（持久化插件） | 状态管理 |
| Vue Router | 4.x | 路由与权限守卫 |
| Vue Flow | 1.x | 工作流画布 |
| ECharts / vue-echarts | 5.x / 7.x | 控制台与统计图表 |
| Mermaid / Markdown（bytemd、marked、highlight.js） | - | 文档渲染、架构图、编辑器 |
| Three.js | 0.186 | 首页 / 关于页视觉特效 |
| Superagent + OpenAPI Generator | - | 自动生成的前端 API 客户端 |

## 🚀 快速开始

### 环境要求

- Go 1.27.2+
- MySQL 5.7+（推荐 8.0，支持 JSON 列与全文索引）
- Redis 6.0+
- Node.js 20+
- pnpm 10+
- （可选）腾讯云 COS 账号：用于文件上传与项目媒体（未配置时可使用本地临时目录）

### 克隆代码

```bash
git clone https://github.com/lemon-puls/txing-ai.git
cd txing-ai
```

### 配置

```bash
cp config.yaml.sample runtime/config.yaml
```

按需修改 `runtime/config.yaml`（不要提交真实密钥）。主要配置段：

| 配置段 | 说明 |
|--------|------|
| `server` / `log` | 服务端口、运行环境、日志级别与文件滚动 |
| `mysql` / `redis` | 数据库与缓存连接 |
| `cos` | 腾讯云对象存储（access_key/secret_key、bucket、region、cdn_url 等） |
| `local_upload` | 本地上传临时目录兜底 |
| `searchapi` / `image_search` | 联网搜索与图片搜索 |
| `wiki` | 知识库问答开关、模型、限流与日配额 |
| `blog` | 博客配置（同步、热点、AI 能力等） |
| `ops_agent` | 运营助手模型与配置 |
| `oauth` | GitHub OAuth 应用凭据 |
| `email` | 邮件发送（可选） |
| `observability` | 可观测性采样、存储与 `/metrics` 暴露 |
| `mcp_config_path` | MCP Server 配置文件路径（默认 `runtime/mcp_config.json`） |

> 系统首次启动时会通过 GORM `AutoMigrate` 自动建表 / 迁移普通表结构。若需要 Wiki / 博客全文检索能力，请额外执行 `sql/wiki_fulltext.sql`、`sql/blog_fulltext.sql` 中的手动迁移脚本（MySQL ngram 全文索引）。

### 初始化前端与启动

```bash
# 1. 生成 Swagger 文档（需要 swag：“go install github.com/swaggo/swag/cmd/swag@latest”）
go generate ./...

# 2. 构建前端（构建产物 static/frontend/dist 会被内嵌进 Go 二进制）
cd static/frontend
pnpm install
pnpm build
cd ../..

# 3. 启动服务
go run cmd/main.go
```

启动后访问：

- 前台：`http://localhost:8080/dash/`
- 后台管理：`http://localhost:8080/dash/admin`
- Swagger API 文档：`http://localhost:8080/swagger/index.html`
- Prometheus 指标（可选启用）：`http://localhost:8080/metrics`

### 前端开发模式

```bash
cd static/frontend
pnpm dev
```

开发服务器默认代理 `/api` 到 `http://localhost:8083`，可通过环境变量覆盖：

```bash
VITE_PROXY_TARGET=http://localhost:8080 pnpm dev
```

生产构建时前端 base 为 `/dash/`，开发模式为 `/`。

## 🛠️ 开发与构建

### Makefile 命令

| 命令 | 说明 |
|------|------|
| `make gen` | 生成 Swagger API 文档（`go generate ./...`） |
| `make frontend` | 安装前端依赖并构建（`pnpm install && pnpm build`） |
| `make build` | 编译后端（跳过代码生成） |
| `make all` | 完整构建：`gen` → `frontend` → `build` |
| `make docker` | 生成 API 文档并编译 Docker 构建用后端二进制 |
| `make win` | 交叉编译 Windows 版本 |

> 二进制产物输出到 `output/`，命名格式 `txing-ai_<git-short-hash>`。

### 测试与代码检查

```bash
# 后端测试
go test ./...
go test -v ./internal/controller/aboutme/

# 后端静态检查（CI 只检查相对 master 的新增问题）
go vet ./...
golangci-lint run --new-from-rev=origin/master

# 前端
cd static/frontend
pnpm lint          # ESLint
pnpm lint:fix      # ESLint 自动修复
pnpm format        # Prettier 格式化
pnpm build         # 构建校验
```

### 后端接口开发规范

1. 在 `internal/domain` 定义数据模型，在 `internal/dto`、`internal/vo` 定义请求体与响应视图
2. 在 `internal/controller/<domain>` 编写控制器与路由，在 `internal/route/route.go` 注册
3. 使用 `internal/utils/httpresp.go` 统一响应：
   - 成功：`httpresp.Success(c, data)` / `utils.OkWithData(c, data)`
   - 失败：`httpresp.Fail(c, code, message)` / `utils.ErrorWithMsg(c, msg, err)`
4. 路由约定：`/api/...` 为业务接口，管理接口统一挂在 `/api/admin/...` 下
5. 为接口补充 Swagger 注释，然后执行 `go generate ./...` 重新生成文档

### 前后端 SDK 对接

前端不手写接口调用，统一使用 OpenAPI Generator 生成的客户端：

```bash
# 1. 后端接口变更后生成 Swagger 文档
go generate ./...

# 2. 生成前端 API 客户端到 src/api/generated
cd static/frontend
pnpm generate-api
```

调用示例：

```js
import { defaultApi } from '@/api'

const res = await defaultApi.apiAdminChannelListGet(1, 10, { orderBy: 'id', order: 'desc' })
```

### 前端约定

- 使用 Composition API + `<script setup>`，状态使用 Pinia
- API 请求统一通过生成的 `defaultApi` / `apiClient`，媒体上传走 `utils/ossUpload.js` 预签名流程
- 权限指令：

```vue
<el-button v-permission:role="['admin']" />
<el-button v-permission:perm="['create', 'edit']" />
<el-button v-permission:role.hide="['admin']" />
```

### SVG 图标

`SvgIcon` 组件支持 `icon`、`size`、`color`、`click`、`class`、`spin`、`rotate`、`hover` 属性：

```vue
<SvgIcon icon="theme" size="20" color="#1890ff" click />
```

## 📁 项目结构

```text
.
├── cmd/                         # 程序入口与 go:generate 指令
├── internal/
│   ├── adapter/                 # 模型适配器（openai / volcengine / polo / eino_openai）
│   ├── agent/                   # Agent 实现、工作流引擎（workflow/）、运营 Agent
│   ├── controller/              # HTTP 控制器（aboutme / agent / auth / blog / captcha /
│   │                            #   channel / chat / cos / dashboard / file / model / ops /
│   │                            #   preset / site / user / website / wiki / workflow）
│   ├── domain/                  # GORM 数据模型
│   ├── dto/                     # 请求体
│   ├── vo/                      # 响应视图对象
│   ├── enum/                    # 常量与枚举
│   ├── global/                  # 全局配置、日志、MySQL/Redis 初始化
│   ├── iface/                   # 接口抽象与资源提供者
│   ├── middleware/              # 鉴权、CORS、日志、指标、限流等中间件
│   ├── observability/           # 指标采集、采样、存储与 Prometheus 输出
│   ├── route/                   # 路由注册
│   ├── service/                 # 业务层（blog / channel / chat / conversation /
│   │                            #   imagegen / oauth / preset / stats / user / wiki / workflow）
│   ├── tool/                    # Agent 工具（MCP、文件、网页抓取等）
│   └── utils/                   # 工具函数（HTTP 响应、COS、JWT 等）
├── static/
│   ├── frontend/                # Vue 3 前端
│   │   └── src/
│   │       ├── api/             # 生成的 API 客户端
│   │       ├── components/      # 通用组件（chat / workflow / wiki / blog / about / ops 等）
│   │       ├── layouts/         # 布局
│   │       ├── router/          # 路由与权限守卫
│   │       ├── stores/          # Pinia Store
│   │       └── views/           # 页面（chat / assistant / workflow / wiki / blog /
│   │                            #   about / websites / admin/*）
│   ├── imgs/                    # README 截图
│   └── static.go                # go:embed 前端构建产物
├── docs/                        # Swagger 文档（自动生成）与设计文档
├── sql/                         # 手动 SQL 迁移（全文索引等）
├── tools/sync-extension/        # 博客平台凭据同步浏览器扩展
├── scripts/                     # 脚本工具
├── runtime/                     # 运行时配置与日志（Git 忽略）
├── Dockerfile
├── Makefile
└── config.yaml.sample
```

## 🐳 部署与 CI/CD

### Docker 镜像

多阶段构建：`node:20-alpine` 构建前端，`golang:1.27.2` 编译后端，最终基于 `node:20-bookworm-slim`（已安装中文字体、wkhtmltopdf、curl、时区等运行依赖）。

```bash
docker build -t txing-ai .
```

运行容器（挂载运行时配置与日志目录）：

```bash
docker run -d \
  --name txing-ai \
  -p 8080:8080 \
  -v $(pwd)/runtime:/app/runtime \
  --restart unless-stopped \
  txing-ai
```

> 请确保 `runtime/config.yaml` 已正确配置；容器内可通过环境变量或挂载配置文件覆盖配置。

### GitHub Actions

| Workflow | 触发条件 | 内容 |
|----------|----------|------|
| `pr-check.yml` | 向 `master` 提 PR | Go vet + golangci-lint（仅检查新增）+ go build；前端 ESLint + pnpm build |
| `docker-build.yml` | push `master` / 推送 `v*` Tag / 手动触发 | 构建并推送 Docker 镜像到 GitHub Container Registry |

镜像推送到 [ghcr.io/lemon-puls/txing-ai](https://github.com/lemon-puls/txing-ai/pkgs/container/txing-ai)，标签策略：

- `latest`：默认分支最新构建
- `master`：分支名标签
- `v1.2.3` / `1.2`：语义化版本（来自 Git Tag）
- 短提交哈希：如 `6075d51`（部署时可指定具体版本）

构建前端时使用的 CI Secrets（写入 `static/frontend/.env`）：

| Secret | 说明 |
|--------|------|
| `ANALYTICS_SCRIPT_URL` | 前端统计脚本地址 |
| `ANALYTICS_WEBSITE_ID` | 统计站点 ID |

## 🎉 界面展示

> 以下截图均在本地运行环境基于**脱敏演示数据**生成，不包含真实用户、真实关于作者页或线上配置信息。

### 🏠 首页

![首页](static/imgs/welcome.png)

极光流光背景 + 点阵地球，输入问题即可直达 AI 对话，下方提供各功能模块入口。

### 💬 AI 智能对话

![AI 智能对话](static/imgs/chat.png)

多模型切换、会话管理与 Markdown 流式对话，支持预设助手与对话生图。

### 🤖 AI 助手

![AI 助手](static/imgs/assistant.png)

AI 助手预设市场：按分类筛选、搜索、创建助手并直接开始对话。

### 🧬 AI 应用市场与工作流编排

![AI 应用市场](static/imgs/workflow-market.png)

AI 应用市场：支持分类筛选、搜索、网格 / 列表视图切换并即点即用。

![工作流编辑器](static/imgs/workflow-editor.png)

可视化工作流编辑器：节点拖拽、连线编排、模型与工具配置、条件分支、AI 校验、版本管理与运行测试。

### 📚 LLM Wiki 知识库

![知识库](static/imgs/wiki.png)

![知识页详情](static/imgs/wiki-detail.png)

![知识图谱](static/imgs/wiki-graph.png)

知识页按「概览 / 实体 / 概念」分组展示，支持正文互链、目录与相关知识页；知识图谱呈现页面之间的引用关系。

### ✍️ 博客系统

![博客](static/imgs/blog.png)

![博客文章详情](static/imgs/blog-detail.png)

精选文章、系列、标签、搜索与 RSS；文章详情支持目录、系列连载、阅读进度与 AI 伴读 / 问博客。

#### 博客 AI 优化（行内 diff + 逐条确认）

![博客 AI 校对与逐条确认](static/imgs/blog-ai-proofread.gif)

AI 校对 / 改写以行内 diff 呈现（红=原文、绿=改写、深色=实际改动词）；可悬停单处接受 / 拒绝、在改动间切换定位，也可全部接受 / 拒绝，处理完成后保留撤销入口。

#### 博客 AI 配图

![博客 AI 配图](static/imgs/blog-ai-image.gif)

先生成全文配图计划（示意图由 Mermaid 渲染、插画由生图模型生成），支持勾选后批量生成并自动插入正文，也可重新生成替换或设为封面。

### 👤 关于作者页（演示数据）

![关于作者页](static/imgs/about-hero.png)

![为什么选择我](static/imgs/about-why.png)

![问问我吧 AI 问答](static/imgs/about-ask.png)

全数据驱动的个人主页：首屏自我介绍影片、快捷提问、AI 问答面板、痛点问答卡片、精选作品、能力与时间线，均由管理后台配置下发。

### ✨ 运营助手

![运营助手](static/imgs/ops-assistant.png)

管理后台 AI 运营助手：自主规划并调用博客、知识库、模型、渠道、助手等工具，写操作先生成确认卡片，确认后由服务端执行。

### 👨‍💼 后台管理

![后台管理控制台](static/imgs/admin-dashboard.png)

控制台：运营统计、对话趋势、模型使用占比、运行时监控与最近活动，支持 Prometheus 指标采集。

![后台管理 · 关于我页面](static/imgs/admin-about.png)

关于我页面管理：Hero、自我介绍影片、亮点卡片、核心能力、精选作品、成长轨迹与联系方式全部可视化配置，保存后前台立即生效。

## 🤝 贡献指南

1. Fork 本仓库
2. 创建特性分支（`git checkout -b feat/AmazingFeature`）
3. 提交更改（`git commit -m 'feat: add some feature'`）
4. 推送分支（`git push origin feat/AmazingFeature`）
5. 提交 Pull Request，确保 CI 检查通过

## 📄 许可证

本项目采用 [MIT](LICENSE) 许可证。
