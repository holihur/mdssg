---
title: 07 WASI
date: 2026-12-13
tags: [wasm, webassembly, wasi, 琥珀书]
description: WASI 的能力模型、args/env/fd、wasmtime 和沙箱边界。
---

> **问题**　浏览器里的 wasm 不能读文件，为什么 wasmtime 可以？

因为宿主不同。WASI 定义了一套系统接口，但是否授权由运行时决定。

## WASI 模型

- 模块通过 `wasi_snapshot_preview1`（或 Preview 2）导入系统调用
- 运行时提供 args/env/fd/clock/random
- 默认没有文件系统权限；需要显式挂载/授权
- capability-based：给目录/环境，而不是全机

```bash
wasmtime run --dir=. app.wasm
wasmtime run --env=FOO=bar app.wasm
```

## Rust

```bash
rustup target add wasm32-wasip1
cargo build --target wasm32-wasip1 --release
wasmtime run target/wasm32-wasip1/release/app.wasm
```

## 与浏览器对比

| 能力 | 浏览器 | WASI |
| --- | --- | --- |
| DOM | 有 | 无 |
| 文件 | 无（除下载/OPFS） | 显式授权 |
| 网络 | fetch/WebSocket | 取决于 runtime/接口 |
| 线程 | Web Worker | 取决于 runtime |
| 启动 | 下载+编译 | 本地加载 |

## 安全

- 不要给 wasm 整个 `/`
- 只挂必要目录，只读优先
- 环境变量可能泄漏密钥
- WASI 不是完整 OS 沙箱；运行时实现也重要

## 结论

- WASI 是接口，不是权限本身
- 运行时决定能力
- 默认最小授权
- 浏览器/WASI 是两种宿主，不是同一 API

## 验证

用 wasmtime `--dir` 挂载一个目录，读文件；不挂载再运行，观察权限错误。
