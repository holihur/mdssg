---
title: 09｜智能指针与并发
date: 2026-12-10
tags: [rust, 琥珀书]
description: 在 Rc、Arc、Mutex 之间做选择，画出谁在等谁。
---

> **本章产出**：在 Rc、Arc、Mutex 之间做选择，画出谁在等谁。

所有权规则在单线程、树形数据上很好用；遇到递归类型、共享数据和线程时，需要标准库提供的智能指针与同步原语。它们不是绕过规则，而是把规则显式化。

选择共享方式时，可以先问两个问题：

```mermaid
flowchart TD
  A[需要共享所有权?] -->|否| B[普通所有权 / Box]
  A -->|是| C{跨线程?}
  C -->|否| D[Rc + RefCell]
  C -->|是| E[Arc + Mutex]
```

## Box：把值放到堆上

```rust
#[derive(Debug)]
enum List {
    Cons(i32, Box<List>),
    Nil,
}

fn main() {
    let list = List::Cons(1, Box::new(List::Cons(2, Box::new(List::Nil))));
    println!("{list:?}");
}
```

递归类型必须有确定大小，`Box<T>` 提供固定大小的指针。`Box` 独占所有权，离开作用域时自动释放。

```rust
fn main() {
    let boxed = Box::new(42);
    println!("{}", *boxed);
}
```

## Rc：单线程共享所有权

```rust
use std::rc::Rc;

fn main() {
    let shared = Rc::new(String::from("hello"));
    let a = Rc::clone(&shared);
    let b = Rc::clone(&shared);

    println!("{} {} {}", shared, a, b);
    println!("引用计数：{}", Rc::strong_count(&shared));
}
```

`Rc<T>` 让多个所有者共享同一份只读数据。`Rc::clone` 只增加计数，不复制内部数据。`Rc` 不是线程安全的。

## RefCell：运行时借用检查

```rust
use std::cell::RefCell;
use std::rc::Rc;

fn main() {
    let value = Rc::new(RefCell::new(0));

    let a = Rc::clone(&value);
    let b = Rc::clone(&value);

    *a.borrow_mut() += 1;
    *b.borrow_mut() += 1;

    println!("{}", value.borrow());
}
```

`RefCell<T>` 把借用检查从编译期移到运行时。违反规则会 panic，而不是编译失败。常见组合是 `Rc<RefCell<T>>`，用于图、观察者或需要共享可变状态的单线程结构。

```rust
use std::cell::RefCell;

fn main() {
    let cell = RefCell::new(vec![1, 2]);
    cell.borrow_mut().push(3);
    println!("{:?}", cell.borrow());
}
```

不要在持有 `borrow()` 时调用 `borrow_mut()`；这是运行时 panic 的常见原因。

## Drop 与资源释放

```rust
struct Guard(&'static str);

impl Drop for Guard {
    fn drop(&mut self) {
        println!("释放 {}", self.0);
    }
}

fn main() {
    let _a = Guard("a");
    {
        let _b = Guard("b");
    }
    println!("结束");
}
```

`Drop` 按与创建相反的顺序执行。文件、锁、连接等资源都应该用拥有所有权的类型管理，让 RAII 负责清理。

## 线程

```rust
use std::thread;
use std::time::Duration;

fn main() {
    let handle = thread::spawn(|| {
        for i in 1..=3 {
            println!("子线程 {i}");
            thread::sleep(Duration::from_millis(50));
        }
    });

    handle.join().expect("子线程 panic");
    println!("主线程结束");
}
```

需要把数据移入线程时用 `move`：

```rust
use std::thread;

fn main() {
    let message = String::from("hello");
    let handle = thread::spawn(move || {
        println!("{message}");
        message.len()
    });

    let len = handle.join().unwrap();
    println!("{len}");
}
```

## channel

```rust
use std::sync::mpsc;
use std::thread;

fn main() {
    let (tx, rx) = mpsc::channel();

    let producer = thread::spawn(move || {
        for i in 1..=3 {
            tx.send(i).expect("接收端已关闭");
        }
    });

    for value in rx {
        println!("收到 {value}");
    }
    producer.join().unwrap();
}
```

`mpsc` 是“多生产者、单消费者”。发送方 `send` 返回 `Result`，接收端关闭后发送会失败。

## Arc 与 Mutex

```rust
use std::sync::{Arc, Mutex};
use std::thread;

fn main() {
    let counter = Arc::new(Mutex::new(0));
    let mut handles = Vec::new();

    for _ in 0..4 {
        let counter = Arc::clone(&counter);
        handles.push(thread::spawn(move || {
            for _ in 0..1000 {
                let mut value = counter.lock().expect("锁中毒");
                *value += 1;
            }
        }));
    }

    for handle in handles {
        handle.join().unwrap();
    }

    println!("{}", counter.lock().unwrap());
}
```

- `Arc<T>`：原子引用计数，可跨线程共享
- `Mutex<T>`：互斥锁，`lock()` 返回 `MutexGuard`
- 锁在 guard 离开作用域时释放
- 持锁时间越短越好，不要在锁内做 I/O
- 某个线程持锁 panic 后锁会“中毒”，`lock()` 返回错误

## Send 与 Sync

- `Send`：值可以移动到另一个线程
- `Sync`：值的共享引用可以跨线程
- 大多数类型自动实现；`Rc`/`RefCell` 不是 `Send`/`Sync`
- 编译器用这两个 trait 阻止数据竞争

```rust
fn assert_send<T: Send>() {}
fn assert_sync<T: Sync>() {}

fn main() {
    assert_send::<i32>();
    assert_sync::<i32>();
    assert_send::<std::sync::Arc<std::sync::Mutex<i32>>>();
}
```

## async 概览

`async fn` 返回一个惰性的 `Future`，需要 executor 驱动：

```rust
async fn fetch() -> String {
    "data".to_string()
}

fn main() {
    let future = fetch();
    // 需要运行时（如 tokio）或手写 poll 才能执行 future
    drop(future);
}
```

异步适合大量 I/O 并发，不适合 CPU 密集任务。初学阶段先把线程、锁和 channel 用熟，再引入异步运行时。

## 工程笔记

- 先用最笨的结构：`Box` 表示递归，`Arc<Mutex>` 表示共享可变状态
- `Rc<RefCell>` 只在单线程使用；跨线程换 `Arc<Mutex>`
- 锁的粒度要小，避免“拿着锁做慢操作”
- channel 适合传递消息，共享内存适合共享状态，二者不要混着用
- 并发 bug 先写最小复现，再用测试和日志定位

## 验证

> 先自己写，再让 AI 对答案。能独立复现，才算完成。

1. 用 `Rc<RefCell<Vec<String>>>` 实现两个所有者同时向同一个列表追加数据。
2. 用线程和 channel 计算一组数字的平方和。
3. 用 `Arc<Mutex<HashMap>>` 实现一个简单的计数器服务。
4. 解释为什么 `Rc<RefCell<T>>` 不能跨线程使用。

下一章：[unsafe、FFI 与性能](/posts/amber-book/rust/unsafe/)。
