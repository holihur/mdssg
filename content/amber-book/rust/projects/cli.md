---
title: 项目 01｜日志统计 CLI
date: 2026-12-10
tags: [rust, 琥珀书]
description: 只用标准库写一个能进管道的 logstat：参数、stdin/stdout、错误码、集成测试和发布。
---

> **本章产出**：一个可发布的 CLI——能读文件或 stdin，能进管道，错误走 stderr，退出码可脚本判断。

命令行工具是练手最划算的项目：需求小、边界多、能真实演示。我们只用一个二进制、标准库，不引入 `clap`。

数据流和错误路径：

```mermaid
flowchart LR
  A[FILE / stdin] --> B[参数解析]
  B --> C[逐行统计]
  C --> D[排序输出]
  C --> E[错误路径]
  E --> F[stderr + 退出码]
```

## 规格

```text
logstat [--top N] [FILE]

输入：每行 "<LEVEL> <message>"，例如：
  INFO  server started
  ERROR db timeout
  ERROR db timeout

输出：
  levels:
    ERROR 2
    INFO  1
  top messages:
    ERROR db timeout (2)

失败：
  文件不存在        -> stderr + exit 1
  参数非法          -> stderr + exit 2
  空输入            -> 输出空统计 + exit 0
```

`--top` 默认 5，只影响 top messages；levels 全量输出。

## 参数解析

```rust
use std::path::PathBuf;

enum Source {
    Stdin,
    File(PathBuf),
}

struct Args {
    top: usize,
    source: Source,
}

fn parse_args(mut args: impl Iterator<Item = String>) -> Result<Args, String> {
    let mut top = 5;
    let mut source = Source::Stdin;

    while let Some(arg) = args.next() {
        match arg.as_str() {
            "--top" => {
                let value = args.next().ok_or("--top 缺少参数")?;
                top = value.parse().map_err(|_| "--top 必须是正整数")?;
                if top == 0 {
                    return Err("--top 必须大于 0".to_string());
                }
            }
            "-h" | "--help" => {
                println!("logstat [--top N] [FILE]");
                std::process::exit(0);
            }
            other if other.starts_with('-') => {
                return Err(format!("未知参数：{other}"));
            }
            path => {
                source = Source::File(PathBuf::from(path));
            }
        }
    }

    Ok(Args { top, source })
}
```

解析原则：

- 参数错误返回 `Err`，由 `main` 统一打印并退出 2
- 帮助直接退出 0
- 不认识的 `-x` 明确报错，不要静默忽略
- 文件路径只接受一个，重复传入应报错（练习里补）

## 输入与统计

```rust
use std::collections::HashMap;
use std::fs::File;
use std::io::{self, BufRead, BufReader};

fn lines(source: &Source) -> io::Result<Box<dyn BufRead>> {
    match source {
        Source::Stdin => Ok(Box::new(BufReader::new(io::stdin()))),
        Source::File(path) => {
            let file = File::open(path)?;
            Ok(Box::new(BufReader::new(file)))
        }
    }
}

fn count(reader: Box<dyn BufRead>) -> io::Result<(HashMap<String, usize>, HashMap<String, usize>)> {
    let mut levels = HashMap::new();
    let mut messages = HashMap::new();

    for line in reader.lines() {
        let line = line?;
        let line = line.trim();
        if line.is_empty() {
            continue;
        }
        let (level, message) = match line.split_once(' ') {
            Some((level, message)) => (level, message.trim()),
            None => ("UNKNOWN", line),
        };
        *levels.entry(level.to_string()).or_insert(0) += 1;
        *messages
            .entry(format!("{level} {message}"))
            .or_insert(0) += 1;
    }

    Ok((levels, messages))
}
```

注意：

- `BufReader` 逐行读取，不把整个文件读进内存
- `split_once` 只按第一个空格切分，消息里可以继续有空格
- 空行跳过
- 没有空格的行归为 `UNKNOWN`，而不是丢弃

## 输出与排序

```rust
fn print_levels(levels: &HashMap<String, usize>) {
    println!("levels:");
    let mut items: Vec<_> = levels.iter().collect();
    items.sort_by(|a, b| b.1.cmp(a.1).then_with(|| a.0.cmp(b.0)));
    for (level, count) in items {
        println!("  {level:<5} {count}");
    }
}

fn print_top(messages: &HashMap<String, usize>, top: usize) {
    println!("top messages:");
    let mut items: Vec<_> = messages.iter().collect();
    items.sort_by(|a, b| b.1.cmp(a.1).then_with(|| a.0.cmp(b.0)));
    for (message, count) in items.into_iter().take(top) {
        println!("  {message} ({count})");
    }
}
```

排序必须**稳定且确定**：次数降序，次数相同按文本升序。否则每次输出顺序不同，测试会闪。

## main 与退出码

```rust
fn run() -> Result<(), Box<dyn std::error::Error>> {
    let args = parse_args(std::env::args().skip(1))?;
    let reader = lines(&args.source)?;
    let (levels, messages) = count(reader)?;
    print_levels(&levels);
    print_top(&messages, args.top);
    Ok(())
}

fn main() {
    if let Err(err) = run() {
        eprintln!("logstat: {err}");
        std::process::exit(1);
    }
}
```

更细的退出码可以区分参数错误（2）和运行时错误（1）：

```rust
fn main() {
    match run() {
        Ok(()) => {}
        Err(err) => {
            eprintln!("logstat: {err}");
            let code = if err.to_string().contains("参数") { 2 } else { 1 };
            std::process::exit(code);
        }
    }
}
```

不要用字符串判断错误类型；正式版应定义 `AppError` 枚举。

## 集成测试

`tests/cli.rs`：

```rust
use std::io::Write;
use std::process::{Command, Stdio};

#[test]
fn counts_stdin() {
    let mut child = Command::new(env!("CARGO_BIN_EXE_logstat"))
        .arg("--top")
        .arg("1")
        .stdin(Stdio::piped())
        .stdout(Stdio::piped())
        .spawn()
        .unwrap();

    child
        .stdin
        .take()
        .unwrap()
        .write_all(b"INFO hello\nERROR bad\nERROR bad\n")
        .unwrap();

    let output = child.wait_with_output().unwrap();
    assert!(output.status.success());
    let text = String::from_utf8(output.stdout).unwrap();
    assert!(text.contains("ERROR 2"));
    assert!(text.contains("ERROR bad (2)"));
}

#[test]
fn missing_file_fails() {
    let output = Command::new(env!("CARGO_BIN_EXE_logstat"))
        .arg("/no/such/file")
        .output()
        .unwrap();
    assert!(!output.status.success());
    assert!(String::from_utf8(output.stderr).unwrap().contains("logstat"));
}
```

`CARGO_BIN_EXE_<name>` 是 Cargo 提供的二进制路径，不需要第三方测试库。

## 发布

```bash
cargo fmt --check
cargo clippy -- -D warnings
cargo test
cargo build --release
./target/release/logstat --help
printf 'INFO a\nERROR b\n' | ./target/release/logstat --top 1
```

一个 CLI 的完成标准：

- `--help` 能看
- 管道能用
- 错误进 stderr
- 退出码可判断
- README 有一行示例
- release 二进制能跑

## 工程笔记

- 参数解析先手写，理解 `clap` 帮你做了什么
- 输出顺序必须确定，否则测试和 diff 都会抖
- 错误信息包含“哪个参数/哪个文件”
- 不要把正常数据打到 stderr
- 管道场景下，stdout 只放结果

## 验证

1. 支持多个文件，按文件名分组统计。
2. 增加 `--json` 输出，保持退出码不变。
3. 增加 `--min-level ERROR` 过滤。
4. 写一个 1GB 日志的流式测试（可用生成器），确认内存不随文件增长。

下一章：[项目 02：追加式键值存储](/posts/amber-book/rust/projects/storage/)。
