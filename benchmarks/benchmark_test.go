package benchmarks

import (
	"testing"

	hoisie "github.com/hoisie/mustache"
	local "github.com/itsmontoya/mustache"
)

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
			b.Run("Local", func(b *testing.B) {
				source := []byte(w.source)
				tmpl, err := local.Parse(source, "")
				if err != nil {
					b.Fatal(err)
				}

				checkLocal(b, w, tmpl)
				b.ReportAllocs()
				b.SetBytes(int64(len(source)))
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					if localTemplate, err = local.Parse(source, ""); err != nil {
						b.Fatal(err)
					}
				}
			})
			b.Run("Hoisie", func(b *testing.B) {
				tmpl, err := hoisie.ParseString(w.source)
				if err != nil {
					b.Fatal(err)
				}

				checkHoisie(b, w, tmpl)
				b.ReportAllocs()
				b.SetBytes(int64(len(w.source)))
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					if hoisieTemplate, err = hoisie.ParseString(w.source); err != nil {
						b.Fatal(err)
					}
				}
			})
		})
	}
}

func BenchmarkRender(b *testing.B) {
	for _, w := range makeWorkloads() {
		b.Run(w.name, func(b *testing.B) {
			b.Run("Local", func(b *testing.B) {
				tmpl, err := local.Parse([]byte(w.source), "")
				if err != nil {
					b.Fatal(err)
				}

				checkLocal(b, w, tmpl)
				b.ReportAllocs()
				b.SetBytes(int64(len(w.want)))
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					if err = tmpl.Render(w.data, func(buf []byte) { rendered = string(buf) }); err != nil {
						b.Fatal(err)
					}
				}
			})
			b.Run("Hoisie", func(b *testing.B) {
				tmpl, err := hoisie.ParseString(w.source)
				if err != nil {
					b.Fatal(err)
				}

				checkHoisie(b, w, tmpl)
				b.ReportAllocs()
				want := w.want
				if w.wantHoisie != "" {
					want = w.wantHoisie
				}

				b.SetBytes(int64(len(want)))
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					rendered = tmpl.Render(w.data)
				}
			})
		})
	}
}

func BenchmarkParseRender(b *testing.B) {
	for _, w := range makeWorkloads() {
		b.Run(w.name, func(b *testing.B) {
			b.Run("Local", func(b *testing.B) {
				source := []byte(w.source)
				tmpl, err := local.Parse(source, "")
				if err != nil {
					b.Fatal(err)
				}

				checkLocal(b, w, tmpl)
				b.ReportAllocs()
				b.SetBytes(int64(len(source)))
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					if tmpl, err = local.Parse(source, ""); err != nil {
						b.Fatal(err)
					}

					if err = tmpl.Render(w.data, func(buf []byte) { rendered = string(buf) }); err != nil {
						b.Fatal(err)
					}
				}
			})
			b.Run("Hoisie", func(b *testing.B) {
				tmpl, err := hoisie.ParseString(w.source)
				if err != nil {
					b.Fatal(err)
				}

				checkHoisie(b, w, tmpl)
				b.ReportAllocs()
				b.SetBytes(int64(len(w.source)))
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					if tmpl, err = hoisie.ParseString(w.source); err != nil {
						b.Fatal(err)
					}

					rendered = tmpl.Render(w.data)
				}
			})
		})
	}
}
