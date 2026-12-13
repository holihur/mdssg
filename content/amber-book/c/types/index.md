---
title: 02 类型、对象表示、整数与对齐
date: 2026-12-13
tags: [c, 琥珀书]
description: sizeof 不是字段相加；对齐、填充、整数溢出和严格别名共同决定对象表示。
---

> **问题**　字段相同的两个结构体，为什么 `sizeof` 不同？

```c
struct A { char c; int i; char d; };
struct B { int i; char c; char d; };
```

x86-64 System V：`A=12`，`B=8`。差别是填充。

## 证据

```c
printf("c=%zu i=%zu d=%zu size=%zu\n",
       offsetof(struct A, c), offsetof(struct A, i),
       offsetof(struct A, d), sizeof(struct A));
```

```text
c=0 i=4 d=8 size=12
```

- `i` 必须从 4 的倍数开始，`c` 后有 3 字节填充
- 结构体整体按最大对齐补齐，末尾又有 3 字节
- 位域、`#pragma pack`、不同 ABI 都会改变布局

## 整数

```c
int x = INT_MAX;
x = x + 1;          // 有符号溢出：UB

unsigned u = 0;
u = u - 1;          // 无符号回绕：定义良好
```

- 有符号溢出是 UB，优化器可以假设不会发生
- `size_t` 无符号，`n - 1` 在 `n==0` 时可能变成巨大值
- `char` 是否有符号由实现决定；字节用 `unsigned char`
- 跨平台协议不要直接写结构体内存

## 严格别名

```c
float f = 1.0f;
int *p = (int *)&f; // 违反严格别名，UB
```

用 `memcpy` 或 `unsigned char`：

```c
unsigned char bytes[sizeof f];
memcpy(bytes, &f, sizeof f);
```

## 结论

- 用 `sizeof` / `offsetof` / `_Static_assert` 验证布局
- 字段按对齐从大到小排，通常减少填充
- 有符号溢出、越界指针、严格别名都是 UB
- 序列化用显式字节协议，不传结构体裸内存

## 验证

```bash
cc -std=c17 -Wall -Wextra -Wconversion layout.c -o layout
./layout
```

能解释 `A=12` 的每个字节，才算完成。
