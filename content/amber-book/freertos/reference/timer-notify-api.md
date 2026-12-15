---
title: E 定时器与任务通知 API
date: 2026-12-13
tags: [freertos, 嵌入式, 琥珀书]
description: 软件定时器命令、任务通知、流缓冲与消息缓冲的常用 API。
---

## 软件定时器

```c
TimerHandle_t xTimerCreate(const char *pcTimerName, TickType_t xTimerPeriodInTicks,
                           UBaseType_t uxAutoReload, void *pvTimerID,
                           TimerCallbackFunction_t pxCallbackFunction);
TimerHandle_t xTimerCreateStatic(..., StaticTimer_t *pxTimerBuffer);

BaseType_t xTimerStart(TimerHandle_t xTimer, TickType_t xTicksToWait);
BaseType_t xTimerStop(TimerHandle_t xTimer, TickType_t xTicksToWait);
BaseType_t xTimerReset(TimerHandle_t xTimer, TickType_t xTicksToWait);
BaseType_t xTimerChangePeriod(TimerHandle_t xTimer, TickType_t xNewPeriod, TickType_t xTicksToWait);
BaseType_t xTimerDelete(TimerHandle_t xTimer, TickType_t xTicksToWait);
BaseType_t xTimerIsTimerActive(TimerHandle_t xTimer);
void *pvTimerGetTimerID(TimerHandle_t xTimer);
```

FromISR：`xTimerStartFromISR`、`xTimerStopFromISR`、`xTimerResetFromISR`、`xTimerChangePeriodFromISR`，带 `BaseType_t *pxHigherPriorityTaskWoken`。

- 命令通过定时器服务任务异步执行；`xTicksToWait` 是等待命令入队的超时，不是定时器周期。
- 除非 `INCLUDE_xTimerPendFunctionCall` 等配置，回调在定时器服务任务上下文运行，不能阻塞。
- `pdTRUE` 自动重载，`pdFALSE` 单次。
- 删除定时器时确保回调不再运行或对象生命周期受控。

## 任务通知

```c
BaseType_t xTaskNotifyGive(TaskHandle_t xTaskToNotify);
void vTaskNotifyGiveFromISR(TaskHandle_t xTaskToNotify,
                            BaseType_t *pxHigherPriorityTaskWoken);
uint32_t ulTaskNotifyTake(BaseType_t xClearCountOnExit, TickType_t xTicksToWait);

BaseType_t xTaskNotify(TaskHandle_t xTaskToNotify, uint32_t ulValue, eNotifyAction eAction);
BaseType_t xTaskNotifyWait(uint32_t ulBitsToClearOnEntry,
                           uint32_t ulBitsToClearOnExit,
                           uint32_t *pulNotificationValue,
                           TickType_t xTicksToWait);
BaseType_t xTaskNotifyFromISR(..., BaseType_t *pxHigherPriorityTaskWoken);
```

`eNotifyAction` 常用：`eNoAction`、`eSetBits`、`eIncrement`、`eSetValueWithOverwrite`、`eSetValueWithoutOverwrite`。

- 通知值直接存于目标任务 TCB；只能一对一通知。
- `ulTaskNotifyTake` 与 `xTaskNotifyGive` 配对；`xTaskNotifyWait` 与 `xTaskNotify` 配对。
- 中断里用 FromISR 版本；如果唤醒更高优先级任务，退出前 `portYIELD_FROM_ISR`。
- 混用位图/计数/覆盖模式会制造难查的语义问题；一个任务最好只约定一种协议。
- 通知不是队列，不保留历史多条独立消息。

## 流缓冲与消息缓冲

```c
StreamBufferHandle_t xStreamBufferCreate(size_t xBufferSizeBytes, size_t xTriggerLevelBytes);
MessageBufferHandle_t xMessageBufferCreate(size_t xBufferSizeBytes);

size_t xStreamBufferSend(StreamBufferHandle_t sb, const void *pvTxData,
                         size_t xDataLengthBytes, TickType_t xTicksToWait);
size_t xStreamBufferReceive(StreamBufferHandle_t sb, void *pvRxData,
                            size_t xBufferLengthBytes, TickType_t xTicksToWait);
BaseType_t xStreamBufferIsEmpty(StreamBufferHandle_t sb);
BaseType_t xStreamBufferReset(StreamBufferHandle_t sb);
```

- 流缓冲按字节，无消息边界；消息缓冲每次写入带长度，适合变长帧，但总容量也要留长度头空间。
- 触发水位可通过 `xStreamBufferSetTriggerLevel` 设置，并可用通知/任务唤醒。
- 单写者/单读者约束要确认；并发多写需外部互斥或设计队列。

## 常见坑

- 在定时器回调里阻塞/打印，拖慢所有软件定时器。
- 忽略 `xTimerStart` 返回 `pdFAIL`（命令队列满）。
- 任务通知计数溢出/清零策略不一致导致丢事件。
- 把任务通知当队列保存多次独立数据。
- 流缓冲读写长度假设错误，短读后直接解析完整帧。

下一章：[F 内存与栈 API](/posts/amber-book/freertos/reference/memory-api/)。
