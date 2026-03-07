package driven

import (
	"io"
	"os"
	"path/filepath"
	"slices"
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

func TestWriteHistory(t *testing.T) {
	defer require.NoPanic(t)

	tmpFile := t.TempDir()
	historyFile := filepath.Join(tmpFile, ".history")

	repository := NewHistoryRepository()
	repository.AddHistoryEntry("huey")
	repository.AddHistoryEntry("dewey")
	repository.AddHistoryEntry("louie")

	err := repository.WriteHistory(historyFile)
	require.NoError(t, err)

	want := "huey\ndewey\nlouie\n"
	contents, err := os.ReadFile(historyFile)
	got := string(contents)

	if got != want {
		t.Errorf("expected %q; got %q", want, got)
	}
}

func TestReadHistory(t *testing.T) {
	defer require.NoPanic(t)

	want := []string{"huey", "dewey", "louie"}

	tmpFile := t.TempDir()
	historyFile := filepath.Join(tmpFile, ".history")

	var fileContents []byte
	for _, entry := range want {
		fileContents = append(fileContents, []byte(entry+"\n")...)
	}

	err := os.WriteFile(historyFile, fileContents, 0600)
	require.NoError(t, err)

	repository := NewHistoryRepository()
	err = repository.ReadHistory(historyFile)
	require.NoError(t, err)

	got := repository.GetHistoryEntries()

	if !slices.Equal(want, got) {
		t.Errorf("expected %q; got %q", want, got)
	}
}

func TestUpdateHistory(t *testing.T) {
	defer require.NoPanic(t)

	tmpFile := t.TempDir()
	historyFile := filepath.Join(tmpFile, ".history")
	controlFile := filepath.Join(tmpFile, ".control")

	superheroes := []string{
		"Photon Blaze",
		"Shadow Lynx",
		"Quantum Vortex",
		"Iron Warden",
		"Nova Pulse",
		"Crimson Specter",
		"Echo Falcon",
	}

	half := len(superheroes) / 2

	repository := NewHistoryRepository()
	for _, superhero := range superheroes[:half] {
		repository.AddHistoryEntry(superhero)
	}

	err := repository.WriteHistory(historyFile)
	require.NoError(t, err)

	for _, superhero := range superheroes[half:] {
		repository.AddHistoryEntry(superhero)
	}

	err = repository.UpdateHistory(historyFile)
	require.NoError(t, err)

	err = repository.WriteHistory(controlFile)
	require.NoError(t, err)

	history, err := os.ReadFile(historyFile)
	require.NoError(t, err)

	control, err := os.ReadFile(controlFile)
	require.NoError(t, err)

	if !slices.Equal(history, control) {
		t.Errorf("expected %q; got %q", control, history)
	}
}

func TestUpdateHistoryAfterRead(t *testing.T) {
	want := []string{
		"Nightmare Warden",
		"Venom Circuit",
		"Obsidian Shade",
		"Hex Tyrant",
		"Blight Phantom",
		"Iron Revenant",
		"Chaos Mirage",
	}
	half := len(want) / 2

	tmpDir := t.TempDir()
	historyFile := filepath.Join(tmpDir, ".history")

	saveHistoryFile(t, want[:half], historyFile)

	repository := NewHistoryRepository()

	err := repository.ReadHistory(historyFile)
	require.NoError(t, err)

	for _, villain := range want[half:] {
		repository.AddHistoryEntry(villain)
	}

	err = repository.UpdateHistory(historyFile)
	require.NoError(t, err)

	control := NewHistoryRepository()

	err = control.ReadHistory(historyFile)
	require.NoError(t, err)

	got := control.GetHistoryEntries()
	if !slices.Equal(want, got) {
		t.Errorf("expected %q; got %q", want, got)
	}
}

func saveHistoryFile(t *testing.T, entries []string, fname string) {
	t.Helper()

	f, err := os.Create(fname)
	require.NoError(t, err)
	defer mustClose(t, f)

	for _, entry := range entries {
		_, err = f.WriteString(entry + "\n")
		require.NoError(t, err)
	}
}

func mustClose(t *testing.T, c io.Closer) {
	require.NoError(t, c.Close())
}
