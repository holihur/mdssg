---
title: 10 生产与项目：TCP 连接追踪
date: 2026-12-13
tags: [ebpf, linux, 琥珀书]
description: 加载/attach、pin、map 生命周期、开销、回退和一个 TCP 追踪项目。
---

> **问题**　eBPF 程序在开发机跑通，上线后怎么管理生命周期和开销？

## 生命周期

```text
load → attach → 运行 → detach → unload
```

- 用 libbpf skeleton 管理
- pin 到 bpffs 可跨进程共享
- 程序/map 引用计数；attach 后仍要保留 link
- 退出时清理，避免遗留

## 配置

- map 容量/事件速率
- ringbuf 大小
- 采样率（不要全量）
- 只挂必要 hook
- 明确失败回退：禁用追踪，不影响业务

## 开销

- kprobe/fentry 有 hook 成本
- 每事件分配/拷贝成本
- ringbuf 满会丢
- XDP 可能影响包处理
- 先基准，再上线

## 项目：TCP 连接追踪

目标：记录 `connect`/`accept` 的 pid、comm、端口、延迟。

- hook：`tracepoint/sock/inet_sock_set_state` 或 kprobe
- map：hash（五元组→开始时间）+ ringbuf（事件）
- 用户态：解析、聚合、导出指标
- 采样：只记录错误/慢连接
- 回退：加载失败则停用，不影响服务

## 结论

- eBPF 程序是生产组件，不是脚本
- 生命周期、权限、开销、回退都要设计
- 观测要有上限
- 先回答一个问题，再写程序

## 验证

加载追踪程序，压测 1000 连接，观察 ringbuf 丢弃/CPU；卸载后确认无残留 `bpftool prog list`。
