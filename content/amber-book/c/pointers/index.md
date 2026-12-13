---
title: 03 指针、数组、字符串与边界
date: 2026-12-13
tags: [c, 琥珀书]
description: 数组会退化，指针算术只在对象内合法，字符串的结尾不是可选项。
---

> **问题**　`sizeof(arr)` 什么时候是数组大小，什么时候是指针大小？

```c
void f(int a[]) { printf("%zu\n", sizeof(a)); }
int main(void) { int a[10]; printf("%zu\n", sizeof(a)); f(a); }
```

x86-64：`40`，然后 `8`。数组传参后退化成指针。

## 规则

- 数组名在大多数表达式中退化为首元素指针
- 指针算术只在同一数组内，或 one-past-the-end
- `p + 1` 前进 `sizeof(*p)` 字节
- 两个指针相减只在同一数组内定义
- `void *` 不能做标准 C 的指针算术

```c
int a[10];
int *q = a + 10; // 合法，不能解引用
```

## 字符串

```c
char s[] = "hello"; // 6 字节，含 '\0'
char *p = "hello";  // 指向只读字面量
```

```c
char dst[5];
strcpy(dst, "hello"); // 越界
snprintf(dst, sizeof dst, "%s", "hello"); // 可能截断，检查返回值
```

`strncpy` 不保证 `\0` 结尾；`memcpy` 不处理重叠，重叠用 `memmove`。

## 边界

```c
for (size_t i = 0; i <= n; i++) a[i] = 0; // off-by-one
```

- `malloc(n * size)` 可能溢出；用 `calloc` 或检查 `SIZE_MAX / size`
- 分配后检查 `NULL`
- 释放后置 `NULL` 只能防部分重复释放，不能消别名
- `int a[10]` 作为参数不会检查长度

## 结论

- 长度和容量必须显式传递
- 字符串必须有 `\0`；不要假设输入可信
- 指针算术越界是 UB
- 外部长度先检查乘法/加法溢出

## 验证

```bash
cc -std=c17 -Wall -Wextra -fsanitize=address,undefined bounds.c -o bounds
./bounds
```

用 ASan 复现一次越界；再改成 `(ptr, len)` 接口。
