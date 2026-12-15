---
title: 03 RISC-V 执行环境、CSR 与汇编
date: 2026-12-15
tags: [操作系统, 内核, 琥珀书]
description: RISC-V 寄存器/ABI/特权级、CSR、调用约定与上下文保存需要哪些寄存器。
---

> **本章产出**：能读懂入口/陷阱/上下文切换的汇编，知道哪些寄存器由谁保存。

## 寄存器与 ABI

RV64 有 32 个通用寄存器 `x0–x31`，其中 `x0` 恒为 0。常用 ABI 名：

- `ra`(x1) 返回地址，`sp`(x2) 栈指针，`gp/tp` 全局/线程指针
- `a0–a7` 参数/返回值（系统调用号用 a7）
- `t0–t6` 临时寄存器（调用者保存）
- `s0–s11` 保存寄存器（被调用者保存）
- `fp/s0` 帧指针

调用约定：调用者保存 `ra/t*/a*`，被调用者若要使用 `s*` 必须保存/恢复。上下文切换最少要保存/恢复 `ra/sp/s0–s11` 和返回地址/栈；浮点/向量寄存器按配置决定。

## 特权级与 CSR

- M-mode（固件/OpenSBI）最高；S-mode（内核）；U-mode（用户）。
- CSR 用 `csrr/csrw/csrs/csrc` 访问，如 `sstatus`、`sie`、`stvec`、`sscratch`、`sepc`、`scause`、`stval`、`satp`。
- 陷阱入口：硬件把 `sepc`/`scause`/`stval` 写好，跳到 `stvec` 指向的入口；入口保存寄存器，分派，再 `sret`。
- `sscratch` 常用来暂存内核栈指针/用户栈指针，避免 trap 时没有栈可用。

## 原子与内存序

`lr.w/sc.w`、`amoadd/amoswap`、`fence`；多核/设备 DMA 需要理解内存序。单核最小内核先使用简单关中断/自旋锁，后续再扩展。

## 读汇编的锚点

- 函数入口看 `sp` 减栈、保存 `ra/s*`；返回恢复。
- 中断入口看 CSR 保存与寄存器压栈；返回前恢复并 `sret`。
- 原子/屏障看 `fence`、`amo*`、`lr/sc`。

## 验证

- 能说出 `ra/sp/a0/a7/s0` 在函数调用和 `ecall` 中的角色。
- 能写一个最小 `_start`：设置 `sp`，清零 BSS，调用 C。

下一章：[04 链接脚本、启动流程与内存布局](/posts/amber-book/os/basics/linker-boot/)。
