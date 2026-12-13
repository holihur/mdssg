---
title: 06｜错误处理
date: 2026-12-10
tags: [rust, 琥珀书]
description: 分清 panic 和 Result，设计能 match 的错误，让 ? 帮你守住主线。
---

> **本章产出**：分清 panic 和 Result，设计能 match 的错误，让 ? 帮你保持主线。

Rust 把错误分成两类：程序无法继续时 `panic!`，可恢复的失败返回 `Result`。库代码应尽量返回错误，把“要不要崩溃”的决定留给调用方。

错误在程序里的路径通常是这样的：

```mermaid
flowchart LR
  A[操作] --> B{可能失败?}
  B -->|否| C[返回值 T]
  B -->|是| D[Result T E]
  D --> E[? 向上传播]
  E --> F[入口统一处理]
```

## Option 与 Result

```rust
fn find_user(id: u32) -> Option<&'static str> {
    match id {
        1 => Some("小明"),
        2 => Some("小红"),
        _ => None,
    }
}

fn divide(a: i64, b: i64) -> Result<i64, String> {
    if b == 0 {
        Err("除数不能为零".to_string())
    } else {
        Ok(a / b)
    }
}

fn main() {
    if let Some(name) = find_user(1) {
        println!("{name}");
    }

    match divide(10, 2) {
        Ok(value) => println!("{value}"),
        Err(message) => println!("错误：{message}"),
    }

    let value = divide(10, 0).unwrap_or(0);
    println!("{value}");
}
```

- `Option<T>`：有值或没有值，没有“错误原因”
- `Result<T, E>`：成功值或错误值
- `unwrap` 在 `None`/`Err` 时 panic，只适合原型或确实不可能失败的地方
- `expect` 比 `unwrap` 多一条上下文，生产代码也要谨慎使用

## ? 运算符

`?` 在遇到 `Err` 时提前返回，在 `Ok` 时取出值：

```rust
fn parse_pair(input: &str) -> Result<(i32, i32), String> {
    let (left, right) = input.split_once(',').ok_or("缺少逗号")?;
    let left = left.trim().parse::<i32>().map_err(|e| e.to_string())?;
    let right = right.trim().parse::<i32>().map_err(|e| e.to_string())?;
    Ok((left, right))
}

fn main() {
    println!("{:?}", parse_pair("1,2"));
    println!("{:?}", parse_pair("a,b"));
}
```

上面用 `String` 是为了演示方便；真实项目应使用自定义错误类型。`?` 会自动调用 `From` 把底层错误转换成函数返回的错误类型。

## 自定义错误

```rust
use std::fmt;

#[derive(Debug)]
enum ConfigError {
    Missing(&'static str),
    Invalid {
        key: &'static str,
        value: String,
    },
}

impl fmt::Display for ConfigError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            ConfigError::Missing(key) => write!(f, "缺少配置项：{key}"),
            ConfigError::Invalid { key, value } => {
                write!(f, "配置项 {key} 的值不合法：{value}")
            }
        }
    }
}

impl std::error::Error for ConfigError {}

fn parse_port(value: Option<&str>) -> Result<u16, ConfigError> {
    let raw = value.ok_or(ConfigError::Missing("port"))?;
    raw.parse::<u16>().map_err(|_| ConfigError::Invalid {
        key: "port",
        value: raw.to_string(),
    })
}

fn main() {
    println!("{:?}", parse_port(Some("8080")));
    println!("{}", parse_port(Some("abc")).unwrap_err());
    println!("{}", parse_port(None).unwrap_err());
}
```

好的错误类型应该：

- 能用 `match` 区分不同失败原因
- 实现 `Display`，给出人能读的消息
- 实现 `std::error::Error`，方便与生态中的错误互操作
- 不泄露内部实现细节

## 错误转换

```rust
use std::io;
use std::num::ParseIntError;

#[derive(Debug)]
enum AppError {
    Io(io::Error),
    Parse(ParseIntError),
}

impl From<io::Error> for AppError {
    fn from(value: io::Error) -> Self {
        AppError::Io(value)
    }
}

impl From<ParseIntError> for AppError {
    fn from(value: ParseIntError) -> Self {
        AppError::Parse(value)
    }
}

fn load_number(path: &str) -> Result<i32, AppError> {
    let text = std::fs::read_to_string(path)?;
    let number = text.trim().parse()?;
    Ok(number)
}

fn main() {
    match load_number("number.txt") {
        Ok(n) => println!("{n}"),
        Err(err) => println!("{err:?}"),
    }
}
```

为错误枚举实现 `From` 后，`?` 就能自动转换。错误链上的每一层都可以决定是继续向上传递，还是在这里处理。

## Box<dyn Error>

写脚本或简单工具时，可以用 trait object 省去错误枚举：

```rust
use std::error::Error;

fn run() -> Result<(), Box<dyn Error>> {
    let text = std::fs::read_to_string("Cargo.toml")?;
    let lines = text.lines().count();
    println!("{lines} 行");
    Ok(())
}

fn main() {
    if let Err(err) = run() {
        eprintln!("失败：{err}");
    }
}
```

优点是简单，缺点是无法在上层精确 `match` 错误类型。库 API 更适合显式错误枚举。

## panic 的边界

```rust
fn checked_age(age: i32) -> u8 {
    assert!(age >= 0, "年龄不能为负");
    u8::try_from(age).expect("年龄超出范围")
}

fn main() {
    println!("{}", checked_age(18));
}
```

- `panic!`、`assert!`、`unwrap`、数组越界、整数溢出（调试构建）都会触发 panic
- 库函数不应因为用户输入而 panic，除非文档明确说明
- 测试里可以放心用 `assert_eq!` 和 `unwrap`
- 服务端程序可以在最外层捕获 panic，但不能把它当成常规错误处理

## 错误处理的分层

```text
底层函数：返回具体错误（io::Error、ParseIntError）
业务层：转换成领域错误（ConfigError、AppError）
入口层：打印、退出码、重试或回滚
```

不要在每一层都 `map_err` 成字符串；字符串会丢失结构，无法程序化处理。

## 工程笔记

- 看到 `unwrap` 先问：这里真的不会失败吗？失败时进程应该退出吗？
- `?` 让正常路径保持线性，失败路径集中在 `Result`
- 错误消息包含上下文：哪个文件、哪个键、哪个值
- 用 `eprintln!` 输出错误，标准输出留给正常数据
- 为错误类型写测试，尤其是 `Display` 文案和 `From` 转换

## 验证

> 先自己写，再让 AI 对答案。能独立复现，才算完成。

1. 为 `parse_pair` 定义 `PairError`，区分“缺少逗号”“左值非法”“右值非法”。
2. 写 `fn read_config(path: &str) -> Result<Config, ConfigError>`，处理文件不存在、格式错误和缺少字段。
3. 把一个使用 `unwrap` 的小程序改成返回 `Result`，在 `main` 中统一打印错误。
4. 为错误类型加上 `source()`，保留底层错误链。

下一章：[集合与迭代器](/posts/amber-book/rust/iterators/)。
