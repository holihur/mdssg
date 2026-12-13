---
title: 05 网络
date: 2026-12-13
tags: [linux, syscall, 琥珀书]
description: socket、bind、listen、accept4、connect、sendmsg/recvmsg 的边界。
---

> **问题**　`accept` 返回的新 fd 和监听 fd 是什么关系？

## socket

| 项 | 说明 |
| --- | --- |
| 作用 | 创建 socket fd |
| 能 | 指定 AF_INET/AF_INET6/AF_UNIX、SOCK_STREAM/DGRAM、flags |
| 不能 | 不连接、不绑定；不保证协议可用 |
| 适合 | 所有网络/本地 IPC |
| 不适合 | 直接用裸 socket 做高层协议 |
| 替代 | 语言网络库、HTTP 客户端 |

## bind / listen

| 项 | 说明 |
| --- | --- |
| 作用 | 绑定本地地址/端口；转为监听 socket |
| 能 | `SO_REUSEADDR`、`SO_REUSEPORT`、backlog |
| 不能 | 不保证端口一定可用；backlog 不是并发上限 |
| 适合 | 服务端 |
| 不适合 | 客户端通常不需要 bind |
| 替代 | 高层服务器框架 |

## accept4

| 项 | 说明 |
| --- | --- |
| 作用 | 从监听队列取出连接，返回新 fd |
| 能 | `SOCK_NONBLOCK`/`SOCK_CLOEXEC` 原子设置 |
| 不能 | 不读取数据；不保证对端还活着 |
| 适合 | 服务器 |
| 不适合 | 在阻塞 socket 上串行处理慢连接 |
| 替代 | `accept`、epoll |

## connect

| 项 | 说明 |
| --- | --- |
| 作用 | 发起连接 |
| 能 | TCP 三次握手；Unix socket 连接 |
| 不能 | 非阻塞 connect 需要等待可写并检查 SO_ERROR；不保证应用可用 |
| 适合 | 客户端 |
| 不适合 | 在循环里无限重试 |
| 替代 | 连接池、HTTP 客户端 |

## send / recv

| 项 | 说明 |
| --- | --- |
| 作用 | 在已连接 socket 上读写 |
| 能 | flags（MSG_NOSIGNAL、MSG_PEEK） |
| 不能 | 不保留消息边界（TCP）；不保证一次完成 |
| 适合 | 流式协议 |
| 不适合 | 用 TCP 当消息队列 |
| 替代 | `sendmsg/recvmsg`、应用层分帧 |

## sendto / recvfrom

| 项 | 说明 |
| --- | --- |
| 作用 | 无连接数据报收发，带地址 |
| 能 | UDP/Unix datagram |
| 不能 | 不保证交付/顺序；大包会分片 |
| 适合 | DNS、实时、低延迟 |
| 不适合 | 可靠传输 |
| 替代 | TCP、QUIC |

## sendmsg / recvmsg

| 项 | 说明 |
| --- | --- |
| 作用 | 分散/聚集 I/O，携带控制消息 |
| 能 | 多缓冲、辅助数据（fd、凭证）、标志 |
| 不能 | 不改变 TCP 流边界；控制消息有大小限制 |
| 适合 | 零拷贝、Unix fd 传递、复杂协议 |
| 不适合 | 简单读写 |
| 替代 | `send/recv`、`writev/readv` |

## setsockopt / getsockopt

| 项 | 说明 |
| --- | --- |
| 作用 | 设置/获取 socket 选项 |
| 能 | 超时、缓冲区、NODELAY、KEEPALIVE、REUSEADDR |
| 不能 | 不保证所有选项在所有协议生效；参数类型易错 |
| 适合 | 调优、行为控制 |
| 不适合 | 用它替代应用层协议设计 |
| 替代 | 配置文件/库封装 |

## shutdown

| 项 | 说明 |
| --- | --- |
| 作用 | 关闭读/写方向 |
| 能 | 半关闭，通知对端 EOF |
| 不能 | 不释放 fd；不保证对端收到 |
| 适合 | 优雅关闭写方向 |
| 不适合 | 替代 `close` |
| 替代 | `close`、协议层 FIN |

## 边界

- TCP 无消息边界，应用要分帧
- 非阻塞 connect 要检查 `SO_ERROR`
- `EINTR`/`EAGAIN` 要处理
- fd 必须 close；连接池要限制

## 验证

用 `strace -e socket,bind,listen,accept4,connect,sendto,recvfrom` 观察一个 UDP/TCP 客户端；用 `ss -tan` 看状态。
