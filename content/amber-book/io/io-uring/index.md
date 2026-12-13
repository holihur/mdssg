---
title: 07 io_uring
date: 2026-12-13
tags: [linux, io, io_uring, 琥珀书]
description: SQ/CQ 共享环、提交/完成、注册缓冲和与 AIO 的区别。
---

> **问题**　io_uring 和 Linux AIO 都是异步 I/O，为什么前者改变了游戏规则？

```mermaid
flowchart LR
  A[User SQ ring] --> B[io_uring_enter]
  B --> C[Kernel executes]
  C --> D[CQ ring]
  D --> E[App consumes CQE]
```

## 共享环

```text
用户态                        内核
SQ ring  ── 提交 SQE ──→  执行操作
CQ ring  ←── 完成 CQE ──  返回结果
```

- `io_uring_setup` 创建环
- `io_uring_enter` 提交/等待
- 可批量提交，减少 syscall
- 支持 read/write、accept、connect、fsync、splice、timeout 等

## 与 AIO 的区别

| 项 | Linux AIO | io_uring |
| --- | --- | --- |
| 文件 | 主要 O_DIRECT | 普通文件/网络/多操作 |
| 提交 | io_submit | SQ ring |
| 完成 | io_getevents | CQ ring |
| 批量 | 有限 | 原生 |
| 生态 | 弱 | liburing、现代运行时 |

## 代码

通常用 liburing：

```c
struct io_uring ring;
io_uring_queue_init(256, &ring, 0);

struct io_uring_sqe *sqe = io_uring_get_sqe(&ring);
io_uring_prep_read(sqe, fd, buf, len, offset);
io_uring_submit(&ring);

struct io_uring_cqe *cqe;
io_uring_wait_cqe(&ring, &cqe);
int res = cqe->res;
io_uring_cqe_seen(&ring, cqe);
```

## 能力

- 注册缓冲区/文件，减少重复映射
- 链式操作（link）
- 超时、取消
- 多 shot accept
- eventfd 通知

## 代价

- 内核版本要求（新特性更严）
- 安全策略/容器 seccomp 可能禁用
- 错误处理/取消/取消竞争复杂
- 不是所有文件系统/操作都同样快
- 需要基准，不要“无脑 io_uring”

## 结论

- io_uring 是完成通知，不是就绪通知
- 它把“提交/完成”做成共享环，减少 syscall
- 文件/网络都能用，但语义差异大
- 旧内核/容器限制要用 epoll + 线程池回退

## 验证

用 liburing 写一个异步读文件；对比同步 read 的吞吐和延迟；用 `strace -c` 看 syscall 次数。
