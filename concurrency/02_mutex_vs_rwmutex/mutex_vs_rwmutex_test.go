// Package mutex_vs_rwmutex benchmarks sync.Mutex against sync.RWMutex under workloads
// with varying read/write ratios. RWMutex allows concurrent readers but adds overhead
// for writes; it outperforms Mutex only when reads dominate.
package mutex_vs_rwmutex

import (
	"sync"
	"testing"
)

// readRatios controls the fraction of operations that are reads in each sub-benchmark.
// Combine with scales to build a read-ratio × goroutine-count matrix.
var scales = []struct {
	name       string
	goroutines int
	readRatio  float64 // fraction of ops that are reads (0.0–1.0)
}{
	{"Small_ReadHeavy", 2, 0.95},
	{"Medium_Mixed", 16, 0.50},
	{"Large_WriteHeavy", 64, 0.05},
}

// BenchmarkMutex measures concurrent access to a shared counter protected by
// sync.Mutex, which serialises all readers and writers without distinction.
func BenchmarkMutex(b *testing.B) {
	for _, s := range scales {
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()
			var mu sync.Mutex
			shared := 0
			// readThreshold is the number of ops out of 100 that are reads.
			// Using a per-goroutine modulo counter keeps decision logic allocation-free.
			readThreshold := int(s.readRatio * 100)
			b.SetParallelism(s.goroutines)
			b.RunParallel(func(pb *testing.PB) {
				ops := 0
				for pb.Next() {
					ops++
					if ops%100 < readThreshold {
						mu.Lock()
						_ = shared
						mu.Unlock()
					} else {
						mu.Lock()
						shared++
						mu.Unlock()
					}
				}
			})
		})
	}
}

// BenchmarkRWMutex measures the same workload protected by sync.RWMutex, allowing
// multiple concurrent readers. Expect gains only when readRatio is high.
func BenchmarkRWMutex(b *testing.B) {
	for _, s := range scales {
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()
			var mu sync.RWMutex
			shared := 0
			readThreshold := int(s.readRatio * 100)
			b.SetParallelism(s.goroutines)
			b.RunParallel(func(pb *testing.PB) {
				ops := 0
				for pb.Next() {
					ops++
					if ops%100 < readThreshold {
						mu.RLock()
						_ = shared
						mu.RUnlock()
					} else {
						mu.Lock()
						shared++
						mu.Unlock()
					}
				}
			})
		})
	}
}
