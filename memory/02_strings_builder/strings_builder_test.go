// Package strings_builder benchmarks naive string concatenation with the + operator
// versus incremental writes into a strings.Builder.
// Each + on immutable strings produces a new heap allocation; Builder amortises
// growth using a single []byte buffer, slashing both allocation count and GC pressure.
package strings_builder

import (
	"strings"
	"testing"
)

var scales = []struct {
	name  string
	parts int
}{
	{"Small", 100},
	{"Medium", 1_000},
	{"Large", 100_000},
}

// BenchmarkStringConcat_Plus measures repeated string concatenation using the +
// operator. Every iteration allocates a new string, causing O(n²) total byte copies.
func BenchmarkStringConcat_Plus(b *testing.B) {
	for _, s := range scales {
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				var result string
				for range s.parts {
					result += "x"
				}
				_ = result
			}
		})
	}
}

// BenchmarkStringConcat_Builder measures the same concatenation using strings.Builder
// without pre-growing the buffer. The builder still performs O(n) total copies (via
// amortised doubling), but avoids creating a new immutable string on every append.
func BenchmarkStringConcat_Builder(b *testing.B) {
	for _, s := range scales {
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				var sb strings.Builder
				for range s.parts {
					sb.WriteByte('x')
				}
				_ = sb.String()
			}
		})
	}
}

// BenchmarkStringConcat_BuilderGrow measures strings.Builder with an upfront
// Grow(n) call that reserves the exact capacity, eliminating all internal resizing.
func BenchmarkStringConcat_BuilderGrow(b *testing.B) {
	for _, s := range scales {
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				var sb strings.Builder
				sb.Grow(s.parts)
				for range s.parts {
					sb.WriteByte('x')
				}
				_ = sb.String()
			}
		})
	}
}
