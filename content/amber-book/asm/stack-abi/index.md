---
title: 04 栈、函数调用与 ABI
date: 2026-12-13
tags: [asm, 琥珀书]
description: rsp/rbp、call/ret、System V 参数寄存器和 16 字节栈对齐。
---

> **问题**　为什么 `call` 之前栈必须对齐到 16 字节？

## 栈

```asm
push %rbp          # rsp -= 8, [rsp] = rbp
mov %rsp, %rbp     # 建立帧指针
sub $16, %rsp      # 局部变量空间
...
leave              # mov rbp,rsp; pop rbp
ret
```

栈向低地址增长。

## call/ret

```asm
call func          # push 返回地址，跳转
ret                # pop 返回地址，跳转
```

## System V AMD64 参数

```text
1: rdi
2: rsi
3: rdx
4: rcx
5: r8
6: r9
7+: 栈
返回值: rax（浮点 xmm0）
```

调用者保存：rax, rcx, rdx, rsi, rdi, r8-r11  
被调用者保存：rbx, rbp, r12-r15

## 对齐

在 `call` 指令执行时，`rsp` 通常要求 16 字节对齐；进入函数后 `rsp+8` 对齐（因为返回地址已压栈）。编译器会在 prologue 里减掉合适的空间。

如果手写汇编调用 libc，不对齐可能让 `movaps` 崩溃。

## 结论

- `call` 压返回地址，`ret` 弹出
- 参数寄存器固定；第 7 个参数开始走栈
- 被调用者要保存 rbx/rbp/r12-r15
- 栈对齐是 ABI 要求，不是建议
- `leave` 是 `mov rbp,rsp; pop rbp` 的简写

## 验证

```bash
gcc -O0 -S call.c -o call.s
```

找到 `main` 调用函数的参数寄存器和 `sub $..., %rsp`，解释对齐。
