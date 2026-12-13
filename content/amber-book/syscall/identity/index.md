---
title: 10 身份、安全与信息
date: 2026-12-13
tags: [linux, syscall, 琥珀书]
description: uid/gid、capabilities、prctl、seccomp、getrandom 的边界。
---

> **问题**　容器里 root 为什么不是主机 root？`setuid` 真的降权了吗？

## getuid / geteuid / getresuid

| 项 | 说明 |
| --- | --- |
| 作用 | 获取真实/有效/保存 uid |
| 能 | 权限判断、审计 |
| 不能 | 不反映 capabilities；不保证后续操作权限 |
| 适合 | 身份展示/决策辅助 |
| 不适合 | 单独作为安全边界 |
| 替代 | `capget`、LSM、内核检查 |

## setuid / setresuid

| 项 | 说明 |
| --- | --- |
| 作用 | 改变进程 uid |
| 能 | 降权/提权（需特权） |
| 不能 | 不自动清理 capabilities；多线程下危险；不能恢复已放弃的权限 |
| 适合 | 启动时降权 |
| 不适合 | 运行中频繁切换 |
| 替代 | capabilities、用户命名空间、单独进程 |

## capget / capset

| 项 | 说明 |
| --- | --- |
| 作用 | 获取/设置线程 capabilities |
| 能 | 细粒度特权（CAP_NET_BIND_SERVICE 等） |
| 不能 | 不是所有权限都能用 cap 表达；仍需正确 drop |
| 适合 | 容器/服务最小权限 |
| 不适合 | 替代完整沙箱 |
| 替代 | seccomp、LSM、非 root 运行 |

## prctl

| 项 | 说明 |
| --- | --- |
| 作用 | 进程/线程控制杂项 |
| 能 | 名称、dumpable、seccomp、no_new_privs、death signal |
| 不能 | 选项多且平台相关；不是统一安全接口 |
| 适合 | 运行时/沙箱启动 |
| 不适合 | 业务逻辑 |
| 替代 | 专用库、systemd 选项 |

## seccomp

| 项 | 说明 |
| --- | --- |
| 作用 | 限制进程可调用的 syscall |
| 能 | 白名单/黑名单、参数过滤、通知 |
| 不能 | 不限制文件内容/网络；过滤器难写；错误会 SIGSYS |
| 适合 | 沙箱、减少攻击面 |
| 不适合 | 替代权限/ACL |
| 替代 | 容器 runtime、Landlock、LSM |

## uname / sysinfo

| 项 | 说明 |
| --- | --- |
| 作用 | 获取内核/系统信息 |
| 能 | 版本、主机名、内存等 |
| 不能 | 不保证字段跨平台；信息可能过时 |
| 适合 | 诊断/兼容性判断 |
| 不适合 | 安全决策 |
| 替代 | `/proc`、`/sys`、专用库 |

## getrandom

| 项 | 说明 |
| --- | --- |
| 作用 | 获取密码学随机字节 |
| 能 | 阻塞/非阻塞、初始化后可信 |
| 不能 | 不是高性能随机数生成器；早期启动可能阻塞 |
| 适合 | 密钥、token、盐 |
| 不适合 | 游戏/模拟（用用户态 PRNG） |
| 替代 | `/dev/urandom`、语言 crypto API |

## getrlimit / setrlimit / prlimit64

| 项 | 说明 |
| --- | --- |
| 作用 | 获取/设置资源上限 |
| 能 | fd、内存、CPU、core 等 |
| 不能 | 不能超过硬限制（非特权）；不是 cgroup 配额 |
| 适合 | 进程自我保护 |
| 不适合 | 容器资源隔离 |
| 替代 | cgroup、systemd、容器 runtime |

## 边界

- root + capabilities 不是完整安全边界
- 降权要同时处理 uid/gid/capabilities/no_new_privs
- seccomp 过滤器错误会导致进程被杀
- 安全决策尽量交给内核 LSM/容器运行时

## 验证

用 `capsh --print` 看当前 capabilities；用 `getrandom` 生成 32 字节；用 `prlimit` 查看进程限制。
