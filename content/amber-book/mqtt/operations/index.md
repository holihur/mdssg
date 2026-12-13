---
title: 09 Broker 运维与扩展
date: 2026-12-13
tags: [mqtt, iot, 琥珀书]
description: 连接数、队列、保留消息、桥接、集群和监控。
---

> **问题**　10 万台设备在线，broker 先撑不住的是 CPU、内存还是 fd？

```mermaid
flowchart LR
  A[连接] --> B[ACL/会话]
  B --> C[路由]
  C --> D[队列/保留消息]
  D --> E[持久化/桥接]
  E --> F[监控]
```

## 资源

- 连接数：fd、TLS 内存、会话状态
- 消息速率：路由、ACL、持久化
- 队列：离线消息、QoS inflight
- retained：每个 topic 一条，数量可能巨大
- TLS 握手：CPU

## 配置

```conf
max_connections -1
max_queued_messages 1000
max_inflight_messages 20
persistence true
```

按内存和业务 SLA 调，不要照抄。

## 桥接/集群

- bridge：两个 broker 之间转发主题
- 集群：共享订阅/复制，取决于 broker
- 跨地域：延迟、重复、顺序
- 不要假设 MQTT 集群天然强一致

## 监控

- 连接数、认证失败
- 发布/订阅速率
- 队列长度、丢弃数
- retained 数量
- TLS 握手失败
- broker 内存/fd

## 结论

- 先找瓶颈资源，再扩容
- 队列和 retained 是常见内存杀手
- 桥接/集群会改变投递语义
- 监控要能区分“设备断线”和“broker 过载”

## 验证

用 `mosquitto_sub`/压测工具模拟连接和发布；观察 broker 内存、fd、队列；逐步加连接找到拐点。
