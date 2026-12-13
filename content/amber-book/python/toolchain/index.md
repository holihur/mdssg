---
title: 01 工具链与项目布局
date: 2026-12-13
tags: [python, 琥珀书]
description: venv、src layout、pyproject、入口点和可复现运行。
---

> **问题**　为什么脚本在你这能跑，换台机器就 `ModuleNotFoundError`？

## 虚拟环境

```bash
python3 -m venv .venv
source .venv/bin/activate
python -V
pip install -e .
```

不要用系统 Python 装项目依赖。

## 布局

```text
project/
├── pyproject.toml
├── src/
│   └── myapp/
│       ├── __init__.py
│       ├── cli.py
│       └── core.py
└── tests/
    └── test_core.py
```

`src` 布局避免“当前目录恰好能 import”的假象。

## pyproject

```toml
[project]
name = "myapp"
version = "0.1.0"
requires-python = ">=3.12"
dependencies = ["httpx>=0.27"]

[project.scripts]
myapp = "myapp.cli:main"
```

- 依赖写范围，锁文件固定实际版本
- 入口点让 `myapp` 成为命令
- `requires-python` 是兼容性声明

## 结论

- 每个项目一个 venv，不混装
- 用 `src` 布局验证安装后的导入
- 入口点统一 CLI
- 依赖和 Python 版本都要声明
- 能 `pip install .` 后再运行，才算可复现

## 验证

从空目录建一个 `src` 布局项目，`pip install -e .`，在项目外运行 `myapp`；删除 venv 后重建一次。
