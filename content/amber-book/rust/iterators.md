---
title: 07｜集合与迭代器
date: 2026-12-10
tags: [rust, 琥珀书]
description: 用一条迭代器流水线，替代十行手写循环。
---

> **本章产出**：用一条迭代器流水线，替代十行手写循环。

Rust 的集合和迭代器是日常代码的主力。迭代器是惰性的、零成本抽象的入口：写得像高阶函数，编译后通常和手写循环一样快。

迭代器链是惰性的流水线：

```mermaid
flowchart LR
  A[iter] --> B[filter]
  B --> C[map]
  C --> D[collect]
  D --> E[Vec / sum / fold]
```

## Vec

```rust
fn main() {
    let mut values: Vec<i32> = Vec::new();
    values.push(3);
    values.push(1);
    values.push(2);

    println!("{:?} len={} cap={}", values, values.len(), values.capacity());

    values.sort();
    println!("{:?}", values);

    let second = values.get(1);
    println!("{:?}", second);

    for value in &mut values {
        *value *= 10;
    }
    println!("{:?}", values);

    let removed = values.pop();
    println!("{:?} {:?}", removed, values);
}
```

- `get` 返回 `Option<&T>`，越界不会 panic；`values[1]` 越界会 panic
- `iter()` 借用元素，`iter_mut()` 可变借用，`into_iter()` 消耗集合并移动元素
- `capacity` 是已分配空间，不一定是 `len`
- 预知大小时用 `Vec::with_capacity(n)` 减少扩容

## HashMap

```rust
use std::collections::HashMap;

fn main() {
    let mut counts: HashMap<&str, u32> = HashMap::new();
    for word in ["rust", "go", "rust", "c"] {
        *counts.entry(word).or_insert(0) += 1;
    }
    println!("{counts:?}");

    match counts.get("rust") {
        Some(count) => println!("rust 出现 {count} 次"),
        None => println!("没有 rust"),
    }

    for (word, count) in &counts {
        println!("{word}: {count}");
    }
}
```

`entry` API 是 HashMap 的核心用法：存在就修改，不存在就插入，避免两次查找。需要有序遍历时用 `BTreeMap`。

```rust
use std::collections::BTreeMap;

fn main() {
    let mut ranking = BTreeMap::new();
    ranking.insert(3, "bronze");
    ranking.insert(1, "gold");
    ranking.insert(2, "silver");
    for (place, medal) in ranking {
        println!("{place}: {medal}");
    }
}
```

## 闭包

```rust
fn main() {
    let add = |a: i32, b: i32| a + b;
    println!("{}", add(2, 3));

    let mut count = 0;
    let mut increment = || {
        count += 1;
        count
    };
    println!("{}", increment());
    println!("{}", increment());

    let name = String::from("rust");
    let consume = move || name;
    println!("{}", consume());
    // println!("{name}"); // name 已被 move 进闭包
}
```

- `Fn`：可多次调用，不修改捕获值
- `FnMut`：可修改捕获值
- `FnOnce`：只能调用一次，可能消耗捕获值
- `move` 强制闭包取得捕获变量的所有权

## 迭代器流水线

```rust
fn main() {
    let numbers = vec![1, 2, 3, 4, 5, 6];

    let doubled_evens: Vec<i32> = numbers
        .iter()
        .filter(|n| *n % 2 == 0)
        .map(|n| n * 2)
        .collect();

    println!("{doubled_evens:?}");

    let sum: i32 = numbers.iter().sum();
    let product = numbers.iter().fold(1, |acc, n| acc * n);
    println!("{sum} {product}");

    let names = ["alice", "bob", "carol"];
    let upper: Vec<String> = names.iter().map(|name| name.to_uppercase()).collect();
    println!("{upper:?}");
}
```

迭代器是惰性的：`map`、`filter` 不会立刻执行，直到 `collect`、`sum`、`for` 等消费它。链式调用不会创建中间 `Vec`。

常用适配器：

| 适配器 | 作用 |
| --- | --- |
| `map` | 转换每个元素 |
| `filter` | 保留满足条件的元素 |
| `filter_map` | 转换并丢弃 `None` |
| `flat_map` | 展开嵌套结构 |
| `take` / `skip` | 取前 n 个 / 跳过前 n 个 |
| `chain` | 连接两个迭代器 |
| `zip` | 两两配对 |
| `enumerate` | 带索引 |
| `rev` | 反向 |
| `collect` | 收集到集合 |
| `fold` | 累积计算 |

```rust
fn main() {
    let text = "one two three";
    let words: Vec<&str> = text.split_whitespace().collect();
    let lengths: Vec<usize> = words.iter().map(|w| w.len()).collect();
    println!("{words:?} {lengths:?}");

    let pairs: Vec<(&str, usize)> = words.iter().copied().zip(lengths).collect();
    println!("{pairs:?}");
}
```

## 自定义迭代器

实现 `Iterator` 只需要写 `next`：

```rust
struct Counter {
    current: u32,
    max: u32,
}

impl Counter {
    fn new(max: u32) -> Self {
        Self { current: 0, max }
    }
}

impl Iterator for Counter {
    type Item = u32;

    fn next(&mut self) -> Option<Self::Item> {
        if self.current >= self.max {
            return None;
        }
        self.current += 1;
        Some(self.current)
    }
}

fn main() {
    let squares: Vec<u32> = Counter::new(5).map(|n| n * n).collect();
    println!("{squares:?}");
}
```

自定义迭代器可以自动获得 `map`、`filter`、`sum` 等所有适配器，这就是迭代器协议的力量。

## 借用与修改

```rust
fn main() {
    let mut numbers = vec![1, 2, 3];

    // 遍历时不能同时修改集合
    // for n in &numbers { numbers.push(*n); }

    let doubled: Vec<i32> = numbers.iter().map(|n| n * 2).collect();
    numbers.extend(doubled);
    println!("{numbers:?}");

    let evens: Vec<i32> = numbers.into_iter().filter(|n| *n % 2 == 0).collect();
    println!("{evens:?}");
}
```

需要边遍历边修改时，先收集索引或新值，循环结束后再修改；或者使用 `retain`、`drain` 等专门 API。

## 工程笔记

- 能用迭代器表达就少写手动索引循环，越界和 off-by-one 会少很多
- 不要为了链式而链式；超过三四步就拆成有名字的中间变量
- `collect::<Vec<_>>()` 只是开始，`collect::<Result<Vec<_>, _>>()` 可以处理失败
- 需要频繁按 key 查找用 HashMap，需要有序遍历用 BTreeMap
- 迭代器性能不确定时先写清楚，再用基准测试验证

## 验证

> 先自己写，再让 AI 对答案。能独立复现，才算完成。

1. 统计一段文本中每个单词出现次数，输出出现最多的三个。
2. 用迭代器把 `Vec<Option<i32>>` 中的 `Some` 提取成 `Vec<i32>`。
3. 实现 `Fibonacci` 迭代器，并用 `take(10).collect()` 输出前 10 项。
4. 写一个函数接收 `&[&str]`，返回所有长度大于 3 的单词的大写形式。

下一章：[模块、测试与工程结构](/posts/amber-book/rust/engineering/)。
