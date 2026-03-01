package builtins

import (
	"reflect"
	"slices"
	"testing"

	"github.com/codecrafters-io/shell-starter-go/adapters/driven/forinout"
)

func TestComplete(t *testing.T) {
	ac := &autoCompleter{
		commands: map[string]BuiltinFn{
			"go":        nil,
			"git":       nil,
			"git-shell": nil,
			"grep":      nil,
		},
	}

	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{"pos-1", "g", []string{"o ", "it ", "it-shell ", "rep "}},
		{"pos-2", "gi", []string{"t ", "t-shell "}},
		{"pos-3", "git", []string{" ", "-shell "}},
	}

	for _, tt := range tests {
		slices.Sort(tt.want)
		t.Run(tt.name, func(t *testing.T) {
			input := []rune(tt.input)

			newLine, _ := ac.Do(input, len(input))
			got := sorted(newLine)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Complete() got = %q, want = %q", got, tt.want)
			}
		})
	}
}

func TestMissingCompletion(t *testing.T) {
	inout := forinout.BufferedIO{}
	ac := &autoCompleter{
		commands: map[string]BuiltinFn{},
		inout:    &inout,
	}

	got, _ := ac.Do([]rune("tes"), 3)
	if len(got) != 0 {
		t.Errorf("expected empty completion result; got %q", got)
	}

	bell := inout.Out.Bytes()
	if len(bell) != 1 || bell[0] != '\x07' {
		t.Errorf("Expected bell character; got %q", bell)
	}
}

func sorted(newLine [][]rune) (got []string) {
	for _, w := range newLine {
		got = append(got, string(w))
	}
	slices.Sort(got)
	return
}
