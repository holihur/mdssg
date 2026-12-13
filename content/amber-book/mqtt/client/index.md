---
title: 08 客户端：重连、退避与幂等
date: 2026-12-13
tags: [mqtt, iot, 琥珀书]
description: 断线重连、指数退避、inflight 限制、重复消息和业务确认。
---

> **问题**　网络抖动时，客户端怎样不把 broker 打垮，也不丢关键消息？

```mermaid
flowchart TD
  A[connect] --> B{success?}
  B -->|no| C[backoff]
  C --> A
  B -->|yes| D[subscribe]
  D --> E[on_message]
  E --> F{ack?}
  F -->|yes| G[process]
  F -->|no| E
```

## 重连

- 固定 client id + 持久会话
- 指数退避 + 抖动：1s、2s、4s… 上限 30s
- 重连后重新订阅（如果会话没恢复）
- 避免所有设备同一秒重连

## Inflight

限制同时未确认的 QoS 1/2 消息数：

- 过多：内存/状态膨胀
- 过少：吞吐低
- 与 broker 的 receive maximum 配合

## 幂等

QoS 1 会重复，业务要有幂等键：

```text
message id / device id + seq / 业务唯一键
```

消费者去重表要有过期策略。

## 代码结构

```text
connect loop
  → on_connect: subscribe
  → on_message: validate → enqueue → ack
  → on_disconnect: backoff → reconnect
```

不要在回调里做长时间阻塞；把工作交给有界队列。

## 结论

- 重连要退避，不要忙等
- QoS 1 消费者必须幂等
- 订阅要在连接恢复后确认
- 回调要快，重活交给 worker
- 监控重连次数、inflight、丢弃数

## 验证

用 `tc`/防火墙断开 broker，观察客户端退避曲线；重复投递同一条消息，确认业务只处理一次。
