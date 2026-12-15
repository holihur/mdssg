---
title: 工程实践卷：把 RTOS 变成可交付固件
date: 2026-12-13
tags: [freertos, 嵌入式, 琥珀书]
description: 工程实践卷导览：工程结构、BSP、任务架构、调试、低功耗、测试、OTA、性能、安全与综合项目。
---

> **本卷目标**：不再把 FreeRTOS 当成“能创建任务就算会用”，而是把任务边界、内存预算、中断路径、升级与测试组织成可维护的固件。

入门卷解决“它能跑”。工程卷解决四个更难的问题：

- **可维护**：换一块板、换一个传感器、换一个新人，代码还能改。
- **可诊断**：现场死机、卡死、复位，能留下证据。
- **可验证**：主机测试、HIL、故障注入、CI 能重复。
- **可交付**：OTA 能回滚、低功耗达标、性能有余量、安全边界清楚。

```mermaid
flowchart LR
  A["工程结构"] --> B["BSP/驱动"]
  B --> C["任务架构"]
  C --> D["调试与低功耗"]
  D --> E["测试/OTA"]
  E --> F["性能/安全/项目"]
```

## 章节地图

| 章节 | 主题 | 交付物 |
| --- | --- | --- |
| [01 工程结构与配置管理](/posts/amber-book/freertos/practice/project-layout/) | 目录、CMake、配置分层、版本 | 可维护的多板卡工程 |
| [02 BSP、驱动与中断边界](/posts/amber-book/freertos/practice/bsp-drivers/) | BSP 接口、DMA、环形缓冲 | 驱动不泄漏 RTOS 细节 |
| [03 常用任务架构与通信模式](/posts/amber-book/freertos/practice/patterns/) | 生产者消费者、命令队列、状态机 | 任务与消息图 |
| [04 调试、Trace 与现场诊断](/posts/amber-book/freertos/practice/debugging/) | SWD、Trace、栈水位、Crash Dump | 可复现的排障流程 |
| [05 低功耗与 Tickless Idle](/posts/amber-book/freertos/practice/low-power/) | 唤醒源、tickless、功耗测量 | 功耗/延迟预算表 |
| [06 测试、HIL 与 CI](/posts/amber-book/freertos/practice/testing/) | 主机仿真、Unity、故障注入 | 自动回归流水线 |
| [07 Bootloader、OTA 与可靠性](/posts/amber-book/freertos/practice/ota-bootloader/) | A/B 分区、校验、回滚 | 断电可恢复升级 |
| [08 性能、延迟与容量](/posts/amber-book/freertos/practice/performance/) | 切换成本、CPU 占用、延迟 | 可解释的优先级与预算 |
| [09 安全与功能安全实践](/posts/amber-book/freertos/practice/security/) | 防御式编程、MPU、安全启动 | 最小权限与失效安全 |
| [10 综合项目：多传感器数据采集终端](/posts/amber-book/freertos/practice/project/) | 需求、任务、队列、低功耗、OTA | 可演示/测试/维护的作品 |

## 工程底线

- 所有任务都有明确职责、优先级理由、栈预算和退出/重启策略。
- 任何 ISR 的耗时、调用 API、屏蔽时间都能解释。
- 动态内存只在启动期或受控池内使用；运行期有水位/失败策略。
- 每个共享资源有明确所有者/锁顺序；阻塞调用都有超时或理由。
- 关键路径有看门狗、心跳、错误计数与复位原因记录。
- 发布前有版本号、配置指纹、升级校验、回滚路径和 HIL 回归。

下一章：[01 工程结构与配置管理](/posts/amber-book/freertos/practice/project-layout/)。
