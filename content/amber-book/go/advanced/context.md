---
title: 08 context、取消与超时
date: 2026-12-12
tags: [go, 琥珀书]
description: context 是取消树，不是万能参数包；每个阻塞点都要能响应 Done。
---

> **本章产出**：能把取消、截止时间和服务退出，从 HTTP 入口传到最底层 I/O。

并发代码最常见的生产事故不是死锁，而是**请求已经没了，后台还在干活**。

`context` 就是用来解决这件事的。

```mermaid
flowchart TD
  A[请求 context] --> B[handler]
  B --> C[数据库]
  B --> D[RPC]
  B --> E[goroutine]
  C --> F[ctx.Done]
  D --> F
  E --> F
```

## 四种 context

```go
ctx := context.Background() // 根，永远不取消
ctx = context.TODO()        // 还没想好，先占位（不应进生产）
ctx, cancel := context.WithCancel(parent)
ctx, cancel := context.WithTimeout(parent, 2*time.Second)
ctx = context.WithValue(parent, key, value)
```

规则：

- `Background` 只用于 main、初始化、测试根
- `TODO` 是“待办”，不是“默认”
- `WithCancel`/`WithTimeout` 必须 `defer cancel()`，否则泄漏
- `WithValue` 只放请求级元数据，不放依赖

## 传播取消

```go
func handler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if err := service.Do(ctx); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Service) Do(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case result := <-s.work(ctx):
		return result
	}
}
```

每层都把 `ctx` 往下传，每个阻塞点都监听 `ctx.Done()`。

```go
func (s *Service) Query(ctx context.Context, sql string) error {
	rows, err := s.db.QueryContext(ctx, sql)
	if err != nil {
		return fmt.Errorf("query: %w", err)
	}
	defer rows.Close()
	// ...
}
```

如果底层 API 有 `Context` 版本，优先用它，而不是自己包一层超时。

## 超时与截止时间

```go
ctx, cancel := context.WithTimeout(r.Context(), 500*time.Millisecond)
defer cancel()

if err := s.Do(ctx); err != nil {
	if errors.Is(err, context.DeadlineExceeded) {
		http.Error(w, "timeout", http.StatusGatewayTimeout)
		return
	}
}
```

- `WithTimeout` 是相对时间；`WithDeadline` 是绝对时间
- 父 context 先取消，子 context 也会取消
- 子 context 的超时不会影响父
- 超时错误是 `context.DeadlineExceeded`，取消是 `context.Canceled`

## 取消原因

Go 1.20+ 可以带原因：

```go
ctx, cancel := context.WithCancelCause(parent)
cancel(ErrShutdown)

if errors.Is(context.Cause(ctx), ErrShutdown) {
	// 因为服务退出而取消
}
```

适合区分“用户取消”“超时”“服务关闭”。

## WithValue 的边界

```go
type ctxKey struct{}

ctx = context.WithValue(ctx, ctxKey{}, requestID)
id, _ := ctx.Value(ctxKey{}).(string)
```

- key 用私有类型，避免冲突
- 只放请求级、不可变、跨层需要的数据
- 不要放数据库连接、logger、配置；这些应该显式注入
- 不要把 context 存进结构体字段

## 优雅退出

```go
srv := &http.Server{Addr: ":8080", Handler: mux}

go func() {
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}()

ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
defer stop()
<-ctx.Done()

shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()
if err := srv.Shutdown(shutdownCtx); err != nil {
	log.Printf("shutdown: %v", err)
}
```

注意：

- `Shutdown` 会停止接收新请求，等待已有请求完成
- 必须给 `Shutdown` 一个独立的超时 context
- 后台 goroutine 也要监听退出信号
- 不要在退出时无限等待

## 常见错误

- `context.Background()` 到处都是，请求取消传不下去
- `WithCancel` 不调用 cancel，泄漏 timer
- 把 context 存进 struct
- 用 `WithValue` 传依赖
- 超时后继续写响应
- `Shutdown` 没有超时，进程卡死

## 工程笔记

- context 是取消树，不是参数袋
- 每个阻塞点都要有 `ctx.Done()`
- `defer cancel()` 是默认动作
- 超时从入口设，底层尊重
- 退出信号要传到所有 goroutine

## 验证

1. 写一个 handler，设置 100ms 超时，模拟慢依赖并返回 504。
2. 用 `WithCancelCause` 区分用户取消和服务关闭。
3. 给一个后台 worker 加 context，退出时等待它结束。
4. 用 `signal.NotifyContext` 实现优雅退出，压测验证无请求丢失。

下一章：[sync、原子与内存模型](/posts/amber-book/go/advanced/sync/)。
