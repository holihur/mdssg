---
title: 07 重载、ADL 与名字查找
date: 2026-12-13
tags: [cpp, 琥珀书]
description: 编译器怎么选函数，ADL 怎么找到自定义 swap，为什么两段式 swap 是标准写法。
---

> **问题**　为什么 `using std::swap; swap(a, b);` 要写两行？

## 重载决议

```cpp
void f(int);
void f(double);
void f(const char *);

f(1);    // int
f(1.0);  // double
f("hi"); // const char*
```

候选函数来自：

- 当前作用域
- 参数类型的命名空间（ADL）
- 类成员/友元

然后按参数转换、模板特化、约束等排序。

## ADL

```cpp
namespace lib {
    struct Widget {};
    void swap(Widget &, Widget &);
}

lib::Widget a, b;
swap(a, b); // ADL 找到 lib::swap
```

ADL 让运算符和自定义 `swap` 能跟着类型走。

## 两段式 swap

```cpp
using std::swap;
swap(a, b);
```

- `using std::swap` 把标准版本带入作用域
- 非限定调用 `swap(a,b)` 允许 ADL 找到更合适的自定义版本
- 直接 `std::swap(a,b)` 只考虑标准版本

标准库算法内部通常这么写，以便用户类型获得高效交换。

## 名字查找陷阱

```cpp
template <typename T>
void call(T t) {
    foo(t); // 非依赖名/依赖名查找规则不同
}
```

- 非依赖名在定义时查找
- 依赖名在实例化时查找 + ADL
- 两阶段查找导致“为什么模板里找不到我的函数”

## 结论

- 重载决议看候选集、转换序列和约束
- ADL 让类型所在命名空间的函数参与
- 自定义 swap 用两段式写法
- 模板里名字查找分两阶段，必要时用 `this->`、限定名或前置声明

## 验证

```bash
g++ -std=c++20 -Wall -Wextra adl.cpp -o adl
./adl
```

写一个自定义 `swap`，在标准算法 `std::sort` 中观察是否被调用。
