---
title: 12 项目 02｜HTTP JSON 服务
date: 2026-12-12
tags: [go, 琥珀书]
description: net/http 路由、中间件、超时、请求限制、优雅退出和 httptest。
---

> **本章产出**：一个只依赖标准库、能压测、能优雅退出的 JSON API。

Go 的 `net/http` 足够写生产服务。关键不是路由多花哨，而是**边界**：超时、大小、错误、退出。

```mermaid
flowchart LR
  A[请求] --> B[日志/恢复]
  B --> C[超时]
  C --> D[路由]
  D --> E[handler]
  E --> F[JSON]
```

## 路由

Go 1.22 的 `ServeMux` 支持方法和路径参数：

```go
mux := http.NewServeMux()
mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
})
mux.HandleFunc("GET /items/{id}", s.getItem)
mux.HandleFunc("POST /items", s.createItem)
```

- 模式冲突会在启动时 panic，早暴露
- 路径参数用 `r.PathValue("id")`
- 方法不匹配返回 405
- 复杂路由再考虑第三方库，不要一开始就上框架

## 服务结构

```go
type Server struct {
	store Store
	log   *slog.Logger
}

type Item struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
```

```go
func (s *Server) getItem(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	item, ok := s.store.Get(r.Context(), id)
	if !ok {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, item)
}
```

## JSON 边界

```go
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		// 响应已经写出，只能记录
	}
}
```

```go
func decodeJSON(r *http.Request, dst any) error {
	defer r.Body.Close()
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("decode body: %w", err)
	}
	return nil
}
```

- 限制 body 大小，防止内存打爆
- `DisallowUnknownFields` 让拼写错误暴露
- 检查 `Content-Type`
- 只解码一次，解码后 body 不能再读
- 错误响应不要泄漏内部细节

## 中间件

```go
type middleware func(http.Handler) http.Handler

func withRecover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				log.Printf("panic: %v", v)
				http.Error(w, "internal error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func withTimeout(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
```

- 中间件顺序从外到内：日志 → 恢复 → 超时 → 路由
- 超时后 handler 可能仍在跑，必须尊重 context
- recover 后不要再写业务响应
- 日志中间件记录状态码、耗时、请求 ID

## http.Server 超时

```go
srv := &http.Server{
	Addr:              ":8080",
	Handler:           handler,
	ReadHeaderTimeout: 5 * time.Second,
	ReadTimeout:       10 * time.Second,
	WriteTimeout:      15 * time.Second,
	IdleTimeout:       60 * time.Second,
}
```

- `ReadHeaderTimeout` 防慢速 header 攻击
- `ReadTimeout` 限制整个请求读取
- `WriteTimeout` 限制响应写入
- `IdleTimeout` 控制 keep-alive
- 不要只依赖 handler 里的 context 超时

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
if err := srv.Shutdown(shutdownCtx); err != nil {
	log.Printf("shutdown: %v", err)
}
```

## httptest

```go
func TestGetItem(t *testing.T) {
	s := &Server{store: fakeStore{...}}
	req := httptest.NewRequest("GET", "/items/42", nil)
	rec := httptest.NewRecorder()

	s.getItem(rec, req)

	if rec.Code != 200 {
		t.Fatalf("status = %d", rec.Code)
	}
	var got Item
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
}
```

需要完整路由/中间件时，用 `httptest.NewServer`；它会启动真实 HTTP，但端口自动分配。

## 常见错误

- 不限制请求 body
- 没有读写超时
- 超时后继续写响应
- panic 打挂整个进程
- JSON 错误直接返回内部 err
- `Shutdown` 没有超时
- 在 handler 里启动不受控 goroutine

## 工程笔记

- 先定错误格式和状态码
- 所有外部输入都要限制大小
- 超时从 server 和 context 两层设
- handler 不拥有 goroutine 生命周期
- 退出是可测试的功能

## 验证

1. 实现 `GET /items/{id}` 和 `POST /items`，带 JSON 限制。
2. 加请求 ID 日志中间件，记录状态码和耗时。
3. 用 `httptest` 测 404、非法 JSON、超大 body。
4. 用 `curl` 和 `hey`/`wrk` 压测，观察超时和退出。

下一章：[项目 03｜反向代理与限流](/posts/amber-book/go/projects/proxy/)。
