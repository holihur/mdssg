---
title: 08 XDP 与 TC
date: 2026-12-13
tags: [ebpf, linux, ebpf, 琥珀书]
description: XDP/TC 在包路径的位置、返回值、redirect、校验和与限制。
---

> **问题**　XDP 能丢包，为什么不能直接当 HTTP 防火墙？

## 位置

```mermaid
flowchart LR
  A[网卡] --> B[XDP]
  B --> C[内核网络栈]
  C --> D[TC ingress]
  D --> E[IP/TCP]
  E --> F[Socket]
```

- XDP：驱动收包最早，极快，但看到的只是包
- TC：协议栈更深处，可改包/限速/重定向
- 到 socket 后才是应用数据

## XDP 返回值

| 返回 | 含义 |
| --- | --- |
| `XDP_PASS` | 交给内核 |
| `XDP_DROP` | 丢弃 |
| `XDP_TX` | 从同一网卡发回 |
| `XDP_REDIRECT` | 转到其他网卡/CPU |
| `XDP_ABORTED` | 错误 |

## 示例

```c
SEC("xdp")
int drop_icmp(struct xdp_md *ctx) {
    void *data = (void *)(long)ctx->data;
    void *end = (void *)(long)ctx->data_end;
    struct ethhdr *eth = data;
    if ((void *)(eth + 1) > end) return XDP_PASS;
    if (eth->h_proto != htons(ETH_P_IP)) return XDP_PASS;
    // 解析 IP/ICMP，边界检查后 DROP
    return XDP_DROP;
}
```

## 限制

- 需要驱动/网卡支持；容器/云环境常不可用
- 不能做 TCP 重组/HTTP 解析
- 包边界必须检查
- checksum/分片/GSO 要理解
- XDP 程序不能睡眠，不能随便调用 helper
- 重定向需要目标网卡/CPU 配置

## 结论

- XDP 适合 DDoS 清洗、简单过滤、负载均衡
- TC 适合更复杂的包处理
- 不要用 XDP 做应用层策略
- 先确认部署环境支持

## 验证

在测试网卡加载 XDP 程序，用 `ip link set dev eth0 xdp obj prog.o sec xdp`；用 `bpftool net` 查看 attach。
