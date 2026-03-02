package completers

import (
	"testing"

	"github.com/codecrafters-io/shell-starter-go/adapters/driven/forinout"
)

func TestDelegatePassthrough(t *testing.T) {
	inout := &forinout.BufferedIO{}

	delegate := cmpl{
		commands: []string{"go", "git", "git-shell", "gopher"},
	}

	completer := SoundingCompleter(inout, delegate)

	completions, _ := completer.Do([]rune{'g'}, 1)
	if len(completions) != 4 {
		t.Errorf("expected 4 completions, got %q", completions)
	}
}

func TestSound(t *testing.T) {
	inout := &forinout.BufferedIO{}

	delegate := cmpl{
		commands: []string{"go", "git", "git-shell", "gopher"},
	}

	completer := SoundingCompleter(inout, delegate)

	completions, _ := completer.Do([]rune{'t'}, 1)
	if len(completions) != 0 {
		t.Errorf("expected 0 completions, got %q", completions)
	}

	out := inout.Out.Bytes()
	if len(out) != 1 || out[0] != '\x07' {
		t.Errorf("expected bell output, got %q", out)
	}
}
