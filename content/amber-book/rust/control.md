---
title: 03｜函数、控制流与模式匹配
date: 2026-12-10
tags: [rust, 琥珀书]
description: 把一团 if/else 写成穷尽、漏不掉分支的 match，并让循环返回值。
---

> **本章产出**：把一团分支写成穷尽、漏不掉的 match，并让循环直接返回值。

Rust 的控制流几乎都是表达式。`if`、`match`、块和循环都能产生值，这让“先算出结果再赋值”变得自然，也让编译器能检查你是否覆盖了所有分支。

一个分支可以画成决策树：

```mermaid
flowchart TD
  A[输入 n] --> B{n 是什么}
  B -->|0| C[零]
  B -->|1 到 9| D[一位数]
  B -->|负数| E[负数]
  B -->|其它| F[多位数]
```

## 函数

```rust
fn add(a: i64, b: i64) -> i64 {
    a + b
}

fn print_sum(a: i64, b: i64) {
    println!("{}", a + b);
}

fn main() {
    let sum = add(2, 3);
    print_sum(sum, 10);
}
```

- 参数和返回值都必须写类型
- 最后一行表达式不加分号就是返回值
- 没有返回值时返回 `()`，可以省略 `-> ()`
- 函数名用蛇形命名：`read_line`、`parse_number`

## if 是表达式

```rust
fn main() {
    let n = 7;
    let label = if n % 2 == 0 { "偶数" } else { "奇数" };
    println!("{label}");

    let value = if n > 0 { n * 2 } else { 0 };
    println!("{value}");
}
```

两个分支的类型必须一致。不要为了省行数把复杂逻辑塞进一行 `if`，可读性优先。

## 循环

```rust
fn main() {
    for i in 1..=3 {
        println!("第 {i} 次");
    }

    let mut n = 3;
    while n > 0 {
        println!("{n}");
        n -= 1;
    }

    let result = loop {
        n += 1;
        if n == 5 {
            break n * 10;
        }
    };
    println!("{result}");

    'outer: for i in 0..3 {
        for j in 0..3 {
            if i * j == 2 {
                break 'outer;
            }
        }
    }
}
```

- `for` 遍历实现了 `IntoIterator` 的值，最常用
- `loop` 至少执行一次，适合“直到满足条件才退出”
- 标签循环 `'outer` 可以跳出多层嵌套
- 需要索引时用 `for (i, item) in items.iter().enumerate()`，不要手写越界风险

## match 必须穷尽

```rust
fn describe(n: i32) -> &'static str {
    match n {
        0 => "零",
        1..=9 => "一位数",
        x if x < 0 => "负数",
        _ => "多位数",
    }
}

fn main() {
    for n in [-1, 0, 5, 42] {
        println!("{n}: {}", describe(n));
    }
}
```

`match` 的分支从上到下匹配，`_` 是兜底。编译器会检查你是否遗漏了可能的值，这是 Rust 相比 `switch` 最大的安全感来源。

## 解构与守卫

```rust
struct Point {
    x: i32,
    y: i32,
}

fn main() {
    let point = Point { x: 0, y: 5 };

    match point {
        Point { x: 0, y } => println!("在 y 轴上，y = {y}"),
        Point { x, y: 0 } => println!("在 x 轴上，x = {x}"),
        Point { x, y } => println!("普通点 ({x}, {y})"),
    }

    let pair = (2, 8);
    match pair {
        (a, b) if a == b => println!("相等"),
        (a, 0) | (0, a) => println!("含零，另一个是 {a}"),
        (a, b) => println!("{a} {b}"),
    }
}
```

`|` 合并分支，`if` 守卫增加条件，`@` 可以同时绑定和匹配：

```rust
fn main() {
    let n = 7;
    match n {
        x @ 1..=9 => println!("{x} 是一位数"),
        _ => println!("其它"),
    }
}
```

## if let 与 while let

不是所有匹配都值得写完整 `match`：

```rust
fn main() {
    let value: Option<i32> = Some(42);

    if let Some(n) = value {
        println!("有值：{n}");
    }

    let mut stack = vec![1, 2, 3];
    while let Some(top) = stack.pop() {
        println!("{top}");
    }
}
```

`let else` 适合“匹配成功继续，否则提前返回”：

```rust
fn parse_positive(input: &str) -> Option<u32> {
    let value: i64 = input.parse().ok()?;
    let value = u32::try_from(value).ok()?;
    if value == 0 {
        return None;
    }
    Some(value)
}

fn main() {
    let Some(n) = parse_positive("42") else {
        println!("输入不合法");
        return;
    };
    println!("{n}");
}
```

## 工程笔记

- 分支多时优先 `match`，不要堆 `if/else`
- `match` 的每个分支尽量短，复杂逻辑提取成函数
- 用 `if let` 只处理“一个关心的分支”，用 `match` 处理全部情况
- 循环里修改集合前先想清楚借用关系，必要时先收集索引或克隆
- 不确定时先用 `cargo check` 让编译器告诉你类型和穷尽性问题

## 验证

> 先自己写，再让 AI 对答案。能独立复现，才算完成。

1. 写 `fn fib(n: u32) -> u64`，分别用循环和递归实现，比较栈深度。
2. 用 `match` 实现一个简单四则运算器，输入 `(op, a, b)`，处理除零。
3. 用标签循环在二维矩阵中查找目标值，找到后立即退出。
4. 把一段嵌套 `if/else` 改写成 `match`，确保没有遗漏分支。

下一章：[所有权、借用与生命周期](/posts/amber-book/rust/ownership/)。
