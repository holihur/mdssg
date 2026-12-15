---
title: 术语表
date: 2026-12-13
tags: [freertos, 嵌入式, 琥珀书]
description: FreeRTOS 常用中英文术语、缩写与一句话解释。
---

| 术语 | 英文 | 解释 |
| --- | --- | --- |
| 任务 | Task | 独立栈和 TCB、由调度器调度的执行流 |
| 任务控制块 | TCB | 保存任务状态、优先级、栈顶、事件/通知等元数据 |
| 就绪 | Ready | 可运行但尚未被调度器选中 |
| 阻塞 | Blocked | 等待队列/信号量/通知/延时，不参与调度直到事件或超时 |
| 挂起 | Suspended | 被显式挂起，不参与调度且不超时 |
| 调度器 | Scheduler | 选择最高优先级就绪任务运行的内核部分 |
| 抢占 | Preemption | 更高优先级任务就绪时立即获得 CPU |
| 时间片 | Time Slicing | 同优先级就绪任务按 tick 轮转 |
| Tick | Tick | 内核时间单位，由 SysTick/port 产生 |
| 上下文切换 | Context Switch | 保存当前任务寄存器现场并恢复下一任务现场 |
| Idle 任务 | Idle Task | 无就绪任务时运行的最低优先级任务 |
| 队列 | Queue | 固定大小项目的值拷贝 FIFO |
| 信号量 | Semaphore | 二值/计数同步原语，无持有者 |
| 互斥量 | Mutex | 有持有者、支持优先级继承的锁 |
| 递归互斥量 | Recursive Mutex | 同一任务可重入的互斥量 |
| 优先级继承 | Priority Inheritance | 高优先级任务等锁时，持有者临时提升优先级 |
| 优先级反转 | Priority Inversion | 高优先级任务因低优先级持有者被中优先级抢占而间接阻塞 |
| 事件组 | Event Group | 多位布尔事件集合，可等待任意/全部位 |
| 任务通知 | Task Notification | 绑定到单个任务 TCB 的轻量值/计数通知 |
| 流缓冲 | Stream Buffer | 字节流缓冲，可带触发水位 |
| 消息缓冲 | Message Buffer | 带消息长度的变长消息缓冲 |
| 软件定时器 | Software Timer | 由定时器服务任务执行回调的定时器 |
| 定时器服务任务 | Timer Service Task | 处理定时器命令并运行回调的内核任务 |
| 临界区 | Critical Section | 短暂屏蔽可管理中断/调度的代码区 |
| 调度器暂停 | Suspended Scheduler | `vTaskSuspendAll`，暂停任务切换但中断仍可运行 |
| FromISR | FromISR | 可在中断服务程序调用的 API 变体 |
| PendSV | PendSV | Cortex-M 最低优先级异常，用于上下文切换 |
| SysTick | SysTick | Cortex-M 内核定时器，常用于 RTOS tick |
| 栈水位 | Stack High Water Mark | 历史最低剩余栈，用于估算栈余量 |
| 堆水位 | Heap High Water Mark | 历史最低空闲内核堆 |
| 静态分配 | Static Allocation | 对象存储由应用在编译期/静态区提供 |
| 优先级 | Priority | FreeRTOS 任务优先级数值越大越高；Cortex-M 中断优先级数值越小越高 |
| 看门狗 | Watchdog | 独立/窗口定时复位电路，用于检测软件失控 |
| Tickless Idle | Tickless Idle | 空闲时停止周期 tick 并进入低功耗，按最近唤醒时间恢复 |
| CMSIS-RTOS2 | CMSIS-RTOS2 | ARM 定义的 RTOS 抽象 API，可由 FreeRTOS wrapper 实现 |
| OTA | Over-the-Air Update | 远程/现场升级固件，通常配合 A/B 槽与回滚 |
| A/B 分区 | A/B Slots | 两个应用槽，升级非活动槽，失败可回滚 |
| HIL | Hardware-in-the-Loop | 真实硬件参与的自动化测试 |
| 断言 | configASSERT | 内核/项目内部不变量失败时停下并记录现场 |
| 任务通知值 | Notification Value | 任务 TCB 中的 32 位通知值/计数 |
| 队列注册表 | Queue Registry | 把队列名字注册给调试/可视化工具的机制 |

下一章：[工程检查清单](/posts/amber-book/freertos/appendix/checklist/)。
