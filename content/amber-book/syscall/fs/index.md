---
title: 03 文件系统与元数据
date: 2026-12-13
tags: [linux, syscall, 琥珀书]
description: statx、access、mkdirat、unlinkat、renameat2、linkat、getcwd 的边界。
---

> **问题**　`access` 检查通过，`open` 为什么还会失败？

## statx / newfstatat

| 项 | 说明 |
| --- | --- |
| 作用 | 获取文件元数据（类型、权限、大小、时间、inode） |
| 能 | `statx` 支持更多字段/时间精度/挂载 ID |
| 不能 | 不保证随后文件不变；不替代打开后的 fstat |
| 适合 | 列目录、检查类型、获取大小 |
| 不适合 | 用 stat 结果做安全决策（TOCTOU） |
| 替代 | `fstat`（已打开 fd 更稳） |

## access / faccessat2

| 项 | 说明 |
| --- | --- |
| 作用 | 检查真实/有效 uid 对文件的访问权限 |
| 能 | 检查 R/W/X/F 是否存在 |
| 不能 | 不保证后续 open 成功（TOCTOU）；受 ACL/挂载影响 |
| 适合 | 提示性检查、脚本 |
| 不适合 | 安全边界 |
| 替代 | 直接 open，按错误处理 |

## mkdirat / unlinkat

| 项 | 说明 |
| --- | --- |
| 作用 | 创建/删除目录项 |
| 能 | 基于目录 fd 操作；`unlinkat` 可删文件/空目录 |
| 不能 | 不递归删除；不保证跨文件系统原子；删除打开文件仍占空间 |
| 适合 | 安全路径操作、临时文件 |
| 不适合 | 用 `system("rm -rf")` |
| 替代 | `rename` 到临时名再删、`openat` 族 |

## renameat2

| 项 | 说明 |
| --- | --- |
| 作用 | 原子重命名，支持 flags |
| 能 | `RENAME_NOREPLACE`、`RENAME_EXCHANGE`、`RENAME_WHITEOUT` |
| 不能 | 跨文件系统通常失败；不保证目录 fsync 后持久 |
| 适合 | 原子发布、配置切换 |
| 不适合 | 跨设备移动 |
| 替代 | 复制+删除（非原子）、对象存储 API |

## linkat / symlinkat / readlinkat

| 项 | 说明 |
| --- | --- |
| 作用 | 创建硬链接/符号链接、读链接目标 |
| 能 | 硬链接共享 inode；符号链接可跨文件系统 |
| 不能 | 硬链接不能指向目录（普通用户）；符号链接可能悬垂 |
| 适合 | 版本目录、兼容路径 |
| 不适合 | 把符号链接当安全边界 |
| 替代 | bind mount、复制 |

## chdir / fchdir / getcwd

| 项 | 说明 |
| --- | --- |
| 作用 | 改变/获取当前工作目录 |
| 能 | 影响相对路径解析 |
| 不能 | 进程级全局状态；多线程下危险；不改变其他进程 |
| 适合 | CLI、短生命周期进程 |
| 不适合 | 多线程服务 |
| 替代 | 绝对路径、`openat` 目录 fd |

## truncate / ftruncate

| 项 | 说明 |
| --- | --- |
| 作用 | 改变文件大小 |
| 能 | 扩展产生空洞；截断丢数据 |
| 不能 | 不保证空间立即分配；不适用于所有文件类型 |
| 适合 | 日志截断、预分配 |
| 不适合 | 并发写同一文件无协调 |
| 替代 | `fallocate` |

## 边界

- 元数据操作和内容操作之间有 TOCTOU 窗口
- `unlink` 打开文件不会立即释放磁盘
- 目录 rename 需要同文件系统
- 权限检查最终由内核在 open 时执行

## 验证

用 `strace -e statx,openat,renameat2` 观察编辑器保存文件；用 `stat` 对比 inode。
