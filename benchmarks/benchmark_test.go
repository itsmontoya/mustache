package benchmarks

import (
	"testing"

	hoisie "github.com/hoisie/mustache"
	local "github.com/itsmontoya/mustache"
)

// Sinks keep serial benchmark results observable outside the timed loops.
var (
	localTemplate  *local.Template
	hoisieTemplate *hoisie.Template
	rendered       string
)

func TestWorkloads(t *testing.T) {
	for _, w := range makeWorkloads() {
		t.Run(w.name, func(t *testing.T) {
			lt, err := local.Parse([]byte(w.source), "")
			if err != nil {
				t.Fatal(err)
			}

			checkLocal(t, w, lt)
			ht, err := hoisie.ParseString(w.source)
			if err != nil {
				t.Fatal(err)
			}

			checkHoisie(t, w, ht)
		})
	}
}

func BenchmarkParse(b *testing.B) {
	for _, w := range makeWorkloads() {
		b.Run(w.name, func(b *testing.B) {
			b.Run("Local", func(b *testing.B) { benchmarkLocalParse(b, w) })
			b.Run("Hoisie", func(b *testing.B) { benchmarkHoisieParse(b, w) })
		})
	}
}

func BenchmarkRender(b *testing.B) {
	for _, w := range makeWorkloads() {
		b.Run(w.name, func(b *testing.B) {
			b.Run("Local", func(b *testing.B) { benchmarkLocalRender(b, w) })
			b.Run("Hoisie", func(b *testing.B) { benchmarkHoisieRender(b, w) })
		})
	}
}

func BenchmarkParseRender(b *testing.B) {
	for _, w := range makeWorkloads() {
		b.Run(w.name, func(b *testing.B) {
			b.Run("Local", func(b *testing.B) { benchmarkLocalParseRender(b, w) })
			b.Run("Hoisie", func(b *testing.B) { benchmarkHoisieParseRender(b, w) })
		})
	}
}
