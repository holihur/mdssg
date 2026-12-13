---
title: 02 类型、接口与零值
date: 2026-12-12
tags: [go, 琥珀书]
description: Go 的零值不是空，是可用；接口不是继承，是能力；nil 也不是万能的空。
---

> **本章产出**：能写出零值可用、接口最小、nil 边界清楚的数据结构。

Go 的类型系统很小，但小不等于简单。真正的坑集中在三个地方：**零值、接口、nil**。

```mermaid
flowchart LR
  A[具体类型] -->|隐式实现| B[接口]
  B --> C[调用方依赖能力]
  A --> D[零值可用]
  D --> E[少写构造函数]
```

## 零值可用

```go
var (
	n int        // 0
	s string     // ""
	b bool       // false
	p *int       // nil
	m map[string]int // nil
	sl []int     // nil
)

var buf bytes.Buffer
buf.WriteString("hello") // 零值就能用
```

设计类型时优先问：**零值能不能直接工作？**

```go
// 好：零值可用
type Counter struct {
	mu sync.Mutex
	n  int
}

func (c *Counter) Inc() {
	c.mu.Lock()
	c.n++
	c.mu.Unlock()
}
```

`var c Counter` 立刻可用。相反，如果结构体必须调用 `New` 才能用，所有调用方都要记住这个隐藏规则。

- `sync.Mutex`、`bytes.Buffer`、`sync.WaitGroup` 都是零值可用的典范
- `map` 零值是 nil，读可以，写会 panic；需要写就初始化
- `slice` 零值可以 `append`、`range`、`len`，不需要先 make
- 结构体里嵌入零值可用的字段，整体也更容易零值可用

## 接口是能力，不是继承

```go
type Reader interface {
	Read(p []byte) (n int, err error)
}

type Writer interface {
	Write(p []byte) (n int, err error)
}
```

任何类型只要有这些方法，就自动满足接口，不需要 `implements`：

```go
type Upper struct{}

func (Upper) Write(p []byte) (int, error) {
	return os.Stdout.Write(bytes.ToUpper(p))
}
```

接口应该由**调用方**定义，而不是实现方预先设计一堆“未来可能用到”的方法。

```go
// 调用方只需要这个能力
type Store interface {
	Get(key string) (string, bool)
}

func Load(s Store, key string) string {
	v, _ := s.Get(key)
	return v
}
```

接口越大，实现越难、mock 越重、耦合越深。优先小接口：`io.Reader`、`io.Writer`、`fmt.Stringer` 都只有一个方法。

## nil 接口陷阱

```go
type MyError struct{}

func (*MyError) Error() string { return "boom" }

func bad() error {
	var e *MyError
	return e // 不是 nil error
}

func main() {
	err := bad()
	fmt.Println(err == nil) // false
}
```

接口值由**类型 + 值**组成。类型是 `*MyError`，值是 nil，所以接口本身不是 nil。

修复方式：

```go
func good() error {
	return nil
}
```

或者返回具体类型，让调用方判断具体 nil：

```go
func maybe() *MyError {
	return nil
}
```

常见事故：

```go
func do() error {
	var err *MyError
	if condition {
		err = &MyError{}
	}
	return err // condition 为 false 时仍是非 nil error
}
```

规则：**不要把可能为 nil 的具体指针赋给 error 接口再返回。**

## 类型断言与 type switch

```go
var v any = "hello"

s, ok := v.(string)
if !ok {
	// 不是 string
}

switch x := v.(type) {
case string:
	fmt.Println("string", x)
case int:
	fmt.Println("int", x)
default:
	fmt.Printf("other %T\n", x)
}
```

- 带 `, ok` 的断言不会 panic；单值断言失败会 panic
- `any` 是 `interface{}` 的别名，不是“动态类型”
- 不要用 `any` 逃避类型设计；它适合边界（JSON、日志字段、泛型容器）

## 方法集与指针

```go
type User struct{ Name string }

func (u User) ValueMethod()  {}
func (u *User) PointerMethod() {}

var u User
u.ValueMethod()
u.PointerMethod() // 编译器自动取地址

var p *User
p.ValueMethod() // 编译器自动解引用
```

但接口赋值时没有自动转换：

```go
type Namer interface{ Name() string }

func (u *User) Name() string { return u.Name }

var n Namer = &u // 可以
// var n Namer = u // 不可以：值类型没有指针方法
```

经验：

- 需要修改接收者、包含 `sync.Mutex`、大结构体：用指针接收者
- 不可变的小值：值接收者
- 同一类型的方法接收者尽量统一，避免方法集混乱

## 类型定义 vs 类型别名

```go
type UserID int64       // 新类型，不继承方法
type Alias = int64      // 别名，完全等价
```

用类型定义表达语义：

```go
type UserID int64
type OrderID int64
```

编译器会阻止把 `OrderID` 当 `UserID` 用。这是零成本的领域建模。

## 常见错误

- 返回 nil 具体指针作为 error
- 为了“以后可能扩展”定义 8 个方法的接口
- 用 `any` 代替泛型或具体类型
- 在值接收者里修改字段，以为调用方能看到
- 复制包含 `sync.Mutex` 的结构体

## 工程笔记

- 先问零值能不能用，再决定要不要构造函数
- 接口由使用方定义，越小越好
- nil 接口和 nil 指针不是一回事
- 类型定义是免费的语义，别名只是换名字
- 方法集决定了接口赋值，不要靠猜

## 验证

1. 写一个零值可用的 `Counter`，用 `-race` 并发测试。
2. 把 `bad()` 的 nil 接口陷阱复现出来，并修好。
3. 为一个函数定义最小接口，只保留调用方真正需要的方法。
4. 用 `UserID` 和 `OrderID` 阻止一次参数写反的 bug。

下一章：[切片、map 与内存布局](/posts/amber-book/go/slices/)。
