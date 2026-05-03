// Package sync_pool benchmarks fresh heap allocation per operation versus reusing
// objects via sync.Pool. Pool allows the GC to reclaim objects under memory pressure
// while short-circuiting the allocator on the hot path.
package sync_pool

import (
	"sync"
	"testing"
)

// bufSize is the fixed size of the reusable byte buffer in each benchmark.
const bufSize = 4096

// scales controls the parallelism multiplier passed to b.SetParallelism.
// The actual goroutine count = parallelism * GOMAXPROCS, so on an 8-core machine
// "Large" (64) spawns 512 goroutines — enough to stress the pool's per-P caches.
var scales = []struct {
	name        string
	parallelism int
}{
	{"Small", 1},
	{"Medium", 8},
	{"Large", 64},
}

// noPoolSink is a package-level variable that forces the buffer allocated in
// BenchmarkAlloc_NoPool to escape to the heap, preventing the compiler from
// stack-allocating make([]byte, bufSize) when escape analysis proves no other escape.
var noPoolSink []byte

// BenchmarkAlloc_NoPool measures the cost of allocating a new byte buffer on
// every operation, exercising the allocator and GC at the configured concurrency level.
func BenchmarkAlloc_NoPool(b *testing.B) {
	for _, s := range scales {
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetParallelism(s.parallelism)
			b.RunParallel(func(pb *testing.PB) {
				for pb.Next() {
					buf := make([]byte, bufSize)
					buf[0] = 1
					noPoolSink = buf // escape to heap
				}
			})
		})
	}
}

// BenchmarkAlloc_WithPool measures the same workload with sync.Pool, returning
// buffers after use so subsequent iterations can skip the allocator entirely.
// A fresh pool is created per sub-benchmark to avoid state leaking between scales.
func BenchmarkAlloc_WithPool(b *testing.B) {
	for _, s := range scales {
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetParallelism(s.parallelism)
			pool := &sync.Pool{
				New: func() any {
					return make([]byte, bufSize)
				},
			}
			b.RunParallel(func(pb *testing.PB) {
				for pb.Next() {
					buf := pool.Get().([]byte)
					buf[0] = 1
					pool.Put(buf)
				}
			})
		})
	}
}
