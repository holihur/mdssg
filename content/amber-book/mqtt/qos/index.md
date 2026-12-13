---
title: 03 QoS 0/1/2
date: 2026-12-13
tags: [mqtt, iot, 琥珀书]
description: 至多一次、至少一次、恰好一次；重复、幂等和 broker 的确认流程。
---

> **问题**　QoS 1 保证“至少一次”，为什么消费者会收到重复消息？

```mermaid
sequenceDiagram
  participant P as Publisher
  participant B as Broker
  participant S as Subscriber
  P->>B: PUBLISH QoS2(id)
  B-->>P: PUBREC
  P->>B: PUBREL
  B-->>P: PUBCOMP
  B->>S: PUBLISH QoS2(id)
  S-->>B: PUBREC
  B->>S: PUBREL
  S-->>B: PUBCOMP
```

## 三个级别

| QoS | 语义 | 代价 |
| --- | --- | --- |
| 0 | 至多一次，可能丢 | 最低 |
| 1 | 至少一次，可能重复 | PUBACK |
| 2 | 恰好一次，协议层去重 | 四次握手、状态更多 |

## QoS 1

```text
PUBLISH(qos1, packet id) → broker
broker → PUBACK
```

如果 PUBACK 丢失，发布者重发；broker 可能已经投递过，所以订阅者可能重复收到。

## QoS 2

```text
PUBLISH → PUBREC → PUBREL → PUBCOMP
```

broker 和客户端都保存 packet id 状态，避免重复投递。代价是内存/状态和往返。

## 结论

- QoS 是**投递语义**，不是业务幂等
- QoS 1 消费者必须能处理重复
- QoS 2 也不是端到端业务事务
- 端到端可靠性 = QoS + 持久化 + 幂等键 + 业务确认
- QoS 越高，吞吐/延迟成本越高

## 验证

用 QoS 1 发布，订阅端故意慢/断线，观察重复；用 QoS 2 对比抓包中的 PUBREC/PUBREL/PUBCOMP。
