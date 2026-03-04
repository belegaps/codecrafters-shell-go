package input

import (
	"testing"

	"github.com/codecrafters-io/shell-starter-go/require"
)

func TestSimpleTokenizing(t *testing.T) {
	r := newStringReader("hello world")

	exp, err := ParseExpression(r, []rune{'\r', '\n', EOF})
	require.NoError(t, err)

	got := exp.Args()
	if len(got) != 2 {
		t.Errorf("expected 2 arguments, got %q", got)
	}

	if got[0] != "hello" || got[1] != "world" {
		t.Errorf("expected ['hello', 'world'], got %q", got)
	}
}

func TestWithRedirects(t *testing.T) {
	r := newStringReader("echo hello world > /dev/null")

	exp, err := ParseExpression(r, []rune{'\r', '\n', EOF})
	require.NoError(t, err)

	args := exp.Args()
	if len(args) != 3 {
		t.Errorf("expected 3 arguments, got %q", args)
	}

	redirects := exp.Redirects()
	if len(redirects) != 1 {
		t.Errorf("expected 1 redirect, got %d", len(redirects))
	}
}
