---
title: 05 路线：网络、图形、容器与虚拟化
date: 2026-12-15
tags: [操作系统, 内核, 琥珀书]
description: 后续扩展方向：网络栈、图形/输入、容器/命名空间、虚拟化、实时/多核与 POSIX。
---

- **网络**：virtio-net + 以太网/ARP/IP/UDP/TCP 最小栈；socket 抽象、阻塞/非阻塞、中断/轮询。
- **图形/输入**：framebuffer/显示驱动、键盘/鼠标、窗口/合成（或 QEMU 图形设备）；先做文本/简单图形。
- **容器/隔离**：命名空间、cgroup 思想、权限/资源限制；对照 Linux namespace/容器原理。
- **虚拟化**：RISC-V H 扩展/模拟 MMIO、vCPU/VM 退出；先理解 trap/页表再进入。
- **实时/多核**：优先级/截止时间、锁/优先级继承、per-CPU、IPI/TLB shootdown。
- **POSIX/生态**：更多系统调用、libc/动态链接、文件系统/网络协议；保持可测试/可回滚。

参考卷：[CSR、寄存器与 SBI 速查](/posts/amber-book/os/reference/csr-sbi/)。
