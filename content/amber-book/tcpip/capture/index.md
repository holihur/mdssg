---
title: 09 抓包：tcpdump 与 Wireshark
date: 2026-12-13
tags: [tcpip, network, 琥珀书]
description: 过滤器、抓包点、follow stream 和“包到底丢在哪”。
---

> **问题**　日志说超时，服务说没收到，怎么证明包到了哪里？

```mermaid
flowchart LR
  A[复现问题] --> B[选择抓包点]
  B --> C[tcpdump filter]
  C --> D[pcap]
  D --> E[Wireshark]
  E --> F[seq/ack/RST/窗口]
```

## tcpdump

```bash
tcpdump -nn -i any -s 0 -w /tmp/cap.pcap 'tcp port 8080'
tcpdump -nn -r /tmp/cap.pcap 'tcp[tcpflags] & tcp-rst != 0'
```

- `-nn` 不解析主机/端口名
- `-s 0` 抓完整包
- `-i any` 所有接口（Linux cooked capture）
- `-w` 写 pcap，供 Wireshark 分析

## 常用过滤

```text
host 10.0.0.5
net 10.0.0.0/24
port 443
tcp port 80 and host 10.0.0.5
tcp[tcpflags] & (tcp-syn|tcp-fin|tcp-rst) != 0
```

## Wireshark

- Follow TCP Stream：看应用层字节流
- Statistics → TCP Stream Graphs：吞吐、RTT、窗口
- Expert Info：重传、零窗口、RST
- 解码为 HTTP/TLS/MQTT（端口或 Decode As）

## 抓包点

- 本机 `any`：可能看到发出/收到的包
- 网卡：避开 loopback 差异
- 容器：在容器网络命名空间抓，或抓 veth
- 交换机镜像/TAP：真实现场

## 结论

- 抓包是证据，不是猜测
- 先抓两端，再抓中间
- 看 seq/ack、重传、RST、窗口
- 加密流量仍能看握手、时序、RST、TLS alert

## 验证

抓一次 `curl` 请求，用 Wireshark 找到三次握手、HTTP 请求、响应、FIN；导出 follow stream。
