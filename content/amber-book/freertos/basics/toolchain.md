---
title: 01 工具链与第一个任务
date: 2026-12-13
tags: [freertos, 嵌入式, 琥珀书]
description: 从空工程到第一个 FreeRTOS 任务：工具链、启动、FreeRTOSConfig、任务创建和调度器入口。
---

> **本章产出**：一个能编译、烧录并看到两个任务交替闪烁 LED / 打印 UART 的最小 FreeRTOS 工程。

## 最小闭环

先把路径缩到最短：**源码 → 交叉编译 → 烧录 → 运行 → 能看到任务切换**。在任务切换可见之前，不要引入文件系统、协议栈、复杂驱动或厂商中间件。

```mermaid
flowchart LR
  A["startup + linker"] --> B["main / BSP"]
  B --> C["xTaskCreate"]
  C --> D["vTaskStartScheduler"]
  D --> E["SysTick + PendSV"]
  E --> F["任务 A / B"]
```

FreeRTOS 内核本身不依赖具体芯片，但必须有一层 port 和一套配置：

- `FreeRTOS/Source/*.c`：内核公共实现
- `FreeRTOS/Source/portable/GCC/ARM_CM4F/`：Cortex-M4F 移植层
- `FreeRTOS/Source/include/`：公共头文件
- 项目里的 `FreeRTOSConfig.h`：项目配置
- 项目里的 `main.c`、启动文件、链接脚本、BSP

## 目录建议

```text
firmware/
├── CMakeLists.txt
├── app/
│   ├── main.c
│   └── app_tasks.c
├── bsp/
│   ├── bsp_led.c
│   └── bsp_uart.c
├── config/
│   └── FreeRTOSConfig.h
├── third_party/freertos/
│   ├── include/
│   ├── portable/
│   └── *.c
└── startup/
    ├── startup_stm32f4xx.s
    └── stm32f4xx.ld
```

内核源码可以直接作为子模块或固定版本目录引入；关键不是目录名字，而是**项目配置和内核源码分离**。升级内核时，只替换 `third_party/freertos`，不要把业务改动混进内核。

## FreeRTOSConfig.h 最小配置

以下以 Cortex-M4F 为例，只保留最小系统需要的项：

```c
#ifndef FREERTOS_CONFIG_H
#define FREERTOS_CONFIG_H

#include <stdint.h>

#define configUSE_PREEMPTION                    1
#define configUSE_TIME_SLICING                  1
#define configUSE_IDLE_HOOK                     0
#define configUSE_TICK_HOOK                     0
#define configCPU_CLOCK_HZ                      (168000000UL)
#define configTICK_RATE_HZ                      (1000UL)
#define configMAX_PRIORITIES                    (6)
#define configMINIMAL_STACK_SIZE                (128U)
#define configTOTAL_HEAP_SIZE                   (16U * 1024U)
#define configMAX_TASK_NAME_LEN                 (12)
#define configUSE_16_BIT_TICKS                  0
#define configUSE_MUTEXES                       1
#define configUSE_RECURSIVE_MUTEXES             1
#define configUSE_COUNTING_SEMAPHORES           1
#define configUSE_TASK_NOTIFICATIONS            1
#define configUSE_TIMERS                        1
#define configTIMER_TASK_PRIORITY               (2)
#define configTIMER_QUEUE_LENGTH                (8)
#define configTIMER_TASK_STACK_DEPTH            (configMINIMAL_STACK_SIZE * 2)
#define configCHECK_FOR_STACK_OVERFLOW          2
#define configUSE_MALLOC_FAILED_HOOK            1
#define configASSERT(x) do { if ((x) == 0) { taskDISABLE_INTERRUPTS(); for (;;) {} } } while (0)

#define vPortSVCHandler                         SVC_Handler
#define xPortPendSVHandler                      PendSV_Handler
#define xPortSysTickHandler                     SysTick_Handler

#endif
