package main

import (
	"sync"
	"testing"
)


type SmallBuffer struct {
	data [1024]byte
}

var globalBuf *SmallBuffer

func BenchmarkWithoutPool(b *testing.B) {
	for i := 0; i < b.N; i++ {
		buf := &SmallBuffer{}
		globalBuf = buf
	}
}

func BenchmarkWithPool(b *testing.B) {
	var pool = sync.Pool{
		New: func() any {
			return &SmallBuffer{}
		},
	}

	for i := 0; i < b.N; i++ {
		buf := pool.Get().(*SmallBuffer)
		globalBuf = buf

		pool.Put(buf)
	}
}
