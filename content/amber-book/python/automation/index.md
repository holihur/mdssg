---
title: 11 自动化：CLI、文件与 subprocess
date: 2026-12-13
tags: [python, 琥珀书]
description: argparse、pathlib、subprocess 的边界、退出码和可测试脚本。
---

> **问题**　一个“临时脚本”怎么变成别人敢用的工具？

## CLI

```python
import argparse

def main(argv=None):
    p = argparse.ArgumentParser()
    p.add_argument("path")
    p.add_argument("--dry-run", action="store_true")
    args = p.parse_args(argv)
    return run(args)

if __name__ == "__main__":
    raise SystemExit(main())
```

- `main(argv)` 可测试
- 退出码：0 成功，非 0 失败
- `--dry-run` 降低误操作

## 文件

```python
from pathlib import Path

for path in Path("logs").rglob("*.log"):
    with path.open(encoding="utf-8") as f:
        for line in f:
            ...
```

`pathlib` 比字符串拼接安全；注意编码、符号链接、权限。

## subprocess

```python
import subprocess

cp = subprocess.run(
    ["git", "status", "--porcelain"],
    text=True, capture_output=True, check=False,
)
if cp.returncode != 0:
    raise RuntimeError(cp.stderr)
```

- 参数用列表，不用 `shell=True`
- 不拼接用户输入到 shell
- 检查退出码
- 大输出要流式/限制

## 结论

- CLI 要有 `--help`、错误信息和退出码
- 文件操作显式编码/路径
- subprocess 不用 shell 拼接
- 脚本也要测试和日志

## 验证

把脚本改成 `main(argv)`，用临时目录和 fake 命令测试；检查非零退出码。
