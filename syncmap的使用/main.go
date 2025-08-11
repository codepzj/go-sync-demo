package main

import (
	"fmt"
	"sync"
)

func main() {
	var m sync.Map

	// 写入
	m.Store("name", "codepzj")

	// 读取
	name, ok := m.Load("name")
	if !ok {
		fmt.Println("name不存在")
	}
	fmt.Println("name:", name)

	// 删除
	m.Delete("name")

	// 读取
	name, ok = m.Load("name")
	if !ok {
		fmt.Println("name不存在")
	}
	fmt.Println("name:", name)

	// 读取如果没有则写入
	m.LoadOrStore("name", "codepzj")
	name, _ = m.Load("name")
	fmt.Println(name)

	m.LoadOrStore("name", "pzj")
	name, _ = m.Load("name")
	fmt.Println(name)
}
