---
title: 01 eBPF 模型
date: 2026-12-13
tags: [ebpf, linux, 琥珀书]
description: 字节码、寄存器、验证器、JIT、hook 和 map。
---

> **问题**　eBPF 程序是“跑在内核里的 C”吗？

不是。流程是：

```mermaid
flowchart LR
  A[C/汇编] --> B[clang -target bpf]
  B --> C[eBPF 字节码]
  C --> D[验证器]
  D --> E[JIT]
  E --> F[hook 触发]
  F --> G[map/ringbuf]
  G --> H[用户态读取]
```

## 执行环境

- 11 个 64 位寄存器（r0-r10），r10 是只读栈帧指针
- 512 字节栈
- 指令集有限；没有任意函数调用，只有 helper/kfunc
- 有界循环、有限复杂度
- 不是图灵完备的任意 C

## 验证器

加载前内核检查：

- 所有路径是否可达/终止
- 指针是否在合法范围
- map/helper 参数是否匹配
- 栈是否初始化
- 是否越界/空指针
- 指令数/复杂度

验证器拒绝是常态，不是“内核 bug”。

## Hook

程序挂到内核事件：

- kprobe/kretprobe：函数入口/返回
- tracepoint：稳定静态点
- fentry/fexit：BTF 函数跟踪
- XDP/TC：网络包
- cgroup/LSM：策略点

## Map

用户态和 eBPF 共享状态：

- hash/array
- ringbuf/perf buffer
- LRU hash
- per-CPU

## 结论

- eBPF = 受验证字节码 + hook + map
- 不能随意调用内核函数
- 验证器决定“能不能加载”
- hook 决定“什么时候运行”
- map 决定“怎么把数据带出来”

## 验证

用 `bpftool prog list` 看已加载程序，`bpftool prog dump xlated` 看指令；用 `bpftool map list` 看 map。
