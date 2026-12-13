---
title: 06 测试、基准与模块
date: 2026-12-12
tags: [go, 琥珀书]
description: 表驱动、临时目录、基准、示例和模块边界：把“能跑”变成“可验证”。
---

> **本章产出**：一套能定位失败、能测量分配、能守住模块边界的 Go 工程习惯。

Go 把测试工具直接放进标准库。你不需要选框架，先学会用 `testing` 就够了。

```mermaid
flowchart LR
  A[表驱动测试] --> B[失败定位]
  A --> C[边界覆盖]
  D[基准] --> E[分配/耗时]
  F[模块边界] --> G[可维护]
```

## 表驱动测试

```go
func TestSum(t *testing.T) {
	tests := []struct {
		name string
		in   []int
		want int
	}{
		{"empty", nil, 0},
		{"one", []int{1}, 1},
		{"many", []int{1, 2, 3}, 6},
		{"negative", []int{-1, 1}, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Sum(tt.in); got != tt.want {
				t.Fatalf("Sum(%v) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}
```

- `t.Run` 创建子测试，失败时能定位到具体用例
- 每个用例独立，不共享可变状态
- 用例名描述行为，不写 `case1`
- 失败信息包含输入、实际值、期望值

## 测试辅助

```go
func newTestDB(t *testing.T) *DB {
	t.Helper()
	dir := t.TempDir()
	db, err := Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}
```

- `t.Helper()` 让失败行指向调用方，而不是辅助函数
- `t.TempDir()` 自动清理临时目录
- `t.Cleanup()` 注册清理，逆序执行
- 不要在辅助函数里 `t.Fatal` 后继续使用返回值

## 并行测试

```go
for _, tt := range tests {
	tt := tt
	t.Run(tt.name, func(t *testing.T) {
		t.Parallel()
		// ...
	})
}
```

- `t.Parallel()` 让子测试并行
- Go 1.22 起循环变量每轮独立，旧版本需要 `tt := tt`
- 并行测试不能共享可变全局状态
- 竞态用 `go test -race` 抓

## 基准

```go
func BenchmarkSum(b *testing.B) {
	values := make([]int, 1000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = Sum(values)
	}
}
```

```bash
go test -bench=. -benchmem
```

- `b.N` 由测试框架调整
- `b.ResetTimer()` 排除准备时间
- `-benchmem` 看分配次数和字节数
- 基准结果受机器影响，比较时同机、多次、看趋势

`testing.AllocsPerRun` 适合精确比较分配：

```go
allocs := testing.AllocsPerRun(1000, func() {
	_ = strings.Join([]string{"a", "b"}, ",")
})
```

## 示例测试

```go
func ExampleHello() {
	fmt.Println(Hello("Go"))
	// Output: hello, Go
}
```

示例会被 `go test` 执行，输出必须匹配注释。它同时是文档和测试。

## 覆盖率

```bash
go test -cover ./...
go test -coverprofile=cover.out ./...
go tool cover -html=cover.out
```

覆盖率是线索，不是目标：

- 高覆盖不代表断言正确
- 失败路径、边界、并发交错更重要
- 关键包要求覆盖，非关键工具不必追求 100%

## 模块边界

```text
project/
├── go.mod
├── cmd/app/main.go
├── internal/store/
├── internal/api/
└── pkg/client/        # 只有确实对外才建 pkg
```

- `cmd/` 放可执行入口，尽量薄
- `internal/` 放实现，编译器阻止外部导入
- 包按职责划分，不按“controller/service/dao”机械分层
- 避免循环依赖：依赖方向从外层指向内层
- 公开 API 越少，演进越自由

## 依赖注入

不要用全局变量藏依赖：

```go
// 难测试
var db *sql.DB

func Handler(w http.ResponseWriter, r *http.Request) {
	_ = db.Query(...)
}
```

改成显式依赖：

```go
type Server struct {
	Store Store
}

func (s *Server) Handler(w http.ResponseWriter, r *http.Request) {
	_ = s.Store.Get(r.Context(), r.URL.Query().Get("id"))
}
```

测试时传入 fake，生产时传真实实现。Go 不需要 DI 框架。

## 常见错误

- 测试只覆盖 happy path
- 断言太弱，只判断 `err != nil`
- 测试之间共享全局状态
- 用 `time.Sleep` 等异步结果
- 基准没有 `ResetTimer`，把准备时间算进去
- 包之间循环依赖，靠 `interface{}` 硬解

## 工程笔记

- 先写失败用例，再写实现
- 表驱动 + 子测试是默认姿势
- 临时文件用 `t.TempDir`，不要写死路径
- 需要并发就 `-race`
- 模块边界是设计，不是目录装饰

## 验证

1. 给 `Sum` 写表驱动测试，覆盖空、负数、溢出边界。
2. 写一个基准，比较预分配和非预分配 slice 的分配次数。
3. 用 `httptest` 测一个 handler，不启动真实端口。
4. 把 `internal/store` 的依赖改成接口注入，写一个 fake 测试。

下一章：[goroutine、channel 与 select](/posts/amber-book/go/advanced/concurrency/)。
