---
title: 06 打包、依赖与可复现环境
date: 2026-12-13
tags: [python, 琥珀书]
description: pyproject、锁文件、版本范围、构建后端和可复现安装。
---

> **问题**　本地能跑、CI 能跑、生产装出来却是另一个版本，差在哪？

## pyproject

```toml
[build-system]
requires = ["hatchling"]
build-backend = "hatchling.build"

[project]
name = "myapp"
version = "0.1.0"
requires-python = ">=3.12"
dependencies = ["httpx>=0.27,<1"]
```

- 构建后端负责打包
- `dependencies` 是兼容范围
- 锁文件固定实际版本和哈希

## 锁文件

```bash
uv lock
uv sync --frozen
# 或 pip-tools / poetry / pdm 的等价命令
```

- 应用项目提交锁文件
- 库项目通常只提交 `pyproject` 和测试矩阵
- CI 用 `--frozen`/`--require-hashes` 验证

## 版本

- 语义化版本：破坏性/新增/修复
- 不要用 `==` 锁死库的所有传递依赖；用锁文件
- 私有源要认证，不要把 token 写进 URL

## 结论

- `pyproject` 是项目合同，锁文件是可复现快照
- 构建后端和依赖范围都要显式
- CI/生产用锁文件安装，不用 `pip install -U`
- 定期升级依赖，留出回归时间

## 验证

从空环境 `uv sync --frozen` 安装并运行；对比 `pip freeze` 和锁文件，确认没有漂移。
