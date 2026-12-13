---
title: 06 TCP 可靠性：序列号与重传
date: 2026-12-13
tags: [tcpip, network, 琥珀书]
description: seq/ack、重传、SACK、滑动窗口和零窗口。
---

> **问题**　包丢了，TCP 怎么知道，怎么补？

```mermaid
sequenceDiagram
  participant C as Sender
  participant S as Receiver
  C->>S: seq=1, len=100
  C->>S: seq=101, len=100
  Note over S: 101 丢失
  S-->>C: ACK 101
  C->>S: retransmit seq=101
  S-->>C: ACK 201
```

## 序列号与 ACK

- 每个字节都有序列号
- ACK 表示“下一个期望的字节”
- 累计 ACK：收到 1001，表示 1–1000 都收到了
- 乱序时，接收方可能发重复 ACK

## 重传

触发：

- RTO 超时（指数退避）
- 快速重传：收到 3 个重复 ACK
- SACK：告诉发送方哪些区间已收到

## 窗口

接收窗口 `rwnd` 告诉发送方还能发多少；零窗口表示接收缓冲满。

```bash
ss -ti
```

看 `cwnd`、`rwnd`、`retrans`、`rtt`。

## 证据

```bash
tcpdump -nn -i any 'tcp port 8080'
```

看：

- seq/ack 是否连续
- 是否有重传
- 是否零窗口
- 是否有大量重复 ACK

## 结论

- TCP 可靠是“重传 + 确认 + 排序”的结果，不是魔法
- 丢失不一定意味着拥塞；也可能是链路/网卡/中间设备
- 零窗口是接收方处理不过来
- 重传率高要看 RTT、RTO、SACK 和路径

## 验证

用 `tc netem loss 5%` 在回环/测试网卡注入丢包，观察重传和吞吐；再用 `ss -ti` 看指标。
