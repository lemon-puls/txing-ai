---
name: blog-team-playbook
description: 博客模块 AI 团队的工作流与自动化约定。需要拆解需求、写 spec、交接实现、验收复盘或启动新一轮迭代时使用。
---

# 博客团队工作流

## 角色与顺序

`blog-director` → 老板确认关键设计 → `blog-ux-engineer` / `blog-backend-engineer` → `blog-qa-verifier` → `blog-director` 验收。

一次只推进一个主任务；总任务不超过 2 个文件域（前端/后端）时可以并行。

## 文件化交接

| 产物 | 路径 |
|---|---|
| backlog | `.claude/team/backlog.md` |
| spec | `.claude/team/specs/<slug>.md` |
| QA 报告 | `.claude/team/reports/<slug>-qa.md` |
| 角色技能包 | `.claude/skills/blog-{ux,backend,qa}/SKILL.md` |

禁止让老板手工复制上下文；下一位角色直接从上述文件读取。

## Spec 模板

```md
# <任务名>

## 背景 / 用户问题
## 方案（含交互细节）
## 数据 / API 变更
## 非目标
## 关键决策（待老板确认）
## 验收标准
## Open Questions
```

## 自动化命令

```bash
# 后端
go build ./... && make gen
# 前端
cd static/frontend && pnpm build
# 最近上下文
git log --oneline -15 && git status --short
```

## DoD

1. 验收项通过；
2. 前后端构建通过；
3. QA 报告落盘；
4. 角色技能包更新；
5. backlog 更新；
6. 自动提交。

## 关键设计确认项

数据模型、路由/URL、第三方依赖、跨模块契约、影响面大的重构、可见性/隐私相关变更，必须列给老板确认；其余按 backlog 直接推进。

## 并行协作的 git 纪律（2026-11-08 实战）

- 多个 agent 共用同一个 worktree 时 **git index 也是共享的**：导演 `git add <docs>` 后直接 `git commit` 会把工程师此刻已暂存（`git add` 过）的代码一起提交，产生「docs commit 里夹带半成品代码」的历史（本轮 `85c346d` 误收录了 `BlogArrow → ArrowIcon` 的改名）。
- 规则：导演只提交文档时用 `git commit -- <path1> <path2>`（按路径提交，绕过 index 其余内容），或先 `git status --short` 确认没有他人 staged 项；工程师派工期间不要做全量 `git add -A`。
- 派工中的 agent 自行提交代码/证据，导演只做文档与裁决提交；发现 index 混入时不要 rewrite 已推送历史，用后续 commit 修正并在 spec 变更记录中说明。
