---
title: 08 Socket 编程：阻塞、非阻塞与 epoll
date: 2026-12-13
tags: [tcpip, network, 琥珀书]
description: socket/bind/listen/accept/connect、非阻塞、epoll 和常见错误。
---

> **问题**　一个 TCP 服务从 `socket()` 到处理请求，内核做了什么？

```mermaid
sequenceDiagram
  participant S as Server
  participant C as Client
  S->>S: socket / bind / listen
  C->>S: connect
  S->>S: accept
  C->>S: send
  S-->>C: recv / send
  C->>S: close
```

## 服务端

```c
int fd = socket(AF_INET, SOCK_STREAM, 0);
int one = 1;
setsockopt(fd, SOL_SOCKET, SO_REUSEADDR, &one, sizeof one);

struct sockaddr_in addr = {
    .sin_family = AF_INET,
    .sin_port = htons(8080),
    .sin_addr.s_addr = htonl(INADDR_ANY),
};
bind(fd, (struct sockaddr *)&addr, sizeof addr);
listen(fd, 128);

int c = accept(fd, NULL, NULL);
```

- `bind` 绑定本地地址/端口
- `listen` 把 socket 变成监听 socket
- `accept` 返回新连接 fd
- 监听 fd 和连接 fd 是两回事

## 非阻塞 + epoll

```c
int ep = epoll_create1(EPOLL_CLOEXEC);
struct epoll_event ev = {.events = EPOLLIN, .data.fd = fd};
epoll_ctl(ep, EPOLL_CTL_ADD, fd, &ev);

struct epoll_event events[64];
int n = epoll_wait(ep, events, 64, -1);
```

- 非阻塞 fd 的 `read/write` 可能返回 `EAGAIN`
- `EPOLLIN` 可读、`EPOLLOUT` 可写、`EPOLLRDHUP` 对端关闭
- 水平触发（默认）和边沿触发（`EPOLLET`）语义不同；边沿触发必须读到 `EAGAIN`

## 常见错误

- 不处理部分读写
- `EINTR` 当失败
- 忘记 `close`，fd 泄漏
- 在阻塞 socket 上做长任务
- 忽略 `accept` 返回 `EAGAIN`
- 多线程共享 fd 没有同步

## 结论

- socket 是 fd，连接是状态机
- 监听和已连接 socket 分开管理
- epoll 只告诉你“就绪”，不替你读写
- 所有 I/O 都要处理部分完成和错误

## 验证

写一个阻塞 echo server，再用 epoll 改成非阻塞；用 `ss -tan` 和 `strace` 观察 accept/read/write。
