// Package context_cancellation benchmarks goroutine fan-out with and without
// context-based cancellation. Without a context, leaked goroutines must be joined
// through other means (channels, WaitGroups); with context, the cancellation signal
// is broadcast instantly to all descendants via the context tree.
package context_cancellation

import (
	"context"
	"sync"
	"testing"
)

var scales = []struct {
	name       string
	goroutines int
}{
	{"Small", 10},
	{"Medium", 500},
	{"Large", 5_000},
}

// BenchmarkGoroutines_NoCancel launches goroutines that run until explicitly joined
// via a sync primitive, without any cancellation mechanism. This baseline captures
// pure goroutine scheduling and channel-drain overhead.
func BenchmarkGoroutines_NoCancel(b *testing.B) {
	for _, s := range scales {
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				done := make(chan struct{})
				var wg sync.WaitGroup
				wg.Add(s.goroutines)
				for range s.goroutines {
					go func() {
						defer wg.Done()
						<-done // block until the broadcast close
					}()
				}
				close(done) // broadcast: unblock all goroutines simultaneously
				wg.Wait()
			}
		})
	}
}

// BenchmarkGoroutines_WithCancel measures the same fan-out pattern wrapped with
// context.WithCancel. Each goroutine selects on ctx.Done() to detect early termination.
// Compare the overhead of propagating cancellation at each scale.
func BenchmarkGoroutines_WithCancel(b *testing.B) {
	for _, s := range scales {
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				ctx, cancel := context.WithCancel(context.Background())
				var wg sync.WaitGroup
				wg.Add(s.goroutines)
				for range s.goroutines {
					go func() {
						defer wg.Done()
						<-ctx.Done() // block until cancel() propagates the signal
					}()
				}
				cancel() // broadcast cancellation through the context tree
				wg.Wait()
			}
		})
	}
}
