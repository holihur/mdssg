---
title: 08 STL 与 ranges
date: 2026-12-13
tags: [cpp, 琥珀书]
description: 容器、迭代器、算法和 view：标准库不是“工具箱”，是一组复杂度合同。
---

> **问题**　`std::vector` 的 `push_back` 均摊 O(1)，但为什么有时仍然很慢？

## 容器

| 容器 | 主要成本 |
| --- | --- |
| `vector` | 连续内存、扩容拷贝/移动 |
| `deque` | 分段连续、两端插入 |
| `list` | 节点分配、缓存不友好 |
| `map`/`set` | 红黑树、O(log n)、指针跳转 |
| `unordered_map` | 哈希、桶、最坏 O(n) |

选择依据是访问模式，不是“哪个高级”。

## 迭代器与算法

```cpp
std::vector<int> v{3, 1, 2};
std::sort(v.begin(), v.end());

auto it = std::lower_bound(v.begin(), v.end(), 2);
```

- 算法通过迭代器工作，不知道容器
- 迭代器有类别：input/forward/bidirectional/random access
- 迭代器失效规则必须记住：vector 扩容后旧迭代器/指针失效

## ranges

```cpp
#include <ranges>

auto evens = v
    | std::views::filter([](int x) { return x % 2 == 0; })
    | std::views::transform([](int x) { return x * x; });
```

- view 是惰性的，不复制底层数据
- 生命周期：view 不能比它引用的容器活得更久
- C++20 ranges 算法可以直接传容器

## 结论

- 先看复杂度和内存布局，再看接口
- vector 默认首选，除非有明确理由
- 迭代器失效是 UB 高发区
- ranges 提高表达力，但生命周期责任不变

## 验证

```bash
g++ -std=c++20 -Wall -Wextra stl.cpp -o stl
./stl
```

用 `-O2` 比较 vector/list 遍历 100 万次的耗时，解释 cache 的影响。
