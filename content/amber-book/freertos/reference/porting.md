---
title: H 移植层与 Cortex-M 中断优先级
date: 2026-12-13
tags: [freertos, 嵌入式, 琥珀书]
description: Cortex-M FreeRTOS port 的组成、PendSV/SysTick/SVC、中断优先级、FPU/MPU 与移植检查。
---

## Port 的组成

Cortex-M port 通常包含：

```text
portable/GCC/ARM_CM4F/
├── port.c          # 任务启动、上下文切换、PendSV/SysTick、中断入口
├── portmacro.h     # 栈类型、临界区宏、portYIELD_FROM_ISR
└── port.c 相关头文件/汇编
```

项目还需要：

- 启动文件里的向量表：`SVC_Handler`、`PendSV_Handler`、`SysTick_Handler` 映射到 port。
- `FreeRTOSConfig.h` 的 `configCPU_CLOCK_HZ`、`configPRIO_BITS`、`configMAX_SYSCALL_INTERRUPT_PRIORITY` 等。
- 链接脚本把向量表放到正确地址；应用跳转/偏移时设置 `SCB->VTOR`。

## 上下文切换三件套

- **SVC**：启动第一个任务/内核进入线程模式的入口。
- **PendSV**：最低优先级异常，保存/恢复任务上下文，完成切换。
- **SysTick**：tick 定时，驱动时间片和超时；在 port 中调用调度器 tick 处理。

PendSV 设为最低优先级很重要：它不能抢占高优先级中断，否则中断延迟会变差。不要在应用里重定义这些名字而不让 port 接管。

## 中断优先级配置

Cortex-M 优先级寄存器数值越小优先级越高；FreeRTOS 的任务优先级数值越大越高。配置步骤：

1. 确认芯片实现多少优先级位（`configPRIO_BITS` / `__NVIC_PRIO_BITS`）。
2. 设置 `configLIBRARY_MAX_SYSCALL_INTERRUPT_PRIORITY` 对应的库级阈值，推导 `configMAX_SYSCALL_INTERRUPT_PRIORITY`。
3. 所有会调用 FromISR API 的中断，NVIC 优先级必须**不低于** syscall 阈值（数值不小于）。
4. 高于 syscall 阈值的中断（数值更小）不能调用 RTOS API；它们不受内核临界区屏蔽。
5. 配置优先级分组，避免不同库对“分组/子优先级”理解不一致。

常见错误：把串口中断优先级设成 0（最高），却在 ISR 里调用 `xQueueSendFromISR`；结果要么断言失败，要么在临界区破坏内核数据结构。

## 临界区与 BASEPRI

Cortex-M port 常用 `BASEPRI` 屏蔽低于某优先级的中断来实现临界区；这解释了为什么高优先级中断（高于 syscall 阈值）不会被内核临界区屏蔽，也解释了为什么它们不能调用 RTOS API。移植时不要随意改写 `portENTER_CRITICAL`/`portDISABLE_INTERRUPTS` 语义。

## FPU 与栈对齐

Cortex-M4F 使用 FPU 时，异常压栈可能包含扩展帧（FPU 寄存器），栈用量和对齐要求会增加：

- 任务栈大小要为浮点任务留更多余量。
- 确认启动时使能 FPU、编译选项 `-mfpu=fpv4-sp-d16 -mfloat-abi=hard`（或与工程匹配）。
- 上下文切换/中断处理需保存/恢复 FPU 上下文（port 已处理 lazy stacking 等情况，但项目要验证）。
- 不要在 ISR 里做复杂浮点运算。

## MPU/TrustZone

FreeRTOS-MPU 或带 MPU 的 port 会改变任务栈/内存访问布局和 API 约束；不是所有 port 都支持每任务 MPU。使用前确认：

- 任务栈/系统调用/特权级切换的约束。
- 外设/内存区域对齐与权限配置。
- 中断和内核对象（队列/TCB）放在可访问区域。
- 调试器访问权限与发布版策略。

## Tickless 与低功耗

支持 tickless 的 port 提供睡眠入口/补偿逻辑；应用实现进入睡眠前后回调，保存/恢复时钟、外设、GPIO 和 tick 补偿。注意：

- 睡眠时长取决于下一个任务超时/软件定时器，不要只看 Idle 任务。
- 唤醒中断的优先级/清标志必须正确，否则反复唤醒。
- 看门狗、DMA、Flash 等外设在睡眠期间行为要确认。

## 移植检查清单

- [ ] 时钟、优先级位数、syscall 阈值与芯片实际一致？
- [ ] 启动文件向量表没有被应用重复定义/覆盖？
- [ ] 所有 FromISR API 的中断优先级合法？
- [ ] FPU 栈/上下文/编译选项一致？
- [ ] tickless、低功耗、看门狗、调试器行为验证？
- [ ] 内核版本/port 与工具链已知兼容，补丁有记录？

下一章：[I CMSIS-RTOS2 对照](/posts/amber-book/freertos/reference/cmsis/)。
