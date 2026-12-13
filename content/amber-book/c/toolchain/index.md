---
title: 01 编译、链接与目标文件
date: 2026-12-12
tags: [c, 琥珀书]
description: 头文件里的定义、目标文件里的符号、链接器里的重定位：把“能编译”拆到证据。
---

> **问题**　为什么两个 `.c` 文件都包含同一个头文件，最后会链接失败？

## 问题

一个常见的头文件：

```c
/* counter.h */
int counter = 0;
```

两个源文件都包含它：

```c
/* a.c */
#include "counter.h"
void bump(void) { counter++; }
```

```c
/* b.c */
#include "counter.h"
#include <stdio.h>

void bump(void);

int main(void) {
    bump();
    printf("%d\n", counter);
    return 0;
}
```

分别编译都能通过，链接却失败。

## 证据

```bash
cc -c a.c b.c
cc a.o b.o -o app
```

链接器输出：

```text
/usr/bin/ld: b.o:(.bss+0x0): multiple definition of `counter';
a.o:(.bss+0x0): first defined here
collect2: error: ld returned 1 exit status
```

再用 `nm` 看目标文件：

```text
$ nm a.o
0000000000000000 T bump
0000000000000000 B counter

$ nm b.o
                 U bump
0000000000000000 B counter
0000000000000000 T main
                 U printf
```

- `T`：本目标文件定义的代码符号
- `B`：BSS 段中的已定义对象
- `U`：未定义，等待链接器从别处找到

`a.o` 和 `b.o` 都各自定义了一个 `counter`。链接器不知道该保留哪一个。

## 结论

C 的编译不是“把源码变成二进制”，而是：

```text
每个 .c
  → 独立翻译单元
  → 目标文件：代码 + 数据 + 符号 + 重定位
  → 链接器合并符号、填地址
```

头文件只是被预处理器展开的文本。**头文件不是接口，符号和 ABI 才是。**

正确写法是：

```c
/* counter.h */
extern int counter;
void bump(void);
```

```c
/* counter.c */
#include "counter.h"

int counter = 0;

void bump(void) {
    counter++;
}
```

```c
/* main.c */
#include "counter.h"
#include <stdio.h>

int main(void) {
    bump();
    printf("%d\n", counter);
    return 0;
}
```

```bash
cc -c counter.c main.c
cc counter.o main.o -o app
./app
# 1
```

头文件只放**声明**；定义放在一个 `.c` 里。

## 边界

- `static int counter;` 写在头文件里，每个翻译单元会得到自己的副本；通常不是你想要的东西
- `inline` 在 C 里语义复杂，不要和 C++ 的 `inline` 混为一谈
- C 的暂定定义（tentative definition）和 `-fcommon` / `-fno-common` 会影响多个定义的诊断
- 声明可以重复，定义只能有一个
- 链接错误不是“编译器坏了”，是符号表里有两个同名定义

## 验证

```bash
# 1. 看目标文件符号
cc -c a.c b.c
nm a.o
nm b.o

# 2. 故意制造重复定义
cc a.o b.o -o app

# 3. 改成 extern 声明 + 单一定义
cc -c counter.c main.c
cc counter.o main.o -o app
./app
```

能解释 `T`、`B`、`U` 分别代表什么，才算完成。

---
