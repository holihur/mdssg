---
title: 12｜精通路线
date: 2026-12-10
tags: [rust, 琥珀书]
description: 读标准库、设计 API、参与开源，把 Rust 变成长期能力。
---

> **本章产出**：读标准库、设计 API、参与开源，把 Rust 变成长期能力。

“精通”不是记住所有语法，而是遇到新问题时能快速建立模型、找到可靠资料、写出可维护的实现，并知道什么时候不该用某个工具。这一章给出一条可持续的路线。

从“会写”到“能设计”，可以按这条路径走：

```mermaid
flowchart LR
  A[读标准库] --> B[设计 API]
  B --> C[性能与并发]
  C --> D[开源与真实项目]
```

## 读标准库

标准库是最好的 Rust 教材：

```bash
rustup component add rust-src
rustdoc --edition 2021 --output target/doc \
  "$(rustc --print sysroot)/lib/rustlib/src/rust/library/core/src/lib.rs"
```

更常用的方式：

- `cargo doc --open` 查依赖和标准库文档
- 在 IDE 或编辑器中跳转到 `std` 源码
- 读 `Option`、`Result`、`Vec`、`HashMap`、`Iterator`、`Arc` 的实现
- 看标准库如何写文档、如何组织 trait、如何做 unsafe 封装

重点不是读懂每一行，而是观察 API 设计：

- 为什么 `get` 返回 `Option`，索引却会 panic？
- 为什么 `Iterator` 的方法都返回新迭代器？
- 为什么 `Rc` 和 `Arc` 分开？
- 为什么错误类型要实现 `Error`、`Display`、`From`？

## 设计 API 的原则

1. **让非法状态难以表示**：用枚举代替“多个 bool + 注释”。
2. **默认不可变，显式可变**：减少共享状态。
3. **参数用借用，返回用所有权**：调用方更自由。
4. **错误类型可匹配**：库 API 不要只返回 `String`。
5. **公开面越小越好**：能私有就私有，能 `pub(crate)` 就不 `pub`。
6. **文档写清楚 panic、错误和安全性**：`# Panics`、`# Errors`、`# Safety`。
7. **示例可编译**：文档测试是最好的契约。

```rust
/// 把字符串解析为端口号。
///
/// # Errors
///
/// 输入不是 0..=65535 的十进制整数时返回错误。
pub fn parse_port(input: &str) -> Result<u16, std::num::ParseIntError> {
    input.trim().parse()
}
```

## 错误与边界

- 库：显式错误枚举，保留结构化信息
- 应用：可以在入口层统一转换成用户可读消息
- 跨线程：错误类型要 `Send + Sync`（如果会跨线程传递）
- FFI：错误码或 out 参数，不要让 panic 穿过边界
- 日志：错误上下文在边界处补，不要每层都包一层字符串

## 性能方法论

1. 先写正确、清晰的版本
2. 用真实数据建立基准
3. 用 profiler 找热点，不靠猜
4. 一次只改一个变量
5. 用测试保证行为不变
6. 记录优化前后的数据

工具：

```bash
cargo build --release
cargo clippy -- -D warnings
cargo fmt -- --check
hyperfine './target/release/app'
perf record -g ./target/release/app
```

不要为了“可能更快”引入 unsafe 或复杂缓存。大多数性能问题来自算法、分配次数和 I/O，而不是少了某个内联。

## 并发与异步

- 先区分 CPU 密集和 I/O 密集
- CPU 密集：线程池 + 分块，避免过度同步
- I/O 密集：异步或事件驱动，减少阻塞线程
- 共享状态：优先消息传递；必须共享时用最小的锁范围
- 异步不等于更快；它解决的是等待很多 I/O 时的资源占用
- 不要在 async 代码里执行长时间阻塞操作

## 常见陷阱

| 陷阱 | 表现 | 对策 |
| --- | --- | --- |
| 到处 `clone` | 性能下降、语义模糊 | 先判断是否需要所有权 |
| `unwrap` 遍地 | 输入错误直接崩溃 | 用 `Result` 或 `expect` 加约束 |
| 过度泛型 | 签名难读、编译慢 | 先写具体版本，再抽象 |
| `Rc<RefCell>` 滥用 | 运行时 panic、借用混乱 | 重新设计数据所有权 |
| 锁内做 I/O | 吞吐下降、死锁 | 缩小临界区 |
| 忽略 `must_use` | 结果被丢弃 | 处理或显式 `let _ =` |
| 用 unsafe 绕过借用 | UB、难复现崩溃 | 先重构，后 unsafe |
| 只看教程不写测试 | 知识幻觉 | 每章练习 + 自己的项目 |

## 参与开源

- 从文档、测试、示例和小 bug 开始
- 先读 `CONTRIBUTING.md` 和 issue 讨论
- 提交前跑 `fmt`、`clippy`、`test`
- PR 描述写清楚动机、行为和测试
- 接受 review 时聚焦代码，不防御
- 维护者时间有限，问题描述越具体越好

## 30 天练习计划

| 周 | 目标 |
| --- | --- |
| 第 1 周 | 重写本系列 01–05 的示例，全部通过 `cargo clippy` |
| 第 2 周 | 用标准库写一个 CLI：读文件、解析、错误处理、测试 |
| 第 3 周 | 给 CLI 加并发或异步，做基准和性能对比 |
| 第 4 周 | 发布到 crates.io，补文档、CI、README 和示例 |

## 继续深入的方向

- 类型系统：泛型、trait 对象、关联类型、GAT
- 宏：`macro_rules!`、derive、过程宏
- 异步：`Future`、`Pin`、executor、取消安全
- 底层：内存布局、分配器、SIMD、FFI
- 工程：workspace、feature 设计、semver、CI/CD
- 领域：Web、嵌入式、CLI、数据库、编译器、游戏

## 琥珀书心法

- 遇到问题先写最小复现，不要在大项目里猜
- 读错误信息的第一行和第一个 `help`
- 能写测试就先写测试
- 能不用依赖就不用，用了要知道它维护什么不变量
- 每次优化都留下数据
- 每次抽象都先有两份具体实现
- 代码是写给人看的，顺便让编译器执行

到这里，Rust 的主干已经走完。接下来不是“学完”，而是持续用真实项目打磨：读源码、写库、做性能分析、参与社区。琥珀书不是慢，而是把基础打牢后走得更远。
