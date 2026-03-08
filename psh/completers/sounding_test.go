package completers

import (
	"testing"

	"github.com/codecrafters-io/shell-starter-go/ports/driven"
)

func TestDelegatePassthrough(t *testing.T) {
	br := &noopRinger{}

	delegate := cmpl{
		commands: []string{"go", "git", "git-shell", "gopher"},
	}

	completer := SoundingCompleter(br, delegate)

	completions, _ := completer.Do([]rune{'g'}, 1)
	if len(completions) != 4 {
		t.Errorf("expected 4 completions, got %q", completions)
	}
}

func TestSound(t *testing.T) {
	br := &noopRinger{}

	delegate := cmpl{
		commands: []string{"go", "git", "git-shell", "gopher"},
	}

	completer := SoundingCompleter(br, delegate)

	completions, _ := completer.Do([]rune{'t'}, 1)
	if len(completions) != 0 {
		t.Errorf("expected 0 completions, got %q", completions)
	}

	if br.count != 1 {
		t.Error("expected bell output, got nothing")
	}
}

type noopRinger struct {
	count int
}

func (n *noopRinger) YankTheRope() {
	n.count++
}

var _ driven.ForRingingTheBell = (*noopRinger)(nil)
