---
title: 04 Hook：kprobe、tracepoint、fentry、XDP
date: 2026-12-13
tags: [ebpf, linux, 琥珀书]
description: 在哪里挂 eBPF、能拿到什么、稳定性和开销。
---

> **问题**　同样是抓 `openat`，kprobe、tracepoint、fentry 有什么区别？

## 对比

| Hook | 位置 | 稳定性 | 开销 | 适合 |
| --- | --- | --- | --- | --- |
| kprobe | 任意函数 | 依赖符号/内核版本 | 中 | 调试/探索 |
| kretprobe | 函数返回 | 同上 | 中 | 返回值/延迟 |
| tracepoint | 静态点 | 稳定 ABI | 低 | 生产观测 |
| fentry/fexit | BTF 函数 | 较稳定 | 低 | 函数级追踪 |
| uprobe | 用户态函数 | 依赖二进制 | 中 | 应用追踪 |
| XDP | 驱动收包 | 稳定 | 极低 | 丢包/转发 |
| TC | 内核网络栈 | 稳定 | 低 | 改包/限速 |
| cgroup | cgroup 事件 | 稳定 | 低 | 资源/策略 |
| LSM | 安全钩子 | 稳定 | 低 | 策略/审计 |

## kprobe

```c
SEC("kprobe/do_sys_openat2")
int trace_open(struct pt_regs *ctx) {
    bpf_printk("openat");
    return 0;
}
```

函数名/参数依赖内核版本；生产优先 tracepoint/fentry。

## tracepoint

```c
SEC("tracepoint/syscalls/sys_enter_openat")
int trace_openat(struct trace_event_raw_sys_enter *ctx) {
    // ctx->args[...]
    return 0;
}
```

静态格式稳定，推荐生产使用。

## fentry/fexit

```c
SEC("fentry/do_sys_openat2")
int BPF_PROG(trace_open, int dfd, const char *filename, struct open_how *how) {
    return 0;
}
```

需要 BTF；比 kprobe 更类型安全、开销更低。

## XDP/TC

- XDP 在驱动层，返回 `XDP_PASS/DROP/TX/REDIRECT`
- TC 在协议栈更深处，可改包
- XDP 需要驱动/网卡支持；容器里通常不能用
- 两者都不是“应用层防火墙”

## 结论

- 生产优先 tracepoint/fentry
- kprobe 适合探索，不适合长期依赖
- XDP/TC 处理包，不处理 HTTP
- hook 选错，性能和稳定性都会出问题

## 验证

用 `bpftool perf list`/`bpftool prog list` 看 hook；用 `cat /sys/kernel/debug/tracing/available_events` 找 tracepoint。
