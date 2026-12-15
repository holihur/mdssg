---
title: 05 信号量、互斥量与优先级反转
date: 2026-12-13
tags: [freertos, 嵌入式, 琥珀书]
description: 二值/计数信号量、互斥量、递归互斥量、优先级继承与互斥量的持有者规则。
---

> **本章产出**：能在二值信号量、计数信号量、互斥量和递归互斥量之间做出有理由的选择。

## 四种原语先分清

| 原语 | 典型用途 | 是否有持有者 | 优先级继承 |
| --- | --- | --- | --- |
| 二值信号量 | 中断通知任务、一次性事件 | 否 | 否 |
| 计数信号量 | 资源计数、事件累计 | 否 | 否 |
| 互斥量 | 保护共享资源/外设 | 是 | 是 |
| 递归互斥量 | 同一任务可重入的互斥量 | 是 | 是 |

关键差别：**互斥量是锁，有持有者；二值信号量是信号，没有持有者。** 用二值信号量保护共享资源，无法获得优先级继承，也不能检测“非持有者释放”。

## 二值信号量

```c
SemaphoreHandle_t ready = xSemaphoreCreateBinary();

/* 中断或任务：给出信号 */
xSemaphoreGive(ready);              /* 任务中 */
xSemaphoreGiveFromISR(ready, &woken); /* 中断中 */

/* 等待任务 */
if (xSemaphoreTake(ready, pdMS_TO_TICKS(100)) == pdTRUE) {
    handle_event();
}
```

创建后二值信号量通常初始为空（不可用）。它适合“事件发生了”的通知；不要用它累计多个事件——连续 Give 会合并成一个信号。

## 计数信号量

```c
SemaphoreHandle_t slots = xSemaphoreCreateCounting(8, 8);

/* 获取一个资源 */
if (xSemaphoreTake(slots, 0) == pdTRUE) { use_resource(); }

/* 归还 */
xSemaphoreGive(slots);
```

初始计数和最大计数必须在创建时想清楚。计数信号量没有持有者，任何任务都能 Give；因此它适合资源计数，不适合“谁加锁谁解锁”的强约束。

## 互斥量

```c
SemaphoreHandle_t i2c_lock = xSemaphoreCreateMutex();

if (xSemaphoreTake(i2c_lock, pdMS_TO_TICKS(50)) == pdTRUE) {
    bsp_i2c_write(addr, buf, len);
    xSemaphoreGive(i2c_lock);
} else {
    /* 超时：记录、降级，不要继续访问总线 */
}
```

规则：

- 谁 Take，谁 Give；不要在中断中使用普通互斥量。
- 持有时间越短越好；不要在持锁时阻塞等待另一个长操作。
- 不要嵌套获取不同锁而不定义全局锁顺序。
- 不要在持有互斥量时删除任务或让任务异常退出。
- 互斥量可以在创建时支持优先级继承（`configUSE_MUTEXES`）。

## 优先级反转

```mermaid
sequenceDiagram
  participant L as 低优先级 L
  participant M as 中优先级 M
  participant H as 高优先级 H
  L->>L: Take(mutex)
  H->>L: 等 mutex
  M->>M: 抢占 L 并长时间运行
  Note over H: H 被 M 间接阻塞
```

- **二值信号量**不会让 L 临时继承 H 的优先级，M 会继续抢占 L，H 等待时间可能无界。
- **互斥量**启用优先级继承：H 等锁时，L 临时提升到 H 的优先级，尽快执行完释放锁；M 无法插队。

优先级继承不是万能药：它只缓解“单锁、持有者被抢占”的反转；死锁、长时间持锁、链式锁仍需要设计。

## 递归互斥量

同一个任务可能递归调用一个需要加锁的函数：

```c
SemaphoreHandle_t rec = xSemaphoreCreateRecursiveMutex();
void config_set(int v) {
    xSemaphoreTakeRecursive(rec, portMAX_DELAY);
    if (need_nested()) config_set_nested(v);
    xSemaphoreGiveRecursive(rec);
}
```

递归互斥量只对**同一个任务**可重入；其他任务仍互斥。不要用它掩盖“调用图太深”的设计问题。

## ISR 中的同步选择

- 需要通知任务有数据/事件：二值信号量或直接任务通知（更轻）。
- 需要计数：计数信号量或队列/流缓冲。
- 需要保护临界数据：任务中用互斥量；中断中只做极短临界区或把数据交给任务。
- 中断里永远不要 Take 互斥量。

## 常见错误

- 用二值信号量保护 I2C 总线，出现超时后另一个任务误 Give，导致锁状态失控。
- 忘记在错误路径 `xSemaphoreGive`，下一个任务永久等锁。
- 在中断中调用 `xSemaphoreTake`。
- 持锁调用 `vTaskDelay` 或等待另一个锁，制造长阻塞/死锁。
- 递归互斥量跨任务释放。

## 验证

- 用二值信号量做“中断发、任务收”，记录从 ISR 到任务醒来的延迟。
- 用互斥量保护 UART 打印，两个任务高频打印，确认输出不交错。
- 构造优先级反转实验：对比二值信号量与互斥量下高优先级任务的等待时间。

下一章：[06 事件组与任务通知](/posts/amber-book/freertos/basics/events-notify/)。
