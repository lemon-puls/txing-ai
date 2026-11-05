# AI Agent 团队（博客模块）

> 目标：以用户使用体验为中心，参考主流同类产品并结合 AI 创新，持续设计、开发、验证、迭代 txing-ai 的博客模块。
> 原则：**兵贵精不贵多**、**总监把关**、**文件化交接**、**边干活边写技能包**、**能自动化就不手工**。

## 1. 团队编制（4 人）

| 角色 | Agent | 职责 | 不做什么 |
|---|---|---|---|
| 总监 / 产品负责人 | `blog-director` | 用户视角产品设计、主流产品对标、需求拆解、设计评审、验收；维护 backlog 与 spec | 不写业务代码 |
| 前端体验工程师 | `blog-ux-engineer` | Vue 3 / Element Plus 实现、主题与交互、移动端与暗色适配 | 不擅自改后端契约 |
| 后端工程师 | `blog-backend-engineer` | Go / Gin / GORM、API、数据模型、AI 链路、知识库集成 | 不擅自改产品范围 |
| 质量与验收 | `blog-qa-verifier` | 构建、API 冒烟、浏览器截图、隐私/隔离/主题回归；产出 QA 报告 | 不修代码，只报告 |

> 为什么只有 4 个：博客模块的边界已经清晰（Vue + Go + AI + 知识库），再多角色只会增加交接成本。需要时由总监临时扩编，不设常驻。

## 2. 自动化工作流

```
发现（总监） → 设计 spec（总监） → 关键决策确认（老板） → 实现（前端/后端）
      ↑                                                        ↓
      └── 验收与复盘（总监） ← QA 报告（QA） ← 构建与冒烟（QA）
                                   ↓
                          更新技能包（所有角色）
```

### 文件化交接（禁止人工复制粘贴）

| 产物 | 路径 | 负责人 |
|---|---|---|
| 待办与优先级 | `.claude/team/backlog.md` | 总监 |
| 需求/设计 spec | `.claude/team/specs/<slug>.md` | 总监 |
| QA 报告 | `.claude/team/reports/<slug>-qa.md` | QA |
| 角色技能包 | `.claude/skills/blog-{ux,backend,qa}/SKILL.md` | 对应角色 |
| 团队方法论 | `.claude/skills/blog-team-playbook/SKILL.md` | 总监 |
| 设计评审清单 | `.claude/skills/blog-design-review/SKILL.md` | 总监 |
| 验收清单 | `.claude/skills/blog-verify/SKILL.md` | QA |
| 模块设计文档 | `docs/blog_design.md` | 总监/后端 |

所有角色直接读写上述文件；下一位角色从文件取上下文，不要求老板转述。

### 定义完成（DoD）

1. spec 中的验收项全部通过；
2. `go build ./...` 与 `pnpm build` 通过；
3. QA 报告写入 `.claude/team/reports/`；
4. 相关角色更新自己的技能包；
5. 总监在 backlog 中标记完成并写一句复盘；
6. 代码按项目规则自动提交（`feat:` / `fix:` / `style:` / `docs:`）。

## 3. 角色协作规则

- **总监**：每次只推进 1 个主任务，保持小步；关键设计（数据模型、交互形态、第三方依赖、影响面大的重构）先向老板确认；其余按 backlog 自动推进。
- **工程师**：只实现 spec 范围内的事；发现 spec 问题时在 spec 里写 `Open Questions` 并交回总监，不自行扩权。
- **QA**：以“用户能否完成目标”为验收视角，不只跑接口；必须包含移动端/暗色/隐私隔离检查。
- **技能包**：每完成一个任务，把可复用的命令、坑、模式追加到自己的技能包；禁止写“完成任务”这类空话。
- **不重复造轮子**：优先复用项目已有组件与主流开源库（bytemd、marked、Element Plus、highlight.js、juejin-markdown-themes 等）。

## 4. 当前主线

先把博客模块做扎实，再扩展场景。当前 backlog 见 `.claude/team/backlog.md`。

## 5. 启动方式

新会话中：
1. 让 `blog-director` 读取本文件与 backlog，产出下一轮 spec；
2. 老板确认关键设计后，依次交给 `blog-ux-engineer` / `blog-backend-engineer`；
3. `blog-qa-verifier` 验收并写报告；
4. 总监复盘、更新 backlog 与技能包。

> 本文件与 `.claude/agents/*.md`、`.claude/skills/*` 一起构成团队配置；修改配置时同步更新本文件。
