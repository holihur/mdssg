---
title: 07 软件定时器
date: 2026-12-13
tags: [freertos, 嵌入式, 琥珀书]
description: 定时器服务任务、命令队列、单次/周期回调、ISR 与延时边界。
---

> **本章产出**：能在正确的上下文使用软件定时器，并知道哪些定时需求必须交给硬件定时器/看门狗。

## 软件定时器不是中断

FreeRTOS 软件定时器由**定时器服务任务**（Timer Service Task）执行回调。它依赖：

```c
#define configUSE_TIMERS                1
#define configTIMER_TASK_PRIORITY       (2)
#define configTIMER_QUEUE_LENGTH        (8)
#define configTIMER_TASK_STACK_DEPTH    (configMINIMAL_STACK_SIZE * 2)
```

定时器命令（启动、停止、复位、改周期）通过定时器队列发送给服务任务；回调在服务任务上下文运行。因此：

- 回调不能调用会阻塞的 API（阻塞会拖住所有定时器）。
- 回调应短小，把重活丢给队列/任务通知。
- 回调优先级由 `configTIMER_TASK_PRIORITY` 决定，别让它压过关键控制任务。

## 创建与操作

```c
void on_heartbeat(TimerHandle_t t) {
    uint32_t id = (uint32_t)(uintptr_t)pvTimerGetTimerID(t);
    xTaskNotifyGive(worker); /* 只发通知，不做重活 */
}

TimerHandle_t hb = xTimerCreate(
    "hb", pdMS_TO_TICKS(1000), pdTRUE, (void *)(uintptr_t)1, on_heartbeat
);
configASSERT(hb != NULL);
xTimerStart(hb, pdMS_TO_TICKS(10));
```

常用 API：

| API | 作用 | 注意 |
| --- | --- | --- |
| `xTimerStart` | 启动（周期/单次） | 返回 `pdFAIL` 表示命令队列满 |
| `xTimerStop` | 停止 | 不是删除，可再次 Start |
| `xTimerReset` | 重置计时起点 | 常用于看门/去抖 |
| `xTimerChangePeriod` | 改周期 | 参数单位为 tick |
| `xTimerDelete` | 删除 | 回调正在执行时的竞争要设计 |
| `xTimerIsTimerActive` | 是否活动 | 任务上下文 |

## 单次、周期与自动重载

- `uxAutoReload = pdFALSE`：单次定时器，到期后停止。
- `uxAutoReload = pdTRUE`：周期定时器，到期后自动按周期重装。
- 周期定时器回调耗时超过周期，会连续触发，导致服务任务积压；回调必须短。

## 中断中的定时器操作

中断里不能直接调用 `xTimerStart` 等阻塞版本。使用 FromISR 版本：

```c
BaseType_t woken = pdFALSE;
xTimerStartFromISR(timer, &woken);
portYIELD_FROM_ISR(woken);
```

FromISR 变体把命令发到定时器队列；队列满时返回失败，不能在中断里等待。

## 定时器 vs 硬件定时器 vs 看门狗

| 需求 | 选择 |
| --- | --- |
| 1 ms 精度、抖动敏感 | 硬件定时器 + 中断 |
| 100 ms 级软件超时/心跳 | FreeRTOS 软件定时器 |
| 必须独立于软件死锁复位系统 | 独立看门狗（IWDG/WWDG） |
| 低功耗周期唤醒 | RTC/低功耗定时器 + tickless |

软件定时器依赖调度器运行；如果调度器被关中断/高优先级忙等卡住，定时器也不会准时执行。**看门狗不能只靠软件定时器喂**，要由独立任务/硬件窗口看门狗按健康条件喂。

## 常见错误

- 回调里调用 `vTaskDelay`、`xQueueReceive(..., portMAX_DELAY)` 或长时间打印。
- 命令队列太小：批量 Start/Stop 时 `pdFAIL` 被忽略，定时器实际没启动。
- 删除定时器时回调正在运行，回调访问已释放对象。
- 把定时器服务任务优先级设得比控制任务高，导致周期抖动。

## 验证

- 用周期定时器每 500 ms 通知工作线程，记录实际周期抖动。
- 在回调里故意加长耗时，观察其他定时器被延迟。
- 用 `xTimerStartFromISR` 在按键中断启动单次去抖定时器。

下一章：[08 中断、临界区与延迟处理](/posts/amber-book/freertos/basics/interrupts/)。
