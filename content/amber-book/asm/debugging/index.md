---
title: 09 调试、反汇编与性能
date: 2026-12-13
tags: [asm, 琥珀书]
description: gdb 的 layout asm、寄存器/内存查看、单步和 perf。
---

> **问题**　程序在一条指令上崩了，怎么知道寄存器里是什么、栈上是谁？

## gdb

```bash
gdb ./prog
layout asm
layout regs
break *0x401000
run
si            # 单步指令
info registers
x/8xg $rsp
x/s $rdi
bt
```

`disassemble /m main` 把源码和汇编混排。

## 崩溃现场

```text
Program received signal SIGSEGV
=> 0x401234 <main+12>: mov (%rax),%rdx
rax = 0
```

`rax=0` 说明解引用了空指针；看 `bt` 和 `info registers` 找来源。

## 栈对齐

调用 libc 前 `rsp` 必须 16 字节对齐；`movaps` 对未对齐地址会崩。在 gdb 里看：

```text
p/x $rsp
```

低 4 位应为 0（call 时可能差 8）。

## perf

```bash
perf stat ./prog
perf record -g ./prog
perf report
```

关注 cycles、instructions、cache-misses、branch-misses。汇编层面的优化要有 perf 证据。

## 结论

- `layout asm/regs` 是最直接的机器视图
- 先看崩溃指令的操作数，再看是谁写坏了寄存器
- 栈对齐错误常表现为 `movaps`/SIMD 崩溃
- perf 回答“哪里慢”，gdb 回答“怎么走到这里”
- 优化前先有基准

## 验证

写一个空指针解引用，用 gdb 找到崩溃指令和寄存器；再用 `perf stat` 看同一程序。
