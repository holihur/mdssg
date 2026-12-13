---
title: 04 主题、通配符与订阅
date: 2026-12-13
tags: [mqtt, iot, 琥珀书]
description: 层级、+、#、$SYS、共享订阅和 ACL。
---

> **问题**　`sensors/+/temp` 和 `sensors/#` 的区别是什么？

```mermaid
flowchart TD
  A[sensors/room1/temp] --> B[sensors/+/temp]
  C[sensors/room2/humidity] --> D[sensors/#]
  B --> E[订阅匹配]
  D --> E
```

## 主题层级

```text
sensors/room1/temp
sensors/room2/temp
```

- `/` 分隔层级
- 大小写敏感
- 空层级合法（`a//b`）
- 不要用 topic 存大 payload

## 通配符

- `+` 匹配一层：`sensors/+/temp`
- `#` 匹配剩余所有层：`sensors/#`，只能放最后
- `$SYS/...` 是 broker 内部主题，普通 `#` 不一定匹配

## 订阅

```bash
mosquitto_sub -h localhost -t 'sensors/+/temp' -q 1 -v
```

- 一个客户端可订阅多个 filter
- 同一消息可能匹配多个订阅；broker 可能只投一次，也可能按订阅投
- MQTT 5 支持共享订阅：`$share/group/topic`，用于负载均衡消费者

## ACL

broker 通常按：

```text
user + topic filter + read/write
```

限制能发布/订阅什么。不要只靠客户端自觉。

## 结论

- 主题设计是 API 设计：层级、命名、版本
- `#` 可能订阅过多，注意成本和权限
- 共享订阅用于多消费者，不是默认
- ACL 必须服务端执行

## 验证

用两个订阅者分别订阅 `+` 和 `#`，发布多层 topic，观察匹配；尝试越权订阅，确认 ACL 拒绝。
