---
title: 03 模块结构
date: 2026-12-13
tags: [wasm, webassembly, 琥珀书]
description: type/import/function/table/memory/global/export/start/element/code/data section。
---

> **问题**　`.wasm` 二进制里到底有什么？

## Section

| section | 内容 |
| --- | --- |
| type | 函数签名 |
| import | 导入的函数/内存/全局/表 |
| function | 函数类型索引 |
| table | 函数引用表 |
| memory | 线性内存 |
| global | 全局变量 |
| export | 导出名称/类型 |
| start | 启动函数 |
| element | 表初始化 |
| code | 函数体 |
| data | 内存初始化 |

自定义 section 可放 name/debug 信息。

## 导入/导出

```wat
(module
  (import "env" "log" (func $log (param i32)))
  (func (export "add") (param i32 i32) (result i32)
    local.get 0
    local.get 1
    i32.add)
)
```

- 导入是宿主提供的依赖
- 导出是模块的 API
- 名称只是字符串，类型才决定兼容

## 验证

```bash
wasm-tools validate add.wasm
wasm-tools print add.wasm
wasm-objdump -x add.wasm
```

## 结论

- 模块是类型化的二进制，不是任意代码
- 导入/导出是唯一跨边界入口
- 内存/表/全局都可导入或导出
- 结构检查先于运行

## 验证

用 `wasm-objdump -x` 列出一个模块的所有 section 和导入/导出。
