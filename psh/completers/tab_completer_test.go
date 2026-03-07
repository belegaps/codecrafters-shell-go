package completers

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/chzyer/readline"
	"github.com/codecrafters-io/shell-starter-go/ports/driven"
	"github.com/codecrafters-io/shell-starter-go/require"
)

func TestCompleteSingleFile(t *testing.T) {
	tmpDir := t.TempDir()

	err := os.WriteFile(filepath.Join(tmpDir, "readme.txt"), []byte("Read me first!"), 0600)
	require.NoError(t, err)

	ac := &noopCompleter{}
	wd := &workingDir{
		cwd: tmpDir,
	}

	tc := TabCompleter(ac, wd, func() {})

	line := []rune("cat re")
	newLine, newPos, ok := tc.OnChange(line, len(line), readline.CharTab)
	require.True(t, ok)

	if newPos != len(newLine) {
		t.Errorf("newPos should have been %d, was %d", len(newLine), newPos)
	}

	want := "cat readme.txt "
	if string(newLine) != want {
		t.Errorf("Expected completed line %q; got %q", want, string(newLine))
	}
}

type noopCompleter struct{}

func (n noopCompleter) Do(_ []rune, _ int) (newLine [][]rune, length int) {
	return nil, 0
}

var _ readline.AutoCompleter = (*noopCompleter)(nil)

type workingDir struct {
	cwd string
}

func (w *workingDir) IsAbs(path string) bool {
	return filepath.IsAbs(path)
}

func (w *workingDir) GetCwd() (string, error) {
	return w.cwd, nil
}

func (w *workingDir) IsDir(path string) (bool, error) {
	if !w.IsAbs(path) {
		path = filepath.Join(w.cwd, path)
	}

	stat, err := os.Stat(path)
	if err != nil {
		return false, err
	}

	return stat.IsDir(), nil
}

func (w *workingDir) ChangeDir(dir string) error {
	if isDir, err := w.IsDir(dir); err != nil {
		return err
	} else if !isDir {
		return fmt.Errorf("%s is not a directory", dir)
	}
	w.cwd = dir
	return nil
}

func (w *workingDir) GetHomeDir() (string, error) {
	return os.Getenv("HOME"), nil
}

var _ driven.ForManagingCwd = (*workingDir)(nil)
