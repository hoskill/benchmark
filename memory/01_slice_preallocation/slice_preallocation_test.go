// Package slice_preallocation benchmarks the cost of growing a slice dynamically
// via repeated append() calls versus pre-allocating the full capacity upfront with make().
// The compiler cannot eliminate the repeated reallocation in the non-optimized path,
// making this a reliable signal for heap pressure and GC overhead at scale.
package slice_preallocation

import "testing"

// scales defines the three data-size tiers used by every sub-benchmark.
// Small  → fits comfortably in L1/L2 cache
// Medium → exercises L3 / main-memory bandwidth
// Large  → stresses allocator and GC
var scales = []struct {
	name string
	n    int
}{
	{"Small", 100},
	{"Medium", 10_000},
	{"Large", 1_000_000},
}

// BenchmarkSliceAppend_NoPrealloc measures the cost of building a slice
// by appending one element at a time without reserving capacity in advance.
// Each doubling of the backing array triggers a heap allocation + copy.
func BenchmarkSliceAppend_NoPrealloc(b *testing.B) {
	for _, s := range scales {
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				var result []int
				for i := range s.n {
					result = append(result, i)
				}
				_ = result
			}
		})
	}
}

// BenchmarkSliceAppend_Prealloc measures the same workload after reserving
// the exact capacity with make([]int, 0, n), eliminating all reallocation.
func BenchmarkSliceAppend_Prealloc(b *testing.B) {
	for _, s := range scales {
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				result := make([]int, 0, s.n)
				for i := range s.n {
					result = append(result, i)
				}
				_ = result
			}
		})
	}
}
