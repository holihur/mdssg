---
title: 10 性能：cProfile、内存与边界
date: 2026-12-13
tags: [python, 琥珀书]
description: 先 profile，再优化；Python 层的热点、分配和何时离开 Python。
---

> **问题**　服务慢，是算法、I/O、GIL 还是内存？

## cProfile

```bash
python -m cProfile -s cumulative app.py
```

看累计时间和调用次数；先找热点，不要凭感觉改。

## 内存

```python
import tracemalloc
tracemalloc.start()
...
snapshot = tracemalloc.take_snapshot()
for stat in snapshot.statistics("lineno")[:10]:
    print(stat)
```

- 大列表/字典是常见内存源
- 生成器降低峰值
- 对象循环引用用 `gc` 调试

## 优化顺序

1. 算法/数据结构
2. 减少 I/O 往返
3. 批处理
4. 缓存（注意失效）
5. 原生扩展/多进程
6. 换语言

## 边界

- 微优化 Python 字节码通常收益小
- 缓存会增加一致性问题
- 多进程有序列化/内存复制成本
- 性能优化要有基准和回归

## 结论

- 先测量，再改
- 热点通常在 I/O、序列化、循环和分配
- Python 层优化有上限；必要时用 C/Rust 扩展
- 不要用 `time.sleep` 或日志掩盖慢

## 验证

用 cProfile 找 top 3，改一个热点，比较前后基准；用 tracemalloc 看峰值。
