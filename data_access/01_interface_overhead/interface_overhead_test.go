// Package interface_overhead benchmarks direct method dispatch on a concrete type
// versus dispatch through an interface. Interface calls require an indirect function
// call through the itab pointer, preventing inlining and adding one pointer dereference.
// The gap widens when the method body is small enough that inlining would otherwise
// eliminate the call entirely.
package interface_overhead

import "testing"

// Doer is the interface used in the indirect-dispatch benchmarks.
type Doer interface {
	Do(n int) int
}

// ConcreteWorker is the concrete type used in both benchmarks.
type ConcreteWorker struct{}

// Do performs a lightweight arithmetic computation. The body is intentionally
// trivial so the compiler would inline it for concrete calls — making the
// interface dispatch penalty visible by contrast.
//
//go:noinline
func (w ConcreteWorker) Do(n int) int {
	return n * 2
}

var scales = []struct {
	name string
	n    int
}{
	{"Small", 100},
	{"Medium", 10_000},
	{"Large", 1_000_000},
}

// BenchmarkDispatch_Concrete calls Do() directly on a ConcreteWorker value.
// Because the receiver is a concrete type the compiler can devirtualise and
// inline the call, eliminating both the indirect branch and the function-call
// frame entirely at Small/Medium scales.
func BenchmarkDispatch_Concrete(b *testing.B) {
	w := ConcreteWorker{}
	for _, s := range scales {
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				var sum int
				for i := 0; i < s.n; i++ {
					sum += w.Do(i)
				}
				_ = sum
			}
		})
	}
}

// BenchmarkDispatch_Interface calls the same Do() method via the Doer interface.
// Every call is an indirect dispatch through the itab vtable; the compiler cannot
// inline through an interface, so the function-call overhead is paid every iteration.
func BenchmarkDispatch_Interface(b *testing.B) {
	var d Doer = ConcreteWorker{}
	for _, s := range scales {
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				var sum int
				for i := 0; i < s.n; i++ {
					sum += d.Do(i)
				}
				_ = sum
			}
		})
	}
}
