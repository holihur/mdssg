---
title: 08｜模块、测试与工程结构
date: 2026-12-10
tags: [rust, 琥珀书]
description: 把单文件拆成可测试的 crate，让 cargo test 成为你的安全网。
---

> **本章产出**：把单文件拆成可测试的 crate，让 cargo test 成为你的安全网。

单文件程序适合学习，真实项目需要边界。Rust 用模块组织代码，用 crate 划分编译单元，用测试保证重构安全。

一个可测试的 crate 通常长这样：

```mermaid
flowchart TD
  M[src/main.rs] --> L[src/lib.rs]
  L --> A[src/math.rs]
  L --> U[公开 API]
  T[tests/integration.rs] --> U
  D[文档测试] --> U
```

## 从 main.rs 到 lib.rs

一个既能被测试、又能被其他 crate 使用的项目通常同时有 `src/lib.rs` 和 `src/main.rs`：

```text
my-app/
├── Cargo.toml
├── src/
│   ├── lib.rs
│   ├── math.rs
│   └── main.rs
└── tests/
    └── integration.rs
```

`src/lib.rs` 定义库，`src/main.rs` 定义二进制入口。二进制可以调用库，测试主要针对库。

`Cargo.toml`：

```toml
[package]
name = "my-app"
version = "0.1.0"
edition = "2021"

[dependencies]
```

## 模块与可见性

`src/lib.rs`：

```rust
pub mod math;

pub fn version() -> &'static str {
    "0.1.0"
}
```

`src/math.rs`：

```rust
pub fn add(a: i64, b: i64) -> i64 {
    a + b
}

pub(crate) fn double(n: i64) -> i64 {
    n * 2
}

fn helper() -> i64 {
    1
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn adds_numbers() {
        assert_eq!(add(2, 3), 5);
    }

    #[test]
    fn doubles_numbers() {
        assert_eq!(double(4), 8);
    }

    #[test]
    fn helper_is_private() {
        assert_eq!(helper(), 1);
    }
}
```

- 默认私有，`pub` 对外公开
- `pub(crate)` 只在当前 crate 内可见
- 子模块可以用 `super::` 访问父模块
- `use` 只引入路径，不改变可见性

模块也可以内联：

```rust
mod text {
    pub fn trim(input: &str) -> &str {
        input.trim()
    }
}

fn main() {
    println!("{}", text::trim("  hi  "));
}
```

## 单元测试

单元测试和被测代码放在同一个文件，使用 `#[cfg(test)]`，不会进入发布构建。

```rust
pub fn parse_port(input: &str) -> Result<u16, String> {
    input
        .trim()
        .parse()
        .map_err(|_| format!("非法端口：{input}"))
}

#[cfg(test)]
mod tests {
    use super::parse_port;

    #[test]
    fn accepts_valid_port() {
        assert_eq!(parse_port("8080"), Ok(8080));
    }

    #[test]
    fn rejects_text() {
        assert!(parse_port("abc").is_err());
    }

    #[test]
    #[should_panic]
    fn panic_example() {
        panic!("这个测试期望 panic");
    }
}
```

测试函数用 `#[test]`，断言用 `assert!`、`assert_eq!`、`assert_ne!`。测试之间相互独立，默认并行执行。

## 集成测试

`tests/integration.rs`：

```rust
use my_app::math;

#[test]
fn integration_add() {
    assert_eq!(math::add(10, 20), 30);
}
```

集成测试只能使用 crate 的公开 API，因此它同时验证了可见性边界。

## 文档测试

文档注释里的代码会被 `cargo test` 编译和运行：

```rust
/// 把两个整数相加。
///
/// # Examples
///
/// ```
/// use my_app::math::add;
/// assert_eq!(add(2, 3), 5);
/// ```
pub fn add(a: i64, b: i64) -> i64 {
    a + b
}
```

这让示例不会过时。复杂示例可以用 `no_run`、`ignore` 或 `should_panic` 标注。

## 二分入口

`src/main.rs`：

```rust
fn main() {
    let result = my_app::math::add(2, 3);
    println!("{result}");
}
```

运行：

```bash
cargo run
cargo test
cargo test --doc
cargo doc --open
```

## 拆分原则

- 一个模块只做一件事，公开 API 尽量少
- 数据结构放在定义它的模块附近，避免“工具模块”堆积
- 错误类型定义在业务边界，底层错误转换成领域错误
- 需要被外部使用的类型才 `pub`，其余保持私有
- 先写测试再重构，尤其是移动模块和改签名时

## workspace

多个 crate 共享依赖和构建缓存时使用 workspace：

```toml
[workspace]
members = ["app", "core", "cli"]
resolver = "2"
```

每个成员有自己的 `Cargo.toml`，根目录统一管理 `Cargo.lock` 和构建产物。

## Cargo features

可选功能用 features 控制：

```toml
[features]
default = []
json = ["dep:serde_json"]

[dependencies]
serde_json = { version = "1", optional = true }
```

```rust
#[cfg(feature = "json")]
pub fn to_json() -> String {
    "{}".to_string()
}
```

功能应该可加不可减，避免默认开启过多依赖。

## 工程笔记

- 每写一个 `pub` 都想一下：这是长期承诺吗？
- 测试命名描述行为，不要写 `test1`、`test2`
- 失败时先看是单元测试还是集成测试失败，边界不同
- 文档示例能编译，是最便宜的回归测试
- 不要过早拆 workspace；单 crate 能说清楚就先单 crate

## 验证

> 先自己写，再让 AI 对答案。能独立复现，才算完成。

1. 把前几章的计算器拆成 `lib.rs` + `main.rs`，为库写单元测试。
2. 给一个公开函数补文档注释和文档测试。
3. 创建 `tests/` 集成测试，只通过公开 API 验证行为。
4. 为一个可选功能设计 feature，并验证 `--no-default-features` 构建。

下一章：[智能指针与并发](/posts/amber-book/rust/pointers/)。
