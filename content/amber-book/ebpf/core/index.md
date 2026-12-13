---
title: 06 BTF 与 CO-RE
date: 2026-12-13
tags: [ebpf, linux, 琥珀书]
description: 为什么内核结构体不能硬编码，BTF/CO-RE 如何让程序跨内核版本。
---

> **问题**　在 6.8 编译的 eBPF 程序，为什么到 5.15 上读错字段偏移？

## 问题

内核结构体随版本变化：

```c
struct task_struct {
    // 字段顺序/大小可能变
};
```

直接 `task->pid` 编译进去的是固定偏移；换内核就错。

## BTF

BTF 是内核类型信息：

```bash
ls /sys/kernel/btf/vmlinux
bpftool btf dump file /sys/kernel/btf/vmlinux format c > vmlinux.h
```

eBPF 程序用 `vmlinux.h` 获得类型定义；加载时 libbpf 根据目标内核 BTF 重定位。

## CO-RE

```c
#include "vmlinux.h"

SEC("kprobe/...")
int prog(struct pt_regs *ctx) {
    struct task_struct *task = (void *)bpf_get_current_task();
    __u32 pid = BPF_CORE_READ(task, pid);
    return 0;
}
```

- `BPF_CORE_READ` 生成重定位，不硬编码偏移
- `preserve_access_index` 标记结构体
- 字段不存在时加载失败，而不是读错

## 可移植性

- 目标内核需要 BTF（大多数现代发行版）
- 旧内核/自定义内核可能没有
- 字段改名/语义变化仍需处理
- 不能保证“一次编译，所有内核都跑”

## 结论

- 生产 eBPF 默认用 CO-RE
- 需要目标内核 BTF
- `bpf_probe_read_kernel` 是兜底，不是首选
- 加载失败通常比读错安全

## 验证

把程序在 6.8 编译，拿到 5.15 内核加载；观察 libbpf 的 CO-RE 重定位日志。用 `bpftool btf dump` 查字段。
