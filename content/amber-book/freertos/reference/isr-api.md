---
title: G 中断与临界区 API
date: 2026-12-13
tags: [freertos, 嵌入式, 琥珀书]
description: FromISR 规则、portYIELD_FROM_ISR、临界区和延迟中断。
---

## 哪些能在中断里调用

- 带 `FromISR` 后缀的 API：队列/信号量/事件组/定时器/任务通知。
- `xTaskGetTickCountFromISR`、`xTaskResumeFromISR`。
- 不阻塞、不申请内存、不调用普通任务 API。

禁止（除非文档明确允许且配置满足）：`vTaskDelay`、`xQueueSend`、`xSemaphoreTake`、`xEventGroupWaitBits`、`pvPortMalloc`、`printf`（非 ISR 安全）、普通互斥量操作。

## 典型模式

```c
void ISR_Handler(void) {
    BaseType_t woken = pdFALSE;
    uint8_t byte = read_data();
    xQueueSendFromISR(rx_q, &byte, &woken);
    portYIELD_FROM_ISR(woken);
}
```

- `woken` 表示唤醒更高优先级任务；退出前处理它，否则高优先级任务要等到下次调度点。
- 具体 `portYIELD_FROM_ISR` 宏/函数形态按 port 头文件；Cortex-M 常用 `portYIELD_FROM_ISR(x)`。
- 中断里不要等待/循环等外设，超时轮询也应在任务里。

## 中断优先级

Cortex-M 数值越小优先级越高。FreeRTOS 约束：

- 能调用 FromISR API 的中断，逻辑优先级必须不高于 `configMAX_SYSCALL_INTERRUPT_PRIORITY`（数值不小于它）。
- 高于该阈值的中断不受内核临界区屏蔽，不能调用 RTOS API。
- 启动时用 `configASSERT`/检查防止把 NVIC 优先级设成非法值。
- `configPRIO_BITS`、优先级分组要与芯片实际位数匹配。

## 临界区

```c
taskENTER_CRITICAL();
/* 极短共享数据操作 */
taskEXIT_CRITICAL();

UBaseType_t mask = taskENTER_CRITICAL_FROM_ISR();
/* 极短 */
taskEXIT_CRITICAL_FROM_ISR(mask);
```

- 临界区屏蔽内核管理的中断，时间必须极短；不能调用会阻塞的 API/打印/慢外设。
- 中断上下文的临界区使用 FromISR 版本；不要嵌套/遗漏退出。
- 更高优先级（高于 syscall 阈值）中断不会被屏蔽，设计时要考虑它与临界区共享的数据。
- 共享多字节结构体注意撕裂读/写；用临界区、双缓冲、序列锁或消息传递。

## 延迟中断处理

- 任务通知：单个任务，最轻。
- 二值信号量：通用事件通知。
- 队列/流缓冲：需要保留数据/事件。
- 定时器任务/后台任务：非紧急、可合并的工作。
- DMA + 环形缓冲：高吞吐；注意缓存一致性与覆盖检测。

## 常见坑

- 在 ISR 调用普通 `xQueueSend`/`xSemaphoreTake`。
- 忘记 `portYIELD_FROM_ISR`。
- 中断优先级配置越界仍调用 FromISR。
- 临界区里 `printf`/等外设/调用 RTOS API。
- ISR 共享变量未使用 `volatile`/屏障/临界区，优化后读到旧值。

下一章：[H 移植层与 Cortex-M 中断优先级](/posts/amber-book/freertos/reference/porting/)。
