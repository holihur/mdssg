---
title: 07 可观测性：bpftrace 与 ringbuf
date: 2026-12-13
tags: [ebpf, linux, 琥珀书]
description: 不写完整 libbpf 程序，用 bpftrace 查延迟、调用栈和事件。
---

> **问题**　只想回答“谁在慢”，一定要写完整 eBPF C 程序吗？

不一定。bpftrace 适合快速定位；生产再考虑 libbpf。

## 一行命令

```bash
# 按进程统计 openat 次数
bpftrace -e 'tracepoint:syscalls:sys_enter_openat {
  @[comm] = count();
}'

# 延迟直方图
bpftrace -e 'kprobe:vfs_read {
  @start[tid] = nsecs;
}
kretprobe:vfs_read /@start[tid]/ {
  @ns = hist(nsecs - @start[tid]);
  delete(@start[tid]);
}'
```

## 常用

```bash
bpftrace -l 'tracepoint:syscalls:*openat*'
bpftrace -e 'tracepoint:syscalls:sys_enter_execve { printf("%s\n", comm); }'
```

- `@` 是 map
- `count()`、`hist()`、`sum()` 聚合
- `comm`、`pid`、`tid`、`nsecs`
- `-l` 列出 probe

## ringbuf

完整程序用 `BPF_MAP_TYPE_RINGBUF`：

- eBPF 侧 reserve/submit
- 用户态 poll 消费
- 有界，满了会丢
- 不要在高频路径记录大结构

## 结论

- bpftrace 是探索工具，不是生产守护进程
- 直方图比平均值有用
- 事件要有采样/限流
- ringbuf 丢失要可观测
- 观测本身有开销

## 验证

用 bpftrace 统计一次 `ls` 的 openat/execve；用 `hist` 看一个系统调用的延迟分布。
