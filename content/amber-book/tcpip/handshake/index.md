---
title: 05 TCP 握手、挥手与状态机
date: 2026-12-13
tags: [tcpip, network, 琥珀书]
description: SYN/ACK/FIN/RST 和 TCP 状态：连接到底在什么阶段。
---

> **问题**　连接失败时，怎么判断卡在握手、传输还是关闭？

```mermaid
sequenceDiagram
  participant C as Client
  participant S as Server
  C->>S: SYN(seq=x)
  S-->>C: SYN+ACK(seq=y, ack=x+1)
  C->>S: ACK(ack=y+1)
  Note over C,S: ESTABLISHED
  C->>S: FIN
  S-->>C: ACK
  S-->>C: FIN
  C->>S: ACK
```

## 三次握手

```text
client → SYN(seq=x)                 → server
client ← SYN+ACK(seq=y, ack=x+1)    ← server
client → ACK(ack=y+1)               → server
```

- SYN 消耗一个序列号
- 第三次 ACK 后连接进入 ESTABLISHED
- 握手失败常见：超时、RST、防火墙丢 SYN

## 四次挥手

```text
FIN → ACK → FIN → ACK
```

主动关闭方进入 `TIME_WAIT`，等待 2MSL，确保最后的 ACK 能到达并让旧包消失。

## 状态

```bash
ss -tan
```

常见状态：

- `LISTEN`：服务端监听
- `SYN_SENT`：客户端等 SYN+ACK
- `ESTABLISHED`：已连接
- `FIN_WAIT1/2`、`TIME_WAIT`：主动关闭
- `CLOSE_WAIT`：对端已 FIN，本端还没 close（常见泄漏）
- `LAST_ACK`：等待最后 ACK

## RST

RST 表示强制重置：

- 端口没监听
- 连接状态不匹配
- 应用 `SO_LINGER` 设为 0 后 close
- 中间设备/防火墙重置

## 结论

- 握手看 SYN/SYN-ACK/ACK，关闭看 FIN/ACK
- `CLOSE_WAIT` 堆积通常是应用没 close
- `TIME_WAIT` 是正常状态，不是“端口用完”的唯一原因
- RST 不是“网络不好”，是有人主动重置

## 验证

```bash
ss -tan
tcpdump -nn -i any 'tcp[tcpflags] & (tcp-syn|tcp-fin|tcp-rst) != 0'
```

用 `curl` 访问不存在端口，观察 RST；访问正常服务，观察握手。
