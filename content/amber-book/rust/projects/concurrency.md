---
title: 项目 04｜并发任务队列
date: 2026-12-10
tags: [rust, 琥珀书]
description: 用标准库写一个带背压、优雅退出和错误边界的线程池。
---

> **本章产出**：一个能限制并发、限制排队、优雅退出，并能承受单个任务 panic 的任务队列。

线程池的核心不是“开几个线程”，而是**边界**：队列多长、谁阻塞、任务失败怎么办、进程退出时怎么收尾。

```mermaid
flowchart LR
  P[生产者] --> Q[有界队列]
  Q --> W1[worker 1]
  Q --> W2[worker 2]
  Q --> W3[worker N]
  W1 --> R[结果 / 日志]
  W2 --> R
  W3 --> R
```

## 规格

- 固定数量 worker
- 有界队列：满了让生产者阻塞（背压）
- 任务类型：`Box<dyn FnOnce() + Send + 'static>`
- `Drop` 时关闭入口，等待已入队任务完成
- 单个任务 panic 不能拖垮整个进程（至少能被观察到）

## 核心实现

```rust
use std::sync::mpsc::{sync_channel, SyncSender};
use std::sync::{Arc, Mutex};
use std::thread::{self, JoinHandle};

type Job = Box<dyn FnOnce() + Send + 'static>;

struct Pool {
    sender: Option<SyncSender<Job>>,
    workers: Vec<JoinHandle<()>>,
}

impl Pool {
    fn new(size: usize, capacity: usize) -> Self {
        let (sender, receiver) = sync_channel::<Job>(capacity);
        let receiver = Arc::new(Mutex::new(receiver));
        let mut workers = Vec::with_capacity(size);

        for _ in 0..size {
            let receiver = Arc::clone(&receiver);
            workers.push(thread::spawn(move || loop {
                let job = {
                    let guard = receiver.lock().expect("队列锁中毒");
                    guard.recv()
                };
                match job {
                    Ok(job) => job(),
                    Err(_) => break,
                }
            }));
        }

        Self {
            sender: Some(sender),
            workers,
        }
    }

    fn execute(&self, job: Job) {
        self.sender
            .as_ref()
            .expect("线程池已关闭")
            .send(job)
            .expect("worker 全部退出");
    }
}

impl Drop for Pool {
    fn drop(&mut self) {
        self.sender.take();
        for worker in self.workers.drain(..) {
            let _ = worker.join();
        }
    }
}
```

## 为什么用 Mutex 包 Receiver

`std::sync::mpsc::Receiver` 不是 `Sync`，不能直接 `Arc` 给多个 worker。这里的做法是用 `Mutex<Receiver>` 串行化 `recv`：

- 同一时刻只有一个 worker 在等待/取任务
- 取到任务后立即释放锁，其他 worker 继续取
- 任务本身仍然并行执行

代价是取任务有锁竞争。高吞吐场景可以用 crossbeam 的多消费者 channel，或用 `Mutex<VecDeque<Job>> + Condvar` 自己实现。

## 背压

`sync_channel(capacity)` 的 `send` 在队列满时阻塞。这会把压力传回生产者：

```text
生产者太快 -> 队列满 -> send 阻塞 -> 生产速度降下来
```

这是好事。无界队列会把内存吃光，最后 OOM；有界队列让系统在过载时变慢，而不是崩溃。

需要非阻塞提交时用 `try_send`，并对 `Full` 做降级/丢弃策略。

## 优雅退出

`Drop` 里：

1. `sender.take()` 关闭发送端
2. worker 的 `recv()` 返回 `Err`，循环退出
3. `join` 等待已取出的任务完成

注意：关闭后仍在队列里的任务会被 worker 继续取完；`sync_channel` 关闭后 receiver 仍能取完缓冲。

## panic 隔离

默认情况下，任务 panic 会让执行它的 worker 线程退出。其他 worker 还在，但池容量悄悄变小；如果所有 worker 都 panic，`send` 会失败。

更稳妥的做法：

```rust
let result = std::panic::catch_unwind(std::panic::AssertUnwindSafe(job));
if result.is_err() {
    eprintln!("任务 panic");
}
```

- `catch_unwind` 只能捕获 unwind panic，不能捕获 `panic=abort`
- 捕获后要决定：记录、重试、降级还是关闭池
- 不要吞掉 panic；至少要可观测

## 结果与错误

任务结果通常通过另一个 channel 返回：

```rust
use std::sync::mpsc::channel;

fn main() {
    let (tx, rx) = channel();
    let pool = Pool::new(2, 4);
    for i in 0..4 {
        let tx = tx.clone();
        pool.execute(Box::new(move || {
            let _ = tx.send(i * 2);
        }));
    }
    drop(tx);
    let mut values: Vec<_> = rx.iter().collect();
    values.sort();
    println!("{values:?}");
}
```

别忘了 `drop(tx)`：主线程还持有一个发送端时，`rx.iter()` 永远不会结束。

## 测试

```rust
#[test]
fn runs_all_jobs() {
    let pool = Pool::new(2, 4);
    let (tx, rx) = std::sync::mpsc::channel();
    for i in 0..8 {
        let tx = tx.clone();
        pool.execute(Box::new(move || {
            tx.send(i).unwrap();
        }));
    }
    drop(tx);
    let mut values: Vec<_> = rx.iter().collect();
    values.sort();
    assert_eq!(values, (0..8).collect::<Vec<_>>());
}

#[test]
fn waits_for_jobs_on_drop() {
    let flag = std::sync::Arc::new(std::sync::atomic::AtomicBool::new(false));
    {
        let pool = Pool::new(1, 1);
        let flag = std::sync::Arc::clone(&flag);
        pool.execute(Box::new(move || {
            std::thread::sleep(std::time::Duration::from_millis(50));
            flag.store(true, std::sync::atomic::Ordering::SeqCst);
        }));
    }
    assert!(flag.load(std::sync::atomic::Ordering::SeqCst));
}
```

测试要覆盖：全部任务执行、Drop 等待、背压、panic 任务、关闭后提交。

## 还能往哪走

- 任务优先级
- 取消令牌（`AtomicBool` + 检查点）
- 定时任务
- 动态扩缩容
- 工作窃取
- 指标：队列长度、等待时间、执行时间

## 工程笔记

- 先有界，再谈吞吐；无界队列是内存炸弹
- 生产者阻塞是背压，不是 bug
- 所有阻塞点都要有超时或退出路径
- 任务 panic 要能观测，不要静默
- Drop 里不要做可能 panic 的操作

## 验证

1. 用 `try_send` 实现“队列满时丢弃最旧任务”的策略。
2. 加取消令牌，让长任务在检查点退出。
3. 记录每个任务的等待时间和执行时间。
4. 用 100 万个短任务压测，比较不同队列容量的吞吐。

下一章：[项目 05：发布与维护](/posts/amber-book/rust/projects/release/)。
