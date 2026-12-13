---
title: Go：工程与运行时
date: 2026-12-12
tags: [go, 琥珀书]
description: Go 的关键字很少，判断很多。18 章：语言、并发、运行时、项目与质量。
---

> **这套内容的产出**：一个能上线、能观测、能维护的 Go 服务，以及解释它为什么这样设计的能力。

Go 的语法很少，少到 AI 可以在 8 秒内写出一段“看起来完全正确”的代码。

但真正的工作从第 9 秒开始：

- 这个 goroutine 谁负责退出？
- 这个 `context.Background()` 会不会让请求永远取消不了？
- 这个 `error` 被 `_` 掉之后，事故时还能查到原因吗？
- 这个 `sync.Mutex` 保护的是哪一段不变量？
- 这个接口是为调用方设计的，还是为“以后可能扩展”设计的？

Go 把复杂度从语法赶到了**工程、并发和运行时**。这套内容只盯三件事。

```mermaid
flowchart LR
  A["基础<br/>01-06"] --> B["并发与运行时<br/>07-10"]
  B --> C["项目 11-14<br/>项目与发布"]
  C --> D["质量 15-18<br/>质量与 AI"]
```

## 结构

- **基础（01–06）**：工具链、类型与接口、切片与 map、错误、泛型、测试与模块。把“能写”变成“知道为什么这样写”。
- **并发与运行时（07–10）**：goroutine、channel、context、sync、调度器、GC、pprof。知道并发和运行时什么时候会咬人。
- **项目（11–14）**：并发健康检查 CLI、HTTP JSON 服务、反向代理、单二进制部署。交出能演示、能部署的网络工具。
- **质量（15–18）**：表驱动、fuzz、race、基准、API 审查、AI 质量门、生产事故。守住上线后的质量。

## 章节

### 基础

| 章节 | 主题 |
| --- | --- |
| [01 工具链与第一行 Go](/posts/amber-book/go/toolchain/) | `go` 命令、模块、格式化与构建 |
| [02 类型、接口与零值](/posts/amber-book/go/types/) | 零值可用、隐式接口、nil 陷阱 |
| [03 切片、map 与内存布局](/posts/amber-book/go/slices/) | slice header、扩容、别名、map 成本 |
| [04 错误、panic 与恢复](/posts/amber-book/go/errors/) | `%w`、`errors.Is/As`、边界 |
| [05 泛型与约束](/posts/amber-book/go/generics/) | 类型参数、`~`、什么时候不用 |
| [06 测试、基准与模块](/posts/amber-book/go/testing/) | 表驱动、`t.Cleanup`、模块边界 |

### 并发与运行时

| 章节 | 主题 |
| --- | --- |
| [07 goroutine、channel 与 select](/posts/amber-book/go/advanced/concurrency/) | 启动、关闭、背压、泄漏 |
| [08 context、取消与超时](/posts/amber-book/go/advanced/context/) | 传播、截止时间、优雅退出 |
| [09 sync、原子与内存模型](/posts/amber-book/go/advanced/sync/) | 锁、RWMutex、atomic、锁顺序 |
| [10 调度器、GC 与性能](/posts/amber-book/go/advanced/runtime/) | GMP、逃逸、pprof、trace |

### 项目

| 章节 | 主题 |
| --- | --- |
| [11 项目 01｜并发健康检查 CLI](/posts/amber-book/go/projects/cli/) | `net/http`、有界并发、超时、退出码 |
| [12 项目 02｜HTTP JSON 服务](/posts/amber-book/go/projects/http/) | 路由、中间件、超时、优雅退出 |
| [13 项目 03｜反向代理与限流](/posts/amber-book/go/projects/proxy/) | `httputil`、中间件、令牌桶、退出 |
| [14 项目 04｜单二进制部署](/posts/amber-book/go/projects/release/) | 交叉编译、版本注入、容器、pprof |

### 质量

| 章节 | 主题 |
| --- | --- |
| [15 测试进阶](/posts/amber-book/go/quality/testing/) | fuzz、race、基准、覆盖率幻觉 |
| [16 审查与 API 设计](/posts/amber-book/go/quality/review/) | 接口、错误、goroutine 所有权 |
| [17 AI 生成 Go 代码的质量门](/posts/amber-book/go/quality/ai/) | 规格、测试、依赖与人工签字 |
| [18 生产质量与事故](/posts/amber-book/go/quality/production/) | SLO、灰度、pprof、复盘 |

## 怎么练

每一章固定四件事：

1. **本章产出**：学完你手上多出什么
2. **最小可运行代码**：只依赖标准库
3. **常见错误**：编译器不报、线上会炸的那种
4. **验证**：完成标准

建议节奏：

- 有语言基础：基础快速过，重点做 03、04、06
- 只写业务：从 07、08、09 开始补并发
- 要上线：项目、质量连着做
- 带团队 / 接 AI 代码：质量的 16–18 必读

## 和 Rust 系列的关系

Rust 和 Go 各有各的发挥空间。这套 Go 内容不把 Rust 的 ownership、trait、宏、async 换成 Go 语法重写一遍：

- **Rust**：所有权、借用、trait、零成本抽象、`unsafe` 边界，强在编译期证明和底层控制
- **Go**：接口、goroutine、context、GC、`net/http`、单二进制部署，强在工程收敛和网络服务

所以 Go 线的重点是：

- 用 `net/http` 和 `context` 写网络工具，而不是手写执行器
- 用 GMP、GC、pprof 解释运行时行为
- 用一次交叉编译和一个小容器交付服务
- 用 race、fuzz、benchmark 抓住工程问题

两套都学，你会同时拥有**证明正确**和**交付系统**的能力。

从[工具链](/posts/amber-book/go/toolchain/)开始。
