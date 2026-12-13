---
title: 进阶 02｜宏与代码生成
date: 2026-12-10
tags: [rust, 琥珀书]
description: 从 macro_rules! 到 derive 和过程宏：什么时候该生成代码，什么时候该写函数。
---

> **本章产出**：能写带重复、卫生和可选逗号的 macro_rules!，并判断什么时候不该用宏。

宏不是“更高级的函数”。函数在运行时调用，宏在编译期展开；函数有类型检查，宏先做语法替换，再接受类型检查。用错地方，宏会把简单问题变成难读的错误信息。

```mermaid
flowchart LR
  A[源码] --> B[宏展开]
  B --> C[普通 Rust 代码]
  C --> D[类型检查 / 借用检查]
  D --> E[机器码]
```

## macro_rules! 的基本形状

```rust
macro_rules! square {
    ($value:expr) => {
        $value * $value
    };
}

fn main() {
    let n = 4;
    println!("{}", square!(n + 1));
    println!("{}", square!(3));
}
```

`$value:expr` 是片段说明符（fragment specifier），告诉解析器“这里期待一个表达式”。常见说明符：

| 说明符 | 匹配 |
| --- | --- |
| `expr` | 表达式 |
| `ident` | 标识符 |
| `ty` | 类型 |
| `pat` | 模式 |
| `stmt` | 语句 |
| `block` | 块 |
| `item` | 项（函数、结构体等） |
| `tt` | 单个 token 树 |
| `literal` | 字面量 |

## 重复与可选逗号

```rust
macro_rules! vec_of {
    ($($value:expr),* $(,)?) => {{
        let mut out = Vec::new();
        $(out.push($value);)*
        out
    }};
}

fn main() {
    let empty: Vec<i32> = vec_of!();
    let values = vec_of![1, 2, 3,];
    println!("{empty:?} {values:?}");
}
```

- `$( ... ),*` 表示用逗号分隔的重复
- `$(,)?` 表示末尾逗号可有可无
- `$(out.push($value);)*` 在展开时对每个匹配项重复

`vec!` 标准库宏的简化版就长这样。真实实现还要处理 `vec![x; n]` 等形式。

## 卫生（hygiene）

```rust
macro_rules! make_var {
    () => {
        let value = 42;
    };
}

fn main() {
    make_var!();
    // println!("{value}"); // 宏里的 value 不会污染外部作用域
}
```

宏内定义的变量默认不会与调用处的同名变量冲突，这叫卫生。它避免了很多 C 宏的经典事故，但也不是绝对：通过 `$crate`、显式传入标识符或 `paste` 类工具，仍可能产生命名交互。

## 宏不是函数：求值次数

```rust
macro_rules! twice {
    ($value:expr) => {
        $value + $value
    };
}

fn next() -> i32 {
    println!("called");
    1
}

fn main() {
    // 会打印两次 called
    println!("{}", twice!(next()));
}
```

宏按文本展开，参数会被求值多次；函数参数只求值一次。需要保证单次求值时，先在宏内绑定：

```rust
macro_rules! twice_once {
    ($value:expr) => {{
        let value = $value;
        value + value
    }};
}
```

## derive 与过程宏

`#[derive(Debug, Clone, PartialEq)]` 是 derive 宏，在编译期生成 impl。标准库自带常见 derive；第三方 crate 可以提供更多。

过程宏分三类：

- **derive**：给结构体/枚举生成 impl
- **属性宏**：改写被标注的项，如 `#[route]`
- **函数式宏**：`my_macro!(tokens)` 返回新 token

过程宏必须放在单独的 proc-macro crate：

```toml
[lib]
proc-macro = true
```

常见生态是 `syn` 解析 token、`quote` 生成 token。它们不是标准库，但几乎是过程宏的事实标准。

```rust
// 概念示例：真实代码需要 proc-macro crate
#[proc_macro_derive(Hello)]
pub fn hello(input: TokenStream) -> TokenStream {
    // 解析 input，生成 impl Hello for Type
    input
}
```

过程宏强大，但成本高：编译慢、调试难、错误定位差。能用一个普通函数或 trait 解决，就不要上过程宏。

## build.rs 与代码生成

`build.rs` 在编译前运行，适合：

- 生成绑定代码（FFI）
- 读取版本号、git commit
- 编译 C/汇编
- 生成协议常量

```rust
// build.rs
fn main() {
    println!("cargo:rerun-if-changed=build.rs");
    println!("cargo:rustc-env=APP_VERSION=0.1.0");
}
```

在代码里：

```rust
fn main() {
    println!("{}", env!("APP_VERSION"));
}
```

构建脚本是任意 Rust 程序，能访问网络和文件系统；依赖它之前，先想清楚可复现性和供应链风险。

## 什么时候不该用宏

- 普通函数能表达：用函数
- 泛型能表达：用泛型
- trait 能表达：用 trait
- 只是想少写几行：先写清楚，再考虑宏
- 宏的错误信息会明显变差：谨慎

宏适合消除**语法层**重复，例如：

- `vec!`、`println!`、`format!`
- 测试表、断言
- 生成 impl、FFI 绑定、协议常量
- DSL（查询、路由、解析器组合子）

## 工程笔记

- 先写展开后的目标代码，再写宏去生成它
- 用 `cargo expand` 看宏到底生成了什么
- 宏参数先绑定到局部变量，避免重复求值
- 对错误输入给出清晰的编译错误
- 过程宏只放在独立 crate，保持主 crate 干净

## 验证

1. 实现 `assert_all!`，接受多个 `(expr, expected)` 并逐个断言。
2. 给 `vec_of!` 增加 `vec_of![value; n]` 形式。
3. 写一个 derive 宏（可用 `syn`/`quote`）为结构体生成 `describe()`。
4. 用 `cargo expand` 比较宏展开前后的代码，解释每一行来源。

下一章：[Future、Pin 与执行器](/posts/amber-book/rust/advanced/async/)。
