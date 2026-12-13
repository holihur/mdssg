---
title: 05 kqueue
date: 2026-12-13
tags: [bsd, macos, io, kqueue, 琥珀书]
description: kqueue/kevent、EVFILT_READ/WRITE、EV_CLEAR、EV_ONESHOT 和 BSD/macOS 的事件模型。
---

> **问题**　BSD/macOS 没有 epoll，用什么做高并发事件通知？

```mermaid
sequenceDiagram
  participant A as App
  participant K as Kernel
  A->>K: kevent(changes=EV_ADD)
  K-->>A: events
  A->>K: read/write
  A->>K: kevent(EV_DELETE)
```

## 接口

```c
int kq = kqueue();
struct kevent changes[1];
EV_SET(&changes[0], fd, EVFILT_READ, EV_ADD | EV_ENABLE,
       0, 0, NULL);

struct kevent events[64];
struct timespec timeout = {.tv_sec = 1};
int n = kevent(kq, changes, 1, events, 64, &timeout);
```

`kevent` 同时做两件事：提交变更、等待事件。

## 过滤器

| filter | 用途 |
| --- | --- |
| `EVFILT_READ` | 可读/EOF |
| `EVFILT_WRITE` | 可写 |
| `EVFILT_TIMER` | 定时器 |
| `EVFILT_SIGNAL` | 信号 |
| `EVFILT_PROC` | 进程事件 |
| `EVFILT_VNODE` | 文件变化 |
| `EVFILT_USER` | 用户事件 |

一个 fd 可以注册多个 filter；用 `udata` 携带上下文。

## 触发模式

- 默认水平触发
- `EV_CLEAR`：事件被取走后清除，类似边沿触发
- `EV_ONESHOT`：触发一次后删除
- `EV_DISPATCH`：触发后禁用，需重新 enable
- `EV_EOF`：对端关闭，可能带 `fflags`

## 与 epoll 对比

| 项 | epoll | kqueue |
| --- | --- | --- |
| 平台 | Linux | BSD/macOS |
| 注册/等待 | 分开 | `kevent` 可同时 |
| 过滤器 | fd 事件 | fd/信号/定时器/进程/文件 |
| 触发 | LT/ET | 水平 + EV_CLEAR/ONESHOT |
| 用户事件 | eventfd | EVFILT_USER |

## 限制

- Linux 不可用；跨平台库要抽象
- `EV_CLEAR` 仍需读到 `EAGAIN`
- 大量 fd 要管理注册和删除
- 返回的事件要正确解释 `filter/flags/data`

## 结论

- kqueue 是 BSD/macOS 的事件核心
- 比 epoll 覆盖更多事件类型（定时器/信号/进程）
- `EV_CLEAR` 不是自动帮你读完
- 跨平台代码用 libuv/libevent 封装

## 验证

在 macOS/FreeBSD 上用 kqueue 写一个 echo server；用 `dtruss`/`ktrace` 观察 kevent 调用。
