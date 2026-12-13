---
title: 07 测试：unittest、mock 与覆盖率
date: 2026-12-13
tags: [python, 琥珀书]
description: 表驱动、fixture、mock 边界、异常路径和动态语言的测试策略。
---

> **问题**　Python 没有编译期检查，测试要补哪些洞？

## unittest

```python
import unittest

class TestParsePort(unittest.TestCase):
    def test_valid(self):
        self.assertEqual(parse_port("8080"), 8080)

    def test_bad(self):
        with self.assertRaises(ValueError):
            parse_port("70000")
```

## pytest

```python
import pytest

@pytest.mark.parametrize("value,expected", [
    ("0", 0), ("65535", 65535),
])
def test_ok(value, expected):
    assert parse_port(value) == expected

def test_bad():
    with pytest.raises(ValueError):
        parse_port("65536")
```

pytest 的 fixture/参数化更简洁；标准库 `unittest` 无需依赖。

## mock

只 mock 边界：网络、时间、文件系统、随机数。

```python
def test_retry(monkeypatch):
    calls = []
    monkeypatch.setattr(client, "send", lambda: calls.append(1) or True)
    run_with_retry(client)
    assert calls
```

不要 mock 被测逻辑本身；那只是在测 mock。

## 覆盖率

```bash
coverage run -m pytest
coverage report -m
```

覆盖率高不代表断言有效。失败路径、边界、异常分支优先。

## 结论

- 参数化覆盖边界
- mock 只放在 I/O/时间/随机边界
- 断言具体值和异常类型
- 测试要能独立运行、无顺序依赖
- 覆盖率是线索，不是目标

## 验证

给一个解析函数写参数化测试，覆盖空、非法、边界；故意改坏实现，确认测试变红。
