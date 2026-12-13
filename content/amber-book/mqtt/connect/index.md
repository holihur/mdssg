---
title: 02 连接、会话与 Keepalive
date: 2026-12-13
tags: [mqtt, iot, 琥珀书]
description: CONNECT/CONNACK、client id、clean start、keepalive、Last Will。
---

> **问题**　客户端断线后，broker 怎么知道它死了？

```mermaid
sequenceDiagram
  participant C as Client
  participant B as Broker
  C->>B: CONNECT(client id, keepalive, will)
  B-->>C: CONNACK(session present, code)
  loop Keepalive
    C->>B: PINGREQ
    B-->>C: PINGRESP
  end
```

## CONNECT

关键字段：

- protocol name/version（MQTT 3.1.1 / 5.0）
- client id
- clean session / clean start
- keepalive（秒）
- username/password
- will topic/payload/QoS/retain
- MQTT 5：session expiry、receive maximum、maximum packet size

## CONNACK

返回：

- session present
- return code（accepted、bad credentials、not authorized 等）

## Keepalive

客户端在 keepalive 内必须发 PINGREQ 或业务包；broker 超过 1.5×keepalive 没收到就断开。

- 太短：频繁心跳、耗电
- 太长：死连接发现慢
- 移动网络/NAT 超时通常小于 broker 默认值

## 会话

- clean start = true：丢弃旧会话
- clean start = false：恢复订阅和离线消息（取决于 broker 持久化）
- MQTT 5 用 session expiry interval 控制保留时间

## 结论

- client id 必须稳定，否则会话无法恢复
- keepalive 要小于 NAT/负载均衡的空闲超时
- Last Will 用于异常断线通知，不是正常下线
- clean start 与持久化要一起设计

## 验证

用 `mosquitto_sub -i fixed-id -c` 断线重连，观察 session present；用 `tcpdump` 看 PINGREQ/PINGRESP。
