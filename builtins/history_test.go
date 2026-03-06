package builtins

import (
	"os"
	"path/filepath"
	"slices"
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

	want := "    3  three\n    4  history 2\n"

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

func TestHistoryAddHook(t *testing.T) {
	defer require.NoPanic(t)

	var added []string
	add := func(entry string) {
		added = append(added, entry)
	}

	history := driven.NewHistoryRepositoryEx(add)

	want := []string{"one", "two", "three"}
	for _, entry := range want {
		history.AddHistoryEntry(entry)
	}

	if !slices.Equal(want, added) {
		t.Errorf("expected %q; got %q", want, added)
	}
}

func TestReadHistory(t *testing.T) {
	defer require.NoPanic(t)

	tmpDir := t.TempDir()
	historyFile := filepath.Join(tmpDir, ".history")

	err := os.WriteFile(historyFile, []byte("one\ntwo\nthree\n"), 0600)
	require.NoError(t, err)

	inout := forinout.BufferedIO{}
	history := driven.NewHistoryRepository()

	err = History(&inout, history, []string{"-r", historyFile})
	require.NoError(t, err)

	want := []string{"one", "two", "three"}
	got := history.GetHistoryEntries()

	if !slices.Equal(want, got) {
		t.Errorf("expected %q; got %q", want, got)
	}
}

func TestWriteHistory(t *testing.T) {
	defer require.NoPanic(t)

	tmpDir := t.TempDir()
	historyFile := filepath.Join(tmpDir, ".history")

	history := driven.NewHistoryRepository()
	history.AddHistoryEntry("one")
	history.AddHistoryEntry("two")
	history.AddHistoryEntry("three")

	inout := forinout.BufferedIO{}
	err := History(&inout, history, []string{"-w", historyFile})
	require.NoError(t, err)

	want := []byte("one\ntwo\nthree\n")
	got, err := os.ReadFile(historyFile)
	require.NoError(t, err)

	if !slices.Equal(got, want) {
		t.Errorf("expected %q; got %q", string(want), string(got))
	}
}

func TestAppendHistory(t *testing.T) {
	defer require.NoPanic(t)

	tmpDir := t.TempDir()
	historyFile := filepath.Join(tmpDir, ".history")

	err := os.WriteFile(historyFile, []byte("four\nfive\n"), 0600)
	require.NoError(t, err)

	history := driven.NewHistoryRepository()
	history.AddHistoryEntry("one")
	history.AddHistoryEntry("two")
	history.AddHistoryEntry("three")

	inout := forinout.BufferedIO{}
	err = History(&inout, history, []string{"-a", historyFile})
	require.NoError(t, err)

	want := []byte("four\nfive\none\ntwo\nthree\n")
	got, err := os.ReadFile(historyFile)
	require.NoError(t, err)

	if !slices.Equal(got, want) {
		t.Errorf("expected %q; got %q", string(want), string(got))
	}
}
