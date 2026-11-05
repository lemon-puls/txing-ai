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
