package benchmarks

import (
	"strconv"
	"strings"
	"testing"

	cbroglie "github.com/cbroglie/mustache"
	local "github.com/itsmontoya/mustache"
)

func makeWorkloads() (out []workload) {
	out = []workload{
		{name: "Literal", source: "Hello, world!", want: "Hello, world!"},
		{name: "Value", source: "Hello {{name}}!", data: map[string]interface{}{"name": "Gopher"}, want: "Hello Gopher!"},
		{name: "RepeatedValues", source: strings.Repeat("{{name}} ", 16), data: map[string]interface{}{"name": "Gopher"}, want: strings.Repeat("Gopher ", 16)},
		{name: "Escaped", source: "<p>{{text}}</p>", data: map[string]interface{}{"text": `<a href="x">Tom & 'Go'</a>`}, want: "<p>&#60;a href=&#34;x&#34;&#62;Tom &#38; &#39;Go&#39;&#60;/a&#62;</p>", wantEscaped: "<p>&lt;a href=&#34;x&#34;&gt;Tom &amp; &#39;Go&#39;&lt;/a&gt;</p>"},
		{name: "EscapeDense", source: "{{text}}", data: map[string]interface{}{"text": strings.Repeat("<&>", 128)}, want: strings.Repeat("&#60;&#38;&#62;", 128), wantEscaped: strings.Repeat("&lt;&amp;&gt;", 128)},
		{name: "Unescaped", source: "{{{html}}}", data: map[string]interface{}{"html": "<b>Gopher</b>"}, want: "<b>Gopher</b>"},
		{name: "Numbers", source: "{{count}}/{{price}}/{{enabled}}", data: map[string]interface{}{"count": 42, "price": 12.5, "enabled": true}, want: "42/12.5/true"},
		{name: "MissingValue", source: "before{{missing}}after", data: map[string]interface{}{}, want: "beforeafter"},
		{name: "Section", source: "{{#person}}Hello {{name}}!{{/person}}", data: map[string]interface{}{"person": map[string]interface{}{"name": "Gopher"}}, want: "Hello Gopher!"},
		{name: "Inverted", source: "{{^items}}No items{{/items}}", data: map[string]interface{}{"items": []interface{}{}}, want: "No items"},
		{name: "LargeTemplate", source: strings.Repeat("A paragraph for {{name}}. ", 128), data: map[string]interface{}{"name": "Gopher"}, want: strings.Repeat("A paragraph for Gopher. ", 128)},
	}

	for _, size := range []int{10, 100} {
		var (
			items = make([]interface{}, size)
			want  strings.Builder
		)

		for i := range items {
			items[i] = map[string]interface{}{"name": "Gopher"}
			want.WriteString("<li>Gopher</li>")
		}

		name := "List" + strconv.Itoa(size)

		out = append(out, workload{name: name, source: "{{#items}}<li>{{name}}</li>{{/items}}", data: map[string]interface{}{"items": items}, want: want.String()})
	}

	out = append(out, workload{name: "NestedSections", source: "{{#group}}{{#items}}{{name}},{{/items}}{{/group}}", data: map[string]interface{}{"group": map[string]interface{}{"items": []interface{}{map[string]interface{}{"name": "Go"}, map[string]interface{}{"name": "Mustache"}}}}, want: "Go,Mustache,"})
	return out
}

func checkLocal(tb testing.TB, w workload, tmpl *local.Template) {
	tb.Helper()
	var out strings.Builder
	enc := local.NewEncoder(&out)
	if err := enc.Encode(tmpl, w.data); err != nil {
		tb.Fatal(err)
	}

	if got := out.String(); got != w.want {
		tb.Fatalf("local output = %q, want %q", got, w.want)
	}
}

func checkCbroglie(tb testing.TB, w workload, tmpl *cbroglie.Template) {
	tb.Helper()
	want := w.want
	if w.wantEscaped != "" {
		want = w.wantEscaped
	}

	var out strings.Builder
	if err := tmpl.FRender(&out, w.data); err != nil {
		tb.Fatal(err)
	}

	if got := out.String(); got != want {
		tb.Fatalf("cbroglie output = %q, want %q", got, want)
	}
}

func benchmarkLocalParse(b *testing.B, w workload) {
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
}

func benchmarkCbroglieParse(b *testing.B, w workload) {
	tmpl, err := cbroglie.ParseString(w.source)
	if err != nil {
		b.Fatal(err)
	}

	checkCbroglie(b, w, tmpl)
	b.ReportAllocs()
	b.SetBytes(int64(len(w.source)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if cbroglieTemplate, err = cbroglie.ParseString(w.source); err != nil {
			b.Fatal(err)
		}
	}
}

func benchmarkLocalRender(b *testing.B, w workload) {
	tmpl, err := local.Parse([]byte(w.source), "")
	if err != nil {
		b.Fatal(err)
	}

	checkLocal(b, w, tmpl)
	var out strings.Builder
	enc := local.NewEncoder(&out)
	b.ReportAllocs()
	b.SetBytes(int64(len(w.want)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		out.Reset()
		if err = enc.Encode(tmpl, w.data); err != nil {
			b.Fatal(err)
		}

		rendered = out.String()
	}
}

func benchmarkCbroglieRender(b *testing.B, w workload) {
	tmpl, err := cbroglie.ParseString(w.source)
	if err != nil {
		b.Fatal(err)
	}

	checkCbroglie(b, w, tmpl)
	var out strings.Builder
	b.ReportAllocs()
	want := w.want
	if w.wantEscaped != "" {
		want = w.wantEscaped
	}

	b.SetBytes(int64(len(want)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		out.Reset()
		if err = tmpl.FRender(&out, w.data); err != nil {
			b.Fatal(err)
		}

		rendered = out.String()
	}
}

func benchmarkLocalParseRender(b *testing.B, w workload) {
	source := []byte(w.source)
	tmpl, err := local.Parse(source, "")
	if err != nil {
		b.Fatal(err)
	}

	checkLocal(b, w, tmpl)
	var out strings.Builder
	b.ReportAllocs()
	b.SetBytes(int64(len(source)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if tmpl, err = local.Parse(source, ""); err != nil {
			b.Fatal(err)
		}

		out.Reset()
		enc := local.NewEncoder(&out)
		if err = enc.Encode(tmpl, w.data); err != nil {
			b.Fatal(err)
		}

		rendered = out.String()
	}
}

func benchmarkCbroglieParseRender(b *testing.B, w workload) {
	tmpl, err := cbroglie.ParseString(w.source)
	if err != nil {
		b.Fatal(err)
	}

	checkCbroglie(b, w, tmpl)
	var out strings.Builder
	b.ReportAllocs()
	b.SetBytes(int64(len(w.source)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if tmpl, err = cbroglie.ParseString(w.source); err != nil {
			b.Fatal(err)
		}

		out.Reset()
		if err = tmpl.FRender(&out, w.data); err != nil {
			b.Fatal(err)
		}

		rendered = out.String()
	}
}
