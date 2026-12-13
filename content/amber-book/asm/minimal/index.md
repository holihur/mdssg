---
title: 01 最小汇编程序与工具链
date: 2026-12-13
tags: [asm, 琥珀书]
description: 从 _start 到 exit：as、ld、syscall 和 objdump。
---

> **问题**　不链接 libc，一个能打印字符串并退出的程序最小长什么样？

## 代码

```asm
.global _start
.text
_start:
    mov $1, %rax          # sys_write
    mov $1, %rdi          # stdout
    lea msg(%rip), %rsi   # buffer
    mov $6, %rdx          # length
    syscall

    mov $60, %rax         # sys_exit
    xor %rdi, %rdi        # status 0
    syscall

.section .rodata
msg: .ascii "hello\n"
```

## 构建

```bash
as -o hello.o hello.s
ld -o hello hello.o
./hello
# hello
```

`file hello`：

```text
ELF 64-bit LSB executable, x86-64, statically linked, not stripped
```

## 反汇编

```bash
objdump -d -M intel hello
```

```text
401000: mov    rax,0x1
401007: mov    rdi,0x1
40100e: lea    rsi,[rip+0xfeb]  # 402000 <msg>
401015: mov    rdx,0x6
40101c: syscall
40101e: mov    rax,0x3c
401025: xor    rdi,rdi
401028: syscall
```

## 结论

- `_start` 是 ELF 入口，不经过 libc
- 系统调用号放 `rax`，参数放 `rdi/rsi/rdx/...`
- `syscall` 进入内核；返回值在 `rax`
- `.rodata` 是只读数据；`lea` 取地址，不读内存
- `ld` 只链接目标文件，不提供 libc

## 边界

- 这里的系统调用号是 Linux x86-64；其他平台不同
- 没有 libc 初始化，不能直接调用 `printf`
- `msg` 长度必须手动算；`len = . - msg` 可以自动算
- 静态链接的默认地址和 PIE/ASLR 有关，不要硬编码运行时地址

## 验证

把 `hello` 改成 `len = . - msg`，重新构建并运行；再用 `objdump` 找到 `msg` 地址。
