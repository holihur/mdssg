---
title: 02 寄存器、寻址与数据宽度
date: 2026-12-13
tags: [asm, 琥珀书]
description: rax/eax/ax/al、通用寄存器、RIP 相对寻址和字节序。
---

> **问题**　为什么写 `eax` 会把 `rax` 高 32 位清零？

## 寄存器

x86-64 通用寄存器：

```text
rax rbx rcx rdx rsi rdi rbp rsp r8 r9 r10 r11 r12 r13 r14 r15
```

`rax` 的别名：

```text
rax  64 位
eax  低 32 位
ax   低 16 位
al   低 8 位
ah   高 8 位（仅 ax）
```

写 32 位寄存器会零扩展：

```asm
mov $0xffffffffffffffff, %rax
mov $1, %eax
# rax = 0x0000000000000001
```

## 寻址

```asm
mov 8(%rsp), %rax       # [rsp + 8]
mov (%rax,%rcx,4), %rdx # [rax + rcx*4]
lea msg(%rip), %rsi     # RIP 相对地址
```

- `(%reg)`：解引用
- `disp(%base,%index,scale)`：基址+索引*1/2/4/8
- `lea` 计算地址，不访问内存
- PIE 代码用 RIP 相对寻址，不硬编码绝对地址

## 字节序

x86-64 是小端：

```asm
mov $0x11223344, %eax
# 内存：44 33 22 11
```

跨平台协议必须显式字节序，不要直接写内存结构。

## 结论

- 64/32/16/8 位寄存器共享同一物理寄存器
- 写 32 位会清高 32 位；写 16/8 位不会
- 寻址模式决定有效地址，`lea` 用来算地址
- 小端不是“值反了”，是字节顺序

## 验证

用 `gdb` 执行 `mov $0xffffffffffffffff, %rax` 后写 `%eax`，观察 `rax`；再用 `x/4xb` 看小端内存。
