// Command after shows the same senders exiting when cancellation is observed.
package main

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"time"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	ch := make(chan int)

	const n = 50000
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			select {
			case ch <- i:
			case <-ctx.Done():
				return
			}
		}(i)
	}

	time.Sleep(100 * time.Millisecond)
	cancel()
	wg.Wait()

	runtime.GC()
	var after runtime.MemStats
	runtime.ReadMemStats(&after)
	fmt.Printf("goroutines_after=%d\n", runtime.NumGoroutine())
	fmt.Printf("stack_after_kb=%.1f\n", float64(after.StackInuse)/1024)
}
