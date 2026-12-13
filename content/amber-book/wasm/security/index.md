---
title: 09 性能与安全
date: 2026-12-13
tags: [wasm, webassembly, 琥珀书]
description: 启动、JIT/AOT、体积、内存上限、沙箱和侧信道。
---

> **问题**　Wasm 一定比 JS 快、一定安全吗？

都不一定。

## 性能

- JIT 有编译/预热成本；AOT 启动更快
- 边界检查/内存增长有成本
- 小函数调用跨边界可能比 JS 还慢
- 大量数据要复制进/出线性内存
- SIMD/多线程支持取决于运行时

```bash
wasmtime compile app.wasm -o app.cwasm
wasmtime run --allow-precompiled app.cwasm
```

## 体积

- Rust `wasm32-unknown-unknown` 默认可能很大
- `opt-level=s`、LTO、`wasm-opt` 减小
- 去掉 panic/格式化/调试信息
- 大模块影响下载/编译时间

## 安全

Wasm 沙箱保证：

- 不能直接访问宿主内存
- 越界 trap
- 控制流受限
- 导入能力由宿主决定

但不保证：

- 逻辑正确
- 无侧信道（cache/timing）
- 运行时/JIT 无漏洞
- 供应链安全
- 资源耗尽（需 limits）

## 生产

- 限制内存/执行时间/实例数
- 不把不可信 wasm 与敏感宿主同进程
- 固定工具链/依赖
- 对输入做资源配额
- 记录 trap/拒绝原因

## 结论

- 性能要测，不要假设
- 体积是产品指标
- 沙箱不是完整安全
- 能力最小化 + 资源限制

## 验证

用 `wasm-opt -Oz` 比较体积；用 wasmtime 限制内存/时间，观察越界和超时行为。
