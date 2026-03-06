---
title: 把 SSG 数据接入 Go 后端
slug: migrate-ssg-to-go-backend
summary: 这是一个示例文章，用来演示如何把静态站点文章导入到 Gin + GORM 后端。
tags:
  - Go
  - Gin
  - SSG
category: Blog
date: 2026-03-06
cover_image: /images/posts/migrate-cover.png
status: published
---

# 把 SSG 数据接入 Go 后端

如果你现在的博客文章是通过 Markdown + front matter 生成的，
那么这个后端可以直接扫描内容目录并把文章导入 SQLite。

后续前端可以：

1. 在构建时拉取 `/api/v1/posts`
2. 在运行时按 slug 拉取 `/api/v1/posts/:slug`
3. 通过管理接口维护文章内容
