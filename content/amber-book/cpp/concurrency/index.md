---
title: 12 并发、atomics 与内存模型
date: 2026-12-13
tags: [cpp, 琥珀书]
description: mutex、condition_variable、atomic 和 memory_order：同步是建立 happens-before，不只是加锁。
---

> **问题**　两个线程各加 100 万次，为什么结果不是 200 万？

```cpp
long counter = 0;
void worker() {
    for (int i = 0; i < 1000000; ++i) ++counter;
}
```

`++counter` 是读-改-写，数据竞争，UB。

## mutex

```cpp
std::mutex mu;
long counter = 0;

void worker() {
    for (int i = 0; i < 1000000; ++i) {
        std::lock_guard lock(mu);
        ++counter;
    }
}
```

## atomic

```cpp
std::atomic<long> counter{0};
void worker() {
    for (int i = 0; i < 1000000; ++i)
        counter.fetch_add(1, std::memory_order_relaxed);
}
```

- `relaxed` 只保证原子性，不建立顺序
- `release/acquire` 建立发布/消费关系
- `seq_cst` 最强，默认最安全也最慢

## condition_variable

```cpp
std::mutex mu;
std::condition_variable cv;
bool ready = false;

// 等待方
std::unique_lock lock(mu);
cv.wait(lock, [] { return ready; });

// 通知方
{
    std::lock_guard lock(mu);
    ready = true;
}
cv.notify_one();
```

谓词防止虚假唤醒；通知时持锁不是必须，但状态修改必须同步。

## C++20

- `std::jthread` 自动 join + stop_token
- `std::atomic_ref` 对非原子对象做原子访问
- `std::latch` / `std::barrier` / `std::semaphore`

## 结论

- 数据竞争是 UB，不是“偶尔错”
- 复合状态用锁；单个值才考虑 atomic
- 内存序是性能与正确性的取舍
- 锁顺序统一，临界区不要做 I/O
- 用 TSan 验证

## 验证

```bash
g++ -std=c++20 -pthread -fsanitize=thread race.cpp -o race
./race
```

先复现丢失更新，再改成 mutex/atomic。用 TSan 看报告。
