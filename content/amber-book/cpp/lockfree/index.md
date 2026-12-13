---
title: 14 项目｜无锁队列 + 调度器
date: 2026-12-13
tags: [cpp, 琥珀书]
description: SPSC ring buffer、acquire/release、缓存行和压测：无锁不是“不用锁”。
---

> **问题**　单生产者单消费者队列，怎样在不加锁的情况下保证正确？

## SPSC ring buffer

```cpp
template <typename T, size_t N>
class SpscQueue {
public:
    bool push(const T &v) {
        const size_t head = head_.load(std::memory_order_relaxed);
        const size_t next = (head + 1) % N;
        if (next == tail_.load(std::memory_order_acquire)) return false;
        buf_[head] = v;
        head_.store(next, std::memory_order_release);
        return true;
    }

    bool pop(T &out) {
        const size_t tail = tail_.load(std::memory_order_relaxed);
        if (tail == head_.load(std::memory_order_acquire)) return false;
        out = buf_[tail];
        tail_.store((tail + 1) % N, std::memory_order_release);
        return true;
    }

private:
    T buf_[N]{};
    alignas(64) std::atomic<size_t> head_{0};
    alignas(64) std::atomic<size_t> tail_{0};
};
```

- 一个生产者只写 `head`，一个消费者只写 `tail`
- `release` 发布写入，`acquire` 观察
- 容量浪费一个槽，用来区分空/满
- `alignas(64)` 避免 head/tail 伪共享

## 边界

- SPSC 不是 MPMC；多生产者需要 CAS 或锁
- `T` 必须有默认构造/可赋值，或改用未初始化存储
- 队列满/空要由调用方决定阻塞、丢弃还是扩容
- 无锁不等于无等待：可能自旋、饥饿
- 内存序写错会“偶尔”丢数据

## 调度器

- 固定线程 + 每线程队列
- 任务窃取需要原子队列
- 退出用 stop token/atomic 标志
- 压测看吞吐、尾延迟、cache miss

## 结论

- 先确定并发模型（SPSC/MPSC/MPMC）
- 内存序只写必要的 acquire/release
- 边界条件（满/空/退出）比 push/pop 难
- 用 TSan + 压力测试，不要只靠 code review

## 验证

```bash
g++ -std=c++20 -O2 -pthread -fsanitize=thread lockfree.cpp -o lockfree
./lockfree
```

跑 1 亿次 push/pop，验证无丢失、无死锁。
