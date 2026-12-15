---
title: 05 低功耗与 Tickless Idle
date: 2026-12-13
tags: [freertos, 嵌入式, 琥珀书]
description: Tickless Idle、唤醒源、外设电源、延迟预算与功耗测量。
---

> **本章产出**：能让设备在空闲时真正睡眠，并量化“睡眠省了多少电、唤醒延迟增加了多少”。

## 功耗先看预算

| 状态 | 电流（示例） | 说明 |
| --- | --- | --- |
| Run | 20 mA | CPU + 外设全速 |
| Sleep（保留 RAM） | 2 mA | 时钟降频/停 CPU |
| Stop/Standby | 10–100 µA | 仅 RTC/唤醒引脚 |
| 关断 | < 1 µA | 仅电池/漏电 |

具体数值以芯片数据手册和实测为准。低功耗设计是“占空比”问题：`平均电流 ≈ 运行电流 × 运行占比 + 睡眠电流 × 睡眠占比`。

## Tickless Idle

默认 tick 中断会周期性唤醒 CPU。`configUSE_TICKLESS_IDLE` 允许 Idle 任务在预计空闲期间停止 tick 并进入低功耗，直到下一个任务超时或外部中断：

```c
#define configUSE_TICKLESS_IDLE 1
#define configEXPECTED_IDLE_TIME_BEFORE_SLEEP 3
```

port 提供 `portSUPPRESS_TICKS_AND_SLEEP`，应用实现 `vApplicationSleep`/`configPRE_SLEEP_PROCESSING`/`configPOST_SLEEP_PROCESSING`（按 port/版本接口为准）。进入睡眠前要：

- 计算最近的唤醒时间（任务超时或下一个软件定时器）。
- 关闭不必要外设时钟/电源，配置唤醒源。
- 处理 DMA/串口等不能被停掉的活动。
- 恢复后补偿 tick，并处理睡眠期间到达的中断。

`configEXPECTED_IDLE_TIME_BEFORE_SLEEP` 防止频繁进出睡眠的调度开销；短空闲反而不值得睡。

## 唤醒源与延迟

常见唤醒源：RTC 闹钟、GPIO 按键、UART 唤醒、低功耗定时器、看门狗。需要明确：

- 哪些事件允许唤醒？唤醒后是否立即需要高精度处理？
- 睡眠期间到达的数据是否会丢失（UART 波特率、DMA、外设时钟）？
- 唤醒到任务运行的延迟是否满足协议/控制截止时间？
- 去抖：按键/传感器抖动会导致反复唤醒，软件/硬件去抖很重要。

## 外设与电源域

- 不用外设关闭时钟，GPIO 配为模拟/输入并避免浮空。
- 外部芯片（传感器、LoRa、Flash）有各自的 sleep/standby 模式，由驱动统一管理。
- 电源管理不是 Idle 钩子一个函数：它需要设备状态机，知道哪些任务/外设正在使用资源。

## 测量

- 用功耗分析仪/电流探头测不同状态与平均电流；不要只看万用表瞬时值。
- 统计各功耗状态占比、唤醒次数、每次唤醒持续时间。
- 睡眠前后做功能回归：RTC 时间、串口接收、传感器采样、OTA 窗口。

## 常见错误

- 为了省电停掉 tick，却有一个高优先级任务用忙等轮询，永远进不了 Idle。
- 睡眠前没关外设，电流主要来自漏电而不是 CPU。
- 唤醒源配置为电平触发且未清标志，导致反复唤醒。
- 低功耗下 UART 波特率/时钟失效，接收丢字节。
- 看门狗在睡眠中的行为未确认（有些看门狗会继续计数）。

## 检查清单

- [ ] 有哪些任务会在空闲时阻塞？最长可预测空闲时间是多少？
- [ ] 外设/GPIO/外部芯片在睡眠前都进入低功耗了吗？
- [ ] 唤醒延迟是否满足通信/控制协议？
- [ ] 功耗测量覆盖正常/异常/OTA/传感器故障场景了吗？
- [ ] 唤醒后 tick 补偿、时间戳、看门狗都验证了吗？

下一章：[06 测试、HIL 与 CI](/posts/amber-book/freertos/practice/testing/)。
