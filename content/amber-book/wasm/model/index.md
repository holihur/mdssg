---
title: 01 模型
date: 2026-12-13
tags: [wasm, webassembly, 琥珀书]
description: 栈式虚拟机、模块、线性内存、导入/导出和宿主边界。
---

> **问题**　WebAssembly 到底在浏览器里跑什么？

```mermaid
flowchart LR
  A[源码 Rust/C/WAT] --> B[wasm 模块]
  B --> C[验证]
  C --> D[编译/JIT]
  D --> E[执行]
  E --> F[线性内存]
  E --> G[导入/导出]
  G --> H[JS/WASI 宿主]
```

## 模块

一个 `.wasm` 包含：

- 类型、函数、代码
- 线性内存
- 表（函数引用）
- 全局变量
- 导入（imports）
- 导出（exports）
- start 函数
- data/element 初始化

## 栈式虚拟机

指令从栈取操作数、把结果压回栈：

```text
i32.const 1
i32.const 2
i32.add
```

结果 `3` 在栈顶。局部变量和全局变量是另一套存储。

## 线性内存

- 一块连续的字节数组，按 64KiB 页增长
- 不是 C 的完整地址空间；没有段/权限页
- 越界访问会 trap
- 字符串/结构体由语言运行时自己管理

## 宿主边界

Wasm 不能直接读文件、开 socket、访问 DOM。它只能：

- 调用导入的函数
- 读写导出的内存
- 通过宿主提供的 API

这既是沙箱，也是限制。

## 结论

- Wasm 是可移植字节码，不是机器码
- 线性内存 + 导入/导出是核心边界
- 语言运行时负责字符串/分配器/异常
- 浏览器和 WASI 只是不同宿主

## 验证

用 `wasm-tools print` 看一个模块的 WAT；用 `wasm-tools validate` 验证。
