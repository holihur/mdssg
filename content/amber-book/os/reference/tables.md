---
title: 页表、异常与系统调用速查
date: 2026-12-15
tags: [操作系统, 内核, 琥珀书]
description: Sv39 PTE 位、常见 scause、ecall/SBI 参数与系统调用约定。
---

## Sv39 PTE

- 39 位 VA：VPN[2:0] 各 9 位，页内偏移 12 位；三级页表，每级 512 项（8 字节）。
- PTE 位：`V`有效、`R/W/X`权限、`U`用户、`G`全局、`A`访问、`D`脏；非叶 PTE 的 R/W/X=0。
- `satp`：MODE=8（Sv39）+ ASID + PPN；切换后 `sfence.vma`。
- 常见权限：内核可读写/执行、用户代码 RX、用户数据 RW、栈 RW（不可执行）、设备 MMIO RW。

## 常见 scause

| 值 | 原因 |
| --- | --- |
| 0 | 指令地址未对齐 |
| 1 | 指令访问错误 |
| 2 | 非法指令 |
| 3 | 断点 |
| 5/7 | load/store 访问错误 |
| 8/9 | U/S ecall |
| 12/13/15 | 指令/load/store page fault |

最高位 1 表示中断（定时器/外部/软件中断）。

## 系统调用约定

- 用户/内核通过 `ecall`；RISC-V Linux 风格：`a7` 系统调用号，`a0–a5` 参数，返回值 `a0`。
- 内核 trapframe 保存全部寄存器；参数/返回值从 trapframe 读写；`sepc` 指向下一条指令。
- 用户指针需校验（范围/权限/长度溢出）；错误返回负错误码/约定。
- SBI 调用：`a7`=EID、`a6`=FID、`a0–a5` 参数；返回 `a0` 错误、`a1` 值。

下一章：[构建、运行与排错命令](/posts/amber-book/os/reference/commands/)。
