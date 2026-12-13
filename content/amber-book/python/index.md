---
title: Python：工程与自动化
date: 2026-12-13
tags: [python, 琥珀书]
description: 12 章：类型、对象模型、打包、测试、并发、asyncio、性能、自动化和 AI 工程。
---

> Python 的语法很短，工程问题很长：动态类型、环境、依赖、GIL、异步和隐式行为。

这个栏目按“能维护的 Python 项目”组织，不是语法速成。

## 章节

| # | 章节 | 核心问题 |
| --- | --- | --- |
| 01 | [工具链与项目布局](/posts/amber-book/python/toolchain/) | venv、模块、入口和 `pyproject.toml` |
| 02 | [类型与协议](/posts/amber-book/python/types/) | 动态类型怎么加上可检查的边界 |
| 03 | [对象、可变性与别名](/posts/amber-book/python/objects/) | 为什么默认参数和浅拷贝会咬人 |
| 04 | [迭代器、生成器与上下文管理器](/posts/amber-book/python/iterators/) | 惰性、资源释放和 `with` |
| 05 | [异常、日志与错误边界](/posts/amber-book/python/errors/) | 什么时候捕获，什么时候让它冒泡 |
| 06 | [打包、依赖与可复现环境](/posts/amber-book/python/packaging/) | `pyproject`、锁文件、版本和安装 |
| 07 | [测试：unittest、mock 与覆盖率](/posts/amber-book/python/testing/) | 怎么测动态语言 |
| 08 | [并发：线程、GIL 与进程](/posts/amber-book/python/concurrency/) | 什么时候线程有用，什么时候没用 |
| 09 | [asyncio：任务、取消与超时](/posts/amber-book/python/asyncio/) | 事件循环不是多线程 |
| 10 | [性能：cProfile、内存与边界](/posts/amber-book/python/performance/) | 先测量，再决定是否离开 Python |
| 11 | [自动化：CLI、文件与 subprocess](/posts/amber-book/python/automation/) | 把脚本变成可维护工具 |
| 12 | [AI 工程：API、重试、流式与评测](/posts/amber-book/python/ai/) | AI 应用的质量边界 |

从[工具链与项目布局](/posts/amber-book/python/toolchain/)开始。
