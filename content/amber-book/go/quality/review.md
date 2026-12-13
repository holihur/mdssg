---
title: 16 接口、错误与包审查
date: 2026-12-12
tags: [go, 琥珀书]
description: 审查 Go 代码，重点看接口宽度、错误语义、context 传播和 goroutine 所有权。
---

> **本章产出**：一套能在合并前发现 Go 设计问题的审查清单。

Go 代码短，review 很容易变成“看起来没问题”。真正贵的错误在设计：

- 接口定义在实现方，调用方被迫依赖不需要的方法
- 错误不包装，事故时无法判断
- `context.Background()` 切断取消
- goroutine 没有退出路径
- 包循环依赖，用 `any` 硬解

```mermaid
flowchart LR
  A[问题定义] --> B[接口/API]
  B --> C[错误/context]
  C --> D[并发所有权]
  D --> E[包边界/依赖]
  E --> F[测试]
```

## 接口审查

```go
type Store interface {
	Get(ctx context.Context, key string) (string, error)
	Put(ctx context.Context, key, value string) error
	Delete(ctx context.Context, key string) error
	List(ctx context.Context, prefix string) ([]string, error)
	Close() error
}
```

问题不一定是“方法太多”，而是：**调用方真的需要全部方法吗？**

- 只读的 handler 只依赖 `Reader`，不要传整个 `Store`
- 接口由调用方定义，放在使用处附近
- 返回具体类型，接受接口
- 不要为了 mock 预先把所有东西抽象成接口

```go
type UserReader interface {
	GetUser(ctx context.Context, id string) (User, error)
}
```

## 错误审查

```go
// 差
if err != nil {
	return err
}

// 好
if err != nil {
	return fmt.Errorf("load user %s: %w", id, err)
}
```

检查：

- 是否保留错误链（`%w`）
- 是否在边界记录日志（只记一次）
- 是否暴露了不该暴露的内部错误
- 是否有哨兵/类型让调用方判断
- `Close`/`Flush` 错误是否被忽略
- 是否有 `panic` 处理用户输入

## context 审查

```go
func (s *Service) Do(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-s.work():
		return nil
	}
}
```

检查：

- 公共 API 第一个参数是否是 `ctx context.Context`
- 是否把 `context.Background()` 用在请求路径
- 是否在循环/阻塞点检查 `ctx.Done()`
- 是否 `defer cancel()`
- 是否把 context 存进结构体
- 是否用 `WithValue` 传依赖

## goroutine 所有权

每个 `go` 都要回答：谁等待？谁取消？谁关闭 channel？

```go
func (s *Server) Start(ctx context.Context) error {
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		s.loop(ctx)
	}()

	<-ctx.Done()
	wg.Wait()
	return ctx.Err()
}
```

检查：

- 是否有 WaitGroup/errgroup 收尾
- channel 是否由发送方关闭
- 是否有无界 goroutine
- 是否在 handler 里启动不受控后台任务
- panic 是否会打挂进程

## 包边界审查

```text
cmd/app/          # 入口，薄
internal/api/     # HTTP 边界
internal/store/   # 存储
internal/domain/  # 领域类型
```

- `internal/` 是否真的阻止了外部依赖
- 依赖方向是否单向
- 是否有循环依赖
- 包名是否表达职责，而不是分层教条
- 导出标识符是否最小

## 依赖审查

- 新依赖解决什么问题？标准库不行吗？
- 维护状态、许可证、MSRV/Go 版本
- 传递依赖数量
- 是否引入 cgo，破坏交叉编译
- 是否有已知漏洞（`govulncheck`）
- 是否在 init 里做 I/O 或全局注册

## 并发审查

- 锁保护的不变量是否写清楚
- 锁顺序是否统一
- 临界区是否有 I/O/回调
- `sync.Map` 是否真的合适
- atomic 是否只保护单个值
- 是否有数据竞争（`-race`）
- channel 是否会阻塞在无人接收的路径

## API 审查

公开 API 一旦发布就是承诺：

- 错误类型是否稳定
- 是否使用 `context`
- 是否返回具体类型
- 是否暴露内部结构
- 是否有零值可用
- 是否提供 `Close`/`Shutdown`
- 是否有可运行的示例

## 审查评论

```text
blocking: 这里在 handler 里启动 goroutine，但没有退出路径；请求取消后它会泄漏。
建议：把任务交给有界 worker，或监听 r.Context().Done()。

discuss: 这个接口有 5 个方法，但 handler 只用 Get；能不能拆成只读接口？

nit: 变量名可以更具体，但不影响合并。
```

区分 blocking / discuss / nit；对 AI 代码多问“为什么”。

## 工程笔记

- 先看 API 和并发，再看风格
- 接口越小，测试越轻
- 错误要能回答“哪里、什么、为什么”
- context 不能断
- 每个 goroutine 都要有归宿

## 验证

1. 找一个方法过多的接口，拆成调用方真正需要的最小接口。
2. 审查一个 handler，确认 context 从入口传到存储。
3. 找出一个没有退出路径的 goroutine，修好并加测试。
4. 对一个新依赖做许可证、漏洞和 cgo 影响评估。

下一章：[AI 生成 Go 代码的质量门](/posts/amber-book/go/quality/ai/)。
