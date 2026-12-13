---
title: 项目 02｜追加式键值存储
date: 2026-12-10
tags: [rust, 琥珀书]
description: 用追加日志、内存索引、恢复和压缩，写一个能重开的键值存储。
---

> **本章产出**：一个能写入、读取、删除、重启恢复和压缩的 `kvlog`，理解崩溃一致性到底在保证什么。

数据库听起来很远，但最小内核很近：**日志 + 索引**。这一章不写 B 树，只写一个追加式存储，把“数据怎么落盘、怎么恢复”讲清楚。

```mermaid
flowchart LR
  W[put / del] --> L[追加日志]
  L --> S[fsync]
  S --> I[内存索引]
  I --> G[get]
  L --> R[重启回放]
  R --> I
```

## 数据格式

```text
PUT name alice\n
PUT age 18\n
DEL age\n
```

规则：

- 每行一条记录，以 `\n` 结束
- `PUT key value`，value 可以包含空格（取第一个空格后的全部）
- `DEL key`
- 启动时顺序回放，后写覆盖先写
- 没有换行结尾的半行视为崩溃残留，忽略

这就是一个极简 WAL（write-ahead log）：先写日志，再更新内存。

## 核心结构

```rust
use std::collections::HashMap;
use std::fs::{File, OpenOptions};
use std::io::{BufRead, BufReader, Write};
use std::path::{Path, PathBuf};

struct Store {
    path: PathBuf,
    file: File,
    index: HashMap<String, String>,
}
```

- `file` 以追加模式打开
- `index` 是内存中的最新值
- `path` 用于压缩时创建临时文件

## 打开与回放

```rust
impl Store {
    fn open(path: impl AsRef<Path>) -> std::io::Result<Self> {
        let path = path.as_ref().to_path_buf();
        let file = OpenOptions::new()
            .create(true)
            .read(true)
            .append(true)
            .open(&path)?;

        let mut index = HashMap::new();
        let reader = BufReader::new(File::open(&path)?);
        for line in reader.lines() {
            let Ok(line) = line else { break };
            if let Some((key, value)) = parse_put(&line) {
                index.insert(key.to_string(), value.to_string());
            } else if let Some(key) = parse_del(&line) {
                index.remove(key);
            }
        }

        Ok(Self { path, file, index })
    }
}
```

`lines()` 对最后一行没有换行也会返回，所以只用 `lines()` 无法判断半行。生产版应该按字节读、只接受以 `\n` 结尾的完整记录。

## 写入与读取

```rust
fn parse_put(line: &str) -> Option<(&str, &str)> {
    let rest = line.strip_prefix("PUT ")?;
    rest.split_once(' ')
}

fn parse_del(line: &str) -> Option<&str> {
    line.strip_prefix("DEL ")
}

impl Store {
    fn put(&mut self, key: &str, value: &str) -> std::io::Result<()> {
        writeln!(self.file, "PUT {key} {value}")?;
        self.file.sync_data()?;
        self.index.insert(key.to_string(), value.to_string());
        Ok(())
    }

    fn del(&mut self, key: &str) -> std::io::Result<()> {
        writeln!(self.file, "DEL {key}")?;
        self.file.sync_data()?;
        self.index.remove(key);
        Ok(())
    }

    fn get(&self, key: &str) -> Option<&str> {
        self.index.get(key).map(String::as_str)
    }
}
```

关键顺序：

1. 先写日志
2. `sync_data` 落盘
3. 再更新内存

如果先更新内存再落盘，崩溃后会丢失已报告成功的写入。`sync_data` 比 `sync_all` 轻，通常足够；是否每次写都 fsync 是性能和持久性的取舍。

## 压缩

日志会无限增长，删除和覆盖都只是追加。压缩把当前索引写成一个新文件：

```rust
impl Store {
    fn compact(&mut self) -> std::io::Result<()> {
        let tmp = self.path.with_extension("compact");
        {
            let mut out = File::create(&tmp)?;
            for (key, value) in &self.index {
                writeln!(out, "PUT {key} {value}")?;
            }
            out.sync_all()?;
        }
        std::fs::rename(&tmp, &self.path)?;
        self.file = OpenOptions::new().append(true).open(&self.path)?;
        Ok(())
    }
}
```

注意：

- 写到临时文件，`sync_all`，再 `rename`；rename 在同一文件系统上通常是原子的
- rename 后重新打开追加句柄
- 压缩期间不能有并发写入；需要锁或单线程
- 压缩失败时保留旧文件，不要先删

## 错误类型

```rust
use std::fmt;

#[derive(Debug)]
enum StoreError {
    Io(std::io::Error),
    Corrupt { line: usize, reason: &'static str },
}

impl fmt::Display for StoreError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            StoreError::Io(err) => write!(f, "io: {err}"),
            StoreError::Corrupt { line, reason } => {
                write!(f, "第 {line} 行损坏：{reason}")
            }
        }
    }
}

impl std::error::Error for StoreError {}

impl From<std::io::Error> for StoreError {
    fn from(value: std::io::Error) -> Self {
        StoreError::Io(value)
    }
}
```

真实存储要区分“可恢复的尾部损坏”和“中间损坏”：尾部半行可以截断，中间损坏应该拒绝启动。

## 测试

```rust
#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn reopens_and_sees_writes() {
        let dir = std::env::temp_dir().join(format!("kvlog-{}", std::process::id()));
        let path = dir.join("data.log");
        std::fs::create_dir_all(&dir).unwrap();

        {
            let mut store = Store::open(&path).unwrap();
            store.put("name", "alice").unwrap();
            store.del("name").unwrap();
            store.put("age", "18").unwrap();
        }

        let store = Store::open(&path).unwrap();
        assert_eq!(store.get("name"), None);
        assert_eq!(store.get("age"), Some("18"));
    }

    #[test]
    fn compact_keeps_latest() {
        let dir = std::env::temp_dir().join(format!("kvlog-c-{}", std::process::id()));
        std::fs::create_dir_all(&dir).unwrap();
        let path = dir.join("data.log");
        let mut store = Store::open(&path).unwrap();
        store.put("k", "1").unwrap();
        store.put("k", "2").unwrap();
        store.del("gone").unwrap();
        store.compact().unwrap();
        drop(store);

        let store = Store::open(&path).unwrap();
        assert_eq!(store.get("k"), Some("2"));
        assert_eq!(store.get("gone"), None);
    }
}
```

测试要覆盖：重开、覆盖、删除、压缩后重开、截断半行、空文件。

## 还能往哪走

- 增加 `flush` 策略：批量提交、组提交
- 增加 CRC 校验，识别损坏
- 索引落盘，避免全量回放
- 分页/分段，支持并发读写
- 快照 + 增量日志
- 用 `memmap` 或 `io_uring` 优化 I/O

## 工程笔记

- 先定义磁盘格式，再写代码；格式是长期契约
- 任何“可能崩溃”的位置都要问：重启后看到什么？
- 写日志、fsync、更新内存的顺序不能反
- 压缩必须是原子替换，失败不能破坏旧数据
- 先写测试复现崩溃场景，再优化

## 验证

1. 记录增加 CRC，启动时校验并报告损坏行。
2. 实现尾部半行截断，中间损坏拒绝启动。
3. 增加 `flush` 批量写，比较吞吐和持久性。
4. 给 `Store` 加并发读写（提示：`Arc<RwLock<...>>` 或单写多读设计）。

下一章：[项目 03：迷你表达式语言](/posts/amber-book/rust/projects/language/)。
