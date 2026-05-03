// Package string_conversion benchmarks two approaches to converting between
// string and []byte:
//
//   - Safe cast: []byte(s) / string(b) — always copies the backing data, causing
//     a heap allocation proportional to the string length (O(n) time and space).
//
//   - Unsafe zero-copy: unsafe.Slice+unsafe.StringData / unsafe.String+unsafe.SliceData —
//     re-interprets the existing memory header without touching the bytes at all
//     (O(1) time, zero allocations). Available since Go 1.17 (unsafe.Slice) and
//     Go 1.20 (unsafe.StringData, unsafe.SliceData, unsafe.String).
//
// Safety contracts:
//   - string → []byte (unsafe): the returned slice MUST NOT be mutated.
//     Strings are immutable; writing through the slice is undefined behaviour.
//   - []byte → string (unsafe): the source slice MUST NOT be mutated after the
//     conversion, and the string MUST NOT outlive the slice.
//
// The benchmarks vary the payload size (Small/Medium/Large) to show how the
// cost gap between safe and unsafe grows linearly with data size.
package string_conversion

import (
	"testing"
	"unsafe"
)

// Global sinks prevent the compiler from eliminating benchmark bodies
// as dead code through escape analysis or constant propagation.
var (
	byteSink []byte
	strSink  string
)

var scales = []struct {
	name string
	size int
}{
	{"Small_64B", 64},
	{"Medium_4KB", 4 * 1_024},
	{"Large_1MB", 1_024 * 1_024},
}

// buildString returns a string of exactly n bytes filled with 'a'.
func buildString(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = 'a'
	}
	return string(b)
}

// --- string → []byte ---

// BenchmarkStringToBytes_Safe converts a string to []byte using the standard
// type conversion []byte(s). The runtime always allocates a new backing array
// and memcpy's every byte — cost is O(n) in both time and memory.
func BenchmarkStringToBytes_Safe(b *testing.B) {
	for _, s := range scales {
		src := buildString(s.size)
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				byteSink = []byte(src)
			}
		})
	}
}

// BenchmarkStringToBytes_Unsafe converts a string to []byte without any data
// copy. unsafe.StringData returns a pointer to the string's underlying array;
// unsafe.Slice wraps it into a slice header. No memory is allocated and no
// bytes are touched — the operation is O(1) regardless of string length.
//
// The returned slice MUST NOT be written to. Strings are immutable in Go;
// modifying the slice contents is undefined behaviour and can corrupt interned
// string literals shared across the binary.
func BenchmarkStringToBytes_Unsafe(b *testing.B) {
	for _, s := range scales {
		src := buildString(s.size)
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				byteSink = unsafe.Slice(unsafe.StringData(src), len(src))
			}
		})
	}
}

// --- []byte → string ---

// BenchmarkBytesToString_Safe converts []byte to string using the standard
// type conversion string(b). The runtime always allocates a new string and
// copies every byte — cost is O(n) in both time and memory.
func BenchmarkBytesToString_Safe(b *testing.B) {
	for _, s := range scales {
		src := []byte(buildString(s.size))
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				strSink = string(src)
			}
		})
	}
}

// BenchmarkBytesToString_Unsafe converts []byte to string without any data
// copy. unsafe.SliceData returns a pointer to the slice's backing array;
// unsafe.String wraps it into a string header. No memory is allocated and no
// bytes are touched — the operation is O(1) regardless of slice length.
//
// Safety contract: the source slice MUST NOT be mutated after this call (the
// returned string would observe the change), and the string MUST NOT outlive
// the slice (otherwise it points to freed memory).
func BenchmarkBytesToString_Unsafe(b *testing.B) {
	for _, s := range scales {
		src := []byte(buildString(s.size))
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				strSink = unsafe.String(unsafe.SliceData(src), len(src))
			}
		})
	}
}
