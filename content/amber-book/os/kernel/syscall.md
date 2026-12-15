---
title: 06 系统调用与用户态
date: 2026-12-15
tags: [操作系统, 内核, 琥珀书]
description: 用户态/内核态切换、ecall、trapframe、系统调用分派与参数校验。
---

> **本章产出**：用户程序能通过 `ecall` 请求内核服务，内核校验参数后返回结果。

## 边界

- 用户程序运行在 U-mode，不能访问内核页/设备/CSR；需要服务时执行 `ecall`。
- 硬件保存 `sepc/scause/stval`，跳到 `stvec`；内核保存完整 trapframe（含用户寄存器），区分“来自 U 的 ecall”与普通异常。
- 系统调用号/参数按 ABI：如 `a7`=调用号，`a0–a5`=参数，返回值放 `a0`；返回前恢复寄存器、`sepc` 指向下一条指令，`sret` 回 U-mode。

## 最小调用集合

`write`（控制台/文件）、`exit`、`yield`、`getpid`、`brk/mmap`（可选）、`open/read/write/close`（文件系统后）。内核必须：

- 校验用户指针（是否在用户地址空间、可读/可写、长度不溢出）；
- 不要把用户指针直接当内核指针解引用而不检查；
- 错误返回负错误码/约定值，不能 panic 整个内核。

## 验证

- 用户程序打印字符串/退出；传非法指针/超大长度返回错误而非内核崩溃。
- 能说明 `ecall` 从 U 到 S 再 `sret` 的完整寄存器变化。

下一章：[07 进程：ELF、fork/exec/wait](/posts/amber-book/os/kernel/process/)。
