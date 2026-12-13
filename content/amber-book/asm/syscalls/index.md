---
title: 07 Linux 系统调用
date: 2026-12-13
tags: [asm, 琥珀书]
description: syscall ABI、返回值、errno 和最小 cat。
---

> **问题**　不调用 libc，怎样读文件并写到 stdout？

## ABI

x86-64 Linux：

```text
rax  系统调用号
rdi  第 1 参数
rsi  第 2 参数
rdx  第 3 参数
r10  第 4 参数
r8   第 5 参数
r9   第 6 参数
syscall 指令进入内核
返回值在 rax；负值是 -errno
```

常用：

```text
0  read
1  write
2  open
3  close
60 exit
```

## 最小 cat

```asm
.global _start
.text
_start:
    mov $0, %rax        # read
    mov $0, %rdi        # stdin
    lea buf(%rip), %rsi
    mov $4096, %rdx
    syscall

    cmp $0, %rax
    jle done

    mov %rax, %rdx      # 读到的字节数
    mov $1, %rax        # write
    mov $1, %rdi        # stdout
    lea buf(%rip), %rsi
    syscall

done:
    mov $60, %rax
    xor %rdi, %rdi
    syscall

.bss
buf: .skip 4096
```

这只是一次读写；真实 `cat` 要循环到 EOF。

## 错误

- `rax < 0`：`-errno`，例如 `-EINTR`
- 系统调用被信号打断时重试
- `read` 返回 0 表示 EOF
- `write` 可能部分写；要循环

## 结论

- 系统调用不是函数调用；ABI 不同
- 参数寄存器顺序要记准
- 返回值负数表示错误
- 必须处理部分读写和 EINTR
- 最小 cat 也需要循环和错误处理

## 验证

```bash
as -o cat.o cat.s
ld -o cat cat.o
echo hello | ./cat
```

改成循环读到 EOF，再用 `strace` 观察 read/write。
