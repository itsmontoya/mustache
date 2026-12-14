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
	standardParsed   standardTemplate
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
			ct, err := cbroglie.ParseString(w.source)
			if err != nil {
				t.Fatal(err)
			}

			checkCbroglie(t, w, ct)
			for _, std := range []struct {
				name string
				html bool
			}{
				{name: "TextTemplate"},
				{name: "HTMLTemplate", html: true},
			} {
				t.Run(std.name, func(t *testing.T) {
					st, parseErr := parseStandard(w.standardSource(std.html), std.html)
					if parseErr != nil {
						t.Fatal(parseErr)
					}

					checkStandard(t, w, st, std.html)
				})
			}
		})
	}
}

func BenchmarkParse(b *testing.B) {
	for _, w := range makeWorkloads() {
		b.Run(w.name, func(b *testing.B) {
			b.Run("Local", func(b *testing.B) { benchmarkLocalParse(b, w) })
			b.Run("Cbroglie", func(b *testing.B) { benchmarkCbroglieParse(b, w) })
			b.Run("TextTemplate", func(b *testing.B) { benchmarkStandardParse(b, w, false) })
			b.Run("HTMLTemplate", func(b *testing.B) { benchmarkStandardParse(b, w, true) })
		})
	}
}

func BenchmarkRender(b *testing.B) {
	for _, w := range makeWorkloads() {
		b.Run(w.name, func(b *testing.B) {
			b.Run("Local", func(b *testing.B) { benchmarkLocalRender(b, w) })
			b.Run("Cbroglie", func(b *testing.B) { benchmarkCbroglieRender(b, w) })
			b.Run("TextTemplate", func(b *testing.B) { benchmarkStandardRender(b, w, false) })
			b.Run("HTMLTemplate", func(b *testing.B) { benchmarkStandardRender(b, w, true) })
		})
	}
}

func BenchmarkParseRender(b *testing.B) {
	for _, w := range makeWorkloads() {
		b.Run(w.name, func(b *testing.B) {
			b.Run("Local", func(b *testing.B) { benchmarkLocalParseRender(b, w) })
			b.Run("Cbroglie", func(b *testing.B) { benchmarkCbroglieParseRender(b, w) })
			b.Run("TextTemplate", func(b *testing.B) { benchmarkStandardParseRender(b, w, false) })
			b.Run("HTMLTemplate", func(b *testing.B) { benchmarkStandardParseRender(b, w, true) })
		})
	}
}
