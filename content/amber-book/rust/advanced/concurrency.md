---
title: 进阶 04｜原子、内存序与并发结构
date: 2026-12-10
tags: [rust, 琥珀书]
description: 用 Acquire/Release 推理无锁结构，理解 Mutex/RwLock/channel 的取舍、死锁和伪共享。
---

> **本章产出**：能判断一段并发代码需要哪种内存序，能画出锁的等待关系，并知道什么时候该用 channel 而不是共享内存。

并发难的不是“加锁”，而是**证明**：没有数据竞争、没有死锁、没有伪共享、取消后状态一致。

```mermaid
flowchart TD
  A[共享状态?] -->|否| B[消息传递 / channel]
  A -->|是| C{读多写少?}
  C -->|是| D[RwLock / Arc]
  C -->|否| E[Mutex / 原子]
  E --> F{需要无锁?}
  F -->|否| G[先保证正确]
  F -->|是| H[Acquire/Release 推理]
```

## 原子类型

```rust
use std::sync::atomic::{AtomicUsize, Ordering};

static COUNTER: AtomicUsize = AtomicUsize::new(0);

fn main() {
    COUNTER.fetch_add(1, Ordering::Relaxed);
    println!("{}", COUNTER.load(Ordering::Relaxed));
}
```

原子操作保证单个操作的不可分割性，但**不自动保证你想要的顺序**。顺序由内存序参数决定。

## 内存序速查

| 内存序 | 语义 | 典型用途 |
| --- | --- | --- |
| `Relaxed` | 只保证原子性，不建立跨线程顺序 | 计数器、统计 |
| `Acquire` | 读之后的读写不能重排到它前面 | 获取锁、读取发布数据 |
| `Release` | 写之前的读写不能重排到它后面 | 释放锁、发布数据 |
| `AcqRel` | 读改写同时具备两者 | 复杂原子状态 |
| `SeqCst` | 全局一致顺序，最强也最贵 | 不确定时的保守选择 |

一个经典发布/订阅：

```rust
use std::sync::atomic::{AtomicBool, AtomicUsize, Ordering};
use std::sync::Arc;
use std::thread;

fn main() {
    let data = Arc::new(AtomicUsize::new(0));
    let ready = Arc::new(AtomicBool::new(false));

    let writer = {
        let data = Arc::clone(&data);
        let ready = Arc::clone(&ready);
        thread::spawn(move || {
            data.store(42, Ordering::Relaxed);
            ready.store(true, Ordering::Release);
        })
    };

    let reader = {
        let data = Arc::clone(&data);
        let ready = Arc::clone(&ready);
        thread::spawn(move || {
            while !ready.load(Ordering::Acquire) {
                std::hint::spin_loop();
            }
            assert_eq!(data.load(Ordering::Relaxed), 42);
        })
    };

    writer.join().unwrap();
    reader.join().unwrap();
}
```

`Release` 保证 `data.store` 不会被重排到 `ready.store` 之后；`Acquire` 保证读到 `true` 后能看到之前的写入。

## 自旋锁

```rust
use std::cell::UnsafeCell;
use std::ops::{Deref, DerefMut};
use std::sync::atomic::{AtomicBool, Ordering};

struct SpinLock<T> {
    locked: AtomicBool,
    value: UnsafeCell<T>,
}

unsafe impl<T: Send> Sync for SpinLock<T> {}

struct Guard<'a, T> {
    lock: &'a SpinLock<T>,
}

impl<T> SpinLock<T> {
    fn new(value: T) -> Self {
        Self {
            locked: AtomicBool::new(false),
            value: UnsafeCell::new(value),
        }
    }

    fn lock(&self) -> Guard<'_, T> {
        while self
            .locked
            .compare_exchange_weak(false, true, Ordering::Acquire, Ordering::Relaxed)
            .is_err()
        {
            std::hint::spin_loop();
        }
        Guard { lock: self }
    }
}

impl<T> Deref for Guard<'_, T> {
    type Target = T;
    fn deref(&self) -> &T {
        unsafe { &*self.lock.value.get() }
    }
}

impl<T> DerefMut for Guard<'_, T> {
    fn deref_mut(&mut self) -> &mut T {
        unsafe { &mut *self.lock.value.get() }
    }
}

impl<T> Drop for Guard<'_, T> {
    fn drop(&mut self) {
        self.lock.locked.store(false, Ordering::Release);
    }
}
```

这个自旋锁展示了三件事：

- `UnsafeCell` 是唯一允许通过共享引用修改内部的类型
- `unsafe impl Sync` 是我们对不变量的人工承诺
- `Acquire`/`Release` 保护临界区内的读写顺序

真实项目用 `Mutex`，不要自己写自旋锁；这里只是为了理解。

## Mutex、RwLock 与 Condvar

- `Mutex<T>`：独占，最简单，优先选
- `RwLock<T>`：读多写少，但写者可能饥饿，读锁也有开销
- `Condvar`：等待条件成立，必须和 `Mutex` 配合，处理虚假唤醒

```rust
use std::sync::{Arc, Condvar, Mutex};
use std::thread;

fn main() {
    let pair = Arc::new((Mutex::new(false), Condvar::new()));
    let worker = {
        let pair = Arc::clone(&pair);
        thread::spawn(move || {
            let (lock, cv) = &*pair;
            let mut ready = lock.lock().unwrap();
            while !*ready {
                ready = cv.wait(ready).unwrap();
            }
            println!("worker 收到通知");
        })
    };

    let (lock, cv) = &*pair;
    *lock.lock().unwrap() = true;
    cv.notify_one();
    worker.join().unwrap();
}
```

等待条件必须用 `while` 循环，不能用 `if`：条件可能在唤醒前被其他线程改变。

## channel 还是共享内存

- **channel**：传递所有权，天然避免数据竞争；适合任务分发、事件流
- **共享内存**：适合频繁读、大对象、缓存；需要锁或原子
- 不要“既发消息又改共享状态”，两套同步会互相打架

`std::sync::mpsc` 是单消费者；多消费者需要 `crossbeam-channel` 或自己用 `Mutex<Receiver>`（通常不推荐）。

## 死锁与伪共享

死锁的四个必要条件：互斥、持有并等待、不可抢占、循环等待。工程上最常见的解法：

- 固定锁顺序
- 缩小临界区
- 用 `try_lock` 加超时/回退
- 尽量只持一把锁
- 用 channel 替代嵌套锁

伪共享（false sharing）：两个线程修改同一缓存行中的不同变量，导致缓存行来回失效。表现是“逻辑上不共享，性能却像共享”。

```rust
#[repr(align(64))]
struct Padded(std::sync::atomic::AtomicUsize);
```

缓存行通常是 64 字节；高频写的独立计数器应该分开填充。

## 工程笔记

- 先用 `Mutex` 写对，再考虑无锁
- 不确定内存序时用 `SeqCst`，确定后再放宽并写测试
- 锁内不要做 I/O、不要 await、不要调用未知回调
- 并发 bug 先画“谁在等谁”，不要靠加锁碰运气
- 基准测试要在线程竞争下做，单线程数字会骗人

## 验证

1. 用 `AtomicUsize` 实现一个无锁计数器，并用多线程验证。
2. 把自旋锁改成 `Mutex` 版本，比较吞吐和公平性。
3. 写一个两把锁的程序制造死锁，再用固定锁顺序修复。
4. 用 `Instant` 对比伪共享与非伪共享计数器的性能。

下一章：[内存布局、别名与 unsafe](/posts/amber-book/rust/advanced/memory/)。
