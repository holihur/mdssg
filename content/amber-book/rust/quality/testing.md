---
title: 质量 02｜测试进阶
date: 2026-12-10
tags: [rust, 琥珀书, ai]
description: 属性测试、fuzz、变异、快照、并发与 Miri：把“我测了”变成“我证明了”。
---

> **本章产出**：能选择合适的测试工具，知道单元测试证明不了什么，以及如何让 AI 生成的测试真的有效。

普通单元测试只能证明“这些例子过了”。属性测试、fuzz 和变异测试，才是从“举例”走向“探索”的工具。

```mermaid
flowchart LR
  A[规格] --> B[例子测试]
  A --> C[属性测试]
  A --> D[Fuzz]
  B --> E[回归]
  C --> E
  D --> E
  E --> F[变异测试]
  F --> G[测试是否真的有效]
```

## 属性测试

属性测试描述“对所有合法输入都应成立的性质”，而不是列例子。

```rust
use proptest::prelude::*;

fn encode(input: &[u8]) -> String {
    input.iter().map(|b| format!("{b:02x}")).collect()
}

fn decode(input: &str) -> Option<Vec<u8>> {
    if input.len() % 2 != 0 {
        return None;
    }
    (0..input.len())
        .step_by(2)
        .map(|i| u8::from_str_radix(&input[i..i + 2], 16).ok())
        .collect()
}

proptest! {
    #[test]
    fn roundtrip(bytes in prop::collection::vec(any::<u8>(), 0..256)) {
        let encoded = encode(&bytes);
        assert_eq!(decode(&encoded), Some(bytes));
    }

    #[test]
    fn decode_rejects_odd_length(s in "[0-9a-f]{1,255}") {
        prop_assume!(s.len() % 2 == 1);
        assert_eq!(decode(&s), None);
    }
}
```

属性测试适合：

- 编解码往返
- 排序的幂等/稳定性
- 解析器：合法输入不 panic，非法输入返回错误
- 数据结构的插入/删除不变量
- 序列化/反序列化

难点是**找到好性质**。好性质通常来自规格，而不是实现。

## Fuzz

Fuzz 用随机/变异输入找崩溃和未定义行为：

```rust
// fuzz/fuzz_targets/parse.rs
#![no_main]
use libfuzzer_sys::fuzz_target;

fuzz_target!(|data: &[u8]| {
    if let Ok(text) = std::str::from_utf8(data) {
        let _ = my_crate::parse(text);
    }
});
```

```bash
cargo install cargo-fuzz
cargo fuzz init
cargo fuzz run parse
```

Fuzz 的目标是“不 panic、不 UB、不超时、不 OOM”。解析器、协议、压缩、序列化都适合。

## 变异测试

变异测试会故意改坏代码（`+`→`-`、`==`→`!=`、删除一行），看测试是否能发现。

```bash
cargo install cargo-mutants
cargo mutants
```

如果变异后测试仍然全绿，说明测试没有真正约束行为。它比覆盖率更能说明“测试有没有用”。

## 快照测试

快照测试适合输出稳定的场景：

```rust
#[test]
fn renders_help() {
    let output = render_help();
    insta::assert_snapshot!(output);
}
```

- 适合 CLI 输出、格式化、错误消息、HTML/JSON
- 快照要 review，不要无脑 `accept`
- 动态字段（时间、路径、ID）要先归一化
- 快照失败时先判断是行为变了还是噪声

## 并发测试

并发 bug 很难靠普通测试撞到。手段：

- `loom`：模型化并发交错
- 压力测试：多线程 + 重复
- 确定性调度：channel/barrier 控制顺序
- `Miri`：检测数据竞争和 UB（有限）
- `ThreadSanitizer`（nightly/平台支持）

```rust
#[test]
fn concurrent_increment() {
    let counter = std::sync::Arc::new(std::sync::atomic::AtomicUsize::new(0));
    let mut handles = Vec::new();
    for _ in 0..8 {
        let counter = std::sync::Arc::clone(&counter);
        handles.push(std::thread::spawn(move || {
            for _ in 0..1000 {
                counter.fetch_add(1, std::sync::atomic::Ordering::SeqCst);
            }
        }));
    }
    for handle in handles {
        handle.join().unwrap();
    }
    assert_eq!(counter.load(std::sync::atomic::Ordering::SeqCst), 8000);
}
```

压力测试能提高撞到 bug 的概率，但不能证明没有 bug。需要模型检查或更严格的设计。

## Miri

```bash
rustup component add miri
cargo +nightly miri test
```

Miri 能发现：

- 悬垂/越界指针
- 未初始化读取
- 别名违规
- 部分 FFI 问题

Miri 慢，应优先跑 unsafe 相关测试和小规模属性测试。

## AI 生成的测试

AI 很擅长写“看起来完整”的测试，但常见问题：

- 根据实现反推测试，实现错测试也错
- 只测 happy path
- 断言太弱（只 `is_ok()`）
- 用 `unwrap` 掩盖错误
- 快照直接接受，不 review
- 测试依赖时间/顺序，随机失败

使用 AI 测试的正确姿势：

1. 给它规格，不给实现
2. 要求失败用例和边界
3. 要求断言具体值/错误类型
4. 自己运行并故意改坏实现，看测试是否失败
5. 用变异测试抽查

## 测试策略表

| 风险 | 工具 |
| --- | --- |
| 纯逻辑错误 | 单元 + 属性 |
| 解析/协议崩溃 | fuzz |
| 并发交错 | loom/压力/Miri |
| 输出格式回归 | 快照 |
| 测试本身无效 | 变异 |
| unsafe/UB | Miri |
| 性能回归 | 基准 |

## 工程笔记

- 先写例子测试，再找属性
- 属性来自规格，不来自实现
- Fuzz 至少跑几分钟，不要只跑一秒
- 快照要 review，不要批量 accept
- 测试失败先复现，再改

## 验证

1. 给项目的 JSON/表达式解析器写 3 条属性测试。
2. 为解析器建 fuzz target，跑 10 分钟。
3. 用 `cargo-mutants` 找出一个“测试没杀死”的变异。
4. 用 `loom` 或压力测试验证一个并发队列。

下一章：[审查与设计](/posts/amber-book/rust/quality/review/)。
