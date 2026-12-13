---
title: 01 编译模型、ODR 与链接
date: 2026-12-12
tags: [cpp, 琥珀书]
description: 头文件里的定义、inline 变量、ODR 和链接器：把 C++ 的“多翻译单元”讲成证据。
---

> **问题**　为什么一个写在头文件里的变量，被两个 `.cpp` 包含后会在链接期爆炸？

## 问题

```cpp
// counter.hpp
int counter = 0;
void bump();
```

```cpp
// a.cpp
#include "counter.hpp"
void bump() { ++counter; }
```

```cpp
// b.cpp
#include "counter.hpp"
#include <iostream>

int main() {
    bump();
    std::cout << counter << '\n';
}
```

两个翻译单元都能编译，链接时失败。

## 证据

```bash
g++ -std=c++20 -c a.cpp b.cpp
g++ -std=c++20 a.o b.o -o app
```

```text
/usr/bin/ld: b.o:(.bss+0x0): multiple definition of `counter';
a.o:(.bss+0x0): first defined here
collect2: error: ld returned 1 exit status
```

这不是 C++ 的“特性”，而是 ODR（One Definition Rule）：

- 一个非 `inline` 函数/变量在整个程序里只能有一个定义
- 类定义、模板、`inline` 函数可以有多个**完全相同**的定义
- 每个 `.cpp` 是独立翻译单元；头文件只是被复制进去的文本

## 结论

C++ 的编译模型仍然是：

```text
.cpp → 翻译单元 → 目标文件 → 链接器
```

区别在于 C++ 把更多东西放进了头文件：

- 类定义
- 模板
- `inline` 函数
- `constexpr` / `inline` 变量

修复方式：

```cpp
// counter.hpp
inline int counter = 0;   // C++17：允许多个翻译单元共享一个定义
void bump();
```

或者保持声明/定义分离：

```cpp
// counter.hpp
extern int counter;
void bump();
```

```cpp
// counter.cpp
#include "counter.hpp"
int counter = 0;
void bump() { ++counter; }
```

## 证据：inline 的符号

```bash
g++ -std=c++20 -c a.cpp -o a.o
nm -C a.o
```

```text
0000000000000000 u counter
0000000000000000 T bump()
```

`u` 是 unique global symbol：链接器知道这是 `inline` 变量，多个翻译单元可以合并。

而普通定义在 `nm` 里是 `B` 或 `D`，每个目标文件都有一份，链接器只能报冲突。

## 边界

- `static` 全局变量在头文件里给每个翻译单元一份副本，通常不是共享状态
- 匿名 namespace 有类似效果
- `inline` 函数可以出现在多个翻译单元，但定义必须完全相同
- 模板定义通常放头文件，链接器/编译器用 weak/COMDAT 机制合并
- `-fno-common` 是 GCC 10+ 的默认；C 的暂定定义在这里不会救你
- ODR 违规有时不报错，只表现为“某个翻译单元看到旧值”；这比链接错误更难查

## 验证

```bash
# 1. 复现 multiple definition
g++ -std=c++20 -c a.cpp b.cpp
g++ -std=c++20 a.o b.o -o app

# 2. 改成 inline 变量
# counter.hpp: inline int counter = 0;
g++ -std=c++20 a.cpp b.cpp -o app
./app

# 3. 看符号
g++ -std=c++20 -c a.cpp -o a.o
nm -C a.o
```

能解释 `u`、`B`、`T` 的区别，才算完成。

---
