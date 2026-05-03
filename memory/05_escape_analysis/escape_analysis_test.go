// Package escape_analysis benchmarks stack allocation versus heap allocation by
// controlling whether the compiler's escape analysis can prove a value does not
// outlive its enclosing function. Run with -gcflags='-m' to inspect decisions.
package escape_analysis

import "testing"

var scales = []struct {
	name string
	n    int
}{
	{"Small", 100},
	{"Medium", 10_000},
	{"Large", 1_000_000},
}

// point is a small value type used to demonstrate escape vs. stack allocation.
type point struct{ x, y int64 }

// BenchmarkAlloc_HeapEscape measures allocations where the value is forced onto
// the heap (e.g. by storing it in an interface, returning a pointer, or passing
// it to a non-inlined function that retains the address).
func BenchmarkAlloc_HeapEscape(b *testing.B) {
	for _, s := range scales {
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				for range s.n {
					val := &point{x: 1, y: 2}
					sink = val
				}
			}
		})
	}
}

// BenchmarkAlloc_StackOnly measures the same logical computation after refactoring
// so that values never escape — e.g. by passing structs by value, or keeping
// addresses strictly within the function scope.
func BenchmarkAlloc_StackOnly(b *testing.B) {
	for _, s := range scales {
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				var total int64
				for range s.n {
					val := point{x: 1, y: 2}
					total += val.x + val.y
				}
				_ = total
			}
		})
	}
}

// sink prevents the compiler from optimising away heap allocations entirely.
// Assign escaped values here to ensure they are not dead-code eliminated.
var sink any
