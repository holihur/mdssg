---
title: 04 迭代器、生成器与上下文管理器
date: 2026-12-13
tags: [python, 琥珀书]
description: 惰性序列、yield、生成器表达式、with 和资源释放。
---

> **问题**　读 10GB 文件，为什么不能 `readlines()`？

## 迭代器

```python
for line in open("big.log"):
    process(line)
```

文件对象是迭代器，逐行读取，不把整个文件放进内存。

## 生成器

```python
def numbers(n):
    for i in range(n):
        yield i * i

for x in numbers(10):
    print(x)
```

- `yield` 暂停/恢复函数
- 生成器只能迭代一次
- 适合流式处理、管道

## 生成器表达式

```python
squares = (x * x for x in range(10))
total = sum(squares)
```

惰性，不创建中间列表。

## 上下文管理器

```python
with open("data.txt") as f:
    data = f.read()
```

`with` 保证退出时关闭/释放，即使异常。

自定义：

```python
from contextlib import contextmanager

@contextmanager
def transaction(conn):
    try:
        yield conn
        conn.commit()
    except Exception:
        conn.rollback()
        raise
```

## 结论

- 大文件/大流用迭代，不 `readlines`
- 生成器只能消费一次；需要重放就存列表或重新创建
- `with` 是资源边界，不是语法糖
- 异常路径也要释放资源
- 生成器里不要吞掉异常

## 验证

写一个逐行读取 1GB 文件的生成器；用 `tracemalloc` 观察内存；把 `with` 改成手动关闭，比较异常路径。
