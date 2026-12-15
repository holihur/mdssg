---
title: 01 构建系统、测试与 CI
date: 2026-12-15
tags: [操作系统, 内核, 琥珀书]
description: Make/CMake、交叉编译、链接脚本、QEMU 自动测试、日志与 CI 门禁。
---

- 目录：`arch/riscv/`、`kernel/`、`drivers/`、`user/`、`tools/`；每个模块独立构建，链接脚本统一。
- 编译选项：`-ffreestanding -nostdlib -mcmodel=medany -march=rv64gc -mabi=lp64`；实现 `memcpy/memset`；警告/`-Werror`。
- 自动测试：QEMU `-nographic` 运行测试内核/用户程序，检查串口输出/退出码；超时保护。
- 日志/断言：统一 `kprintf/panic`，测试用例输出明确 PASS/FAIL；失败保留日志/寄存器。
- CI：编译、跑 QEMU 测试、静态检查、生成镜像；每次提交可复现。

下一章：[02 调试：QEMU/GDB/panic](/posts/amber-book/os/engineering/debugging/)。
