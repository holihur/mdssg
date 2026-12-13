---
title: 01 工具链与第一行 Go
date: 2026-12-12
tags: [go, 琥珀书]
description: go 命令、模块、格式化、测试和交叉编译：先把最小闭环跑通。
---

> **本章产出**：一个能构建、能测试、能跨平台编译的 Go 模块，以及对 `go` 命令的肌肉记忆。

Go 的第一课不是语法，是**闭环**：写、格式化、测试、构建、运行。

```mermaid
flowchart LR
  A[main.go] --> B[gofmt]
  B --> C[go vet]
  C --> D[go test]
  D --> E[go build]
  E --> F[二进制]
```

## 第一个模块

```bash
mkdir hello && cd hello
go mod init example.com/hello
cat > main.go <<'EOF'
package main

import "fmt"

func main() {
	fmt.Println("hello, 琥珀书")
}
EOF
go run .
go build -o hello .
./hello
```

`go.mod` 只有模块名和 Go 版本：

```text
module example.com/hello

go 1.27
```

没有 `package.json`、没有 `CMakeLists.txt`、没有构建脚本。`go` 命令根据目录和 import 推导构建图。

## 目录与包

```text
hello/
├── go.mod
├── main.go
└── internal/
    └── greet/
        ├── greet.go
        └── greet_test.go
```

- 一个目录一个包；同目录所有 `.go` 文件共享包名
- `package main` + `func main()` 生成可执行文件
- 其他包被 import 使用
- `internal/` 下的包只能被本模块导入，这是编译器强制的边界
- 包名短、小写、无下划线：`greet`，不是 `greet_service`

```go
// internal/greet/greet.go
package greet

func Hello(name string) string {
	if name == "" {
		name = "world"
	}
	return "hello, " + name
}
```

```go
// main.go
package main

import (
	"fmt"

	"example.com/hello/internal/greet"
)

func main() {
	fmt.Println(greet.Hello("Go"))
}
```

## gofmt 不是风格选项

```bash
gofmt -w .
go vet ./...
```

- `gofmt` 统一缩进、括号、import 分组；不要手写“个人风格”
- `go vet` 找可疑代码：错误的 Printf 参数、锁值复制、不可达代码等
- 大多数团队把 `gofmt -l .` 非空视为失败

Go 的社区共识是：**格式没有讨论价值**。把注意力留给命名、边界和错误处理。

## 模块与依赖

```bash
go get example.com/some/lib@v1.2.3
go mod tidy
go list -m all
go mod why example.com/some/lib
```

- `go.mod` 记录直接依赖，`go.sum` 记录校验和
- 二进制项目提交 `go.sum`；库项目同样提交，保证可复现
- `go mod tidy` 删除没用到的依赖，补全缺失的
- 能用标准库就不要引入依赖；引入前看维护状态、许可证和传递依赖

## 测试与竞态

```go
func TestHello(t *testing.T) {
	if got := greet.Hello(""); got != "hello, world" {
		t.Fatalf("Hello() = %q", got)
	}
}
```

```bash
go test ./...
go test -race ./...
go test -run TestHello -v
```

`-race` 需要 cgo/平台支持，但它是 Go 并发代码的底线检查，不要只在本地偶尔跑。

## 交叉编译

```bash
GOOS=linux GOARCH=amd64 go build -o hello-linux .
GOOS=darwin GOARCH=arm64 go build -o hello-mac .
GOOS=windows GOARCH=amd64 go build -o hello.exe .
```

没有额外工具链，只要不引入 cgo。部署时这是 Go 最大的优势之一：一个静态二进制，扔进容器就能跑。

版本信息可以在构建时注入：

```bash
go build -ldflags "-X main.version=1.0.0" .
```

```go
var version = "dev"
```

## 常见错误

- 包名和目录名不一致，读代码时找不到
- `internal/` 放错层级，导致外部模块也能导入
- 提交了 `vendor/` 却没更新 `go.mod`
- 只跑 `go test`，不跑 `-race`
- 用 `go run` 上线，而不是构建二进制

## 工程笔记

- 先让 `go test ./...` 和 `gofmt -l .` 变绿，再写业务
- 包边界比文件边界重要
- 标准库文档就是最好的框架文档
- 能静态编译就不要引入运行时依赖
- 命令跑不通时，先看 `go env`

## 验证

1. 建一个模块，包含 `main`、`internal/greet` 和测试，跑通 `go test -race ./...`。
2. 用 `GOOS/GOARCH` 构建 Linux 和 macOS 两个二进制，检查文件类型。
3. 用 `-ldflags` 注入版本号，运行 `./hello -version` 打印。
4. 给 `greet` 加一个错误路径，并用表驱动测试覆盖。

下一章：[类型、接口与零值](/posts/amber-book/go/types/)。
