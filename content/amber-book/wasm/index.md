---
title: WebAssembly：模块、内存与边界
date: 2026-12-13
tags: [wasm, webassembly, 琥珀书]
description: 栈式虚拟机、模块、线性内存、JS 边界、WAT、WASI、组件模型和沙箱。
---

> WebAssembly 不是“浏览器里的汇编”，也不是 JavaScript 的替代品。它是一个**可移植的栈式虚拟机 + 明确的导入/导出边界**。

## 章节

| # | 章节 | 核心问题 |
| --- | --- | --- |
| 01 | [模型](/posts/amber-book/wasm/model/) | 模块、内存、栈、导入导出 |
| 02 | [工具链](/posts/amber-book/wasm/toolchain/) | wat2wasm、wasm-tools、wasmtime、Rust/C |
| 03 | [模块结构](/posts/amber-book/wasm/module/) | section、type、code、data |
| 04 | [线性内存](/posts/amber-book/wasm/memory/) | 64KiB 页、边界、字符串、指针 |
| 05 | [JS 边界](/posts/amber-book/wasm/js/) | instantiate、imports、memory、async |
| 06 | [WAT 手写](/posts/amber-book/wasm/wat/) | 函数、局部变量、控制流、栈机 |
| 07 | [WASI](/posts/amber-book/wasm/wasi/) | 文件、参数、环境、capability |
| 08 | [组件与 WIT](/posts/amber-book/wasm/component/) | 接口类型、组合、跨语言 |
| 09 | [性能与安全](/posts/amber-book/wasm/security/) | 启动、JIT/AOT、内存上限、沙箱 |
| 10 | [项目：浏览器 + wasmtime](/posts/amber-book/wasm/project/) | 同一模块两端运行 |

从[模型](/posts/amber-book/wasm/model/)开始。
