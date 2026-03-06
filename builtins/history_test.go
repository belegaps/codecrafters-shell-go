package builtins

import (
	"testing"

	"github.com/codecrafters-io/shell-starter-go/adapters/driven"
	"github.com/codecrafters-io/shell-starter-go/adapters/driven/forinout"
	"github.com/codecrafters-io/shell-starter-go/require"
)

func TestHistory(t *testing.T) {
	inout := forinout.BufferedIO{}
	history := driven.NewHistoryRepository()

	err := History(&inout, history)
	require.NoError(t, err)

	if inout.Out.String() != "" {
		t.Errorf("expected no output, got %s", inout.Out.String())
	}
}

func TestHistoryListing(t *testing.T) {
	require.NoPanic(t)

	want := "    1  one\n    2  two\n    3  three\n"

	history := driven.NewHistoryRepository()

	history.AddHistoryEntry("one")
	history.AddHistoryEntry("two")
	history.AddHistoryEntry("three")

	inout := forinout.BufferedIO{}

	err := History(&inout, history)
	require.NoError(t, err)

	got := inout.Out.String()
	if got != want {
		t.Errorf("expected output %q; got %q", want, got)
	}
}
