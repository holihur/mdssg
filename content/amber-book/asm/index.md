---
title: ASM：机器指令
date: 2026-12-13
tags: [asm, 琥珀书]
description: x86-64 Linux 汇编：寄存器、栈、ABI、系统调用、编译器输出和内联汇编。
---

> 不是“手写汇编替代 C”，而是看懂机器实际执行了什么。

平台：x86-64 / Linux / GAS（AT&T 语法，示例同时给 Intel 反汇编）。

## 章节

| # | 章节 | 核心问题 |
| --- | --- | --- |
| 01 | [最小汇编程序与工具链](/posts/amber-book/asm/minimal/) | `as`、`ld`、`_start`、退出系统调用 |
| 02 | [寄存器、寻址与数据宽度](/posts/amber-book/asm/registers/) | `rax/eax/ax/al`、RIP 相对寻址、字节序 |
| 03 | [移动、算术与逻辑指令](/posts/amber-book/asm/instructions/) | `mov/lea/add/imul/and/shl` 到底做什么 |
| 04 | [栈、函数调用与 ABI](/posts/amber-book/asm/stack-abi/) | `rsp/rbp`、`call/ret`、参数寄存器、对齐 |
| 05 | [控制流：比较、跳转与循环](/posts/amber-book/asm/control/) | flags、`cmp/test`、`jcc`、跳转表 |
| 06 | [数据、字符串与内存](/posts/amber-book/asm/data/) | `.data/.bss/.rodata`、`rep movsb`、PIC |
| 07 | [Linux 系统调用](/posts/amber-book/asm/syscalls/) | syscall ABI、返回值、`errno`、最小 `cat` |
| 08 | [从 C 到汇编](/posts/amber-book/asm/c-to-asm/) | `gcc -S`、`objdump`、优化后的真实代码 |
| 09 | [调试、反汇编与性能](/posts/amber-book/asm/debugging/) | gdb、`layout asm`、perf、栈对齐 |
| 10 | [内联汇编与边界](/posts/amber-book/asm/inline-asm/) | 约束、clobber、`volatile`、什么时候不要用 |

## 读法

每章只回答一个问题：

```text
问题 → 指令/寄存器证据 → 结论 → 边界 → 验证
```

不要背指令表。先能解释一个最小程序，再解释编译器输出。

从[最小汇编程序](/posts/amber-book/asm/minimal/)开始。
