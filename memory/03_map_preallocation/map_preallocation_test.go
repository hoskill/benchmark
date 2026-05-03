// Package map_preallocation benchmarks map construction with and without a capacity hint.
// The Go runtime grows maps by rehashing buckets; providing make(map[K]V, hint) avoids
// repeated rehashing during sequential insertions.
package map_preallocation

import "testing"

var scales = []struct {
	name string
	n    int
}{
	{"Small", 100},
	{"Medium", 10_000},
	{"Large", 1_000_000},
}

// BenchmarkMapInsert_NoPrealloc measures inserting n key-value pairs into a map
// initialised without a size hint, forcing the runtime to rehash multiple times.
func BenchmarkMapInsert_NoPrealloc(b *testing.B) {
	for _, s := range scales {
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				m := make(map[int]int)
				for i := range s.n {
					m[i] = i
				}
				_ = m
			}
		})
	}
}

// BenchmarkMapInsert_Prealloc measures the same insertions into a map pre-sized
// with make(map[int]int, n), eliminating bucket rehashing.
func BenchmarkMapInsert_Prealloc(b *testing.B) {
	for _, s := range scales {
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				m := make(map[int]int, s.n)
				for i := range s.n {
					m[i] = i
				}
				_ = m
			}
		})
	}
}
