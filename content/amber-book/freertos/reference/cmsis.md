---
title: I CMSIS-RTOS2 对照
date: 2026-12-13
tags: [freertos, 嵌入式, 琥珀书]
description: CMSIS-RTOS2 API 与 FreeRTOS 原生 API 的映射、适用场景与差异。
---

## 什么时候用 CMSIS-RTOS2

CMSIS-RTOS2 是 ARM 定义的 RTOS 抽象 API，FreeRTOS 可通过 CMSIS-RTOS2 wrapper 提供实现。适合：

- 代码需要在 FreeRTOS/RTX/Zephyr 等之间迁移。
- 团队已有 CMSIS-RTOS2 规范/工具链。
- 使用 CMSIS 组件（如中间件）只依赖 `os*` API。

不适合：

- 需要 FreeRTOS 特有功能（任务通知、流缓冲、直接事件组/ISR 细节、MPU port 等）——wrapper 不覆盖全部原生能力。
- 对延迟/内存极其敏感，wrapper 的参数转换、属性结构会增加开销/复杂度。

## 常用映射

| CMSIS-RTOS2 | FreeRTOS 原生 | 说明 |
| --- | --- | --- |
| `osThreadNew(fn, arg, attr)` | `xTaskCreate`/`xTaskCreateStatic` | 属性含优先级、栈、MPU |
| `osThreadTerminate(id)` | `vTaskDelete` | 清理责任仍需应用负责 |
| `osThreadYield()` | `taskYIELD()` | 显式让出 |
| `osDelay(ticks)` | `vTaskDelay` | 单位 tick，需 `osKernelGetTickFreq` 换算 |
| `osDelayUntil(ticks)` | `xTaskDelayUntil` | 周期延时 |
| `osMessageQueueNew` | `xQueueCreate` | 属性含项目大小/长度 |
| `osMessageQueuePut/Get` | `xQueueSend`/`xQueueReceive` | `timeout` 为 tick |
| `osMessageQueuePutFromISR` | `xQueueSendFromISR` | ISR 上下文 |
| `osMutexNew` | `xSemaphoreCreateMutex` | 支持优先级继承属性 |
| `osMutexAcquire/Release` | `xSemaphoreTake`/`xSemaphoreGive` | 递归属性对应递归互斥量 |
| `osSemaphoreNew` | `xSemaphoreCreateBinary`/`xSemaphoreCreateCounting` | 注意计数语义 |
| `osEventFlagsNew/Set/Wait` | `xEventGroup*` | 位图事件 |
| `osTimerNew/Start/Stop` | `xTimer*` | 回调上下文仍是定时器任务/服务任务 |
| `osKernelStart()` | `vTaskStartScheduler()` | 启动调度 |
| `osKernelGetTickCount/Freq` | `xTaskGetTickCount` / `configTICK_RATE_HZ` | 单位换算 |

## 常见差异与坑

- **错误码**：CMSIS-RTOS2 返回 `osStatus_t`（`osOK`/`osErrorTimeout`/`osErrorResource`），不是 `pdPASS`；超时/资源不足要分别处理。
- **时间单位**：CMSIS `osDelay` 等以 tick 为单位，但高层 API（如某些 CMSIS 组件）可能用毫秒；不要混。
- **属性结构**：`osThreadAttr_t` 的优先级/栈大小、`osMessageQueueAttr_t` 的项大小/长度都在运行时；检查返回值。
- **ISR**：FromISR 版本仍受 FreeRTOS 中断优先级约束；wrapper 不能绕过 syscall 阈值限制。
- **静态分配**：CMSIS 属性可传自定义内存块；未提供时由 wrapper 的 allocator 处理，需确认与 FreeRTOS 静态/动态配置一致。
- **优先级映射**：CMSIS 优先级语义可能与 FreeRTOS 相反/范围不同，移植层要确认换算。
- **功能缺口**：任务通知、流缓冲、某些 hook/MPU 细节可能没有 CMSIS 等价物；需要原生 API 时明确边界，不要到处混用两套模型。

## 迁移建议

1. 先统一时间/错误码/优先级映射层，不要逐个函数改。
2. 把 ISR→任务通信集中封装；验证 syscall 优先级与属性。
3. 如果产品依赖 FreeRTOS 特性，优先原生 API；CMSIS wrapper 只用于可移植中间件边界。
4. 测试超时、创建失败、ISR 唤醒、低功耗场景；wrapper 的行为差异常在错误路径暴露。

下一章：[J 诊断、错误码与常见问题](/posts/amber-book/freertos/reference/diagnostics/)。
