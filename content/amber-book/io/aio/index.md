---
title: 06 AIO：Linux AIO 与 POSIX AIO
date: 2026-12-13
tags: [linux, io, aio, 琥珀书]
description: io_submit/io_getevents、O_DIRECT 限制、POSIX AIO 和为什么 io_uring 取代它。
---

> **问题**　“异步文件 I/O”为什么用了很多年都没成为主流？

```mermaid
sequenceDiagram
  participant A as App
  participant K as Kernel
  A->>K: io_submit(iocb)
  K-->>A: completion event
  A->>K: io_getevents
  A->>K: io_destroy
```

## Linux AIO

```c
aio_context_t ctx = 0;
io_setup(128, &ctx);

struct iocb cb;
struct iocb *cbs[1] = {&cb};
io_prep_pread(&cb, fd, buf, len, offset);
io_submit(ctx, 1, cbs);

struct io_event events[1];
int n = io_getevents(ctx, 1, 1, events, NULL);
```

- 通过 `io_submit` 提交，`io_getevents` 取完成
- 传统 Linux AIO 主要对 **O_DIRECT** 文件有效
- 普通缓冲文件可能退化为同步/阻塞
- 网络 I/O 不走这套
- `io_destroy` 释放

## 限制

- 对齐/块大小要求（O_DIRECT）
- 不是所有文件系统都支持
- 事件循环集成不自然（io_getevents 阻塞）
- 错误/部分完成处理复杂
- 生态和调试工具弱

## POSIX AIO

`aio_read`/`aio_write`/`aio_error`/`aio_return`：

- 很多实现用用户态线程模拟
- 不是内核异步
- 可移植性较好，性能和语义因平台而异

## 替代

- **io_uring**：现代 Linux 异步 I/O，支持文件/网络/多操作
- **epoll + 线程池**：简单、成熟
- **O_DIRECT + 预读/批处理**

## 结论

- Linux AIO 不是“万能异步”
- O_DIRECT 限制让它不适合普通文件
- POSIX AIO 可能只是线程池伪装
- 新项目优先 io_uring；老内核用线程池

## 验证

用 `io_setup/io_submit` 读一个 O_DIRECT 文件；再用普通文件对比，观察是否真的异步/是否阻塞。
