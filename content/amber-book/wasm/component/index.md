---
title: 08 组件与 WIT
date: 2026-12-13
tags: [wasm, webassembly, 琥珀书]
description: 组件模型、WIT 接口、类型边界和跨语言组合。
---

> **问题**　两个 wasm 模块怎么跨语言调用，而不是只传 i32？

## 核心问题

核心 wasm 只有数值类型和线性内存。跨语言传字符串/结构体需要胶水。

组件模型试图解决：

- 接口类型（string/list/record/variant）
- 跨模块组合
- 语言无关的 WIT 接口
- 资源/所有权

## WIT

```wit
package example:adder;

interface math {
  add: func(a: u32, b: u32) -> u32;
}

world adder {
  export math;
}
```

- WIT 描述接口
- 工具生成绑定/适配器
- 组件可以组合，不需要手写内存布局

## 状态

- 组件模型/WASI Preview 2 仍在演进
- 工具链支持不均衡
- 核心 wasm + 手写胶水仍是主流
- 适合新项目/跨语言插件，但要评估成熟度

## 结论

- 核心 wasm 的类型边界很窄
- WIT 把接口提升到语言无关层
- 组件模型不是“所有运行时都支持”
- 先用核心 wasm + 明确 ABI，再考虑组件

## 验证

用 `wasm-tools component wit` 查看一个组件的 WIT；用 `wasm-tools component new` 把核心模块包成组件（工具支持时）。
