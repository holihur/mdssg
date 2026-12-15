---
title: 04 队列与消息传递
date: 2026-12-13
tags: [freertos, 嵌入式, 琥珀书]
description: 队列的值拷贝语义、超时、FromISR 版本，以及中断与任务之间的安全通道。
---

> **本章产出**：用队列把中断、生产者任务和消费者任务连接起来，并知道什么时候该阻塞、丢弃或降级。

## 队列是值拷贝缓冲区

FreeRTOS 队列存储的是**固定大小项目**的副本，不是指针指向的对象：

```c
typedef struct {
    uint8_t  channel;
    int16_t  raw;
    uint32_t timestamp;
} sample_t;

QueueHandle_t q = xQueueCreate(16, sizeof(sample_t));
```

- 创建时确定项目大小和长度。
- `xQueueSend` 把整个项目复制进队列；`xQueueReceive` 再复制出来。
- 发送者可以在发送后立即复用缓冲区；但大结构体拷贝成本高。
- 传指针时，指针指向的内存生命周期必须由发送方/接收方明确约定；接收方释放前发送方不能复用。

队列控制块、存储区可以由内核动态分配，也可以用 `xQueueCreateStatic` 静态分配。

## 基本 API

```c
/* 任务上下文 */
BaseType_t xQueueSend(QueueHandle_t q, const void *item, TickType_t wait);
BaseType_t xQueueReceive(QueueHandle_t q, void *item, TickType_t wait);
BaseType_t xQueueSendToFront(QueueHandle_t q, const void *item, TickType_t wait);
BaseType_t xQueueOverwrite(QueueHandle_t q, const void *item);
UBaseType_t uxQueueMessagesWaiting(QueueHandle_t q);
BaseType_t xQueueReset(QueueHandle_t q);
```

返回值：`pdPASS` / `pdTRUE` 表示成功，`errQUEUE_FULL` / `pdFALSE` 表示超时或失败。

```c
sample_t s = { .channel = 1, .raw = 1234, .timestamp = now };
if (xQueueSend(q, &s, pdMS_TO_TICKS(10)) != pdPASS) {
    /* 明确策略：丢弃、计数、降频或报错 */
}
```

超时是设计的一部分：`0` 不等待，`portMAX_DELAY` 永久等待。永久等待必须确认生产者不会永久消失。

## 中断中使用 FromISR

中断不能调用普通 `xQueueSend`。使用：

```c
BaseType_t woken = pdFALSE;
xQueueSendFromISR(q, &s, &woken);
portYIELD_FROM_ISR(woken);
```

`woken` 表示“这个操作唤醒了一个更高优先级任务”，退出中断前必须让调度器有机会切换。`portYIELD_FROM_ISR` 的写法随 port 不同，Cortex-M 通常检查 `woken != pdFALSE`。

中断里不要等待：`FromISR` 版本不能阻塞。队列满时立刻返回失败；中断应做丢弃计数、清标志或触发延迟处理，而不是死等。

## 典型场景：UART 接收

```mermaid
sequenceDiagram
  participant ISR as UART ISR
  participant Q as Queue
  participant T as Parser Task
  ISR->>Q: xQueueSendFromISR(byte)
  Q-->>ISR: woken?
  ISR->>T: portYIELD_FROM_ISR
  T->>Q: xQueueReceive(byte, portMAX_DELAY)
  T->>T: 解析协议帧
```

方案 A：中断逐个字节发送，任务按协议解析。实现简单，但高频 UART 会产生大量中断/队列操作。

方案 B：中断/DMA 填环形缓冲区，任务在缓冲区满或空闲时处理。吞吐更高，但要处理 DMA 半满/全满、覆盖和内存屏障。

## 队列长度与背压

长度是延迟预算的一部分：

- 队列太长：内存浪费，延迟堆积，问题更晚才暴露。
- 队列太短：生产快于消费时频繁丢包，需要明确丢弃策略。
- 多生产者共享一个队列时，发送顺序由调度顺序决定；不要假设严格全局顺序。
- 对“只关心最新值”的状态量，可以用 `xQueueOverwrite`（长度 1）或任务通知；对事件流要保留每个事件，用普通队列/流缓冲。

## 常见错误

- 把大结构体直接塞进队列，在堆/栈上频繁复制。
- 在中断里调用 `xQueueSend` 而不是 `xQueueSendFromISR`。
- 忘记 `portYIELD_FROM_ISR`，导致高优先级任务延迟到下一个 tick。
- 发送局部变量地址后立即返回，接收方解引用已失效的栈地址。
- 队列满时静默丢弃，没有计数器/告警。

## 验证

- 生产者高频发送，消费者故意慢：观察队列满行为与丢弃计数。
- 在 UART 中断里发送字节，任务收齐一行并打印；检查高优先级任务能否及时响应。
- 把 `wait` 从 `portMAX_DELAY` 改成 0，观察非阻塞路径的行为差异。

下一章：[05 信号量、互斥量与优先级反转](/posts/amber-book/freertos/basics/sync/)。
