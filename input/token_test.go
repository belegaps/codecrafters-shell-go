package input

import (
	"slices"
	"testing"
)

var tokenTerminals = []rune{' ', '\t', '\n', '\r', EOF}

func TestParseSimpleToken(t *testing.T) {
	r := newStringReader("token nextToken")
	token := ParseToken(r, tokenTerminals)

	if token.Contents() != "token" {
		t.Errorf("expected token 'token', got '%s'", token)
	}
}

func TestParseConsecutiveTokens(t *testing.T) {
	r := newStringReader("first second third")

	tk1 := ParseToken(r, tokenTerminals)
	r.SkipWhitespace()

	tk2 := ParseToken(r, tokenTerminals)
	r.SkipWhitespace()

	tk3 := ParseToken(r, tokenTerminals)

	if tk1.Contents() != "first" || tk2.Contents() != "second" || tk3.Contents() != "third" {
		t.Errorf("expected tokens ['first', 'second', 'third'], got %q", []Token{tk1, tk2, tk3})
	}
}

func TestTerminals(t *testing.T) {
	r := newStringReader("token nextToken")

	var tokens []string
	for r.Current() != 'T' {
		tk := ParseToken(r, []rune{'T'})

		tokens = append(tokens, tk.Contents())

		r.SkipWhitespace()
	}

	if !slices.Equal(tokens, []string{"token", "next"}) {
		t.Errorf("expected tokens ['token', 'next'], got %q", tokens)
	}
}

func TestRedirect(t *testing.T) {
	tests := []struct {
		name   string
		in     string
		fd     int
		target string
	}{
		{"implicit stdout", ">/dev/null", 1, "/dev/null"},
		{"explicit stdout", "1>/tmp/out", 1, "/tmp/out"},
		{"stderr", "2>/tmp/err", 2, "/tmp/err"},
		{"implicit stdout adjacent", "> /dev/null", 1, "/dev/null"},
		{"explicit stdout adjacent", "1> /tmp/out", 1, "/tmp/out"},
		{"stderr adjacent", "2> /tmp/err", 2, "/tmp/err"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newStringReader(tt.in)

			token := ParseToken(r, tokenTerminals)
			if token.Type() != RedirectToken {
				t.Errorf("expected token type to be 'Redirect', got '%v'", token.Type())
			}

			fd := token.(Redirect).FileDesc()
			if fd != tt.fd {
				t.Errorf("expected file descriptor to be '%d', got '%d'", tt.fd, fd)
			}

			target := token.(Redirect).Target()
			if target != tt.target {
				t.Errorf(
					"expected target %q for input %q; got %q",
					tt.target, tt.in, target)
			}
		})
	}
}

func TestQuotesAndEscapes(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"single quotes surround", "'hello world'", "hello world"},
		{"single quotes inline", "hello' 'world", "hello world"},
		{"single quotes empty", "hello''world", "helloworld"},
		{"double quotes surround", "\"good day\"", "good day"},
		{"double quotes inline", "good\" \"day", "good day"},
		{"double quotes empty", "good\"\"day", "goodday"},
		{"escaped spaces outside quotes", "three\\ \\ \\ spaces", "three   spaces"},
		{"escaped single space", "before\\   after", "before "},
		{"escaped any char", "test\\nexample", "testnexample"},
		{"escaped backslash", "hello\\\\world", "hello\\world"},
		{"escaped backslash in quote", "\"A \\\\ escapes itself\"", "A \\ escapes itself"},
		{"escaped quote in quotes", "\"A \\\" inside double quotes\"", "A \" inside double quotes"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			r := newStringReader(test.input)

			tk := ParseToken(r, tokenTerminals)
			if tk.Type() != ArgumentToken {
				t.Errorf("expected token type to be 'Argument', got '%v'", tk.Type())
			}

			if tk.Contents() != test.expected {
				t.Errorf("expected token %q, got %q", test.expected, tk.Contents())
			}
		})
	}
}
