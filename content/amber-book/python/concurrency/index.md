---
title: 08 并发：线程、GIL 与进程
date: 2026-12-13
tags: [python, 琥珀书]
description: GIL 下线程适合 I/O，不适合 CPU；多进程、队列和共享状态。
---

> **问题**　Python 线程为什么有时“并发”不提速？

## GIL

CPython 的全局解释器锁让同一时刻只有一个线程执行 Python 字节码。

- I/O 等待会释放 GIL，所以线程适合网络/文件
- CPU 密集计算仍串行
- GIL 不是语言规范，是 CPython 实现

## 线程

```python
from concurrent.futures import ThreadPoolExecutor

with ThreadPoolExecutor(max_workers=8) as ex:
    results = list(ex.map(fetch, urls))
```

适合 I/O 密集；共享状态要锁。

## 进程

```python
from concurrent.futures import ProcessPoolExecutor

with ProcessPoolExecutor() as ex:
    results = list(ex.map(cpu_task, items))
```

- 绕过 GIL
- 进程启动/序列化成本高
- 进程间共享状态要用 Queue/Manager/共享内存

## 选择

| 任务 | 工具 |
| --- | --- |
| 网络 I/O | 线程 / asyncio |
| 文件 I/O | 线程 / asyncio（取决于库） |
| CPU 计算 | 多进程 / 原生扩展 |
| 大量连接 | asyncio |

## 结论

- GIL 决定线程不能加速纯 Python CPU 计算
- 线程适合阻塞 I/O，但要有上限
- 多进程有序列化成本
- 共享可变状态仍然要同步
- 先测量，再选并发模型

## 验证

对 CPU 密集函数分别用线程/进程跑 4 并发，比较耗时；对网络请求比较线程和 asyncio。
