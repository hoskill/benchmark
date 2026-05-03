// Package filesystem_ops benchmarks common filesystem operations to expose the cost
// of individual syscalls (stat, open, rename, sync) and explore optimisations such as
// batching, directory caching, and O_DIRECT / os.File.Sync() avoidance.
package filesystem_ops

import (
	"fmt"
	"os"
	"testing"
)

var scales = []struct {
	name  string
	files int // number of files operated on per iteration
}{
	{"Small", 10},
	{"Medium", 500},
	{"Large", 5_000},
}

// BenchmarkFileCreate_Sequential creates and closes files one at a time in a loop,
// exercising the metadata path (creat + close syscalls) without any parallelism.
// Cleanup is excluded from the timed region so that only creation cost is measured.
func BenchmarkFileCreate_Sequential(b *testing.B) {
	dir, err := os.MkdirTemp("", "bench_fs_seq_*")
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() { os.RemoveAll(dir) })

	for _, s := range scales {
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()

			// Pre-allocate once; reused across iterations to avoid polluting allocs/op.
			paths := make([]string, s.files)

			for b.Loop() {
				for i := 0; i < s.files; i++ {
					f, err := os.CreateTemp(dir, "file_*")
					if err != nil {
						b.Fatal(err)
					}
					f.Close()
					paths[i] = f.Name()
				}
				// Remove files outside the timed window so the directory stays lean
				// and subsequent iterations measure creation cost, not inode pressure.
				b.StopTimer()
				for _, p := range paths {
					os.Remove(p)
				}
				b.StartTimer()
			}
		})
	}
}

// BenchmarkFileCreate_Parallel creates the same number of files using GOMAXPROCS
// goroutines via b.RunParallel, exploring whether the OS filesystem layer scales
// with concurrency. Each goroutine runs a full s.files creation pass per pb.Next()
// and removes the files inline to prevent unbounded inode accumulation.
func BenchmarkFileCreate_Parallel(b *testing.B) {
	dir, err := os.MkdirTemp("", "bench_fs_par_*")
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() { os.RemoveAll(dir) })

	for _, s := range scales {
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()

			b.RunParallel(func(pb *testing.PB) {
				for pb.Next() {
					for i := 0; i < s.files; i++ {
						f, err := os.CreateTemp(dir, "file_*")
						if err != nil {
							b.Fatal(err)
						}
						name := f.Name()
						f.Close()
						os.Remove(name)
					}
				}
			})
		})
	}
}

// BenchmarkFileStat measures the cost of repeated os.Stat calls on a single existing
// file. The kernel caches dentry/inode metadata (dcache), so later calls in a tight
// loop are served from cache; the benchmark quantifies that cached syscall overhead.
func BenchmarkFileStat(b *testing.B) {
	f, err := os.CreateTemp("", "bench_stat_*")
	if err != nil {
		b.Fatal(err)
	}
	f.Close()
	path := f.Name()
	b.Cleanup(func() { os.Remove(path) })

	for _, s := range scales {
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()

			for b.Loop() {
				for i := 0; i < s.files; i++ {
					if _, err := os.Stat(path); err != nil {
						b.Fatal(err)
					}
				}
			}
		})
	}
}

// BenchmarkFileRename measures the cost of atomic rename(2) at scale. Files are
// created once before the timed loop and ping-pong between src and dst names on
// alternate iterations: src→dst, then dst→src, and so on. This avoids re-creation
// overhead inside the loop while still exercising the full rename(2) path every time.
func BenchmarkFileRename(b *testing.B) {
	for _, s := range scales {
		b.Run(s.name, func(b *testing.B) {
			b.ReportAllocs()

			dir, err := os.MkdirTemp("", "bench_rename_*")
			if err != nil {
				b.Fatal(err)
			}
			b.Cleanup(func() { os.RemoveAll(dir) })

			srcPaths := make([]string, s.files)
			dstPaths := make([]string, s.files)
			for i := 0; i < s.files; i++ {
				srcPaths[i] = fmt.Sprintf("%s/src_%06d", dir, i)
				dstPaths[i] = fmt.Sprintf("%s/dst_%06d", dir, i)
				f, err := os.Create(srcPaths[i])
				if err != nil {
					b.Fatal(err)
				}
				f.Close()
			}

			b.ResetTimer()

			for b.Loop() {
				for i := 0; i < s.files; i++ {
					if err := os.Rename(srcPaths[i], dstPaths[i]); err != nil {
						b.Fatal(err)
					}
				}
				// Swap slices so the next iteration renames in the opposite direction,
				// keeping all files alive without any re-creation cost.
				srcPaths, dstPaths = dstPaths, srcPaths
			}
		})
	}
}
