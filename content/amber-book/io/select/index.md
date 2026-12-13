---
title: 02 select
date: 2026-12-13
tags: [linux, io, 琥珀书]
description: fd_set、FD_SETSIZE、每次全量拷贝和 O(n) 扫描。
---

> **问题**　为什么监听几千个 fd 时，select 会先撞到 1024？

```mermaid
sequenceDiagram
  participant A as App
  participant K as Kernel
  A->>K: fd_set + select
  K-->>A: ready fds
  A->>K: read(fd)
```

## 接口

```c
fd_set rfds;
FD_ZERO(&rfds);
FD_SET(fd, &rfds);

struct timeval tv = {.tv_sec = 1, .tv_usec = 0};
int n = select(fd + 1, &rfds, NULL, NULL, &tv);
if (n > 0 && FD_ISSET(fd, &rfds)) {
    read(fd, ...);
}
```

## 限制

- `FD_SETSIZE` 通常 1024；fd 超过不能放入
- 每次调用都要把集合从用户态拷到内核
- 返回后内核修改集合，下次要重新 FD_ZERO/FD_SET
- 内核 O(n) 扫描
- fd 关闭后集合里可能留下无效位

## 适合

- 少量 fd
- 跨平台（Windows/Unix 都有）
- 简单超时等待

## 不适合

- 高并发服务器
- fd 数量不可控
- 需要边缘触发/一次性事件

## 替代

- `poll`：无 FD_SETSIZE
- `epoll`：Linux 高并发
- `kqueue`：BSD/macOS

## 结论

select 的复杂度不在 API，而在每次全量集合和 O(n) 扫描。它是兼容性工具，不是高并发方案。

## 验证

写一个监听 3 个 fd 的 select 循环；再尝试把 fd 设到 2000，观察 FD_SETSIZE 限制。
