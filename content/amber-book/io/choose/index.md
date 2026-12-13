---
title: 08 选型与压测
date: 2026-12-13
tags: [linux, io, 琥珀书]
description: select/poll/epoll/kqueue/AIO/io_uring 的选择矩阵、指标和迁移边界。
---

> **问题**　新服务到底该用 epoll、io_uring，还是线程池？

```mermaid
flowchart TD
  A[高并发网络?] -->|Linux| B[epoll]
  A -->|BSD/macOS| C[kqueue]
  A -->|少量 fd| D[select/poll]
  E[异步文件?] -->|新内核| F[io_uring]
  E -->|旧内核| G[线程池]
```

## 选择矩阵

| 场景 | 推荐 | 原因 |
| --- | --- | --- |
| 少量 fd、跨平台 | select/poll | 简单、兼容 |
| Linux 高并发网络 | epoll | 成熟、生态好 |
| BSD/macOS | kqueue | 原生事件 |
| 普通文件异步 | io_uring 或线程池 | Linux AIO 限制多 |
| 高吞吐批量 I/O | io_uring | 批量提交/完成 |
| 旧内核/容器限制 | epoll + 线程池 | 可回退 |

## 指标

- 吞吐（req/s、MB/s）
- p50/p99 延迟
- CPU（sys/user）
- syscall 次数（`strace -c`）
- 上下文切换（`pidstat -w`）
- 内存/在途请求
- 错误率/超时

## 压测方法

```bash
# 网络
wrk -t4 -c1000 -d30s http://127.0.0.1:8080/
# 文件
fio --name=randread --ioengine=io_uring --rw=randread --bs=4k --size=1G
```

同一机器、同一负载、同一编译参数；先测基线，再换实现。

## 常见坑

- 边沿触发没读到 EAGAIN
- epoll 监听普通文件
- io_uring 在 seccomp 容器被禁
- kqueue `EV_CLEAR` 误以为自动读完
- 线程池队列无界
- 只测平均延迟，不看 p99

## 结论

- 没有“最快”，只有匹配负载
- epoll 是 Linux 网络默认答案
- io_uring 值得测，但要准备回退
- kqueue 是 BSD/macOS 的对等物
- 选型必须有基准和故障注入

## 验证

对一个 echo/HTTP 服务分别用 epoll 和 io_uring（或线程池）压测，记录 p99、syscall、CPU；给出你的选择和回退方案。
