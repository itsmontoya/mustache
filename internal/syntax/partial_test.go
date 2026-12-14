package syntax

import (
	"errors"
	"strings"
	"testing"
)

func Test_readPartial(t *testing.T) {
	readErr := errors.New("read failed")
	closeErr := errors.New("close failed")
	var tests = []struct {
		name     string
		readErr  error
		closeErr error
	}{
		{name: "success"},
		{name: "read failure", readErr: readErr},
		{name: "close failure", closeErr: closeErr},
		{name: "both failures", readErr: readErr, closeErr: closeErr},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := partialReader{source: strings.NewReader("hello"), readErr: tt.readErr, closeErr: tt.closeErr}
			source, err := readPartial(&r, "card.mustache")
			if !r.closed {
				t.Fatal("partial reader was not closed")
			}

			if tt.readErr == nil && string(source) != "hello" {
				t.Errorf("read %q, want hello", source)
			}

			if tt.readErr != nil && !errors.Is(err, tt.readErr) {
				t.Errorf("read error was lost: %v", err)
			}

			if tt.closeErr != nil && !errors.Is(err, tt.closeErr) {
				t.Errorf("close error was lost: %v", err)
			}

			if tt.readErr == nil && tt.closeErr == nil && err != nil {
				t.Fatal(err)
			}

			if err != nil && !strings.Contains(err.Error(), "card.mustache") {
				t.Errorf("error lacks partial path: %v", err)
			}
		})
	}
}
