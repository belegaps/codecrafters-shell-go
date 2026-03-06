package driven

import (
	"testing"

	"github.com/codecrafters-io/shell-starter-go/require"
)

func TestFactoryFunction(t *testing.T) {
	repository := NewHistoryRepository()
	require.NotNil(t, repository)
}

func TestInitialState(t *testing.T) {
	defer require.NoPanic(t)

	repository := NewHistoryRepository()
	got := repository.GetHistoryEntries()
	if len(got) != 0 {
		t.Errorf("expected empty history entries; got %q", got)
	}
}

func TestAddEntry(t *testing.T) {
	defer require.NoPanic(t)

	wantEntry := "type history"

	repository := NewHistoryRepository()
	repository.AddHistoryEntry(wantEntry)

	entries := repository.GetHistoryEntries()
	if len(entries) != 1 {
		t.Errorf("expected 1 entry; got %q", entries)
	}

	gotEntry := entries[0]
	if gotEntry != wantEntry {
		t.Errorf("expected %q; got %q", wantEntry, gotEntry)
	}
}

func TestEntriesAddedAtEnd(t *testing.T) {
	defer require.NoPanic(t)

	wantEntry := "my-history"

	repository := NewHistoryRepository()
	repository.AddHistoryEntry("one")
	repository.AddHistoryEntry("two")
	repository.AddHistoryEntry("three")
	repository.AddHistoryEntry(wantEntry)

	entries := repository.GetHistoryEntries()
	if len(entries) != 4 {
		t.Errorf("expected 4 entries; got %q", entries)
	}

	gotEntry := entries[len(entries)-1]
	if gotEntry != wantEntry {
		t.Errorf("expected %q; got %q", wantEntry, gotEntry)
	}
}
