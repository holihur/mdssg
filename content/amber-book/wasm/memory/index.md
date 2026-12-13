---
title: 04 线性内存
date: 2026-12-13
tags: [wasm, webassembly, 琥珀书]
description: 64KiB 页、load/store、边界、字符串、指针和分配器。
---

> **问题**　Wasm 里的字符串和 C 指针怎么表示？

## 内存

- 线性内存是字节数组，按 64KiB 页增长
- `memory.grow` 增加页数，返回旧页数或 -1
- 所有 load/store 都带偏移和边界检查
- 越界 trap，不会静默越界

```wat
(memory (export "memory") 1)
(data (i32.const 0) "hello")
```

## 读写

```wat
i32.const 0
i32.load8_u
```

```js
const mem = new Uint8Array(instance.exports.memory.buffer);
mem[0]; // 'h'
```

## 字符串

Wasm 没有字符串类型。常见约定：

- 指针 + 长度
- 分配器在 wasm 内存里分配
- 宿主复制字节进/出内存
- 编码（UTF-8）由双方约定

Rust `wasm-bindgen`/`String` 会生成胶水；C 需要自己传 `ptr,len`。

## 分配器

- `memory.grow` 只是扩页
- malloc/free 由语言运行时或自定义分配器实现
- 宿主不能直接 free wasm 内存
- 泄漏会留在实例里，直到实例销毁

## 结论

- 线性内存不是进程地址空间
- 字符串必须约定编码/长度/所有权
- 边界检查是安全保证，也有成本
- 内存增长受宿主限制

## 验证

在 WAT 里写一个 `memory.grow`，用 JS 观察 `memory.buffer.byteLength` 变化；越界 load 观察 trap。
