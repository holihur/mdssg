---
title: 进阶 05｜内存布局、别名与 unsafe
date: 2026-12-10
tags: [rust, 琥珀书]
description: 看懂 repr、size/align、MaybeUninit、别名规则和 FFI 边界，用 Miri 验证 unsafe。
---

> **本章产出**：能说清一个结构体在内存里的布局，知道 `unsafe` 真正要守的规则，并能用 Miri 抓住未定义行为。

`unsafe` 不是“关掉检查”，而是**你向编译器承诺一些它无法验证的事情**。承诺一旦不成立，程序就是未定义行为（UB），后果可能延迟、随机、难以复现。

```mermaid
flowchart LR
  S[安全 API] --> I[不变量]
  I --> U[unsafe 实现]
  U --> L[布局 / 别名 / 初始化]
  L --> M[Miri / 测试]
  M --> S
```

## 布局：size 与 align

```rust
use std::mem::{align_of, size_of};

#[repr(C)]
struct Pair {
    a: u8,
    b: u32,
}

fn main() {
    println!("size={} align={}", size_of::<Pair>(), align_of::<Pair>());
}
```

`repr(Rust)` 允许编译器重排字段、利用 niche 优化；`repr(C)` 保证字段顺序和 C ABI 布局，用于 FFI 和序列化。

```rust
#[repr(C)]
struct Header {
    magic: u32,
    version: u16,
}

#[repr(align(64))]
struct CacheLine([u8; 64]);
```

- `size_of` 包含填充
- `align_of` 是地址必须满足的对齐
- `repr(align(N))` 强制更大对齐，常见于避免伪共享
- 枚举的布局不保证是“tag + payload”，除非 `repr(C)`/`repr(u8)`

## MaybeUninit：延迟初始化

```rust
use std::mem::MaybeUninit;

fn main() {
    let mut slot: MaybeUninit<u32> = MaybeUninit::uninit();
    slot.write(42);
    let value = unsafe { slot.assume_init() };
    println!("{value}");
}
```

`MaybeUninit<T>` 表示“可能还没初始化”。读取未初始化的值是 UB，即使类型是整数。`assume_init` 必须在你确定已经写入后调用。

常见场景：

- 手动管理数组初始化
- FFI 输出参数
- 实现 `Vec` 这类容器
- 避免不必要的 `Default`

## 别名规则

Rust 的引用规则比“不能同时读写”更严格：

- `&T` 存在期间，数据不能被修改（除非在 `UnsafeCell` 内）
- `&mut T` 是独占的
- 引用必须始终有效、对齐、指向合法对象
- 不能通过裸指针制造悬空引用

这些规则在 Stacked Borrows / Tree Borrows 模型下被形式化。你不需要背模型，但要知道：

```rust
fn bad(values: &mut Vec<i32>) -> &i32 {
    let first = &values[0] as *const i32;
    values.push(1); // 可能重新分配
    unsafe { &*first } // UB：first 可能悬空
}
```

即使这段代码“有时能跑”，它也是未定义行为。Miri 会抓住它。

## 用 Miri 验证

```bash
rustup component add miri
cargo +nightly miri test
```

Miri 是解释器，慢，但能发现：

- 悬垂指针
- 越界访问
- 未初始化读取
- 别名违规
- 部分 FFI 问题

把 `unsafe` 测试放进 Miri 跑，是性价比最高的安全网。

## Vec 的内部结构

```text
Vec<T> = (ptr, len, cap)
          |    |    |
          |    |    +-- 已分配容量
          |    +------- 已初始化元素数
          +------------ 堆缓冲区
```

`push` 在 `len == cap` 时重新分配；扩容通常按倍数增长，摊还 O(1)。`set_len` 是 unsafe，因为它改变“有多少元素已初始化”的承诺。

手写容器时，最难的通常不是分配，而是：

- 部分初始化时 drop 哪些元素
- panic 安全（中途 panic 不能双重释放）
- 零大小类型的特殊处理
- 容量与长度的不变量

## transmute 与 union

`std::mem::transmute` 可以按位重新解释类型，但它要求源和目标大小相同，且结果必须是合法值。

```rust
fn main() {
    let value: u32 = 0x3f80_0000;
    let float: f32 = unsafe { std::mem::transmute(value) };
    println!("{float}");
}
```

风险：

- 目标类型可能不接受这些位模式（例如 `bool`、引用、枚举）
- 字节序、对齐、padding
- 生命周期被悄悄延长

能不用就不用。需要位级转换时，优先用 `to_bits`/`from_bits`、`from_ne_bytes` 或显式解析。

## FFI 边界

```rust
#[repr(C)]
struct Point {
    x: f64,
    y: f64,
}

extern "C" {
    fn distance(a: *const Point, b: *const Point) -> f64;
}
```

FFI 检查清单：

- 结构体 `repr(C)`
- 字符串以 NUL 结尾或用 (ptr, len)
- 明确谁分配、谁释放
- 指针可能为空
- 整数宽度和符号一致
- panic 不能跨边界
- 回调的生命周期和线程约束

Rust 的 `Vec`/`String` 不能直接传给 C；它们的布局不是 C ABI。

## unsafe 的安全文档

```rust
/// # Safety
///
/// `ptr` 必须指向至少 `len` 个已初始化、对齐的 `u8`，
/// 且在返回的切片使用期间保持有效。
unsafe fn as_bytes<'a>(ptr: *const u8, len: usize) -> &'a [u8] {
    std::slice::from_raw_parts(ptr, len)
}
```

每个 `unsafe fn` 都应该写清楚调用者必须保证什么。封装 unsafe 的公共 API 应该提供安全抽象，让不变量留在内部。

## 工程笔记

- 先写安全版本，再用 `unsafe` 优化
- 每个 unsafe 块旁边写“为什么这里安全”
- 不确定就用 Miri
- 不要在 `unsafe` 里做“应该没问题”的假设
- 读标准库的 `Vec`、`Arc`、`HashMap` 源码，看它如何维护不变量

## 验证

1. 用 `MaybeUninit` 实现一个固定容量数组，支持逐个写入并安全 drop。
2. 给一段 `unsafe` 代码写 `# Safety` 文档，并用 Miri 验证。
3. 用 `repr(C)` 定义结构体，写一个 C 函数声明并在 Rust 中调用（或模拟）。
4. 解释为什么 `transmute::<u32, bool>` 是危险的，并给出安全替代。

下一章：[性能工程与测量](/posts/amber-book/rust/advanced/performance/)。
