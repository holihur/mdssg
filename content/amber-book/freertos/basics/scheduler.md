---
title: 03 调度器、Tick 与时间片
date: 2026-12-13
tags: [freertos, 嵌入式, 琥珀书]
description: 抢占式调度、Tick、时间片、阻塞、Idle 任务，以及“为什么我的任务没有马上运行”。
---

> **本章产出**：能解释一次任务切换的触发条件，并用优先级、阻塞和时间片设计确定性的行为。

## 调度器在做什么

FreeRTOS 的调度器永远从“就绪（Ready）任务”里挑最高优先级任务运行。如果存在多个同优先级就绪任务，且 `configUSE_TIME_SLICING == 1`，它们按 tick 轮转。

```mermaid
flowchart TD
  A["SysTick 中断"] --> B["tick 增加 / 唤醒超时任务"]
  B --> C{"有更高优先级就绪?"}
  C -->|是| D["PendSV 挂起"]
  C -->|否| E["返回当前任务"]
  D --> F["PendSV 切换上下文"]
```

Cortex-M 的关键角色：

- **SysTick**：产生 tick，驱动时间片和超时。
- **PendSV**：最低优先级异常，用来做上下文切换，保证不会打断高优先级中断。
- **SVC**：启动第一个任务/系统调用入口之一。

## Tick

`configTICK_RATE_HZ` 决定 tick 频率。1000 Hz 意味着 1 tick = 1 ms：

```c
#define configTICK_RATE_HZ (1000UL)
```

Tick 不是“精确毫秒定时器”：

- 阻塞时间会被取整到 tick 边界。
- `vTaskDelay(1)` 可能实际等待 0~1 个 tick 的相位差。
- Tick 中断有开销；高频 tick 提高时间精度但增加功耗和 CPU 开销。低功耗场景要结合 tickless idle 评估。

## 抢占、时间片与阻塞

- **抢占**：更高优先级任务就绪，当前任务立刻让出 CPU。
- **时间片**：同优先级多个就绪任务，每个 tick 轮换。
- **阻塞**：任务调用 `vTaskDelay`、队列/信号量等待、通知等待，主动让出 CPU。
- **让出**：`taskYIELD()` 显式请求切换，通常只在特殊场景用。

```c
void vHigh(void *arg) {
    for (;;) {
        do_urgent_work();
        vTaskDelay(pdMS_TO_TICKS(10)); /* 不要忙等 */
    }
}
```

轮询是最常见的“系统变慢”原因：高优先级任务 `while (!ready) {}` 会独占总优先级 CPU。改成队列、信号量、事件组或任务通知的阻塞等待。

## 周期任务：vTaskDelayUntil

```c
TickType_t last = xTaskGetTickCount();
for (;;) {
    sample();
    vTaskDelayUntil(&last, pdMS_TO_TICKS(100));
}
```

| 用法 | 语义 | 适用场景 |
| --- | --- | --- |
| `vTaskDelay(n)` | 从现在起等 n tick | 简单退避、去抖、日志节流 |
| `vTaskDelayUntil(&last, n)` | 从上次唤醒起按周期等 | 固定采样、控制环、心跳 |
| 忙等 | 不阻塞 CPU | 仅极短、确定且不允许调度的临界操作 |

如果单次工作超过周期，`vTaskDelayUntil` 会立即返回，下一周期继续；这不叫“追上了”，叫过载。需要丢帧/拆分/降频策略。

## Idle 任务与空闲钩子

如果没有任何任务就绪，调度器运行 Idle 任务（优先级 0）。它负责释放被删除任务的栈/TCB 等清理（取决于配置），也可以用于低功耗：

```c
void vApplicationIdleHook(void) {
    /* 不要阻塞；可进入 WFI 或喂低功耗状态机 */
    __WFI();
}
```

`configUSE_IDLE_HOOK` 打开钩子后，Idle 任务每次循环调用它。钩子不能调用会阻塞的 API，也不能假设自己拥有很长的执行时间。

## 临界区

任务中短小、不可被中断或调度打断的代码：

```c
taskENTER_CRITICAL();
shared_counter++;
taskEXIT_CRITICAL();
```

临界区不是锁，也不保护“跨阻塞”的长时间操作。要做到：

- 极短（几条指令到几十微秒级，视系统而定）
- 不调用可能阻塞的 API
- 不打印日志
- 不访问慢外设
- 中断中另有 `taskENTER_CRITICAL_FROM_ISR()` / `portSET_INTERRUPT_MASK_FROM_ISR`

## 优先级反转预告

低优先级任务持有互斥锁，高优先级任务等锁；如果中优先级任务一直抢占低优先级任务，高优先级任务会被“间接饿死”。第 05 章的互斥量优先级继承会解决这个问题；二值信号量不会。

## 验证

- 两个同优先级任务各打印并翻转 LED，观察时间片轮转。
- 把高优先级任务改成忙等，观察低优先级任务是否停止。
- 用 `vTaskDelayUntil` 做 100 ms 周期，记录实际唤醒间隔的抖动。

下一章：[04 队列与消息传递](/posts/amber-book/freertos/basics/queues/)。
