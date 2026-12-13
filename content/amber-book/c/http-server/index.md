---
title: 11 项目｜HTTP/1.1 静态服务器
date: 2026-12-13
tags: [c, 琥珀书]
description: socket、bind/listen/accept、epoll、请求解析、超时和文件发送。
---

> **问题**　一个静态文件服务器，最小需要处理哪些边界？

## socket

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
```

## accept + epoll

```c
int ep = epoll_create1(EPOLL_CLOEXEC);
struct epoll_event ev = {.events = EPOLLIN, .data.fd = fd};
epoll_ctl(ep, EPOLL_CTL_ADD, fd, &ev);

struct epoll_event events[64];
int n = epoll_wait(ep, events, 64, 1000);
for (int i = 0; i < n; i++) {
    if (events[i].data.fd == fd) {
        int c = accept4(fd, NULL, NULL, SOCK_CLOEXEC);
        set_nonblocking(c);
        epoll_ctl(ep, EPOLL_CTL_ADD, c, &(struct epoll_event){
            .events = EPOLLIN | EPOLLRDHUP, .data.fd = c});
    }
}
```

## 请求边界

- 限制请求行和 header 总大小
- 只接受 `GET`/`HEAD`
- 拒绝 `..` 路径穿越，规范化后确认仍在根目录
- 设置读/写超时，防止慢连接
- 支持 `Content-Length`、`Connection: close`
- 文件用 `open/fstat/sendfile`，不要全部读进内存

## 响应

```text
HTTP/1.1 200 OK\r\n
Content-Length: 123\r\n
Content-Type: text/plain\r\n
Connection: close\r\n
\r\n
body
```

`sendfile` 适合静态文件；注意部分写和 `EAGAIN`。

## 结论

- 网络服务器的主要工作是边界和状态机，不是“解析字符串”
- 每个连接都要有超时和最大缓冲
- 路径、header、body 都不能信任
- 优雅退出：停止 accept，关闭监听 fd，等待在途连接

## 验证

```bash
cc -std=c17 -Wall -Wextra httpd.c -o httpd
./httpd &
curl -i http://127.0.0.1:8080/
curl -i --path-as-is http://127.0.0.1:8080/../etc/passwd
```

测试：404、目录、路径穿越、慢客户端、并发连接。
