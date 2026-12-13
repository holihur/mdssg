---
title: 01 五种 I/O 模型
date: 2026-12-13
tags: [linux, io, 琥珀书]
description: 阻塞、非阻塞、多路复用、信号驱动、异步 I/O 的区别。
---

> **问题**　“非阻塞”和“异步”是同一件事吗？

不是。非阻塞只改变“等不到时怎么办”；异步改变“谁来搬数据、什么时候通知”。

```mermaid
flowchart LR
  A[应用发起 I/O] --> B{等待方式}
  B -->|阻塞| C[进程睡眠]
  B -->|非阻塞| D[立即返回 EAGAIN]
  B -->|多路复用| E[select/poll/epoll 等就绪]
  B -->|信号驱动| F[SIGIO 通知]
  B -->|异步| G[内核完成后通知]
```

| 模型 | 等待 | 数据拷贝 | 典型 |
| --- | --- | --- | --- |
| 阻塞 | 进程睡眠 | 应用调用 read 时 | 默认 socket |
| 非阻塞 | 轮询 | 应用调用 read 时 | O_NONBLOCK |
| 多路复用 | 等多个 fd 就绪 | 应用再 read | select/poll/epoll |
| 信号驱动 | SIGIO | 应用再 read | 少见 |
| 异步 | 内核完成 | 内核完成 | AIO/io_uring |

## 就绪 vs 完成

`epoll` 告诉你“可读”，不保证 `read` 一定拿到完整数据；`io_uring` 可以告诉你“这次 read 完成了多少”。

## 结论

- 多路复用仍是同步 I/O：就绪后应用自己读写
- 非阻塞常和多路复用一起用
- 异步 I/O 的难点在缓冲区和完成顺序
- 先确定是“等 fd”还是“等操作完成”

## 验证

用阻塞 socket、非阻塞 socket、epoll 各写一个 echo 客户端，观察 `EAGAIN` 和阻塞点。
