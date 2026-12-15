---
title: 08 文件系统与块设备
date: 2026-12-15
tags: [操作系统, 内核, 琥珀书]
description: VFS 抽象、inode/dentry/file、ramfs 与简单块文件系统、块驱动接口。
---

> **本章产出**：建立统一文件接口，能打开/读/写/列目录；知道块设备与缓存/一致性。

## 分层

```mermaid
flowchart TD
  A["用户 open/read/write"] --> B["VFS：路径解析 / fd / file"]
  B --> C["inode：元数据 / 权限 / 数据位置"]
  C --> D["具体 FS：ramfs / 简单块 FS"]
  D --> E["块设备层：virtio-blk / 缓冲区"]
```

- **fd/file**：进程打开文件表，记录偏移/权限/引用计数；`read/write` 更新偏移。
- **inode**：文件类型/大小/权限/数据块位置；目录是“名字→inode”的映射。
- **dentry/路径解析**：从根逐步查找，处理 `.`/`..`/绝对/相对路径、权限与符号链接（可选）。
- **ramfs**：内存节点/数据块，简单快速；掉电丢失，适合作为第一版。
- **简单块 FS**：超级块 + inode 位图/数据位图 + inode 表 + 数据块；需处理崩溃一致性（日志/双写/fsck）——先理解，再简化实现。

## 块设备

块驱动提供 `read_block/write_block(blockno, buf)`；`virtio-blk` 通过 MMIO/队列/DMA 与 QEMU 交互。注意缓存一致性、DMA 内存、块大小/对齐、错误返回。文件系统要处理写失败/满盘/坏块。

下一卷：[进阶卷：设备、并发与隔离](/posts/amber-book/os/advanced/)。
