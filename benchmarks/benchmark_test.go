package benchmarks

import (
	"testing"

	cbroglie "github.com/cbroglie/mustache"
	local "github.com/itsmontoya/mustache"
)

// Sinks keep serial benchmark results observable outside the timed loops.
var (
	localTemplate    *local.Template
	cbroglieTemplate *cbroglie.Template
	rendered         string
)

func TestWorkloads(t *testing.T) {
	for _, w := range makeWorkloads() {
		t.Run(w.name, func(t *testing.T) {
			lt, err := local.Parse([]byte(w.source), "")
			if err != nil {
				t.Fatal(err)
			}

			checkLocal(t, w, lt)
			ht, err := cbroglie.ParseString(w.source)
			if err != nil {
				t.Fatal(err)
			}

			checkCbroglie(t, w, ht)
		})
	}
}

func BenchmarkParse(b *testing.B) {
	for _, w := range makeWorkloads() {
		b.Run(w.name, func(b *testing.B) {
			b.Run("Local", func(b *testing.B) { benchmarkLocalParse(b, w) })
			b.Run("Cbroglie", func(b *testing.B) { benchmarkCbroglieParse(b, w) })
		})
	}
}

func BenchmarkRender(b *testing.B) {
	for _, w := range makeWorkloads() {
		b.Run(w.name, func(b *testing.B) {
			b.Run("Local", func(b *testing.B) { benchmarkLocalRender(b, w) })
			b.Run("Cbroglie", func(b *testing.B) { benchmarkCbroglieRender(b, w) })
		})
	}
}

func BenchmarkParseRender(b *testing.B) {
	for _, w := range makeWorkloads() {
		b.Run(w.name, func(b *testing.B) {
			b.Run("Local", func(b *testing.B) { benchmarkLocalParseRender(b, w) })
			b.Run("Cbroglie", func(b *testing.B) { benchmarkCbroglieParseRender(b, w) })
		})
	}
}
