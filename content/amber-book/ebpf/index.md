---
title: eBPF：内核可编程边界
date: 2026-12-13
tags: [ebpf, linux, kernel, 琥珀书]
description: 验证器、hook、map、CO-RE、XDP、可观测性和生产边界：eBPF 不是内核模块。
---

> eBPF 不是“在内核里随便写 C”。它是**验证器约束下的字节码 + 受控 hook + 共享 map**。

平台：Linux 6.x / x86-64；示例使用 clang、libbpf、bpftool、bpftrace（安装后）。

## 章节

| # | 章节 | 核心问题 |
| --- | --- | --- |
| 01 | [eBPF 模型](/posts/amber-book/ebpf/model/) | 字节码、验证器、JIT、hook 各是什么 |
| 02 | [工具链与最小程序](/posts/amber-book/ebpf/toolchain/) | clang -target bpf、libbpf、bpftool |
| 03 | [验证器](/posts/amber-book/ebpf/verifier/) | 为什么程序加载失败 |
| 04 | [Hook：kprobe、tracepoint、fentry、XDP](/posts/amber-book/ebpf/hooks/) | 在哪里挂、能拿到什么 |
| 05 | [Map：共享状态](/posts/amber-book/ebpf/maps/) | hash/array/ringbuf/perf 的边界 |
| 06 | [BTF 与 CO-RE](/posts/amber-book/ebpf/core/) | 为什么内核结构体不能硬编码 |
| 07 | [可观测性：bpftrace 与 ringbuf](/posts/amber-book/ebpf/observability/) | 不写完整程序也能查问题 |
| 08 | [XDP 与 TC](/posts/amber-book/ebpf/xdp/) | 包在哪一层被丢/改/转发 |
| 09 | [安全与权限](/posts/amber-book/ebpf/security/) | CAP_BPF、unprivileged、LSM、verifier |
| 10 | [生产与项目：TCP 连接追踪](/posts/amber-book/ebpf/production/) | 加载、生命周期、开销和回退 |

从[eBPF 模型](/posts/amber-book/ebpf/model/)开始。
