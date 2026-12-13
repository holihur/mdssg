---
title: 并发与运行时：开刃｜并发与运行时
date: 2026-12-12
tags: [go, 琥珀书]
description: goroutine 很便宜，但泄漏、取消和锁竞争不便宜；这一卷把并发和运行时讲清楚。
---

> **并发与运行时战利品**：能设计有界、可取消、可观测的并发，并能用 pprof 找到真正的瓶颈。

Go 的并发原语很简单：

```go
go f()
ch <- v
select { ... }
```

难的是边界：

- 谁启动，谁负责退出？
- channel 谁关闭？
- 队列满了怎么办？
- 取消如何传到最底层？
- 锁保护的是哪段不变量？
- 性能瓶颈在 CPU、分配、锁还是 GC？

这一卷逐个回答。

```mermaid
flowchart LR
  A[goroutine] --> B[channel/select]
  B --> C[context]
  C --> D[sync/atomic]
  D --> E[调度器/GC]
  E --> F[pprof]
```

## 章节

| 章节 | 主题 | 关键问题 |
| --- | --- | --- |
| [07](/posts/amber-book/go/advanced/concurrency/) | goroutine、channel 与 select | 谁启动、谁关闭、谁阻塞 |
| [08](/posts/amber-book/go/advanced/context/) | context、取消与超时 | 取消如何传到边界 |
| [09](/posts/amber-book/go/advanced/sync/) | sync、原子与内存模型 | 锁保护什么 |
| [10](/posts/amber-book/go/advanced/runtime/) | 调度器、GC 与性能 | 时间花在哪 |

## 并发设计的三条底线

1. **有界**：goroutine 数量、队列长度、并发请求都要有上限。
2. **可取消**：每个阻塞点都要能响应 `ctx.Done()`。
3. **可观测**：队列长度、等待时间、失败原因要能看到。

没有这三条，“并发”只是把 bug 藏得更深。

从[第 07 关](/posts/amber-book/go/advanced/concurrency/)开始。
