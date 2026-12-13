---
title: 02 文件与描述符
date: 2026-12-13
tags: [linux, syscall, 琥珀书]
description: openat、read/write、pread、lseek、dup、fcntl、ioctl、fsync 的边界。
---

> **问题**　`read` 返回 0 是 EOF 还是错误？`dup` 复制的是文件还是 fd？

## openat / openat2

| 项 | 说明 |
| --- | --- |
| 作用 | 打开/创建文件，返回 fd |
| 能 | 指定 flags（O_RDONLY/O_CLOEXEC/O_NONBLOCK）、mode；`openat2` 可限制路径解析 |
| 不能 | 不保证原子性（除 O_EXCL/O_CREAT）；不替代权限检查 |
| 适合 | 所有文件打开；`openat` 基于目录 fd，避免 TOCTOU |
| 不适合 | 直接把用户路径拼给 `open`；不处理 EINTR |
| 替代 | `fopen`（stdio）、`openat2`（安全路径）、io_uring |

## read / write

| 项 | 说明 |
| --- | --- |
| 作用 | 从 fd 读写字节 |
| 能 | 部分读写；返回实际字节数；0 表示 EOF（read） |
| 不能 | 不保证一次读完/写完；不保证原子性；不处理信号中断 |
| 适合 | 普通文件、pipe、socket |
| 不适合 | 大文件拷贝（用 sendfile/splice/io_uring） |
| 替代 | stdio、`pread/pwrite`、`sendfile`、`splice` |

## pread64 / pwrite64

| 项 | 说明 |
| --- | --- |
| 作用 | 带偏移读写，不改变文件偏移 |
| 能 | 多线程/多进程并发读同一文件 |
| 不能 | 不适用于 pipe/socket；偏移越界行为受限制 |
| 适合 | 随机读、索引文件、并发读 |
| 不适合 | 顺序流式读写 |
| 替代 | `mmap`、`read` + `lseek` |

## lseek

| 项 | 说明 |
| --- | --- |
| 作用 | 修改文件偏移 |
| 能 | SEEK_SET/CUR/END；支持稀疏文件空洞 |
| 不能 | 对 pipe/socket 无效；不保证所有文件系统支持 |
| 适合 | 普通文件随机访问 |
| 不适合 | 并发共享 fd（偏移是共享的） |
| 替代 | `pread/pwrite` |

## dup / dup2 / dup3

| 项 | 说明 |
| --- | --- |
| 作用 | 复制 fd，指向同一打开文件描述 |
| 能 | 重定向 stdin/stdout/stderr；`dup3` 可设 CLOEXEC |
| 不能 | 不复制文件内容；共享偏移和状态 |
| 适合 | shell 重定向、pipeline |
| 不适合 | 误以为得到独立文件句柄 |
| 替代 | `fcntl(F_DUPFD_CLOEXEC)` |

## fcntl

| 项 | 说明 |
| --- | --- |
| 作用 | 操作 fd 属性：CLOEXEC、非阻塞、锁、信号 owner |
| 能 | 设置/获取 flags；记录锁；dup |
| 不能 | 不替代 `ioctl` 的设备控制；锁是进程级/内核语义 |
| 适合 | fd 属性管理 |
| 不适合 | 用 `F_SETLK` 当跨主机锁 |
| 替代 | `ioctl`、`flock`、数据库锁 |

## ioctl

| 项 | 说明 |
| --- | --- |
| 作用 | 设备/文件系统特定控制 |
| 能 | 终端、网卡、块设备、文件系统 flags |
| 不能 | 不可移植；参数结构依赖驱动；不是通用文件 API |
| 适合 | 驱动/终端/网络设备控制 |
| 不适合 | 普通文件读写 |
| 替代 | 专用库、sysfs/netlink、`fcntl` |

## fsync / fdatasync

| 项 | 说明 |
| --- | --- |
| 作用 | 把文件数据（和元数据）刷到持久存储 |
| 能 | 保证崩溃后可见性（受硬件缓存影响） |
| 不能 | 不保证目录项；`fdatasync` 不刷非必要元数据；不保证其他文件 |
| 适合 | 数据库/日志提交 |
| 不适合 | 每次小写都 fsync（性能灾难） |
| 替代 | 批量提交、O_DSYNC、group commit |

## 边界

- `read/write` 必须循环处理部分完成
- `EINTR` 要重试
- `O_CLOEXEC` 防止 fd 泄漏给 exec
- fd 是进程级资源，close 后可能被复用
- 目录也是 fd；`openat` 可减少路径竞争

## 验证

用 `strace -e openat,read,write,close` 观察 `cat`；用 `ulimit -n` 看 fd 上限。
