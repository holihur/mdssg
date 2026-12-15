---
title: 01 设备驱动与中断下半部
date: 2026-12-15
tags: [操作系统, 内核, 琥珀书]
description: 设备注册/字符块设备、virtio-blk、DMA、中断上半部/下半部与异步完成。
---

> **本章产出**：能把一个设备抽象成内核接口，并解释为什么中断不能做太多事。

- 设备模型：`struct device` + 操作表（open/read/write/ioctl/irq）；字符设备（串口/tty）与块设备（磁盘）。
- virtio-blk：MMIO 发现设备、配置 virtqueue（描述符/avail/used）、DMA 缓冲、通知设备；中断只收完成/唤醒等待任务。
- 上半部：清中断、记录状态、唤醒等待者；下半部：任务/软中断/工作队列处理协议/复制/文件系统。
- DMA：缓冲物理地址/对齐、缓存一致性（clean/invalidate）、错误/超时/取消；设备与内存生命周期必须同步。
- 关键：中断上下文不能睡眠；驱动接口要区分阻塞/非阻塞/异步完成，错误可返回。

下一章：[02 锁、同步与并发](/posts/amber-book/os/advanced/locks/)。
