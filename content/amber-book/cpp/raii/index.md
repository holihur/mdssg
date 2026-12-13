---
title: 03 构造、析构、RAII 与 Rule of 0/5
date: 2026-12-13
tags: [cpp, 琥珀书]
description: 资源即对象；析构是唯一能保证在失败路径执行的清理点。
---

> **问题**　函数有 3 个提前 return、2 个异常路径，怎样保证文件一定关闭？

## 反例

```cpp
void bad() {
    FILE *f = fopen("x", "r");
    if (!f) return;
    if (condition()) return; // 泄漏
    fclose(f);
}
```

## RAII

```cpp
class File {
public:
    explicit File(const char *path) : f_(fopen(path, "r")) {
        if (!f_) throw std::runtime_error("open failed");
    }
    ~File() { if (f_) fclose(f_); }

    File(const File &) = delete;
    File &operator=(const File &) = delete;

    FILE *get() const { return f_; }

private:
    FILE *f_;
};
```

构造成功即获得资源，析构释放；任何 return/异常都会执行析构。

## Rule of 0/5

- Rule of 0：不手写析构/拷贝/移动，用成员自己管理资源
- Rule of 5：如果手写析构、拷贝构造、拷贝赋值、移动构造、移动赋值之一，通常五个都要考虑
- Rule of 3：C++11 前，析构+拷贝构造+拷贝赋值

```cpp
class Buffer {
public:
    Buffer(const Buffer &other)
        : data_(new char[other.size_]), size_(other.size_) {
        std::copy(other.data_, other.data_ + size_, data_);
    }
    ~Buffer() { delete[] data_; }
    // 还要拷贝赋值、移动构造、移动赋值，或直接 delete 拷贝
};
```

## 异常安全

- 基本保证：不泄漏，对象仍可析构
- 强保证：失败时状态不变（copy-and-swap）
- 不抛保证：`noexcept`，析构默认应不抛

## 结论

- 析构是失败路径上唯一可靠的清理点
- 优先 Rule of 0：用 `std::vector`、`std::string`、`unique_ptr`
- 手写资源类时，五个特殊成员一起考虑
- 析构不要抛异常

## 验证

```bash
g++ -std=c++20 -Wall -Wextra -fsanitize=address raii.cpp -o raii
./raii
```

用 ASan 证明异常路径不泄漏。
