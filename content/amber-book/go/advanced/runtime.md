---
title: 10 调度器、GC 与性能
date: 2026-12-12
tags: [go, 琥珀书]
description: GMP、逃逸、GC、pprof 和 trace：不要猜瓶颈，让运行时告诉你。
---

> **本章产出**：能读懂 pprof 的火焰图/分配报告，能判断问题在 CPU、内存、锁还是 GC。

Go 的性能不是“写得快”，而是**分配少、阻塞少、GC 压力小**。

```mermaid
flowchart LR
  A[benchmark] --> B[pprof CPU]
  A --> C[pprof heap]
  A --> D[trace]
  B --> E[热点函数]
  C --> F[分配来源]
  D --> G[阻塞/调度]
```

## GMP 模型

- **G**：goroutine
- **M**：OS 线程
- **P**：处理器上下文，持有可运行队列

调度器把 G 分给 P，P 绑定 M 执行。关键点：

- G 很轻，初始栈约几 KB，可动态增长
- 系统调用阻塞时，M 可能被占用，P 会寻找其他 M
- `GOMAXPROCS` 控制同时执行 Go 代码的 P 数量
- 大量阻塞 I/O 会创建更多 M，但不是无限

不要手动管理线程；先理解 goroutine 的阻塞点。

## 逃逸分析

```bash
go build -gcflags='-m' ./...
```

输出会告诉你变量逃逸到堆还是留在栈：

```text
./main.go:10:2: moved to heap: x
```

常见逃逸原因：

- 返回局部变量的指针
- 闭包捕获
- 赋给 interface
- 发送到 channel
- 切片/ map 扩容

逃逸不一定是错，但高频路径上的逃逸会增加分配和 GC。

```go
func Bad() *int {
	x := 1
	return &x // 逃逸
}

func Good() int {
	x := 1
	return x // 可能在栈上
}
```

## GC

Go 使用并发三色标记清除。关注：

- **分配速率**：每秒分配多少字节
- **存活堆**：GC 后还活着多少
- **GC 周期**：`GODEBUG=gctrace=1`
- **延迟**：STW 很短，但标记和辅助工作会抢 CPU

```bash
GODEBUG=gctrace=1 ./app
```

调优参数：

- `GOGC`：默认 100，堆增长到上次存活的两倍触发 GC；调大减少 GC 次数但增加内存
- `GOMEMLIMIT`：软内存上限，适合容器
- 不要盲目调参；先减少分配

## CPU profile

```go
import _ "net/http/pprof"

go func() {
	log.Println(http.ListenAndServe("localhost:6060", nil))
}()
```

```bash
go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30
# 交互式：top、list、web
```

也可以对测试：

```bash
go test -bench=. -cpuprofile=cpu.out
go tool pprof cpu.out
```

看：

- 哪个函数占 CPU 最多
- 是计算、序列化、锁竞争还是 GC
- 调用链是否合理

## 堆 profile

```bash
go tool pprof http://localhost:6060/debug/pprof/heap
go tool pprof -alloc_space heap.out
```

- `inuse_space`：当前存活
- `alloc_space`：累计分配
- 高频小对象是常见元凶
- 检查切片预分配、字符串拼接、JSON 编解码

## block / mutex profile

```go
runtime.SetBlockProfileRate(1)
runtime.SetMutexProfileFraction(1)
```

```bash
go tool pprof http://localhost:6060/debug/pprof/block
go tool pprof http://localhost:6060/debug/pprof/mutex
```

用于定位：

- channel 阻塞
- 锁等待
- 系统调用阻塞

生产环境采样率要谨慎，profile 本身有开销。

## trace

```bash
go test -bench=. -trace=trace.out
go tool trace trace.out
```

trace 能看：

- goroutine 创建/阻塞/唤醒
- GC 时间线
- 调度延迟
- 网络/文件阻塞

pprof 回答“哪里花时间”，trace 回答“为什么没跑”。

## 基准与分配

```go
func BenchmarkEncode(b *testing.B) {
	data := make([]byte, 1024)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = encode(data)
	}
}
```

```bash
go test -bench=. -benchmem
```

关注 `ns/op`、`B/op`、`allocs/op`。先优化分配，再优化 CPU。

## 常见错误

- 没有基准就“优化”
- 只看平均延迟，不看 p99
- 用 `time.Sleep` 掩盖调度问题
- 盲目调 `GOGC`，不减少分配
- 在生产长期开高采样率 profile
- 把 trace 当火焰图看

## 工程笔记

- 先测量，再改
- 分配是 GC 的燃料
- 锁竞争看 block/mutex profile
- 调度问题看 trace
- 优化要有前后对比

## 验证

1. 用 `-gcflags='-m'` 找出一个逃逸，改成不逃逸。
2. 对 JSON 编解码做基准，比较 `[]byte` 复用前后分配。
3. 起一个 pprof 服务，采集 30 秒 CPU profile，找出 top 3。
4. 用 trace 观察 100 个 goroutine 的调度延迟。

下一章：[项目 01｜日志统计 CLI](/posts/amber-book/go/projects/cli/)。
