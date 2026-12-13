---
title: 07 线程、atomics 与内存序
date: 2026-12-13
tags: [c, 琥珀书]
description: 数据竞争是 UB；C11 atomics 建立 happens-before，但不会自动让复合操作安全。
---

> **问题**　两个线程各加 100 万次，为什么结果不是 200 万？

```c
long counter = 0;
void *worker(void *arg) {
    for (int i = 0; i < 1000000; i++) counter++;
    return NULL;
}
```

`counter++` 是读-改-写，不是原子操作。两个线程会丢失更新。

## 修复

用 mutex：

```c
pthread_mutex_t mu = PTHREAD_MUTEX_INITIALIZER;
long counter = 0;

void *worker(void *arg) {
    for (int i = 0; i < 1000000; i++) {
        pthread_mutex_lock(&mu);
        counter++;
        pthread_mutex_unlock(&mu);
    }
    return NULL;
}
```

或者 C11 atomics：

```c
#include <stdatomic.h>
atomic_long counter;

void *worker(void *arg) {
    for (int i = 0; i < 1000000; i++)
        atomic_fetch_add_explicit(&counter, 1, memory_order_relaxed);
    return NULL;
}
```

`relaxed` 只保证原子性，不建立顺序；需要发布/消费时用 `release/acquire`。

## 数据竞争

两个线程访问同一对象，至少一个写，且没有同步，就是 data race，行为未定义。`-fsanitize=thread` 能检测实际发生的竞争。

## 结论

- 复合状态用锁，不要用 atomic 假装安全
- 单个计数器用 atomic 可以，但要选对内存序
- 锁顺序必须统一
- 条件变量要配谓词，处理虚假唤醒

## 验证

```bash
cc -std=c17 -pthread race.c -o race -fsanitize=thread
./race
```

先复现丢失更新，再改成 mutex/atomic。
