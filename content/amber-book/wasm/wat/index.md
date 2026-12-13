---
title: 06 WAT 手写
date: 2026-12-13
tags: [wasm, webassembly, 琥珀书]
description: 栈机、函数、局部变量、if/loop 和最小 WAT 程序。
---

> **问题**　不看 Rust/C，手写一个 wasm 函数需要理解什么？

## 函数

```wat
(module
  (func $add (param $a i32) (param $b i32) (result i32)
    local.get $a
    local.get $b
    i32.add)
  (export "add" (func $add))
)
```

栈变化：

```text
local.get $a  -> [a]
local.get $b  -> [a b]
i32.add       -> [a+b]
```

## 局部变量

```wat
(func $sum (param $n i32) (result i32)
  (local $i i32)
  (local $acc i32)
  local.get $n
  local.set $i
  i32.const 0
  local.set $acc
  block $done
    loop $loop
      local.get $i
      i32.eqz
      br_if $done
      local.get $acc
      local.get $i
      i32.add
      local.set $acc
      local.get $i
      i32.const 1
      i32.sub
      local.set $i
      br $loop
    end
  end
  local.get $acc)
```

## 控制流

- `block`/`loop` 是标签
- `br` 跳到标签
- `br_if` 条件跳转
- `if`/`else`/`end`
- 没有任意 goto

## 结论

- WAT 暴露栈机语义
- 局部变量不是寄存器
- 控制流是结构化标签
- 手写 WAT 适合学习/验证，不适合大型程序
- 用 `wasm-tools print` 反编译观察

## 验证

手写 `add` 和循环求和，用 `wat2wasm` 编译，`wasmtime --invoke` 调用；再和 Rust 输出对比。
