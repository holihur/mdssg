---
title: 14 项目 04｜单二进制部署
date: 2026-12-12
tags: [go, 琥珀书]
description: 交叉编译、版本注入、scratch 容器、pprof 和可观测性：把 Go 服务真正交付出去。
---

> **本章产出**：一个能跨平台构建、能显示版本、能装进最小容器、能观测的 Go 服务。

Go 最强的交付优势是：**一个静态二进制**。

没有 JVM、没有 node_modules、没有动态链接。交叉编译、扔进容器、运行。

```mermaid
flowchart LR
  A[源码] --> B[go build]
  B --> C[Linux 二进制]
  C --> D[scratch 镜像]
  D --> E[运行/观测]
```

## 版本注入

```go
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func main() {
	fmt.Printf("gateway %s (%s) built %s\n", version, commit, date)
}
```

```bash
go build -trimpath \
  -ldflags "-s -w \
    -X main.version=1.2.3 \
    -X main.commit=$(git rev-parse --short HEAD) \
    -X main.date=$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
  -o bin/gateway ./cmd/gateway
```

- `-trimpath` 去掉本机路径，构建可复现
- `-s -w` 去掉符号表和调试信息，体积更小
- `-X` 注入字符串变量
- 版本、commit、构建时间要能通过 `--version` 或日志看到

## 交叉编译

```bash
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o dist/gateway-linux-amd64 ./cmd/gateway
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -o dist/gateway-linux-arm64 ./cmd/gateway
GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -o dist/gateway-darwin-arm64 ./cmd/gateway
```

- `CGO_ENABLED=0` 生成纯静态二进制
- 用了 sqlite、系统 DNS 等 cgo 依赖时，不能简单静态编译
- 构建矩阵放在 CI，不靠手工

## 最小容器

```dockerfile
FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /out/app ./cmd/app

FROM scratch
COPY --from=build /out/app /app
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
USER 65532:65532
ENTRYPOINT ["/app"]
```

- `scratch` 镜像极小，攻击面小
- 需要 CA 证书才能访问 HTTPS 上游
- 非 root 用户运行
- 时区数据需要时从 build 阶段复制
- 健康检查用 `CMD` 或编排层探针

## 健康检查与观测

```go
mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
})

mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
	if !ready.Load() {
		http.Error(w, "not ready", http.StatusServiceUnavailable)
		return
	}
})
```

- `healthz` 只表示进程活着
- `readyz` 表示能接流量（依赖已就绪）
- 不要把昂贵检查放进健康探针

pprof 只在内部端口开放：

```go
go func() {
	// 不要暴露在公网
	_ = http.ListenAndServe("127.0.0.1:6060", http.DefaultServeMux)
}()
```

## CI

```yaml
name: ci
on: [push, pull_request]

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: "1.27"
      - run: gofmt -l . | tee /tmp/fmt && test ! -s /tmp/fmt
      - run: go vet ./...
      - run: go test -race ./...
      - run: go build ./...
      - run: go install golang.org/x/vuln/cmd/govulncheck@latest
      - run: govulncheck ./...
```

`govulncheck` 检查实际调用到的已知漏洞，不只是依赖列表。

## 结构化日志

```go
logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
	Level: slog.LevelInfo,
}))
slog.SetDefault(logger)
```

```go
slog.Info("request",
	"method", r.Method,
	"path", r.URL.Path,
	"status", status,
	"duration_ms", time.Since(start).Milliseconds(),
	"request_id", requestID,
)
```

- 生产输出 JSON，便于采集
- 日志带 request_id、版本、耗时
- 不要记录密码、token、完整请求体
- 采样高流量日志

## 发布检查

```text
[ ] gofmt / go vet / go test -race 全绿
[ ] 交叉编译产物可运行
[ ] --version 输出 commit/date
[ ] 容器非 root、无多余工具
[ ] /healthz /readyz 可用
[ ] 优雅退出有超时
[ ] pprof 不暴露公网
[ ] 日志结构化、有关联 ID
[ ] 回滚镜像/二进制可用
```

## 常见错误

- 用 `go run` 部署
- 容器里用 root
- 只构建当前平台
- 版本号写死，线上不知道跑的是哪个 commit
- pprof 暴露公网
- 健康检查里查数据库，拖垮服务
- 日志非结构化，事故时无法检索

## 工程笔记

- 构建产物要可复现
- 版本信息是排障入口
- 镜像越小，攻击面越小
- 探针分离 liveness/readiness
- 发布前先演练回滚

## 验证

1. 用 `-ldflags` 注入版本，给服务加 `--version`。
2. 构建 linux/amd64 和 linux/arm64 两个静态二进制。
3. 写一个 scratch Dockerfile，非 root 运行。
4. 加 `/healthz` 和 `/readyz`，用 curl 验证。

下一章：[测试进阶](/posts/amber-book/go/quality/testing/)。
