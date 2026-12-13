---
title: 03 切片、map 与内存布局
date: 2026-12-12
tags: [go, 琥珀书]
description: slice 是三元组，map 是哈希表；理解别名、扩容和分配，才知道性能花在哪。
---

> **本章产出**：能解释一次 `append` 是否分配、一个切片为什么改到了原数据、一个 map 为什么不是并发安全的。

Go 的集合类型用起来简单，但它们的成本藏在**头部结构、扩容和别名**里。

```mermaid
flowchart LR
  S[slice header] --> P[底层数组]
  S --> L[len]
  S --> C[cap]
  A[append] -->|容量够| P
  A -->|容量不够| N[新数组 + 拷贝]
```

## slice 不是数组

```go
arr := [3]int{1, 2, 3}
sl := arr[:]

sl[0] = 99
fmt.Println(arr) // [99 2 3]
```

`slice` 是一个三字段结构：

```go
type sliceHeader struct {
	Data unsafe.Pointer
	Len  int
	Cap  int
}
```

- 数组是值，赋值会拷贝整个数组
- slice 是描述符，赋值只拷贝 header，底层数组共享
- `len` 是当前长度，`cap` 是从起点到底层数组末尾的容量

## append 与扩容

```go
s := make([]int, 0, 2)
fmt.Println(len(s), cap(s)) // 0 2

s = append(s, 1)
s = append(s, 2)
fmt.Println(len(s), cap(s)) // 2 2

s = append(s, 3) // 容量不够，分配新数组
fmt.Println(len(s), cap(s)) // 3 4（具体增长策略由运行时决定）
```

关键事实：

- `append` 可能原地写，也可能分配新数组
- 如果分配，返回的新 slice 与旧 slice 不再共享底层数组
- 增长策略是运行时实现细节，不要依赖具体 cap
- 预分配能减少拷贝：`make([]T, 0, n)`

```go
func collect(n int) []int {
	out := make([]int, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, i)
	}
	return out
}
```

## 别名事故

```go
func bad() []int {
	base := []int{1, 2, 3, 4}
	return base[:2]
}
```

返回的子切片仍指向 4 个元素的底层数组。只要它还活着，后面两个元素就不能被 GC 回收。

更隐蔽的版本：

```go
a := []int{1, 2, 3}
b := a[:2]
b = append(b, 99)
fmt.Println(a) // [1 2 99]：append 在容量内复用了底层数组
```

需要隔离时：

```go
b := append([]int(nil), a[:2]...)
// 或
b := make([]int, 2)
copy(b, a[:2])
```

完整切片表达式可以限制容量，防止 `append` 污染原数组：

```go
b := a[:2:2] // len=2, cap=2
b = append(b, 99) // 必须分配，不再改 a
```

## map 的零值与并发

```go
var m map[string]int
fmt.Println(m["missing"]) // 0，读安全
m["x"] = 1                // panic: assignment to entry in nil map
```

写之前必须初始化：

```go
m := make(map[string]int)
m["x"] = 1
```

map 不是并发安全的：

```go
var m = map[int]int{}
var wg sync.WaitGroup
for i := 0; i < 2; i++ {
	wg.Add(1)
	go func(i int) {
		defer wg.Done()
		for j := 0; j < 1000; j++ {
			m[j] = i // 并发写：fatal error
		}
	}(i)
}
wg.Wait()
```

修复：

- 单 goroutine 独占 map
- `sync.RWMutex` 保护
- 分片 map
- 读多写少且 key 稳定时考虑 `sync.Map`，但先测量

## map 的迭代顺序

```go
m := map[string]int{"a": 1, "b": 2, "c": 3}
for k := range m {
	fmt.Println(k)
}
```

顺序是随机的，且每次可能不同。需要稳定输出时：

```go
keys := make([]string, 0, len(m))
for k := range m {
	keys = append(keys, k)
}
sort.Strings(keys)
for _, k := range keys {
	fmt.Println(k, m[k])
}
```

依赖 map 顺序的测试，迟早会随机失败。

## 字符串与 []byte

```go
s := "你好"
b := []byte(s) // 分配并复制
s2 := string(b) // 再分配并复制
```

- string 不可变；转换通常复制
- 大量拼接用 `strings.Builder`
- 只读场景优先 `string`，需要修改再用 `[]byte`
- `range string` 按 rune 解码；按字节遍历用下标

```go
var b strings.Builder
for i := 0; i < 1000; i++ {
	b.WriteString("x")
}
s := b.String()
```

## 结构体布局

字段顺序影响内存占用：

```go
type A struct {
	a bool   // 1 字节 + 7 填充
	b int64  // 8
	c bool   // 1 + 7 填充
}

type B struct {
	b int64
	a bool
	c bool
	// 2 字节尾部填充
}
```

`unsafe.Sizeof` 可以验证。一般业务代码不需要手动重排，但在高频分配的结构体上值得知道。

## 常见错误

- 返回子切片导致底层大数组无法回收
- `append` 后忘了接收返回值
- 并发写 map
- 依赖 map 迭代顺序
- 在循环里反复 `string`/`[]byte` 转换
- 预分配过大导致内存浪费

## 工程笔记

- 看到 slice 就想 header：指针、长度、容量
- `append` 的返回值必须接住
- 需要隔离就 copy，不要和底层数组纠缠
- map 读安全、写不安全、顺序不稳定
- 先测量分配，再谈优化

## 验证

1. 写一个函数，返回切片前 10 个元素且不持有原数组（用 `copy` 或三索引）。
2. 用 `testing.AllocsPerRun` 比较两种字符串拼接的分配次数。
3. 复现并发写 map 的 fatal error，并用 `sync.RWMutex` 修复。
4. 用 `unsafe.Sizeof` 比较两种结构体字段顺序的大小。

下一章：[错误、panic 与恢复](/posts/amber-book/go/errors/)。
