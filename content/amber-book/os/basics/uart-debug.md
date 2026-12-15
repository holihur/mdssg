---
title: 05 UART 控制台与早期调试
date: 2026-12-15
tags: [操作系统, 内核, 琥珀书]
description: SBI 控制台、最小 printf、panic 与早期调试手段。
---

> **本章产出**：内核能稳定打印格式化日志；panic 能打印原因/寄存器/调用者并停机。

## 控制台路径

- 教学最小路径：SBI legacy `console_putchar`（或 debug console 扩展）。
- 真实驱动路径：UART 16550/PL011 寄存器（QEMU virt 常用 NS16550A），中断/ FIFO/波特率初始化。
- 早期调试应在任何锁/页表之前可用；panic 不能再依赖复杂子系统。

## 最小 printf

实现 `kprintf` 支持 `%s %c %d %x %p %%` 即可；注意：

- 缓冲区长度边界、整数长度/符号、无浮点。
- 重入/中断安全：panic 时关闭中断或用无锁缓冲；普通日志考虑锁/每 CPU 缓冲。
- 不要依赖 `malloc`；使用固定缓冲或栈上小缓冲。

## panic 与断言

```c
void panic(const char *msg, ...) {
    /* 关中断，打印 msg、文件/行号、当前 hart、ra/sepc/scause */
    for (;;) { }
}
#define KASSERT(x) do { if (!(x)) panic("assert %s at %s:%d", #x, __FILE__, __LINE__); } while (0)
```

## 验证

- 能打印格式化数字/字符串，并在非法输入下不越界。
- 故意触发 panic/非法访问，确认输出包含原因和位置，且系统停下或可复位。

下一章：[06 中断、异常与陷阱入口](/posts/amber-book/os/basics/traps/)。
