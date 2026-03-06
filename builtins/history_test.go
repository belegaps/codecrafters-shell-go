package builtins

import (
	"testing"

	"github.com/codecrafters-io/shell-starter-go/adapters/driven"
	"github.com/codecrafters-io/shell-starter-go/adapters/driven/forinout"
	"github.com/codecrafters-io/shell-starter-go/require"
)

func TestHistory(t *testing.T) {
	defer require.NoPanic(t)

	inout := forinout.BufferedIO{}
	history := driven.NewHistoryRepository()

	err := History(&inout, history, []string{})
	require.NoError(t, err)

	if inout.Out.String() != "" {
		t.Errorf("expected no output, got %s", inout.Out.String())
	}
}

func TestHistoryListing(t *testing.T) {
	defer require.NoPanic(t)

	want := "    1  one\n    2  two\n    3  three\n    4  history\n"

	history := driven.NewHistoryRepository()

	history.AddHistoryEntry("one")
	history.AddHistoryEntry("two")
	history.AddHistoryEntry("three")
	history.AddHistoryEntry("history")

	inout := forinout.BufferedIO{}

	err := History(&inout, history, []string{})
	require.NoError(t, err)

	got := inout.Out.String()
	if got != want {
		t.Errorf("expected output %q; got %q", want, got)
	}
}

func TestLimitedOutput(t *testing.T) {
	defer require.NoPanic(t)

	want := "    2  two\n    3  three\n    4  history 2\n"

	history := driven.NewHistoryRepository()

	history.AddHistoryEntry("one")
	history.AddHistoryEntry("two")
	history.AddHistoryEntry("three")
	history.AddHistoryEntry("history 2")

	inout := forinout.BufferedIO{}

	err := History(&inout, history, []string{"2"})
	require.NoError(t, err)

	got := inout.Out.String()
	if got != want {
		t.Errorf("expected output %q; got %q", want, got)
	}
}
