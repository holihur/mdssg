---
title: 原理｜深水区
date: 2026-12-10
tags: [rust, 琥珀书]
description: 从“会用”到“知道代价”：类型系统、宏、异步、内存序、unsafe、性能与生态。
---

基础让你能写 Rust，原理让你知道每一行代码的**代价、边界和替代方案**。

这一卷不教语法入门。默认你已经能独立写一个带错误处理、测试和模块划分的 Rust 项目，理解所有权、trait、`Result` 和基本并发。

```mermaid
flowchart TD
  A["类型与抽象 / 宏"] --> B["异步 / 并发"]
  B --> C["内存 / 性能 / 生态"]
```

## 学完你能做什么

- 解释泛型单态化、trait object vtable 和“零成本抽象”在什么情况下不成立
- 写 `macro_rules!`、derive，知道什么时候该用宏、什么时候该用函数
- 实现一个最小 `Future` 执行器，理解 `Pin`、`Waker`、取消安全
- 用 `Acquire`/`Release` 推理无锁结构，识别死锁和 false sharing
- 在 `unsafe` 中守住别名规则、内存布局和 FFI 边界，用 Miri 验证
- 用 profiler 和基准找到真实瓶颈，而不是凭直觉优化
- 在 CLI、Web、异步、嵌入式、WASM 等领域地图里选对工具

## 进阶章节

| 章节 | 主题 | 完成后你带走 |
| --- | --- | --- |
| [进阶 01](/posts/amber-book/rust/advanced/type-system/) | 类型系统与抽象成本 | 单态化、vtable、关联类型、对象安全和零成本边界 |
| [进阶 02](/posts/amber-book/rust/advanced/macros/) | 宏与代码生成 | `macro_rules!`、derive、过程宏和构建期代码生成 |
| [进阶 03](/posts/amber-book/rust/advanced/async/) | Future、Pin 与执行器 | 手写最小 executor，理解取消和阻塞的代价 |
| [进阶 04](/posts/amber-book/rust/advanced/concurrency/) | 原子、内存序与并发结构 | 用 Acquire/Release 推理，识别死锁和伪共享 |
| [进阶 05](/posts/amber-book/rust/advanced/memory/) | 内存布局、别名与 unsafe | `repr`、`MaybeUninit`、别名规则、Miri 和 FFI |
| [进阶 06](/posts/amber-book/rust/advanced/performance/) | 性能工程与测量 | 建立基准、找热点、减少分配、验证优化 |
| [进阶 07](/posts/amber-book/rust/advanced/ecosystem/) | 生态、工程与领域地图 | workspace、features、semver、发布和各领域选型 |

## 怎么读

- **按顺序**：类型和宏是后面异步、内存、性能的基础。
- **每章都要有基准或测试**：进阶内容不接受“看起来对”。
- **读源码**：至少读一次标准库里对应的实现。
- **写完再让 AI 审查**：原理的问题，AI 更容易自信地答错。

从[类型系统与抽象成本](/posts/amber-book/rust/advanced/type-system/)开始。
