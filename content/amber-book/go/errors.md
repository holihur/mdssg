---
title: 04 错误、panic 与恢复
date: 2026-12-12
tags: [go, 琥珀书]
description: error 是值，不是异常；panic 只用于不可恢复的边界，recover 不能当 try/catch。
---

> **本章产出**：一套可判断、可包装、可定位的 Go 错误处理方式，以及 panic 的使用边界。

Go 把错误当成普通值。这不是“原始”，而是强迫调用方在每一层决定：**处理、包装，还是返回。**

```mermaid
flowchart LR
  A[底层错误] -->|%w| B[中层包装]
  B -->|%w| C[上层包装]
  C --> D[errors.Is / As]
  D --> E[调用方决策]
```

## error 是一个接口

```go
type error interface {
	Error() string
}
```

最小的自定义错误：

```go
type NotFound struct {
	Key string
}

func (e *NotFound) Error() string {
	return "not found: " + e.Key
}
```


```go
func Get(key string) (string, error) {
	if key == "" {
		return "", &NotFound{Key: key}
	}
	return "value", nil
}
```

调用方：

```go
v, err := Get("")
if err != nil {
	var nf *NotFound
	if errors.As(err, &nf) {
		fmt.Println("missing", nf.Key)
	}
}
```

## 包装与判断

```go
var ErrNotFound = errors.New("not found")

func load(path string) error {
	if path == "" {
		return fmt.Errorf("load %q: %w", path, ErrNotFound)
	}
	return nil
}
```

```go
err := load("")
if errors.Is(err, ErrNotFound) {
	fmt.Println("not found")
}
```

- `%w` 包装，保留错误链
- `%v` 只格式化，不保留
- `errors.Is` 判断链上是否有目标
- `errors.As` 提取链上的具体错误类型
- 自定义错误实现 `Unwrap() error` 也能参与链条

```go
type QueryError struct {
	SQL string
	Err error
}

func (e *QueryError) Error() string { return "query: " + e.Err.Error() }
func (e *QueryError) Unwrap() error { return e.Err }
```

## 错误信息写给谁

错误信息应该回答：

- 什么操作失败了？
- 操作对象是谁？
- 底层原因是什么？

```go
return fmt.Errorf("read config %q: %w", path, err)
```

不要：

```go
return err // 丢失上下文
return fmt.Errorf("error: %v", err) // 丢失错误链
```

也不要在每一层都打印日志再返回：

```go
// 反模式
log.Printf("load failed: %v", err)
return err
```

日志应该在最上层（请求边界、main、任务入口）记录一次。中间层只负责包装和传递。

## 哨兵错误、类型错误与不透明错误

```go
// 哨兵：调用方只需要判断类别
var ErrTimeout = errors.New("timeout")

// 类型：调用方需要读取字段
type ValidationError struct{ Field string }

// 不透明：调用方只关心有没有错
func Parse(s string) (T, error)
```

选择标准：

- 调用方需要 `errors.Is`：哨兵
- 调用方需要字段：类型 + `errors.As`
- 调用方只需成功/失败：不要暴露具体错误类型

公开的错误类型是 API，一旦发布就很难改。

## errors.Join

多个错误可以合并：

```go
err := errors.Join(closeErr, flushErr)
if err != nil {
	return fmt.Errorf("shutdown: %w", err)
}
```

`errors.Is/As` 会遍历 Join 中的每个错误。适合清理阶段同时报告多个失败。

## panic 的边界

panic 适合：

- 程序启动时的不可恢复配置错误
- 不可能到达的 switch 分支
- 库内部的严重不变量破坏

不适合：

- 用户输入错误
- 网络失败
- 文件不存在
- 业务校验失败

```go
func MustParse(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic("invalid int: " + s)
	}
	return n
}
```

`MustX` 命名表示“失败就 panic”，只适合测试、常量初始化或明确的启动阶段。

## recover 不是 try/catch

```go
func safe(fn func()) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("panic: %v", r)
		}
	}()
	fn()
}
```

recover 只能捕获同一 goroutine 的 panic。它无法：

- 捕获其他 goroutine 的 panic
- 恢复已经写入一半的状态
- 替代错误返回
- 处理 `panic=abort` 或运行时致命错误

服务入口可以有一层 recover，防止单个请求打挂进程；但不能用它吞掉所有错误。

## defer 的顺序

```go
func f() {
	defer fmt.Println("first")
	defer fmt.Println("second")
	fmt.Println("body")
}
// body
// second
// first
```

defer 是后进先出。常见用法：

```go
f, err := os.Open(path)
if err != nil {
	return err
}
defer f.Close()
```

注意：

- 循环里 defer 会累积，必要时拆函数
- defer 的参数在注册时求值
- 命名返回值可以被 defer 修改
- `defer f.Close()` 的错误容易被忽略；需要时显式处理

## context 取消也是错误

```go
select {
case <-ctx.Done():
	return ctx.Err() // context.Canceled / DeadlineExceeded
case result := <-ch:
	return result, nil
}
```

调用方通常用 `errors.Is(err, context.Canceled)` 判断。不要把取消包装成普通业务错误。

## 常见错误

- 只返回 `err`，丢失上下文
- 用 `%v` 包装，导致 `errors.Is` 失效
- 每层都打日志
- 用 panic 处理用户输入
- recover 后继续使用已损坏的状态
- 忽略 `Close`/`Flush` 错误

## 工程笔记

- 错误是值，像其他值一样设计
- 包装要保留链，信息要能定位
- 日志只在边界打一次
- panic 只给“程序不该继续”的情况
- recover 是最后一道网，不是控制流

## 验证

1. 定义 `ErrNotFound`，用 `%w` 包装三层，验证 `errors.Is`。
2. 定义带字段的 `ValidationError`，用 `errors.As` 提取。
3. 写一个 `safe` 包装器，捕获 panic 并记录堆栈。
4. 找出一个“每层都 log 再 return”的代码，改成只在入口记录。

下一章：[泛型与约束](/posts/amber-book/go/generics/)。
