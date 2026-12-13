---
title: 12 项目：TCP 回显服务器
date: 2026-12-13
tags: [tcpip, network, 琥珀书]
description: socket、accept、epoll、部分读写、超时和优雅退出。
---

> **问题**　写一个能同时处理多连接、能压测、能退出的 TCP 服务器，最小结构是什么？

```mermaid
sequenceDiagram
  participant C as Client
  participant S as epoll server
  C->>S: connect
  S-->>C: accept
  C->>S: line
  S-->>C: echo line
  C->>S: close
```

## 协议

```text
客户端连接 → 发送一行 → 服务器原样返回 → 关闭或继续
```

## 单线程 epoll

```c
int lfd = socket(AF_INET, SOCK_STREAM, 0);
setsockopt(lfd, SOL_SOCKET, SO_REUSEADDR, &one, sizeof one);
bind(lfd, ...);
listen(lfd, 128);
set_nonblocking(lfd);

int ep = epoll_create1(EPOLL_CLOEXEC);
add(ep, lfd, EPOLLIN);

for (;;) {
    int n = epoll_wait(ep, evs, 64, -1);
    for (int i = 0; i < n; i++) {
        if (evs[i].data.fd == lfd) {
            int c = accept4(lfd, NULL, NULL, SOCK_NONBLOCK | SOCK_CLOEXEC);
            add(ep, c, EPOLLIN | EPOLLRDHUP);
        } else {
            handle_client(ep, evs[i].data.fd);
        }
    }
}
```

## 边界

- 每个连接有读缓冲上限
- 部分读写要循环
- 空闲超时关闭
- 对端关闭：`read` 返回 0
- `EPOLLET` 要读到 `EAGAIN`
- 优雅退出：停止 accept，关闭连接，等待/强制超时

## 压测

```bash
# 终端 1
./echo_server

# 终端 2
for i in $(seq 1 1000); do
  printf 'hello\n' | nc 127.0.0.1 8080
done
```

用 `ss -tan` 看连接状态，用 `perf`/`strace` 看瓶颈。

## 结论

- TCP 服务器是状态机 + 缓冲区 + 超时
- 连接数不等于线程数；epoll 单线程可处理大量连接
- 错误处理和退出比 echo 逻辑重要
- 压测要覆盖慢客户端、半关闭、超大消息

## 验证

实现 echo server，支持 1000 个并发连接、空闲超时和 Ctrl+C 优雅退出；用 `ss` 确认没有 `CLOSE_WAIT` 堆积。
