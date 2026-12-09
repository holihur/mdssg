---
title: 站点导航与页内目录
date: 2026-12-09
tags: [docs]
description: 左侧目录树的自动生成与 side.md 覆盖，右侧页内 TOC，以及响应式布局。
---

文章页有两个导航：左侧的**站点目录树**回答“我在站点的哪里”，右侧的**页内目录（TOC）**回答“我在文章的哪里”。

## 自动目录树

默认按 `content/` 的真实目录结构生成：

```text
content/
├── docs/
│   ├── index.md
│   ├── navigation.md
│   └── theme.md
└── hello-world.md
```

- `docs/index.md` 会成为 `docs` 分组的链接，并用它的 `title` 作为分组名
- 其余目录名会转成可读标题，例如 `getting-started` → `Getting Started`
- 同一层级先列子目录（按标题排序），再列直属文章（按站点日期倒序）
- 只包含已发布文章，草稿不会出现
- 层级来自源文件目录；即使 front matter 自定义了 `slug`，文章仍按原目录归档
- 没有任何已发布文章时不渲染目录树

目录树只出现在文章页和 `/changelog/`，不会出现在首页、标签页、归档页等列表页。

## 用 side.md 覆盖

在站点根目录（与 `site.json` 同级）放置 `side.md`，用嵌套 Markdown 列表描述整棵树：

```text
my-site/
├── site.json
├── side.md          # 可选：自定义目录树
└── content/
```

```markdown
- [文档总览](/posts/docs/)
- 入门
  - [快速开始](/posts/docs/getting-started/)
  - [配置](/posts/docs/configuration/)
- 示例
  - [你好，Mdssg](/posts/hello-world/)
  - [Mermaid 图表](/posts/mermaid-diagrams/)
```

规则：

- 只读取文档中的第一个顶层列表
- 嵌套列表变成子层级
- 带链接的条目可点击；没有链接的条目作为分组标题
- 当前页面对应的链接加上 `aria-current="page"`，父级分组标记为 trail
- 匹配链接时忽略 `?`、`#`、末尾 `/` 和 `index.html`
- 外部链接照常显示，但不会匹配当前页
- 文件不存在、为空或没有列表时自动回退到目录树

用 `sideFile` 改变路径，或禁用覆盖：

```json
{
  "sideFile": "partials/nav.md"
}
```

```json
{
  "sideFile": "-"
}
```

`sideFile` 为 `-` / `none` 时始终使用自动树。

## 页内目录

- 文章正文的 `h2` / `h3` 自动生成嵌套 TOC
- 每个标题获得唯一 `id`，悬停显示 `#` 锚点，支持外部深链
- 单篇文章可用 front matter 关闭：

```markdown
---
toc: false
---
```

- `side.md` 只影响站点树，不影响页内 TOC

## 布局与断点

| 视口 | 站点树 | 页内 TOC |
| --- | --- | --- |
| ≥1280px | 左侧固定列，吸附滚动 | 右侧固定列，吸附滚动 |
| 1100–1279px | 折叠为正文上方的一条 | 右侧吸附 |
| <1100px | 正文上方折叠卡片 | 正文上方折叠卡片 |

- 目录树和 TOC 的展开状态分别保存在 `localStorage` 的 `tree-open`、`toc-open`
- 目录树在 ≥1280px、TOC 在 ≥1100px 默认展开；更窄时默认折叠，手动切换后按记忆恢复
- 移动端展开后限制在 `70dvh` 内，可独立滚动，不会把正文推得太远

## 无障碍

- 站点树使用 `<nav aria-label="Site pages">`，当前页链接带 `aria-current="page"`
- 分组标题不是链接，避免出现无效目标
- 折叠面板使用原生 `<details>/<summary>`，键盘和读屏可直接操作
- 无 JavaScript 时目录默认折叠，但摘要仍可展开
