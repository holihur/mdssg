---
title: 08 中断、临界区与延迟处理
date: 2026-12-13
tags: [freertos, 嵌入式, 琥珀书]
description: FromISR API、portYIELD_FROM_ISR、临界区、延迟中断与 Cortex-M 中断优先级边界。
---

> **本章产出**：能写一个短小、确定的中断服务程序，把耗时逻辑安全地交给任务。

## 中断只做三件事

1. **确认/清除**硬件状态（读数据、清标志、读错误）。
2. **保存最小信息**（字节、时间戳、计数器）到 ISR 安全的位置。
3. **通知任务**：`FromISR` API、任务通知或挂起 PendSV。

其余事情（协议解析、日志、状态机、内存分配）交给任务。

```mermaid
flowchart LR
  A["硬件中断"] --> B["读/清状态"]
  B --> C["FromISR 发送/通知"]
  C --> D["记录 woken"]
  D --> E["portYIELD_FROM_ISR"]
  E --> F["任务解析/处理"]
```

## FromISR 规则

- 中断中只能调用带 `FromISR` 后缀的 API。
- 不能阻塞：超时参数不存在；队列满/信号量不可用就立即失败。
- 不要在中断中调用 `printf`、`malloc/free`、普通队列 API、互斥量 Take。
- 修改与任务共享的变量时，要么使用 RTOS 原语，要么在临界区/原子操作下访问，并使用 `volatile`/内存屏障。
- 使用 `BaseType_t woken = pdFALSE;`，并在退出前 `portYIELD_FROM_ISR(woken);`。

```c
void USART1_IRQHandler(void) {
    BaseType_t woken = pdFALSE;
    uint8_t b = usart_read();
    xQueueSendFromISR(rx_q, &b, &woken);
    portYIELD_FROM_ISR(woken);
}
```

如果 port 的 `portYIELD_FROM_ISR` 在某些版本里需要直接传入 `woken`，以你使用的 FreeRTOS port 头文件为准；核心是：**让中断退出时能触发 PendSV 切换**。

## 中断优先级与 FreeRTOS

Cortex-M 的优先级数值越小越高（与任务优先级相反）。FreeRTOS 使用：

- `configMAX_SYSCALL_INTERRUPT_PRIORITY`（或 `configMAX_API_CALL_INTERRUPT_PRIORITY`）：高于此优先级（数值更小）的中断不受内核临界区屏蔽，也不能调用 FreeRTOS API。
- 能调用 FromISR API 的中断，其优先级必须**不高于** `configMAX_SYSCALL_INTERRUPT_PRIORITY`（数值更大/相等）。
- 不要在启动时把中断优先级设为 0（最高），除非它完全不调用 RTOS 且你确认不会影响内核临界区。

## 延迟中断处理

### 方案 A：任务等待队列/信号量

ISR 发送数据/信号，专用任务阻塞等待。简单、可读，适合大多数场景。

### 方案 B：任务通知

只唤醒一个任务时最轻。ISR 调用 `vTaskNotifyGiveFromISR`，任务 `ulTaskNotifyTake`。

### 方案 C：Deferred Interrupt Processing（定时器/任务）

把下半部交给任务或定时器服务任务。注意定时器服务任务优先级和队列长度。

### 方案 D：DMA + 环形缓冲

高吞吐串口/SPI：DMA 搬运，半满/全满中断只更新索引/通知任务；任务从环形缓冲批量取。注意缓存一致性（Cortex-M 非一致性 D-Cache 需要 clean/invalidate 或使用 MPU 配置）、覆盖检测和并发索引。

## 临界区与中断屏蔽

任务中：

```c
UBaseType_t saved = taskENTER_CRITICAL();
/* 极短共享数据访问 */
taskEXIT_CRITICAL();
```

中断中：

```c
UBaseType_t mask = taskENTER_CRITICAL_FROM_ISR();
/* 极短 */
taskEXIT_CRITICAL_FROM_ISR(mask);
```

`taskENTER_CRITICAL` 会屏蔽可受内核管理的中断；不要在里面调用 API、打印或等待。高优先级 ISR 若配置在 syscall 优先级之上，不会被临界区屏蔽，需另行设计。

## 共享数据的正确性

```c
/* 错误：读-改-写不是原子 */
shared_counter++;  /* 可能被 ISR 打断 */
```

修正方式：

- 使用 RTOS 队列/通知传递事件，避免共享可变状态。
- 短临界区保护计数/标志。
- 单写者/多读者场景可用原子操作或双缓冲；仍需内存序/屏障。
- 对多字节结构体，避免撕裂读：临界区、双缓冲或版本号/序列锁。

## 常见错误

- 在中断里调用 `xQueueSend`、`xSemaphoreTake`、`vTaskDelay`。
- 忘记 `portYIELD_FROM_ISR`，高优先级任务延迟到下一 tick。
- 中断优先级配置到 syscall 优先级之上却调用 RTOS API。
- 在中断里做协议解析、浮点运算或日志。
- 共享变量不用 `volatile`/临界区，优化后读出旧值。

## 验证

- UART 中断收字节，任务解析一行并回显；测量 ISR 执行时间。
- 把中断优先级调到 syscall 之上，观察 `configASSERT` 是否抓到非法 API 调用。
- 用 DMA 半满/全满中断 + 双缓冲，检查高速数据不丢。

下一章：[09 内存管理与栈溢出](/posts/amber-book/freertos/basics/memory/)。
