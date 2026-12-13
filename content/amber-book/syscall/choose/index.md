---
title: 11 该不该直接调用
date: 2026-12-13
tags: [linux, syscall, 琥珀书]
description: libc、vDSO、io_uring、语言运行时：什么时候绕过系统调用包装。
---

> **问题**　既然能 `syscall()`，为什么大多数代码不该直接调用？

## 直接 syscall 的代价

- 不可移植：架构/内核/ABI 差异
- 绕过 libc：错误处理、取消点、线程安全、缓存可能缺失
- 参数结构体容易错：版本、大小、对齐
- 新 syscall 在旧内核返回 ENOSYS
- 容器 seccomp 可能直接杀进程

## libc 包装

| 场景 | 建议 |
| --- | --- |
| 普通文件/网络/进程 | 用 libc/POSIX |
| 新 syscall（openat2、clone3） | 先查 libc 是否封装；没有再用 `syscall` |
| 性能敏感时钟 | libc 通常已用 vDSO |
| 跨平台库 | 用抽象层，不直接 syscall |

## vDSO

`clock_gettime`、`gettimeofday`、`time` 常由 vDSO 在用户态完成，不真正进内核。自己 `syscall(SYS_clock_gettime)` 可能更慢。

## io_uring

| 项 | 说明 |
| --- | --- |
| 作用 | 共享环形队列提交/完成 I/O |
| 能 | 批量、异步、减少 syscall |
| 不能 | 不是所有操作都支持；内核版本/安全策略限制；调试复杂 |
| 适合 | 高吞吐文件/网络 |
| 不适合 | 简单 CLI、小流量 |
| 替代 | epoll + 非阻塞、线程池 |

## 语言运行时

Go/Rust/Python 的 netpoller、线程、文件 API 已经封装了 syscall。直接绕过会破坏：

- 调度器（阻塞整个线程）
- 取消/超时
- 运行时统计
- 跨平台

## 决策表

| 需求 | 选择 |
| --- | --- |
| 业务 I/O | 语言标准库 |
| 新内核特性 | libc 封装优先，其次 raw syscall |
| 高吞吐 I/O | io_uring / epoll，先测量 |
| 可移植 | POSIX/libc |
| 调试/教学 | `strace` 看 syscall，不一定要写 |

## 结论

- 系统调用是边界，不是日常 API
- 先找 libc/语言运行时封装
- 直接 syscall 要有明确理由和回退
- 任何优化都要有基准

## 验证

用 `strace -c` 统计一个程序的 syscall 分布；对比 `clock_gettime` 直接 syscall 与 libc 的耗时。
