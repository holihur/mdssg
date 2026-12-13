---
title: 02｜变量、类型与表达式
date: 2026-12-10
tags: [rust, 琥珀书]
description: 不再靠猜类型：把字符串、切片、整数和浮点放回正确的位置。
---

> **本章产出**：知道每个值该放在哪种类型里，字符串和切片不再靠猜。

Rust 是静态类型语言，但大量类型可以推导。真正需要你决定的，是“这个值归谁所有、会不会被修改、生命周期有多长”。这一章先把类型系统的基本盘打牢。

先把 Rust 的常用类型放进一张地图：

```mermaid
mindmap
  root((Rust 类型))
    标量
      整数
      浮点
      布尔
      字符
    复合
      元组
      数组
      切片
    字符串
      String
      字符串切片
```

## 绑定默认不可变

```rust
fn main() {
    let count = 1;
    // count = 2; // error: cannot assign twice to immutable variable
    println!("{count}");

    let mut total = 0;
    total += 1;
    println!("{total}");
}
```

不可变是默认值，不是限制。需要修改时显式写 `mut`，让读者知道这里会发生状态变化。

## 遮蔽不是修改

```rust
fn main() {
    let value = "42";
    let value: i32 = value.parse().unwrap();
    let value = value * 2;
    println!("{value}");
}
```

`let` 重新绑定会创建新变量，旧变量被遮蔽。类型可以改变，这在解析输入时很常见。

## 标量类型

| 类型 | 说明 | 例子 |
| --- | --- | --- |
| `i8`…`i128` | 有符号整数 | `let n: i32 = -42;` |
| `u8`…`u128` | 无符号整数 | `let n: u8 = 255;` |
| `isize` / `usize` | 指针宽度整数，索引常用 | `let i: usize = 0;` |
| `f32` / `f64` | 浮点数 | `let x = 1.5_f64;` |
| `bool` | 布尔 | `let ok = true;` |
| `char` | Unicode 标量值，4 字节 | `let c = '古';` |

整数溢出在调试构建会 panic，在 release 构建会回绕。需要明确回绕时用 `wrapping_add`，需要溢出检测时用 `checked_add`。

```rust
fn main() {
    let max = u8::MAX;
    println!("{}", max.wrapping_add(1)); // 0
    println!("{:?}", max.checked_add(1)); // None
}
```

## 元组与数组

```rust
fn main() {
    let pair: (i32, &str) = (7, "seven");
    let (number, name) = pair;
    println!("{} {}", number, name);
    println!("{}", pair.0);

    let scores: [i32; 3] = [90, 80, 70];
    let zeros = [0u8; 4];
    println!("{} {}", scores[0], zeros.len());

    let slice: &[i32] = &scores[1..];
    println!("{:?}", slice);
}
```

数组长度是类型的一部分（`[i32; 3]`），切片 `&[T]` 是对连续内存的借用，长度在运行时确定。函数参数优先接受切片，而不是数组或 `Vec`。

## String 与 &str

```rust
fn main() {
    let owned: String = String::from("hello");
    let literal: &str = "world";
    let mut built = String::new();
    built.push_str(&owned);
    built.push(' ');
    built.push_str(literal);

    println!("{built}");
    println!("{}", built.len());
    println!("{}", built.chars().count());
}
```

- `&str` 是借用的 UTF-8 字节序列，通常来自字面量或 `String` 的切片
- `String` 拥有堆上的可增长缓冲区
- `len()` 是字节数，`chars().count()` 是字符数，不要混用
- 函数接收只读字符串时用 `&str`，需要返回新字符串时用 `String`

## 表达式语言

Rust 的块、`if`、`match`、循环都可以产生值：

```rust
fn classify(n: i32) -> &'static str {
    if n < 0 {
        "负数"
    } else if n == 0 {
        "零"
    } else {
        "正数"
    }
}

fn main() {
    let a = {
        let x = 2;
        x * x
    };
    println!("{a} {}", classify(-1));
}
```

注意块尾表达式**不加分号**，加了分号就变成语句，类型变成 `()`。

## 类型转换

Rust 不会隐式做数值转换：

```rust
fn main() {
    let a: i32 = 10;
    let b: i64 = a as i64;
    let c: u8 = 300u16 as u8; // 截断，结果为 44
    println!("{b} {c}");

    let text = "3.14";
    let pi: f64 = text.parse().expect("不是合法浮点数");
    println!("{pi:.2}");
}
```

`as` 可能丢失信息，业务代码里优先用 `From`/`TryFrom`：

```rust
fn main() {
    let small: u8 = 42;
    let wide: u32 = u32::from(small);

    let large: i64 = 300;
    match u8::try_from(large) {
        Ok(value) => println!("{value}"),
        Err(err) => println!("转换失败: {err}"),
    }
    let _ = wide;
}
```

## 常量与静态变量

```rust
const MAX_USERS: usize = 10_000;

static GREETING: &str = "hello";

fn main() {
    println!("{MAX_USERS} {GREETING}");
}
```

- `const` 在编译期求值，没有固定地址
- `static` 有固定地址，可变静态需要 `unsafe`，初学阶段尽量避免
- 命名常量用全大写加下划线

## 工程笔记

- 先写具体类型，熟练后再依赖推导
- 遇到 `usize`/`isize` 与固定宽度整数混用，先看 API 要求
- 字符串切片按字节边界切，中文等多字节字符要用 `char_indices` 或字符迭代
- 看到 `as` 就想一想：这里会不会截断、溢出或改变符号
- `dbg!` 是临时观察表达式的快捷工具，提交前删掉

## 验证

> 先自己写，再让 AI 对答案。能独立复现，才算完成。

1. 写一个函数 `fn sum(values: &[i64]) -> i64`，分别传数组和 `Vec` 的切片调用。
2. 读取一行逗号分隔的数字，解析成 `Vec<f64>`，输出平均值。
3. 用 `const` 定义税率，写函数计算含税价格，处理负数输入。
4. 解释 `String::len()` 与 `chars().count()` 在 `"你好"` 上的差异。

下一章：[函数、控制流与模式匹配](/posts/amber-book/rust/control/)。
