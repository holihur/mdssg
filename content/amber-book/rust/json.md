---
title: 11｜综合项目：手写 JSON 解析器
date: 2026-12-10
tags: [rust, 琥珀书]
description: 从零写一个 JSON 解析器：词法、递归下降、错误和测试全部自己来。
---

> **本章产出**：从零写一个 JSON 解析器：词法、递归下降、错误和测试全部自己来。

这一章把前面的类型、枚举、错误处理、迭代器和测试串起来：写一个不依赖第三方 crate 的 JSON 解析器。目标不是替代 `serde_json`，而是亲手完成一次“从字符串到数据结构”的闭环。

解析器的整体结构：

```mermaid
flowchart LR
  I[输入字符串] --> P[Parser 字符游标]
  P --> V[value]
  V --> A[array / object]
  V --> S[string / number / literal]
  A --> J[Json 枚举]
  S --> J
  J --> T[测试与错误]
```

## 目标与边界

支持：

- `null`、`true`、`false`
- 数字（整数、小数、指数）
- 字符串与常见转义，包括 `\uXXXX` 和代理对
- 数组、对象，允许嵌套
- 空白字符

暂不追求：

- 数字精度的完美保留（先解析成 `f64`）
- 重复键的检测策略
- 流式解析和超大数据
- 错误行列号（练习里再加）

## 数据模型

```rust
#[derive(Debug, Clone, PartialEq)]
enum Json {
    Null,
    Bool(bool),
    Number(f64),
    String(String),
    Array(Vec<Json>),
    Object(Vec<(String, Json)>),
}
```

对象用 `Vec<(String, Json)>` 而不是 `HashMap`，可以保留键的顺序，也方便后面比较和输出。`get` 方法做线性查找，先保证正确，再考虑性能。

## 解析器结构

递归下降解析器的核心是一个字符游标：

```rust
struct Parser {
    chars: Vec<char>,
    pos: usize,
}
```

- `peek()` 看当前字符，不移动
- `bump()` 取当前字符并前进
- `skip_ws()` 跳过空白
- `value()` 根据首字符分派到数组、对象、字符串、数字或字面量
- 数组和对象递归调用 `value()`

把输入转成 `Vec<char>` 是为了按 Unicode 字符处理，避免字节切片切坏中文。代价是额外分配；生产级解析器通常直接在 `&[u8]` 上工作。

## 完整实现

```rust
use std::fmt;

#[derive(Debug, Clone, PartialEq)]
enum Json {
    Null,
    Bool(bool),
    Number(f64),
    String(String),
    Array(Vec<Json>),
    Object(Vec<(String, Json)>),
}

impl Json {
    fn get(&self, key: &str) -> Option<&Json> {
        match self {
            Json::Object(entries) => entries.iter().find(|(k, _)| k == key).map(|(_, v)| v),
            _ => None,
        }
    }
}

#[derive(Debug, Clone, PartialEq)]
enum JsonError {
    UnexpectedEnd,
    Unexpected(char),
    Expected(&'static str),
    InvalidNumber(String),
    InvalidEscape,
    ControlCharacter,
    TrailingData,
}

impl fmt::Display for JsonError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            JsonError::UnexpectedEnd => write!(f, "输入意外结束"),
            JsonError::Unexpected(c) => write!(f, "意外的字符：{c}"),
            JsonError::Expected(what) => write!(f, "期望 {what}"),
            JsonError::InvalidNumber(raw) => write!(f, "非法数字：{raw}"),
            JsonError::InvalidEscape => write!(f, "非法转义"),
            JsonError::ControlCharacter => write!(f, "字符串包含控制字符"),
            JsonError::TrailingData => write!(f, "值后面还有多余内容"),
        }
    }
}

impl std::error::Error for JsonError {}

struct Parser {
    chars: Vec<char>,
    pos: usize,
}

impl Parser {
    fn new(input: &str) -> Self {
        Self { chars: input.chars().collect(), pos: 0 }
    }

    fn peek(&self) -> Option<char> {
        self.chars.get(self.pos).copied()
    }

    fn bump(&mut self) -> Option<char> {
        let c = self.peek()?;
        self.pos += 1;
        Some(c)
    }

    fn skip_ws(&mut self) {
        while matches!(self.peek(), Some(' ' | '\n' | '\r' | '\t')) {
            self.pos += 1;
        }
    }

    fn expect(&mut self, expected: char) -> Result<(), JsonError> {
        match self.bump() {
            Some(c) if c == expected => Ok(()),
            Some(_) => Err(JsonError::Expected("指定字符")),
            None => Err(JsonError::UnexpectedEnd),
        }
    }

    fn parse(mut self) -> Result<Json, JsonError> {
        let value = self.value()?;
        self.skip_ws();
        if self.peek().is_some() {
            return Err(JsonError::TrailingData);
        }
        Ok(value)
    }

    fn value(&mut self) -> Result<Json, JsonError> {
        self.skip_ws();
        match self.peek().ok_or(JsonError::UnexpectedEnd)? {
            'n' => { self.keyword("null")?; Ok(Json::Null) }
            't' => { self.keyword("true")?; Ok(Json::Bool(true)) }
            'f' => { self.keyword("false")?; Ok(Json::Bool(false)) }
            '"' => Ok(Json::String(self.string()?)),
            '[' => self.array(),
            '{' => self.object(),
            '-' | '0'..='9' => self.number(),
            c => Err(JsonError::Unexpected(c)),
        }
    }

    fn keyword(&mut self, word: &str) -> Result<(), JsonError> {
        for expected in word.chars() {
            if self.bump() != Some(expected) {
                return Err(JsonError::Expected("关键字"));
            }
        }
        Ok(())
    }

    fn string(&mut self) -> Result<String, JsonError> {
        self.expect('"')?;
        let mut out = String::new();
        loop {
            match self.bump().ok_or(JsonError::UnexpectedEnd)? {
                '"' => return Ok(out),
                '\\' => {
                    let escaped = self.bump().ok_or(JsonError::UnexpectedEnd)?;
                    match escaped {
                        '"' => out.push('"'),
                        '\\' => out.push('\\'),
                        '/' => out.push('/'),
                        'b' => out.push('\u{8}'),
                        'f' => out.push('\u{c}'),
                        'n' => out.push('\n'),
                        'r' => out.push('\r'),
                        't' => out.push('\t'),
                        'u' => {
                            let mut code = self.hex4()?;
                            if (0xD800..=0xDBFF).contains(&code) {
                                if self.bump() != Some('\\') || self.bump() != Some('u') {
                                    return Err(JsonError::InvalidEscape);
                                }
                                let low = self.hex4()?;
                                if !(0xDC00..=0xDFFF).contains(&low) {
                                    return Err(JsonError::InvalidEscape);
                                }
                                code = 0x10000 + ((code - 0xD800) << 10) + (low - 0xDC00);
                            }
                            out.push(char::from_u32(code).ok_or(JsonError::InvalidEscape)?);
                        }
                        _ => return Err(JsonError::InvalidEscape),
                    }
                }
                c if c < ' ' => return Err(JsonError::ControlCharacter),
                c => out.push(c),
            }
        }
    }

    fn hex4(&mut self) -> Result<u32, JsonError> {
        let mut value = 0u32;
        for _ in 0..4 {
            let c = self.bump().ok_or(JsonError::UnexpectedEnd)?;
            let digit = c.to_digit(16).ok_or(JsonError::InvalidEscape)?;
            value = value * 16 + digit;
        }
        Ok(value)
    }

    fn number(&mut self) -> Result<Json, JsonError> {
        let start = self.pos;
        if self.peek() == Some('-') {
            self.bump();
        }
        let digits = self.pos;
        while matches!(self.peek(), Some('0'..='9')) {
            self.bump();
        }
        if self.pos == digits {
            return Err(JsonError::InvalidNumber(self.slice(start)));
        }
        if self.peek() == Some('.') {
            self.bump();
            let digits = self.pos;
            while matches!(self.peek(), Some('0'..='9')) {
                self.bump();
            }
            if self.pos == digits {
                return Err(JsonError::InvalidNumber(self.slice(start)));
            }
        }
        if matches!(self.peek(), Some('e' | 'E')) {
            self.bump();
            if matches!(self.peek(), Some('+' | '-')) {
                self.bump();
            }
            let digits = self.pos;
            while matches!(self.peek(), Some('0'..='9')) {
                self.bump();
            }
            if self.pos == digits {
                return Err(JsonError::InvalidNumber(self.slice(start)));
            }
        }
        let raw = self.slice(start);
        raw.parse::<f64>()
            .map(Json::Number)
            .map_err(|_| JsonError::InvalidNumber(raw))
    }

    fn slice(&self, start: usize) -> String {
        self.chars[start..self.pos].iter().collect()
    }

    fn array(&mut self) -> Result<Json, JsonError> {
        self.expect('[')?;
        self.skip_ws();
        let mut out = Vec::new();
        if self.peek() == Some(']') {
            self.bump();
            return Ok(Json::Array(out));
        }
        loop {
            out.push(self.value()?);
            self.skip_ws();
            match self.bump() {
                Some(',') => self.skip_ws(),
                Some(']') => return Ok(Json::Array(out)),
                Some(_) => return Err(JsonError::Expected("',' 或 ']'")),
                None => return Err(JsonError::UnexpectedEnd),
            }
        }
    }

    fn object(&mut self) -> Result<Json, JsonError> {
        self.expect('{')?;
        self.skip_ws();
        let mut out = Vec::new();
        if self.peek() == Some('}') {
            self.bump();
            return Ok(Json::Object(out));
        }
        loop {
            self.skip_ws();
            if self.peek() != Some('"') {
                return Err(JsonError::Expected("对象键"));
            }
            let key = self.string()?;
            self.skip_ws();
            self.expect(':')?;
            let value = self.value()?;
            out.push((key, value));
            self.skip_ws();
            match self.bump() {
                Some(',') => self.skip_ws(),
                Some('}') => return Ok(Json::Object(out)),
                Some(_) => return Err(JsonError::Expected("',' 或 '}'")),
                None => return Err(JsonError::UnexpectedEnd),
            }
        }
    }
}

fn main() {
    let input = r#"{"name":"mdssg","version":1,"tags":["rust","json"],"ok":true}"#;
    let value = Parser::new(input).parse().expect("合法 JSON");
    println!("{value:?}");
    println!("name={:?}", value.get("name"));
}
```

## 测试

```rust
#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn parses_nested() {
        let value = Parser::new(r#"{"a":[1,true,null,"x"]}"#).parse().unwrap();
        assert_eq!(
            value.get("a"),
            Some(&Json::Array(vec![
                Json::Number(1.0),
                Json::Bool(true),
                Json::Null,
                Json::String("x".into()),
            ]))
        );
    }

    #[test]
    fn parses_escapes() {
        let value = Parser::new(r#""a\n\u4f60\u597d""#).parse().unwrap();
        assert_eq!(value, Json::String("a\n你好".into()));
    }

    #[test]
    fn rejects_trailing_data() {
        assert_eq!(Parser::new("1 2").parse(), Err(JsonError::TrailingData));
    }

    #[test]
    fn rejects_bad_number() {
        assert!(matches!(
            Parser::new("1.").parse(),
            Err(JsonError::InvalidNumber(_))
        ));
    }
}
```

运行：

```bash
cargo test
```

## 下一步扩展

1. **错误位置**：在 `JsonError` 中加入 `position`，或让解析器记录行号和列号。
2. **更严格的数字语法**：拒绝前导零、`+1`、`1e` 等。
3. **重复键策略**：覆盖、保留第一个或报错，并写测试。
4. **从文件读取**：`std::fs::read_to_string` + 命令行参数。
5. **格式化输出**：实现 `Json::to_string_pretty()`，练习递归和缩进。
6. **性能**：把 `Vec<char>` 改成 `&[u8]`，减少分配，再用基准测试验证。
7. **流式解析**：从 `Read` 逐块读取，适合大文件。

## 工程笔记

- 解析器先写“能正确拒绝坏输入”，再追求性能
- 每个递归函数都要有明确的结束条件
- 错误类型用枚举，不要到处返回字符串
- 测试覆盖正常嵌套、转义、空数组/对象、尾随内容、非法数字
- 手写解析器最大的收获不是 JSON，而是“如何把规范拆成状态机”

下一章：[精通路线](/posts/amber-book/rust/mastery/)。
