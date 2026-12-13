---
title: 03 poll
date: 2026-12-13
tags: [linux, io, 琥珀书]
description: pollfd 数组、events/revents、ppoll 和仍然存在的 O(n)。
---

> **问题**　poll 去掉了 1024 限制，为什么大并发仍然不够快？

```mermaid
flowchart LR
  A[pollfd array] --> B[poll]
  B --> C{ready?}
  C -->|yes| D[revents]
  C -->|timeout| E[retry/timeout]
  D --> F[read/write]
```

## 接口

```c
struct pollfd fds[2] = {
    {.fd = sock, .events = POLLIN},
    {.fd = wake, .events = POLLIN},
};

int n = poll(fds, 2, 1000); // 1s
if (fds[0].revents & POLLIN) read(sock, ...);
```

## 比 select 好的地方

- 没有 `FD_SETSIZE`
- `events`/`revents` 分离，不需要每次重建集合
- 支持更多事件（POLLRDHUP、POLLPRI）
- `ppoll` 支持信号屏蔽和纳秒超时

## 仍然存在的问题

- 每次调用仍要传整个数组
- 内核仍 O(n) 扫描
- 返回后要遍历所有 fd 找就绪
- 大量空闲 fd 时浪费 CPU

## 适合

- 中等数量 fd
- 需要比 select 更清晰的事件结构
- 跨平台

## 替代

- `epoll`（Linux）
- `kqueue`（BSD/macOS）
- `io_uring`

## 结论

poll 是 select 的结构改进，不是复杂度改进。fd 上万时，O(n) 仍然是瓶颈。

## 验证

用 poll 监听 1000 个 socket，只让 1 个可读，观察每次返回后的遍历成本。
