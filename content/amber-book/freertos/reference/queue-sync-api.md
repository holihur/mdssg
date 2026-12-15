---
title: D 队列、信号量与事件组 API
date: 2026-12-13
tags: [freertos, 嵌入式, 琥珀书]
description: 队列、二值/计数信号量、互斥量、递归互斥量和事件组的常用 API 与限制。
---

## 队列

```c
QueueHandle_t xQueueCreate(UBaseType_t uxQueueLength, UBaseType_t uxItemSize);
QueueHandle_t xQueueCreateStatic(UBaseType_t uxQueueLength, UBaseType_t uxItemSize,
                                 uint8_t *pucQueueStorage, StaticQueue_t *pxQueueBuffer);

BaseType_t xQueueSend(QueueHandle_t q, const void *item, TickType_t wait);
BaseType_t xQueueSendToBack(QueueHandle_t q, const void *item, TickType_t wait);
BaseType_t xQueueSendToFront(QueueHandle_t q, const void *item, TickType_t wait);
BaseType_t xQueueReceive(QueueHandle_t q, void *out, TickType_t wait);
BaseType_t xQueuePeek(QueueHandle_t q, void *out, TickType_t wait);
BaseType_t xQueueOverwrite(QueueHandle_t q, const void *item);
BaseType_t xQueueReset(QueueHandle_t q);
UBaseType_t uxQueueMessagesWaiting(QueueHandle_t q);
UBaseType_t uxQueueSpacesAvailable(QueueHandle_t q);
```

ISR 版本：`xQueueSendFromISR`、`xQueueSendToFrontFromISR`、`xQueueSendToBackFromISR`、`xQueueReceiveFromISR`、`xQueueOverwriteFromISR`、`xQueueResetFromISR`；最后一个参数 `BaseType_t *pxHigherPriorityTaskWoken`，退出前 `portYIELD_FROM_ISR`。

- 队列存值拷贝，项目大小固定。
- `xQueueOverwrite` 仅用于长度为 1 的队列，覆盖旧值。
- `wait` 是 tick；ISR 版本无 wait 参数。
- 多生产者/消费者注意顺序和背压，不要假设严格全局顺序。

## 二值与计数信号量

```c
SemaphoreHandle_t xSemaphoreCreateBinary(void);
SemaphoreHandle_t xSemaphoreCreateCounting(UBaseType_t uxMaxCount, UBaseType_t uxInitialCount);
SemaphoreHandle_t xSemaphoreCreateBinaryStatic(StaticSemaphore_t *pxSemaphoreBuffer);

BaseType_t xSemaphoreTake(SemaphoreHandle_t s, TickType_t wait);
BaseType_t xSemaphoreGive(SemaphoreHandle_t s);
BaseType_t xSemaphoreGiveFromISR(SemaphoreHandle_t s, BaseType_t *pxHigherPriorityTaskWoken);
BaseType_t xSemaphoreTakeFromISR(SemaphoreHandle_t s, BaseType_t *pxHigherPriorityTaskWoken); /* 视配置/版本 */
```

- 二值信号量无持有者；不适合强约束“谁加锁谁解锁”的资源保护。
- 计数信号量 `uxMaxCount`/`uxInitialCount` 要明确；Give 超过最大计数失败。
- ISR 里不能 Take 普通信号量（阻塞），只 Give/必要时 TakeFromISR（非阻塞，视配置）。

## 互斥量与递归互斥量

```c
SemaphoreHandle_t xSemaphoreCreateMutex(void);
SemaphoreHandle_t xSemaphoreCreateRecursiveMutex(void);
SemaphoreHandle_t xSemaphoreCreateMutexStatic(StaticSemaphore_t *pxSemaphoreBuffer);

BaseType_t xSemaphoreTake(SemaphoreHandle_t m, TickType_t wait);
BaseType_t xSemaphoreGive(SemaphoreHandle_t m);

BaseType_t xSemaphoreTakeRecursive(SemaphoreHandle_t m, TickType_t wait);
BaseType_t xSemaphoreGiveRecursive(SemaphoreHandle_t m);
```

- 互斥量有持有者，支持优先级继承；谁 Take 谁 Give。
- 递归互斥量同一个任务可多次 Take，Give 次数匹配后释放；其他任务仍互斥。
- 中断中禁止 Take 互斥量。
- 不要在持锁时阻塞等待另一个长操作/锁；定义全局锁顺序防死锁。
- 删除持锁任务会导致其他任务永久阻塞，需清理设计。

## 事件组

```c
EventGroupHandle_t xEventGroupCreate(void);
EventGroupHandle_t xEventGroupCreateStatic(StaticEventGroup_t *pxEventGroupBuffer);

EventBits_t xEventGroupSetBits(EventGroupHandle_t g, EventBits_t bits);
BaseType_t xEventGroupSetBitsFromISR(EventGroupHandle_t g, EventBits_t bits,
                                     BaseType_t *pxHigherPriorityTaskWoken);
EventBits_t xEventGroupClearBits(EventGroupHandle_t g, EventBits_t bits);
EventBits_t xEventGroupWaitBits(EventGroupHandle_t g, EventBits_t waitBits,
                                BaseType_t clearOnExit, BaseType_t waitForAll,
                                TickType_t wait);
EventBits_t xEventGroupGetBits(EventGroupHandle_t g);
```

- 返回的是等待/调用时的位图；超时也要检查目标位是否满足。
- `SetBitsFromISR` 通过定时器命令队列异步执行，需要 `configUSE_TIMERS`，中断延迟敏感时慎用。
- 位图位数受 `EventBits_t` 宽度限制（通常 24 位可用，具体看实现/配置）。

## 常见坑

- 队列/信号量创建失败返回 `NULL`，未检查就使用导致 HardFault。
- 在中断中调用非 FromISR API。
- 互斥量未在错误路径 Give，下一任务永久阻塞。
- 事件组忽略返回值，把超时当成功。
- 用二值信号量保护共享外设，出事后锁状态不可追踪。

下一章：[E 定时器与任务通知 API](/posts/amber-book/freertos/reference/timer-notify-api/)。
