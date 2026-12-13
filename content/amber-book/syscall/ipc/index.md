---
title: 09 IPC 与同步
date: 2026-12-13
tags: [linux, syscall, 琥珀书]
description: pipe2、socketpair、memfd、futex、SysV IPC 的能力和替代。
---

> **问题**　进程间传数据，选 pipe、socketpair 还是共享内存？

## pipe2

| 项 | 说明 |
| --- | --- |
| 作用 | 创建单向管道 |
| 能 | 字节流、父子/兄弟进程、CLOEXEC/NONBLOCK |
| 不能 | 单向；无消息边界；容量有限；写端全关才 EOF |
| 适合 | shell pipeline、简单通知 |
| 不适合 | 多生产者多消费者、结构化消息 |
| 替代 | socketpair、Unix socket、队列 |

## socketpair

| 项 | 说明 |
| --- | --- |
| 作用 | 创建一对已连接 socket |
| 能 | 双向；可传 fd（Unix domain）；流/数据报 |
| 不能 | 仍无消息边界（SOCK_STREAM）；需要协议 |
| 适合 | 父子进程双向通信、fd 传递 |
| 不适合 | 跨主机 |
| 替代 | pipe、Unix socket、TCP |

## memfd_create

| 项 | 说明 |
| --- | --- |
| 作用 | 匿名内存文件 fd |
| 能 | 共享内存、sealing、exec |
| 不能 | 不持久；不跨重启 |
| 适合 | 临时共享、可执行内存 |
| 不适合 | 持久数据 |
| 替代 | shm_open、tmpfile |

## futex

| 项 | 说明 |
| --- | --- |
| 作用 | 用户态同步原语的内核等待/唤醒 |
| 能 | 实现 mutex/cond/信号量；高性能 |
| 不能 | 不是应用级 API；语义复杂；直接使用易错 |
| 适合 | 运行时、锁库 |
| 不适合 | 业务代码 |
| 替代 | pthread mutex/cond、语言同步原语 |

## SysV shmget/shmat/shmdt

| 项 | 说明 |
| --- | --- |
| 作用 | System V 共享内存 |
| 能 | 多进程映射同一段内存 |
| 不能 | 生命周期/权限/IPC namespace 复杂；需同步 |
| 适合 | 遗留系统、大块共享 |
| 不适合 | 新项目首选 |
| 替代 | `mmap(MAP_SHARED)`、memfd、POSIX shm |

## SysV semget/semop

| 项 | 说明 |
| --- | --- |
| 作用 | System V 信号量 |
| 能 | 多进程计数/互斥 |
| 不能 | API 复杂；SEM_UNDO 有坑；不是 futex |
| 适合 | 遗留系统 |
| 不适合 | 新代码 |
| 替代 | POSIX sem、futex、文件锁 |

## 边界

- 共享内存必须自带同步
- pipe 容量有限，写满会阻塞
- Unix socket 可以传 fd，但接收方要正确关闭
- IPC namespace 影响可见性

## 验证

用 `pipe` 写满看阻塞；用 `socketpair` 传一个 fd；用 `ipcs` 查看 SysV 资源。
