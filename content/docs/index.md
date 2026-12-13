---
title: 文档总览
date: 2026-12-09
tags: [docs]
description: Mdssg 文档总览：安装、配置、写作、站点导航、主题、Mermaid、导出、插件与部署。
---

Mdssg 是一个**纯 Go、零第三方依赖**的 Markdown 静态站点生成器。Markdown 解析、HTML 渲染、站点构建、标签/归档/RSS/sitemap、PDF 导出和本地预览全部由 Go 标准库完成，最终产物是可以直接托管的静态文件。

这个站点本身就是用 Mdssg 构建的：你看到的目录树、页内目录、代码高亮和 Mermaid 图都由项目自身在构建期生成。

## 从这里开始

1. [快速开始](/posts/docs/getting-started/)：安装、创建站点、写第一篇文章
2. [配置](/posts/docs/configuration/)：`site.json` 全部字段与命令行参数
3. [内容与 Front matter](/posts/docs/content/)：目录、URL、front matter、草稿
4. [站点导航与页内目录](/posts/docs/navigation/)：左侧目录树、`side.md`、右侧 TOC

## 能力地图

- **内容**：CommonMark 0.31.2 全量示例兼容、GFM 表格/任务列表、front matter、嵌套内容目录
- **站点**：文档优先首页、`/posts/`、标签云、按年归档、搜索页、404、RSS、sitemap、robots
- **阅读**：全站搜索、自动目录树、页内 TOC、滚动高亮、面包屑、明暗主题、移动端抽屉、代码复制
- **输出**：内联 SVG、矢量 PDF、原始 Markdown、`llms.txt`
- **扩展**：构建时 IO 插件，把外部命令的 PNG/JPEG/SVG/文本输出嵌入 HTML 与 PDF
- **工程**：增量构建、并行渲染、插件缓存、开发服务器与浏览器自动刷新
- **部署**：静态托管、Nginx、对象存储与发布前检查
- **图表**：冻结 Mermaid 11.17.2，在构建期渲染 30+ 图表类型

## 设计原则

- **零第三方依赖**：`go.mod` 没有 `require`，只使用标准库和 `go:embed`
- **构建期渲染**：Mermaid、代码高亮和 PDF 都在构建时完成，页面运行时不加载图表 JS
- **确定性输出**：相同输入与插件输出产生稳定结果，页面指纹用于增量构建
- **渐进增强**：页面在关闭 JavaScript 时仍可阅读；主题切换、目录折叠只是增强
- **可覆盖**：内置主题、模板、静态资源和目录树都可以按站点替换

## 版本与兼容性

- Go 工具链固定在 `.mise.toml` 的 **Go 1.27.4**
- Mermaid 冻结在 **11.17.2**，官方文档语料 **1665 / 1665** 解析/渲染通过
- Dagre 类型（flowchart / class / state / ER）以 **5% 归一化几何误差**为目标，已知偏差见仓库中的 `MERMAID_COMPAT.md`
- 站点默认按域名根路径部署；子路径部署需要调整主题里的绝对路径

## 文档约定

- 本文档中的命令默认在站点根目录（与 `site.json` 同级）执行
- 示例 URL 使用 `/posts/.../`，实际路径由 `slug` 和内容目录决定
- 需要覆盖目录树时，在站点根目录添加 `side.md`，格式见[站点导航](/posts/docs/navigation/)
- 命令输出中的 `public` 是默认输出目录，可用 `-o` 或 `outputDir` 修改
