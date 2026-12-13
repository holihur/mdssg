---
title: 项目 03｜迷你表达式语言
date: 2026-12-10
tags: [rust, 琥珀书]
description: 从词法、递归下降、AST 到求值：写一个带变量、错误定位和测试的 tiny 语言。
---

> **本章产出**：一个能解析并执行 `let x = 1 + 2 * 3; x * 2` 的迷你语言，理解解析器如何把文本变成结构。

第 11 章写了 JSON 解析器。这一章更进一步：不仅要解析，还要**求值**，并且给出可读的错误位置。

```mermaid
flowchart LR
  S[源码] --> L[Lexer]
  L --> T[Token 流]
  T --> P[Parser]
  P --> A[AST]
  A --> E[Evaluator]
  E --> R[值 / 错误]
```

## 语法

```text
program := stmt*
stmt    := "let" ident "=" expr ";" | expr ";"?
expr    := term (("+" | "-") term)*
term    := factor (("*" | "/") factor)*
factor  := number | ident | "(" expr ")"
```

示例：

```text
let x = 1 + 2 * 3;
let y = x * 2;
y - 4
```

## Token

```rust
#[derive(Debug, Clone, PartialEq)]
enum Token {
    Number(f64),
    Ident(String),
    Let,
    Eq,
    Plus,
    Minus,
    Star,
    Slash,
    LParen,
    RParen,
    Semi,
    Eof,
}

#[derive(Debug, Clone, Copy)]
struct Pos {
    line: usize,
    column: usize,
}
```

Token 带位置，错误才能指向具体行列。位置可以只存在 token 流里，不必塞进每个 AST 节点；但 AST 节点带 `Pos` 更容易报错。

## Lexer

```rust
struct Lexer {
    chars: Vec<char>,
    pos: usize,
    line: usize,
    column: usize,
}

impl Lexer {
    fn next_token(&mut self) -> Result<(Token, Pos), ParseError> {
        self.skip_ws();
        let at = Pos { line: self.line, column: self.column };
        let Some(c) = self.peek() else {
            return Ok((Token::Eof, at));
        };

        let token = match c {
            '0'..='9' => self.number()?,
            c if c.is_alphabetic() || c == '_' => self.ident(),
            '+' => { self.bump(); Token::Plus }
            '-' => { self.bump(); Token::Minus }
            '*' => { self.bump(); Token::Star }
            '/' => { self.bump(); Token::Slash }
            '(' => { self.bump(); Token::LParen }
            ')' => { self.bump(); Token::RParen }
            '=' => { self.bump(); Token::Eq }
            ';' => { self.bump(); Token::Semi }
            other => return Err(ParseError::new(at, format!("意外字符 {other}"))),
        };
        Ok((token, at))
    }
}
```

`number` 和 `ident` 负责消费连续字符；`skip_ws` 更新行列。解析器的错误质量，很大程度上取决于这里的位置维护。

## AST

```rust
#[derive(Debug)]
enum Expr {
    Number(f64),
    Var(String),
    Binary {
        op: Op,
        left: Box<Expr>,
        right: Box<Expr>,
    },
    Assign {
        name: String,
        value: Box<Expr>,
    },
}

#[derive(Debug, Clone, Copy)]
enum Op {
    Add,
    Sub,
    Mul,
    Div,
}

#[derive(Debug)]
enum Stmt {
    Let { name: String, value: Expr },
    Expr(Expr),
}
```

AST 把“文本”变成“结构”，后面的求值器不需要再关心空格、括号和优先级。

## 递归下降

```rust
struct Parser {
    tokens: Vec<(Token, Pos)>,
    pos: usize,
}

impl Parser {
    fn expr(&mut self) -> Result<Expr, ParseError> {
        let mut left = self.term()?;
        loop {
            let op = match self.peek() {
                Token::Plus => Op::Add,
                Token::Minus => Op::Sub,
                _ => return Ok(left),
            };
            self.bump();
            let right = self.term()?;
            left = Expr::Binary {
                op,
                left: Box::new(left),
                right: Box::new(right),
            };
        }
    }

    fn term(&mut self) -> Result<Expr, ParseError> {
        let mut left = self.factor()?;
        loop {
            let op = match self.peek() {
                Token::Star => Op::Mul,
                Token::Slash => Op::Div,
                _ => return Ok(left),
            };
            self.bump();
            let right = self.factor()?;
            left = Expr::Binary {
                op,
                left: Box::new(left),
                right: Box::new(right),
            };
        }
    }
}
```

`expr` 处理加减，`term` 处理乘除，优先级由函数层级保证。括号在 `factor` 里递归回 `expr`。

## 求值

```rust
use std::collections::HashMap;

fn eval(expr: &Expr, env: &mut HashMap<String, f64>) -> Result<f64, EvalError> {
    match expr {
        Expr::Number(n) => Ok(*n),
        Expr::Var(name) => env
            .get(name)
            .copied()
            .ok_or_else(|| EvalError::Undefined(name.clone())),
        Expr::Binary { op, left, right } => {
            let left = eval(left, env)?;
            let right = eval(right, env)?;
            match op {
                Op::Add => Ok(left + right),
                Op::Sub => Ok(left - right),
                Op::Mul => Ok(left * right),
                Op::Div if right == 0.0 => Err(EvalError::DivideByZero),
                Op::Div => Ok(left / right),
            }
        }
        Expr::Assign { name, value } => {
            let value = eval(value, env)?;
            env.insert(name.clone(), value);
            Ok(value)
        }
    }
}
```

求值是树上的递归。每个 `?` 都把错误继续向上传，入口统一打印。

## 错误

```rust
#[derive(Debug)]
enum ParseError {
    Unexpected { pos: Pos, expected: &'static str },
    Message { pos: Pos, text: String },
}

impl ParseError {
    fn new(pos: Pos, text: impl Into<String>) -> Self {
        Self::Message { pos, text: text.into() }
    }
}

#[derive(Debug)]
enum EvalError {
    Undefined(String),
    DivideByZero,
}
```

正式版应实现 `Display`，把 `line:column` 和源码行一起打印：

```text
error: 未定义变量 y
  --> input:2:5
  |
2 | x + y;
  |     ^
```

错误定位的关键不是“报错”，而是**让人能在源码里找到它**。

## 测试

```rust
#[test]
fn precedence() {
    let mut env = HashMap::new();
    let value = eval_str("1 + 2 * 3", &mut env).unwrap();
    assert_eq!(value, 7.0);
}

#[test]
fn let_and_use() {
    let mut env = HashMap::new();
    let value = eval_str("let x = 4; x * 2", &mut env).unwrap();
    assert_eq!(value, 8.0);
}

#[test]
fn undefined_variable() {
    let mut env = HashMap::new();
    assert!(eval_str("x + 1", &mut env).is_err());
}

#[test]
fn divide_by_zero() {
    let mut env = HashMap::new();
    assert!(eval_str("1 / 0", &mut env).is_err());
}
```

测试要覆盖优先级、括号、变量、错误、除零、空输入。

## 还能往哪走

- 支持布尔、比较、`if`
- 支持函数调用和闭包
- 支持字符串和数组
- 字节码编译 + 栈式 VM
- REPL：`rustyline` 或手写行编辑
- 错误恢复：一次报告多个错误

## 工程笔记

- 先写 Token 和 AST，再写解析器
- 每层函数只负责一层优先级
- 错误带位置，测试断言错误类型而不是字符串
- 求值器不要碰文本，只处理 AST
- 先让 `1 + 2 * 3` 正确，再谈语言特性

## 验证

1. 增加一元负号 `-x`。
2. 增加 `if cond { ... } else { ... }`。
3. 支持函数定义和调用，并处理递归深度。
4. 用 `cargo fuzz` 或随机输入测试解析器不 panic。

下一章：[项目 04：并发任务队列](/posts/amber-book/rust/projects/concurrency/)。
