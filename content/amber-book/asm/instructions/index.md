---
title: 03 移动、算术与逻辑指令
date: 2026-12-13
tags: [asm, 琥珀书]
description: mov/lea/add/sub/imul/and/or/xor/shl：指令语义、flags 和常见编译器模式。
---

> **问题**　`lea` 看起来像 `mov`，为什么编译器总用它做算术？

## 移动

```asm
mov $42, %rax       # 立即数
mov %rbx, %rcx      # 寄存器
mov (%rdi), %rax    # 内存到寄存器
mov %rax, (%rdi)    # 寄存器到内存
```

`mov` 不修改 flags。

## lea

```asm
lea 8(%rdi,%rsi,4), %rax
# rax = rdi + rsi*4 + 8，不读内存
```

编译器用 `lea` 做乘加、取地址，避免使用乘法指令。

## 算术

```asm
add %rbx, %rax      # rax += rbx
sub $16, %rsp       # rsp -= 16
imul %rbx, %rax     # rax *= rbx
neg %rax            # rax = -rax
```

`add/sub` 设置 flags：ZF、SF、CF、OF。

## 逻辑与移位

```asm
and $0xff, %rax     # 掩码
or  %rbx, %rax
xor %rax, %rax      # 清零，比 mov $0 短
shl $3, %rax        # rax *= 8
sar $1, %rax        # 算术右移，保留符号
shr $1, %rax        # 逻辑右移
```

- `shr` 补 0；`sar` 补符号位
- 移位量大于位宽时结果未定义/依赖实现
- `xor reg,reg` 清零并设置 ZF

## 结论

- `mov` 搬运，`lea` 算地址/算术
- 算术指令设置 flags，供后续跳转使用
- 编译器输出里的 `lea` 很常见，不要误以为它在访问内存
- 位运算和移位是优化后的主要形态

## 验证

写一个 C 函数 `int f(int x){return x*8+3;}`，用 `gcc -O2 -S` 看它是否变成 `lea`。
