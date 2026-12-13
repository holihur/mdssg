---
title: 11 性能：BDP、缓冲与 Nagle
date: 2026-12-13
tags: [tcpip, network, 琥珀书]
description: 带宽时延积、窗口缩放、缓冲区、Nagle/延迟 ACK 和 keepalive。
---

> **问题**　带宽够、CPU 不高，为什么吞吐上不去、延迟下不来？

```mermaid
flowchart LR
  A[带宽] --> D[BDP]
  B[RTT] --> D
  D --> E[窗口/缓冲]
  E --> F[吞吐]
  G[Nagle/延迟 ACK] --> H[延迟]
```

## BDP

```text
BDP = 带宽 × RTT
```

1Gbps × 100ms = 12.5MB。发送窗口小于 BDP，链路就空闲。

- 窗口缩放（wscale）允许大于 64KB 的窗口
- 接收缓冲 `SO_RCVBUF` 要能容纳 BDP
- 中间设备可能限制窗口

## Nagle 与延迟 ACK

- Nagle：小包合并，减少网络上的小包
- 延迟 ACK：接收方等一会儿再确认
- 两者叠加可能导致 40ms 级延迟

低延迟小消息场景可设 `TCP_NODELAY`，但要理解代价。

## keepalive

```c
int on = 1;
setsockopt(fd, SOL_SOCKET, SO_KEEPALIVE, &on, sizeof on);
```

用于发现死连接；默认时间很长，按场景调。

## 证据

```bash
ss -ti
iperf3 -c host
tcpdump -nn -i any 'tcp port 8080'
```

看 cwnd、rwnd、rtt、retrans、bytes_acked。

## 结论

- 吞吐受 BDP/窗口限制
- 延迟受 RTT、排队、Nagle/延迟 ACK 影响
- 调缓冲不是越大越好；看内存和 BDP
- 先测量，再改 sysctl/应用参数

## 验证

用 `iperf3` 比较不同窗口/并发；用 `ss -ti` 看 cwnd/rwnd。用 `TCP_NODELAY` 对比小消息延迟。
