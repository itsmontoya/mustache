package mustache

import (
	"strings"
	"testing"
)

func Test_bufferPool_GetPut(t *testing.T) {
	for _, size := range []int{0, 32, 1024} {
		pool := newBufferPool(size)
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
