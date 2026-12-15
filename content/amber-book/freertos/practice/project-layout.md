---
title: 01 工程结构与配置管理
date: 2026-12-13
tags: [freertos, 嵌入式, 琥珀书]
description: 多板卡固件的目录、CMake、FreeRTOSConfig 分层、版本注入与构建产物管理。
---

> **本章产出**：一个能让新同事在十分钟内找到入口、能同时支持两个板卡、能追溯固件版本的工程骨架。

## 推荐目录

```text
firmware/
├── CMakeLists.txt
├── cmake/
│   ├── toolchain-arm-none-eabi.cmake
│   └── freertos.cmake
├── boards/
│   ├── board_a/
│   │   ├── board.c
│   │   ├── board.h
│   │   ├── FreeRTOSConfig.h
│   │   └── startup_stm32f407.s
│   └── board_b/
├── bsp/
│   ├── include/bsp.h
│   └── src/
├── app/
│   ├── app_main.c
│   ├── app_tasks.c
│   ├── app_protocol.c
│   └── app_config.h
├── services/
│   ├── log/
│   ├── storage/
│   └── health/
├── third_party/freertos/
└── tests/
    ├── host/
    └── hil/
```

原则：

- `boards/` 只放板级差异（引脚、时钟、配置、启动文件）；业务代码不含 `#ifdef BOARD_A` 散落引脚。
- `bsp/` 暴露稳定接口（`bsp_led_set`、`bsp_uart_write`），隐藏 HAL/寄存器细节。
- `app/` 组织业务任务和协议；`services/` 放可复用服务（日志、健康、存储）。
- `third_party/` 不修改内核源码；补丁以 patch 或配置方式记录。
- `tests/host` 用 FreeRTOS POSIX port 或纯 C stub 跑逻辑测试；`tests/hil` 跑板级测试。

## CMake 目标划分

```cmake
add_library(freertos_kernel STATIC
  third_party/freertos/tasks.c
  third_party/freertos/queue.c
  third_party/freertos/timers.c
  third_party/freertos/event_groups.c
  third_party/freertos/list.c
  third_party/freertos/portable/GCC/ARM_CM4F/port.c
  third_party/freertos/portable/MemMang/heap_4.c
)
target_include_directories(freertos_kernel PUBLIC
  third_party/freertos/include
  third_party/freertos/portable/GCC/ARM_CM4F
  ${CMAKE_CURRENT_SOURCE_DIR}/boards/${BOARD}
)

add_executable(firmware.elf app/app_main.c bsp/src/... boards/${BOARD}/board.c)
target_link_libraries(firmware.elf PRIVATE freertos_kernel)
target_compile_definitions(firmware.elf PRIVATE FW_VERSION="${FW_VERSION}")
```

**配置只在一个地方生效**：每个 board 自己的 `FreeRTOSConfig.h`，不要在内核源文件里改宏。若需要派生配置，用 `#include "board_freertos_defaults.h"` 再覆盖少量项。

## 版本注入

构建时注入：

```cmake
target_compile_definitions(firmware.elf PRIVATE
  FW_VERSION="${GIT_DESCRIBE}"
  FW_BUILD_TIME="${BUILD_TIME}"
)
```

```c
const char *fw_version(void) { return FW_VERSION; }
const char *fw_build_time(void) { return FW_BUILD_TIME; }
```

启动日志、OTA 元数据、错误上报都带版本；不要只写一个手改的 `VERSION` 字符串。

## 配置分层

| 层级 | 内容 | 谁修改 |
| --- | --- | --- |
| Board | 时钟、引脚、FreeRTOSConfig、启动 | 板级工程师 |
| Project | 功能开关、日志级别、协议参数 | 项目负责人 |
| Runtime | 用户设置、校准参数、网络配置 | 应用/产测 |
| Build | 版本号、优化等级、编译开关 | CI / 发布 |

运行时配置要校验范围与 CRC，且区分“恢复出厂默认”和“用户设置”。

## 构建与产物

- 输出 `.elf`、`.map`、`.bin`、`.hex`、OTA 包（带签名/CRC/版本）。
- 保存 map 文件用于内存审计；发布产物可复现。
- 编译告警级别固定（`-Wall -Wextra -Werror` 视项目），禁止依赖编译器未定义行为。
- CI 至少构建所有 board、跑主机测试、生成尺寸报告。

## 检查清单

- [ ] 新板卡只改 `boards/` 就能构建？
- [ ] 内核源码是否干净、版本固定？
- [ ] `FreeRTOSConfig.h` 是否有注释说明每个非默认宏的理由？
- [ ] 固件日志、OTA、错误上报是否都带版本？
- [ ] map 文件是否进入 CI 产物，RAM/Flash 是否设阈值告警？

下一章：[02 BSP、驱动与中断边界](/posts/amber-book/freertos/practice/bsp-drivers/)。
