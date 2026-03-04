package input

import (
	"testing"

	"github.com/codecrafters-io/shell-starter-go/require"
)

func TestSimplePipeline(t *testing.T) {
	r := newStringReader("echo hello world | cat")

	p, err := ParsePipeline(r, []rune{'\r', '\n', EOF})
	require.NoError(t, err)

	exprs := p.Expressions()
	if len(exprs) != 2 {
		t.Errorf("expected 2 expressions, got %d", len(exprs))
	}
}
