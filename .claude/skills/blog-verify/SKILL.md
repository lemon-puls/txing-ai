---
name: blog-verify
description: 博客模块验收清单。需要构建、API 冒烟、浏览器回归、移动端/暗色/隐私隔离检查时使用。
---

# 博客验收清单

## 构建

```bash
go build ./...
cd static/frontend && pnpm build
```

## API 冒烟

- 公开：列表/详情/标签/系列/归档/搜索/RSS/sitemap/OG head
- 鉴权：未登录 401、非管理员 403、私密文章 404、密码文章 403 + 正确密码可读
- 知识库：`/api/wiki/pages` 只返回公开库；personal 页面不可访问；草稿不可见
- 重复编译：已 ingested 源再次触发应报错；同 slug 草稿不重复
- AI：SSE 有 start/content/end；限流生效；引用可点击

## 浏览器

使用 gstack `/browse`。覆盖：

- 桌面 1440 / 移动 390
- 亮色 / 暗色
- 博客列表、详情、归档、标签、系列、知识库列表/详情
- 编辑器：主题切换、代码高亮、行内 AI 改写、粘贴/拖拽图片、草稿保存
- 控制台无 error；长文滚动与 TOC 正常

## 数据清理

测试文章、知识库源、草稿、页面、问答日志、本地草稿（`blog_autosave:*`）必须清理。

## 报告

写入 `.claude/team/reports/<slug>-qa.md`，问题分 P0/P1/P2，附证据路径。
