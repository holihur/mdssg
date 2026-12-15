---
title: 02 任务、栈与生命周期
date: 2026-12-13
tags: [freertos, 嵌入式, 琥珀书]
description: 任务是什么：TCB、任务状态、动态/静态创建、优先级、延时、删除与栈估算。
---

> **本章产出**：能创建、延时、删除和重启任务，并用栈水位数据回答“这个任务栈到底要多大”。

## 任务不是线程的别名

在 FreeRTOS 中，每个任务都有独立的任务控制块（TCB）和独立栈：

- **TCB**：保存优先级、状态、栈顶、事件列表项、通知值、栈溢出检测信息等。
- **任务栈**：保存局部变量、函数调用帧、寄存器现场、上下文切换现场。
- **任务函数**：一个永不返回的函数，或者满足条件后调用 `vTaskDelete(NULL)`。

```c
void vSensorTask(void *arg)
{
    const char *name = (const char *)arg;
    for (;;) {
        bsp_led_toggle();
        vTaskDelay(pdMS_TO_TICKS(500));
    }
}
```

任务函数里**绝不能 return**。返回会跳到未定义位置，表现为 HardFault 或随机崩溃。

## 任务状态

```mermaid
stateDiagram-v2
  [*] --> Ready
  Ready --> Running : 调度器选中
  Running --> Ready : 被更高优先级抢占 / 时间片到
  Running --> Blocked : 队列超时 / vTaskDelay
  Running --> Suspended : vTaskSuspend
  Blocked --> Ready : 事件到达 / 超时
  Suspended --> Ready : vTaskResume
  Running --> [*] : vTaskDelete
```

只有 **Running** 的任务占用 CPU；**Ready** 任务等待调度；**Blocked** 任务在等队列、信号量、通知或时间；**Suspended** 任务不参与调度也不再超时。

## 创建任务

动态创建：

```c
BaseType_t ok = xTaskCreate(
    vSensorTask,        /* 任务函数 */
    "sensor",           /* 名称，便于调试 */
    512,                /* 栈深度：单位是 StackType_t，不是字节！ */
    (void *)"sensor",   /* 参数 */
    2,                  /* 优先级 */
    NULL                /* 任务句柄，不需要可为 NULL */
);
configASSERT(ok == pdPASS);
```

静态创建（`configSUPPORT_STATIC_ALLOCATION == 1`）：

```c
static StaticTask_t sensor_tcb;
static StackType_t sensor_stack[512];

TaskHandle_t sensor = xTaskCreateStatic(
    vSensorTask, "sensor", 512, NULL, 2, sensor_stack, &sensor_tcb
);
```

Cortex-M 上栈深度单位是 4 字节（`StackType_t` 通常是 `uint32_t`）；512 大约是 2 KiB。不同 port 的 `StackType_t` 可能不同，计算 RAM 时用 `sizeof(StackType_t)` 乘。

## 优先级与延时

- FreeRTOS 优先级数字越大越高；`configMAX_PRIORITIES` 是最大值。
- `vTaskDelay(n)` 是**相对延时**：从调用点开始阻塞 n 个 tick。
- `vTaskDelayUntil(&last, n)` 是**周期延时**：从上一次唤醒点开始计算，适合固定采样周期。
- `pdMS_TO_TICKS(ms)` 把毫秒转成 tick；`configTICK_RATE_HZ` 为 1000 时 1 tick = 1 ms。

```c
TickType_t last = xTaskGetTickCount();
for (;;) {
    do_periodic_work();
    vTaskDelayUntil(&last, pdMS_TO_TICKS(100));
}
```

`vTaskDelayUntil` 不能修复“单次工作耗时超过周期”的问题：如果任务执行 150 ms，周期 100 ms，它会立刻继续执行下一次，仍然过载。此时应拆任务、降负载或设计丢帧策略。

## 栈估算

栈大小不能靠猜。步骤：

1. 先给一个安全偏大的值（例如 `512` 或 `1024` 字）。
2. 运行所有路径，尤其是中断嵌套、日志格式化、浮点运算和错误处理。
3. 读取水位：

```c
UBaseType_t words = uxTaskGetStackHighWaterMark(NULL);
printf("stack high water = %u words\n", (unsigned)words);
```

4. 把最小剩余量留出余量（常见至少 25% 或 128–256 字节，视日志/浮点/容错要求而定）。
5. 开启 `configCHECK_FOR_STACK_OVERFLOW`，实现钩子，记录任务名。

浮点、`printf`、`snprintf`、递归和大型局部数组是栈杀手；能放静态区/堆的缓冲区不要放在任务栈上。

## 删除与重启

任务可以删除自己：

```c
vTaskDelete(NULL);
```

也可以删除其他任务：

```c
vTaskDelete(handle);
```

删除任务不会自动释放任务里 malloc 出来的资源、关掉的文件/外设、释放互斥量。**清理责任必须显式设计**：用 `cleanup` 步骤、所有权对象或受控的 stop 消息。

## 常见错误

- 把栈大小写成字节数：`512` 在 Cortex-M 通常是 2048 字节，不是 512 字节。
- 在高优先级任务里忙等：`while (!flag) {}` 会让低优先级任务饿死。
- 任务函数 return。
- 删除持有互斥量的任务，导致其他任务永久阻塞。
- 在任务里用大数组或深递归，最后只在“日志打开时”溢出。

## 验证

- 两个不同优先级的任务能否按预期切换？
- 用 `uxTaskGetStackHighWaterMark` 记录每个任务的峰值，修改代码后重新检查。
- 人为把栈减小到溢出，确认栈溢出钩子能抓到并打印任务名。

下一章：[03 调度器、Tick 与时间片](/posts/amber-book/freertos/basics/scheduler/)。
