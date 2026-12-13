---
title: 09 sync、原子与内存模型
date: 2026-12-12
tags: [go, 琥珀书]
description: 锁保护不变量，atomic 保护单个值；先想清楚“谁和谁竞争”，再选工具。
---

> **本章产出**：能正确选择 Mutex、RWMutex、atomic，能解释锁顺序和内存可见性。

Go 鼓励用 channel 通信，但共享状态并不会消失。该加锁时加锁，该用原子时用原子。

```mermaid
flowchart LR
  A[共享状态] --> B{竞争形态}
  B -->|复合不变量| C[Mutex]
  B -->|读多写少| D[RWMutex]
  B -->|单个计数器| E[atomic]
  B -->|只初始化一次| F[Once]
```

## Mutex 保护不变量

```go
type Counter struct {
	mu sync.Mutex
	n  int
}

func (c *Counter) Inc() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.n++
}

func (c *Counter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.n
}
```

锁不是保护“某一行”，而是保护**不变量**：

- `n` 的读和写必须成对
- 如果有多个字段需要一起变化，锁要覆盖整组
- 临界区尽可能小，但不要把不变量拆开

## RWMutex

```go
type Cache struct {
	mu sync.RWMutex
	m  map[string]string
}

func (c *Cache) Get(k string) (string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	v, ok := c.m[k]
	return v, ok
}

func (c *Cache) Set(k, v string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.m[k] = v
}
```

- 读多写少才考虑 RWMutex
- 写锁会阻塞所有读
- RWMutex 本身有成本，读临界区很短时未必比 Mutex 快
- 不要嵌套 RLock 后在同 goroutine 获取写锁（会死锁）

## 锁顺序

```go
func transfer(a, b *Account, amount int) {
	a.mu.Lock()
	b.mu.Lock()
	defer a.mu.Unlock()
	defer b.mu.Unlock()
	// ...
}
```

两个 goroutine 分别 `transfer(a,b)` 和 `transfer(b,a)` 会死锁。解决：

- 按固定顺序加锁（例如按 ID 排序）
- 只持有一把锁
- 用单 goroutine 串行化

```go
func transfer(a, b *Account, amount int) {
	first, second := a, b
	if first.id > second.id {
		first, second = second, first
	}
	first.mu.Lock()
	defer first.mu.Unlock()
	second.mu.Lock()
	defer second.mu.Unlock()
	// ...
}
```

## 不要复制锁

```go
type Bad struct {
	mu sync.Mutex
	n  int
}

func (b Bad) Inc() { // 值接收者复制了 Mutex
	b.mu.Lock()
	defer b.mu.Unlock()
	b.n++
}
```

`go vet` 会报 `passes lock by value`。包含锁的结构体用指针接收者，也不要按值传递。

## Once

```go
var once sync.Once
var config *Config

func GetConfig() *Config {
	once.Do(func() {
		config = loadConfig()
	})
	return config
}
```

- `Do` 保证只执行一次
- 并发调用会阻塞，直到第一次完成
- 如果初始化失败，后续调用不会重试；需要重试逻辑时自己管理

## atomic

```go
type Stats struct {
	requests atomic.Int64
	errors   atomic.Int64
}

func (s *Stats) Hit() {
	s.requests.Add(1)
}
```

- 适合单个计数器、标志位、指针替换
- 不适合需要多个字段一起变化的状态
- 不要用 atomic 保护 map/slice 的复合操作
- `atomic.Value` 存进去的类型必须一致

```go
var flag atomic.Bool
flag.Store(true)
if flag.Load() {
	// ...
}
```

## 内存模型

```go
var ready atomic.Bool
var data string

// goroutine A
data = "hello"
ready.Store(true)

// goroutine B
for !ready.Load() {
}
fmt.Println(data) // 有 happens-before 保证
```

- 没有同步时，编译器和 CPU 都可能重排
- channel 发送/接收、Mutex、atomic 建立 happens-before
- 不要用 `time.Sleep` 当同步
- `sync/atomic` 的默认操作是顺序一致的（Go 1.19+ 类型）

如果两个 goroutine 没有同步关系，就不要假设一个能看到另一个的写入。

## sync.Map

```go
var m sync.Map
m.Store("k", "v")
v, ok := m.Load("k")
m.Delete("k")
```

适合：

- key 稳定、读多写少
- 多个 goroutine 各自读写不相交的 key
- 不想自己管理锁的简单缓存

不适合：

- 需要遍历并保证一致性
- 需要复合操作（读-改-写）
- 需要长度、清空等常规 map 操作

大多数场景，`map + RWMutex` 更直观。

## 检测竞态

```bash
go test -race ./...
go run -race .
```

竞态检测器只能在**实际发生**的竞争上报告。测试没覆盖到的路径，它也不知道。

## 常见错误

- 锁粒度过大，临界区里做 I/O
- 锁粒度过小，不变量被拆开
- 复制包含 Mutex 的结构体
- 嵌套锁顺序不一致
- 用 atomic 保护复合状态
- 以为 `sync.Map` 是万能并发 map

## 工程笔记

- 先写清楚不变量，再选锁
- 锁顺序全局统一
- 临界区不放 I/O、日志、回调
- atomic 只保护单个值
- `-race` 是底线，不是可选项

## 验证

1. 写一个并发安全的 `Counter`，用 `-race` 压测。
2. 复现两把锁顺序不一致导致的死锁，再修复。
3. 用 `atomic.Int64` 实现无锁计数器，比较吞吐。
4. 用 `RWMutex` 实现缓存，测量读写比例对性能的影响。

下一章：[调度器、GC 与性能](/posts/amber-book/go/advanced/runtime/)。
