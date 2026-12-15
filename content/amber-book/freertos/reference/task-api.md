---
title: C 任务 API
date: 2026-12-13
tags: [freertos, 嵌入式, 琥珀书]
description: 任务创建、删除、延时、优先级、句柄与常见陷阱。
---

## 创建

```c
BaseType_t xTaskCreate(
    TaskFunction_t pxTaskCode,
    const char *pcName,
    configSTACK_DEPTH_TYPE usStackDepth,
    void *pvParameters,
    UBaseType_t uxPriority,
    TaskHandle_t *pxCreatedTask);

TaskHandle_t xTaskCreateStatic(
    TaskFunction_t pxTaskCode, const char *pcName,
    configSTACK_DEPTH_TYPE usStackDepth, void *pvParameters,
    UBaseType_t uxPriority, StackType_t *puxStackBuffer,
    StaticTask_t *pxTaskBuffer);
```

- 返回 `pdPASS` / 失败；静态版成功返回句柄，失败返回 `NULL`。
- 优先级 `0..configMAX_PRIORITIES-1`，越大越高；Idle 优先级 0。
- 栈深度单位是 `StackType_t`，Cortex-M 通常 4 字节。
- 任务函数不得 return；删除自己用 `vTaskDelete(NULL)`。
- 任务参数 `pvParameters` 的生命周期要长于使用期（静态区/全局，不要传临时栈指针）。

## 延时与调度

```c
void vTaskDelay(TickType_t xTicksToDelay);
BaseType_t xTaskDelayUntil(TickType_t *pxPreviousWakeTime,
                           TickType_t xTimeIncrement);
TickType_t xTaskGetTickCount(void);
TickType_t xTaskGetTickCountFromISR(void);
BaseType_t xTaskAbortDelay(TaskHandle_t xTask);
```

- `vTaskDelay(0)` 主动让出同优先级任务，但不一定进入 Idle。
- `xTaskDelayUntil` 返回 `pdTRUE` 表示周期未溢出/未落后；落后时要决定丢帧/补偿。
- `xTaskGetTickCount` 在任务中；ISR 用 `FromISR`。
- `vTaskDelay` 传入的是 tick，不是毫秒。

## 优先级与句柄

```c
UBaseType_t uxTaskPriorityGet(TaskHandle_t xTask);
void vTaskPrioritySet(TaskHandle_t xTask, UBaseType_t uxNewPriority);
TaskHandle_t xTaskGetCurrentTaskHandle(void);
void vTaskSuspend(TaskHandle_t xTask);
void vTaskResume(TaskHandle_t xTask);
BaseType_t xTaskResumeFromISR(TaskHandle_t xTask);
```

- 提升优先级可能导致意外抢占；调整优先级要有测量/设计依据。
- `vTaskSuspend(NULL)` 挂起自己；被挂起的任务不会超时/唤醒，必须有人 Resume。
- ISR 中只能 `xTaskResumeFromISR`，并处理 woken/随即让出。
- 句柄是运行时指针，不能保存到 Flash/跨重启使用。

## 删除与清理

```c
void vTaskDelete(TaskHandle_t xTaskToDelete);
```

- `NULL` 删除当前任务；删除后 Idle 任务负责释放内核对象（动态创建时）。
- 任务持有的 malloc/文件/外设/互斥量不会被自动清理；必须设计清理/所有权。
- 删除正在等待队列/锁的任务后，其他任务可能永久等锁；不要让持锁任务被强杀。
- 静态任务删除后，静态 TCB/栈的复用需应用自己管理。

## 其他常用

```c
char *pcTaskGetName(TaskHandle_t xTask);
UBaseType_t uxTaskGetStackHighWaterMark(TaskHandle_t xTask);
BaseType_t xTaskNotifyGive(TaskHandle_t xTask); /* 通知入门，详见 E */
```

## 任务上下文约束

- `xTaskCreate` / `vTaskDelay` / `vTaskDelete` 等不能在 ISR 中调用。
- 任务栈上避免大数组/深递归/`printf` 大型缓冲；用静态缓冲或受控池。
- 不要在临界区/中断中调用可能阻塞的任务 API。

下一章：[D 队列、信号量与事件组 API](/posts/amber-book/freertos/reference/queue-sync-api/)。
