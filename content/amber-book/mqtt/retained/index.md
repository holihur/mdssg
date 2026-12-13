---
title: 05 保留消息与 Last Will
date: 2026-12-13
tags: [mqtt, iot, 琥珀书]
description: retained 让新订阅者立即得到当前状态；LWT 通知异常断线。
---

> **问题**　新订阅者上线时，怎么知道设备当前温度，而不是等下一次发布？

```mermaid
sequenceDiagram
  participant P as Publisher
  participant B as Broker
  participant S as New Subscriber
  P->>B: PUBLISH retain=true
  S->>B: SUBSCRIBE
  B-->>S: retained message
```

## Retained

发布时设置 retain：

```bash
mosquitto_pub -t 'sensors/room1/temp' -m '23.5' -r
```

broker 保存该 topic 的最后一条 retained 消息；新订阅者订阅后立即收到。

- retained 消息只有一条，新的覆盖旧的
- 空 payload + retain 可以清除 retained
- retained 不是历史，是“最后状态”
- 大量 retained topic 会占 broker 内存

## Last Will

CONNECT 时设置：

```text
will topic: devices/room1/status
will payload: offline
will qos: 1
will retain: true
```

客户端异常断线（keepalive 超时、网络断）时，broker 发布 will。正常 DISCONNECT 不会触发。

MQTT 5 支持 will delay，避免短暂断线误报。

## 结论

- retained 适合“当前状态”，不适合事件流
- LWT 适合在线/离线状态，不是业务数据
- retained + LWT 组合可做设备影子
- 正常下线要主动发布 offline，不能只靠 will

## 验证

订阅前先发布 retained，确认新订阅者立即收到；杀掉客户端进程，观察 LWT 是否发布。
