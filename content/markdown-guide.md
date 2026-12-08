---
title: Markdown 语法速览
date: 2026-12-01
tags: [markdown, guide]
description: Mdssg 支持的 Markdown 语法示例：标题、强调、代码、表格、任务列表和引用链接。
draft: false
---

# Markdown 语法速览

下面这些示例都由站点生成器直接渲染。

## 文本样式

普通文本、**粗体**、*斜体*、***粗斜体***、~~删除线~~、`行内代码`，以及转义字符 \*not emphasis\*。

## 列表

1. 第一步
2. 第二步
   - 嵌套的无序列表
   - 继续嵌套
3. 第三步

- [x] 已完成的任务
- [ ] 待完成的任务

## 引用与代码

> 引用可以包含 **Markdown** 和 `code`。
>
> 也可以有多段内容。

```go
package main

import "fmt"

func main() {
    fmt.Println("hello, mdssg")
}
```

    // 缩进代码块
    fmt.Println("indented")

## 表格

| 功能 | 是否内置 | 说明 |
| :--- | :------: | ---: |
| Markdown | 是 | AST 解析 |
| 表格 | 是 | GFM 风格 |
| 实时预览 | 是 | 轮询检测 |

## 链接与图片

- [Go 官网](https://go.dev "Go")
- [引用式链接][ref]
- 自动链接：<https://go.dev>
- 图片：![占位图](https://go.dev/images/gophers/large/sitting.svg "Gopher")

[ref]: https://pkg.go.dev "Go 文档"

---

## 硬换行

这一行末尾有两个空格  
所以这里会换行。
