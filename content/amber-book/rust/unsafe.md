---
title: 10｜unsafe、FFI 与性能
date: 2026-12-10
tags: [rust, 琥珀书]
description: 划出 unsafe 的安全边界，用基准而不是直觉做优化。
---

> **本章产出**：划出 unsafe 的安全边界，用基准而不是直觉做优化。

`unsafe` 不是“关闭安全检查”，而是“由你承担某些编译器无法验证的保证”。用它的前提是：能说清楚为什么安全，以及如果条件被破坏会发生什么。

unsafe 应该被包在安全边界里面：

```mermaid
flowchart LR
  S[安全 API] --> U[unsafe 内部]
  U --> R[裸指针 / FFI]
  R --> V[不变量检查]
  V --> S
```

## unsafe 能做什么

`unsafe` 块允许五类操作：

1. 解引用裸指针
2. 调用 `unsafe fn`
3. 访问或修改可变静态变量
4. 实现 `unsafe trait`
5. 访问 `union` 的字段

除此之外，借用检查、类型检查和边界检查仍然生效。

## 裸指针与 split_at_mut

```rust
use std::slice;

fn split_at_mut(values: &mut [i32], mid: usize) -> (&mut [i32], &mut [i32]) {
    let len = values.len();
    assert!(mid <= len, "mid 越界");

    let ptr = values.as_mut_ptr();
    unsafe {
        (
            slice::from_raw_parts_mut(ptr, mid),
            slice::from_raw_parts_mut(ptr.add(mid), len - mid),
        )
    }
}

fn main() {
    let mut data = [1, 2, 3, 4, 5];
    let (left, right) = split_at_mut(&mut data, 2);
    left[0] = 10;
    right[0] = 30;
    println!("{left:?} {right:?}");
}
```

安全性论证：

- `mid <= len` 保证两段都在原数组内
- 两段指针范围不重叠
- 返回切片的生命周期与输入借用绑定
- 输入是 `&mut [i32]`，在返回切片存活期间原切片不能再被使用

标准库已经有 `split_at_mut`，这里只是为了展示 unsafe 的推理方式。生产代码优先用安全 API。

## 裸指针

```rust
fn main() {
    let mut value = 42;
    let ptr = &mut value as *mut i32;

    unsafe {
        *ptr += 1;
    }
    println!("{value}");

    let null: *const i32 = std::ptr::null();
    assert!(null.is_null());
}
```

裸指针可以为空、可以不指向有效内存、可以别名。解引用前必须自己保证它有效、对齐、指向合法对象，并遵守别名规则。

## FFI：调用 C

```rust
extern "C" {
    fn abs(input: i32) -> i32;
}

fn main() {
    let value = unsafe { abs(-42) };
    println!("{value}");
}
```

`extern "C"` 使用 C 调用约定。调用外部函数是 `unsafe`，因为 Rust 无法验证对方的行为。

从 Rust 传字符串给 C 时，C 需要以 NUL 结尾的字节串：

```rust
use std::ffi::CString;

fn main() {
    let text = CString::new("hello").expect("字符串包含 NUL");
    println!("{:?}", text.as_bytes());
}
```

反过来，C 返回的 `*const c_char` 需要先用 `CStr::from_ptr` 转成 `&CStr`，再尝试 `to_str()`：

```rust
use std::ffi::{CStr, CString};
use std::os::raw::c_char;

fn main() {
    let owned = CString::new("hello").unwrap();
    let ptr: *const c_char = owned.as_ptr();
    let borrowed = unsafe { CStr::from_ptr(ptr) };
    println!("{}", borrowed.to_str().unwrap());
}
```

FFI 边界要明确：

- 谁分配、谁释放
- 字符串是否 NUL 结尾、编码是什么
- 指针是否可能为空
- 结构体布局是否用 `#[repr(C)]`
- panic 不能跨 FFI 边界传播

## unsafe trait 与 union

```rust
#[repr(C)]
union IntOrFloat {
    int: u32,
    float: f32,
}

fn main() {
    let value = IntOrFloat { int: 0x3f80_0000 };
    let float = unsafe { value.float };
    println!("{float}");
}
```

`union` 的字段读取是 unsafe，因为编译器不知道当前哪个字段有效。除非做底层数据布局，否则用枚举更安全。

## 性能：先测量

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

`black_box` 阻止编译器把整个计算优化掉。微基准要：

- 多次运行，取中位数或最小值
- 使用真实规模的数据和真实输入分布
- 在 release 模式下测试
- 用 `perf`、`flamegraph`、`hyperfine` 等工具定位热点
- 区分 CPU、内存、I/O、锁竞争

常见优化手段：

- 减少分配：复用 `Vec`、用 `with_capacity`
- 避免不必要的 `clone`，优先借用
- 用切片和迭代器，让编译器做边界消除
- 热路径上减少动态分发，必要时用泛型
- 数据结构比微优化更重要：HashMap 换 BTreeMap、线性查找换索引
- 确认瓶颈后再考虑 `unsafe`，并写测试和基准保护

## unsafe 的安全边界

```rust
/// # Safety
/// `ptr` 必须指向至少 `len` 个有效、对齐的 `u8`，且在调用期间保持有效。
unsafe fn read_bytes(ptr: *const u8, len: usize) -> Vec<u8> {
    let mut out = Vec::with_capacity(len);
    out.extend_from_slice(unsafe { std::slice::from_raw_parts(ptr, len) });
    out
}
```

每个 `unsafe fn` 都应该有 `# Safety` 文档，写清楚调用者必须满足的条件。封装 unsafe 的公共 API 应该提供安全抽象，把不变量保持在内部。

## 工程笔记

- 先写安全版本，测量后再决定是否需要 unsafe
- 每个 unsafe 块旁边写清楚“为什么这里安全”
- 不要用 unsafe 绕过借用检查；先重构所有权
- FFI 结构体加 `#[repr(C)]`，不要在边界传 Rust 的 `String`/`Vec`
- 性能优化必须有基线、有对照、有回归测试

## 验证

> 先自己写，再让 AI 对答案。能独立复现，才算完成。

1. 用 `Instant` 比较 `Vec::push` 预留容量与不预留容量的差异。
2. 为 `split_at_mut` 写测试，覆盖 `mid = 0`、`mid = len` 和越界。
3. 用 `CString`/`CStr` 完成一次 Rust 到 C 再回到 Rust 的字符串传递。
4. 找一个你写过的函数，用 `black_box` 做一次基准，判断是否值得优化。

下一章：[综合项目：手写 JSON 解析器](/posts/amber-book/rust/json/)。
