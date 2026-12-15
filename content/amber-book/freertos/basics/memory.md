---
title: 09 内存管理与栈溢出
date: 2026-12-13
tags: [freertos, 嵌入式, 琥珀书]
description: heap_1–5、静态分配、栈水位、内存失败钩子，以及嵌入式内存预算方法。
---

> **本章产出**：能选一套堆策略、开启栈溢出检测，并用实测数字规划 RAM，而不是靠链接成功碰运气。

## 任务栈与内核堆不是一回事

FreeRTOS 里至少有三块内存：

1. **任务栈**：每个任务独立，保存局部变量、调用帧、上下文现场。
2. **内核堆**：`pvPortMalloc` 管理，用于任务 TCB、队列、信号量、定时器、必要时应用数据；大小由 `configTOTAL_HEAP_SIZE` 决定。
3. **静态区/全局区**：链接脚本分配的 `.bss/.data`，可放静态任务栈、TCB、队列存储区。

`configTOTAL_HEAP_SIZE` 只限制内核堆管理器分配的内存，不是整个芯片 RAM 上限。

## heap_1 到 heap_5

| 方案 | 释放 | 合并 | 适用 |
| --- | --- | --- | --- |
| `heap_1` | 不支持 | — | 固定对象、从不删除；最简单最确定 |
| `heap_2` | 支持 | 不合并 | 旧方案，现代项目少用 |
| `heap_3` | 支持 | 依赖标准库 `malloc/free` | 已有标准库堆，增加线程安全包装 |
| `heap_4` | 支持 | 合并相邻空闲块 | 通用默认，有碎片风险 |
| `heap_5` | 支持 | 合并 | 多块不连续 RAM（如内部 SRAM + 外部 SDRAM） |

选择建议：

- 安全关键、任务永不删除：`heap_1` 或**全静态分配**，避免动态碎片与分配失败路径。
- 通用应用：`heap_4`，并监控空闲堆和分配失败。
- 复杂动态生命周期：优先 `heap_4` + 静态池；不要在高频中断/控制环里 malloc/free。
- 多段 RAM：`heap_5`，启动时用 `vPortDefineHeapRegions` 注册区域。

## 静态分配

配置：

```c
#define configSUPPORT_STATIC_ALLOCATION 1
#define configSUPPORT_DYNAMIC_ALLOCATION 1 /* 若完全静态可设 0 */
```

静态任务、队列、信号量、定时器都有 Static 版本：

```c
static StaticTask_t tcb;
static StackType_t stack[256];
TaskHandle_t h = xTaskCreateStatic(task, "t", 256, NULL, 2, stack, &tcb);
```

使用静态分配时，Idle 任务和 Timer 任务（若启用）需要应用提供内存：`vApplicationGetIdleTaskMemory`、`vApplicationGetTimerTaskMemory`。编译器/链接器会帮助检查静态对象占用，但栈溢出仍需运行时检测。

## 栈溢出检测

常见配置：

```c
#define configCHECK_FOR_STACK_OVERFLOW 2
```

方法 1/2 会检查栈末端填充模式；方法 2 更快但要求栈填充。实现钩子：

```c
void vApplicationStackOverflowHook(TaskHandle_t task, char *name) {
    taskDISABLE_INTERRUPTS();
    /* 记录任务名、复位原因、栈指针；不要打印/阻塞 */
    for (;;) {}
}
```

栈溢出症状可能是：任务名乱码、其他变量被改写、HardFault、随机死机。钩子本身不一定能执行（溢出覆盖了 TCB/返回地址），所以要同时使用栈水位、MPU/栈保护（若可用）和看门狗。

## 堆失败钩子

```c
#define configUSE_MALLOC_FAILED_HOOK 1

void vApplicationMallocFailedHook(void) {
    taskDISABLE_INTERRUPTS();
    /* 记录并复位/进入安全状态 */
}
```

`xTaskCreate`、`xQueueCreate` 等返回 NULL/失败时也必须检查；不要假设启动时内存一定够。

## 内存预算表

| 项目 | 估算来源 | 实测/余量 |
| --- | --- | --- |
| 向量表/启动/代码 | 链接 map | `.text/.rodata` |
| 全局/静态数据 | map | `.data/.bss` |
| 每个任务栈 | 调用深度 + 日志/浮点/中断余量 | `uxTaskGetStackHighWaterMark` |
| 内核堆 | 队列/信号量/定时器/TCB | `xPortGetFreeHeapSize` / `xPortGetMinimumEverFreeHeapSize` |
| 外设/DMA 缓冲 | 驱动规格 | 运行时/静态分配 |
| 堆栈余量 | 30%+ 或安全标准要求 | 最坏路径压测 |

`xPortGetMinimumEverFreeHeapSize` 记录历史最低空闲堆，比启动时看当前值更有意义。`vApplicationGetIdleTaskMemory` 等静态回调也要计入 RAM。

## 动态分配的边界

- 启动阶段创建对象可以接受；运行期反复 malloc/free 要避免碎片。
- 高优先级控制环、ISR、错误处理路径里不要 malloc。
- 需要变长缓冲时用固定块池（memory pool）/环形缓冲，而不是每次 malloc。
- 长期运行设备必须做“内存碎片/最小空闲堆”测试，最好连续运行数天。

## 常见错误

- 栈越界写坏相邻任务的 TCB 或其他变量，最后表现为随机 HardFault。
- 只在 Debug 打开 `configCHECK_FOR_STACK_OVERFLOW`，发布版关掉；应在发布版保留低成本检测/钩子。
- `configTOTAL_HEAP_SIZE` 太大导致链接溢出，或太小导致队列创建失败被忽略。
- 在中断里 `malloc`，或频繁分配释放导致堆碎片。
- 静态分配后忘记实现 Idle/Timer 内存回调，启动时断言失败。

## 验证

- 记录每个任务栈水位；用最坏输入/日志/错误路径复测。
- 故意把某任务栈减半，确认溢出钩子/水位能发现。
- 打印 `xPortGetMinimumEverFreeHeapSize`，连续运行 24 小时观察是否下降。

下一章：[10 断言、诊断与启动故障](/posts/amber-book/freertos/basics/diagnostics/)。
