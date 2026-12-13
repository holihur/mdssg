# 翻车标本：goroutine 很便宜，直到它不是

复现：

```bash
cd specimens/goroutine-cheap
go run ./before | tee /tmp/leak.txt
go tool pprof -top -nodecount=5 goroutine.pprof
go run ./after
```

实测（Go 1.27.4 / linux-amd64）：

```text
goroutines_before=1
goroutines_after=50001
stack_before_kb=288.0
stack_after_kb=100288.0
heap_after_mb=28.8
```

修复后：

```text
goroutines_after=1
stack_after_kb=704.0
```

关键不是“goroutine 创建贵”，而是**无人回收时它会一直占着栈、调度器和 channel 等待队列**。
