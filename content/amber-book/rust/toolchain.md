---
title: 01｜工具链与第一行代码
date: 2026-12-10
tags: [rust, 琥珀书]
description: 第一次让 rustc 听你的话：从空目录到可运行项目，并读懂第一条编译错误。
---

> **本章产出**：从空目录到能运行的 cargo 项目，并第一次读懂编译器的拒绝。

这一章只做一件事：让你不依赖 IDE 和脚手架，也能把 Rust 代码从源文件变成可执行程序，并知道每一步发生了什么。

先看最小闭环和 cargo 在其中的位置：

```mermaid
flowchart LR
  S[hello.rs] --> R[rustc]
  R --> B[可执行文件]
  M[src/main.rs] --> C[cargo]
  C --> T[cargo check / test / run]
  C --> D[target/debug]
```

## 安装工具链

推荐用 `rustup` 管理工具链：

```bash
curl --proto '=https' --tlsv1.2 -sSf https://sh.rustup.rs | sh
source "$HOME/.cargo/env"
rustc --version
cargo --version
```

更新和查看组件：

```bash
rustup update
rustup component add rustfmt clippy
rustup show
```

`rustup` 管理的是工具链本身；`rustc` 是编译器，`cargo` 是构建与包管理工具。

## 最小闭环：直接调用 rustc

新建一个文件 `hello.rs`：

```rust
fn main() {
    let name = "琥珀书程序员";
    println!("你好，{name}！");
}
```

编译并运行：

```bash
rustc hello.rs
./hello
```

Windows 下生成 `hello.exe`。`rustc` 默认生成调试版本，优化需要显式打开：

```bash
rustc -O hello.rs
```

这就是最小闭环：源文件 → 编译器 → 可执行文件。先把这个循环跑通，再引入任何工具。

## 用 cargo 管理项目

真实项目用 `cargo`：

```bash
cargo new rust-basics --bin
cd rust-basics
```

生成的结构：

```text
rust-basics/
├── Cargo.toml
└── src/
    └── main.rs
```

`Cargo.toml` 描述包名、版本、edition 和依赖；`src/main.rs` 是二进制入口。常用命令：

```bash
cargo check     # 只做类型检查，最快
cargo build     # 编译调试版本
cargo run       # 编译并运行
cargo build --release
cargo test
cargo fmt
cargo clippy
cargo doc --open
```

琥珀书建议：改完代码先 `cargo check`，通过后再 `cargo test`，最后才 `cargo run`。这样反馈最快。

## 第一个有输入输出的程序

把 `src/main.rs` 改成：

```rust
use std::io;

fn main() {
    println!("输入两个整数，用空格分隔：");

    let mut line = String::new();
    io::stdin()
        .read_line(&mut line)
        .expect("读取标准输入失败");

    let parts: Vec<&str> = line.split_whitespace().collect();
    if parts.len() != 2 {
        println!("需要两个数字");
        return;
    }

    let a: i64 = match parts[0].parse() {
        Ok(value) => value,
        Err(_) => {
            println!("第一个输入不是整数");
            return;
        }
    };
    let b: i64 = parts[1].parse().expect("第二个输入不是整数");

    println!("{a} + {b} = {}", a + b);
}
```

这里已经出现了后面会反复使用的几个概念：

- `String::new()` 创建可增长的堆字符串
- `&mut line` 把可变借用交给 `read_line`
- `Vec<&str>` 借用输入行中的片段
- `parse()` 返回 `Result`，必须处理成功或失败
- `match` 和 `expect` 是两种不同的错误处理方式

## 读懂一个编译错误

故意删掉 `use std::io;`，运行 `cargo check`，你会看到类似：

```text
error[E0433]: failed to resolve: use of undeclared crate or module `io`
```

Rust 的错误编号可以直接查解释：

```bash
rustc --explain E0433
```

后面最常见的借用错误是 `E0382`（使用已移动的值）和 `E0502`（可变借用冲突）。先记住查错误的方法，比背错误列表更重要。

## 格式化、静态检查与文档

```bash
cargo fmt -- --check   # 检查格式
cargo fmt              # 自动格式化
cargo clippy -- -D warnings
cargo doc --open
```

`clippy` 会给出比编译器更进一步的建议，但不要盲从：先理解建议背后的原因，再决定是否修改。

## 工程笔记

- 不要一开始就装一堆插件；先用终端把 `check`、`test`、`run` 跑顺
- 每次新增依赖前，先确认标准库能不能解决
- 认真读 `Cargo.toml`，知道 edition、features 和依赖从哪来
- 报错时先看第一个错误，后面的错误常常是连锁反应
- 把 `rustc --explain`、`cargo doc` 和标准库搜索当成日常工具

## 验证

> 先自己写，再让 AI 对答案。能独立复现，才算完成。

1. 用 `rustc` 编译一个输出当前 Rust 版本信息的程序（提示：`env!("CARGO_PKG_VERSION")` 只在 cargo 下有效，先用固定字符串）。
2. 写一个 BMI 计算器，读取身高和体重，输出 BMI 和分类。
3. 在项目中添加一个单元测试，验证 `a + b` 的计算函数。
4. 故意制造一个类型错误，阅读编译器给出的修复建议。

下一章：[变量、类型与表达式](/posts/amber-book/rust/types/)。
