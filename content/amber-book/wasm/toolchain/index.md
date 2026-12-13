---
title: 02 工具链
date: 2026-12-13
tags: [wasm, webassembly, 琥珀书]
description: wat2wasm、wasm-tools、wasmtime、Rust/C/TinyGo 目标和调试。
---

> **问题**　从源码到可运行 wasm，最小工具链是什么？

## WAT → wasm

```bash
wat2wasm add.wat -o add.wasm
wasm-tools validate add.wasm
wasm-tools print add.wasm
```

## 运行

```bash
wasmtime add.wasm
wasmtime run --invoke add add.wasm 1 2
```

- `wasmtime` 是 WASI 运行时
- 浏览器用 `WebAssembly.instantiate`
- Node 也有 `WebAssembly`

## Rust

```bash
rustup target add wasm32-unknown-unknown
cargo build --target wasm32-unknown-unknown --release
```

WASI：

```bash
rustup target add wasm32-wasip1
cargo build --target wasm32-wasip1 --release
```

- `wasm-bindgen` 生成 JS 胶水（浏览器）
- `wasm32-wasip1` 用于 wasmtime/WASI
- 注意分配器、panic、异常策略

## C/C++

```bash
clang --target=wasm32 -nostdlib -Wl,--no-entry \
  -Wl,--export=add -o add.wasm add.c
```

- 没有 libc 时需要自己提供内存/分配
- WASI libc（wasi-sdk）提供文件/环境
- C++ 异常/RTTI 会增加体积和运行时支持

## 结论

- WAT 适合学习和验证
- Rust/C 工具链要区分浏览器 target 和 WASI target
- `wasm-tools` 是检查模块结构的瑞士军刀
- 运行时能力由宿主决定

## 验证

写一个 `add.wat`，用 wat2wasm 编译，分别用 wasmtime 和浏览器 `WebAssembly.instantiate` 调用。
