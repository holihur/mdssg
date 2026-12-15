---
title: 构建、运行与排错命令
date: 2026-12-15
tags: [操作系统, 内核, 琥珀书]
description: RISC-V 交叉编译、链接、QEMU 运行、GDB 调试与常用排查命令。
---

## 编译与链接

```bash
riscv64-unknown-elf-gcc -march=rv64gc -mabi=lp64 -ffreestanding -nostdlib \
  -mcmodel=medany -Wall -Wextra -Werror -T linker.ld \
  arch/riscv/entry.S kernel/*.c drivers/*.c -o kernel.elf
```

常用目标：`-c` 只编译、`-S` 产汇编、`-E` 预处理；`-nostdlib -ffreestanding` 避免宿主 libc；`-g` 保留调试信息。

## 运行 QEMU

```bash
qemu-system-riscv64 -machine virt -nographic \
  -bios default -kernel kernel.elf

# 等待 GDB 连接
qemu-system-riscv64 -machine virt -nographic \
  -bios default -kernel kernel.elf -s -S
```

QEMU monitor：`Ctrl-A c` 切换；`info registers`、`xp`、`quit`。`-d int,cpu_reset` 可打印中断/复位日志（量大）。

## GDB

```bash
riscv64-unknown-elf-gdb kernel.elf
(gdb) target remote :1234
(gdb) break kmain
(gdb) continue
(gdb) info registers
(gdb) x/10i $pc
(gdb) p/x $satp
```

## 排错顺序

1. 链接地址/入口/栈/BSS 是否对（`objdump -d`、`readelf -h -S -l`）。
2. 第一条指令能否执行？串口能否输出？先确认控制台。
3. 陷阱入口/栈是否有效（`stvec`、`sscratch`、trapframe 保存）。
4. 页表/权限/`satp`/`sfence.vma`；GDB 查 `scause/stval/sepc`。
5. 用户指针/系统调用/调度/锁；先最小触发再逐步扩大。

下一章：[术语与检查清单](/posts/amber-book/os/reference/glossary-checklist/)。
