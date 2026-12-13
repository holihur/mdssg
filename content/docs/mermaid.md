---
title: Mermaid 图表
date: 2026-12-09
tags: [docs, mermaid]
description: 用 mermaid 代码块绘制图表，构建期渲染为内联 SVG 和 PDF 矢量图。
---

在 Markdown 中使用 `mermaid` 围栏代码块，构建时会由 Go 渲染成**内联 SVG**（网页）和**矢量图形**（PDF）。运行时不加载任何 Mermaid JavaScript，也不依赖 CDN。

想一次看全所有图表类型，请打开 [Mermaid 图鉴](/posts/docs/mermaid-gallery/)。

## 基本用法

````markdown
```mermaid
flowchart TD
  A[Markdown] --> B[AST]
  B --> C[HTML]
  C --> D[Static site]
```
````

渲染结果（点击图表可放大）：

```mermaid
flowchart TD
  A[Markdown] --> B[AST]
  B --> C[HTML]
  C --> D[Static site]
```

时序图：

```mermaid
sequenceDiagram
  participant U as User
  participant S as Server
  U->>S: GET /posts/
  S-->>U: HTML + inline SVG
```

## 支持的图表

冻结 Mermaid **11.17.2** 文档语料中的全部图表类型，官方语料 **1665 / 1665** 解析/渲染通过：

- flowchart / graph：形状、箭头、子图、样式、多目标
- sequenceDiagram：参与者、激活条、loop/alt/opt/par/critical/break、autonumber、Note、create/destroy
- classDiagram：成员、注解、命名空间、继承/组合/聚合/依赖、基数
- stateDiagram / stateDiagram-v2：复合状态、fork/join/choice、start/end
- erDiagram：实体、属性、基数与关系标记
- gantt、journey、timeline、gitGraph、kanban
- pie、quadrantChart、xychart、sankey、treemap、radar、packet
- mindmap、treeview、block、architecture、requirement、C4、railroad、ishikawa、swimlane、wardley、eventmodeling、zenuml、cynefin、venn

## 配置与指令

```json
{ "mermaid": true }
```

- `"mermaid": false` 时图表降级为普通代码块
- 支持图表顶部的 YAML front matter、`accTitle` / `accDescr` 和 `%%{init: ...}%%` 主题指令
- SVG 使用站点 CSS 变量配色，跟随 Auto / Light / Dark
- PDF 中直接绘制矢量线和文本，缩放不失真

## 诊断

非法或不支持的语法会返回带**图表类型、行号和原因**的 `DiagnosticError`，不会静默渲染成空图或回退到客户端 JavaScript。

有效的官方语法不会被静默降级；如果某个语法还没有实现，构建会明确失败，便于定位。

## 兼容性工具

仓库提供两个开发期工具：

```bash
# 冻结语料解析/渲染门禁，要求 1665/1665
MERMAID_CORPUS=/tmp/mermaid-corpus ./tools/mermaid-compat.sh

# 与官方参考 SVG 比较拓扑和几何
./tools/mermaid-parity.sh path/to/fixtures -tol 0.05 -fail
```

- `cmd/mermaidcompat` 只检查解析/渲染是否成功，是回归门禁
- `cmd/mermaidparity` 读取成对的 `NAME.mmd` / `NAME.svg`，比较节点、边、标签、连接关系和**布局相对几何**
- 节点中心按各自布局包围盒归一化，排除画布边距和 note 占位；**5% 误差目标当前 42/42 = 100%**
- 全部参考图通过，最大归一化误差 2.653%；实现细节见仓库的 `MERMAID_COMPAT.md`

## 性能与缓存

- 图表在构建期渲染，内联进 HTML，不产生额外网络请求
- 增量构建会复用未变化页面的输出；图表变化会重新生成 HTML 和 PDF
- 大型图表会增加构建时间，但不会影响页面运行时性能

## 已知限制

- 冻结在 11.17.2，不追随上游新版本
- 需要交互的 Mermaid 特性（动画、tooltip、点击）不会在静态输出中实现
- 图标使用固定的静态占位集，不加载 Iconify 在线资源
- `layout: elk` 保留语法，实际使用 Dagre 布局

更多细节和逐类型偏差见仓库中的 `MERMAID_COMPAT.md` 与 `MERMAID_PARITY.md`。
