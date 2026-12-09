---
title: 导出 PDF 与 Markdown
date: 2026-12-09
tags: [docs]
description: 矢量 PDF、原始 Markdown、llms.txt、RSS、sitemap 和 robots 的输出规则。
---

除 HTML 页面外，Mdssg 还会为每篇文章生成机器可读和可打印的版本。

## PDF

默认启用，输出到 `public/pdf/<slug>.pdf`；文章页标题下方的 **Export** 菜单提供 Download PDF。

```json
{
  "pdf": true,
  "pdfFont": "/usr/share/fonts/truetype/wqy/wqy-zenhei.ttc"
}
```

- **纯 Go 实现**：自写 PDF 写入器、TrueType/TTC 解析、字体子集与 ToUnicode 映射
- **混排字体**：拉丁正文使用系统无衬线字体（DejaVu Sans / Liberation Sans 等），代码使用等宽字体，中文回退到 CJK 字体；三种字体都按实际用字子集嵌入
- **矢量输出**：文字、表格和 Mermaid 图都绘制为矢量图元，不栅格化
- **可搜索**：嵌入 ToUnicode 映射，正文和图表标签可复制、可搜索
- **书签**：按 h1/h2/h3 生成嵌套 PDF 大纲
- **中文字体**：`pdfFont` 指定 CJK 回退字体，并自动探测文泉驿、Noto CJK、PingFang、微软雅黑等；如果系统只有一种字体，会退化为单字体渲染

没有可用字体时：

- 如果 `pdfFont` 为空，自动跳过导出，Export 菜单只保留 Markdown 项
- 如果显式指定了字体但加载失败，构建会报错，方便及时修正

关闭导出：

```json
{ "pdf": false }
```

## 原始 Markdown

启用 `markdown`（默认）时，每篇文章同时输出一份包含 front matter 的原始 Markdown：

```text
public/posts/<slug>.md
```

HTML 文章页会在 `<head>` 中输出 `<link rel="alternate" type="text/markdown">`，并在标题下方的 **Export** 菜单中提供 Raw Markdown。Changelog 输出为 `public/changelog.md`。

原始文件是构建输入的直接副本，适合 agent、LLM 和外部工具读取。

关闭：

```json
{ "markdown": false }
```

关闭后不会生成 `.md`、`/llms.txt` 和 Raw Markdown 菜单项，增量构建会清理遗留文件。

## llms.txt

启用 `markdown` 时还会生成 `/llms.txt`，按 `llms.txt` 约定列出站点标题、描述、文章标题、摘要和对应 `.md` 链接，方便一次性发现全站内容。

## Feed、sitemap 与 robots

| 文件 | 条件 | 内容 |
| --- | --- | --- |
| `/feed.xml` | 始终生成 | RSS 2.0，包含全站文章 |
| `/sitemap.xml` | 设置了 `baseURL` | 首页分页、文章、标签、归档、Changelog |
| `/robots.txt` | 始终生成 | 允许全站抓取；有 `baseURL` 时声明 sitemap |

`baseURL` 也决定 canonical 和 RSS 中的绝对链接。部署到正式域名前记得设置：

```json
{
  "baseURL": "https://example.com"
}
```

## 输出之间的关系

```text
content/foo.md
├── HTML        -> /posts/foo/
├── PDF         -> /pdf/foo.pdf
├── Markdown    -> /posts/foo.md
└── llms.txt    -> 索引中的一条
```

PDF、Markdown 和 HTML 共用同一份解析结果，因此标题、代码高亮、表格和 Mermaid 图在三种输出中保持一致。
