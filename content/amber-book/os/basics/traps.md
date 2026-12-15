---
title: 06 中断、异常与陷阱入口
date: 2026-12-15
tags: [操作系统, 内核, 琥珀书]
description: RISC-V stvec、scause/stval/sepc、陷阱帧保存与分派、sret 返回。
---

> **本章产出**：能接住一次非法指令/ecall/定时器中断，保存现场、分派处理并正确返回。

## 陷阱是什么

中断/异常/系统调用统称 trap：CPU 停止当前流，保存少量状态，跳到陷阱入口。RISC-V S-mode：

- `stvec` 指向入口地址（直接/向量模式）。
- 硬件设置 `sepc`（返回地址）、`scause`（原因）、`stval`（附加信息）。
- 入口保存通用寄存器（陷阱帧），调用 C 处理函数，恢复寄存器，执行 `sret`。

## 陷阱帧

```c
struct trapframe {
    uint64_t ra, sp, gp, tp, t0, t1, t2, s0, s1;
    uint64_t a0, a1, a2, a3, a4, a5, a6, a7;
    uint64_t s2, s3, s4, s5, s6, s7, s8, s9, s10, s11;
    uint64_t t3, t4, t5, t6, sepc, sstatus;
};
```

入口汇编保存现场/切内核栈（`sscratch`），把 `trapframe*` 传给 C；返回前恢复并 `sret`。用户态进入内核需要从用户栈切到内核栈；`sscratch` 常用于保存内核栈/用户栈指针。

## 分派

```c
void trap_handler(struct trapframe *tf) {
    uint64_t cause = csrr_scause();
    if ((cause >> 63) == 1) { /* interrupt */ }
    else { /* exception: ecall, page fault, illegal instruction, ... */ }
}
```

常见 `scause`：ecall from U/S、非法指令、load/store/instruction page fault、断点、定时器中断。处理完按需修改 `sepc`（如 syscall 返回/跳过指令），再返回。

## 验证

- `ecall` 能进入陷阱并打印原因；返回后下一条指令继续。
- 非法内存访问能进入 page fault/异常处理并 panic 出 `sepc/stval/scause`。

下一卷：[内核卷：让程序跑起来](/posts/amber-book/os/kernel/)。
