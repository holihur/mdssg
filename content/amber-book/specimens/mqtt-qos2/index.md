---
title: 翻车 003｜弱网下的 MQTT QoS 2
date: 2026-12-13
tags: [mqtt, tcpip, 翻车, 琥珀书]
description: 订阅者已经收到消息，发布者却因 PUBCOMP 丢失超时；QoS 2 不是业务幂等。
---

> **翻车 #003**　被击穿的判断：**“QoS 2 保证恰好一次，弱网也没问题。”**

QoS 2 保证的是协议会话内的交付语义。它不保证：

- 发布者能在超时前收到 PUBCOMP
- 应用重试不会重复执行业务
- broker 重启/会话过期后状态还在
- 消费者不会在处理完、确认前崩溃

## 反例

用 Mosquitto 加一个定向丢帧代理：只丢弃 broker → client 的 `PUBCOMP`（MQTT type 7）。

```bash
mosquitto -p 1883 -v
python3 proxy.py 7 b2c
```

订阅：

```bash
mosquitto_sub -p 1884 -t 'weak/test' -q 2 -C 1 -v
```

发布：

```bash
timeout 4 mosquitto_pub -p 1884 -t 'weak/test' -m 'hello-qos2' -q 2 -d
echo "exit=$?"
```

## 证据

订阅端：

```text
weak/test hello-qos2
```

发布端：

```text
exit=124
```

代理日志：

```text
c2b type=3 PUBLISH      # 发布者 → broker
b2c type=5 PUBREC       # broker → 发布者
c2b type=6 PUBREL       # 发布者 → broker
b2c type=3 PUBLISH      # broker → 订阅者
b2c type=7 PUBCOMP drop=True
c2b type=5 PUBREC       # 订阅者 → broker
b2c type=6 PUBREL       # broker → 订阅者
c2b type=7 PUBCOMP      # 订阅者 → broker
```

关键事实：

- **订阅者已经收到消息**
- **发布者没有收到 PUBCOMP，超时退出**
- 如果发布者按业务逻辑“失败重试”，同一业务可能被执行两次

## 解剖

QoS 2 的四次握手：

```text
PUBLISH → PUBREC → PUBREL → PUBCOMP
```

- 丢 `PUBREC`：发布者重发 PUBLISH
- 丢 `PUBREL`：发布者重发 PUBREL，broker 可能重发 PUBREC
- 丢 `PUBCOMP`：发布者不知道 broker 是否完成，只能重发 PUBREL 或超时
- 会话丢失：broker/客户端重启、clean start、session expiry，状态不再

在弱网里，这些不是“极端情况”，而是：

- 超时预算被 RTT/重传吃掉
- inflight 队列堆积
- 发布者认为失败，消费者认为成功
- 应用层重试放大重复

## 修复

1. **业务幂等键**：每条消息带 `message_id`/`idempotency_key`
2. **发布者 outbox**：先落库，再发布，收到 PUBCOMP 后标记完成
3. **消费者去重表**：处理前查 key，处理后记录，按 TTL 清理
4. **会话持久化**：固定 client id、clean start=false、合理 session expiry
5. **超时/重试预算**：区分“协议重试”和“业务重试”
6. **业务确认**：QoS 2 只保证到 broker，业务完成要有自己的 ACK

## 边界

- 丢 PUBCOMP 时，消息可能已经投递；这是“确认丢失”，不是“消息丢失”
- 丢 PUBREL 可能让投递停住；不同 broker 的转发时机可能不同
- QoS 2 不能替代数据库事务/幂等
- 弱网模拟应同时看延迟、丢包、重排，不只丢一帧

## 验证

用 `proxy.py` 丢弃 PUBCOMP，观察发布者超时、订阅者收到；再用业务重试复现重复。

代码在 `specimens/mqtt-qos2/`：

```bash
cd specimens/mqtt-qos2
python3 proxy.py 7 b2c
```

结论：**QoS 2 保证协议内的 exactly-once 状态机，不保证业务操作的 exactly-once。**
