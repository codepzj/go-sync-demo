package main

import (
	"fmt"
	"sync"
	"time"
)

var mu sync.Mutex
var wg sync.WaitGroup
var sem = make(chan struct{}, 10)

func add(x *int) {
	defer wg.Done()
	defer func() {
		<-sem
	}()
	sem <- struct{}{}
	mu.Lock()
	*x = *x + 1
	mu.Unlock()
}

func main() {
	now := time.Now()
	var num = 0
	var n int = 1000000
	wg.Add(n)
	for i := 0; i < n; i++ {
		go add(&num)
	}
	wg.Wait()
	fmt.Println("num", num)
	fmt.Println("时间过去了", time.Since(now))
}
