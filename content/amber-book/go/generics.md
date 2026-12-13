---
title: 05 泛型与约束
date: 2026-12-12
tags: [go, 琥珀书]
description: 类型参数解决“同一逻辑、多种类型”，约束决定你能对类型做什么。
---

> **本章产出**：能写出类型安全、约束最小、不过度抽象的泛型代码。

Go 1.18 引入泛型，但它不是“把 Java 的泛型搬过来”。Go 的目标是：**减少重复，同时保持可读和可预测**。

```mermaid
flowchart LR
  A[类型参数 T] --> B[约束 constraint]
  B --> C[允许的操作]
  C --> D[编译期检查]
  D --> E[实例化]
```

## 最小泛型函数

```go
func Map[T, U any](in []T, fn func(T) U) []U {
	out := make([]U, 0, len(in))
	for _, v := range in {
		out = append(out, fn(v))
	}
	return out
}
```

调用：

```go
nums := []int{1, 2, 3}
strs := Map(nums, func(n int) string {
	return strconv.Itoa(n)
})
```

类型通常可以推导出来，不必写 `Map[int, string]`。

## 约束

```go
type Number interface {
	~int | ~int64 | ~float64
}

func Sum[T Number](values []T) T {
	var total T
	for _, v := range values {
		total += v
	}
	return total
}
```

- `~int` 表示底层类型是 int 的自定义类型也允许
- `|` 是类型并集
- 约束决定你能使用哪些操作：`Number` 支持 `+`，`any` 不行
- `comparable` 允许 `==`、`!=`，可用于 map 键

```go
func Contains[T comparable](values []T, target T) bool {
	for _, v := range values {
		if v == target {
			return true
		}
	}
	return false
}
```

## 泛型类型

```go
type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(v T) {
	s.items = append(s.items, v)
}

func (s *Stack[T]) Pop() (T, bool) {
	var zero T
	if len(s.items) == 0 {
		return zero, false
	}
	last := len(s.items) - 1
	v := s.items[last]
	s.items = s.items[:last]
	return v, true
}
```

注意 `var zero T`：类型参数无法用 `nil` 表示所有类型的零值，必须显式声明零值。

## 类型推断

```go
func Equal[T comparable](a, b T) bool { return a == b }

Equal(1, 2)       // T=int
Equal("a", "b")   // T=string
Equal[any](1, "a") // 显式指定，但 any 不满足 comparable
```

推断失败时，编译器会要求显式类型参数。不要为了“看起来简洁”到处写显式参数。

## 什么时候不该用泛型

泛型不是默认选项。以下情况优先用具体类型或接口：

- 只有一种类型会用到
- 不同类型的行为差异很大
- 约束复杂到需要写一屏
- 调用方需要反射或动态类型
- 接口已经能表达能力，且没有性能热点

```go
// 不需要泛型：调用方只关心行为
type Store interface {
	Get(key string) (string, bool)
}
```

经验法则：**先写重复代码，重复到第三次再抽象。** 泛型是消除重复的工具，不是设计目标。

## 泛型与接口的分工

| 需求 | 选择 |
| --- | --- |
| 多种类型共享同一算法 | 泛型 |
| 调用方依赖行为，不关心类型 | 接口 |
| 运行时动态类型 | `any` + 断言/反射 |
| 性能敏感的容器 | 泛型 |
| 只需要一种类型 | 具体类型 |

## 常见错误

- 约束写成 `any`，然后在函数里断言具体类型
- 用 `~` 过度放宽，导致自定义类型行为不一致
- 为只有一种类型的代码引入泛型
- 忽略零值，直接 `return nil`（T 不一定是 nil）
- 泛型方法不能有自己额外的类型参数（Go 当前限制）

## 工程笔记

- 约束是 API，越小越好
- 先让具体类型跑通，再泛化
- 泛型解决类型重复，不解决行为抽象
- 看到 `any` 先问：是不是该用接口或具体类型
- 类型参数命名用 `T`、`K`、`V`，别写 `TThing`

## 验证

1. 写 `Filter[T]`，保留满足条件的元素。
2. 写 `Keys[K comparable, V any](map[K]V) []K`，并排序。
3. 用自定义类型 `type Celsius float64` 验证 `~float64` 约束。
4. 把一段用 `any` + 断言的代码改成泛型，比较可读性。

下一章：[测试、基准与模块](/posts/amber-book/go/testing/)。
