---
title: 10 排障：RST、超时、TIME_WAIT
date: 2026-12-13
tags: [tcpip, network, 琥珀书]
description: 按层排查：DNS、路由、端口、握手、TLS、应用；不要先调内核参数。
---

> **问题**　`curl` 失败，怎么在 5 分钟内定位到层？

```mermaid
flowchart TD
  A[连接失败] --> B{DNS 解析?}
  B -->|失败| C[DNS]
  B -->|成功| D{端口可达?}
  D -->|拒绝| E[RST/监听]
  D -->|超时| F[路由/安全组]
  D -->|可达| G{TLS/应用?}
  G -->|失败| H[证书/协议]
  G -->|成功| I[应用错误]
```

## 顺序

```text
DNS → 路由 → 端口可达 → TCP 握手 → TLS → 应用响应
```

## 工具

```bash
dig +short example.com
ip route get 203.0.113.10
nc -vz example.com 443
curl -v --connect-timeout 3 https://example.com/
ss -tan
tcpdump -nn -i any 'host example.com'
```

## 常见症状

| 现象 | 可能原因 |
| --- | --- |
| 解析失败 | DNS、`/etc/resolv.conf`、搜索域 |
| `Connection refused` | 端口没监听、防火墙 RST |
| 连接超时 | 路由/安全组丢包、SYN 没到 |
| 握手后立刻 RST | 服务端拒绝、TLS 配置、协议不匹配 |
| `TIME_WAIT` 多 | 主动关闭多，正常；看端口耗尽/复用 |
| `CLOSE_WAIT` 多 | 应用没 close，fd 泄漏 |
| TLS 失败 | 证书、SNI、时间、协议版本 |

## 不要先做

- 改 `somaxconn`、`tcp_tw_reuse` 之前先确认瓶颈
- 把 `TIME_WAIT` 当故障；它是 TCP 正常状态
- 只看应用日志，不看包

## 结论

- 按层排除，每层要有证据
- RST 和超时是不同问题
- `TIME_WAIT` 通常不是根因；`CLOSE_WAIT` 更可疑
- 抓包能区分“没到”“到了被拒”“到了没回”

## 验证

对一个失败连接，记录 DNS、路由、`nc`、`curl -v`、`ss`、`tcpdump` 的结果，写出卡在哪一层。
