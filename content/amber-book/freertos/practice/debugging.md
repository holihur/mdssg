---
title: 04 调试、Trace 与现场诊断
date: 2026-12-13
tags: [freertos, 嵌入式, 琥珀书]
description: SWD、断言、栈水位、任务状态、Trace、Fault 现场与现场复位日志。
---

> **本章产出**：一套从“板子不亮”到“能定位任务卡死/栈溢出/死锁/中断风暴”的排障流程。

## 先分层定位

```mermaid
flowchart TD
  A["现象"] --> B{"能连上调试器?"}
  B -->|否| C["供电/时钟/复位/启动引脚"]
  B -->|是| D{"停在哪个异常?"}
  D -->|HardFault| E["保存 CFSR/PC/LR/栈"]
  D -->|正常运行| F["看任务状态/栈水位/CPU"]
  F --> G["死锁/饿死/队列满/中断风暴"]
```

## 调试器能看到的

- **暂停**：查看各任务 PC/LR、当前状态（Ready/Blocked/Suspended）、阻塞对象。
- **断点**：不要在 ISR 里长期停住；断点命中后外设可能溢出。
- **Watchpoint**：抓“谁改了这个变量”，比加打印更快。
- **SWO/RTT**：低开销日志/时间戳；注意不要在高频 ISR 里同步打印。
- **寄存器/外设视图**：确认时钟、中断使能、DMA 状态。

## FreeRTOS 自带观测

打开：

```c
#define configUSE_TRACE_FACILITY            1
#define configGENERATE_RUN_TIME_STATS       1
#define configUSE_STATS_FORMATTING_FUNCTIONS 1
```

- `uxTaskGetStackHighWaterMark`：每个任务历史最低剩余栈。
- `vTaskList` / `vTaskGetRunTimeStats`：任务状态、优先级、运行时间（需要打印缓冲；不要在中断里调用）。
- `xPortGetMinimumEverFreeHeapSize`：内核堆历史最低。
- `uxTaskGetNumberOfTasks`、`xTaskGetTickCount`：数量与 tick 进展。

运行时间统计需要配置一个高精度计数器（如 DWT CYCCNT）和 `portCONFIGURE_TIMER_FOR_RUN_TIME_STATS`/`portGET_RUN_TIME_COUNTER_VALUE`，按 port 要求实现。

## 常见症状与原因

| 症状 | 优先检查 |
| --- | --- |
| 随机 HardFault | 栈溢出、野指针、数组越界、DMA/缓存、中断优先级 |
| 某个任务永不运行 | 更高优先级忙等、调度器未启动、`vTaskSuspend`、队列等待无事件 |
| 系统还能跑但响应慢 | 中断风暴、临界区过长、频繁 malloc、日志阻塞、优先级反转 |
| 看门狗复位 | 关键任务死锁/饿死、喂狗逻辑掩盖问题、启动阶段窗口不足 |
| 串口乱码/丢包 | 波特率/时钟、ISR 耗时、DMA 覆盖、队列满策略 |
| 低功耗电流高 | 唤醒源抖动、外设未关、tick 未停、GPIO 漏电 |

## 现场 Crash Dump

在 `.noinit`/备份 SRAM 保存：

- magic/版本/长度/CRC
- 复位原因、启动计数
- Fault 类型（CFSR/HFSR/MMFAR/BFAR）、PC/LR/SP/压栈寄存器
- 当前任务名/句柄（若可安全取得）、tick
- 最近日志环形缓冲索引

启动时先检查 magic/CRC，再决定上报或清除；上报要限速，避免“重启→上报失败→复位”的死循环。

## 栈溢出与内存破坏

1. 开启 `configCHECK_FOR_STACK_OVERFLOW 2`，保存任务名后复位。
2. 审查大局部数组、递归、`printf`/`snprintf`、浮点上下文。
3. 在链接脚本中给栈区加哨兵/使用 MPU 栈保护（若芯片支持）。
4. 用 watchpoint 抓越界写入；注意栈溢出可能发生在中断嵌套时的任务栈。

## 日志设计

- 中断里只记录计数/环形缓冲，绝不同步打印。
- 日志带 tick、任务/模块、等级；环形缓冲保留最近 N 条，崩溃后能取。
- 日志本身可能阻塞/耗时，发布版分级开关；关键故障路径不要依赖日志才能安全。

## 验证

- 人工制造栈溢出、队列满、死锁、看门狗复位，确认现场记录能区分。
- 在 100% 负载、满日志、全通信场景下复测栈水位和 CPU 占用。
- 断电重启 100 次，确认启动/复位原因计数正确。

下一章：[05 低功耗与 Tickless Idle](/posts/amber-book/freertos/practice/low-power/)。
