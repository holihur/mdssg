---
title: 系统调用：能力与边界
date: 2026-12-13
tags: [linux, syscall, 琥珀书]
description: Linux x86-64 常用系统调用：能做什么、不能做什么、适合什么、不适合什么、用什么代替。
---

> 系统调用不是函数库。它是用户态进入内核的窄门：参数、错误、阻塞、权限和生命周期都由内核重新定义。

这个栏目覆盖 Linux x86-64 的常用核心 syscall（约 80 个），不是 300+ 全表。每个调用按同一张表说明：

```text
作用 / 不能做什么 / 适合 / 不适合 / 替代
```

默认使用 libc 包装（glibc/musl）；只有在需要新 flag、绕过 libc 或做底层工具时才直接 `syscall()`。

## 章节

| # | 章节 | 覆盖 |
| --- | --- | --- |
| 01 | [基础、进程与执行](/posts/amber-book/syscall/basics/) | syscall、fork/vfork/clone、execve、wait4、exit |
| 02 | [文件与描述符](/posts/amber-book/syscall/files/) | openat、read/write、pread、lseek、dup、fcntl、ioctl |
| 03 | [文件系统与元数据](/posts/amber-book/syscall/fs/) | statx、mkdirat、unlinkat、renameat2、linkat、getcwd |
| 04 | [内存](/posts/amber-book/syscall/memory/) | brk、mmap、mprotect、mremap、madvise、mlock |
| 05 | [网络](/posts/amber-book/syscall/network/) | socket、bind、listen、accept4、connect、sendmsg/recvmsg |
| 06 | [事件与多路复用](/posts/amber-book/syscall/event/) | select、poll、epoll、eventfd、signalfd、timerfd |
| 07 | [时间与睡眠](/posts/amber-book/syscall/time/) | clock_gettime、nanosleep、timer_create、alarm |
| 08 | [信号](/posts/amber-book/syscall/signal/) | kill、tgkill、sigaction、sigprocmask、sigwaitinfo |
| 09 | [IPC 与同步](/posts/amber-book/syscall/ipc/) | pipe2、socketpair、memfd、futex、SysV IPC |
| 10 | [身份、安全与信息](/posts/amber-book/syscall/identity/) | uid/gid、capabilities、prctl、seccomp、getrandom |
| 11 | [该不该直接调用](/posts/amber-book/syscall/choose/) | libc、vDSO、io_uring、可移植性 |

## 读法

- 先看“不能做什么”，那通常是事故来源
- 再看“不适合”，决定是否用高层 API
- “替代”不是更好，是不同边界
- 错误统一看 `errno`；返回值 `-1` 不代表没发生副作用
- 阻塞/非阻塞、信号中断（EINTR）、部分读写是默认要处理的

完整编号表：[全部 373 个系统调用（x86-64）](/posts/amber-book/syscall/all/)。

从[基础、进程与执行](/posts/amber-book/syscall/basics/)开始。
