---
title: 02 类型与协议
date: 2026-12-13
tags: [python, 琥珀书]
description: 动态类型、typing、Protocol、Optional 和运行时校验的边界。
---

> **问题**　Python 不检查类型，为什么还要写类型标注？

类型标注不是运行时保证，是**给工具和读者的契约**。

## 基础

```python
def greet(name: str, times: int = 1) -> str:
    return ("hello " + name + "\n") * times
```

- `mypy` / `pyright` 做静态检查
- 运行时仍然可以传错类型
- 边界（API、CLI、JSON）仍需校验

## Optional

```python
def find(key: str) -> str | None:
    ...
```

调用方必须处理 `None`；不要用空字符串表示“没有”。

## Protocol

```python
from typing import Protocol

class Reader(Protocol):
    def read(self, n: int) -> bytes: ...

def load(r: Reader) -> bytes:
    return r.read(1024)
```

结构化子类型：不要求继承，只要求方法形状。

## 容器

```python
from collections.abc import Iterable

def total(xs: Iterable[int]) -> int:
    return sum(xs)
```

参数尽量用抽象接口（`Iterable`、`Sequence`、`Mapping`），返回值用具体类型。

## 运行时校验

```python
def parse_port(value: object) -> int:
    if not isinstance(value, int) or isinstance(value, bool):
        raise TypeError("port must be int")
    if not 0 <= value <= 65535:
        raise ValueError("port out of range")
    return value
```

外部输入（JSON、环境变量、HTTP）必须校验；类型标注不能替代。

## 结论

- 类型标注给静态工具，不给运行时
- 用 `Protocol` 表达能力，少用继承
- 边界必须显式校验
- `Any` 是逃生舱，不是默认
- 类型检查通过不等于逻辑正确

## 验证

给一个模块加 `mypy --strict`，修复错误；再故意传错类型，确认运行时校验能拦住。
