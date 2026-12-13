---
title: 11 项目 01｜并发健康检查 CLI
date: 2026-12-12
tags: [go, 琥珀书]
description: 用 net/http、goroutine 和 context 写一个限并发、带超时、退出码清晰的 healthcheck。
---

> **本章产出**：一个能并发检查多个 URL、限制并发、尊重超时、可进 CI 的 Go CLI。

Go 的发挥空间不在“手写所有权”，而在**把网络、并发和进程边界组合成一个可靠工具**。

这个项目用标准库完成：

```mermaid
flowchart LR
  A[URL 列表] --> B[有界并发]
  B --> C[http.Client]
  C --> D[状态码/延迟]
  D --> E[排序输出]
  E --> F[退出码]
```

## 规格

```text
healthcheck [-c N] [-timeout D] URL...

输入：一个或多个 http/https URL
输出：STATUS\tLATENCY\tURL，按输入顺序
退出码：
  0 全部成功（2xx）
  1 至少一个失败
  2 参数错误
```

```bash
healthcheck -c 8 -timeout 3s \
  https://example.com \
  https://example.com/healthz
```

## 参数

```go
type options struct {
	concurrency int
	timeout     time.Duration
	urls        []string
}

func parseArgs(args []string) (options, error) {
	fs := flag.NewFlagSet("healthcheck", flag.ContinueOnError)
	concurrency := fs.Int("c", 8, "max concurrent requests")
	timeout := fs.Duration("timeout", 5*time.Second, "per-request timeout")
	if err := fs.Parse(args); err != nil {
		return options{}, err
	}
	if *concurrency <= 0 {
		return options{}, fmt.Errorf("-c must be positive")
	}
	if *timeout <= 0 {
		return options{}, fmt.Errorf("-timeout must be positive")
	}
	if fs.NArg() == 0 {
		return options{}, fmt.Errorf("at least one URL is required")
	}
	return options{concurrency: *concurrency, timeout: *timeout, urls: fs.Args()}, nil
}
```

## 检查逻辑

```go
type result struct {
	url     string
	status  int
	latency time.Duration
	err     error
}

func check(ctx context.Context, client *http.Client, url string) result {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return result{url: url, err: fmt.Errorf("build request: %w", err)}
	}

	start := time.Now()
	resp, err := client.Do(req)
	latency := time.Since(start)
	if err != nil {
		return result{url: url, latency: latency, err: err}
	}
	defer resp.Body.Close()

	// 不读取 body 会阻止连接复用；限制上限，避免恶意大响应。
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return result{url: url, status: resp.StatusCode, latency: latency,
			err: fmt.Errorf("unexpected status %d", resp.StatusCode)}
	}
	return result{url: url, status: resp.StatusCode, latency: latency}
}
```

关键点：

- `NewRequestWithContext` 让取消传到网络层
- 必须关闭 body；否则连接泄漏
- 读取并丢弃 body，连接才能复用
- 限制读取大小，防止内存被打爆
- 延迟包含 DNS、连接、TLS、首字节和 body 读取

## 有界并发

```go
func run(ctx context.Context, opts options, client *http.Client, out, errOut io.Writer) int {
	results := make([]result, len(opts.urls))
	sem := make(chan struct{}, opts.concurrency)
	var wg sync.WaitGroup

	for i, url := range opts.urls {
		i, url := i, url
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			reqCtx, cancel := context.WithTimeout(ctx, opts.timeout)
			defer cancel()
			results[i] = check(reqCtx, client, url)
		}()
	}
	wg.Wait()

	failed := 0
	for _, r := range results {
		if r.err != nil {
			failed++
			fmt.Fprintf(out, "FAIL\t%s\t%s\t%v\n", r.latency.Round(time.Millisecond), r.url, r.err)
			continue
		}
		fmt.Fprintf(out, "OK\t%s\t%d\t%s\n", r.latency.Round(time.Millisecond), r.status, r.url)
	}
	if failed > 0 {
		fmt.Fprintf(errOut, "%d/%d checks failed\n", failed, len(results))
		return 1
	}
	return 0
}
```

- 信号量 `sem` 限制同时进行的检查
- 每个请求有独立超时
- 结果写索引，输出顺序与输入一致
- 不在 goroutine 里直接写 stdout，避免交错

## HTTP Client

```go
client := &http.Client{
	Transport: &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   10,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   5 * time.Second,
		ResponseHeaderTimeout: 5 * time.Second,
	},
}
```

- 复用 `http.Client`，不要每次请求新建
- `ResponseHeaderTimeout` 防止服务器只发 header 不返回
- 连接池参数根据目标数量调整
- 不要禁用 TLS 校验来“让测试通过”

## main 与退出码

```go
func main() {
	os.Exit(runCLI(os.Args[1:], os.Stdout, os.Stderr))
}

func runCLI(args []string, out, errOut io.Writer) int {
	opts, err := parseArgs(args)
	if err != nil {
		fmt.Fprintln(errOut, "healthcheck:", err)
		return 2
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	return run(ctx, opts, defaultClient(), out, errOut)
}
```

`signal.NotifyContext` 让 Ctrl+C 取消所有在途请求。

## 测试

```go
func TestRunChecksURLs(t *testing.T) {
	ok := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer ok.Close()
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer bad.Close()

	opts := options{concurrency: 2, timeout: time.Second, urls: []string{ok.URL, bad.URL}}
	var out, errOut bytes.Buffer
	code := run(context.Background(), opts, ok.Client(), &out, &errOut)
	if code != 1 {
		t.Fatalf("exit = %d, want 1", code)
	}
	if !strings.Contains(out.String(), "FAIL") || !strings.Contains(out.String(), bad.URL) {
		t.Fatalf("output = %q", out.String())
	}
}
```

## 这为什么是 Go 的题

Rust 的同题会围绕所有权、生命周期和 async executor；Go 的重点是：

- `net/http` 自带生产级客户端
- goroutine + channel 做并发控制
- `context` 统一取消和超时
- 单二进制直接进 CI

不需要框架，也不需要运行时依赖。

## 常见错误

- 每次请求新建 Client，连接无法复用
- 不关闭响应 body
- 不读 body，连接池退化
- 无限制启动 goroutine
- 在 goroutine 里直接写共享 buffer
- 忽略非 2xx
- 超时只设在 Client，不传到请求 context

## 工程笔记

- 并发数、超时、响应大小都要有上限
- 结果按输入顺序输出，测试才稳定
- stdout 放结果，stderr 放诊断
- 退出码是 CI 的接口
- 先让单 URL 正确，再并发

## 验证

1. 增加 `-json` 输出，字段包含 url/status/latency/error。
2. 增加 `-retry N`，只对 5xx 和网络错误重试。
3. 增加速率限制（例如每秒最多 10 个请求）。
4. 用 `httptest` 测超时、非 2xx、非法 URL 和取消。

下一章：[项目 02｜HTTP JSON 服务](/posts/amber-book/go/projects/http/)。
