---
title: 参考手册卷：API、配置与移植速查
date: 2026-12-13
tags: [freertos, 嵌入式, 琥珀书]
description: 参考手册导览：FreeRTOSConfig、类型、任务、队列/同步、定时器/通知、内存、中断、移植、CMSIS-RTOS2 与诊断。
---

> **本卷目标**：工程中随手查。每个条目给常用签名、关键限制、典型用法和坑，不复刻整份官方手册。

## 篇目

| 篇目 | 内容 |
| --- | --- |
| [A FreeRTOSConfig.h 配置速查](/posts/amber-book/freertos/reference/config/) | 调度、内存、定时器、钩子、中断 |
| [B 类型、宏与命名约定](/posts/amber-book/freertos/reference/types/) | `BaseType_t`、`TickType_t`、返回码、静态类型 |
| [C 任务 API](/posts/amber-book/freertos/reference/task-api/) | 创建、删除、延时、优先级、notification 入门 |
| [D 队列、信号量与事件组 API](/posts/amber-book/freertos/reference/queue-sync-api/) | 发送/接收、Take/Give、WaitBits |
| [E 定时器与任务通知 API](/posts/amber-book/freertos/reference/timer-notify-api/) | 定时器命令、通知、流/消息缓冲 |
| [F 内存与栈 API](/posts/amber-book/freertos/reference/memory-api/) | Heap、静态分配、水位、钩子 |
| [G 中断与临界区 API](/posts/amber-book/freertos/reference/isr-api/) | FromISR、临界区、延迟处理 |
| [H 移植层与 Cortex-M 中断优先级](/posts/amber-book/freertos/reference/porting/) | Port、PendSV、SysTick、优先级 |
| [I CMSIS-RTOS2 对照](/posts/amber-book/freertos/reference/cmsis/) | `osThread`、`osMessageQueue` 映射 |
| [J 诊断、错误码与常见问题](/posts/amber-book/freertos/reference/diagnostics/) | 断言、HardFault、死锁、栈溢出、饿死 |
| [术语表](/posts/amber-book/freertos/appendix/glossary/) | 中英文术语与短解释 |
| [工程检查清单](/posts/amber-book/freertos/appendix/checklist/) | 启动、任务、内存、中断、低功耗、发布 |

## 阅读约定

- API 签名以 FreeRTOS 11.x 公共头文件为参考；不同 port 和配置可能启用/禁用某些函数。
- 标有 **任务** 的 API 不能在 ISR 中调用；标有 **ISR** 的只能在中断上下文调用；标有 **任务/ISR** 的需要看版本/配置。
- `pdMS_TO_TICKS(ms)` 只适用于 `TickType_t` 能表示的范围；长时间等待注意 tick 溢出（`configUSE_16_BIT_TICKS` 尤其危险）。
- 所有 `x...` 返回 `BaseType_t` 的 API，必须检查 `pdPASS`/`pdTRUE` 或明确记录失败策略。
- 超时：`0` 立即返回，`portMAX_DELAY` 永久阻塞（仅在能证明事件会到达时使用）。

下一章：[A FreeRTOSConfig.h 配置速查](/posts/amber-book/freertos/reference/config/)。
