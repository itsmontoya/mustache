package benchmarks

import (
	htmltemplate "html/template"
	"strconv"
	"strings"
	"testing"
	texttemplate "text/template"

	cbroglie "github.com/cbroglie/mustache"
	local "github.com/itsmontoya/mustache"
)

func makeWorkloads() (out []workload) {
	out = []workload{
		{
			name:       "Literal",
			source:     "Hello, world!",
			textSource: "Hello, world!",
			htmlSource: "Hello, world!",
			want:       "Hello, world!",
		},
		{
			name:       "Value",
			source:     "Hello {{name}}!",
			textSource: "Hello {{.name | html}}!",
			htmlSource: "Hello {{.name}}!",
			data:       map[string]interface{}{"name": "Gopher"},
			want:       "Hello Gopher!",
		},
		{
			name:       "RepeatedValues",
			source:     strings.Repeat("{{name}} ", 16),
			textSource: strings.Repeat("{{.name | html}} ", 16),
			htmlSource: strings.Repeat("{{.name}} ", 16),
			data:       map[string]interface{}{"name": "Gopher"},
			want:       strings.Repeat("Gopher ", 16),
		},
		{
			name:        "Escaped",
			source:      "<p>{{text}}</p>",
			textSource:  "<p>{{.text | html}}</p>",
			htmlSource:  "<p>{{.text}}</p>",
			data:        map[string]interface{}{"text": `<a href="x">Tom & 'Go'</a>`},
			want:        "<p>&#60;a href=&#34;x&#34;&#62;Tom &#38; &#39;Go&#39;&#60;/a&#62;</p>",
			wantEscaped: "<p>&lt;a href=&#34;x&#34;&gt;Tom &amp; &#39;Go&#39;&lt;/a&gt;</p>",
		},
		{
			name:        "EscapeDense",
			source:      "{{text}}",
			textSource:  "{{.text | html}}",
			htmlSource:  "{{.text}}",
			data:        map[string]interface{}{"text": strings.Repeat("<&>", 128)},
			want:        strings.Repeat("&#60;&#38;&#62;", 128),
			wantEscaped: strings.Repeat("&lt;&amp;&gt;", 128),
		},
		{
			name:       "Unescaped",
			source:     "{{{html}}}",
			textSource: "{{.html}}",
			htmlSource: "{{.html}}",
			data:       map[string]interface{}{"html": "<b>Gopher</b>"},
			htmlData:   map[string]interface{}{"html": htmltemplate.HTML("<b>Gopher</b>")},
			want:       "<b>Gopher</b>",
		},
		{
			name:       "Numbers",
			source:     "{{count}}/{{price}}/{{enabled}}",
			textSource: "{{.count | html}}/{{.price | html}}/{{.enabled | html}}",
			htmlSource: "{{.count}}/{{.price}}/{{.enabled}}",
			data:       map[string]interface{}{"count": 42, "price": 12.5, "enabled": true},
			want:       "42/12.5/true",
		},
		{
			name:       "MissingValue",
			source:     "before{{missing}}after",
			textSource: "before{{with .missing}}{{. | html}}{{end}}after",
			htmlSource: "before{{.missing}}after",
			data:       map[string]interface{}{},
			want:       "beforeafter",
		},
		{
			name:       "Section",
			source:     "{{#person}}Hello {{name}}!{{/person}}",
			textSource: "{{with .person}}Hello {{.name | html}}!{{end}}",
			htmlSource: "{{with .person}}Hello {{.name}}!{{end}}",
			data:       map[string]interface{}{"person": map[string]interface{}{"name": "Gopher"}},
			want:       "Hello Gopher!",
		},
		{
			name:       "Inverted",
			source:     "{{^items}}No items{{/items}}",
			textSource: "{{if not .items}}No items{{end}}",
			htmlSource: "{{if not .items}}No items{{end}}",
			data:       map[string]interface{}{"items": []interface{}{}},
			want:       "No items",
		},
		{
			name:       "LargeTemplate",
			source:     strings.Repeat("A paragraph for {{name}}. ", 128),
			textSource: strings.Repeat("A paragraph for {{.name | html}}. ", 128),
			htmlSource: strings.Repeat("A paragraph for {{.name}}. ", 128),
			data:       map[string]interface{}{"name": "Gopher"},
			want:       strings.Repeat("A paragraph for Gopher. ", 128),
		},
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
		out = append(out, workload{
			name:       name,
			source:     "{{#items}}<li>{{name}}</li>{{/items}}",
			textSource: "{{range .items}}<li>{{.name | html}}</li>{{end}}",
			htmlSource: "{{range .items}}<li>{{.name}}</li>{{end}}",
			data:       map[string]interface{}{"items": items},
			want:       want.String(),
		})
	}

	out = append(out, workload{
		name:       "NestedSections",
		source:     "{{#group}}{{#items}}{{name}},{{/items}}{{/group}}",
		textSource: "{{with .group}}{{range .items}}{{.name | html}},{{end}}{{end}}",
		htmlSource: "{{with .group}}{{range .items}}{{.name}},{{end}}{{end}}",
		data:       map[string]interface{}{"group": map[string]interface{}{"items": []interface{}{map[string]interface{}{"name": "Go"}, map[string]interface{}{"name": "Mustache"}}}},
		want:       "Go,Mustache,",
	})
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
	var out strings.Builder
	if err := tmpl.FRender(&out, w.data); err != nil {
		tb.Fatal(err)
	}

	if got, want := out.String(), w.escapedOutput(); got != want {
		tb.Fatalf("cbroglie output = %q, want %q", got, want)
	}
}

func parseStandard(source string, html bool) (out standardTemplate, err error) {
	switch html {
	case true:
		return htmltemplate.New("benchmark").Parse(source)
	default:
		return texttemplate.New("benchmark").Parse(source)
	}
}

func checkStandard(tb testing.TB, w workload, tmpl standardTemplate, html bool) {
	tb.Helper()
	var out strings.Builder
	if err := tmpl.Execute(&out, w.standardData(html)); err != nil {
		tb.Fatal(err)
	}

	if got, want := out.String(), w.escapedOutput(); got != want {
		tb.Fatalf("%T output = %q, want %q", tmpl, got, want)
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
	b.SetBytes(int64(len(w.escapedOutput())))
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

func benchmarkStandardParse(b *testing.B, w workload, html bool) {
	source := w.standardSource(html)
	tmpl, err := parseStandard(source, html)
	if err != nil {
		b.Fatal(err)
	}

	checkStandard(b, w, tmpl, html)
	b.ReportAllocs()
	b.SetBytes(int64(len(source)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if standardParsed, err = parseStandard(source, html); err != nil {
			b.Fatal(err)
		}
	}
}

func benchmarkStandardRender(b *testing.B, w workload, html bool) {
	tmpl, err := parseStandard(w.standardSource(html), html)
	if err != nil {
		b.Fatal(err)
	}

	checkStandard(b, w, tmpl, html)
	var out strings.Builder
	value := w.standardData(html)
	b.ReportAllocs()
	b.SetBytes(int64(len(w.escapedOutput())))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		out.Reset()
		if err = tmpl.Execute(&out, value); err != nil {
			b.Fatal(err)
		}

		rendered = out.String()
	}
}

func benchmarkStandardParseRender(b *testing.B, w workload, html bool) {
	source := w.standardSource(html)
	tmpl, err := parseStandard(source, html)
	if err != nil {
		b.Fatal(err)
	}

	checkStandard(b, w, tmpl, html)
	var out strings.Builder
	value := w.standardData(html)
	b.ReportAllocs()
	b.SetBytes(int64(len(source)))
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if tmpl, err = parseStandard(source, html); err != nil {
			b.Fatal(err)
		}

		out.Reset()
		if err = tmpl.Execute(&out, value); err != nil {
			b.Fatal(err)
		}

		rendered = out.String()
	}
}
