---
title: 05 异常、日志与错误边界
date: 2026-12-13
tags: [python, 琥珀书]
description: 捕获什么、何时包装、日志在哪打、异常链怎么保留。
---

> **问题**　为什么 `except Exception: pass` 会让线上问题消失？

## 只捕获能处理的

```python
try:
    value = int(text)
except ValueError:
    value = 0
```

不要捕获所有异常；除非在边界统一记录并重新抛出。

## 包装与链

```python
class ConfigError(Exception):
    pass

try:
    load_config(path)
except OSError as exc:
    raise ConfigError(f"load {path}") from exc
```

`from` 保留异常链；`raise ... from None` 会隐藏原因，谨慎使用。

## 日志

```python
import logging

logger = logging.getLogger(__name__)

try:
    do_work()
except Exception:
    logger.exception("do_work failed")
    raise
```

- 在边界记录一次，不要每层都打
- `logger.exception` 包含堆栈
- 不要记录密码/token
- 日志要带上下文（ID、路径、参数摘要）

## 结论

- 只捕获你知道怎么恢复的异常
- 包装时保留 `__cause__`
- 边界记录日志并重新抛出
- 不要用异常做正常控制流
- `finally`/`with` 负责清理

## 验证

把 `except Exception: pass` 改成记录并抛出；用 `raise ... from` 观察 traceback 链。
