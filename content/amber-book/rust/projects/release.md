---
title: 项目 05｜发布与维护
date: 2026-12-10
tags: [rust, 琥珀书]
description: 把作品变成可维护的产品：CI、MSRV、semver、安全审计、观测和发布流程。
---

> **本章产出**：一套能重复执行的发布清单，让作品不只“在我机器上能跑”。

写出来只是开始。发布意味着：别人能装、能升级、出问题能定位、你能回滚。

```mermaid
flowchart LR
  A[代码] --> B[fmt / clippy / test]
  B --> C[文档 / 示例]
  C --> D[semver / 安全]
  D --> E[构建 / 打包]
  E --> F[发布 / 观测]
  F --> G[回滚预案]
```

## CI 最小闭环

```yaml
name: ci
on: [push, pull_request]

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: dtolnay/rust-toolchain@stable
        with:
          components: rustfmt, clippy
      - run: cargo fmt --check
      - run: cargo clippy --all-targets -- -D warnings
      - run: cargo test --all-features
      - run: cargo doc --no-deps
```

矩阵可以覆盖不同平台和 MSRV：

```yaml
strategy:
  matrix:
    os: [ubuntu-latest, macos-latest, windows-latest]
    rust: [stable, "1.75.0"]
```

MSRV（最低支持 Rust 版本）要写进 README 和 `Cargo.toml`，并在 CI 里实际构建，而不是只写在文档里。

## 发布前检查

```bash
cargo fmt --check
cargo clippy --all-targets --all-features -- -D warnings
cargo test --all-features
cargo doc --no-deps
cargo package --list
cargo publish --dry-run
cargo audit
cargo deny check
cargo semver-checks
```

每一项都在回答一个问题：

| 命令 | 回答什么 |
| --- | --- |
| `fmt` / `clippy` | 代码是否符合团队标准 |
| `test` | 行为是否仍然正确 |
| `doc` | 文档和示例是否能构建 |
| `package` | 发布包是否包含该包含的文件 |
| `audit` / `deny` | 依赖是否有已知漏洞/许可证问题 |
| `semver-checks` | 是否无意中破坏了下游 API |

## semver 实践

- 枚举加变体、结构体加公共字段、trait 加必需方法，都是 breaking
- 用 `#[non_exhaustive]` 预留扩展
- 错误类型用私有字段或 `non_exhaustive`
- 给 trait 新方法提供默认实现
- 发布前跑 `cargo semver-checks`
- CHANGELOG 写“对调用方有什么影响”，而不只是“改了什么”

## 依赖与安全

```bash
cargo tree -d       # 重复依赖
cargo tree --duplicates
cargo audit
cargo deny check licenses
```

依赖策略：

- 能标准库解决就不引入
- 引入前看维护状态、许可证、MSRV、依赖树
- 固定 `Cargo.lock`（二进制项目提交，库项目按惯例不提交）
- 定期更新，但不要在生产发布前夜大升级
- 对 `unsafe` 依赖保持更高警惕

## 观测与可诊断性

一个可维护的项目，出问题时能回答：

- 哪个版本、哪个平台、哪个输入失败？
- 错误发生在哪个阶段？
- 有没有结构化日志/指标/追踪？
- 用户能否提供最小复现？

最小做法：

- 错误信息包含上下文（文件、键、参数、版本）
- 二进制支持 `--version` 和 `--help`
- 关键路径记录耗时和失败原因
- 库使用 `tracing` 时，不在库内初始化全局 subscriber

## 发布与回滚

1. 打 tag，版本号与 CHANGELOG 一致
2. 构建产物（二进制、crate、容器）
3. 在干净环境安装/运行
4. 发布，观察错误率和延迟
5. 准备回滚：上一个版本、数据库兼容、配置回退

回滚不是“再发一版”。要提前确认：

- 数据格式是否向后兼容
- API 是否 additive
- 配置是否可回退
- 旧版本能否读取新数据

## 项目的最终验收

```text
[ ] README 能在干净环境复现
[ ] 有 --help / --version
[ ] 错误信息可定位
[ ] 单元 + 集成 + 失败测试
[ ] CI 覆盖 fmt / clippy / test / doc
[ ] MSRV 有测试
[ ] semver 检查通过
[ ] 依赖审计通过
[ ] 有 CHANGELOG
[ ] 有回滚方案
```

## 工程笔记

- 发布是一个流程，不是一次命令
- 文档里的命令必须能在干净机器跑通
- 错误信息是产品的一部分
- 依赖越少，供应链越短
- 先想怎么回滚，再想怎么发布

## 验证

1. 为你的 CLI 配一条 CI，覆盖 Linux/macOS/Windows。
2. 用 `cargo semver-checks` 检查一次改动，修复一个 breaking。
3. 给项目加结构化错误和 `--version`。
4. 写一份发布/回滚 runbook，让另一个人能照着执行。

---

项目到这里结束。你手上应该有四个能演示的项目，以及一套能重复的发布流程。

但“能发布”不等于“守得住”。下一卷进入质量：[质量：守锋｜质量与 AI 时代的交付](/posts/amber-book/rust/quality/)。
