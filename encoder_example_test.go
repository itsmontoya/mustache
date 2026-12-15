package mustache_test

import (
	"bytes"
	"fmt"

	"github.com/itsmontoya/mustache"
)

func ExampleEncoder_Encode() {
	tmpl, err := mustache.Parse([]byte("Hello {{name}}!"), "")
	if err != nil {
		panic(err)
	}

	var out bytes.Buffer
	enc := mustache.NewEncoder(&out)
	if err = enc.Encode(tmpl, mustache.StringMap{"name": "Gopher"}); err != nil {
		panic(err)
	}

	fmt.Println(out.String())
	// Output: Hello Gopher!
}

func ExampleEncoder_SetBufferRetentionLimit() {
	tmpl, err := mustache.Parse([]byte("Hello {{name}}!"), "")
	if err != nil {
		panic(err)
	}
	var out bytes.Buffer
	enc := mustache.NewEncoder(&out)
	if err = enc.SetBufferRetentionLimit(256 * 1024); err != nil {
		panic(err)
	}
	if err = enc.Encode(tmpl, mustache.StringMap{"name": "Gopher"}); err != nil {
		panic(err)
	}
	fmt.Println(out.String())
	// Output: Hello Gopher!
}
