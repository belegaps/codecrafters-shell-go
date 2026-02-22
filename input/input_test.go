package input

import (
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

	gotCmd, gotArgs := SplitInput(strings.Join(want, " "))
	if gotCmd != want[0] {
		t.Errorf("SplitInput(%q) = %q, want %q", strings.Join(want, " "), gotCmd, want[0])
	}

	if !slices.Equal(want[1:], gotArgs) {
		t.Errorf("SplitInput(%q) = %q, want %q", strings.Join(want, " "), gotArgs, want[1:])
	}
}
