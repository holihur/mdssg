---
title: 09 项目｜arena allocator + 内存调试器
date: 2026-12-13
tags: [c, 琥珀书]
description: 一次分配、按对齐切分、整体释放；再加统计和边界检查。
---

> **问题**　大量小对象逐个 `malloc/free`，碎片和系统调用成本都高。

## 接口

```c
struct Arena;
struct Arena *arena_new(size_t cap);
void *arena_alloc(struct Arena *a, size_t n, size_t align);
void arena_reset(struct Arena *a);
void arena_free(struct Arena *a);
void arena_stats(const struct Arena *a, size_t *used, size_t *cap);
```

## 核心

```c
struct Arena {
    unsigned char *base;
    size_t cap, used;
};

void *arena_alloc(struct Arena *a, size_t n, size_t align) {
    if (align == 0 || (align & (align - 1)) != 0) return NULL;
    size_t p = (a->used + align - 1) & ~(align - 1);
    if (p < a->used || p > a->cap || n > a->cap - p) return NULL;
    a->used = p + n;
    return a->base + p;
}
```

- 对齐必须是 2 的幂
- 先检查溢出，再检查容量
- `reset` 只把 `used=0`，不释放底层块
- 对象生命周期仍由调用方管理

## 调试器

在分配头前放 metadata：

```c
struct Header {
    size_t size;
    uint32_t magic;
    uint32_t state;
};
```

`arena_free` 时标记 `FREED`，再次使用就报错；所有分配记录到固定表，`reset` 时检查泄漏。

## 结论

- arena 适合请求级/阶段级对象
- 不适合需要单独释放的长生命周期对象
- 对齐、溢出、越界是三个必须测试的边界
- 调试器不是奢侈品，否则 arena 只是更快的 UB

## 验证

```bash
cc -std=c17 -Wall -Wextra -fsanitize=address,undefined arena.c -o arena
./arena
```

测试：0 字节、非 2 幂对齐、容量边界、重复 reset。
