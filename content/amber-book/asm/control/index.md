---
title: 05 控制流：比较、跳转与循环
date: 2026-12-13
tags: [asm, 琥珀书]
description: flags、cmp/test、jcc、循环和跳转表。
---

> **问题**　`if (a < b)` 在机器上到底变成了什么？

## flags

```asm
cmp %rsi, %rdi   # 计算 rdi - rsi，设置 flags，不保存结果
je  equal
jl  less
jg  greater
```

- `cmp a,b` 相当于 `a - b`，只改 flags
- `test a,b` 做按位与，只改 flags；`test %rax,%rax` 判断零
- `ZF` 零、`SF` 符号、`CF` 进位、`OF` 溢出

## 条件跳转

```asm
cmp $10, %rax
jge done        # rax >= 10
inc %rax
jmp loop
done:
```

无符号比较用 `ja/jb/jae/jbe`；有符号用 `jg/jl/jge/jle`。

## 循环

```asm
xor %rcx, %rcx
loop:
    add %rcx, %rax
    inc %rcx
    cmp $10, %rcx
    jl loop
```

编译器常把循环变成：

```asm
test %rcx, %rcx
jle done
lea (%rdi,%rcx,4), %rax
...
```

## 跳转表

`switch` 密集时，编译器可能生成跳转表：

```asm
jmp *table(,%rax,8)
```

这比一长串 `cmp/je` 快，但增加间接跳转和分支预测成本。

## 结论

- `cmp`/`test` 只设置 flags，不保存结果
- 有符号/无符号要用不同的 `jcc`
- 循环通常被优化成计数向下、指针递增
- 跳转表不是总是更快；看分支预测和缓存

## 验证

```bash
gcc -O2 -S control.c -o control.s
```

写一个 `switch` 和 `for`，在汇编里找跳转表和循环条件。
