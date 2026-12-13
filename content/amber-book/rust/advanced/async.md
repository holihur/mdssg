---
title: 进阶 03｜Future、Pin 与执行器
date: 2026-12-10
tags: [rust, 琥珀书]
description: 从 Future trait 到最小执行器：理解 async 状态机、Waker、Pin、取消和阻塞的代价。
---

> **本章产出**：能手写一个最小 `block_on`，解释 `Future` 为什么需要 `Pin`，并判断一段 async 代码会不会阻塞执行器。

`async fn` 不是“自动开线程”。它返回一个惰性的状态机：只有被 executor 轮询时才前进，遇到等待就交出控制权。

```mermaid
stateDiagram-v2
  [*] --> Pending
  Pending --> Pending: poll 未就绪
  Pending --> Ready: Waker 唤醒后 poll
  Ready --> [*]
```

## Future trait

```rust
use std::future::Future;
use std::pin::Pin;
use std::task::{Context, Poll};

trait Future {
    type Output;
    fn poll(self: Pin<&mut Self>, cx: &mut Context<'_>) -> Poll<Self::Output>;
}
```

- `Poll::Ready(value)`：完成
- `Poll::Pending`：还没好，稍后再 poll
- 返回 `Pending` 前必须安排一个 `Waker`，否则执行器可能永远睡下去

`async fn` 会被编译器改写成实现了 `Future` 的状态机。每个 `.await` 是一个可能的暂停点。

## 手写一个最小执行器

不引入 tokio，只用标准库：

```rust
use std::future::Future;
use std::sync::{Arc, Condvar, Mutex};
use std::task::{Context, Poll, Wake, Waker};

struct Signal {
    done: Mutex<bool>,
    cv: Condvar,
}

impl Wake for Signal {
    fn wake(self: Arc<Self>) {
        self.wake_by_ref();
    }

    fn wake_by_ref(self: &Arc<Self>) {
        *self.done.lock().unwrap() = true;
        self.cv.notify_one();
    }
}

fn block_on<F: Future>(future: F) -> F::Output {
    let signal = Arc::new(Signal {
        done: Mutex::new(false),
        cv: Condvar::new(),
    });
    let waker = Waker::from(signal.clone());
    let mut cx = Context::from_waker(&waker);
    let mut future = Box::pin(future);

    loop {
        match future.as_mut().poll(&mut cx) {
            Poll::Ready(value) => return value,
            Poll::Pending => {
                let mut done = signal.done.lock().unwrap();
                while !*done {
                    done = signal.cv.wait(done).unwrap();
                }
                *done = false;
            }
        }
    }
}

async fn add(a: i32, b: i32) -> i32 {
    a + b
}

fn main() {
    println!("{}", block_on(add(2, 3)));
}
```

这个执行器只支持“被唤醒后继续”的 future。真实运行时还要处理多任务队列、I/O 事件、定时器、工作窃取和取消。

## 为什么需要 Pin

`async` 状态机可能包含自引用：一个字段指向自己的另一个字段。Future 一旦被创建，就不能再被随意移动，否则指针会悬空。

`Pin<&mut T>` 是对“这个值不会再移动”的承诺。多数情况下你不需要手写 `Pin`：

- `Box::pin(future)` 把 future 固定到堆上
- `async fn` 返回的 future 已经由编译器处理
- 手写 `Future` 时，只有包含自引用结构才需要 `unsafe` 操作 `Pin`

`Unpin` 表示类型可以安全移动。大多数类型是 `Unpin`；`async` 块生成的 future 通常不是。

## Waker 与唤醒

`Waker` 是执行器与 future 之间的回调：future 在“现在不能继续，但条件满足时请叫我”时保存/调用它。

```text
future 返回 Pending
  -> 注册 Waker（或交给 I/O 驱动）
  -> 事件到达，调用 waker.wake()
  -> executor 重新 poll future
```

如果返回 `Pending` 却没有注册唤醒，任务就会永久挂起。这是 async 代码最常见的死锁形式之一。

## 取消不是 abort

Rust 的 future 通过 **drop** 取消：

- `select!` 中未完成的分支被 drop
- `timeout` 超时后 future 被 drop
- 任务被取消时，栈上的局部变量正常析构

问题在于：如果 future 在 `.await` 之间修改了共享状态，drop 可能发生在“做到一半”。写 async 代码时要考虑**取消安全**：

- 不要在两个 await 之间留下不一致的中间状态
- 锁不要跨 await 持有
- 取消后要能恢复或回滚
- 资源释放放在 `Drop` 或 guard 里

## 异步运行时做什么

一个运行时至少负责：

- 任务队列和调度
- Waker 实现
- I/O 事件（epoll/kqueue/IOCP）
- 定时器
- 阻塞线程池（文件 I/O、CPU 密集任务）
- 取消和超时

tokio、async-std、smol 的差异主要在调度策略、I/O 驱动和生态。语法层只提供 `Future`，运行时是独立选择。

## 不要阻塞执行器

```rust
async fn bad() {
    std::thread::sleep(std::time::Duration::from_secs(1));
}
```

`thread::sleep` 会阻塞当前执行器线程，让同一线程上的其他任务一起卡住。应该用异步 sleep，或者把阻塞任务丢到专用线程池。

CPU 密集任务同理：async 适合等待 I/O，不适合长时间计算。计算任务应分块、让出，或用线程池。

## Send 与跨线程任务

`tokio::spawn` 要求 future 是 `Send + 'static`。这意味着：

- 不能在 await 之间持有 `Rc`、`RefCell`
- 捕获的引用必须有合适生命周期
- 共享状态要用 `Arc<Mutex>` 或 channel

如果 future 不需要跨线程，可以用局部执行器；但库 API 通常要求 `Send`，以便调用方自由调度。

## 工程笔记

- 先写一个最小 `block_on`，再理解运行时到底替你做了什么
- 看到 `Pending` 就问：谁负责唤醒？
- 锁跨 await 是危险信号
- 取消安全要在设计时考虑，不要等线上超时才想
- 不要为了“异步”而异步；I/O 密集才值得

## 验证

1. 给最小执行器加一个任务队列，支持同时 `block_on` 多个 future。
2. 手写一个 `Sleep` future，用线程定时调用 `Waker`。
3. 用 `select` 风格实现“两个 future 谁先完成”，并解释取消安全。
4. 找一个你写过的 async 函数，标出每个 await 之间的中间状态。

下一章：[原子、内存序与并发结构](/posts/amber-book/rust/advanced/concurrency/)。
