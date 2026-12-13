---
title: TCP/IP：协议与网络
date: 2026-12-13
tags: [tcpip, network, 琥珀书]
description: 从封装、IP、TCP 状态机到抓包和排障：网络不是“能 ping 通”这么简单。
---

> 网络问题不能靠猜。要看包、看状态、看内核计数器。

平台：Linux；示例以 IPv4/TCP 为主，IPv6 只讲差异。

## 章节

| # | 章节 | 核心问题 |
| --- | --- | --- |
| 01 | [分层与封装](/posts/amber-book/tcpip/layers/) | 一个 HTTP 请求怎么变成以太网帧 |
| 02 | [IP 地址、子网与路由](/posts/amber-book/tcpip/addressing/) | 包到底从哪张表、哪个接口出去 |
| 03 | [ARP、ICMP 与邻居](/posts/amber-book/tcpip/arp-icmp/) | 同一网段怎么找到 MAC，TTL 怎么工作 |
| 04 | [UDP：数据报边界](/posts/amber-book/tcpip/udp/) | 为什么 UDP 不会粘包，但会丢包 |
| 05 | [TCP 握手、挥手与状态机](/posts/amber-book/tcpip/handshake/) | SYN/ACK/FIN/RST 分别意味着什么 |
| 06 | [TCP 可靠性：序列号与重传](/posts/amber-book/tcpip/reliability/) | 丢包后内核怎么补 |
| 07 | [拥塞控制与 RTT](/posts/amber-book/tcpip/congestion/) | 为什么带宽够，速度还是慢 |
| 08 | [Socket 编程：阻塞、非阻塞与 epoll](/posts/amber-book/tcpip/sockets/) | 一个连接从 socket 到 accept 的路径 |
| 09 | [抓包：tcpdump 与 Wireshark](/posts/amber-book/tcpip/capture/) | 怎样证明包真的丢了 |
| 10 | [排障：RST、超时、TIME_WAIT](/posts/amber-book/tcpip/troubleshooting/) | 连接失败到底卡在哪一层 |
| 11 | [性能：BDP、缓冲与 Nagle](/posts/amber-book/tcpip/performance/) | 延迟和吞吐由什么决定 |
| 12 | [项目：TCP 回显服务器](/posts/amber-book/tcpip/project/) | 写一个能压测、能退出的服务器 |

## 读法

```text
现象 → 抓包/状态 → 协议层 → 内核参数 → 结论
```

不要一上来调 `sysctl`。先确认包有没有到、连接在什么状态、谁先发 RST。

延伸：[iptables：规则、连接与 NAT](/posts/amber-book/iptables/)。

从[分层与封装](/posts/amber-book/tcpip/layers/)开始。
