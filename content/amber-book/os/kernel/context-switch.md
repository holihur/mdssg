---
title: 04 上下文切换与任务
date: 2026-12-15
tags: [操作系统, 内核, 琥珀书]
description: 内核线程、任务栈、callee-saved 寄存器保存、switch 汇编与首次运行。
---

> **本章产出**：能创建两个内核任务并切换执行，理解“任务就是一套寄存器 + 栈 + 状态”。

## 任务结构

```c
struct task {
    uint64_t sp;        // 保存的栈指针
    uint64_t ra;        // 入口/恢复地址
    void *stack;        // 栈底/大小
    int state;          // READY/RUNNING/BLOCKED
    struct task *next;
};
```

每个任务有自己的内核栈；创建时在栈上伪造陷阱/返回帧，使第一次 `switch_to` 能跳到任务入口。

## 切换

`switch_to(old, new)` 保存当前 callee-saved（`ra/sp/s0–s11`）到 `old`，从 `new` 恢复并 `ret`。调用者保存寄存器由调用约定/编译器处理；若涉及用户态，还需要陷阱帧/页表切换。

要点：

- 不能在普通 C 栈不确定时切换；内核线程入口不能 return，结束要调用 `task_exit()`。
- 栈对齐（RISC-V 16 字节）；首次进入任务要有合法 `ra`/栈帧。
- 单核先关闭中断或使用调度点保护就绪队列。

下一章：[05 调度器与时间片](/posts/amber-book/os/kernel/scheduler/)。
