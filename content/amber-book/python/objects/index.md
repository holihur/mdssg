---
title: 03 对象、可变性与别名
date: 2026-12-13
tags: [python, 琥珀书]
description: 引用、可变默认参数、浅拷贝、身份与相等。
---

> **问题**　为什么两个“独立”的列表，改一个另一个也变了？

## 引用

```python
a = [1, 2, 3]
b = a          # 同一个列表
b.append(4)
print(a)       # [1, 2, 3, 4]
```

`b = a` 复制引用，不复制对象。

## 可变默认参数

```python
def bad(x, acc=[]):   # 默认值只创建一次
    acc.append(x)
    return acc
```

修复：

```python
def good(x, acc=None):
    if acc is None:
        acc = []
    acc.append(x)
    return acc
```

## 拷贝

```python
import copy

shallow = a.copy()        # 浅拷贝
deep = copy.deepcopy(a)   # 深拷贝
```

浅拷贝只复制外层；嵌套对象仍共享。

## 相等与身份

```python
a == b   # 值相等
a is b   # 同一对象
```

不要用 `is` 比较字符串/数字；`is` 适合 `None`、哨兵对象。

## 不可变

- `int`、`str`、`tuple` 不可变
- `list`、`dict`、`set` 可变
- 可变对象不能做 dict key/set 元素
- 把可变对象放进 tuple，tuple 仍“部分可变”

## 结论

- 赋值不复制对象
- 默认参数不要用可变对象
- 需要隔离就显式 copy/deepcopy
- `is` 比较身份，`==` 比较值
- 数据结构设计优先不可变/局部所有权

## 验证

复现可变默认参数 bug；用 `id()` 观察引用；用深拷贝修复嵌套列表。
