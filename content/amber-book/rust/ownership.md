---
title: 04｜所有权、借用与生命周期
date: 2026-12-10
tags: [rust, 琥珀书]
description: 在编译器开口之前，预测它是 move、借用还是生命周期问题。
---

> **本章产出**：在编译器开口之前，预测它是 move、借用还是生命周期问题。

所有权不是 Rust 的“附加规则”，而是它内存安全的基础。理解所有权后，编译器那些看似苛刻的借用错误会变成可解释的约束。

先看 move 发生时，栈上的变量和堆上的数据是什么关系：

```mermaid
flowchart TD
  A["a: ptr / len / cap"] --> H[("堆上的 hello")]
  A -->|move| B["b: ptr / len / cap"]
  B --> H
```

## 栈、堆与 String

- 栈：大小固定、后进先出，复制成本低
- 堆：运行时分配，大小可变，需要释放

`String` 的值由三部分组成：指向堆的指针、长度、容量。变量本身在栈上，数据在堆上。

```rust
fn main() {
    let a = String::from("hello");
    println!("{a}");

    let b = a; // 所有权从 a 移动到 b
    // println!("{a}"); // error[E0382]: borrow of moved value
    println!("{b}");
}
```

`b = a` 不是浅拷贝，而是移动。为了避免两个变量同时释放同一块堆内存，Rust 让 `a` 失效。

需要保留两个独立副本时显式克隆：

```rust
fn main() {
    let a = String::from("hello");
    let b = a.clone();
    println!("{a} {b}");
}
```

栈上的固定大小类型通常实现 `Copy`，赋值就是复制：

```rust
fn main() {
    let x = 42;
    let y = x;
    println!("{x} {y}");

    let pair = (1, 2);
    let copy = pair;
    println!("{pair:?} {copy:?}");
}
```

是否 `Copy` 由类型决定；包含 `String`、`Vec`、`Box` 的类型默认不是 `Copy`。

## 函数调用也会移动

```rust
fn consume(text: String) {
    println!("{text}");
}

fn main() {
    let message = String::from("hi");
    consume(message);
    // println!("{message}"); // 已被移动
}
```

如果函数只需要读，传借用：

```rust
fn print_len(text: &str) {
    println!("{}", text.len());
}

fn main() {
    let message = String::from("hi");
    print_len(&message);
    print_len(&message);
    println!("{message}");
}
```

- `&T`：共享借用，可以有多个读者
- `&mut T`：独占借用，同一时间只能有一个写者
- 借用不能比所有者活得更久

## 借用规则

```rust
fn main() {
    let mut values = vec![1, 2, 3];

    let first = &values[0];
    println!("{first}");

    values.push(4); // 在 first 使用完之后才修改，合法
    println!("{values:?}");

    let last = values.last_mut().unwrap();
    *last += 10;
    // let again = &values[0]; // 不能同时存在共享借用和可变借用
    println!("{last}");
}
```

核心规则：**共享不可变，可变不共享**。读的时候可以很多人一起读；写的时候必须独占。

再看一个会报 `E0502` 的例子：

```rust
fn main() {
    let mut names = vec![String::from("a")];
    let first = &names[0];
    // names.push(String::from("b")); // error: 可变借用与不可变借用冲突
    println!("{first}");
}
```

编译器使用非词法生命周期（NLL）：借用的有效期到“最后一次使用”为止，而不是到作用域结束。

## 切片也是借用

```rust
fn first_word(text: &str) -> &str {
    match text.find(' ') {
        Some(index) => &text[..index],
        None => text,
    }
}

fn main() {
    let sentence = String::from("hello rust world");
    let word = first_word(&sentence);
    println!("{word}");
    println!("{sentence}");
}
```

`first_word` 返回的 `&str` 指向 `sentence` 的内部，因此只要 `word` 还在用，`sentence` 就不能被修改或释放。

## 生命周期标注

当函数有多个输入借用、返回值也是借用时，编译器需要知道返回值跟谁绑定：

```rust
fn longest<'a>(a: &'a str, b: &'a str) -> &'a str {
    if a.len() >= b.len() {
        a
    } else {
        b
    }
}

fn main() {
    let a = String::from("long");
    let b = "longer";
    let result = longest(&a, b);
    println!("{result}");
}
```

`'a` 不是让值活得更久，而是告诉编译器：“返回的引用至少和这两个输入一样长”。

结构体里保存借用也需要标注：

```rust
struct Excerpt<'a> {
    text: &'a str,
}

impl<'a> Excerpt<'a> {
    fn announce(&self) -> &'a str {
        self.text
    }
}

fn main() {
    let book = String::from("a long book");
    let excerpt = Excerpt { text: &book[..5] };
    println!("{}", excerpt.announce());
}
```

如果结构体拥有数据，就不需要生命周期参数：

```rust
struct Owned {
    text: String,
}

fn main() {
    let owned = Owned {
        text: String::from("owned"),
    };
    println!("{}", owned.text);
}
```

## 常见错误对照

| 错误 | 原因 | 修复 |
| --- | --- | --- |
| `E0382` | 使用已移动的值 | 借用、克隆或调整所有权 |
| `E0502` | 共享借用与可变借用冲突 | 缩短借用范围，先读后写 |
| `E0499` | 同时存在两个可变借用 | 一次只保留一个 `&mut` |
| `E0597` | 借用值活得比所有者久 | 让所有者活得更久，或改为拥有数据 |
| 缺少生命周期 | 返回值引用来源不明确 | 添加 `'a` 或改为返回拥有所有权的值 |

## 返回所有权还是借用

- 只读参数：`&str` / `&[T]` / `&T`
- 需要保存或跨线程传递：`String` / `Vec<T>` / 拥有所有权的结构体
- 返回新数据：返回 `String`、`Vec<T>`，不要在函数里返回局部变量的引用
- 需要共享只读数据：`Rc<T>` 或 `Arc<T>`（第九章）

## 工程笔记

- 先画出“谁拥有、谁借用、借用多久”三件事，再写代码
- 不要为了通过借用检查器到处 `clone()`；先判断是否真的需要所有权
- 借用范围越短越好，读完后让借用自然结束
- 函数签名优先使用切片和 `&str`，调用方更自由
- 看到生命周期报错，先找返回引用指向的输入参数

## 验证

> 先自己写，再让 AI 对答案。能独立复现，才算完成。

1. 写 `fn count_words(text: &str) -> usize`，再写一个返回拥有所有权的单词切片的版本，比较签名差异。
2. 解释并修复一个 `E0502` 示例：先持有 `&vec[0]`，再 `push`。
3. 实现 `struct Config<'a> { name: &'a str }`，并写方法返回名字。
4. 把 `longest` 改成返回 `String`，观察生命周期参数如何消失。

下一章：[结构体、枚举、trait 与泛型](/posts/amber-book/rust/structs/)。
