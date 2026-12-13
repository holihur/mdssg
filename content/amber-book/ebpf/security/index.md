---
title: 09 安全与权限
date: 2026-12-13
tags: [ebpf, linux, 琥珀书]
description: CAP_BPF、unprivileged_bpf_disabled、LSM、验证器和侧信道。
---

> **问题**　eBPF 能读内核内存，为什么还说它比内核模块安全？

## 权限

- 加载程序通常需要 `CAP_BPF` + `CAP_PERFMON`（或 `CAP_SYS_ADMIN`）
- `kernel.unprivileged_bpf_disabled=1` 禁止非特权加载
- map 创建/程序 attach 也受权限和 LSM 限制
- 容器需要显式 capability，默认没有

```bash
sysctl kernel.unprivileged_bpf_disabled
capsh --print | grep cap_bpf
```

## 安全边界

- 验证器保证内存安全/终止性，不保证逻辑正确
- 不能防止恶意程序消耗 CPU/内存
- 不能防止侧信道（cache/timing）
- LSM eBPF 可以写策略，但策略本身可能错
- 加载器/供应链也是攻击面

## 攻击面

- 验证器漏洞（历史上有）
-  helper 误用/越权
-  map 泄漏敏感数据
-  XDP/TC 程序绕过审计
-  非特权用户探测内核

## 生产规则

1. 关闭 unprivileged BPF
2. 最小 capability，独立用户/容器
3. 程序签名/校验，限制来源
4. 限制 map 大小/事件速率
5. 监控加载/attach 事件
6. 版本升级前测试验证器行为

## 结论

- eBPF 比内核模块可控，但不是零风险
- 验证器是内存安全，不是业务安全
- 权限、供应链、侧信道都要考虑
- 生产默认最小权限

## 验证

检查 `unprivileged_bpf_disabled`、当前 capabilities；尝试无权限加载，确认被拒绝。
