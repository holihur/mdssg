---
title: 质量 01｜规格与验收
date: 2026-12-10
tags: [rust, 琥珀书, ai]
description: 把“能跑”变成“可验收”：规格、不变量、失败路径和完成定义。
---

> **本章产出**：一份能直接变成测试的规格，以及一个不再靠“看起来没问题”的完成定义。

代码能跑，只说明它在这个输入下没崩。质量要回答的是：**在哪些输入下、满足什么不变量、失败时表现如何。**

```mermaid
flowchart TD
  A[需求] --> B[规格]
  B --> C[验收测试]
  B --> D[失败路径]
  C --> E[实现]
  D --> E
  E --> F[证据链]
```

## 规格模板

```text
功能：从一行逗号分隔的整数求和
输入：UTF-8 字符串，允许前后空格，最多 1MB
输出：i64
成功：返回所有整数之和
失败：
  - 空输入 -> Empty
  - 非整数 -> Invalid { index, value }
  - 溢出 -> Overflow
不变量：
  - 不修改输入
  - 不分配超过输入长度的临时空间（可选）
  - 错误包含出错位置
性能：
  - 1MB 输入 < 50ms（本机基准）
兼容：
  - 不引入第三方依赖
```

规格不是文档装饰。它必须能回答：

- 输入边界是什么？
- 输出/错误类型是什么？
- 哪些行为是承诺，哪些是巧合？
- 失败时调用方怎么处理？
- 什么情况算“完成”？

## 完成定义（DoD）

一个改动算完成，至少满足：

1. 规格更新（如果行为变了）
2. 成功路径测试
3. 失败路径测试
4. 边界测试
5. 文档/示例更新
6. CI 通过
7. 可观测性：错误能定位

“代码写了”不是完成，“测试全绿”也不一定是完成；完成是**证据齐全**。

## 从规格直接写测试

```rust
#[derive(Debug, PartialEq)]
enum ParseError {
    Empty,
    Invalid { index: usize, value: String },
    Overflow,
}

fn sum_csv(input: &str) -> Result<i64, ParseError> {
    let mut total: i64 = 0;
    let mut saw_value = false;

    for (index, part) in input.split(',').enumerate() {
        let part = part.trim();
        if part.is_empty() {
            continue;
        }
        saw_value = true;
        let value: i64 = part.parse().map_err(|_| ParseError::Invalid {
            index,
            value: part.to_string(),
        })?;
        total = total.checked_add(value).ok_or(ParseError::Overflow)?;
    }

    if !saw_value {
        return Err(ParseError::Empty);
    }
    Ok(total)
}
```

测试直接来自规格：

```rust
#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn sums_values() {
        assert_eq!(sum_csv("1, 2, 3"), Ok(6));
    }

    #[test]
    fn rejects_empty() {
        assert_eq!(sum_csv("  ,  "), Err(ParseError::Empty));
    }

    #[test]
    fn reports_invalid_position() {
        assert_eq!(
            sum_csv("1, x, 3"),
            Err(ParseError::Invalid {
                index: 1,
                value: "x".into()
            })
        );
    }

    #[test]
    fn detects_overflow() {
        assert_eq!(sum_csv("9223372036854775807, 1"), Err(ParseError::Overflow));
    }
}
```

注意测试命名描述行为，而不是 `test1`。失败用例和成功用例同等重要。

## 覆盖率的幻觉

覆盖率告诉你“哪些行被执行过”，不告诉你：

- 断言是否正确
- 边界是否覆盖
- 失败路径是否可达
- 并发交错是否安全
- 需求是否理解错

100% 行覆盖可以由一堆没有断言的测试达成。更有用的指标：

- 规格中的每条承诺是否有测试
- 每个错误变体是否被触发
- 每个边界是否有用例
- 变异测试的杀死率

## 测试金字塔与成本

```text
        /\
       /  \      少量端到端
      /----\
     /      \    适量集成
    /--------\
   /          \  大量单元
  /------------\
```

- **单元**：快、定位准，适合纯逻辑
- **集成**：验证模块边界、I/O、序列化
- **端到端**：验证真实路径，但慢、脆、难定位

不要把所有东西都推到端到端；也不要用单元测试假装验证了集成。

## 确定性

质量差的测试通常不是“没写”，而是“会随机失败”：

- 依赖当前时间
- 依赖文件系统顺序
- 依赖 HashMap 迭代顺序
- 依赖网络/端口
- 并发测试没有同步点

修复方式：

- 时间、随机数、ID 生成器注入
- 排序后再断言
- 用临时目录和随机端口
- 用 barrier/channel 控制并发时序
- 避免 `sleep` 作为同步手段

## 可观测性也是验收

一个功能完成时，应该能回答：

- 失败时日志里有什么？
- 错误是否包含输入、位置、上下文？
- 有没有指标能看出失败率？
- 用户能否提供可复现信息？

如果线上出问题只能靠“再试一次”，说明验收没做完。

## AI 时代的规格

AI 很擅长把模糊需求写成“看起来合理”的实现。规格是你对抗这种合理性的武器：

- 先写规格，再让 AI 实现
- 让 AI 根据规格生成测试，而不是根据实现生成测试
- 把规格作为 review 的检查表
- 规格变了，测试和文档一起变

提示词示例：

```text
请根据下面的规格实现 sum_csv，不要修改规格。
输出必须包含：成功/失败/边界测试，错误类型可 match。
不要用 unwrap 处理用户输入。
```

## 工程笔记

- 规格里写“不做什么”和“失败时做什么”
- 每个错误变体都要有测试
- 测试断言错误类型，不要只断言 `is_err()`
- 覆盖率是线索，不是目标
- 先消除不确定性，再谈覆盖率

## 验证

1. 给你项目的 CLI 写一份规格，列出 10 条验收标准。
2. 把 `sum_csv` 的测试改成表驱动，覆盖空、非法、溢出、负数、空格。
3. 找出一个依赖 `HashMap` 顺序的测试，改成确定性断言。
4. 让 AI 只根据规格写测试，再对比它是否偷偷根据实现写。

下一章：[测试进阶](/posts/amber-book/rust/quality/testing/)。
