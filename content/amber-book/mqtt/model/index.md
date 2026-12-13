---
title: 01 发布/订阅模型
date: 2026-12-13
tags: [mqtt, iot, 琥珀书]
description: broker、client、topic：解耦生产和消费，也把路由责任交给 broker。
---

> **问题**　为什么 MQTT 生产者不需要知道消费者是谁？

```mermaid
flowchart LR
  P[Publisher] --> B[Broker]
  B --> S1[Subscriber A]
  B --> S2[Subscriber B]
```

## 角色

```text
publisher → broker → subscriber
```

- **client**：发布者或订阅者，或两者
- **broker**：维护连接、订阅、路由、会话
- **topic**：分层字符串，不是队列名
- **subscription**：客户端对 topic filter 的兴趣

## 发布/订阅

```bash
mosquitto_sub -h localhost -t 'sensors/+/temp' -v
mosquitto_pub -h localhost -t 'sensors/room1/temp' -m '23.5'
```

发布者只发到 topic；broker 找匹配的订阅者。

## 解耦

- 空间解耦：双方不知道地址
- 时间解耦：可离线（取决于会话/QoS）
- 同步解耦：异步消息

代价：路由、权限、投递语义、运维都转移到 broker。

## 结论

- topic 是路由键，不是持久化队列
- broker 是系统核心，不是无状态转发器
- 解耦不等于可靠；QoS/会话/持久化要单独设计
- 订阅者可能很多，发布者不感知

## 验证

起一个 broker，开两个订阅者，一个发布者；用 `mosquitto_sub -v` 观察 topic 和 payload；再断开订阅者发布，观察是否丢失（QoS 0）。
