---
title: 02 工具链、QEMU 与第一个裸机程序
date: 2026-12-15
tags: [操作系统, 内核, 琥珀书]
description: 交叉编译、链接地址、QEMU virt/OpenSBI、最小启动和退出方式。
---

> **本章产出**：用 C/汇编、链接脚本和 QEMU 跑起一个最小程序，通过 SBI 打印字符并退出。

## 工具与运行

```bash
riscv64-unknown-elf-gcc --version
qemu-system-riscv64 --version
qemu-system-riscv64 -machine virt -nographic \
  -bios default -kernel kernel.elf
```

QEMU `virt` 默认加载 OpenSBI，内核运行在 S-mode，链接地址通常为 `0x80200000`。如果使用 `-bios none`，则从 M-mode 的 `0x80000000` 开始，需要自己初始化更多东西。

## 最小入口

```c
// main.c
#include <stdint.h>
static inline long sbi_call(long eid, long fid, long a0, long a1, long a2) {
    register long r0 asm("a0") = a0, r1 asm("a1") = a1, r2 asm("a2") = a2;
    register long id asm("a7") = eid;
    asm volatile("ecall" : "+r"(r0) : "r"(id), "r"(fid), "r"(r1), "r"(r2) : "memory");
    return r0;
}
void kmain(void) {
    const char *msg = "hello, kernel\n";
    for (const char *p = msg; *p; p++) sbi_call(0x01, 0, (long)*p, 0, 0); // legacy putchar
    sbi_call(0x53525354, 0, 0, 0, 0); // system_reset(shutdown)
    for (;;) {}
}
```

实际启动还需要 `_start` 汇编设置栈、清零 `.bss`、跳到 `kmain`，以及链接脚本。SBI 调用编号以 OpenSBI 文档为准；教学也可以用 `sbi_console_putchar` 扩展或 virtio/16550 串口。

## 为什么不用标准库

裸机没有 OS，`printf/malloc/exit` 都不存在；需要自己提供 `memcpy/memset`（编译器可能生成调用）、栈、链接布局。先建立“最小运行时”，再写内核。

## 验证

- 能解释 `0x80200000`、SBI、S-mode、`ecall` 各自作用。
- QEMU 能输出一行并干净退出；去掉退出调用时知道如何用 QEMU monitor 退出。

下一章：[03 RISC-V 执行环境、CSR 与汇编](/posts/amber-book/os/basics/riscv-asm/)。
