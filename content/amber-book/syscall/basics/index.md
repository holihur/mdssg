---
title: 01 基础、进程与执行
date: 2026-12-13
tags: [linux, syscall, 琥珀书]
description: syscall/fork/vfork/clone/execve/wait4/exit 的能力、边界与替代。
---

> **问题**　`fork` 复制了什么？`execve` 之后为什么原进程不见了？

## syscall

| 项 | 说明 |
| --- | --- |
| 作用 | 用系统调用号直接进入内核，参数按 ABI 放寄存器 |
| 能 | 调用 libc 未封装的新 syscall、做底层工具、精确控制 flags |
| 不能 | 不可移植；不保证 libc 的兼容/封装行为；错误仍需 `errno` |
| 适合 | 研究、系统工具、必须用新接口 |
| 不适合 | 业务代码、跨平台库 |
| 替代 | libc 包装、Go/Rust 标准库、语言运行时 |

## fork

| 项 | 说明 |
| --- | --- |
| 作用 | 创建子进程，复制页表（COW）、fd 表、信号处理等 |
| 能 | 隔离地址空间；子进程继承打开的 fd |
| 不能 | 不复制线程；多线程进程 fork 后子进程只有一个线程；不保证立即复制内存 |
| 适合 | 需要独立地址空间的短任务、shell |
| 不适合 | 大内存进程频繁 fork；多线程程序 |
| 替代 | `posix_spawn`、`clone`、线程、进程池 |

## vfork

| 项 | 说明 |
| --- | --- |
| 作用 | 创建子进程但共享父地址空间，父进程阻塞直到子 exec/exit |
| 能 | 省去页表复制，历史上有性能优势 |
| 不能 | 子进程不能修改内存/调用复杂函数；极易 UB |
| 适合 | 几乎只适合 `fork + exec` 的极端优化 |
| 不适合 | 几乎所有应用代码 |
| 替代 | `posix_spawn`、`fork` |

## clone / clone3

| 项 | 说明 |
| --- | --- |
| 作用 | 按 flags 创建进程/线程，控制共享地址空间、fd、信号等 |
| 能 | 实现线程、容器、命名空间 |
| 不能 | flags 组合复杂；错误配置会产生危险共享；`clone3` 需要较新内核 |
| 适合 | 运行时、容器、线程库 |
| 不适合 | 业务代码直接拼 flags |
| 替代 | pthread、语言 runtime、`posix_spawn` |

## execve / execveat

| 项 | 说明 |
| --- | --- |
| 作用 | 用新程序替换当前进程映像；成功不返回 |
| 能 | 换程序，保留 pid/fd/环境（除非 CLOEXEC） |
| 不能 | 失败才返回；不创建新进程；不自动关闭非 CLOEXEC fd |
| 适合 | shell、启动器、`posix_spawn` 内部 |
| 不适合 | 需要保留当前地址空间的场景 |
| 替代 | `posix_spawn`、`system`（谨慎）、语言子进程 API |

## wait4 / waitpid

| 项 | 说明 |
| --- | --- |
| 作用 | 等待子进程状态变化，回收僵尸 |
| 能 | 获取退出码/信号；支持 WNOHANG、WUNTRACED |
| 不能 | 等非子进程；不处理 SIGCHLD 自动回收；错误可能 EINTR |
| 适合 | 进程管理、shell |
| 不适合 | 忘记 wait 导致僵尸 |
| 替代 | `waitid`、语言运行时 |

## exit / exit_group

| 项 | 说明 |
| --- | --- |
| 作用 | 结束当前线程 / 整个线程组 |
| 能 | 设置退出状态；触发 atexit（libc 的 exit） |
| 不能 | `_exit` 不执行 stdio flush/atexit；`exit_group` 终止所有线程 |
| 适合 | 进程收尾 |
| 不适合 | 在库函数里随意调用 |
| 替代 | 返回错误码、main 返回 |

## 共同边界

- `fork` 后子进程只保留调用线程；锁可能处于不一致状态
- `exec` 失败要 `_exit(127)`，不要回到父逻辑
- fd 的 `FD_CLOEXEC` 决定是否泄漏给新程序
- 所有阻塞调用都可能 `EINTR`

## 验证

用 `strace -f` 观察 shell 执行 `ls` 的 fork/exec/wait；用 `/proc/<pid>/status` 看线程数。
