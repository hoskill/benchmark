// Package loop_optimization benchmarks several loop-level micro-optimisations:
//   - Bounds-check elimination: access slice via index vs. range to let the compiler
//     hoist the bounds check out of the inner loop.
//   - Strength reduction: replace multiplication inside a loop with addition.
//   - Loop unrolling: manually process multiple elements per iteration to reduce
//     loop-control overhead (branch + counter update).
//   - AoS vs SoA memory layout: []Pair (Array of Structs) vs separate []int slices
//     (Structure of Arrays) — the latter enables per-field SIMD vectorisation.
//
// Note: modern compilers apply many of these automatically at higher -O levels;
// benchmarks here are intended to make the difference observable and measurable.
package loop_optimization

import "testing"

// Pair is a minimal two-field struct (Array of Structs layout).
// Fields A and B are interleaved in memory: A0 B0 A1 B1 A2 B2 …
// This layout prevents per-field SIMD vectorisation.
type Pair struct {
	A, B int
}

var scales = []struct {
	name string
	n    int
}{
	{"Small", 1_000},
	{"Medium", 100_000},
	{"Large", 10_000_000},
}

// BenchmarkLoop_Naive sums a slice using a standard index-based for loop with no
// manual optimisation. The compiler may or may not eliminate bounds checks.
func BenchmarkLoop_Naive(b *testing.B) {
	for _, s := range scales {
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()
			data := make([]int64, s.n)
			for i := range data {
				data[i] = int64(i + 1)
			}
			b.ResetTimer()
			for b.Loop() {
				var sum int64
				for i := 0; i < len(data); i++ {
					sum += data[i]
				}
				_ = sum
			}
		})
	}
}

// BenchmarkLoop_RangeValue sums the same slice using a range-over-value loop.
// The range form gives the compiler a clear proof that the index is always
// in-bounds, enabling bounds-check elimination (BCO) and better auto-vectorisation.
func BenchmarkLoop_RangeValue(b *testing.B) {
	for _, s := range scales {
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()
			data := make([]int64, s.n)
			for i := range data {
				data[i] = int64(i + 1)
			}
			b.ResetTimer()
			for b.Loop() {
				var sum int64
				for _, v := range data {
					sum += v
				}
				_ = sum
			}
		})
	}
}

// BenchmarkLoop_Unrolled manually unrolls the loop body 4× per iteration to reduce
// branch and counter-update frequency. Effective when the loop body is very small
// and the CPU's branch predictor is the primary bottleneck.
func BenchmarkLoop_Unrolled(b *testing.B) {
	for _, s := range scales {
		// Trim to the nearest multiple of 4 to avoid out-of-bounds in the unrolled body.
		n := s.n - (s.n % 4)
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()
			data := make([]int64, n)
			for i := range data {
				data[i] = int64(i + 1)
			}
			b.ResetTimer()
			for b.Loop() {
				var sum int64
				for i := 0; i < len(data); i += 4 {
					sum += data[i] + data[i+1] + data[i+2] + data[i+3]
				}
				_ = sum
			}
		})
	}
}

// BenchmarkLoop_StrengthReduction compares multiplying the loop index by a stride
// on every iteration (naive) against maintaining a running additive offset
// (strength-reduced). The stride is a deliberate non-power-of-two so the compiler
// cannot replace the multiply with a cheaper shift.
//
// Each scale level contains two sub-benchmarks — "/Naive_Multiply" and
// "/Strength_Reduced" — for direct side-by-side comparison.
func BenchmarkLoop_StrengthReduction(b *testing.B) {
	const stride = 7 // non-power-of-two: prevents compiler constant-folding to a shift
	for _, s := range scales {
		data := make([]int64, s.n*stride)
		for i := range data {
			data[i] = int64(i + 1)
		}

		b.Run(s.name+"/Naive_Multiply", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				var sum int64
				for i := 0; i < s.n; i++ {
					sum += data[i*stride] // index recomputed via multiply each iteration
				}
				_ = sum
			}
		})

		b.Run(s.name+"/Strength_Reduced", func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				var sum int64
				offset := 0
				for i := 0; i < s.n; i++ {
					sum += data[offset]
					offset += stride // increment replaces the per-iteration multiply
				}
				_ = sum
			}
		})
	}
}

// BenchmarkLoop_Struct_Naive sums Pair.A + Pair.B over a []Pair slice using a
// standard index-based loop. The struct element is 16 bytes (two int fields),
// so SIMD vectorisation is harder than for a packed []int64.
func BenchmarkLoop_Struct_Naive(b *testing.B) {
	for _, s := range scales {
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()
			data := make([]Pair, s.n)
			for i := range data {
				data[i] = Pair{A: i + 1, B: i + 2}
			}
			b.ResetTimer()
			for b.Loop() {
				var sum int
				for i := 0; i < len(data); i++ {
					sum += data[i].A + data[i].B
				}
				_ = sum
			}
		})
	}
}

// BenchmarkLoop_Struct_RangeValue sums Pair.A + Pair.B using range-over-value.
// Each iteration copies the 16-byte Pair onto the stack; the compiler may
// optimise this copy away, but it cannot use the same packed-load SIMD path
// available for scalar slices.
func BenchmarkLoop_Struct_RangeValue(b *testing.B) {
	for _, s := range scales {
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()
			data := make([]Pair, s.n)
			for i := range data {
				data[i] = Pair{A: i + 1, B: i + 2}
			}
			b.ResetTimer()
			for b.Loop() {
				var sum int
				for _, v := range data {
					sum += v.A + v.B
				}
				_ = sum
			}
		})
	}
}

// BenchmarkLoop_Struct_Unrolled manually unrolls 4× over []Pair.
// Four struct reads per iteration give the CPU more independent memory
// operations to overlap, partially compensating for the wider element size.
func BenchmarkLoop_Struct_Unrolled(b *testing.B) {
	for _, s := range scales {
		n := s.n - (s.n % 4)
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()
			data := make([]Pair, n)
			for i := range data {
				data[i] = Pair{A: i + 1, B: i + 2}
			}
			b.ResetTimer()
			for b.Loop() {
				var sum int
				for i := 0; i < len(data); i += 4 {
					sum += data[i].A + data[i].B +
						data[i+1].A + data[i+1].B +
						data[i+2].A + data[i+2].B +
						data[i+3].A + data[i+3].B
				}
				_ = sum
			}
		})
	}
}

// --- Structure of Arrays (SoA) ---
//
// SoA stores each field in its own contiguous slice: A[0..n], B[0..n].
// Memory layout: A0 A1 A2 … An | B0 B1 B2 … Bn
// Each slice is a packed array of the same scalar type, which gives the
// compiler the same SIMD opportunity as a plain []int64 benchmark.

// BenchmarkLoop_SoA_Naive sums a[i] + b[i] using an index-based loop over
// two separate int slices. Both slices are accessed sequentially, so the
// hardware prefetcher handles each independently.
func BenchmarkLoop_SoA_Naive(b *testing.B) {
	for _, s := range scales {
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()
			a := make([]int, s.n)
			bSlice := make([]int, s.n)
			for i := range a {
				a[i] = i + 1
				bSlice[i] = i + 2
			}
			b.ResetTimer()
			for b.Loop() {
				var sum int
				for i := 0; i < len(a); i++ {
					sum += a[i] + bSlice[i]
				}
				_ = sum
			}
		})
	}
}

// BenchmarkLoop_SoA_RangeValue sums a[i] + b[i] using range over the A slice
// and an index into B. The compiler can vectorise the A iteration independently
// and may fuse both loads into a single SIMD pass.
func BenchmarkLoop_SoA_RangeValue(b *testing.B) {
	for _, s := range scales {
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()
			a := make([]int, s.n)
			bSlice := make([]int, s.n)
			for i := range a {
				a[i] = i + 1
				bSlice[i] = i + 2
			}
			b.ResetTimer()
			for b.Loop() {
				var sum int
				for i, v := range a {
					sum += v + bSlice[i]
				}
				_ = sum
			}
		})
	}
}

// BenchmarkLoop_SoA_Unrolled processes 4 index positions per iteration over
// the two SoA slices. Eight independent loads per iteration maximise ILP and
// give the compiler wider SIMD reuse opportunities.
func BenchmarkLoop_SoA_Unrolled(b *testing.B) {
	for _, s := range scales {
		n := s.n - (s.n % 4)
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()
			a := make([]int, n)
			bSlice := make([]int, n)
			for i := range a {
				a[i] = i + 1
				bSlice[i] = i + 2
			}
			b.ResetTimer()
			for b.Loop() {
				var sum int
				for i := 0; i < len(a); i += 4 {
					sum += a[i] + bSlice[i] +
						a[i+1] + bSlice[i+1] +
						a[i+2] + bSlice[i+2] +
						a[i+3] + bSlice[i+3]
				}
				_ = sum
			}
		})
	}
}
