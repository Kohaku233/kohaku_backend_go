# kohaku_backend_go

一个基于 **Gin + GORM + SQLite** 的博客管理后端，用来把 `kohaku.life` 当前 SSG 生成的博客内容迁移成可管理的后端数据。

## 已实现能力

- 公开博客 API
  - `GET /api/v1/posts`
  - `GET /api/v1/posts/:slug`
  - `GET /api/v1/categories`
  - `GET /api/v1/tags`
- 管理端 API（Bearer Token）
  - `GET /api/v1/admin/posts`
  - `GET /api/v1/admin/posts/:id`
  - `POST /api/v1/admin/posts`
  - `PUT /api/v1/admin/posts/:id`
  - `DELETE /api/v1/admin/posts/:id`
  - `POST /api/v1/admin/imports/markdown`
- Markdown + YAML front matter 导入
- 自动把 Markdown 渲染为 HTML
- `post / category / tag` 三类数据模型

## 技术选型

- Web 框架：Gin
- ORM：GORM
- 数据库：SQLite
- Markdown 渲染：Goldmark

这套组合在 Go 生态里非常主流，后续如果你要切 PostgreSQL，也只需要替换数据库驱动和配置。

## 环境变量

复制一份配置：

```bash
cp .env.example .env
```

或直接导出：

```bash
export PORT=8080
export DATABASE_PATH=./data/blog.db
export ADMIN_TOKEN=your-secret-token
export CORS_ALLOW_ORIGINS=http://localhost:3000,https://kohaku.life
export GIN_MODE=release
```

## 本地运行

```bash
go mod tidy
go run ./cmd/server
```

服务启动后：

- 健康检查：`GET /healthz`
- 公开接口前缀：`/api/v1`
- 管理接口前缀：`/api/v1/admin`

## 导入现有 SSG Markdown

### 方式 1：命令行导入

```bash
go run ./cmd/server import --dir /path/to/your/content --default-status published
```

### 方式 2：管理接口导入

```bash
curl -X POST http://localhost:8080/api/v1/admin/imports/markdown \
  -H "Authorization: Bearer your-secret-token" \
  -H "Content-Type: application/json" \
  -d '{
    "dir": "/path/to/your/content",
    "default_status": "published"
  }'
```

### 支持的 front matter 字段

```yaml
---
title: 文章标题
slug: article-slug
summary: 文章摘要
description: 文章摘要
excerpt: 文章摘要
tags:
  - Go
  - Backend
category: Engineering
date: 2026-03-06
published_at: 2026-03-06T08:00:00+09:00
cover_image: /images/cover.png
status: published
draft: false
---
```

如果没有提供：

- `slug`：会根据标题自动生成
- `excerpt`：会自动从正文提取
- `status`：使用导入命令的 `default-status`
- `category`：会尝试从文件所在一级目录推断

## API 示例

### 创建文章

```bash
curl -X POST http://localhost:8080/api/v1/admin/posts \
  -H "Authorization: Bearer your-secret-token" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Hello Gin",
    "slug": "hello-gin",
    "excerpt": "A first post",
    "content_markdown": "# Hello Gin\n\nThis is my first post.",
    "status": "published",
    "category": "Engineering",
    "tags": ["Go", "Gin"]
  }'
```

### 获取公开文章列表

```bash
curl "http://localhost:8080/api/v1/posts?page=1&page_size=10&tag=Go"
```

### 获取单篇公开文章

```bash
curl "http://localhost:8080/api/v1/posts/hello-gin"
```

## 当前建议的迁移方式

如果 `kohaku.life` 现在仍然是 Next.js/SSG：

1. 把博客文章内容统一整理到一个目录，例如 `content/posts`
2. 每篇文章保持 Markdown 或 MDX + front matter
3. 用本项目导入到 SQLite
4. 前端逐步改成：
   - 构建时从后端拉取数据继续做 SSG，或
   - 直接在运行时请求后端 API

这样可以先完成“数据后端化”，再决定渲染方式，不会一次性重构过大。

## 后续可继续扩展

- JWT 登录和管理员用户体系
- 图片上传与对象存储
- 草稿箱 / 定时发布
- 搜索索引
- 评论系统
- PostgreSQL / MySQL 支持
- OpenAPI / Swagger 文档
