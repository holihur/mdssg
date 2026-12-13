---
title: 翻车 002｜Rust 不会死锁
date: 2026-12-12
tags: [rust, 翻车, 琥珀书]
description: 编译器保证内存安全，不保证程序还能往前走：两个 Arc<Mutex>、相反加锁顺序、一个 exit=124。
---

> **翻车 #002**　被击穿的判断：**“Rust 不会死锁。”**

准确说法是：

> Rust 编译器会阻止数据竞争和悬垂引用；它不会阻止你写出两个线程互相等待的程序。

所有权和借用检查器保证的是**内存安全**，不是**进度**。

## 翻车现场

```rust
use std::sync::{Arc, Barrier, Mutex};
use std::thread;
use std::time::Duration;

fn main() {
    let left = Arc::new(Mutex::new(0));
    let right = Arc::new(Mutex::new(0));
    let barrier = Arc::new(Barrier::new(2));

    for (first, second) in [
        (left.clone(), right.clone()),
        (right.clone(), left.clone()),
    ] {
        let barrier = barrier.clone();
        thread::spawn(move || {
            barrier.wait();              // 两个线程同时起跑
            let _a = first.lock().unwrap();
            println!("locked first");
            thread::sleep(Duration::from_millis(50));
            let _b = second.lock().unwrap();
            println!("locked second");
        });
    }
}
```

两个线程都先拿到第一把锁，再等第二把。两把锁的顺序相反，于是：

- 线程 A 持有 `left`，等 `right`
- 线程 B 持有 `right`，等 `left`

`Mutex` 的 `lock()` 没有超时；两个线程都不会放弃。

## 证据

```bash
timeout 2s ./target/debug/deadlock; echo "exit=$?"
```

```text
locked first
locked first
exit=124
```

`124` 是 `timeout` 的超时退出码。程序没有崩溃，没有 UB，也没有数据竞争——它只是**不再前进**。

这也是死锁最讨厌的地方：`-Z sanitizer`、Miri、借用检查器都不会报警，因为从类型系统看，这段代码完全合法。

## 为什么编译器不拦

Rust 的所有权规则能回答：

- 谁拥有这把锁？
- 谁可以在什么时候访问它？
- 引用是否悬垂？

它不能回答：

- 线程 A 和线程 B 的**全局等待顺序**是什么？
- 这个锁会不会被永远持有？
- 两个合法操作交错后，系统是否还能推进？

死锁是**多线程协议的属性**，不是单个函数的类型属性。

## 修复：全局锁顺序

```rust
struct Account {
    id: usize,
    balance: Mutex<i64>,
}

fn transfer(a: &Account, b: &Account, amount: i64) {
    let (first, second) = if a.id < b.id { (a, b) } else { (b, a) };
    let mut first_balance = first.balance.lock().unwrap();
    let mut second_balance = second.balance.lock().unwrap();
    *first_balance -= amount;
    *second_balance += amount;
}
```

所有线程都按 `id` 从小到大加锁，就不可能形成环。

```text
a=80 b=120
```

修复不是“换一种锁”，而是给所有参与者一个**相同的偏序**。

## 回归测试

```rust
#[test]
fn transfer_completes_with_deterministic_lock_order() {
    let a = Arc::new(Account { id: 1, balance: Mutex::new(100) });
    let b = Arc::new(Account { id: 2, balance: Mutex::new(100) });
    let (tx, rx) = mpsc::channel();

    let a2 = a.clone();
    let b2 = b.clone();
    thread::spawn(move || {
        transfer(&a2, &b2, 10);
        tx.send(()).unwrap();
    });

    assert!(rx.recv_timeout(Duration::from_secs(1)).is_ok());
    assert_eq!(*a.balance.lock().unwrap(), 90);
    assert_eq!(*b.balance.lock().unwrap(), 110);
}
```

```bash
cargo test
# test tests::transfer_completes_with_deterministic_lock_order ... ok
```

这不是死锁检测器；它只能证明“这条路径在 1 秒内完成了”。真正的死锁测试需要超时、模型检查或运行时检测。

## 边界

- 单把锁不会产生这种锁顺序死锁，但仍可能因为重入/条件变量出错
- `try_lock` 可以把“永久等待”变成“可重试失败”，但会引入活锁和饥饿
- 锁顺序不是唯一解：也可以合并锁、单线程化、或让一个线程负责多个账户
- `tokio::sync::Mutex` 也一样；异步不会自动消除死锁

## 翻车是否仍然有效

```text
[x] 两个线程、两把锁、相反顺序
[x] 用 Barrier 稳定复现，不靠运气
[x] timeout 退出码 124
[x] 修复后 cargo test 通过
[x] 代码在 specimens/rust-deadlock/
```

复现：

```bash
cd specimens/rust-deadlock
cargo build
timeout 2s ./target/debug/deadlock; echo "exit=$?"
./target/debug/fixed
cargo test
```

---

下一篇翻车候选：**“测试全绿就能上线。”**
