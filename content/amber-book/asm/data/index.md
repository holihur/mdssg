---
title: 06 数据、字符串与内存
date: 2026-12-13
tags: [asm, 琥珀书]
description: .data/.bss/.rodata、字符串、rep movsb 和位置无关代码。
---

> **问题**　全局变量、字符串和未初始化数据分别放在哪里？

## 段

```asm
.section .data
x:  .quad 42

.section .bss
buf: .skip 1024

.section .rodata
msg: .ascii "hello\n"
len = . - msg
```

- `.data`：已初始化、可写
- `.bss`：未初始化，ELF 只记录大小，不占文件空间
- `.rodata`：只读

## 字符串

```asm
lea msg(%rip), %rsi
mov $len, %rdx
```

`lea` 取地址；`mov` 取内容。不要混淆：

```asm
mov msg(%rip), %rax   # 读前 8 字节内容
lea msg(%rip), %rax   # 取地址
```

## 内存复制

```asm
mov $len, %rcx
lea src(%rip), %rsi
lea dst(%rip), %rdi
rep movsb
```

`rep movsb` 以 `rcx` 为计数，逐字节复制；现代 CPU 有小块/大块优化。

## PIC

位置无关代码用 RIP 相对寻址：

```asm
lea msg(%rip), %rax
```

不要写死绝对地址；PIE/ASLR 会改变加载地址。

## 结论

- 选对段：只读放 `.rodata`，大缓冲放 `.bss`
- `lea` 取地址，`mov` 取内存
- `rep movsb` 需要 `rsi/rdi/rcx` 和方向标志
- PIC 用 RIP 相对，不硬编码地址
- 字符串长度是数据的一部分，不是自动的

## 验证

```bash
as -o data.o data.s
ld -o data data.o
readelf -S data
```

用 `readelf` 确认 `.data`、`.bss`、`.rodata` 的大小和位置。
