---
name: blog-qa
description: 博客验收经验包。做构建、API 冒烟、浏览器回归、数据清理与报告时使用。
---

# 博客 QA 经验包

## 快速冒烟

```bash
go build ./... && (cd static/frontend && pnpm build)
curl -s localhost:<port>/api/blog/articles
curl -s localhost:<port>/api/wiki/pages     # 只应返回公开库
```

## 必测

- 私密文章：列表/详情/sitemap/RSS/搜索均不可见
- 密码文章：无令牌 403，错误密码拒绝，正确密码可读
- 多知识库：personal 不可公开；blog 公开；draft 不可见
- 重复编译：ingested 源再次触发报错；同 slug 草稿唯一
- AI：SSE start/content/end；限流；引用链接可点

## 浏览器

优先 gstack `/browse`。桌面 1440、移动 390、亮/暗色；控制台无 error。

## 清理

删除测试文章/源/草稿/页面/日志；清 `blog_autosave:*`；不要动真实内容。

## 报告

`.claude/team/reports/<slug>-qa.md`，结论 + 步骤 + 证据 + P0/P1/P2。
