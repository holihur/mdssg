---
title: 01 分层与封装
date: 2026-12-13
tags: [tcpip, network, 琥珀书]
description: 应用数据如何经过 TCP、IP、以太网，MTU 在哪里，包和流的区别。
---

> **问题**　一个 HTTP 请求从进程发出后，到网线上之前经过了哪些头？

```mermaid
flowchart LR
  A[HTTP] --> B[TCP]
  B --> C[IP]
  C --> D[Ethernet]
  D --> E[Wire]
```

## 封装

```text
HTTP 请求
  → TCP 段（源/目的端口、seq、ack、flags）
  → IP 包（源/目的 IP、TTL、协议）
  → 以太网帧（源/目的 MAC、EtherType）
```

接收端逐层解封装。每一层只关心自己的头。

## TCP 是流，UDP 是数据报

- TCP 提供字节流：没有消息边界，应用要自己分帧
- UDP 保留数据报边界：一次发送对应一次接收（或丢失）
- IP 提供尽力而为的分组交付，不保证顺序/不重复

## MTU

以太网常见 MTU 1500；IP 头 20，TCP 头 20，MSS 通常 1460。

- 超过 MTU 的 IP 包会分片（IPv4）或由路径 MTU 发现处理
- 分片会增加丢失代价：丢一片，整个包重传
- `ping -M do -s 1472` 可测试路径 MTU（1472 + 8 ICMP + 20 IP = 1500）

## 证据

```bash
ip link show
ip addr show
ss -tan
tcpdump -nn -i any 'tcp port 80'
```

看：

- 接口 MTU
- 连接四元组
- 包长度和 flags

## 结论

- 分层是责任边界，不是性能保证
- TCP 没有消息边界；粘包是应用层问题
- MTU/MSS 影响重传和吞吐
- 抓包是验证“包到底长什么样”的唯一直接方式

## 验证

用 `curl` 访问一个 HTTP 服务，同时 `tcpdump -nn -i any 'tcp port 80'`；找到三次握手和 HTTP 数据段，算出 MSS。
