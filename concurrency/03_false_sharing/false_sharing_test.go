// Package false_sharing benchmarks the performance penalty of false sharing:
// when two goroutines write to different variables that happen to share the same
// CPU cache line (~64 bytes on amd64), updates from one core silently invalidate
// the line in every other core's cache. Padding each variable to 64 bytes prevents this.
package false_sharing

import (
	"sync"
	"sync/atomic"
	"testing"
	"unsafe"
)

// cacheLineSize is the cache line width on common amd64/arm64 hardware.
const cacheLineSize = 64

// SharedCounters places two hot counters adjacently — likely on the same cache line.
// Both fields fit within one 64-byte line, so a write to A invalidates the cached
// copy of B on all other cores, and vice-versa.
type SharedCounters struct {
	A int64
	B int64
}

// PaddedCounters isolates each counter to its own cache line using explicit padding.
// The blank field after A consumes the remaining 56 bytes of the first cache line,
// ensuring B lands at the start of the next line and is never co-located with A.
type PaddedCounters struct {
	A int64
	_ [cacheLineSize - unsafe.Sizeof(int64(0))]byte //nolint:unused
	B int64
	_ [cacheLineSize - unsafe.Sizeof(int64(0))]byte //nolint:unused
}

var scales = []struct {
	name       string
	iterations int
}{
	{"Small", 10_000},
	{"Medium", 1_000_000},
	{"Large", 100_000_000},
}

// BenchmarkCounters_FalseSharing runs two goroutines that each spin-increment a
// separate counter in SharedCounters. Cache-line bouncing between cores degrades throughput.
func BenchmarkCounters_FalseSharing(b *testing.B) {
	for _, s := range scales {
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				var c SharedCounters
				var wg sync.WaitGroup
				wg.Add(2)
				go func() {
					defer wg.Done()
					for range s.iterations {
						atomic.AddInt64(&c.A, 1)
					}
				}()
				go func() {
					defer wg.Done()
					for range s.iterations {
						atomic.AddInt64(&c.B, 1)
					}
				}()
				wg.Wait()
			}
		})
	}
}

// BenchmarkCounters_Padded runs the identical two-goroutine pattern using PaddedCounters
// so that A and B reside on separate cache lines, eliminating the sharing penalty.
func BenchmarkCounters_Padded(b *testing.B) {
	for _, s := range scales {
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				var c PaddedCounters
				var wg sync.WaitGroup
				wg.Add(2)
				go func() {
					defer wg.Done()
					for range s.iterations {
						atomic.AddInt64(&c.A, 1)
					}
				}()
				go func() {
					defer wg.Done()
					for range s.iterations {
						atomic.AddInt64(&c.B, 1)
					}
				}()
				wg.Wait()
			}
		})
	}
}
