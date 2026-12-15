---
title: 内核卷：让程序跑起来
date: 2026-12-15
tags: [操作系统, 内核, 琥珀书]
description: 内核卷导览：物理内存、Sv39 页表、内核堆、上下文切换、调度、系统调用、进程与文件系统。
---

> **本卷目标**：从“能打印”走到“能运行用户程序并读写文件”，建立内核的核心抽象。

| 章节 | 主题 |
| --- | --- |
| [01 物理内存分配器](/posts/amber-book/os/kernel/phys-alloc/) | 内存发现、页分配、空闲管理 |
| [02 虚拟内存与 Sv39 页表](/posts/amber-book/os/kernel/vm-sv39/) | 三级页表、映射/权限、satp/TLB |
| [03 内核堆与对象管理](/posts/amber-book/os/kernel/kheap/) | slab/池、对齐、失败处理 |
| [04 上下文切换与任务](/posts/amber-book/os/kernel/context-switch/) | 内核线程、栈、callee-saved |
| [05 调度器与时间片](/posts/amber-book/os/kernel/scheduler/) | 就绪队列、定时器、让出 |
| [06 系统调用与用户态](/posts/amber-book/os/kernel/syscall/) | ecall、trapframe、U/S 切换 |
| [07 进程：ELF、fork/exec/wait](/posts/amber-book/os/kernel/process/) | 地址空间、PCB、加载、回收 |
| [08 文件系统与块设备](/posts/amber-book/os/kernel/fs/) | VFS、inode/file、ramfs/块 FS |

下一章：[01 物理内存分配器](/posts/amber-book/os/kernel/phys-alloc/)。
