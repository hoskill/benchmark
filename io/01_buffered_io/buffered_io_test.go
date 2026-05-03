// Package buffered_io benchmarks unbuffered versus buffered I/O using os.File directly
// versus wrapping it in bufio.Reader / bufio.Writer. Unbuffered I/O issues one syscall
// per Read/Write call; buffering coalesces them, dramatically reducing syscall overhead
// for workloads with many small I/O operations.
package buffered_io

import (
	"bufio"
	"bytes"
	"io"
	"os"
	"testing"
)

// scales define the payload written/read in each tier.
// Small  → fits in the default bufio buffer (4 KiB)
// Medium → requires multiple buffer flushes
// Large  → stresses throughput more than latency
var scales = []struct {
	name      string
	chunkSize int // bytes per individual Write/Read call
	totalSize int // total bytes transferred per benchmark iteration
}{
	{"Small", 1, 4_096},        // 4 096 one-byte operations — syscall-count dominated
	{"Medium", 64, 1_048_576},  // 16 384 sixty-four-byte operations (1 MiB total)
	{"Large", 512, 67_108_864}, // 131 072 operations (64 MiB total) — throughput dominated
}

// BenchmarkWrite_Unbuffered writes data to a temporary file with no buffering layer.
// Each Write() call translates directly to a write(2) syscall, making this the
// worst case for small-chunk workloads where syscall overhead dominates.
func BenchmarkWrite_Unbuffered(b *testing.B) {
	for _, s := range scales {
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(s.totalSize))

			chunk := bytes.Repeat([]byte{0xAB}, s.chunkSize)
			iters := s.totalSize / s.chunkSize

			for b.Loop() {
				f, err := os.CreateTemp("", "bench_unbuffered_*")
				if err != nil {
					b.Fatal(err)
				}
				for i := 0; i < iters; i++ {
					if _, err := f.Write(chunk); err != nil {
						b.Fatal(err)
					}
				}
				name := f.Name()
				f.Close()
				os.Remove(name)
			}
		})
	}
}

// BenchmarkWrite_Buffered wraps the same file in a bufio.Writer (default 4 KiB buffer).
// Writes are coalesced in userspace and flushed in large batches to the kernel,
// reducing the number of write(2) syscalls by up to chunkSize/bufSize.
func BenchmarkWrite_Buffered(b *testing.B) {
	for _, s := range scales {
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(s.totalSize))

			chunk := bytes.Repeat([]byte{0xAB}, s.chunkSize)
			iters := s.totalSize / s.chunkSize

			for b.Loop() {
				f, err := os.CreateTemp("", "bench_buffered_*")
				if err != nil {
					b.Fatal(err)
				}
				bw := bufio.NewWriter(f)
				for i := 0; i < iters; i++ {
					if _, err := bw.Write(chunk); err != nil {
						b.Fatal(err)
					}
				}
				if err := bw.Flush(); err != nil {
					b.Fatal(err)
				}
				name := f.Name()
				f.Close()
				os.Remove(name)
			}
		})
	}
}

// BenchmarkRead_Unbuffered reads a pre-created temp file in fixed-size chunks without
// a bufio layer, issuing one read(2) syscall per Read call. The file is created once
// per sub-benchmark outside the timed loop to isolate read performance only.
func BenchmarkRead_Unbuffered(b *testing.B) {
	for _, s := range scales {
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(s.totalSize))

			// Write the file once outside the timed loop.
			f, err := os.CreateTemp("", "bench_read_unbuf_*")
			if err != nil {
				b.Fatal(err)
			}
			if _, err := f.Write(bytes.Repeat([]byte{0xAB}, s.totalSize)); err != nil {
				b.Fatal(err)
			}
			f.Close()
			path := f.Name()
			b.Cleanup(func() { os.Remove(path) })

			// Reuse a single read buffer across iterations to avoid polluting allocs/op.
			buf := make([]byte, s.chunkSize)
			b.ResetTimer()

			for b.Loop() {
				fh, err := os.Open(path)
				if err != nil {
					b.Fatal(err)
				}
				for {
					_, err := fh.Read(buf)
					if err == io.EOF {
						break
					}
					if err != nil {
						b.Fatal(err)
					}
				}
				fh.Close()
			}
		})
	}
}

// BenchmarkRead_Buffered wraps the file in a bufio.Reader, reducing syscall count
// by prefetching large chunks (default 4 KiB) and serving small Read calls entirely
// from userspace memory. The bufio.Reader itself is allocated per iteration to reflect
// realistic usage; its cost is visible in allocs/op.
func BenchmarkRead_Buffered(b *testing.B) {
	for _, s := range scales {
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(s.totalSize))

			f, err := os.CreateTemp("", "bench_read_buf_*")
			if err != nil {
				b.Fatal(err)
			}
			if _, err := f.Write(bytes.Repeat([]byte{0xAB}, s.totalSize)); err != nil {
				b.Fatal(err)
			}
			f.Close()
			path := f.Name()
			b.Cleanup(func() { os.Remove(path) })

			buf := make([]byte, s.chunkSize)
			b.ResetTimer()

			for b.Loop() {
				fh, err := os.Open(path)
				if err != nil {
					b.Fatal(err)
				}
				br := bufio.NewReader(fh)
				for {
					_, err := br.Read(buf)
					if err == io.EOF {
						break
					}
					if err != nil {
						b.Fatal(err)
					}
				}
				fh.Close()
			}
		})
	}
}
