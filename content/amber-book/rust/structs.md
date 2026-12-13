---
title: 05｜结构体、枚举、trait 与泛型
date: 2026-12-10
tags: [rust, 琥珀书]
description: 用 struct、enum、trait 把规则写进类型，让错误尽量在编译期发生。
---

> **本章产出**：用 struct、enum、trait 把规则写进类型，让错误提前发生。

类型是 Rust 程序的结构。结构体把相关数据放在一起，枚举表达“多种可能之一”，trait 描述共同行为，泛型让同一份代码适配不同类型。

结构体、枚举和 trait 可以这样组合：

```mermaid
flowchart LR
  D[数据: struct / enum] --> B[行为: impl]
  T[trait: 共同能力] --> B
  B --> G[泛型: 复用实现]
  B --> O[dyn: 运行时多态]
```

## 结构体

```rust
#[derive(Debug, Clone)]
struct User {
    name: String,
    age: u8,
    active: bool,
}

impl User {
    fn new(name: &str, age: u8) -> Self {
        Self {
            name: name.to_string(),
            age,
            active: true,
        }
    }

    fn greet(&self) -> String {
        format!("你好，我是{}，今年{}岁", self.name, self.age)
    }

    fn deactivate(&mut self) {
        self.active = false;
    }
}

fn main() {
    let mut user = User::new("小明", 18);
    println!("{}", user.greet());
    user.deactivate();
    println!("{user:?}");

    let updated = User {
        age: 19,
        ..user.clone()
    };
    println!("{updated:?}");
}
```

- `self` 是 `User`，`&self` 是只读借用，`&mut self` 是可变借用
- 关联函数没有 `self`，通过 `User::new` 调用
- `..user` 结构体更新语法会移动剩余字段，示例用 `clone` 避免移动
- `derive(Debug)` 生成调试输出，`Clone` 生成显式复制

## 元组结构体与单元结构体

```rust
struct Meters(f64);
struct Marker;

impl Meters {
    fn value(&self) -> f64 {
        self.0
    }
}

fn main() {
    let distance = Meters(12.5);
    println!("{}", distance.value());
    let _marker = Marker;
}
```

元组结构体适合给基础类型加语义，避免把“米”和“秒”混用。单元结构体常用于标记类型或 trait 实现。

## 枚举表达状态

```rust
#[derive(Debug)]
enum Shape {
    Circle { radius: f64 },
    Rect { width: f64, height: f64 },
    Triangle(f64, f64),
}

impl Shape {
    fn area(&self) -> f64 {
        match self {
            Shape::Circle { radius } => std::f64::consts::PI * *radius * *radius,
            Shape::Rect { width, height } => *width * *height,
            Shape::Triangle(base, height) => *base * *height / 2.0,
        }
    }
}

fn main() {
    let shapes = [
        Shape::Circle { radius: 1.0 },
        Shape::Rect { width: 2.0, height: 3.0 },
        Shape::Triangle(4.0, 5.0),
    ];
    for shape in &shapes {
        println!("{:?} => {:.2}", shape, shape.area());
    }
}
```

枚举的每个变体可以带不同数据。`Option<T>` 就是标准库里的枚举：

```rust
fn main() {
    let values = [Some(1), None, Some(3)];
    for value in values {
        match value {
            Some(n) => println!("{n}"),
            None => println!("空"),
        }
    }
}
```

## trait

```rust
trait Summary {
    fn summarize(&self) -> String;

    fn preview(&self) -> String {
        format!("{}...", self.summarize())
    }
}

struct Article {
    title: String,
    body: String,
}

struct Tweet {
    user: String,
    text: String,
}

impl Summary for Article {
    fn summarize(&self) -> String {
        format!("{}: {}", self.title, self.body)
    }
}

impl Summary for Tweet {
    fn summarize(&self) -> String {
        format!("{}: {}", self.user, self.text)
    }

    fn preview(&self) -> String {
        self.summarize()
    }
}

fn main() {
    let article = Article {
        title: "Rust".into(),
        body: "所有权".into(),
    };
    let tweet = Tweet {
        user: "gufa".into(),
        text: "hello".into(),
    };
    println!("{}", article.preview());
    println!("{}", tweet.preview());
}
```

trait 只定义行为，不定义数据。默认方法可以被覆盖。实现 trait 时方法签名必须匹配。

## 泛型与 trait bound

```rust
fn largest<T: PartialOrd>(items: &[T]) -> Option<&T> {
    let mut max = items.first()?;
    for item in &items[1..] {
        if item > max {
            max = item;
        }
    }
    Some(max)
}

struct Pair<T> {
    first: T,
    second: T,
}

impl<T: std::fmt::Display> Pair<T> {
    fn show(&self) {
        println!("({}, {})", self.first, self.second);
    }
}

fn main() {
    println!("{:?}", largest(&[3, 9, 2]));
    println!("{:?}", largest(&["a", "z", "m"]));

    let pair = Pair { first: 1, second: 2 };
    pair.show();
}
```

复杂约束用 `where` 更易读：

```rust
use std::fmt::Display;

fn print_all<T>(items: &[T])
where
    T: Display,
{
    for item in items {
        println!("{item}");
    }
}
```

## impl Trait 与 dyn Trait

```rust
fn make_adder(n: i32) -> impl Fn(i32) -> i32 {
    move |x| x + n
}

fn print_summary(value: &dyn std::fmt::Display) {
    println!("{value}");
}

fn main() {
    let add_two = make_adder(2);
    println!("{}", add_two(3));
    print_summary(&42);
    print_summary(&"hello");
}
```

- `impl Trait` 返回具体类型，编译期单态化，性能好
- `dyn Trait` 是动态分发，适合运行时选择不同类型
- 集合中混放多种实现时用 `Vec<Box<dyn Trait>>`

## 常用标准 trait

| trait | 作用 |
| --- | --- |
| `Debug` | `{:?}` 调试输出 |
| `Display` | `{}` 用户可读输出 |
| `Clone` | 显式复制 |
| `Copy` | 赋值时按位复制 |
| `Default` | `Default::default()` |
| `PartialEq` / `Eq` | 相等比较 |
| `From` / `Into` | 类型转换 |
| `Iterator` | 迭代协议 |

```rust
#[derive(Debug, Default, PartialEq)]
struct Config {
    retries: u8,
    verbose: bool,
}

fn main() {
    let config = Config::default();
    println!("{config:?} {}", config == Config { retries: 0, verbose: false });
}
```

## 工程笔记

- 先用具体类型写清楚，再抽 trait；不要为“以后可能复用”提前抽象
- trait 方法保持小而专，一个 trait 只表达一种能力
- 泛型参数越多，签名越难读；能用一个具体类型解决就不要泛型
- 需要运行时多态再上 `dyn`；否则优先 `impl Trait` 或泛型
- `#[derive]` 不是魔法，知道它生成了什么代码

## 验证

> 先自己写，再让 AI 对答案。能独立复现，才算完成。

1. 为 `Shape` 增加 `scale(factor: f64)` 方法，返回新形状。
2. 定义 `trait Describable`，为 `User` 和 `Article` 实现，并把它们放进 `Vec<Box<dyn Describable>>` 遍历。
3. 写泛型函数 `fn min_max<T: Ord>(items: &[T]) -> Option<(&T, &T)>`。
4. 为 `Pair<T>` 实现 `new` 和 `swap`，要求 `T: Clone` 时可用。

下一章：[错误处理](/posts/amber-book/rust/errors/)。
