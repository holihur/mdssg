---
title: 06 测试、HIL 与 CI
date: 2026-12-13
tags: [freertos, 嵌入式, 琥珀书]
description: 主机仿真、Unity/CMock、故障注入、HIL 与 CI 的嵌入式测试分层。
---

> **本章产出**：把“烧板子点点看”升级为可重复的自动回归：主机测试跑逻辑，HIL 跑板级，CI 卡住回归。

## 测试金字塔

```mermaid
flowchart TD
  A["主机单元测试<br/>纯 C / 逻辑 / 协议"] --> B["主机集成测试<br/>FreeRTOS POSIX port"]
  B --> C["HIL 板级测试<br/>外设 / 中断 / 低功耗"]
  C --> D["CI 回归与发布门禁"]
```

- **主机单元测试**：不依赖硬件，跑得快；协议解析、状态机、滤波、CRC、配置校验最适合。
- **主机集成测试**：用 FreeRTOS POSIX/Windows port 跑任务/队列/定时器逻辑，验证超时和并发。
- **HIL**：真实板子 + 可控外设/电源/通信，验证中断、DMA、Flash、低功耗、看门狗。
- **CI**：每次提交编译所有板卡、跑主机测试、生成尺寸报告；HIL 可定时或部署在硬件机架。

## 让业务可测试

把硬件依赖放在 BSP 接口后面，测试时提供 fake：

```c
/* bsp.h */
bool bsp_uart_write(const uint8_t *buf, size_t len, TickType_t timeout);
```

```c
/* test_fake_bsp.c */
static uint8_t tx_buf[256];
static size_t tx_len;
bool bsp_uart_write(const uint8_t *buf, size_t len, TickType_t timeout) {
    memcpy(tx_buf + tx_len, buf, len);
    tx_len += len;
    return true;
}
```

不要在业务函数里直接调用 HAL；否则主机测试只能靠 mock HAL 头文件，维护成本高。

## Unity / CMock 风格

用 Unity 断言，测试函数独立：

```c
void test_frame_checksum_bad(void) {
    uint8_t frame[] = {0xAA, 0x01, 0x02, 0x00};
    TEST_ASSERT_FALSE(protocol_parse(frame, sizeof(frame)));
}
```

规则：

- 每个测试只验证一个行为；失败信息能直接看出哪一步错。
- 时间相关逻辑可注入 `now_ms`/tick，不要在测试里 `sleep` 真实时间。
- 队列/任务测试使用确定性事件顺序；需要并发压力时单独跑并加超时。
- 测试也要开栈溢出/断言，避免“逻辑通过但栈爆了”。

## 故障注入

在 BSP/服务层提供可控失败点：

- 队列满、超时、总线 NACK、CRC 错、Flash 写失败、内存分配失败。
- 看门狗超时、复位原因注入、掉电在 OTA 写入任意偏移。
- 网络断连/重连、重复包、乱序包、超大包。

故障注入不是“加一堆 `#ifdef` 污染生产代码”，可以用测试替身或编译期测试驱动接口。

## HIL 测试清单

- 上电启动时间、串口日志版本、复位原因。
- 正常业务 + 传感器拔插/总线错误。
- 低功耗进入/唤醒/电流。
- 看门狗复位恢复、OTA 升级/断电/回滚。
- 长时间运行（24h/72h）内存水位、错误计数、重启次数。

## CI 门禁

- 编译：所有 board、Debug/Release、`-Wall -Wextra`（视项目 `-Werror`）。
- 主机测试：单元 + POSIX 集成；任何失败阻断合并。
- 静态检查：格式、`cppcheck`/`clang-tidy`（可选）、许可证/依赖检查。
- 尺寸报告：Flash/RAM 增量，超过预算告警。
- 发布：生成固件、map、OTA 包、校验和/签名、变更记录。

## 检查清单

- [ ] 业务逻辑是否能在主机上不接硬件运行？
- [ ] 时间/随机/内存失败是否可注入，测试是否确定性？
- [ ] HIL 是否覆盖中断、DMA、低功耗、看门狗、OTA 断电？
- [ ] CI 是否编译所有 board，并检查 RAM/Flash 预算？
- [ ] 测试失败是否可复现，日志是否包含版本与复位原因？

下一章：[07 Bootloader、OTA 与可靠性](/posts/amber-book/freertos/practice/ota-bootloader/)。
