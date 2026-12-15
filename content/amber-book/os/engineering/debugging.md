---
title: 02 调试：QEMU/GDB/panic
date: 2026-12-15
tags: [操作系统, 内核, 琥珀书]
description: QEMU -s -S、GDB 断点/寄存器/页表、panic 现场、三重故障与栈回溯。
---

- 启动调试：`qemu-system-riscv64 ... -s -S`，GDB `target remote :1234`、`file kernel.elf`、`layout asm`。
- 断点：入口/异常处理/调度器；查看 `stvec/satp/sepc/scause/stval`、寄存器、栈、页表；不要长期停在中断里。
- panic：打印 `scause/stval/sepc/ra/sp`、hart、当前进程、任务栈/调用链；保留日志缓冲；必要时 QEMU 退出。
- 常见问题：链接地址错、BSS 未清、栈未对齐/溢出、页表权限、忘记 `sfence.vma`、trap 帧保存不全、用户指针未校验。
- 三重故障/反复 trap：先确认入口栈有效、trap 帧不覆盖、页表映射正确。

下一章：[03 用户程序、shell 与 POSIX 子集](/posts/amber-book/os/engineering/userspace/)。
