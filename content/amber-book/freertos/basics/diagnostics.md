---
title: 10 断言、诊断与启动故障
date: 2026-12-13
tags: [freertos, 嵌入式, 琥珀书]
description: configASSERT、HardFault、故障日志、看门狗与启动阶段的可诊断性。
---

> **本章产出**：当板子第一次上电、现场死机或任务卡住时，能留下一份可复现的证据，而不是只看到“灯不亮”。

## 启动阶段先建立可见性

最小启动顺序：

1. 关闭看门狗或设置为足够长的窗口（调试阶段）。
2. 初始化时钟、Flash 等待周期、串口、LED。
3. 打印复位原因（上电、看门狗、软件复位、Fault）。
4. 初始化 FreeRTOS 堆/静态对象，创建任务。
5. 启动调度器；在启动失败路径上进入安全状态。

启动阶段不要依赖调度器或动态内存才能输出信息：早期 UART 轮询输出通常最可靠。

## configASSERT

`FreeRTOSConfig.h` 中定义 `configASSERT`，在非法参数、队列满、优先级越界、中断优先级错误时立即停下：

```c
#define configASSERT(x) do { \
    if ((x) == 0) { \
        taskDISABLE_INTERRUPTS(); \
        for (;;) { } \
    } \
} while (0)
```

自定义断言时可以记录 `__FILE__`、`__LINE__`、任务名、tick 到保留 RAM，然后复位。注意：

- 发布版不要简单把 `configASSERT` 定义为空；至少记录计数/进入安全状态。
- 中断优先级错误（例如在 syscall 优先级以上的 ISR 调 API）应当被断言抓到。
- 断言死循环给调试器附加机会；生产版要配合看门狗/复位策略。

## HardFault 与异常现场

Cortex-M 进入 HardFault 时，硬件把部分寄存器压栈。要在故障处理里保存：

- 压栈的 `R0-R3, R12, LR, PC, xPSR`（根据 EXC_RETURN 判断 MSP/PSP、是否有 FPU 扩展帧）。
- `SCB->CFSR`、`HFSR`、`MMFAR`、`BFAR`。
- 当前任务名/句柄（如果故障非中断上下文且调度器在运行）。
- 复位原因与启动计数器。

保存到 `.noinit` 保留区或备份 SRAM，然后复位并在下次启动时通过 UART 打印。不要在 HardFault 里调用复杂日志/RTOS API。

## 栈溢出与内存失败

```c
void vApplicationStackOverflowHook(TaskHandle_t task, char *name) { /* 记录后复位 */ }
void vApplicationMallocFailedHook(void) { /* 记录后复位 */ }
```

钩子里只做最小保存；能安全打印时再打印。任务名指针可能已损坏，最好在创建任务时维护一份静态名称表，用句柄查名称。

## 看门狗策略

- 使用独立看门狗，不要只依赖软件定时器。
- 启动早期先配置长窗口或关闭，初始化完成后切到正式窗口。
- 喂狗不要放在一个孤立高优先级任务里无条件循环；应由“系统健康”逻辑汇总：关键任务心跳、队列未溢出、传感器未持续错误、看门狗前检查。
- 调试时可用硬件调试器冻结看门狗；发布版保持开启。
- 复位后记录“上次复位原因/启动计数”，避免无限重启无痕迹。

## 任务卡死与死锁定位

现象可能是：

- 高优先级任务一直运行/忙等；
- 多个任务同时阻塞，系统仍运行 Idle；
- 中断被关闭；
- 队列满导致生产者/消费者互相等待。

手段：

1. 调试器暂停，查看各任务 PC/LR、当前状态（Ready/Blocked）与阻塞对象。
2. 打开 `configUSE_TRACE_FACILITY`/`configGENERATE_RUN_TIME_STATS`，打印任务状态和 CPU 占用。
3. 为关键路径加事件计数/心跳，而不是到处打印。
4. 检查临界区是否过长、是否在临界区调用 API、是否忘记 `taskEXIT_CRITICAL`。
5. 检查锁顺序、持锁阻塞、队列互等。

## 现场日志的最小集合

一块板子至少要能回答：这次为什么重启？Who/Where：

- 复位原因：POR/BOR/IWDG/WWDG/SFTRST/Lockup/Fault。
- 启动次数与最近一次启动原因。
- 固件版本、配置版本、硬件版本。
- 关键任务心跳/栈最低水位（周期记录到保留区）。
- 最近一次 Fault 的 CFSR/PC/LR/任务名。
- 通信/传感器错误计数（不要只打印，计数可用于诊断）。

## 验证

- 在 `configASSERT` 失败、HardFault、看门狗复位三种场景下，确认下次启动都能打印原因。
- 用调试器制造栈溢出，检查钩子/日志/复位行为。
- 让关键任务停止喂狗，确认看门狗能复位系统且日志能区分“看门狗复位”与“上电”。

下一卷：[工程实践](/posts/amber-book/freertos/practice/)。
