---
title: 04 函数、调用约定、栈帧与 ABI
date: 2026-12-13
tags: [c, 琥珀书]
description: 参数放在哪、返回值放在哪、谁清栈：ABI 是二进制合同，不是函数签名。
---

> **问题**　同一个 C 函数，换平台或编译器为什么不能直接链接？

System V AMD64 的整数参数大致走：

```text
rdi, rsi, rdx, rcx, r8, r9，之后才走栈
```

返回值：小整数/指针在 `rax`，浮点在 `xmm0`，较大结构体常通过隐藏指针返回。栈通常要求 16 字节对齐。

## 证据

```c
struct Pair { long a, b; };
struct Pair make_pair(long a, long b) { return (struct Pair){a, b}; }
```

```bash
cc -std=c17 -O2 -S abi.c -o abi.s
cc -std=c17 -O2 -c abi.c -o abi.o
objdump -d abi.o | sed -n '1,80p'
```

你会看到参数寄存器、返回值寄存器，以及结构体返回时的隐藏指针/寄存器拆分。

## ABI 包含什么

- 符号名字（C 无名字修饰，C++ 有）
- 参数顺序和寄存器/栈分配
- 栈对齐与调用帧
- 返回值位置
- 谁清理栈
- 结构体、位域、枚举的布局
- 变参函数的浮点规则

## 跨边界规则

- C++ 调 C 用 `extern "C"` 阻止名字修饰
- 固定宽度类型：`uint32_t`，不要用 `int`
- 不要跨 ABI 传 `long`、`size_t`、位域
- 共享库显式导出符号，默认隐藏其余符号
- 结构体只追加字段，不重排、不删除；版本化
- 内联/`static` 函数不能作为稳定 ABI

## 结论

ABI 是调用方和被调用方共同遵守的二进制合同。源码能编译，不代表二进制能链接。

## 验证

```bash
cc -std=c17 -O2 -S abi.c -o abi.s
cc -std=c17 -O2 -c abi.c -o abi.o
nm abi.o
```

能指出参数寄存器和返回值路径，才算完成。
