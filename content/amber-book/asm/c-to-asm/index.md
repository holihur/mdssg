---
title: 08 从 C 到汇编
date: 2026-12-13
tags: [asm, 琥珀书]
description: 用 gcc -S 和 objdump 读编译器输出，理解优化前后的真实代码。
---

> **问题**　同一段 C，`-O0` 和 `-O2` 的汇编为什么差这么多？

## 生成

```bash
gcc -O0 -S -masm=intel add.c -o add.O0.s
gcc -O2 -S -masm=intel add.c -o add.O2.s
objdump -d -M intel a.out
```

C：

```c
int add(int a, int b) { return a + b; }
```

`-O2` 可能只剩：

```asm
lea eax, [rdi + rsi]
ret
```

- 参数在 `edi/esi`（32 位）
- 返回值在 `eax`
- `lea` 完成加法
- 没有栈帧

## 读法

1. 找参数寄存器
2. 找返回值
3. 找函数序言/尾声
4. 找内存访问
5. 找分支和循环
6. 找内联/向量化

## 优化后常见模式

- 小函数内联，符号消失
- 循环展开
- `lea` 代替乘法
- 条件移动 `cmov` 代替分支
- SIMD 指令处理数组
- 尾调用变成 `jmp`

## 结论

- `-O0` 适合看源码结构，不适合看性能
- `-O2` 的代码可能和源码结构完全不同
- 先看 ABI 寄存器，再看数据流
- 内联后函数边界消失；用 `-fno-inline` 辅助阅读
- 不要用汇编反推未定义行为；优化器假设 UB 不会发生

## 验证

对 `add`、`max`、字符串复制各生成 O0/O2 汇编，找出参数、返回值和内存访问。
