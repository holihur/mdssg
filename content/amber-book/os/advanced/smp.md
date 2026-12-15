---
title: 05 SMP、多核与原子性
date: 2026-12-15
tags: [操作系统, 内核, 琥珀书]
description: 多核启动、per-CPU、IPI、TLB shootdown、原子/内存序与调度。
---

- 启动：一个 hart 引导，其他 hart 在 park 循环等待；通过 SBI HSM 启动/停止 hart。
- per-CPU：每核独立运行队列、栈、timer、current 指针；共享数据用锁/原子/RCU 等。
- IPI：核间中断用于调度唤醒/函数调用/TLB shootdown；发送者等待目标确认。
- TLB：切换页表/修改映射需本地 `sfence.vma`；跨核修改需 IPI 通知。
- 内存序：acquire/release、fence、原子 RMW；锁必须配对屏障，不能只靠 `volatile`。
- 原则：先单核正确，再加锁/隔离；多核 bug 往往来自共享状态、缓存/TLB、调度竞态。

下一章：[06 可移植性、性能与安全边界](/posts/amber-book/os/advanced/portability/)。
