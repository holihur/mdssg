---
title: 13 项目 03｜反向代理与限流
date: 2026-12-12
tags: [go, 琥珀书]
description: 用 httputil.ReverseProxy 写一个带并发上限、超时和优雅退出的网关。
---

> **本章产出**：一个能转发 HTTP、限制并发、记录访问日志、优雅退出的反向代理。

Go 标准库自带反向代理。它比手写 `net.Conn` 转发更安全：hop-by-hop header、连接复用、错误处理都替你做了。

```mermaid
flowchart LR
  A[客户端] --> B[限流/日志]
  B --> C[ReverseProxy]
  C --> D[后端]
  D --> C
  C --> A
```

## 最小代理

```go
target, err := url.Parse("http://127.0.0.1:9000")
if err != nil {
	return err
}
proxy := httputil.NewSingleHostReverseProxy(target)
http.ListenAndServe(":8080", proxy)
```

这已经能转发，但生产还缺：超时、并发上限、错误响应、日志、退出。

## 构造

```go
type gateway struct {
	proxy *httputil.ReverseProxy
	sem   chan struct{}
	log   *slog.Logger
}

func newGateway(target *url.URL, limit int, logger *slog.Logger) *gateway {
	p := httputil.NewSingleHostReverseProxy(target)
	p.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		logger.Error("proxy", "path", r.URL.Path, "err", err)
		http.Error(w, "bad gateway", http.StatusBadGateway)
	}
	p.ModifyResponse = func(resp *http.Response) error {
		resp.Header.Set("X-Proxy", "mdssg-gateway")
		return nil
	}
	return &gateway{
		proxy: p,
		sem:   make(chan struct{}, limit),
		log:   logger,
	}
}
```

- `NewSingleHostReverseProxy` 会设置 `Director`，保留路径和 query
- `ErrorHandler` 决定后端失败时返回什么
- `ModifyResponse` 可加 header、改 body，但不要在大响应上无界读取
- 目标地址必须来自可信配置，不能由请求参数决定，否则就是开放代理

## 并发上限

```go
func (g *gateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	select {
	case g.sem <- struct{}{}:
		defer func() { <-g.sem }()
	default:
		http.Error(w, "too many requests", http.StatusServiceUnavailable)
		return
	}
	g.proxy.ServeHTTP(w, r)
}
```

- 信号量满时立刻 503，保护后端
- 不要把等待队列无限拉长；等待也应该有上限
- 并发上限要可按实例配置

## 超时

```go
p.Transport = &http.Transport{
	Proxy:                 http.ProxyFromEnvironment,
	MaxIdleConns:          200,
	MaxIdleConnsPerHost:   50,
	IdleConnTimeout:       90 * time.Second,
	TLSHandshakeTimeout:   5 * time.Second,
	ResponseHeaderTimeout: 10 * time.Second,
}
```

```go
srv := &http.Server{
	Addr:              ":8080",
	Handler:           g,
	ReadHeaderTimeout: 5 * time.Second,
	WriteTimeout:      30 * time.Second,
	IdleTimeout:       60 * time.Second,
}
```

- `ResponseHeaderTimeout` 防止后端只发 header
- `WriteTimeout` 要大于后端最长响应时间
- 代理的 timeout 不是“整条链路一个值”，要分层设置
- 客户端断开时，`r.Context()` 会取消，代理会停止上游请求

## 访问日志

```go
func withLog(next http.Handler, log *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := &statusWriter{ResponseWriter: w, status: 200}
		next.ServeHTTP(rw, r)
		log.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rw.status,
			"duration", time.Since(start).String(),
		)
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}
```

注意：包装 `ResponseWriter` 后，`Flush`、`Hijack`、`Push` 等接口可能丢失。代理流式响应需要实现 `http.Flusher`：

```go
func (w *statusWriter) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}
```

## 优雅退出

```go
ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
defer stop()

go func() {
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}()

<-ctx.Done()
shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()
_ = srv.Shutdown(shutdownCtx)
```

`Shutdown` 会等待在途请求；反向代理的长连接可能拖到超时，所以超时要设。

## 测试

```go
func TestProxy(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Backend", "yes")
		fmt.Fprint(w, "hello")
	}))
	defer backend.Close()

	target, _ := url.Parse(backend.URL)
	g := newGateway(target, 4, slog.Default())
	front := httptest.NewServer(g)
	defer front.Close()

	resp, err := http.Get(front.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.Header.Get("X-Proxy") != "mdssg-gateway" {
		t.Error("missing proxy header")
	}
}
```

测试要覆盖：正常转发、后端 500、后端超时、并发上限、客户端取消。

## 常见错误

- 把目标 URL 做成请求参数，变成开放代理
- 不限制并发，后端被打穿
- 只设 `ReadTimeout`，不设上游超时
- 包装 ResponseWriter 丢失 Flush，流式响应卡住
- 在代理层修改请求 body 但没重置 ContentLength
- 不做优雅退出，发布时 502

## 工程笔记

- 目标地址来自配置，不来自用户
- 并发、超时、body 大小都要有限制
- 代理只做转发和边界，不塞业务逻辑
- 先测失败后端，再测成功
- 日志记录状态码和耗时

## 验证

1. 给代理加请求 ID，并透传到后端。
2. 用信号量实现并发上限，压测观察 503。
3. 给 `statusWriter` 补全 `Flusher`，测试流式响应。
4. 实现一个简单的令牌桶限流（不引入第三方库）。

下一章：[项目 04｜单二进制部署](/posts/amber-book/go/projects/release/)。
