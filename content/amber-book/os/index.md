---
title: 操作系统：从零写一个内核
date: 2026-12-15
tags: [操作系统, 内核, RISC-V, 琥珀书]
description: 以 RISC-V 64 + QEMU 为主线，从裸机启动、中断、页表、进程、系统调用到文件系统和 shell，重点讲清原理而不是堆代码。
---

> **这套内容的产出**：你能解释操作系统为什么这样工作，并能从零搭起一个最小内核：启动、串口、中断、内存、页表、进程、系统调用、文件系统和 shell。

写操作系统最容易被两种方式带偏：

- 只会复制教程：代码能跑，但不知道为什么这样写。
- 只背概念：知道“页表/中断/调度”，但没见过它们如何落到寄存器和一行行 C 代码。

这套书按“原理 → 最小代码 → 可验证实验”组织，主线是 **RISC-V 64 + QEMU virt + OpenSBI(SBI)**。RISC-V 的指令/CSR/页表比 x86 更简洁，适合把原理看清；每卷也会提示 x86/ARM 的差异。

```mermaid
flowchart LR
  A["裸机<br/>启动/串口"] --> B["陷阱<br/>中断/异常"]
  B --> C["内存<br/>物理/虚拟"]
  C --> D["进程<br/>调度/切换"]
  D --> E["系统调用<br/>用户态"]
  E --> F["文件系统<br/>shell/项目"]
```

## 五卷结构

### 第一卷：基础（把机器叫醒）

| 章节 | 主题 | 完成后你带走 |
| --- | --- | --- |
| [01 全景与学习路线](/posts/amber-book/os/basics/overview/) | 固件/内核/用户态、特权级、启动链 | 能画出 OS 全景图 |
| [02 工具链、QEMU 与第一个裸机程序](/posts/amber-book/os/basics/toolchain-qemu/) | 交叉编译、链接脚本、OpenSBI、运行 | 能跑起最小程序并退出 |
| [03 RISC-V 执行环境、CSR 与汇编](/posts/amber-book/os/basics/riscv-asm/) | 寄存器、特权级、CSR、ABI、调用约定 | 能读懂/写入口与上下文代码 |
| [04 链接脚本、启动流程与内存布局](/posts/amber-book/os/basics/linker-boot/) | 段、入口、栈、BSS、加载地址 | 能解释内核内存怎么排 |
| [05 UART 控制台与早期调试](/posts/amber-book/os/basics/uart-debug/) | SBI 控制台、格式化输出、panic | 能打印第一行内核日志 |
| [06 中断、异常与陷阱入口](/posts/amber-book/os/basics/traps/) | stvec、scause/stval/sepc、保存现场 | 能接住并返回一次异常 |

### 第二卷：内核（让程序跑起来）

| 章节 | 主题 | 完成后你带走 |
| --- | --- | --- |
| [01 物理内存分配器](/posts/amber-book/os/kernel/phys-alloc/) | 内存发现、空闲链表/位图、页分配 | 能管理可用物理页 |
| [02 虚拟内存与 Sv39 页表](/posts/amber-book/os/kernel/vm-sv39/) | 三级页表、映射、权限、satp、TLB | 能建立内核/用户地址空间 |
| [03 内核堆与对象管理](/posts/amber-book/os/kernel/kheap/) | slab/池/对齐、失败处理 | 能安全分配内核对象 |
| [04 上下文切换与任务](/posts/amber-book/os/kernel/context-switch/) | 内核线程、栈、callee-saved 寄存器 | 能在两个任务间切换 |
| [05 调度器与时间片](/posts/amber-book/os/kernel/scheduler/) | 就绪队列、优先级/时间片、定时器 | 能轮转与让出 CPU |
| [06 系统调用与用户态](/posts/amber-book/os/kernel/syscall/) | ecall、trap 帧、参数/返回值、U/S 切换 | 能从用户态调用内核 |
| [07 进程：ELF、fork/exec/wait](/posts/amber-book/os/kernel/process/) | 地址空间、PCB、加载、复制、退出、回收 | 能运行第一个用户程序 |
| [08 文件系统与块设备](/posts/amber-book/os/kernel/fs/) | VFS、inode/dentry/file、ramfs/简单块 FS | 能打开/读写/列目录 |

### 第三卷：进阶（从能跑到讲得清）

| 章节 | 主题 | 完成后你带走 |
| --- | --- | --- |
| [01 设备驱动与中断下半部](/posts/amber-book/os/advanced/drivers/) | 设备模型、virtio、DMA、延迟处理 | 能接一个块/字符设备 |
| [02 锁、同步与并发](/posts/amber-book/os/advanced/locks/) | 原子、自旋锁、睡眠锁、死锁、优先级 | 能保护共享内核数据 |
| [03 管道、终端与基本 IPC](/posts/amber-book/os/advanced/ipc/) | pipe、tty、块读写、阻塞唤醒 | 能让进程通信 |
| [04 信号与用户态异常](/posts/amber-book/os/advanced/signals/) | 信号投递、返回、非法访问处理 | 能解释 kill/segfault 原理 |
| [05 SMP、多核与原子性](/posts/amber-book/os/advanced/smp/) | per-CPU、IPI、TLB shootdown、内存序 | 知道多核要改什么 |
| [06 可移植性、性能与安全边界](/posts/amber-book/os/advanced/portability/) | x86/ARM 差异、隔离、最小权限 | 能从原理迁移到别的架构 |

### 第四卷：工程（做成一个作品）

| 章节 | 主题 | 完成后你带走 |
| --- | --- | --- |
| [01 构建系统、测试与 CI](/posts/amber-book/os/engineering/build-test/) | Make/CMake、QEMU 自动测试、日志 | 能一键构建与回归 |
| [02 调试：QEMU/GDB/panic](/posts/amber-book/os/engineering/debugging/) | 断点、寄存器、页表、栈回溯 | 能定位三重故障/越界 |
| [03 用户程序、shell 与 POSIX 子集](/posts/amber-book/os/engineering/userspace/) | 系统调用封装、init/shell、fork/exec | 能跑交互命令 |
| [04 项目：从启动到 shell](/posts/amber-book/os/engineering/project/) | 里程碑、验收、演示与扩展 | 交付一个可演示内核 |
| [05 路线：网络、图形、容器与虚拟化](/posts/amber-book/os/engineering/roadmap/) | 后续方向与原理入口 | 知道下一步学什么 |

### 第五卷：参考速查

| 篇目 | 内容 |
| --- | --- |
| [CSR、寄存器与 SBI 速查](/posts/amber-book/os/reference/csr-sbi/) | RISC-V CSR、OpenSBI 调用、QEMU 地址 |
| [页表、异常与系统调用速查](/posts/amber-book/os/reference/tables/) | Sv39 PTE、scause、syscall 约定 |
| [构建、运行与排错命令](/posts/amber-book/os/reference/commands/) | 编译/链接/QEMU/GDB 常用命令 |
| [术语与检查清单](/posts/amber-book/os/reference/glossary-checklist/) | 中英文术语、阶段检查清单 |

## 默认环境

- **架构**：RISC-V 64（RV64GC，Sv39，S-mode）。
- **机器**：QEMU `virt`，OpenSBI 作为固件提供 SBI 控制台/定时器/关机；内核链接到 `0x80200000`。
- **工具链**：`riscv64-unknown-elf-gcc` 或 `clang --target=riscv64`、`qemu-system-riscv64`、`riscv64-unknown-elf-gdb`。
- **语言**：C11 + 少量汇编；不需要第三方库（不是“操作系统必须零依赖”，而是教学项目更容易看清）。
- **不追求 POSIX 全兼容**：先实现能解释原理的最小集合，再逐步扩展。

## 怎么读

1. **零基础**：按卷顺序，每章把代码跑通，并用自己的话回答“没有这一步会怎样”。
2. **做过 RTOS/裸机**：重点读 04–08（页表/用户态/进程/文件系统），这些是 RTOS 没有的部分。
3. **只为理解原理**：读每章开头的“为什么/全景”，再看最小代码和“如果换架构”。
4. **想写作品**：跟第四卷里程碑，每阶段加测试/文档，不要一开始就写文件系统。

下一章：[01 全景与学习路线](/posts/amber-book/os/basics/overview/)。
