---
title: CSR、寄存器与 SBI 速查
date: 2026-12-15
tags: [操作系统, 内核, 琥珀书]
description: RISC-V 常用 CSR、OpenSBI SBI 调用、QEMU virt 地址/退出方式。
---

## 常用 CSR（S-mode）

| CSR | 作用 |
| --- | --- |
| `sstatus` | S 模式状态（中断使能/SPP/SUM 等） |
| `sie`/`sip` | S 模式中断使能/挂起 |
| `stvec` | 陷阱入口地址/模式 |
| `sscratch` | 暂存（常存内核栈/用户栈指针） |
| `sepc` | 陷阱返回 PC |
| `scause` | 陷阱原因（最高位=中断） |
| `stval` | 附加信息（如 fault 地址/指令） |
| `satp` | 页表根/模式（Sv39 mode=8） |
| `stimecmp` | Sstc 定时器比较（若支持） |

## SBI（OpenSBI）

- 通过 `ecall`，`a7`=EID，`a6`=FID，`a0–a5` 参数；返回 `a0` 错误码，`a1` 值。
- 常用：定时器（TIME 扩展）、控制台（legacy putchar 或 debug console）、系统复位/关机、HSM 启动 hart。
- QEMU virt + OpenSBI 内核链接地址常用 `0x80200000`；`-bios default` 加载 OpenSBI；`-nographic` 串口到终端。
- 具体 EID/FID 以 OpenSBI 文档/头文件为准；教学可封装 `sbi_call`。

下一章：[页表、异常与系统调用速查](/posts/amber-book/os/reference/tables/)。
