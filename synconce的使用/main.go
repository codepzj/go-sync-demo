package main

import (
	"fmt"
	"sync"
)

var once sync.Once
var wg sync.WaitGroup

func initialize() {
	defer wg.Done()
	once.Do(func() {
		fmt.Println("初始化")
	})
}

func main() {
	wg.Add(3)
	for range 3 {
		go initialize()
	}
	wg.Wait()
	fmt.Println("主goroutine结束")
}
