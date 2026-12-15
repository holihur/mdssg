---
title: 术语与检查清单
date: 2026-12-15
tags: [操作系统, 内核, 琥珀书]
description: OS 常用术语表与阶段检查清单（启动/陷阱/内存/进程/系统调用/文件系统/发布）。
---

## 术语表

| 术语 | 英文 | 解释 |
| --- | --- | --- |
| 内核 | Kernel | 管理 CPU/内存/设备并为用户提供服务的核心 |
| 特权级 | Privilege Level | 硬件强制的权限层（M/S/U、Ring0/3、EL1/0） |
| 陷阱 | Trap | 中断/异常/系统调用导致控制转入内核 |
| 中断 | Interrupt | 异步外部事件（定时器/设备） |
| 异常 | Exception | 当前指令触发的同步事件（非法访问/ecall） |
| CSR | Control and Status Register | RISC-V 控制/状态寄存器 |
| SBI | Supervisor Binary Interface | 固件向 S 模式内核提供的调用接口 |
| 页表 | Page Table | 虚拟地址到物理地址映射与权限 |
| Sv39 | RISC-V 39-bit Virtual Memory | 三级页表、4 KiB 页 |
| TLB | Translation Lookaside Buffer | 页表缓存；改映射需刷新 |
| 页错误 | Page Fault | 访问未映射/无权限页触发异常 |
| 进程 | Process | 地址空间 + 执行上下文 + 资源 |
| 线程/任务 | Thread/Task | 调度执行流，可共享地址空间 |
| 上下文切换 | Context Switch | 保存/恢复寄存器与栈 |
| 调度器 | Scheduler | 选择下一个运行任务 |
| 系统调用 | System Call | 用户通过受控入口请求内核服务 |
| 用户态/内核态 | User/Kernel Mode | 低/高特权执行环境 |
| ELF | Executable and Linkable Format | 可执行/目标文件格式 |
| VFS | Virtual File System | 统一文件接口抽象 |
| inode | Inode | 文件元数据/数据位置 |
| IPC | Inter-Process Communication | 管道/消息/共享内存等 |
| 自旋锁 | Spinlock | 忙等锁，不能睡眠/长持有 |
| 睡眠锁 | Sleeping Lock/Mutex | 可阻塞的互斥锁 |
| DMA | Direct Memory Access | 设备直接访问内存 |
| MMIO | Memory-Mapped I/O | 通过内存地址访问设备寄存器 |
| CoW | Copy-on-Write | 写时复制，fork 优化 |
| 虚拟化 | Virtualization | 用硬件/软件运行多个 OS/VM |

## 阶段检查清单

- [ ] **启动**：链接地址/入口/栈/BSS/串口正确；能干净退出/重启。
- [ ] **陷阱**：trapframe 完整保存/恢复；`stvec/sscratch/sepc/scause/stval` 处理正确；能返回。
- [ ] **内存**：页分配不碰内核/保留区；Sv39 映射/权限/`satp`/`sfence.vma` 正确；页错误可诊断。
- [ ] **进程**：地址空间隔离、上下文切换、调度/时间片、退出回收；无栈/页表泄漏。
- [ ] **系统调用**：用户指针校验、错误返回、用户态不能越权；非法访问终止进程不崩内核。
- [ ] **文件/IPC**：fd/引用计数/并发读写；阻塞唤醒无丢失；错误路径可恢复。
- [ ] **工程**：自动构建/QEMU 测试/CI；panic/日志/调试文档；README 与里程碑演示可复现。

下一章：[操作系统目录](/posts/amber-book/os/)。
