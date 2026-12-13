---
title: 09 异常、noexcept 与错误策略
date: 2026-12-13
tags: [cpp, 琥珀书]
description: 异常安全、noexcept、错误码和 variant：错误处理是接口设计，不是 try/catch 语法。
---

> **问题**　构造函数失败怎么办？析构函数能抛异常吗？

## 异常安全

- 基本保证：失败后不泄漏，对象可析构
- 强保证：失败后状态不变（copy-and-swap）
- 不抛保证：`noexcept`

```cpp
void push(const T &v) {
    if (size_ == cap_) reserve(cap_ ? cap_ * 2 : 8);
    data_[size_++] = v; // 这里抛异常会破坏强保证
}
```

## noexcept

```cpp
void swap(T &a, T &b) noexcept;
```

- 移动构造/移动赋值应 `noexcept`
- 析构默认应 `noexcept`
- `noexcept` 是承诺；违反会 `std::terminate`

## 错误码 vs 异常

- 异常：不能忽略，适合作业失败、构造失败
- 错误码：可预期、频繁、边界清晰
- `std::variant<T, Error>` / `std::expected`（C++23）：显式返回错误

```cpp
std::variant<int, std::string> parse(std::string_view s);
```

## 结论

- 异常是错误传播机制，不是控制流
- 构造函数适合抛异常；析构不要抛
- 移动操作尽量 `noexcept`
- 边界层把异常转换成错误码/HTTP 状态
- 每个资源类都要说明异常安全级别

## 验证

```bash
g++ -std=c++20 -Wall -Wextra exceptions.cpp -o exceptions
./exceptions
```

写一个在构造函数中抛异常的类，确认析构不会被调用、已构造成员会被清理。
