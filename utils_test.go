package mustache

import (
	"fmt"
	"testing"

	hmust "github.com/hoisie/mustache"
)

var users = []Aficionado{
	StringMap{"greeting": "Hello", "name": "Panda"},
	StringMap{"greeting": "Hi", "name": "Gopher"},
}

func test(src []byte, data interface{}, want string) (err error) {
	var (
		t   *Template
		got string
	)

	if t, err = Parse(src, ""); err != nil {
		return fmt.Errorf("parse template: %w", err)
	}

	if err = t.Render(data, func(b []byte) { got = string(b) }); err != nil {
		return fmt.Errorf("render template: %w", err)
	}

	if got != want {
		return fmt.Errorf("rendered %q, want %q: %w", got, want, errInvalidOutput)
	}

	return nil
}

func benchmark(b *testing.B, tgt []byte, data interface{}) {
	b.StopTimer()
	var (
		tmpl *Template
		err  error
	)

	if tmpl, err = Parse(tgt, ""); err != nil {
		b.Error(err)
		return
	}
	b.StartTimer()

	for i := 0; i < b.N; i++ {
		if err = tmpl.Render(data, func(b []byte) {
			outputB = b
		}); err != nil {
			b.Error(err)
			return
		}
	}

	b.ReportAllocs()
}

func benchmarkHoisie(b *testing.B, tgt string, data interface{}) {
	b.StopTimer()
	var (
		tmpl *hmust.Template
		err  error
	)

	if tmpl, err = hmust.ParseString(tgt); err != nil {
		b.Error(err)
		return
	}
	b.StartTimer()

	for i := 0; i < b.N; i++ {
		outputStr = tmpl.Render(data)
	}

	b.ReportAllocs()
}
