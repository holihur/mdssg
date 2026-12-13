---
title: Mermaid 图鉴
date: 2026-12-13
tags: [docs, mermaid]
description: 在同一个页面里查看 Mdssg 支持的全部 Mermaid 图表类型：流程图、时序图、类图、状态图、ER、甘特、C4、架构、思维导图等。
---

这里不是语法手册，而是**图鉴**：每张图都由 Mdssg 在构建期用纯 Go 渲染成内联 SVG 和 PDF 矢量图，没有浏览器端 Mermaid JavaScript。

点击图片可以放大；页面与 PDF 使用同一份场景数据。

## 流程图 flowchart / graph

```mermaid
flowchart LR
  A[Markdown] --> B{构建}
  B -->|HTML| C[页面]
  B -->|PDF| D[矢量 PDF]
```

`graph` 是 `flowchart` 的旧别名，方向可以是 `TD`、`LR`、`BT`、`RL`。

## 时序图 sequenceDiagram

```mermaid
sequenceDiagram
  participant U as 用户
  participant S as 构建器
  U->>S: mdssg build
  S-->>U: HTML + PDF
  Note over S: 不加载客户端 JS
```

## 类图 classDiagram

```mermaid
classDiagram
  class Post {
    +String title
    +render()
  }
  class PDF {
    +export()
  }
  Post --> PDF : 导出
```

## 状态图 stateDiagram-v2

```mermaid
stateDiagram-v2
  [*] --> Draft
  Draft --> Published: publish
  Published --> Archived
  Archived --> [*]
```

## ER 图 erDiagram

```mermaid
erDiagram
  CUSTOMER ||--o{ ORDER : places
  ORDER ||--|{ LINE-ITEM : contains
```

## 甘特图 gantt

```mermaid
gantt
  title 发布计划
  dateFormat YYYY-MM-DD
  section 构建
  内容冻结 :done, 2026-01-01, 2d
  构建与导出 :active, 2026-01-03, 3d
```

## 用户旅程 journey

```mermaid
journey
  title 阅读体验
  section 进入
    打开首页: 5: 读者
    搜索: 4: 读者
  section 阅读
    打开文章: 5: 读者
```

## 时间线 timeline

```mermaid
timeline
  title 琥珀书
  2024 : Rust
  2025 : Go / C / C++
  2026 : eBPF / WASM
```

## Git 图 gitGraph

```mermaid
gitGraph
  commit id: "init"
  branch docs
  checkout docs
  commit id: "gallery"
  checkout main
  merge docs
```

## 饼图 pie

```mermaid
pie title 构建耗时
  "Markdown" : 40
  "PDF" : 35
  "SVG" : 25
```

## 象限图 quadrantChart

```mermaid
quadrantChart
  title 优先级
  x-axis 低成本 --> 高成本
  y-axis 低价值 --> 高价值
  文档: [0.2, 0.8]
  插件: [0.8, 0.7]
```

## 柱线图 xychart-beta

```mermaid
xychart-beta
  title "构建趋势"
  x-axis [Jan, Feb, Mar]
  y-axis "秒" 0 --> 60
  bar [42, 38, 31]
  line [42, 38, 31]
```

## 桑基图 sankey-beta

```mermaid
sankey-beta
  Markdown,HTML,70
  Markdown,PDF,30
```

## 数据包图 packet-beta

```mermaid
packet-beta
  title TCP header
  0-15: "Source Port"
  16-31: "Destination Port"
  32-63: "Sequence Number"
```

## 雷达图 radar-beta

```mermaid
radar-beta
  axis syntax, support, speed, docs
  curve mdssg {90, 95, 85, 80}
  curve baseline {60, 70, 80, 90}
```

## 矩形树图 treemap-beta

```mermaid
treemap-beta
  "content"
    "docs": 40
    "amber-book": 35
```

## 思维导图 mindmap

```mermaid
mindmap
  root
    Markdown
    PDF
    SVG
```

## 树形视图 treeview-beta

```mermaid
treeview-beta
  A
    B
```

## 看板 kanban

```mermaid
kanban
  Todo
    Write gallery
  Doing
    Render SVG
  Done
    Parse Markdown
```

## 块图 block

```mermaid
block
  A
  B
  A --> B
```

## 架构图 architecture-beta

```mermaid
architecture-beta
  group api(cloud)[API]
  service web(server)[Web] in api
  service db(database)[DB] in api
  web:R -- L:db
```

## C4 上下文图 C4Context

```mermaid
C4Context
  Person(dev, "作者")
  System(mdssg, "Mdssg")
  Rel(dev, mdssg, "写 Markdown")
```

`C4Container`、`C4Component`、`C4Dynamic`、`C4Deployment` 使用同一个 C4 渲染器。

## 需求图 requirementDiagram

```mermaid
requirementDiagram
  requirement r {
    id: 1
    text: x
  }
```

## 铁路图 railroad-beta

```mermaid
railroad-beta
  a = "x" ;
```

## 鱼骨图 ishikawa-beta

```mermaid
ishikawa-beta
  构建失败
    语法错误
    字体缺失
```

## 泳道图 swimlane-beta

```mermaid
swimlane-beta
  A --> B
```

## 事件建模 eventmodeling

```mermaid
eventmodeling
  tf 1 A
```

## Wardley 图 wardley-beta

```mermaid
wardley-beta
  component A [0.5, 0.5]
```

## 维恩图 venn-beta

```mermaid
venn-beta
  set A
  set B
  union A,B["Both"]
```

## Cynefin 图 cynefin-beta

```mermaid
cynefin-beta
  clear
    A
```

## ZenUML

```mermaid
zenuml
  A->B: hello
```
