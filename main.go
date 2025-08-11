package main

import (
	"fmt"
	"sync"
	"time"
)

type BigFile struct {
	Size float64
}

func NewBigFile() *BigFile {
	return &BigFile{
		Size: 102400,
	}
}

func main() {
	p := sync.Pool{
		New: func() any {
			fmt.Println("调用大文件初始化函数")
			return NewBigFile()
		},
	}

	bigFile := p.Get().(*BigFile)
	fmt.Printf("bigFile: %+v,addr:%p\n", bigFile, bigFile)

	// 放回内存池
	p.Put(bigFile)

	// 活跃的 goroutine（或者程序中的任何地方）没有保持对 sync.Pool 里对象的引用，而这个对象只存在于池中，那么一旦 GC 运行，GC 会把这个对象认定为“可回收”，池里的对象就会被清理掉。

	fmt.Println("等待1秒...")
	time.Sleep(1 * time.Second)

	bigFile = p.Get().(*BigFile)
	fmt.Printf("bigFile: %+v,addr:%p\n", bigFile, bigFile)
}
