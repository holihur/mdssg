---
title: 04 链接脚本、启动流程与内存布局
date: 2026-12-15
tags: [操作系统, 内核, 琥珀书]
description: 链接脚本、段布局、入口、BSS/栈、OpenSBI 加载地址和启动时初始化顺序。
---

> **本章产出**：能写一个让内核加载到正确地址、有栈、BSS 清零、能跳到 C 的链接脚本和启动汇编。

## 链接脚本关注点

```ld
OUTPUT_ARCH(riscv)
ENTRY(_start)
SECTIONS {
  . = 0x80200000;
  .text : { *(.text.boot) *(.text*) }
  .rodata : { *(.rodata*) }
  .data : { *(.data*) }
  .bss : { __bss_start = .; *(.bss*) *(COMMON) __bss_end = .; }
}
```

- `.text.boot` 放最前面的入口，保证 QEMU/OpenSBI 从入口执行。
- `.bss` 不占文件大小，启动时由 `_start` 清零；否则全局变量随机。
- 栈通常放在 BSS 后/独立区域，由 `sp = stack_top` 设置；早期不要依赖 malloc。
- 链接地址必须与加载地址一致（OpenSBI 路径 `0x80200000`）；使用 `-T linker.ld -nostdlib`。

## 启动流程

```mermaid
flowchart LR
  A["entry _start"] --> B["设置 sp"]
  B --> C["清零 bss"]
  C --> D["设置 stvec/早期环境"]
  D --> E["调用 kmain"]
```

启动时只有一个 hart 在跑（多核需另行处理），中断/页表未开；先确保栈可写、BSS 清零、串口能输出，再进入复杂初始化。

## 常见坑

- 忘记清 BSS：全局/静态变量非零/随机。
- 栈顶地址未按 ABI 对齐（RISC-V 要求 16 字节对齐）。
- 链接地址与 QEMU `-kernel`/OpenSBI 加载地址不匹配，第一条指令就飞。
- 编译器生成 `memset/memcpy` 调用但未实现；提供最小实现或用 `-ffreestanding` 并实现。

下一章：[05 UART 控制台与早期调试](/posts/amber-book/os/basics/uart-debug/)。
