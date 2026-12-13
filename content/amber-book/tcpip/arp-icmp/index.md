---
title: 03 ARP、ICMP 与邻居
date: 2026-12-13
tags: [tcpip, network, 琥珀书]
description: 同一网段怎么找 MAC，ping/traceroute 依赖什么。
---

> **问题**　知道对方 IP，为什么还需要 MAC？

```mermaid
sequenceDiagram
  participant H as Host
  participant G as Gateway
  H->>G: ARP who-has 192.168.1.1
  G-->>H: ARP is-at
  H->>G: ICMP echo request
  G-->>H: ICMP echo reply
```

## ARP

同一广播域内，主机通过 ARP 把 IP 解析成 MAC：

```text
who-has 192.168.1.1 tell 192.168.1.10
is-at aa:bb:cc:dd:ee:ff
```

```bash
ip neigh
arp -n
```

ARP 缓存会过期；过期后重新请求。

## ICMP

- `echo request/reply`：ping
- `destination unreachable`：路由/端口不可达
- `time exceeded`：TTL 减到 0，traceroute 利用它

```bash
ping -c 4 8.8.8.8
traceroute 8.8.8.8
```

## 常见现象

- 能 ping 通但端口不通：ICMP 和 TCP 是两件事
- 同网段不通：ARP/邻居、VLAN、防火墙
- 跨网段不通：路由、NAT、安全组
- `traceroute` 中间跳不回应：ICMP 被限速/过滤，不代表路径断了

## 结论

- ARP 只在本广播域内
- ICMP 不是 TCP 的探针；ping 通不代表服务可用
- TTL 防止环路，也给 traceroute 提供路径信息
- 云环境的安全组可能拦截 ICMP 和 ARP

## 验证

```bash
ip neigh
ping -c 1 192.168.1.1
traceroute -n 8.8.8.8
```

用 `tcpdump -nn arp or icmp` 观察请求/响应。
