---
title: iptables：规则、连接与 NAT
date: 2026-12-13
tags: [linux, network, iptables, 琥珀书]
description: 表/链、包路径、conntrack、NAT、Docker 和排障：iptables 能做什么、不能做什么。
---

> **问题**　一条 `iptables -A INPUT -j DROP` 为什么可能把自己锁在门外？包到底在哪张表被处理？

## 包怎么走

```mermaid
flowchart LR
  A[网卡进入] --> B[PREROUTING<br/>raw/mangle/nat]
  B --> C{目的地址是本机?}
  C -->|是| D[INPUT<br/>mangle/filter/security]
  D --> E[本地进程]
  E --> F[OUTPUT<br/>raw/mangle/nat/filter]
  C -->|否| G[FORWARD<br/>mangle/filter]
  F --> H[POSTROUTING<br/>mangle/nat]
  G --> H
  H --> I[发出]
```

关键：

- **PREROUTING** 在路由前，DNAT 常在这里
- **INPUT** 是到本机的包
- **FORWARD** 是经过本机转发的包
- **OUTPUT** 是本机进程发出的包
- **POSTROUTING** 在路由后，SNAT/MASQUERADE 常在这里

## 四张表

| 表 | 用途 | 常见链 |
| --- | --- | --- |
| `filter` | 允许/拒绝 | INPUT、FORWARD、OUTPUT |
| `nat` | 地址/端口转换 | PREROUTING、POSTROUTING、OUTPUT |
| `mangle` | 改 TTL/TOS/MARK 等 | 五个链 |
| `raw` | 绕过 conntrack | PREROUTING、OUTPUT |

日常 90% 的规则在 `filter` 和 `nat`。

## 最小可用规则

先允许回环和已建立连接，再开放必要端口，最后默认拒绝：

```bash
iptables -F
iptables -P INPUT DROP
iptables -P FORWARD DROP
iptables -P OUTPUT ACCEPT

iptables -A INPUT -i lo -j ACCEPT
iptables -A INPUT -m conntrack --ctstate ESTABLISHED,RELATED -j ACCEPT
iptables -A INPUT -p tcp --dport 22 -j ACCEPT
iptables -A INPUT -p tcp --dport 80 -j ACCEPT
iptables -A INPUT -p tcp --dport 443 -j ACCEPT
iptables -A INPUT -p icmp --icmp-type echo-request -j ACCEPT
```

注意：

- `-P INPUT DROP` 前必须先允许 SSH/管理通道，否则会断线
- `ESTABLISHED,RELATED` 让返回流量通过
- `-F` 只清当前表，不保存；重启会丢
- 生产用 `iptables-apply` 或带超时的脚本，避免锁死

## NAT

### SNAT / MASQUERADE

```bash
sysctl -w net.ipv4.ip_forward=1
iptables -t nat -A POSTROUTING -s 10.0.0.0/24 -o eth0 -j MASQUERADE
```

- `MASQUERADE` 自动取出口地址，适合动态 IP
- 固定公网 IP 用 `SNAT --to-source`
- 必须开启 `ip_forward`
- 还要允许 FORWARD 流量

### DNAT

```bash
iptables -t nat -A PREROUTING -p tcp --dport 8080 \
  -j DNAT --to-destination 10.0.0.5:80
```

外部访问 `:8080` 转到内网 `10.0.0.5:80`。返回路径依赖 conntrack 自动反向 NAT。

```mermaid
sequenceDiagram
  participant C as Client
  participant G as Gateway
  participant S as Backend
  C->>G: TCP :8080
  G->>S: DNAT -> :80
  S-->>G: reply
  G-->>C: conntrack 反向转换
```

## conntrack

```bash
conntrack -L
iptables -A INPUT -m conntrack --ctstate INVALID -j DROP
```

常见状态：

- `NEW`：新连接
- `ESTABLISHED`：已建立
- `RELATED`：关联连接（如 FTP data、ICMP error）
- `INVALID`：无法识别/异常

NAT 依赖 conntrack；表满会丢新连接：

```bash
sysctl net.netfilter.nf_conntrack_max
```

## Docker 与 K8s

Docker 会插入 `DOCKER`、`DOCKER-USER` 等链，并可能改 FORWARD 策略。

- 自定义规则放 **DOCKER-USER**，不要直接改 DOCKER 链
- 不要 `iptables -F` 一把清空，可能破坏容器网络
- K8s 的 Service/NetworkPolicy 可能由 kube-proxy/eBPF 管理
- 容器内看到的是 namespace 里的规则，不是宿主全部规则

## 排障

```bash
iptables -t filter -L -n -v --line-numbers
iptables -t nat -L -n -v
conntrack -L
ss -tan
tcpdump -nn -i any 'tcp port 8080'
```

看：

- 计数器是否增长（规则是否命中）
- 包到达哪条链
- conntrack 是否有状态
- 是否被 DROP 而不是 REJECT

临时日志：

```bash
iptables -I INPUT 1 -p tcp --dport 8080 -j LOG --log-prefix 'IN8080: '
```

日志会进内核日志；不要在高流量路径长期开启。

## 持久化

```bash
iptables-save > /etc/iptables/rules.v4
iptables-restore < /etc/iptables/rules.v4
```

或用 `netfilter-persistent`/发行版服务。`iptables` 命令本身不持久化。

## 不能做什么

- 不是应用层防火墙：看不懂 HTTP/JSON
- 不是 DPI/IDS：不做内容检测
- NAT 不是安全边界：只是地址转换
- 不能替代 TLS/认证/ACL
- 不能保证高可用：规则要随节点/编排同步

## 替代

| 场景 | 选择 |
| --- | --- |
| 新项目 | nftables |
| 简单主机防火墙 | ufw/firewalld |
| 云环境 | 安全组/网络 ACL |
| 高性能/可编程 | eBPF/XDP、Cilium |
| 容器编排 | NetworkPolicy/CNI |

## 验证

在测试机：

```bash
iptables -L -n -v
iptables -t nat -L -n -v
conntrack -L
```

用 `curl` 访问 8080，观察 DNAT 计数器；删除规则后确认恢复。不要在远程 SSH 会话里直接 `-P INPUT DROP`。
