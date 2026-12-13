---
title: 10 项目：浏览器 + wasmtime
date: 2026-12-13
tags: [wasm, webassembly, 琥珀书]
description: 同一份 Rust 逻辑编译到 wasm32-unknown-unknown 和 wasm32-wasip1，两端运行。
---

> **问题**　同一段逻辑，怎样同时跑在浏览器和 WASI 运行时？

## 目标

```text
输入：两个 u32
输出：和
```

同一份 Rust 核心，两个宿主：

- 浏览器：`WebAssembly.instantiate`
- CLI：`wasmtime`

## 代码

```rust
#[no_mangle]
pub extern "C" fn add(a: u32, b: u32) -> u32 {
    a.wrapping_add(b)
}
```

## 浏览器

```bash
rustup target add wasm32-unknown-unknown
cargo build --release --target wasm32-unknown-unknown
```

```js
const { instance } = await WebAssembly.instantiateStreaming(
  fetch("/add.wasm")
);
console.log(instance.exports.add(1, 2));
```

## WASI

```bash
rustup target add wasm32-wasip1
cargo build --release --target wasm32-wasip1
wasmtime run --invoke add target/wasm32-wasip1/release/app.wasm 1 2
```

## 边界

- 浏览器没有文件/args；WASI 有
- 字符串/结构体要传指针+长度
- 两端的 allocator/panic 行为可能不同
- 同一个 `.wasm` 不一定同时适配两个 target
- 需要 CI 分别构建/验证

## 结论

- 核心逻辑可复用，宿主适配层不同
- 用最小 ABI（数值/指针+长度）
- 分别测试浏览器和 WASI
- 记录 target/运行时版本

## 验证

实现 `add`，在浏览器和 wasmtime 各调用一次；再传一个字符串（ptr+len），验证两端解码一致。
