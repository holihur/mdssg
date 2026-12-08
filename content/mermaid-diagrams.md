---
title: Mermaid 图表
date: 2026-12-06
tags: [mermaid, diagram]
description: 在 Markdown 中使用 mermaid 代码块绘制流程图、时序图和类图，构建时由 Go 渲染为 SVG 和 PDF 矢量图。
draft: false
---

# Mermaid 图表

用 `mermaid` 围栏代码块即可插入图表，构建时由 Go 渲染成内联 SVG（网页）和矢量图形（PDF），不加载 JavaScript。

## 流程图

```mermaid
graph TD
  A[Markdown] --> B[AST]
  B --> C[HTML]
  C --> D[Static Site]
  D --> E{Deploy}
  E -->|Pages| F[CDN]
  E -->|Self-hosted| G[Server]
```

## 时序图

```mermaid
sequenceDiagram
  participant User
  participant CLI as mdssg
  participant FS as filesystem
  User->>CLI: mdssg build
  CLI->>FS: render content
  FS-->>CLI: public/
  CLI-->>User: done
```

## 类图

```mermaid
classDiagram
  class Post {
    +string Title
    +string Slug
    +time.Time Date
    +Render() HTML
  }
  class Site {
    +string Title
    +Build() error
  }
  Site "1" --> "*" Post: contains
```

> SVG 使用站点 CSS 变量配色，会跟随页脚的 Auto / Light / Dark 主题自动变化。
