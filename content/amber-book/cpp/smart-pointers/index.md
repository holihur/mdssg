---
title: 05 智能指针与资源边界
date: 2026-12-13
tags: [cpp, 琥珀书]
description: unique_ptr 默认，shared_ptr 不是万能；weak_ptr 打破循环，deleter 表达释放方式。
---

> **问题**　两个对象互相 shared_ptr，为什么内存永远不释放？

## unique_ptr

```cpp
auto p = std::make_unique<Widget>();
```

- 独占所有权，不可拷贝，可移动
- 默认删除器 `delete`
- 数组用 `std::make_unique<Widget[]>(n)`
- 作为函数参数按值传递表示“转移所有权”

## shared_ptr

```cpp
auto p = std::make_shared<Widget>();
auto q = p; // 引用计数 +1
```

- 共享所有权，有控制块（引用计数、删除器）
- `make_shared` 一次分配对象+控制块，通常更高效
- 循环引用会泄漏

## weak_ptr

```cpp
struct Node {
    std::shared_ptr<Node> next;
    std::weak_ptr<Node> prev; // 打破循环
};
```

`weak_ptr` 不增加强引用计数；使用前 `lock()`：

```cpp
if (auto p = weak.lock()) {
    p->use();
}
```

## 自定义删除器

```cpp
auto file = std::unique_ptr<FILE, decltype(&fclose)>(fopen("x", "r"), &fclose);
```

也可以用于 `free`、`munmap`、句柄。

## 结论

- 默认 `unique_ptr`；需要共享才用 `shared_ptr`
- 所有权不要用裸指针表达
- `shared_ptr` 有原子引用计数成本，不是免费
- 循环引用用 `weak_ptr` 或重新设计所有权
- 删除器决定资源怎么释放，和类型一样重要

## 验证

```bash
g++ -std=c++20 -Wall -Wextra -fsanitize=address smart.cpp -o smart
./smart
```

复现一次 shared_ptr 循环泄漏，再用 weak_ptr 修复。
