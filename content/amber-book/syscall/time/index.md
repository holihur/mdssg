---
title: 07 时间与睡眠
date: 2026-12-13
tags: [linux, syscall, 琥珀书]
description: clock_gettime、nanosleep、timer_create、alarm 的时钟、精度和边界。
---

> **问题**　`sleep(1)` 为什么可能睡更久？系统时间跳变会影响什么？

## clock_gettime

| 项 | 说明 |
| --- | --- |
| 作用 | 读取时钟 |
| 能 | REALTIME、MONOTONIC、BOOTTIME、PROCESS_CPUTIME |
| 不能 | 不保证纳秒精度；REALTIME 会跳变；不替代单调计时 |
| 适合 | 计时/超时/日志时间戳 |
| 不适合 | 用 REALTIME 算耗时 |
| 替代 | vDSO（通常 libc 已用）、语言时钟 API |

## gettimeofday / time

| 项 | 说明 |
| --- | --- |
| 作用 | 获取 wall clock |
| 能 | 秒/微秒级；兼容性好 |
| 不能 | 受 NTP/手动改时影响；不单调；精度低 |
| 适合 | 展示时间 |
| 不适合 | 间隔测量 |
| 替代 | `clock_gettime(CLOCK_MONOTONIC)` |

## nanosleep

| 项 | 说明 |
| --- | --- |
| 作用 | 睡眠指定时间 |
| 能 | 纳秒参数；剩余时间 |
| 不能 | 可能被信号打断（EINTR）；不保证精确；调度延迟 |
| 适合 | 普通退避/轮询间隔 |
| 不适合 | 高精度定时 |
| 替代 | `clock_nanosleep`、timerfd |

## clock_nanosleep

| 项 | 说明 |
| --- | --- |
| 作用 | 带时钟选择的睡眠，可绝对时间 |
| 能 | MONOTONIC 绝对超时，避免系统时间跳变 |
| 不能 | 仍可能 EINTR；不保证唤醒精度 |
| 适合 | 超时/周期任务 |
| 不适合 | 硬实时 |
| 替代 | timerfd、语言 runtime |

## timer_create / timer_settime

| 项 | 说明 |
| --- | --- |
| 作用 | POSIX 定时器，可通知信号/线程 |
| 能 | 周期/一次性；指定时钟 |
| 不能 | 信号通知有异步限制；精度受调度 |
| 适合 | 进程级定时 |
| 不适合 | 海量定时器（用时间轮） |
| 替代 | timerfd、事件循环 |

## alarm / setitimer

| 项 | 说明 |
| --- | --- |
| 作用 | 传统间隔定时器，发 SIGALRM |
| 能 | 简单超时 |
| 不能 | 秒级/微秒级；一个进程一个 alarm；信号处理受限 |
| 适合 | 简单脚本 |
| 不适合 | 多定时器/服务 |
| 替代 | timerfd、timer_create |

## 边界

- 计时用 MONOTONIC，展示用 REALTIME
- 睡眠至少这么久，不是恰好这么久
- EINTR 后要决定重试还是退出
- 系统挂起/恢复会影响 BOOTTIME/REALTIME

## 验证

用 `clock_gettime` 测一段循环耗时；把系统时间改掉（测试机）观察 REALTIME 与 MONOTONIC 差异。
