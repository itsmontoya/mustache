package mustache

import (
	"strings"
	"testing"
)

const longExample = `
	But I must explain to you {{ name }} how all this mistaken idea of denouncing pleasure and praising pain was born and I will give you a complete account of the system, and expound the actual teachings of the great explorer of the truth, the master-builder of human happiness. May I ask you, {{ question }}? No one rejects, dislikes, or avoids pleasure itself, because it is pleasure, but because those who do not know how to pursue pleasure rationally encounter consequences that are extremely painful.

	I must say, {{ name }} Nor again is there anyone who loves or pursues or desires to obtain pain of itself, because it is pain, but because occasionally circumstances occur in which toil and pain can procure him some great pleasure. To take a trivial example, which of us ever undertakes laborious physical exercise, except to obtain some advantage from it?

	But who has any right to find fault with a man who chooses to enjoy a pleasure that has no annoying consequences, or one who avoids a pain that produces no resultant pleasure? How about this? {{ injection }}.. haha, you like that?
`

func Test_renderExamples(t *testing.T) {
	data := map[string][]byte{
		"name":              []byte("Panda"),
		"question":          []byte("how are you doing today"),
		"injection":         []byte("<script src=\"badsite.com/injectionPage\"/>"),
		"approvedInjection": []byte("<script src=\"goodsite.com/apistuff\"/>"),
	}
	users := []Aficionado{
		StringMap{"greeting": "Hello", "name": "Panda"},
		StringMap{"greeting": "Hi", "name": "Gopher"},
	}
	array := "<ul>{{# . }}<li>{{ greeting }} {{ name }}!</li>{{/ . }}</ul>{{^ . }}<div><p>Oh noes!</div></p>{{/ . }}"
	longWant := strings.NewReplacer(
		"{{ name }}", "Panda",
		"{{ question }}", "how are you doing today",
		"{{ injection }}", "&#60;script src=&#34;badsite.com/injectionPage&#34;/&#62;",
	).Replace(longExample)
	var tests = []struct {
		name   string
		source string
		data   interface{}
		want   string
	}{
		{name: "very simple", source: "<div><p>{{ name }}<p></div>", data: data, want: "<div><p>Panda<p></div>"},
		{name: "simple", source: "<div><p>Hello {{ name }}, {{ question }}?</p></div>", data: data, want: "<div><p>Hello Panda, how are you doing today?</p></div>"},
		{name: "approved injection", source: "<head>{{{approvedInjection}}}</head>", data: data, want: "<head><script src=\"goodsite.com/apistuff\"/></head>"},
		{name: "injection", source: "<div>{{ injection }}</div>", data: data, want: "<div>&#60;script src=&#34;badsite.com/injectionPage&#34;/&#62;</div>"},
		{name: "array", source: array, data: users, want: "<ul><li>Hello Panda!</li><li>Hi Gopher!</li></ul>"},
		{name: "missing array", source: array, want: "<ul></ul><div><p>Oh noes!</div></p>"},
		{name: "long", source: longExample, data: data, want: longWant},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := test([]byte(tt.source), tt.data, tt.want); err != nil {
				t.Fatal(err)
			}
		})
	}
}
