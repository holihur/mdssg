---
title: 你好，Mdssg
date: 2026-12-08
tags: [go, markdown, ssg]
description: 用纯 Go 和标准库构建的 Markdown 静态站点生成器，解析、渲染、构建、预览全部内置。
draft: false
---

# 你好，Mdssg

这是一个**纯 Go、零第三方依赖**的 Markdown 静态站点生成器。

Markdown 解析基于 AST：block 容器递归解析，inline 使用 delimiter stack，所以嵌套强调、引用链接、表格和任务列表都能正确处理。

## 快速开始

```bash
mise run build-site   # 构建当前文档站点到 public/
mise run serve        # 本地预览，修改文件后自动重建
```

新建文章：

```bash
go run . new "我的新文章"
go run . build -drafts
```

## 特性

- 标题、段落、引用、分割线
- 有序 / 无序 / 嵌套列表，任务列表
- 围栏代码块与缩进代码块
- GFM 表格、删除线
- 行内代码、强调、链接、图片、自动链接
- 引用式链接（reference links）
- front matter：标题、日期、标签、草稿、摘要、自定义 slug
- 标签页、归档页、分页、RSS、sitemap、robots.txt
- 开发服务器 + 文件监听 + 浏览器自动刷新
- 主题模板可覆盖，静态资源自动复制

> 小提示：`static/` 目录里的文件会被原样复制到输出根目录，主题自带的资源位于 `/static/` 下。
