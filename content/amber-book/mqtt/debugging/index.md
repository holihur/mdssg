---
title: 10 排障：抓包与指标
date: 2026-12-13
tags: [mqtt, iot, 琥珀书]
description: 消息没到：连接、订阅、ACL、QoS、会话、broker 队列逐层排查。
---

> **问题**　发布成功，订阅端没收到，问题在哪一层？

```mermaid
flowchart TD
  A[没收到消息] --> B{TCP 连接?}
  B -->|no| C[网络/DNS]
  B -->|yes| D{CONNECT?}
  D -->|no| E[认证/协议]
  D -->|yes| F{SUBSCRIBE?}
  F -->|no| G[topic/ACL]
  F -->|yes| H{QoS/会话?}
  H --> I[抓包/日志]
```

## 顺序

```text
TCP 连接 → MQTT CONNECT/CONNACK → SUBSCRIBE/SUBACK
→ PUBLISH → broker 路由 → 订阅端 → ACK/业务处理
```

## 工具

```bash
mosquitto_sub -h broker -t '#' -v -q 1
mosquitto_pub -h broker -t 'test' -m 'hello' -q 1 -d
tcpdump -nn -i any 'tcp port 1883'
```

- `-d` 打印 MQTT 报文
- 订阅 `#` 验证 broker 是否转发（注意 ACL）
- 抓包看 CONNECT/SUBSCRIBE/PUBLISH 和 ACK

## 常见原因

- client id 冲突，旧连接被踢
- 订阅 topic 不匹配（层级/通配符）
- ACL 拒绝，但客户端没检查 SUBACK
- QoS 0 在断线时丢失
- clean session 清掉了订阅
- retained 为空/过期
- broker 队列满，消息被丢

## 结论

- 先确认连接和订阅，再确认发布
- SUBACK/PUBACK 的返回码要看
- 抓包能区分“没发”“没收到”“被拒绝”
- 监控 + 日志 + 抓包一起用

## 验证

构造一个订阅端 topic 拼错、ACL 拒绝、QoS 0 断线三个场景，用 `-d` 和 tcpdump 分别定位。
