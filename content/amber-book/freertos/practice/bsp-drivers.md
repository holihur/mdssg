---
title: 02 BSP、驱动与中断边界
date: 2026-12-13
tags: [freertos, 嵌入式, 琥珀书]
description: BSP 接口边界、阻塞/非阻塞驱动、DMA 与环形缓冲、中断到任务的交接。
---

> **本章产出**：驱动向应用提供“可预测的阻塞/非阻塞接口”，中断只做最小交接，业务不依赖具体芯片寄存器。

## BSP 的边界

BSP 只回答“板子怎么工作”，不回答“业务怎么决策”：

```c
/* bsp.h：稳定、可替换的板级接口 */
bool bsp_led_init(void);
void bsp_led_set(bool on);
void bsp_uart_init(uint32_t baud);
size_t bsp_uart_write(const uint8_t *buf, size_t len, TickType_t timeout);
size_t bsp_uart_read(uint8_t *buf, size_t len, TickType_t timeout);
uint32_t bsp_time_ms(void);
```

上层只 include `bsp.h`；更换 MCU 时改 `boards/` 和 `bsp/src/`，业务任务不变。不要在生产代码中直接调用 HAL 的 `HAL_UART_Transmit` 而不封装——超时、互斥、错误统计会散落各处。

## 驱动接口：阻塞还是非阻塞

| 风格 | 接口 | 适用 |
| --- | --- | --- |
| 阻塞 | `read(buf, len, timeout)` 等队列/信号量 | 任务上下文、简单流程 |
| 非阻塞 | `try_read()` / 事件回调 | ISR、状态机、不能阻塞的路径 |
| 异步 | `submit(req)` + 完成队列 | DMA、高吞吐、多个并发请求 |

不要让同一个接口“有时阻塞有时不阻塞”且没有返回值说明。返回 `timeout`、`busy`、`io_error` 要能区分。

## 互斥与总线

I2C/SPI 总线是共享资源：

```c
bool bsp_i2c_write(uint8_t addr, const uint8_t *buf, size_t len, TickType_t timeout) {
    if (xSemaphoreTake(i2c_lock, timeout) != pdTRUE) return false;
    bool ok = i2c_transfer(addr, buf, len);
    xSemaphoreGive(i2c_lock);
    return ok;
}
```

要点：

- 锁只包住总线传输，不包住业务计算/等待。
- 超时返回明确错误；调用方不得在超时后继续假设成功。
- 不要在 ISR 中调用普通阻塞接口；需要中断触发的传输用 FromISR/异步队列。

## 中断到任务的四种交接

1. **二值信号量**：事件计数不重要，只关心“有事发生”。
2. **任务通知**：只唤醒一个任务，延迟最低、RAM 最省。
3. **队列**：每个字节/事件都要保留，有固定结构。
4. **环形缓冲 + 队列通知**：高吞吐、批量处理，DMA 常用。

```mermaid
flowchart LR
  A["UART ISR"] -->|"写入 ring"| B["Ring Buffer"]
  A -->|"vTaskNotifyGiveFromISR"| C["Parser Task"]
  C -->|"批量读取"| B
  C --> D["协议帧 / 队列"]
```

## DMA 与缓存

Cortex-M4F 若有 D-Cache，DMA 缓冲要注意：

- 发送前 clean D-Cache，保证内存数据到 RAM。
- 接收后 invalidate D-Cache，避免 CPU 读到旧值。
- 缓冲按 cache line 对齐，避免相邻数据被误 invalidate。
- 半满/全满中断里只切换缓冲/更新索引，任务处理完成后再交还 DMA。
- 检查 DMA 错误标志；遇到溢出时丢弃旧数据还是整帧，协议层要明确。

## 错误与统计

驱动返回错误时，应用需要知道“偶发”还是“持续”：

```c
typedef struct {
    uint32_t rx_bytes;
    uint32_t rx_overflow;
    uint32_t timeout;
    uint32_t bus_error;
} uart_stats_t;
```

统计放在驱动或服务层，周期上报/写入保留区；现场故障时比“串口没数据”有用得多。

## 检查清单

- [ ] 业务代码是否只依赖 `bsp.h`，没有直接操作 HAL/寄存器？
- [ ] 阻塞接口是否都有超时和明确返回码？
- [ ] 共享总线是否互斥，且锁内没有业务阻塞？
- [ ] ISR 是否只做清标志/搬运/通知？
- [ ] DMA 缓存一致性、半满/全满/错误路径是否覆盖？

下一章：[03 常用任务架构与通信模式](/posts/amber-book/freertos/practice/patterns/)。
