---
title: 04 epoll
date: 2026-12-13
tags: [linux, io, epoll, 琥珀书]
description: epoll_create1/ctl/wait、红黑树、就绪队列、LT/ET 和常见错误。
---

> **问题**　epoll 为什么不需要每次传全部 fd？

```mermaid
flowchart LR
  A[epoll_ctl ADD] --> B[interest list]
  B --> C[fd ready]
  C --> D[ready list]
  D --> E[epoll_wait]
  E --> F[read/write]
```

## 核心

```c
int ep = epoll_create1(EPOLL_CLOEXEC);
struct epoll_event ev = {
    .events = EPOLLIN | EPOLLRDHUP,
    .data.fd = fd,
};
epoll_ctl(ep, EPOLL_CTL_ADD, fd, &ev);

struct epoll_event events[64];
int n = epoll_wait(ep, events, 64, -1);
for (int i = 0; i < n; i++) {
    if (events[i].events & EPOLLIN) {
        read(events[i].data.fd, ...);
    }
}
```

内核维护：

- 一个 interest list（常被描述为红黑树）
- 一个 ready list（就绪 fd）
- `epoll_wait` 只返回就绪项，不扫描全部 fd

## LT 与 ET

- **水平触发（默认）**：只要还可读，每次 wait 都会返回
- **边沿触发（EPOLLET）**：状态变化时返回一次；必须循环读到 `EAGAIN`

```c
ev.events = EPOLLIN | EPOLLET;
epoll_ctl(ep, EPOLL_CTL_ADD, fd, &ev);

for (;;) {
    ssize_t n = read(fd, buf, sizeof buf);
    if (n > 0) { /* handle */ }
    else if (n == 0) { close(fd); break; }
    else if (errno == EAGAIN) break;
    else if (errno == EINTR) continue;
    else { close(fd); break; }
}
```

ET + 阻塞 fd 是经典死锁；必须非阻塞。

## 事件

- `EPOLLRDHUP`：对端关闭写方向
- `EPOLLHUP`：挂断
- `EPOLLERR`：错误，始终会被报告
- `EPOLLONESHOT`：触发一次后自动禁用，需重新 arm，适合多线程
- `EPOLLEXCLUSIVE`：多个 epoll 监听同一 fd 时只唤醒一个

## 限制

- 普通文件通常总是就绪，不适合 epoll
- `fork` 后 epoll 共享复杂，别依赖
- fd 关闭后事件会移除，但延迟/重复事件仍需防御
- 边沿触发漏读会“卡住”

## 结论

- epoll 是 Linux 高并发就绪通知
- LT 简单，ET 高效但要求严格
- 非阻塞 + 循环读到 EAGAIN 是 ET 的前提
- 不是所有 fd 都适合 epoll
- 多线程用 ONESHOT/EXCLUSIVE，避免惊群

## 验证

用 `strace -e epoll_create1,epoll_ctl,epoll_wait` 观察一个 epoll echo server；把 ET 改成 LT，对比事件次数。
