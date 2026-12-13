---
title: 02 工具链与最小程序
date: 2026-12-13
tags: [ebpf, linux, 琥珀书]
description: clang -target bpf、vmlinux.h、libbpf skeleton、bpftool 和最小 tracepoint 程序。
---

> **问题**　一个 eBPF 程序从源码到加载，最小需要哪些文件？

## 最小结构

```text
program.bpf.c     # 内核态 eBPF
program.c         # 用户态加载/读 map
vmlinux.h         # 内核类型（CO-RE）
Makefile
```

## 编译

```bash
clang -O2 -g -target bpf -D__TARGET_ARCH_x86 \
  -c program.bpf.c -o program.bpf.o

llvm-strip -g program.bpf.o
```

- `-target bpf` 生成 eBPF 字节码
- `-g` 生成 BTF 调试信息
- `-O2` 通常必要；不是优化“可选”
- 需要内核头/BTF 生成 `vmlinux.h`：

```bash
bpftool btf dump file /sys/kernel/btf/vmlinux format c > vmlinux.h
```

## libbpf skeleton

```bash
bpftool gen skeleton program.bpf.o > program.skel.h
```

用户态：

```c
struct program_bpf *skel = program_bpf__open_and_load();
program_bpf__attach(skel);
// read ringbuf/map
program_bpf__destroy(skel);
```

skeleton 处理 map 创建、程序加载、attach、清理。

## 最小 tracepoint

```c
SEC("tracepoint/syscalls/sys_enter_openat")
int handle_openat(struct trace_event_raw_sys_enter *ctx) {
    bpf_printk("openat");
    return 0;
}
```

`bpf_printk` 只适合调试，生产用 ringbuf/perf buffer。

## 结论

- clang 生成字节码，libbpf 负责加载/attach
- BTF/CO-RE 让程序跨内核版本
- skeleton 减少样板，但不隐藏生命周期
- `bpf_printk` 是调试工具，不是日志系统
- 需要 root/CAP_BPF

## 验证

编译一个 tracepoint 程序，用 `bpftool prog load` 加载；用 `bpftool prog list` 确认类型和 attach 点。
