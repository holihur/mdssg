---
title: A FreeRTOSConfig.h 配置速查
date: 2026-12-13
tags: [freertos, 嵌入式, 琥珀书]
description: FreeRTOSConfig.h 常用配置宏：调度、内存、定时器、钩子、中断与 Cortex-M 映射。
---

> 配置项不是“越多越好”。每一项都改变内核行为、RAM/Flash 或实时性；项目里应为非默认值写理由。

## 调度与 Tick

| 宏 | 常用值 | 说明 |
| --- | --- | --- |
| `configUSE_PREEMPTION` | `1` | 抢占式调度；`0` 协作式（少用） |
| `configUSE_TIME_SLICING` | `1` | 同优先级按 tick 轮转 |
| `configTICK_RATE_HZ` | `1000` | tick 频率；影响时间精度/中断开销/低功耗 |
| `configCPU_CLOCK_HZ` | 芯片主频 | 与时钟树一致 |
| `configMAX_PRIORITIES` | `5`–`8` | 优先级数量；数值越大优先级越高 |
| `configMINIMAL_STACK_SIZE` | `128` | Idle 等最小栈（单位 `StackType_t`） |
| `configMAX_TASK_NAME_LEN` | `12`–`16` | 任务名长度（含终止符约束） |
| `configUSE_16_BIT_TICKS` | `0` | 32 位 tick；8 位 MCU 才考虑 1 |
| `configIDLE_SHOULD_YIELD` | `1` | Idle 与同优先级任务让出行为 |

## 内存与对象

| 宏 | 说明 |
| --- | --- |
| `configSUPPORT_DYNAMIC_ALLOCATION` | 允许动态创建任务/队列等 |
| `configSUPPORT_STATIC_ALLOCATION` | 允许静态创建；需提供 Idle/Timer 内存回调 |
| `configTOTAL_HEAP_SIZE` | 内核堆大小（仅 `pvPortMalloc` 管理的区域） |
| `configUSE_MUTEXES` | 互斥量 |
| `configUSE_RECURSIVE_MUTEXES` | 递归互斥量 |
| `configUSE_COUNTING_SEMAPHORES` | 计数信号量 |
| `configUSE_TASK_NOTIFICATIONS` | 任务通知（建议开） |
| `configQUEUE_REGISTRY_SIZE` | 队列注册表（调试/可视化用，0 可关） |

## 定时器与钩子

| 宏 | 说明 |
| --- | --- |
| `configUSE_TIMERS` | 软件定时器 |
| `configTIMER_TASK_PRIORITY` | 定时器服务任务优先级 |
| `configTIMER_QUEUE_LENGTH` | 定时器命令队列长度 |
| `configTIMER_TASK_STACK_DEPTH` | 定时器服务任务栈 |
| `configUSE_IDLE_HOOK` | Idle 钩子（低功耗/WFI） |
| `configUSE_TICK_HOOK` | tick 钩子（尽量短） |
| `configCHECK_FOR_STACK_OVERFLOW` | 1/2 栈溢出检测 |
| `configUSE_MALLOC_FAILED_HOOK` | 堆分配失败钩子 |
| `configUSE_TRACE_FACILITY` | 任务列表/状态调试 |
| `configGENERATE_RUN_TIME_STATS` | CPU 占用统计（需 timer 回调） |

## 中断与 Cortex-M 映射

| 宏 | 说明 |
| --- | --- |
| `configPRIO_BITS` / `configLIBRARY_MAX_SYSCALL_INTERRUPT_PRIORITY` | Cortex-M 优先级位数/库配置 |
| `configMAX_SYSCALL_INTERRUPT_PRIORITY` | 可调用 RTOS API 的中断优先级阈值（数值越大越低） |
| `configKERNEL_INTERRUPT_PRIORITY` | 内核自身中断优先级（通常最低） |
| `vPortSVCHandler` | 映射到 `SVC_Handler` |
| `xPortPendSVHandler` | 映射到 `PendSV_Handler` |
| `xPortSysTickHandler` | 映射到 `SysTick_Handler` |

## configASSERT

```c
#define configASSERT(x) do { if ((x) == 0) { \
    taskDISABLE_INTERRUPTS(); \
    for (;;) { } \
} } while (0)
```

`configASSERT` 应该能抓到：队列/信号量非法参数、优先级越界、ISR 优先级错误、静态内存回调缺失。生产版不要简单置空：至少记录/计数/安全复位。

## 配置检查清单

- `configCPU_CLOCK_HZ` 与实际系统时钟一致吗？
- `configTOTAL_HEAP_SIZE` 与 map/运行时堆水位一致吗？
- `configMAX_SYSCALL_INTERRUPT_PRIORITY` 与所有调用 FromISR 的中断优先级兼容吗？
- 栈溢出/分配失败钩子在发布版还有策略吗？
- 软件定时器任务的优先级/队列/栈经过计算了吗？

下一章：[B 类型、宏与命名约定](/posts/amber-book/freertos/reference/types/)。
