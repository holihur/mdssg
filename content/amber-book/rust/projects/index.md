---
title: 项目：试锋｜实战作品
date: 2026-12-10
tags: [rust, 琥珀书]
description: 四个不依赖框架的项目 + 一次发布：把 Rust 能力变成能拿出去的作品。
---

> **项目的战利品**：不是更多笔记，而是四个能运行、能测试、能讲清楚的项目，以及一次真正的发布。

基础让你会写，原理让你懂代价。项目只做一件事：**把能力变成作品。**

```mermaid
flowchart LR
  A["CLI 工具"] --> B["追加式存储"]
  B --> C["迷你语言"]
  C --> D["并发任务队列"]
  D --> E["发布与维护"]
```

## 四个项目

| 项目 | 练什么 | 交付物 |
| --- | --- | --- |
| [项目 01](/posts/amber-book/rust/projects/cli/) | 参数、stdin/stdout、错误码、管道、集成测试 | 一个可发布的日志统计 CLI |
| [项目 02](/posts/amber-book/rust/projects/storage/) | 追加日志、索引、恢复、压缩、崩溃一致性 | 一个可重开的键值存储 |
| [项目 03](/posts/amber-book/rust/projects/language/) | 词法、递归下降、AST、求值、错误定位 | 一个迷你表达式语言 |
| [项目 04](/posts/amber-book/rust/projects/concurrency/) | 线程池、有界队列、背压、取消、优雅退出 | 一个并发任务队列 |
| [项目 05](/posts/amber-book/rust/projects/release/) | CI、文档、semver、安全、可观测性 | 一次可维护的发布 |

## 规则

- **前四个项目只用标准库**：不靠框架，先把问题写清楚。
- **每个项目先写规格**：输入、输出、失败路径、边界。
- **测试跟着项目走**：单元测试 + 集成测试 + 失败用例。
- **最终要能演示**：一条命令跑起来，别人能复现。
- **项目允许用工具**：CI、clippy、semver-check、audit；但核心逻辑自己写。

## 交付标准

一个项目算完成，需要满足：

1. `cargo test` 全绿
2. `cargo clippy -- -D warnings` 通过
3. 有 README：怎么构建、怎么用、已知限制
4. 有错误处理和退出码
5. 有一个真实的失败用例测试
6. 能被别人用一条命令跑起来

从[项目 01：日志统计 CLI](/posts/amber-book/rust/projects/cli/)开始。
