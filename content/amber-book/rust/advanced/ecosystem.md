---
title: 进阶 07｜生态、工程与领域地图
date: 2026-12-10
tags: [rust, 琥珀书]
description: workspace、features、semver、发布与依赖选择，以及 CLI、Web、异步、嵌入式、WASM 等领域地图。
---

> **本章产出**：能给一个项目选对 crate、设计 feature 和 semver，知道 Rust 在主要领域里长什么样。

语言能力决定你能写什么，生态决定你**多久能交付、能维护多久**。这一章不推荐“唯一正确”的库，而是给你一张地图和选择标准。

```mermaid
mindmap
  root((Rust 生态))
    CLI
      clap
      cargo
    Web
      axum
      tower
    Async
      tokio
      futures
    Data
      serde
      sqlx
    Systems
      no_std
      embassy
    WASM
      wasm-bindgen
      wasmtime
    Performance
      criterion
      perf
    Quality
      proptest
      insta
```

## workspace：多 crate 项目

```toml
[workspace]
members = ["app", "core", "cli"]
resolver = "2"

[workspace.package]
version = "0.1.0"
edition = "2021"
license = "MIT OR Apache-2.0"
```

成员 crate 共享 `Cargo.lock`、构建缓存和依赖版本：

```toml
[package]
name = "core"
version.workspace = true
edition.workspace = true
```

适合拆 workspace 的信号：

- 库和二进制需要独立发布
- 编译时间明显过长
- 不同 crate 需要不同的 feature/依赖边界
- 团队需要清晰的所有权边界

不要为了“看起来专业”过早拆 workspace；单 crate 能说清楚就先单 crate。

## features：可选能力

```toml
[features]
default = ["std"]
std = []
serde = ["dep:serde"]

[dependencies]
serde = { version = "1", optional = true, features = ["derive"] }
```

规则：

- feature 应该**可加不可减**，任意组合都应能编译
- 默认 feature 尽量少，减少下游负担
- 用 `dep:` 语法避免隐式 feature
- 用 `cargo hack --feature-powerset` 检查组合
- 文档里写清楚每个 feature 的作用

## semver 与 API 设计

Rust 的 semver 比表面严格：

- 增加 public item 通常是 minor
- 给枚举加变体是 **breaking**（下游 match 可能不穷尽）
- 给结构体加 public 字段是 breaking（下游可能用结构体字面量）
- 给 trait 加必需方法是 breaking
- 改变错误类型是 breaking

降低破坏性的方法：

- `#[non_exhaustive]` 给枚举/结构体留扩展空间
- 错误类型用 `#[non_exhaustive]` 或私有字段
- trait 新方法给默认实现
- 用 sealed trait 控制实现范围
- 发布前跑 `cargo semver-checks`

## 依赖选择

引入 crate 前问：

- 维护状态：最近提交、issue 响应、发布频率
- 许可证：是否兼容你的分发方式
- MSRV：是否高于你的最低 Rust 版本
- 依赖树：是否拖入大量传递依赖
- 安全：`cargo audit`、`cargo deny`
- 体积/性能：是否值得
- 可替代性：标准库能否解决

```bash
cargo tree
cargo tree -d
cargo audit
cargo deny check
```

## 发布 crate

```bash
cargo fmt --check
cargo clippy -- -D warnings
cargo test --all-features
cargo doc --no-deps
cargo package --list
cargo publish --dry-run
```

发布前：

- README、LICENSE、CHANGELOG
- 文档注释和可运行示例
- CI 覆盖 Linux/macOS/Windows
- MSRV 测试
- `#![deny(missing_docs)]`（库）
- 版本号符合 semver

## 领域地图

| 领域 | 常见入口 | 说明 |
| --- | --- | --- |
| CLI | `clap`、`cargo` 生态 | 参数解析、子命令、补全、打包 |
| Web/API | `axum`、`actix-web`、`tower` | 路由、中间件、JSON、认证 |
| 异步运行时 | `tokio`、`async-std`、`smol` | 任务、I/O、定时器、channel |
| 序列化 | `serde`、`bincode`、`rkyv` | JSON/YAML/二进制、零拷贝 |
| 数据库 | `sqlx`、`diesel`、`sea-orm` | 编译期 SQL 检查、ORM、迁移 |
| 嵌入式 | `embedded-hal`、`embassy`、`no_std` | HAL、异步嵌入式、内存受限 |
| WASM | `wasm-bindgen`、`wasmtime` | 浏览器、插件、沙箱运行时 |
| 游戏/图形 | `bevy`、`wgpu` | ECS、渲染、跨平台 GPU |
| 解析/编译 | `chumsky`、`nom`、`cranelift` | 解析器组合子、代码生成 |
| 网络 | `hyper`、`quinn`、`tonic` | HTTP、QUIC、gRPC |
| 可观测性 | `tracing`、`opentelemetry` | 结构化日志、指标、追踪 |
| 测试 | `proptest`、`insta`、`criterion` | 属性测试、快照、基准 |

这些是入口，不是唯一答案。选型时回到需求：延迟、吞吐、内存、平台、团队熟悉度、维护成本。

## 读源码路线

1. `std::vec::Vec`：容量、扩容、drop、panic 安全
2. `std::collections::HashMap`：hash、探测、迭代器
3. `std::sync::Arc`：引用计数、内存序、弱引用
4. `std::sync::mpsc`：channel 的所有权与关闭
5. `tokio` 的 `Runtime`/`task`：调度与唤醒
6. 一个你常用的 crate：从 `lib.rs` 的公开 API 开始

读源码的方法：

- 先看公开 API 和文档示例
- 再看类型定义和不变量
- 最后看实现和 unsafe
- 用测试和 `cargo expand` 验证理解

## 工程笔记

- 选库先看维护状态和依赖树，不要只看 star
- feature 组合要测试，不要只测默认
- API 一旦公开就是承诺；用 `non_exhaustive` 留后路
- 领域地图用来缩小范围，不替代需求分析
- 读源码从公开 API 开始，不要一上来啃 unsafe

## 验证

1. 把一个单 crate 项目拆成 workspace，保持测试和发布流程可用。
2. 为库设计两个 feature，确保任意组合都能编译。
3. 用 `cargo semver-checks` 检查一次 breaking change。
4. 从领域地图里选一个方向，读一个代表性 crate 的 `lib.rs` 并写摘要。

---

到这里，基础给你手感，原理给你判断。接下来不是“学完”，而是选一个真实项目，把地图走一遍。
