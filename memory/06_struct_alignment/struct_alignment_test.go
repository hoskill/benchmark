// Package struct_alignment benchmarks the effect of field ordering on struct size and
// access cost. Misaligned structs waste padding bytes and can double memory footprint
// for large slices; the compiler inserts padding to satisfy platform alignment rules.
// Run with  unsafe.Sizeof / unsafe.Offsetof  to verify layouts.
package struct_alignment

import "testing"

var scales = []struct {
	name string
	n    int
}{
	{"Small", 100},
	{"Medium", 10_000},
	{"Large", 1_000_000},
}

// UnalignedStruct has fields ordered to maximise internal padding.
// Layout: A(1) + 7 pad, B(8), C(1) + 7 pad, D(8) = 32 bytes per element.
type UnalignedStruct struct {
	A bool  // 1 byte + 7 bytes padding
	B int64 // 8 bytes
	C bool  // 1 byte + 7 bytes padding
	D int64 // 8 bytes
}

// AlignedStruct has fields ordered largest-to-smallest to eliminate padding.
// Layout: B(8), D(8), A(1), C(1) + 6 pad = 24 bytes per element.
type AlignedStruct struct {
	B int64 // 8 bytes
	D int64 // 8 bytes
	A bool  // 1 byte
	C bool  // 1 byte + 6 bytes padding
}

// BenchmarkStruct_Unaligned allocates a large slice of UnalignedStruct and iterates
// over it, paying the cost of wasted cache lines due to padding.
func BenchmarkStruct_Unaligned(b *testing.B) {
	for _, s := range scales {
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()
			data := make([]UnalignedStruct, s.n)
			for i := range data {
				data[i] = UnalignedStruct{A: true, B: int64(i), C: false, D: int64(i) * 2}
			}
			b.ResetTimer()
			for b.Loop() {
				var sum int64
				for j := range data {
					sum += data[j].B + data[j].D
				}
				_ = sum
			}
		})
	}
}

// BenchmarkStruct_Aligned allocates the same number of AlignedStruct values.
// Smaller size means more structs per cache line and fewer cache misses.
func BenchmarkStruct_Aligned(b *testing.B) {
	for _, s := range scales {
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()
			data := make([]AlignedStruct, s.n)
			for i := range data {
				data[i] = AlignedStruct{B: int64(i), D: int64(i) * 2, A: true, C: false}
			}
			b.ResetTimer()
			for b.Loop() {
				var sum int64
				for j := range data {
					sum += data[j].B + data[j].D
				}
				_ = sum
			}
		})
	}
}
