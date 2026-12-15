---
title: 06 事件组与任务通知
date: 2026-12-13
tags: [freertos, 嵌入式, 琥珀书]
description: 事件组的多位等待、任务通知的轻量同步，以及流/消息缓冲的适用边界。
---

> **本章产出**：能用一个事件位同时通知多个任务，能用任务通知替代“只为一个任务”的队列/信号量。

## 事件组：多个布尔条件

事件组用一个整数位图表示一组事件。一个任务可以等待多个位的组合：

```c
EventGroupHandle_t ev = xEventGroupCreate();
#define EV_WIFI   (1U << 0)
#define EV_SENSOR (1U << 1)

/* 任务 A：设置事件 */
xEventGroupSetBits(ev, EV_WIFI);

/* 任务 B：等 Wi-Fi 和传感器都就绪 */
EventBits_t bits = xEventGroupWaitBits(
    ev,
    EV_WIFI | EV_SENSOR,
    pdTRUE,   /* 等待成功后清除这些位 */
    pdTRUE,   /* 等待所有位（pdFALSE 表示任意一位） */
    pdMS_TO_TICKS(1000)
);
if ((bits & (EV_WIFI | EV_SENSOR)) == (EV_WIFI | EV_SENSOR)) { start(); }
```

`xEventGroupWaitBits` 返回等待时的位图；超时返回可能不包含目标位，所以**必须检查返回值**。

中断中设置事件：

```c
BaseType_t woken = pdFALSE;
xEventGroupSetBitsFromISR(ev, EV_BUTTON, &woken);
portYIELD_FROM_ISR(woken);
```

`SetBitsFromISR` 是通过定时器命令队列异步完成的，有限制：不能在中断里等待其完成，且需要启用定时器任务。对延迟敏感的中断，优先用任务通知或二值信号量。

## 任务通知：只给一个任务的轻量信号

任务通知直接写目标任务的 TCB 通知值，不需要单独创建队列/信号量对象，速度更快、RAM 更省。它适合“一对一”的事件/计数：

```c
/* 接收任务 */
uint32_t value = ulTaskNotifyTake(pdTRUE, pdMS_TO_TICKS(100));
/* pdTRUE: 取走后清零；pdFALSE: 递减计数 */
```

```c
/* 中断通知任务 */
BaseType_t woken = pdFALSE;
vTaskNotifyGiveFromISR(worker, &woken);
portYIELD_FROM_ISR(woken);
```

`ulTaskNotifyTake` 适合计数型通知；`xTaskNotifyWait` 适合位掩码型：

```c
uint32_t bits = 0;
if (xTaskNotifyWait(0, UINT32_MAX, &bits, pdMS_TO_TICKS(100)) == pdTRUE) {
    /* bits 包含通知值 */
}
```

任务通知的限制：

- 只能通知**一个**任务；多个任务监听同一事件时用事件组/队列。
- 通知值与任务绑定，删除/重建任务前要清理约定。
- 覆盖/递增模式要在发送端和接收端成对设计，不能把“计数”和“位图”混用而忘记语义。
- 中断里使用 `FromISR` 版本并检查 `woken`。

## 流缓冲与消息缓冲

需要传输**字节流**时用 `StreamBufferHandle_t`；需要传输**变长消息**时用 `MessageBufferHandle_t`（技术上每次写入前加长度头）。

```c
StreamBufferHandle_t sb = xStreamBufferCreate(256, 1);
size_t n = xStreamBufferSend(sb, buf, len, pdMS_TO_TICKS(10));
size_t r = xStreamBufferReceive(sb, out, sizeof(out), pdMS_TO_TICKS(100));
```

与队列的差别：队列按“固定大小项目”复制；流缓冲按字节；消息缓冲适合变长帧。流/消息缓冲支持触发水位，可与任务通知联动。

## 选型表

| 需求 | 首选 |
| --- | --- |
| 固定大小消息，多个消费者 | 队列 |
| 一个任务等一个事件 | 任务通知 |
| 一个任务等多个事件组合 | 事件组 |
| 事件通知多个任务 | 事件组/队列 + 广播策略 |
| 字节流 | 流缓冲 |
| 变长帧 | 消息缓冲 |
| 简单计数/资源 | 计数信号量 |

## 常见错误

- 把 `xEventGroupWaitBits` 的返回值当成“肯定等到了”，忽略超时。
- 在中断里调用 `xEventGroupSetBits` 而不是 FromISR 版本。
- 一个任务通知只设一个位，却期望多个任务同时收到。
- 任务通知计数溢出或清零策略不一致，导致丢事件/重复处理。

## 验证

- 两个任务分别等 Wi-Fi 与传感器事件，第三个任务同时设置两位，检查 `wait all` 与 `wait any` 的差别。
- 用任务通知替代二值信号量做中断唤醒，比较 RAM、上下文切换和延迟。
- 用消息缓冲发送变长协议帧，验证多帧不粘连。

下一章：[07 软件定时器](/posts/amber-book/freertos/basics/timers/)。
