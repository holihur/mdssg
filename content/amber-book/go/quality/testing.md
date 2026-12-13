---
title: 15 测试进阶：fuzz、race 与基准
date: 2026-12-12
tags: [go, 琥珀书]
description: Go 自带 fuzz、race 和 benchmark；把“我测了”变成“我能证明”。
---

> **本章产出**：能选择表驱动、fuzz、race、benchmark，知道它们各自证明什么、证明不了什么。

Go 的测试工具都在标准库里，但“能跑”不等于“有效”。

```mermaid
flowchart LR
  A[表驱动] --> B[边界/回归]
  C[fuzz] --> D[崩溃/解析]
  E[race] --> F[并发]
  G[bench] --> H[性能/分配]
```

## 表驱动与子测试

```go
func TestParsePort(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    int
		wantErr bool
	}{
		{"ok", "8080", 8080, false},
		{"empty", "", 0, true},
		{"zero", "0", 0, false},
		{"too-big", "65536", 0, true},
		{"text", "http", 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParsePort(tt.in)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && got != tt.want {
				t.Fatalf("got %d, want %d", got, tt.want)
			}
		})
	}
}
```

测试命名要描述行为；失败信息要包含输入、实际、期望。

## Fuzz

```go
func FuzzParsePort(f *testing.F) {
	for _, seed := range []string{"0", "80", "65535", "65536", "", "-1", " 8080 "} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input string) {
		got, err := ParsePort(input)
		if err != nil {
			return
		}
		if got < 0 || got > 65535 {
			t.Fatalf("out of range: %d", got)
		}
	})
}
```

```bash
go test -run=^$ -fuzz=FuzzParsePort -fuzztime=30s
```

- seed 提供初始语料
- 失败会写入 `testdata/fuzz/...`，下次回归
- fuzz 适合解析器、协议、序列化、输入校验
- 不要 fuzz 需要网络/文件系统的函数

## race

```go
func TestCounter(t *testing.T) {
	var c Counter
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				c.Inc()
			}
		}()
	}
	wg.Wait()
	if c.Value() != 10000 {
		t.Fatalf("got %d", c.Value())
	}
}
```

```bash
go test -race ./...
```

- race detector 只能发现实际发生的竞争
- 测试没覆盖的并发路径，它不会凭空报告
- `-race` 有性能开销，CI 必跑，生产不用
- 数据竞争是未定义行为，不要靠“看起来没崩”

## 基准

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
go test -bench=Encode -benchmem -count=5
```

看：

- `ns/op`：每次操作耗时
- `B/op`：每次分配字节
- `allocs/op`：每次分配次数

比较优化前后时，确保输入、机器、编译参数一致。

## 示例测试

```go
func ExampleParsePort() {
	p, _ := ParsePort("8080")
	fmt.Println(p)
	// Output: 8080
}
```

示例会被执行，输出必须匹配。它同时是文档和回归测试。

## 覆盖率

```bash
go test -cover ./...
go test -coverprofile=cover.out ./...
go tool cover -html=cover.out
```

覆盖率只说明哪些代码执行过，不说明：

- 断言是否正确
- 失败路径是否覆盖
- 并发交错是否安全
- 需求是否理解错

关键包看覆盖，非关键工具不必追求 100%。

## 测试的确定性

不要依赖：

- 当前时间
- map 迭代顺序
- 文件系统顺序
- 固定端口
- `time.Sleep` 作为同步

修复：

- 注入 clock/ID 生成器
- 排序后断言
- `t.TempDir()` + 随机端口
- channel/WaitGroup 同步
- 用 `httptest` 代替真实网络

## 常见错误

- 只测 happy path
- 断言太弱，只判断 `err != nil`
- 测试之间共享全局状态
- 用 sleep 等待异步结果
- fuzz 没有种子，跑不出有效路径
- 只看覆盖率，不看失败路径

## 工程笔记

- 表驱动是默认，fuzz 是补充
- `-race` 必须进 CI
- 基准要有前后对比
- 测试从规格来，不从实现来
- 先复现失败，再修

## 验证

1. 给 `ParsePort` 写表驱动 + fuzz。
2. 写一个并发计数器，用 `-race` 抓出无锁版本的问题。
3. 对 JSON 编解码做基准，比较预分配前后 `allocs/op`。
4. 找出一个依赖 `time.Sleep` 的测试，改成确定性同步。

下一章：[接口、错误与包审查](/posts/amber-book/go/quality/review/)。
