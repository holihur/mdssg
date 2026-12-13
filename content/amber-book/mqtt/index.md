---
title: MQTT：消息与连接
date: 2026-12-13
tags: [mqtt, iot, 琥珀书]
description: broker/client/topic、QoS、会话、保留消息、安全、运维和排障。
---

> MQTT 不是“轻量 HTTP”。它是发布/订阅协议，核心是**连接、主题和交付语义**。

平台示例：MQTT 3.1.1 / 5.0，broker 以 Mosquitto 为例，客户端命令用 `mosquitto_pub/sub`。

## 章节

| # | 章节 | 核心问题 |
| --- | --- | --- |
| 01 | [发布/订阅模型](/posts/amber-book/mqtt/model/) | 为什么生产者不需要知道消费者 |
| 02 | [连接、会话与 Keepalive](/posts/amber-book/mqtt/connect/) | CONNECT/CONNACK 里到底协商了什么 |
| 03 | [QoS 0/1/2](/posts/amber-book/mqtt/qos/) | “至少一次”为什么会重复 |
| 04 | [主题、通配符与订阅](/posts/amber-book/mqtt/topics/) | `+` 和 `#` 的边界在哪 |
| 05 | [保留消息与 Last Will](/posts/amber-book/mqtt/retained/) | 新订阅者如何知道当前状态 |
| 06 | [会话、离线队列与持久化](/posts/amber-book/mqtt/persistence/) | 客户端断线后消息去哪了 |
| 07 | [TLS、认证与 ACL](/posts/amber-book/mqtt/security/) | 谁能连、能发什么、能收什么 |
| 08 | [客户端：重连、退避与幂等](/posts/amber-book/mqtt/client/) | 网络抖动时怎么不丢/不重复 |
| 09 | [Broker 运维与扩展](/posts/amber-book/mqtt/operations/) | 连接数、队列、桥接、集群 |
| 10 | [排障：抓包与指标](/posts/amber-book/mqtt/debugging/) | 消息没到，卡在哪一层 |

从[发布/订阅模型](/posts/amber-book/mqtt/model/)开始。
