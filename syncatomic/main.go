package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

var wg sync.WaitGroup

func main() {
	var sum int64 = 0
	for range 1000 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			atomic.AddInt64(&sum, 1)
		}()
	}
	wg.Wait()
	fmt.Println("sum值为:", sum)
}
