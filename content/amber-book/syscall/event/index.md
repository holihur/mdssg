---
title: 06 事件与多路复用
date: 2026-12-13
tags: [linux, syscall, 琥珀书]
description: select、poll、epoll、eventfd、signalfd、timerfd 的能力与替代。
---

> **问题**　为什么监听一万个 fd，`select` 会先崩，`epoll` 不会？

## select

| 项 | 说明 |
| --- | --- |
| 作用 | 等待 fd 可读/可写/异常 |
| 能 | 跨平台；超时 |
| 不能 | `FD_SETSIZE` 通常 1024；每次全量拷贝/扫描；fd 摊平后不能复用 |
| 适合 | 少量 fd、跨平台 |
| 不适合 | 高并发 |
| 替代 | `poll`、`epoll` |

## poll

| 项 | 说明 |
| --- | --- |
| 作用 | 等待一组 pollfd |
| 能 | 无 FD_SETSIZE 限制；支持更多事件 |
| 不能 | 仍是 O(n) 扫描；每次传数组 |
| 适合 | 中等数量 fd |
| 不适合 | 10 万连接 |
| 替代 | `epoll`、io_uring |

## epoll_create1 / epoll_ctl / epoll_wait

| 项 | 说明 |
| --- | --- |
| 作用 | 内核维护就绪事件集合 |
| 能 | O(1) 取出就绪；水平/边沿触发；百万 fd |
| 不能 | 不是所有 fd 都支持（普通文件总是就绪）；跨进程/ fork 共享复杂 |
| 适合 | Linux 高并发网络 |
| 不适合 | 少量 fd、跨平台库 |
| 替代 | io_uring、kqueue（BSD）、IOCP（Windows） |

## eventfd2

| 项 | 说明 |
| --- | --- |
| 作用 | 64 位计数器 fd，用于事件通知 |
| 能 | 线程/进程间唤醒；可被 epoll 监听 |
| 不能 | 不携带数据；计数溢出；不是消息队列 |
| 适合 | 唤醒、信号桥接 |
| 不适合 | 传输业务消息 |
| 替代 | pipe、signalfd、条件变量 |

## signalfd4

| 项 | 说明 |
| --- | --- |
| 作用 | 把信号变成可读 fd |
| 能 | 在事件循环里同步处理信号 |
| 不能 | 不处理同步信号（SIGSEGV 等）；需要先 block 信号 |
| 适合 | 服务优雅退出、事件循环 |
| 不适合 | 崩溃处理/异步信号安全场景 |
| 替代 | self-pipe、sigwaitinfo |

## timerfd_create / timerfd_settime

| 项 | 说明 |
| --- | --- |
| 作用 | 定时器变成可读 fd |
| 能 | 绝对/相对时间、周期定时、epoll 集成 |
| 不能 | 不是高精度硬实时；时钟选择影响行为 |
| 适合 | 事件循环定时任务 |
| 不适合 | 大量短定时器（用时间轮） |
| 替代 | `timer_create`、语言 runtime 定时器 |

## 边界

- 边沿触发必须读到 `EAGAIN`，否则丢事件
- epoll 事件要配合非阻塞 fd
- `EPOLLRDHUP` 只表示对端关闭写方向
- 多线程 epoll 要注意唤醒和惊群

## 验证

用 `strace -e epoll_create1,epoll_ctl,epoll_wait` 观察一个 HTTP 服务；用 `ss -s` 看连接规模。
