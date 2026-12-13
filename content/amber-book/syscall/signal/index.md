---
title: 08 信号
date: 2026-12-13
tags: [linux, syscall, 琥珀书]
description: kill、tgkill、sigaction、sigprocmask、sigwaitinfo 的边界。
---

> **问题**　为什么信号处理函数里不能 `printf`、`malloc`？

## kill / tgkill

| 项 | 说明 |
| --- | --- |
| 作用 | 向进程/线程发送信号 |
| 能 | 终止、通知、自定义信号 |
| 不能 | 不保证立即处理；权限受限；信号会合并 |
| 适合 | 进程管理、超时 |
| 不适合 | 传业务数据 |
| 替代 | eventfd、socketpair、共享内存 |

## sigaction

| 项 | 说明 |
| --- | --- |
| 作用 | 安装信号处理函数/标志 |
| 能 | 精细控制屏蔽、SA_RESTART、SA_SIGINFO |
| 不能 | 处理函数只能调用 async-signal-safe 函数；不是所有信号可捕获 |
| 适合 | 优雅退出、SIGCHLD |
| 不适合 | 复杂业务逻辑 |
| 替代 | signalfd、sigwaitinfo |

## sigprocmask / pthread_sigmask

| 项 | 说明 |
| --- | --- |
| 作用 | 屏蔽/解除屏蔽信号 |
| 能 | 临界区保护、线程信号路由 |
| 不能 | 不能屏蔽 SIGKILL/SIGSTOP；多线程要按线程设置 |
| 适合 | 服务启动、信号专用线程 |
| 不适合 | 用屏蔽替代同步 |
| 替代 | signalfd、专用线程 |

## sigwaitinfo / sigtimedwait

| 项 | 说明 |
| --- | --- |
| 作用 | 同步等待信号 |
| 能 | 获取 siginfo；可超时 |
| 不能 | 需要先屏蔽；不是所有信号都适合 |
| 适合 | 信号处理线程 |
| 不适合 | 异步信号处理函数 |
| 替代 | signalfd |

## signalfd4

| 项 | 说明 |
| --- | --- |
| 作用 | 信号转 fd |
| 能 | 事件循环统一处理 |
| 不能 | 同步信号（SIGSEGV）不可用；仍需 block |
| 适合 | 服务退出、SIGCHLD |
| 不适合 | 崩溃处理 |
| 替代 | sigwaitinfo |

## 边界

- 信号处理函数要短，只置 flag/写 self-pipe
- 信号会合并，不能当计数器
- 多线程进程信号投递给任意未屏蔽线程
- `SA_RESTART` 影响被中断的系统调用

## 验证

写一个 SIGTERM 处理器，只设置 `volatile sig_atomic_t`，主循环退出；用 `strace` 看信号投递。
