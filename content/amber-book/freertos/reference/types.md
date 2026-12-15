---
title: B 类型、宏与命名约定
date: 2026-12-13
tags: [freertos, 嵌入式, 琥珀书]
description: BaseType_t、TickType_t、UBaseType_t、返回码、静态对象类型与栈深度单位。
---

## 基本类型

| 类型 | 典型定义 | 用途 |
| --- | --- | --- |
| `BaseType_t` | 端口最优有符号整数（Cortex-M 为 `long`/32 位） | 布尔/返回码、短计数 |
| `UBaseType_t` | 对应无符号 | 优先级、长度、计数（非负） |
| `TickType_t` | 通常 `uint32_t`（若 `configUSE_16_BIT_TICKS=0`） | tick 计数、超时 |
| `StackType_t` | 栈单元类型（Cortex-M 通常 `uint32_t`） | 静态任务栈数组 |
| `configSTACK_DEPTH_TYPE` | 可配置的栈深度类型 | `xTaskCreate` 栈深度 |
| `TaskHandle_t` | `void *` 不透明句柄 | 任务引用 |
| `QueueHandle_t` | `void *` 不透明句柄 | 队列/信号量（部分版本用 `QueueHandle_t`） |
| `SemaphoreHandle_t` | 队列句柄兼容 | 信号量/互斥量 |
| `EventGroupHandle_t` | 不透明指针 | 事件组 |
| `TimerHandle_t` | 不透明指针 | 软件定时器 |

## 返回码与布尔

- `pdPASS`：成功；`pdFAIL`：失败。
- `pdTRUE` / `pdFALSE`：布尔；API 返回 `BaseType_t` 时用 `== pdTRUE` 判断。
- `errQUEUE_FULL`、`errQUEUE_EMPTY`：队列操作错误码（部分 API）。
- 不要用 `1`/`0` 与 `BaseType_t` 混用；不要假设 `BaseType_t` 是 `int`。

## 栈深度不是字节

```c
StackType_t stack[512];             /* 512 个 StackType_t */
xTaskCreate(fn, "t", 512, NULL, 1, NULL); /* 栈深度单位 StackType_t */
```

RAM 占用约 `512 * sizeof(StackType_t)`。`configMINIMAL_STACK_SIZE` 也是同样单位。不同 port 的 `StackType_t` 可能不是 4 字节，跨平台计算用 `sizeof`。

## 静态对象类型

启用 `configSUPPORT_STATIC_ALLOCATION` 后可用：

- `StaticTask_t` + `xTaskCreateStatic`
- `StaticQueue_t` + `xQueueCreateStatic`
- `StaticSemaphore_t` + `xSemaphoreCreateBinaryStatic` / `xSemaphoreCreateCountingStatic` / `xSemaphoreCreateMutexStatic` / `xSemaphoreCreateRecursiveMutexStatic`
- `StaticTimer_t` + `xTimerCreateStatic`
- `StaticEventGroup_t` + `xEventGroupCreateStatic`
- `StaticStreamBuffer_t` / `StaticMessageBuffer_t`

静态对象要求存储区对齐满足 port 要求；把 `StaticTask_t`、栈数组放在静态/全局区并保持对齐，不能放临时栈上。

## 命名约定

- 函数前缀：`x` 返回 `BaseType_t`/句柄，`v` void，`ul` `unsigned long`，`ux` `UBaseType_t`，`pc` `char *`，`pv` `void *`。
- 宏：`config` 配置，`task`/`port`/`pd` 前缀。
- 句柄命名：`xQueue`、`xSemaphore`、`xTimer`；静态创建函数后缀 `Static`。
- ISR 版本后缀 `FromISR`；不要在中断调用非 `FromISR` 版本。

## 类型坑

- 把 `TickType_t` 当毫秒：先 `pdMS_TO_TICKS()`；注意 16 位 tick 溢出。
- 把 `UBaseType_t` 当有符号用于差值：优先级/计数比较注意下溢。
- 把 `TaskHandle_t` 转成整数或反之做持久化：句柄是运行时指针，不能跨重启保存。
- 中断上下文和任务上下文共享 `TickType_t` 时，注意读取一致性（32 位对齐时通常原子，但需按平台确认）。

下一章：[C 任务 API](/posts/amber-book/freertos/reference/task-api/)。
