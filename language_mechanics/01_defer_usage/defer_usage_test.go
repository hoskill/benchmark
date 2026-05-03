// Package defer_usage benchmarks the overhead of the defer statement, particularly
// inside tight loops. Each defer records the deferred call on the goroutine's stack
// frame; in a loop this cost compounds per iteration. The optimised approach moves
// cleanup outside the loop or uses an explicit function call instead of defer.
package defer_usage

import (
	"sync"
	"testing"
)

var scales = []struct {
	name string
	n    int
}{
	{"Small", 100},
	{"Medium", 10_000},
	{"Large", 1_000_000},
}

var mu sync.Mutex

// criticalSectionWithDefer acquires mu, registers a deferred Unlock, and
// performs one unit of work. Wrapping the loop body in a named function is
// required to make the defer meaningful per-iteration: a defer inside a plain
// loop would execute only when the *enclosing function* returns, not each turn.
//
//go:noinline
func criticalSectionWithDefer() {
	mu.Lock()
	defer mu.Unlock()
	// simulate a trivial critical-section body
}

// BenchmarkDefer_InLoop calls criticalSectionWithDefer in a tight loop,
// paying the defer push/pop cost on every iteration.
func BenchmarkDefer_InLoop(b *testing.B) {
	for _, s := range scales {
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				for i := 0; i < s.n; i++ {
					criticalSectionWithDefer()
				}
			}
		})
	}
}

// BenchmarkDefer_OutsideLoop replaces defer with an explicit Unlock call,
// eliminating the per-iteration defer overhead while preserving identical behaviour.
func BenchmarkDefer_OutsideLoop(b *testing.B) {
	for _, s := range scales {
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				for i := 0; i < s.n; i++ {
					mu.Lock()
					// simulate critical-section body
					mu.Unlock() // explicit call — no defer stack manipulation
				}
			}
		})
	}
}

// singleDeferWithLoop acquires mu once at function entry (canonical defer usage),
// then performs n iterations of non-locking work inside the protected region.
// The single defer cost is amortised across all n iterations.
//
//go:noinline
func singleDeferWithLoop(n int) {
	mu.Lock()
	defer mu.Unlock()
	for i := 0; i < n; i++ {
		_ = i // non-locking work
	}
}

// BenchmarkDefer_SingleUse shows that defer at function entry — its idiomatic
// and intended use — carries negligible overhead relative to the work performed,
// because the push/pop happens once regardless of how much work follows.
func BenchmarkDefer_SingleUse(b *testing.B) {
	for _, s := range scales {
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				singleDeferWithLoop(s.n)
			}
		})
	}
}
