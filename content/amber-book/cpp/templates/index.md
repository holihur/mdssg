---
title: 06 模板与 concepts
date: 2026-12-13
tags: [cpp, 琥珀书]
description: 模板不是“泛型语法”，是编译期代码生成；concepts 把隐式约束变成可检查的接口。
---

> **问题**　为什么模板报错会展开十几层，而 concepts 能把错误压回一行？

## 模板

```cpp
template <typename T>
T max_of(T a, T b) {
    return a < b ? b : a;
}
```

调用 `max_of(1, 2)` 时，编译器用 `int` 实例化一份代码。模板定义通常必须放头文件，因为每个翻译单元都要看到它。

## concepts

```cpp
#include <concepts>

template <std::integral T>
T twice(T x) { return x * 2; }

template <typename T>
    requires std::floating_point<T>
T twice(T x) { return x * 2; }
```

- `std::integral`、`std::floating_point` 是标准 concept
- 自定义 concept：

```cpp
template <typename T>
concept Sized = requires(T t) {
    { t.size() } -> std::convertible_to<std::size_t>;
};
```

## 约束的价值

没有 concept：

```text
error: no match for 'operator*' (operand types are ...)
```

有 concept，错误更接近“T 不满足 integral”，而不是模板内部炸开。

## 类模板

```cpp
template <typename T>
class Box {
public:
    explicit Box(T v) : v_(std::move(v)) {}
    const T &get() const { return v_; }
private:
    T v_;
};
```

C++17 起可以推导：

```cpp
Box b{42}; // Box<int>
```

## 结论

- 模板在编译期生成代码，错误发生在实例化时
- concepts 把“需要哪些操作”写成契约
- 模板定义放头文件；显式实例化可减少编译时间
- 不要为了泛型而泛型；单类型场景先用具体类型

## 验证

```bash
g++ -std=c++20 -Wall -Wextra templates.cpp -o templates
./templates
```

写一个 `Sized` concept，让错误信息从 20 行变成 2 行。
