---
title: 07 goroutine、channel 与 select
date: 2026-12-12
tags: [go, 琥珀书]
description: goroutine 不是免费线程；channel 不是队列；关闭和取消都有所有权。
---

> **本章产出**：能写出有界、可退出、不会泄漏的 goroutine 与 channel 结构。

Go 的 `go` 关键字让并发变得太容易，容易到大多数人忘了问：**这个 goroutine 什么时候结束？**

```mermaid
flowchart LR
  P[生产者] --> Q[channel]
  Q --> C1[消费者 1]
  Q --> C2[消费者 2]
  C1 --> D[关闭/退出]
  C2 --> D
```

## goroutine 的生命周期

```go
go func() {
	for {
		// 永远不会退出
	}
}()
```

这个 goroutine 会一直活着，直到进程结束。如果它持有资源、阻塞在 channel 或锁上，就是泄漏。

每个 goroutine 都要有明确的退出路径：

- 任务完成
- channel 关闭
- context 取消
- 超时
- 错误

```go
func worker(ctx context.Context, jobs <-chan Job) {
	for {
		select {
		case <-ctx.Done():
			return
		case job, ok := <-jobs:
			if !ok {
				return
			}
			process(job)
		}
	}
}
```

## channel 的所有权

经验规则：

- **谁发送，谁关闭**；接收方不要关闭
- 关闭表示“不会再有新值”，不是“取消”
- 向已关闭的 channel 发送会 panic
- 从已关闭的 channel 接收会立即返回零值，`ok=false`
- nil channel 永远阻塞；可用于 select 动态禁用分支

```go
ch := make(chan int, 2)
ch <- 1
ch <- 2
close(ch)

for v := range ch {
	fmt.Println(v)
}
```

## 无缓冲与有缓冲

```go
unbuffered := make(chan int)    // 发送和接收必须同时准备好
buffered := make(chan int, 16) // 缓冲满时发送阻塞
```

- 无缓冲：同步交接，适合作信号/握手
- 有缓冲：解耦生产消费，但**缓冲不是无限队列**
- 缓冲满时生产者阻塞，这就是背压
- 不要用超大 buffer 掩盖消费太慢的问题

## select

```go
select {
case v := <-input:
	handle(v)
case out <- result:
	// 发送成功
case <-ctx.Done():
	return
default:
	// 非阻塞分支：所有 case 都没准备好时执行
}
```

- `select` 在多个就绪 case 中随机选择
- 没有 `default` 时会阻塞
- `default` 适合非阻塞尝试，不适合忙等
- 空 `select{}` 永久阻塞，可用于 `main` 等待

## 常见泄漏

```go
func leak() {
	ch := make(chan int)
	go func() {
		ch <- 1 // 没有接收者，永远阻塞
	}()
}
```

修复：

- 给 channel 配接收者
- 用带缓冲 channel（只解决已知数量的发送）
- 用 context 取消
- 用 `select` 提供退出路径

另一个常见泄漏：

```go
func first(chs ...<-chan int) int {
	for _, ch := range chs {
		select {
		case v := <-ch:
			return v
		}
	}
	return 0
}
```

提前返回后，其他 goroutine 可能还在往 channel 发送。需要取消或确保发送方退出。

## 用 WaitGroup 收尾

```go
var wg sync.WaitGroup
for i := 0; i < 3; i++ {
	wg.Add(1)
	go func(i int) {
		defer wg.Done()
		fmt.Println(i)
	}(i)
}
wg.Wait()
```

- `Add` 必须在 `go` 之前或至少在与 `Wait` 同步之前
- `Done` 用 defer，防止 panic 导致计数不减
- 不要复制 `WaitGroup`

## 有界 worker pool

```go
func run(ctx context.Context, jobs []Job, workers int) error {
	ch := make(chan Job)
	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case job, ok := <-ch:
					if !ok {
						return
					}
					job.Run(ctx)
				}
			}
		}()
	}

	go func() {
		defer close(ch)
		for _, job := range jobs {
			select {
			case <-ctx.Done():
				return
			case ch <- job:
			}
		}
	}()

	wg.Wait()
	return ctx.Err()
}
```

这里的关键：

- worker 数量有界
- 生产者尊重取消
- 发送方关闭 channel
- 等待所有 worker 退出

## 常见错误

- 启动 goroutine 不管退出
- 接收方关闭 channel
- 向已关闭 channel 发送
- 用 `time.Sleep` 等 goroutine 完成
- 循环变量捕获（Go 1.22 前）
- 用无界 buffer 掩盖背压

## 工程笔记

- 每个 `go` 后面都写一句“它怎么退出”
- channel 是交接，不是垃圾桶
- 关闭是发送方的责任
- 有界、可取消、可观测
- 先画生命周期，再写 select

## 验证

1. 写一个 3 worker 的 pool，处理 100 个任务，支持 context 取消。
2. 复现一个 goroutine 泄漏，用 `runtime.NumGoroutine` 观察。
3. 用 `select` 实现带超时的接收。
4. 把无界队列改成有界队列，观察生产者阻塞。

下一章：[context、取消与超时](/posts/amber-book/go/advanced/context/)。
