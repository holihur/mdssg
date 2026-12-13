---
title: 11 分配器、缓存与对象布局
date: 2026-12-13
tags: [cpp, 琥珀书]
description: 一次分配、一次 cache miss、一次 false sharing 的真实成本。
---

> **问题**　为什么把字段从 8 字节改成 16 字节，程序反而更快？

## 分配成本

- `new` 不只是一次 malloc，还包含构造
- 小对象频繁分配会导致碎片和缓存不友好
- `make_shared` 一次分配对象+控制块
- 容器预分配（`reserve`）减少扩容

## 缓存

```cpp
struct Hot {
    int a, b, c, d; // 同一 cache line
};

struct Cold {
    int a;
    char padding[60];
    int b;
};
```

现代 CPU 按 cache line（通常 64 字节）加载。字段顺序决定一次访问会拉进多少无用数据。

## false sharing

两个线程分别写同一 cache line 的不同变量，会互相使缓存失效：

```cpp
struct Counters {
    alignas(64) std::atomic<long> a;
    alignas(64) std::atomic<long> b;
};
```

`alignas(64)` 隔离 cache line，代价是更多内存。

## 自定义分配器

- 标准容器接受 allocator
- `std::pmr`（C++17）提供多态分配器和内存资源
- arena/池分配适合阶段性命期
- 分配器要满足对齐、异常安全和 propagate 规则

## 结论

- 先测量，再改布局
- `reserve`、`make_shared`、pmr 是常用手段
- 缓存局部性比指令数更常成为瓶颈
- false sharing 用对齐隔离，不要靠猜

## 验证

```bash
g++ -std=c++20 -O2 -Wall -Wextra alloc.cpp -o alloc
./alloc
```

用 `perf stat` 看 cache-misses，对比两种布局。
