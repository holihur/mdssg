---
title: 08 gdb、sanitizer、valgrind
date: 2026-12-13
tags: [c, 琥珀书]
description: 从崩溃现场到根因：core、gdb、ASan/UBSan/TSan 和 valgrind 各自能回答什么。
---

> **问题**　程序在客户机器上段错误，你手里只有一个 core 文件。

## gdb

```bash
cc -std=c17 -g -O0 crash.c -o crash
ulimit -c unlimited
./crash
gdb ./crash core
```

常用命令：

```text
bt          调用栈
frame N     切换栈帧
info locals 局部变量
p expr      打印表达式
x/16xb ptr  查看内存
thread apply all bt
```

## sanitizer

```bash
cc -fsanitize=address -g crash.c -o crash_asan
./crash_asan
```

- ASan：越界、use-after-free、double-free、泄漏
- UBSan：有符号溢出、空指针、错误移位
- TSan：数据竞争
- MSan：未初始化读取（需要专门构建）

## valgrind

```bash
valgrind --leak-check=full --error-exitcode=1 ./crash
```

适合没有 sanitizer 的平台，但更慢。

## 结论

- 先保存 core/复现环境，再改代码
- ASan 抓内存，UBSan 抓 UB，TSan 抓竞争
- gdb 看“当时发生了什么”，sanitizer 看“违反了哪条规则”
- 修复后把最小复现加入测试

## 验证

```bash
cc -g -O0 -fsanitize=address crash.c -o crash
./crash
gdb ./crash
```

能根据 `bt` 和 ASan 报告指出同一处根因，才算完成。
