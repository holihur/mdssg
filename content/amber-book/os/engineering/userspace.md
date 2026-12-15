---
title: 03 用户程序、shell 与 POSIX 子集
date: 2026-12-15
tags: [操作系统, 内核, 琥珀书]
description: 用户态运行时、系统调用封装、init/shell、fork/exec/wait 与最小 POSIX 子集。
---

- 用户运行时：`_start` 调 `main`，提供 `syscall` 内联封装、字符串/打印/退出；链接到用户地址空间。
- 最小 libc：`write/read/open/close/exit/fork/exec/wait/getpid`、简单 `printf/malloc`（brk/mmap）。
- init：挂载/打开控制台，启动 shell；shell 解析命令、重定向/管道、`fork`+`exec`+`wait`。
- 原则：系统调用是唯一入口；用户指针/长度/权限校验；错误码约定；父进程/资源回收。
- 测试：用户程序打印/文件读写/管道/非法指针；内核不能因用户错误崩溃。

下一章：[04 项目：从启动到 shell](/posts/amber-book/os/engineering/project/)。
