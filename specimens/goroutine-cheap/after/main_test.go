package main

import (
	"context"
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestSendersExitOnCancel(t *testing.T) {
	before := runtime.NumGoroutine()
	ctx, cancel := context.WithCancel(context.Background())
	ch := make(chan int)
	var wg sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			select {
			case ch <- i:
			case <-ctx.Done():
			}
		}(i)
	}

	time.Sleep(20 * time.Millisecond)
	cancel()
	wg.Wait()
	runtime.GC()

	if got := runtime.NumGoroutine(); got > before+2 {
		t.Fatalf("goroutines after cancel = %d, before = %d", got, before)
	}
}
