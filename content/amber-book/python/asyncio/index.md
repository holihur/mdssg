---
title: 09 asyncio：任务、取消与超时
date: 2026-12-13
tags: [python, 琥珀书]
description: 事件循环、Task、gather、取消、超时和阻塞调用的边界。
---

> **问题**　为什么一个 `time.sleep` 会让整个 asyncio 服务卡住？

## 事件循环

```python
import asyncio

async def fetch(name):
    await asyncio.sleep(1)
    return name

async def main():
    results = await asyncio.gather(fetch("a"), fetch("b"))
    print(results)

asyncio.run(main())
```

- `async def` 定义协程
- `await` 让出控制权
- 事件循环调度所有任务

## 阻塞调用

`time.sleep`、同步 `requests`、CPU 计算会阻塞事件循环。用：

- `asyncio.sleep`
- 异步库（httpx/aiohttp）
- `run_in_executor` 把阻塞调用丢到线程池

## 取消与超时

```python
async def fetch():
    async with asyncio.timeout(2):
        return await client.get(...)

task = asyncio.create_task(fetch())
task.cancel()
```

- 取消是协作式的：协程要在 `await` 点响应
- `asyncio.timeout`（3.11+）或 `wait_for`
- 捕获 `CancelledError` 后通常要重新抛出，别吞掉

## 结论

- asyncio 是单线程事件循环，不是多线程
- 所有阻塞调用都会卡住整个循环
- Task 要保存引用，避免被 GC
- 取消要传播，清理用 `finally`
- 用 `gather` 时决定失败策略（return_exceptions）

## 验证

写一个 `time.sleep` 阻塞两个协程，观察总耗时；改成 `asyncio.sleep` 或 executor，再测。
