---
title: 05 Map：共享状态
date: 2026-12-13
tags: [ebpf, linux, 琥珀书]
description: hash/array/ringbuf/perf/LRU/per-CPU map 的语义、并发和容量。
---

> **问题**　eBPF 程序不能随便分配内存，怎么把数据带到用户态？

## 常见 map

| 类型 | 用途 | 注意 |
| --- | --- | --- |
| `BPF_MAP_TYPE_HASH` | 通用键值 | 预分配，查找 O(1) |
| `ARRAY` | 固定索引 | key 是 u32 索引，无删除 |
| `LRU_HASH` | 有界缓存 | 满时淘汰 |
| `PERCPU_HASH` | 减少竞争 | 每 CPU 一份，用户态聚合 |
| `RINGBUF` | 事件流 | 推荐，单生产者多消费者 |
| `PERF_EVENT_ARRAY` | 事件流 | 老方案，per-CPU |
| `PROG_ARRAY` | 尾调用 | 程序跳转 |

## 声明

```c
struct {
    __uint(type, BPF_MAP_TYPE_HASH);
    __uint(max_entries, 1024);
    __type(key, __u32);
    __type(value, __u64);
} counts SEC(".maps");
```

## 访问

```c
__u32 key = pid;
__u64 *v = bpf_map_lookup_elem(&counts, &key);
if (!v) {
    __u64 one = 1;
    bpf_map_update_elem(&counts, &key, &one, BPF_ANY);
}
```

- lookup 返回值可能为 NULL
- update 可能失败（容量/权限）
- 并发更新要理解 map 类型语义；`BPF_NOEXIST`/`BPF_EXIST`
- key/value 大小固定

## Ringbuf

```c
struct {
    __uint(type, BPF_MAP_TYPE_RINGBUF);
    __uint(max_entries, 1 << 20);
} events SEC(".maps");

struct event { __u32 pid; char comm[16]; };
struct event *e = bpf_ringbuf_reserve(&events, sizeof(*e), 0);
if (e) {
    e->pid = bpf_get_current_pid_tgid() >> 32;
    bpf_ringbuf_submit(e, 0);
}
```

用户态 `ring_buffer__poll` 消费；不要用 `bpf_printk` 当生产日志。

## 结论

- map 是有限的共享内存，不是 malloc
- 容量/淘汰/并发决定行为
- ringbuf 适合事件，hash 适合状态
- per-CPU 降低竞争但增加聚合成本
- 用户态必须处理丢失/溢出

## 验证

用 `bpftool map show` 看类型/容量；用 `bpftool map dump` 查看内容。
