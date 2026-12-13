---
title: 04 拷贝、移动与所有权
date: 2026-12-13
tags: [cpp, 琥珀书]
description: move 是状态转移，不是“把内存搬走”；noexcept 决定容器是否愿意移动。
---

> **问题**　为什么 `std::vector` 扩容时有时拷贝、有时移动？

## 拷贝 vs 移动

```cpp
class Buffer {
public:
    Buffer(Buffer &&other) noexcept
        : data_(other.data_), size_(other.size_) {
        other.data_ = nullptr;
        other.size_ = 0;
    }

    Buffer &operator=(Buffer &&other) noexcept {
        if (this != &other) {
            delete[] data_;
            data_ = other.data_;
            size_ = other.size_;
            other.data_ = nullptr;
            other.size_ = 0;
        }
        return *this;
    }

private:
    char *data_ = nullptr;
    size_t size_ = 0;
};
```

移动构造窃取资源，把源对象置于可析构状态。

## noexcept 的作用

`std::vector` 扩容需要强异常保证：

- 移动构造是 `noexcept` → 可以移动
- 否则可能拷贝，避免移动途中抛异常导致元素丢失

所以移动构造/移动赋值应尽量 `noexcept`。

## 所有权

- 值语义：对象拥有自己的资源
- 移动：转移所有权，源对象仍有效但值未指定
- `unique_ptr`：独占所有权
- `shared_ptr`：共享所有权，有控制块和引用计数
- 引用/指针：不拥有，生命周期由别处保证

## 结论

- `std::move` 只是转换为右值引用
- 移动后源对象可析构/赋值，但不要读内容
- 移动构造/赋值标 `noexcept`
- 自移动要检查 `this != &other`
- 优先 Rule of 0，让成员处理移动

## 验证

```bash
g++ -std=c++20 -Wall -Wextra move.cpp -o move
./move
```

在移动构造里打印，观察 `vector` 扩容时是否调用移动。
