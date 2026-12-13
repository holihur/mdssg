---
title: 05 分配器、UB 与严格别名
date: 2026-12-13
tags: [c, 琥珀书]
description: malloc 的对齐和生命周期、arena 的边界，以及为什么 -O2 会把 UB 变成错误结果。
---

> **问题**　为什么 `-O0` 能跑的内存操作，在 `-O2` 下会算错？

```c
float f = 1.0f;
int *p = (int *)&f;
printf("%d\n", *p);
```

违反严格别名。编译器可以假设 `float*` 和 `int*` 不指向同一对象，从而重排或删除访问。

## UB 不是“随机结果”

- 有符号溢出可以被假设不会发生
- 越界访问可以被优化掉
- 解引用空指针可以被当成不可达
- use-after-free 是 UB，不是“还能读到旧值”

```c
int *p = malloc(sizeof *p);
*p = 42;
free(p);
printf("%d\n", *p); // heap-use-after-free
```

ASan 会直接报 `heap-use-after-free`。

## malloc 合同

- 返回至少 `max_align_t` 对齐
- 失败返回 `NULL`
- `free(NULL)` 合法
- 不能重复释放、不能释放栈/静态地址
- 大小是字节数，检查乘法溢出

```c
if (n > SIZE_MAX / sizeof *a) return -1;
int *a = malloc(n * sizeof *a);
if (!a) return -1;
```

## arena

```c
struct Arena { unsigned char *base; size_t cap, used; };

void *arena_alloc(struct Arena *a, size_t n, size_t align) {
    size_t p = (a->used + align - 1) & ~(align - 1);
    if (p > a->cap || n > a->cap - p) return NULL;
    a->used = p + n;
    return a->base + p;
}
```

- `align` 必须是 2 的幂
- 加法和乘法都可能溢出
- 不能单独 `free`；对象生命周期仍要管理

## 结论

- UB 是优化合同的一部分
- 分配器负责对齐和存储，不负责初始化/生命周期
- 严格别名用 `memcpy` 或 `unsigned char`
- 外部长度必须检查溢出

## 验证

```bash
cc -std=c17 -O2 -fsanitize=address,undefined ub.c -o ub
./ub
```

用 ASan/UBSan 各抓一个错误。
