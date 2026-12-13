---
title: 07 拥塞控制与 RTT
date: 2026-12-13
tags: [tcpip, network, 琥珀书]
description: cwnd、慢启动、AIMD、CUBIC/BBR：带宽够，为什么还是慢。
---

> **问题**　链路 1Gbps，为什么单连接只有 50Mbps？

可能是带宽时延积（BDP）或拥塞窗口限制。

```mermaid
flowchart LR
  A[慢启动] --> B[cwnd 指数增长]
  B --> C{丢包?}
  C -->|是| D[减小 cwnd]
  C -->|否| E[拥塞避免]
  D --> A
  E --> C
```

## 核心变量

- `cwnd`：拥塞窗口，发送方在途未确认数据上限
- `rwnd`：接收窗口，接收方缓冲上限
- 实际窗口 = min(cwnd, rwnd)
- RTT：往返时间
- BDP = 带宽 × RTT

例：1Gbps × 100ms = 12.5MB 在途数据；窗口不够就跑不满。

## 算法

- 慢启动：cwnd 指数增长到阈值
- 拥塞避免：AIMD，线性增长，丢包减半
- CUBIC：Linux 默认，面向高带宽长延迟
- BBR：基于带宽/RTT 模型，不单纯把丢包当拥塞

## 证据

```bash
ss -ti
```

```text
cubic wscale:7,7 rto:204 rtt:0.2/0.1 cwnd:10
```

看 `cwnd`、`ssthresh`、`rtt`、`retrans`、`bytes_acked`。

## 结论

- 吞吐受窗口和 RTT 限制，不只受带宽限制
- 丢包不一定是拥塞；无线/链路错误也会触发降窗
- 单连接跑不满高 BDP 链路是正常的
- 多连接/调窗口/换算法都有代价，要测量

## 验证

用 `iperf3` 测单连接和多连接吞吐；用 `ss -ti` 观察 cwnd 变化。比较高 RTT 下的差异。
