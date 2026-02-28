package input

import (
	"reflect"
	"testing"
)

func TestSimpleTokens(t *testing.T) {
	tests := []tokenizerTestCase{
		{"empty", "", nil},
		{"single", "a", []string{"a"}},
		{"multiple", "a b", []string{"a", "b"}},
		{"longer", "these are longer tokens", []string{"these", "are", "longer", "tokens"}},
		{"multiple spaces", "a  b   c", []string{"a", "b", "c"}},
	}

	runTokenizerTests(t, tests)
}

func TestSingleQuoting(t *testing.T) {
	tests := []tokenizerTestCase{
		{"Quoted consecutive spaces", "'hello   world'", []string{"hello   world"}},
		{"Adjacent quoted strings", "'hello''world'", []string{"helloworld"}},
		{"Empty quotes", "hello''world", []string{"helloworld"}},
		{"Embedded double quotes", "Her name was '\"Henna\"'", []string{"Her", "name", "was", "\"Henna\""}},
	}

	runTokenizerTests(t, tests)
}

func TestMultiQuoting(t *testing.T) {
	tests := []tokenizerTestCase{
		{"Quoted consecutive spaces", "\"hello    world\"", []string{"hello    world"}},
		{"Adjacent quoted strings", "\"hello\"\"world\"", []string{"helloworld"}},
		{"Separate arguments", "\"hello\" \"world\"", []string{"hello", "world"}},
		{"Empty quotes", "\"hello\"\"world\"", []string{"helloworld"}},
		{"Single quotes inside are literal", "\"shell's test\"", []string{"shell's test"}},
	}

	runTokenizerTests(t, tests)
}

func TestEscapesOutsideQuotes(t *testing.T) {
	tests := []tokenizerTestCase{
		{"Escaped spaces", "three\\ \\ \\ spaces", []string{"three   spaces"}},
		{"After word", "before\\   after", []string{"before ", "after"}},
		{"Before word", "before  \\ after", []string{"before", " after"}},
		{"Regular characters", "test\\nexample", []string{"testnexample"}},
		{"Escaped backslash", "hello\\\\world", []string{"hello\\world"}},
		{"Literal quotes", "\\'hello\\'", []string{"'hello'"}},
	}
	runTokenizerTests(t, tests)
}

func TestEscapesInSingleQuotes(t *testing.T) {
	tests := []tokenizerTestCase{
		{"Just backslashes", "'shell\\\\\\nscript'", []string{"shell\\\\\\nscript"}},
		{"Wrong escape", "'example\\\"test'", []string{"example\\\"test"}},
	}
	runTokenizerTests(t, tests)
}

func TestEscapesInDoubleQuotes(t *testing.T) {
	tests := []tokenizerTestCase{
		{"Escaped escape", "\"A \\\\ escapes itself\"", []string{"A \\ escapes itself"}},
		{"Escaped double quote", "\"A \\\" inside double quotes\"", []string{"A \" inside double quotes"}},
		{"Literal backslash", "\"A non-special \\escape\"", []string{"A non-special \\escape"}},
	}
	runTokenizerTests(t, tests)
}

func runTokenizerTests(t *testing.T, tests []tokenizerTestCase) {
	t.Helper()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tk := tokenizer{}
			got, err := tk.tokenize(tt.input)
			if err != nil {
				t.Errorf("expected no error but got %s", err)
			}

			if !reflect.DeepEqual(tt.expected, got) {
				t.Errorf("expected %q; got %q", tt.expected, got)
			}
		})
	}
}

type tokenizerTestCase struct {
	name     string
	input    string
	expected []string
}
