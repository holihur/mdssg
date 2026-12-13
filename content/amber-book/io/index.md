---
title: I/O 多路复用：select、poll、epoll、kqueue、AIO、io_uring
date: 2026-12-13
tags: [linux, io, epoll, 琥珀书]
description: 从就绪通知到完成通知：select、poll、epoll、kqueue、Linux AIO、io_uring 的能力、成本和选型。
---

> **问题**　同样是“等 I/O”，select、poll、epoll、AIO 到底在等什么？

先分清两件事：

- **就绪通知**：fd 可以读了/写了，但数据还没搬完（select/poll/epoll）
- **完成通知**：内核把数据搬完，再告诉你结果（AIO/io_uring）

## 章节

| # | 章节 | 核心问题 |
| --- | --- | --- |
| 01 | [五种 I/O 模型](/posts/amber-book/io/models/) | 阻塞、非阻塞、多路复用、信号、异步 |
| 02 | [select](/posts/amber-book/io/select/) | 为什么 fd 大了会慢，1024 从哪来 |
| 03 | [poll](/posts/amber-book/io/poll/) | 去掉 FD_SETSIZE 后还剩下什么问题 |
| 04 | [epoll](/posts/amber-book/io/epoll/) | 红黑树、就绪队列、LT/ET |
| 05 | [kqueue](/posts/amber-book/io/kqueue/) | BSD/macOS 的 kevent、过滤器和触发模式 |
| 06 | [AIO：Linux AIO 与 POSIX AIO](/posts/amber-book/io/aio/) | 异步文件 I/O 为什么一直不流行 |
| 07 | [io_uring](/posts/amber-book/io/io-uring/) | 共享环、提交/完成、和 AIO 的区别 |
| 08 | [选型与压测](/posts/amber-book/io/choose/) | select/poll/epoll/kqueue/AIO/io_uring 怎么选 |

从[五种 I/O 模型](/posts/amber-book/io/models/)开始。
