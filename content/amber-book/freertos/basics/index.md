---
title: 入门卷：从第一个任务到可诊断的系统
date: 2026-12-13
tags: [freertos, 嵌入式, 琥珀书]
description: 入门卷导览：10 章建立 FreeRTOS 的任务、调度、通信、定时器、中断、内存与诊断闭环。
---

> **本卷目标**：在一个 Cortex-M4 板上从零创建任务，理解调度器为什么这样运行，并能用队列、信号量、定时器和中断把一个小系统组织起来。

入门卷不是 API 清单。每章都围绕一条可验证的闭环：写代码 → 观察行为 → 解释原因 → 用钩子/调试器证明。

```mermaid
flowchart LR
  A["01 工具链"] --> B["02 任务"]
  B --> C["03 调度器"]
  C --> D["04 队列"]
  D --> E["05 同步"]
  E --> F["06 事件/通知"]
  F --> G["07 软件定时器"]
  G --> H["08 中断"]
  H --> I["09 内存"]
  I --> J["10 诊断"]
```

## 章节地图

| 章节 | 核心问题 | 最小实验 |
| --- | --- | --- |
| [01 工具链与第一个任务](/posts/amber-book/freertos/basics/toolchain/) | 内核怎么进入调度器？ | 两个任务交替翻转 LED/打印 |
| [02 任务、栈与生命周期](/posts/amber-book/freertos/basics/tasks/) | 任务是什么？栈要多大？ | 动态/静态创建、删除与重启 |
| [03 调度器、Tick 与时间片](/posts/amber-book/freertos/basics/scheduler/) | 谁决定下一个运行？ | 优先级/时间片/阻塞对比 |
| [04 队列与消息传递](/posts/amber-book/freertos/basics/queues/) | 如何跨任务传数据？ | 生产者/消费者 + 超时 |
| [05 信号量、互斥量与优先级反转](/posts/amber-book/freertos/basics/sync/) | 怎么保护共享资源？ | 中断发信号量、互斥锁与继承 |
| [06 事件组与任务通知](/posts/amber-book/freertos/basics/events-notify/) | 多个事件怎么等？ | 事件组等待、任务通知替代队列 |
| [07 软件定时器](/posts/amber-book/freertos/basics/timers/) | 软件定时器在哪个任务跑？ | 单次/周期定时与回调边界 |
| [08 中断、临界区与延迟处理](/posts/amber-book/freertos/basics/interrupts/) | 中断里能调什么？ | UART 中断 + FromISR 唤醒任务 |
| [09 内存管理与栈溢出](/posts/amber-book/freertos/basics/memory/) | 堆和栈在哪里？ | heap_4/静态分配、栈水位与溢出钩子 |
| [10 断言、诊断与启动故障](/posts/amber-book/freertos/basics/diagnostics/) | 死机时留下什么？ | configASSERT、Fault 日志、看门狗 |

## 前置知识

- C 语言：指针、结构体、函数指针、`volatile`、`static`。
- 裸机基础：GPIO/UART、中断向量表、启动文件、链接脚本。
- 会使用 `arm-none-eabi-gcc`、`make`/`CMake` 和 SWD 调试器。

如果这些还不熟，建议先读琥珀书的 C 系列；但不必等“全学完”才开始——第 01 章的最小工程会带你补齐必要部分。

## 实验约定

- 所有示例都先用 **动态分配** 跑通，再在第 09 章换成静态分配。
- 每个任务都有名字，栈大小先用 `configMINIMAL_STACK_SIZE` 的整数倍，然后用 `uxTaskGetStackHighWaterMark` 量化。
- 所有阻塞 API 都显式写超时：`portMAX_DELAY` 只用于明确允许永久等待的位置。
- 中断服务程序里只做“收数据/清标志/发通知”，复杂逻辑交回任务。
- 每个实验都打开 `configASSERT`、栈溢出钩子和 `malloc` 失败钩子；不要等上线才开。

## 读完你应该能回答

- 为什么 `vTaskDelay(1)` 不等于“精确等待 1 ms”？Tick 频率和实际阻塞时间是什么关系？
- 为什么一个高优先级任务轮询会让低优先级任务永远拿不到 CPU？如何用阻塞/通知替代轮询？
- `xQueueSendFromISR` 的 `pxHigherPriorityTaskWoken` 参数有什么用？什么时候必须 `portYIELD_FROM_ISR`？
- 互斥量为什么能缓解优先级反转，而二值信号量不能？
- 任务栈溢出为什么常常不是“立刻崩溃”，而是改了别的变量？
- `configASSERT` 在发布版里应该怎么处理？看门狗和断言如何配合？

下一章：[01 工具链与第一个任务](/posts/amber-book/freertos/basics/toolchain/)。
