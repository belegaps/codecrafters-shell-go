package input

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestSplitInput(t *testing.T) {
	want := []string{
		"command",
		"one",
		"two",
		"three",
	}

	gotArgs, err := SplitInput(strings.Join(want, " "))
	if err != nil {
		t.Fatal(err)
	}

	if !slices.Equal(want, gotArgs) {
		t.Errorf("SplitInput(%q) = %q, want %q", strings.Join(want, " "), gotArgs, want[1:])
	}
}

func TestSplitInputSingleQuote(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []string
	}{
		{"Quoted consecutive spaces", "'hello   world'", []string{"hello   world"}},
		{"Unquoted consecutive spaces", "hello   world", []string{"hello", "world"}},
		{"Adjacent quoted strings", "'hello''world'", []string{"helloworld"}},
		{"Empty quotes", "hello''world", []string{"helloworld"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			argv, err := SplitInput(tt.input)
			if err != nil {
				t.Errorf("SplitInput(%q) = %q, want nil", tt.input, err)
			}

			if !reflect.DeepEqual(argv, tt.expected) {
				t.Errorf("SplitInput(%q) = %q, want %q", tt.input, argv, tt.expected)
			}
		})
	}
}
