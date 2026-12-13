---
title: 05 JS 边界
date: 2026-12-13
tags: [wasm, webassembly, 琥珀书]
description: WebAssembly.instantiate、imports、memory、异步和胶水代码。
---

> **问题**　JS 怎么调用 wasm 函数，wasm 怎么回调 JS？

```mermaid
sequenceDiagram
  participant JS
  participant W as Wasm
  JS->>W: instantiate(imports)
  W-->>JS: exports
  JS->>W: add(1,2)
  W-->>JS: 3
  W->>JS: imported log(ptr,len)
```

## 加载

```js
const imports = {
  env: {
    log: (ptr, len) => {
      const mem = new Uint8Array(instance.exports.memory.buffer);
      console.log(new TextDecoder().decode(mem.subarray(ptr, ptr + len)));
    }
  }
};

const { instance } = await WebAssembly.instantiateStreaming(
  fetch("/add.wasm"), imports
);
console.log(instance.exports.add(1, 2));
```

- `instantiateStreaming` 需要正确 `application/wasm`
- 导入对象的形状必须匹配
- 导出函数/内存按名称访问

## 内存

- JS 通过 `instance.exports.memory.buffer` 读写
- `memory.grow` 会让旧 `ArrayBuffer` 失效（detach）
- 每次 grow 后重新取 buffer
- 字符串/结构体布局由 wasm 侧决定

## 异步

- wasm 本身同步执行；JS 调用是同步的
- 长时间计算会阻塞主线程
- 用 Web Worker 跑重计算
- `WebAssembly.compileStreaming` 可并行编译

## 错误

- 导入缺失/类型不匹配：`LinkError`
- 验证失败：`CompileError`
- wasm trap：`RuntimeError`
- 内存越界：trap，不是 JS 异常

## 结论

- JS 是宿主，wasm 是模块
- 边界只有导入/导出和内存
- 字符串/所有权要自己约定
- 重计算放 Worker
- grow 后重新取 buffer

## 验证

写一个导入 `log` 的 wasm 模块，从 JS 传字符串指针/长度，打印后观察 memory.grow 前后 buffer 变化。
