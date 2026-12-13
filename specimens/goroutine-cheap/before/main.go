// Command before reproduces a goroutine leak: every sender blocks forever
// because nobody receives from the unbuffered channel.
package main

import (
	"fmt"
	"os"
	"runtime"
	"runtime/pprof"
	"time"
)

var ch = make(chan int)

func main() {
	runtime.GC()
	var before runtime.MemStats
	runtime.ReadMemStats(&before)
	base := runtime.NumGoroutine()

	const n = 50000
	for i := 0; i < n; i++ {
		go func(i int) {
			ch <- i // no receiver: this goroutine parks forever
		}(i)
	}

	time.Sleep(250 * time.Millisecond)
	runtime.GC()
	var after runtime.MemStats
	runtime.ReadMemStats(&after)

	fmt.Printf("goroutines_before=%d\n", base)
	fmt.Printf("goroutines_after=%d\n", runtime.NumGoroutine())
	fmt.Printf("stack_before_kb=%.1f\n", float64(before.StackInuse)/1024)
	fmt.Printf("stack_after_kb=%.1f\n", float64(after.StackInuse)/1024)
	fmt.Printf("heap_after_mb=%.1f\n", float64(after.HeapAlloc)/1024/1024)

	f, err := os.Create("goroutine.pprof")
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if err := pprof.Lookup("goroutine").WriteTo(f, 0); err != nil {
		panic(err)
	}
}
