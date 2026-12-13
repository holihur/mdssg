---
title: 06 会话、离线队列与持久化
date: 2026-12-13
tags: [mqtt, iot, 琥珀书]
description: clean session、session expiry、离线消息、队列上限和 broker 持久化。
---

> **问题**　客户端断线 10 分钟，QoS 1 消息还在吗？

```mermaid
flowchart LR
  A[Client offline] --> B{Persistent session?}
  B -->|no| C[message dropped]
  B -->|yes| D[broker queue]
  D --> E[reconnect]
  E --> F[deliver queued]
```

## 取决于

1. 客户端是否使用持久会话（clean start=false）
2. broker 是否持久化会话/消息
3. 订阅 QoS 和消息 QoS
4. broker 的队列上限/过期策略

## 会话状态

- 订阅列表
- 未确认的 QoS 1/2 消息
- 离线期间排队的消息
- MQTT 5：session expiry interval、receive maximum

## Broker 配置

Mosquitto 示例：

```conf
persistence true
persistence_location /var/lib/mosquitto/
max_queued_messages 1000
message_expiry_interval 3600
```

- 队列有上限；满了会丢新消息或旧消息
- 持久化到磁盘会影响吞吐
- 集群/桥接会引入重复和顺序问题

## 结论

- “离线不丢”不是 MQTT 默认，是会话 + 持久化 + 队列策略共同保证
- 队列必须有限制，否则 broker 会 OOM
- QoS 1 仍可能重复；消费者要幂等
- 顺序在单 topic/单客户端内通常保留；跨 topic 不保证

## 验证

订阅 QoS 1 后断线，发布消息，重连观察是否收到；改 `max_queued_messages` 和 clean start，比较差异。
