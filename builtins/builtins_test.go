package builtins

import (
	"io"
	"reflect"
	"slices"
	"sync"
	"testing"

	"github.com/codecrafters-io/shell-starter-go/adapters/driven"
	"github.com/codecrafters-io/shell-starter-go/adapters/driven/forinout"
	"github.com/codecrafters-io/shell-starter-go/require"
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

func TestLongestCommonPrefix(t *testing.T) {
	ac := &autoCompleter{
		commands: map[string]BuiltinFn{
			"go":        nil,
			"git":       nil,
			"git-shell": nil,
			"grep":      nil,
		},
	}

	input := []rune("gi")

	_, lcp := ac.Do(input, len(input))
	if lcp != 3 {
		t.Errorf("expected longest common prefix to be 3; got %d", lcp)
	}
}

func TestExecute(t *testing.T) {
	inout := forinout.BufferedIO{}
	env := driven.OsEnvironment()
	history := driven.NewHistoryRepository()

	process, found, err := Execute(&inout, env, history, "type", []string{"echo"})
	require.NoError(t, err)
	require.True(t, found)
	defer mustClose(process)

	err = process.Wait()
	require.NoError(t, err)

	gotOut := inout.Out.String()
	wantOut := "echo is a shell builtin\n"

	if gotOut != wantOut {
		t.Errorf("expecetd output %q; got = %q", wantOut, gotOut)
	}
}

func TestMultipleWaiters(t *testing.T) {
	inout := forinout.BufferedIO{}
	env := driven.OsEnvironment()
	history := driven.NewHistoryRepository()

	process, found, err := Execute(
		&inout, env, history, "echo", []string{"type", "is", "a", "shell", "builtin"})
	require.NoError(t, err)
	require.True(t, found)
	defer mustClose(process)

	fn := func() {
		err := process.Wait()
		require.NoError(t, err)
	}

	wg := sync.WaitGroup{}
	wg.Go(fn)
	wg.Go(fn)

	wg.Wait()
}

func sorted(newLine [][]rune) (got []string) {
	for _, w := range newLine {
		got = append(got, string(w))
	}
	slices.Sort(got)
	return
}

func mustClose(c io.Closer) {
	_ = c.Close()
}
