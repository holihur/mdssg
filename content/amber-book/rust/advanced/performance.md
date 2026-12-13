---
title: 进阶 06｜性能工程与测量
date: 2026-12-10
tags: [rust, 琥珀书]
description: 用基准、profiler 和分配分析找到真实瓶颈，而不是凭直觉优化。
---

> **本章产出**：能建立可复现的基准，读懂 profile，判断瓶颈在 CPU、内存、分配还是 I/O，并用数据验证优化。

性能优化最大的敌人不是编译器，是**猜测**。没有测量，你只是在用复杂度换心理安慰。

```mermaid
flowchart LR
  A[基线] --> B[Profile]
  B --> C[定位热点]
  C --> D[最小改动]
  D --> E[回归测试]
  E --> F[对比数据]
  F --> B
```

## 先建立基线

```rust
use std::hint::black_box;
use std::time::Instant;

fn sum_loop(values: &[u64]) -> u64 {
    let mut total = 0;
    for value in values {
        total += *value;
    }
    total
}

fn sum_iter(values: &[u64]) -> u64 {
    values.iter().sum()
}

fn main() {
    let data: Vec<u64> = (0..1_000_000).collect();

    let start = Instant::now();
    let a = sum_loop(black_box(&data));
    let t1 = start.elapsed();

    let start = Instant::now();
    let b = sum_iter(black_box(&data));
    let t2 = start.elapsed();

    assert_eq!(a, b);
    println!("loop: {t1:?}, iter: {t2:?}");
}
```

要点：

- **release 模式**：`cargo run --release`
- **多次运行**：取最小值/中位数，避免预热和调度噪声
- **`black_box`**：防止编译器把计算优化掉
- **真实数据规模**：小数据可能全在 L1，看不到问题
- **固定环境**：CPU 频率、后台进程、NUMA、容器限制

微基准用 `criterion` 更稳；标准库 `Instant` 适合快速对比。

## Profile，而不是猜

常用工具：

```bash
cargo build --release
perf record -g ./target/release/app
perf report
```

```bash
cargo install flamegraph
cargo flamegraph --bin app
```

```bash
valgrind --tool=callgrind ./target/release/app
```

```bash
heaptrack ./target/release/app
```

Rust 生态还有：

- `dhat`：堆分配分析
- `pprof`：CPU profile
- `iai-callgrind`：指令级基准
- `cargo-bloat`：二进制体积
- `cargo-asm`：查看生成的汇编

先看热点函数，再看调用栈，不要一上来就改代码。

## 分配是常见瓶颈

```rust
fn main() {
    let mut values = Vec::new();
    for i in 0..1_000_000 {
        values.push(i);
    }
    println!("{}", values.len());
}
```

改成：

```rust
fn main() {
    let mut values = Vec::with_capacity(1_000_000);
    for i in 0..1_000_000 {
        values.push(i);
    }
    println!("{}", values.len());
}
```

其他减少分配的手段：

- 复用缓冲区（`clear` 而不是新建）
- 用 `&str`/切片代替 `String`/`Vec`
- `collect` 前估算容量（`size_hint`）
- 避免不必要的 `clone`
- 用 `SmallVec`/`ArrayVec`（第三方）处理小集合

分配不一定慢，但分配器争用和缓存失效常常是大头。

## 缓存与数据布局

CPU 访问内存按缓存行（通常 64 字节）。两种常见问题：

- **伪共享**：多个线程写同一缓存行的不同变量
- **指针追逐**：链表/树导致缓存未命中

```rust
struct SoA {
    xs: Vec<f64>,
    ys: Vec<f64>,
}

struct AoS {
    points: Vec<(f64, f64)>,
}
```

如果只遍历 `xs`，SoA 往往更快；如果总是一起访问，AoS 可能更好。用基准说话。

## 边界检查与内联

Rust 的索引会做边界检查。很多情况下编译器能消除：

```rust
fn sum(values: &[i32]) -> i32 {
    let mut total = 0;
    for value in values {
        total += *value;
    }
    total
}
```

迭代器版本通常能消除检查；手写 `values[i]` 在复杂控制流中可能保留检查。不要为了“省检查”滥用 `get_unchecked`；先用 `cargo asm` 确认检查真的还在。

内联与 LTO：

```toml
[profile.release]
lto = "thin"
codegen-units = 1
panic = "abort"
```

这些选项会改变编译时间、二进制体积和调试体验。逐个开启并测量。

## SIMD 与并行

- 标准库的 `std::simd` 仍在演进；稳定版可用自动向量化
- 手动 SIMD 用 `std::arch`（x86/ARM intrinsics），需要 `unsafe` 和目标特性
- 并行用 `rayon`（数据并行）或线程池；注意负载均衡和同步开销
- I/O 并行用 async；CPU 并行用线程

不要为了 SIMD 牺牲可读性，除非 profile 证明它是热点。

## 优化 checklist

```text
[ ] release 模式测量
[ ] 多次运行取中位数/最小值
[ ] 真实数据规模
[ ] Profile 找到热点
[ ] 一次只改一个变量
[ ] 保留回归测试
[ ] 记录优化前后数据
[ ] 检查二进制体积和编译时间
```

## 工程笔记

- 先问“这段代码需要多快”，再问“怎么更快”
- 优化算法和数据结构，通常比微优化收益大
- 分配、缓存、锁争用 > 指令级优化
- 不在热点上的 `unsafe` 优化是负收益
- 每次优化都留下基准和数据，否则下次会重新猜

## 验证

1. 用 `Instant` 和 `black_box` 比较 `Vec::with_capacity` 与默认扩容。
2. 用 `perf` 或 `flamegraph` 找出一个程序的 top 3 热点。
3. 把一个 AoS 结构改成 SoA，测量遍历性能。
4. 用 `cargo asm` 检查一个索引循环是否仍有边界检查。

下一章：[生态、工程与领域地图](/posts/amber-book/rust/advanced/ecosystem/)。
