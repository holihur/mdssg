---
title: F 内存与栈 API
date: 2026-12-13
tags: [freertos, 嵌入式, 琥珀书]
description: 内核堆、静态分配、栈水位、堆水位与失败钩子。
---

## 堆管理 API

FreeRTOS 默认提供 `heap_1..heap_5`，选择其中一个编译进工程，不要同时链接多个。

```c
void *pvPortMalloc(size_t xWantedSize);
void vPortFree(void *pv);
size_t xPortGetFreeHeapSize(void);
size_t xPortGetMinimumEverFreeHeapSize(void);
```

- 内存来自 `configTOTAL_HEAP_SIZE` 定义的数组，不是整个芯片 RAM。
- `xPortGetMinimumEverFreeHeapSize` 是历史最低值，比当前 `xPortGetFreeHeapSize` 更适合判断峰值。
- `heap_5` 还需启动时注册区域：

```c
HeapRegion_t regions[] = {
    { (uint8_t *)0x20000000, 64 * 1024 },
    { (uint8_t *)0x68000000, 256 * 1024 },
    { NULL, 0 }
};
vPortDefineHeapRegions(regions);
```

- 不要在高频中断/控制环中动态分配；长期运行要关注碎片。
- 自定义 `pvPortMalloc/vPortFree` 时保持线程安全并遵守内核约定。

## 静态分配

启用：

```c
#define configSUPPORT_STATIC_ALLOCATION 1
```

需要应用提供（若启用对应任务）：

```c
void vApplicationGetIdleTaskMemory(StaticTask_t **ppxIdleTaskTCBBuffer,
                                   StackType_t **ppxIdleTaskStackBuffer,
                                   uint32_t *pulIdleTaskStackSize);
void vApplicationGetTimerTaskMemory(StaticTask_t **ppxTimerTaskTCBBuffer,
                                    StackType_t **ppxTimerTaskStackBuffer,
                                    uint32_t *pulTimerTaskStackSize);
```

静态创建函数返回对象/句柄；失败返回 `NULL`。对象必须保持对齐且生命周期覆盖使用期。

## 栈水位

```c
UBaseType_t uxTaskGetStackHighWaterMark(TaskHandle_t xTask);
```

- 返回历史最低剩余栈，单位是 `StackType_t` 字（Cortex-M 通常 4 字节）。
- 传 `NULL` 查当前任务；任务删除前查最准确（有些栈空间在删除后才释放）。
- 还要留出最坏路径（日志、浮点、错误处理、中断嵌套使用任务栈）余量。

## 失败钩子与溢出钩子

```c
void vApplicationMallocFailedHook(void);
void vApplicationStackOverflowHook(TaskHandle_t xTask, char *pcTaskName);
```

配置：

```c
#define configUSE_MALLOC_FAILED_HOOK 1
#define configCHECK_FOR_STACK_OVERFLOW 2
```

钩子里只做最小动作：记录静态名称表/复位原因、关中断/复位。不要在钩子里依赖日志/动态内存（可能已经坏掉）。

## 内存排查

- 查 `.map`：Flash/RAM 静态占用、堆栈区、DMA 缓冲。
- 记录每个任务栈水位、内核堆最低水位、队列/对象数量。
- 压力路径（最坏包、满队列、错误恢复、OTA）复测。
- 长时间运行观察最低堆是否继续下降（泄漏/碎片）。
- 栈溢出可能破坏其他任务 TCB/变量，不要只看“当前任务栈”。

## 常见坑

- 把 `configTOTAL_HEAP_SIZE` 当整机 RAM 预算。
- 栈溢出后只打印不出复位原因，重启继续坏。
- 在中断/高优先级任务里 malloc，或频繁分配释放造成碎片。
- 静态分配忘记提供 Idle/Timer 内存回调，启动断言失败。
- `uxTaskGetStackHighWaterMark` 单位当字节。

下一章：[G 中断与临界区 API](/posts/amber-book/freertos/reference/isr-api/)。
