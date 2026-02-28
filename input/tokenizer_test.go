package input

import (
	"reflect"
	"testing"
)

func TestSimpleTokens(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []string
	}{
		{"empty", "", nil},
		{"single", "a", []string{"a"}},
		{"multiple", "a b", []string{"a", "b"}},
		{"longer", "these are longer tokens", []string{"these", "are", "longer", "tokens"}},
		{"multiple spaces", "a  b   c", []string{"a", "b", "c"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tk := tokenizer{}
			got, err := tk.tokenize(tt.input)
			if err != nil {
				t.Errorf("expected no error but got %s", err)
			}

			if !reflect.DeepEqual(tt.expected, got) {
				t.Errorf("expected %v; got %v", tt.expected, got)
			}
		})
	}
}

func TestSingleQuoting(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []string
	}{
		{"Quoted consecutive spaces", "'hello   world'", []string{"hello   world"}},
		{"Adjacent quoted strings", "'hello''world'", []string{"helloworld"}},
		{"Empty quotes", "hello''world", []string{"helloworld"}},
		{"Embedded double quotes", "Her name was '\"Henna\"'", []string{"Her", "name", "was", "\"Henna\""}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tk := tokenizer{}

			got, err := tk.tokenize(tt.input)
			if err != nil {
				t.Errorf("expected no error but got %s", err)
			}

			if !reflect.DeepEqual(tt.expected, got) {
				t.Errorf("expected %v; got %v", tt.expected, got)
			}
		})
	}
}

func TestMultiQuoting(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []string
	}{
		{"Quoted consecutive spaces", "\"hello    world\"", []string{"hello    world"}},
		{"Adjacent quoted strings", "\"hello\"\"world\"", []string{"helloworld"}},
		{"Separate arguments", "\"hello\" \"world\"", []string{"hello", "world"}},
		{"Empty quotes", "\"hello\"\"world\"", []string{"helloworld"}},
		{"Single quotes inside are literal", "\"shell's test\"", []string{"shell's test"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tk := tokenizer{}
			got, err := tk.tokenize(tt.input)
			if err != nil {
				t.Errorf("expected no error but got %s", err)
			}

			if !reflect.DeepEqual(tt.expected, got) {
				t.Errorf("expected %v; got %v", tt.expected, got)
			}
		})
	}
}
