---
title: C++：抽象成本
date: 2026-12-12
tags: [cpp, 琥珀书]
description: 16 章已全部落地：从对象生命周期、RAII 和模板写到 ABI、并发、插件边界和 C++ 项目。
---

> **C++ 的复杂度不是荣誉。** 每个抽象都要回答：省了什么，藏了什么，二进制代价是什么。

这个栏目按四个部分推进：

```text
Part 1  对象与生命周期  编译模型、RAII、拷贝/移动、智能指针
Part 2  类型与抽象      模板/concepts、ADL、STL/ranges、异常、constexpr/modules/coroutines
Part 3  系统与性能      分配器、并发、ABI、动态库
Part 4  项目与质量      无锁队列、插件宿主、sanitizer、API/ABI 审查
```

## Part 1 对象与生命周期

| # | 章节 | 核心问题 |
| --- | --- | --- |
| 01 | [编译模型、ODR 与链接](/posts/amber-book/cpp/compilation/) | 头文件里的定义为什么会让链接器报错 |
| 02 | [对象生命周期与值类别](/posts/amber-book/cpp/lifetime/) | 一个对象什么时候开始、什么时候结束 |
| 03 | [构造、析构、RAII 与 Rule of 0/5](/posts/amber-book/cpp/raii/) | 资源即对象，失败路径也要析构 |
| 04 | [拷贝、移动与所有权](/posts/amber-book/cpp/move/) | move 不是“搬内存”，是状态转移 |
| 05 | [智能指针与资源边界](/posts/amber-book/cpp/smart-pointers/) | `unique_ptr` 默认，`shared_ptr` 不是万能 |

## Part 2 类型与抽象

| # | 章节 | 核心问题 |
| --- | --- | --- |
| 06 | [模板与 concepts](/posts/amber-book/cpp/templates/) | 约束、推导、编译期接口 |
| 07 | [重载、ADL 与名字查找](/posts/amber-book/cpp/overload/) | 为什么 `swap` 要两段式 |
| 08 | [STL 与 ranges](/posts/amber-book/cpp/stl/) | 迭代器、算法、view、惰性求值 |
| 09 | [异常、`noexcept` 与错误策略](/posts/amber-book/cpp/exceptions/) | 异常安全、错误码、边界 |
| 10 | [`constexpr`、modules、coroutines](/posts/amber-book/cpp/compile-time/) | 编译期计算、编译单元边界、惰性执行 |

## Part 3 系统与性能

| # | 章节 | 核心问题 |
| --- | --- | --- |
| 11 | [分配器、缓存与对象布局](/posts/amber-book/cpp/allocator/) | 一次分配、一次 cache miss 的真实成本 |
| 12 | [并发、atomics 与内存模型](/posts/amber-book/cpp/concurrency/) | 数据竞争、happens-before、无锁的代价 |
| 13 | [ABI、动态库与插件边界](/posts/amber-book/cpp/abi/) | 符号、布局、`extern "C"`、`dlopen` |

## Part 4 项目与质量

| # | 章节 | 交付物 |
| --- | --- | --- |
| 14 | [无锁队列 + 调度器](/posts/amber-book/cpp/lockfree/) | 能压测、能退出、有内存序说明 |
| 15 | [C++ plugin host 消费 C `wire` ABI](/posts/amber-book/cpp/plugin-host/) | RAII 包装、插件加载、错误转换 |
| 16 | [sanitizer、fuzz、benchmark、API/ABI 审查](/posts/amber-book/cpp/quality/) | 可重复的质量门 |

## 怎么用

- 先值语义和 RAII，再谈模板
- 每个抽象都要有成本说明和边界测试
- 不写“特性巡礼”；代码必须能编译、能运行、能量化

从[编译模型、ODR 与链接](/posts/amber-book/cpp/compilation/)开始。
