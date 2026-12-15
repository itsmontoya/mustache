package buffer

import (
	"bytes"
	"strconv"
	"strings"
	"testing"
)

func Test_Pool_OversizedBuffers(t *testing.T) {
	pool := NewPool(32)
	buf := pool.Get()
	buf.Grow(maxRetainedCapacity + 1)
	buf.WriteString("large render")
	pool.Put(buf)
	buf = pool.Get()
	if buf.Len() != 0 || buf.Cap() > maxRetainedCapacity {
		t.Errorf("next buffer length/capacity = %d/%d, want empty and bounded", buf.Len(), buf.Cap())
	}

	pool.Put(buf)
}

func BenchmarkPool(b *testing.B) {
	for _, size := range []int{1024, 65536, 1048576} {
		b.Run(strconv.Itoa(size), func(b *testing.B) {
			pool := NewPool(32)
			source := strings.Repeat("x", size)
			buf := pool.Get()
			buf.WriteString(source)
			pool.Put(buf)
			b.ReportAllocs()
			b.SetBytes(int64(size))
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				buf = pool.Get()
				buf.WriteString(source)
				pool.Put(buf)
			}
		})
	}
}

func Test_Pool_GetPut(t *testing.T) {
	for _, size := range []int{0, 32, 1024, 2 * maxRetainedCapacity} {
		pool := NewPool(size)
		buf := pool.Get()
		if buf.Len() != 0 || buf.Cap() < size {
			t.Fatalf("initial buffer length/capacity = %d/%d, want 0/at least %d", buf.Len(), buf.Cap(), size)
		}

		want := strings.Repeat("x", size+2048)
		buf.WriteString(want)
		if got := buf.String(); got != want {
			t.Fatal("buffer failed to grow without losing output")
		}

		pool.Put(buf)
		buf = pool.Get()
		if buf.Len() != 0 {
			t.Errorf("buffer contains stale output: %q", buf.String())
		}

		buf.WriteString("next render")
		if got := buf.String(); got != "next render" {
			t.Errorf("buffer contains %q, want next render", got)
		}

		pool.Put(buf)
	}
}

func Test_Pool_ExplicitLimit(t *testing.T) {
	for _, limit := range []int{0, 1, 64, 64 * 1024, 256 * 1024} {
		t.Run(strconv.Itoa(limit), func(t *testing.T) {
			pool := NewPoolWithLimit(32, limit)
			if pool.maxCapacity != limit {
				t.Fatal("explicit limit changed")
			}
			buf := pool.Get()
			if buf.Cap() < min(32, limit) {
				t.Fatal("initial request was not respected")
			}
			// A fresh empty buffer makes oversized retention observable even
			// when the allocator rounds small capacity requests upward.
			pool.pool.New = func() interface{} { return new(bytes.Buffer) }
			buf.Grow(limit + 1)
			buf.WriteString("oversized")
			pool.Put(buf)
			buf = pool.Get()
			if buf.Len() != 0 || buf.Cap() > limit {
				t.Fatalf("returned buffer length/capacity = %d/%d", buf.Len(), buf.Cap())
			}
			pool.Put(buf)
		})
	}
}
