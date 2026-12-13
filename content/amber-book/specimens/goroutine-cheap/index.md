---
title: 翻车 001｜goroutine 很便宜，直到它不是
date: 2026-12-12
tags: [go, 翻车, 琥珀书]
description: 50,000 个 goroutine 停在 chansend：创建很便宜，不退出很贵。
---

> **标本 #001**　被击穿的判断：**“goroutine 很便宜，所以可以随便开。”**

这句话只对了一半。

创建 goroutine 确实便宜；但一个**没有退出条件**的 goroutine，会一直占着栈、调度器状态和 channel 等待队列。便宜的是启动，不是滞留。

## 断言

“goroutine 很便宜”通常指：

- 初始栈只有几 KB
- 创建不需要系统线程
- 调度器可以承载很多

这些都是真的。于是有人把它推导成：

> 每个请求、每个事件、每个任务都可以直接 `go func(){}`，不用管上限，也不用管退出。

翻车只需要一个没有接收者的 channel。

## 翻车

```go
var ch = make(chan int)

func main() {
	const n = 50000
	for i := 0; i < n; i++ {
		go func(i int) {
			ch <- i // 没有接收者，永远阻塞
		}(i)
	}
	// 程序继续做别的事
}
```

没有 `close`，没有接收者，没有 `select`，没有 context。

只要进程还活着，这 50,000 个 goroutine 都会停在 `runtime.chansend`，不会再被调度执行，也不会消失。

## 证据

在 Go 1.27.4 / linux-amd64 上运行：

```text
goroutines_before=1
goroutines_after=50001
stack_before_kb=288.0
stack_after_kb=100288.0
heap_after_mb=28.8
```

50,000 个 goroutine 约等于 **98 MB 栈内存**。这不是“几 KB 无所谓”，而是 100 MB 的滞留。

goroutine profile 更直接：

```text
Type: goroutine
Showing nodes accounting for 50000, 100% of 50001 total
      flat  flat%   sum%        cum   cum%
     50000   100%   100%      50000   100%  runtime.gopark
         0     0%   100%      50000   100%  main.main.func1
         0     0%   100%      50000   100%  runtime.chansend
         0     0%   100%      50000   100%  runtime.chansend1
```

所有 50,000 个 goroutine 都停在同一个地方：等待一个永远不会发生的发送完成。

## 解剖

“goroutine 很便宜”混淆了三件事：

1. **创建成本**：几 KB 栈，确实便宜
2. **调度成本**：可运行 goroutine 的切换，仍然要占 P/M
3. **滞留成本**：阻塞的 goroutine 不会被回收，栈、defer、闭包、channel 等待队列都还在

更关键的是：**goroutine 没有外部句柄**。你 `go` 出去之后，如果没有明确的退出路径，就没有人能替你结束它。

```text
go func() { ... }()
```

这句话不是“启动一个任务”，而是“把一段控制流交给运行时，并放弃对它的直接控制”。

## 修复

修复不是“少开几个 goroutine”，而是让每个 goroutine 都能观察到取消：

```go
ctx, cancel := context.WithCancel(context.Background())
ch := make(chan int)

var wg sync.WaitGroup
for i := 0; i < n; i++ {
	wg.Add(1)
	go func(i int) {
		defer wg.Done()
		select {
		case ch <- i:
		case <-ctx.Done():
			return
		}
	}(i)
}

time.Sleep(100 * time.Millisecond)
cancel()
wg.Wait()
```

同样的 50,000 个 sender，在 `cancel()` 后全部退出：

```text
goroutines_after=1
stack_after_kb=704.0
```

> 具体 KB 会随 Go 版本、平台和运行时状态浮动；关键是它回到了基线，而不是 100 MB。

这里修的不是“channel 太小”，而是**所有权**：谁启动 goroutine，谁就要提供退出路径；谁关闭，谁负责等待。

## 回归测试

只修一次不够。留下一个能抓住复发的测试：

```go
func TestSendersExitOnCancel(t *testing.T) {
	before := runtime.NumGoroutine()
	ctx, cancel := context.WithCancel(context.Background())
	ch := make(chan int)
	var wg sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			select {
			case ch <- i:
			case <-ctx.Done():
			}
		}(i)
	}

	time.Sleep(20 * time.Millisecond)
	cancel()
	wg.Wait()
	runtime.GC()

	if got := runtime.NumGoroutine(); got > before+2 {
		t.Fatalf("goroutines after cancel = %d, before = %d", got, before)
	}
}
```

这不是精确的泄漏检测器，但它能抓住“忘了 select”的退化。

## 边界

这个翻车不是让你害怕 goroutine。

- 短生命周期、有明确接收者的 goroutine 仍然便宜
- 大量 I/O 并发仍然适合 goroutine
- 有界 worker pool 比“每个请求一个 goroutine”更稳

要记住的是：

> **goroutine 的成本不在创建，而在你失去对它的控制之后。**

## 标本是否有效

```text
[x] 有最小可运行翻车
[x] 有真实 goroutine 数 / 栈内存 / pprof
[x] 有修复对照
[x] 有回归测试
[x] 翻车可在当前工具链复现
```

复现代码在仓库 `specimens/goroutine-cheap/`：

```bash
cd specimens/goroutine-cheap
go run ./before
go tool pprof -top -nodecount=5 goroutine.pprof
go test ./after
```

如果哪一天 `before` 不再泄漏，这个标本就该更新，而不是继续讲同一个故事。

---

下一篇翻车候选：**“Rust 不会死锁”**。
