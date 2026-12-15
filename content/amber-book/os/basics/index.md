---
title: 基础卷：把机器叫醒
date: 2026-12-15
tags: [操作系统, 内核, 琥珀书]
description: 基础卷导览：启动链、工具链/QEMU、RISC-V 汇编与 CSR、链接脚本、串口与陷阱入口。
---

> **本卷目标**：从裸机开始，让 CPU 执行你的 C 代码、打印日志、接住一次异常，并理解 RISC-V 特权级和启动地址。

| 章节 | 主题 |
| --- | --- |
| [01 全景与学习路线](/posts/amber-book/os/basics/overview/) | 启动链、特权级、模块地图 |
| [02 工具链、QEMU 与第一个裸机程序](/posts/amber-book/os/basics/toolchain-qemu/) | 交叉编译、OpenSBI、运行与退出 |
| [03 RISC-V 执行环境、CSR 与汇编](/posts/amber-book/os/basics/riscv-asm/) | 寄存器/ABI/特权级/CSR |
| [04 链接脚本、启动流程与内存布局](/posts/amber-book/os/basics/linker-boot/) | 段、栈、BSS、加载地址 |
| [05 UART 控制台与早期调试](/posts/amber-book/os/basics/uart-debug/) | SBI 控制台、printf、panic |
| [06 中断、异常与陷阱入口](/posts/amber-book/os/basics/traps/) | stvec/scause/sepc、现场保存 |

下一章：[01 全景与学习路线](/posts/amber-book/os/basics/overview/)。
