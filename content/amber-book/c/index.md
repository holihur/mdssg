---
title: C：机器契约
date: 2026-12-12
tags: [c, 琥珀书]
description: 14 章已全部落地：从编译链接、对象表示和指针边界写到 ABI、系统调用、分配器和 C 项目。
---

> **C 不是“简单语言”。** 语言小，契约大。

C 的每一行最终都要落到机器、ABI 和操作系统上。这个栏目按四个部分推进：

```text
Part 1  基础        编译、类型、指针、函数与 ABI
Part 2  内存与系统  分配器、UB、POSIX、线程、调试
Part 3  项目        arena、mini shell、HTTP server、C ABI 库
Part 4  质量        fuzz、sanitizer、ABI/API 审查
```

## Part 1 基础

| # | 章节 | 核心问题 |
| --- | --- | --- |
| 01 | [编译、链接与目标文件](/posts/amber-book/c/toolchain/) | 从 `.c` 到可执行文件，中间发生了什么 |
| 02 | [类型、对象表示、整数与对齐](/posts/amber-book/c/types/) | `sizeof`、补码、溢出、严格别名 |
| 03 | [指针、数组、字符串与边界](/posts/amber-book/c/pointers/) | 指针算术、数组退化、`char*` 不是字符串 |
| 04 | [函数、调用约定、栈帧与 ABI](/posts/amber-book/c/abi/) | 参数怎么传、返回值放哪、谁清理栈 |

## Part 2 内存与系统

| # | 章节 | 核心问题 |
| --- | --- | --- |
| 05 | [分配器、UB 与严格别名](/posts/amber-book/c/allocator/) | 为什么 `-O2` 会把“能跑”变成“炸” |
| 06 | [POSIX I/O、fd 与错误处理](/posts/amber-book/c/posix/) | 部分读写、`errno`、EINTR、资源释放 |
| 07 | [线程、atomics 与内存序](/posts/amber-book/c/threads/) | 数据竞争、happens-before、锁与无锁 |
| 08 | [gdb、sanitizer、valgrind](/posts/amber-book/c/debugging/) | 从崩溃现场到根因 |

## Part 3 项目

| # | 项目 | 交付物 |
| --- | --- | --- |
| 09 | [arena allocator + 内存调试器](/posts/amber-book/c/arena/) | 可观测的分配器，能抓泄漏、越界、重复释放 |
| 10 | [mini shell](/posts/amber-book/c/shell/) | fork/exec/pipe/重定向/作业控制 |
| 11 | [HTTP/1.1 静态服务器](/posts/amber-book/c/http-server/) | socket、epoll、请求解析、超时 |
| 12 | [稳定 C ABI 的 `wire` 库](/posts/amber-book/c/wire/) | 不透明句柄、错误码、版本、共享库 |

## Part 4 质量

| # | 章节 | 核心问题 |
| --- | --- | --- |
| 13 | [fuzz、sanitizer、CI](/posts/amber-book/c/fuzz/) | AFL/libFuzzer、ASan/UBSan、回归 |
| 14 | [ABI/API 审查与 AI 代码](/posts/amber-book/c/review/) | 谁能调用、谁能链接、AI 会写出哪些 UB |

## 怎么用

- 不背语法：每章先给一个会坏的程序，再给证据
- 不跳过工具：`cc -c`、`nm`、`objdump`、gdb、sanitizer 是正文的一部分
- 不把“能跑”当结论：没有边界测试和失败路径，就不算完成

从[编译、链接与目标文件](/posts/amber-book/c/toolchain/)开始。
