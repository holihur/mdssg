---
title: 04 UDP：数据报边界
date: 2026-12-13
tags: [tcpip, network, 琥珀书]
description: UDP 保留边界、不保证交付；DNS/QUIC 为什么选它。
---

> **问题**　为什么 UDP 不会“粘包”，但仍然可能丢数据？

```mermaid
sequenceDiagram
  participant C as Client
  participant S as Server
  C->>S: datagram 1
  C->>S: datagram 2
  Note over C,S: 可能丢失、乱序、重复
  S-->>C: datagram reply
```

## 特性

- 无连接：直接 `sendto`
- 保留消息边界：一次发送对应一个数据报
- 不重传、不排序、不去重
- 有校验和（IPv4 可选，IPv6 强制）
- 可能乱序、重复、丢失

## 代码

```c
int fd = socket(AF_INET, SOCK_DGRAM, 0);
struct sockaddr_in addr = {...};
sendto(fd, buf, len, 0, (struct sockaddr *)&addr, sizeof addr);

struct sockaddr_in peer;
socklen_t plen = sizeof peer;
ssize_t n = recvfrom(fd, buf, sizeof buf, 0,
                     (struct sockaddr *)&peer, &plen);
```

## 大小

- UDP 长度字段 16 位，理论上最多 65535 字节（含头）
- 超过路径 MTU 会分片；丢一片整个数据报丢失
- 应用层通常限制在 1200–1400 字节，避免分片

## 使用场景

- DNS：小请求/响应，自己重试
- QUIC：在 UDP 上实现可靠、拥塞控制、多路复用
- 实时音视频：宁可丢包，不要卡顿
- 游戏：状态同步，旧包可丢

## 结论

- UDP 不保证交付，可靠性要应用自己做
- 保留边界不等于可靠
- 大 UDP 包会分片，代价高
- 需要可靠 + 低延迟时，QUIC 是折中，不是“UDP 更快”

## 验证

用 `nc -u` 或写一个 UDP echo；故意发 2000 字节，观察分片/丢失。用 `tcpdump -nn udp` 看数据报边界。
