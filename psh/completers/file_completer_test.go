package completers

import (
	"os"
	"path/filepath"
	"testing"

	ports "github.com/codecrafters-io/shell-starter-go/ports/driven"
	"github.com/codecrafters-io/shell-starter-go/require"
	"github.com/codecrafters-io/shell-starter-go/test"
)

func TestFactory(t *testing.T) {
	wd := setupDir(t)

	completer := NewFileCompleter(wd)
	require.NotNil(t, completer)
}

func TestFileComplete(t *testing.T) {
	tests := []struct {
		name   string
		runner func(t *testing.T, fc *fileCompleter)
	}{
		{"single file match", testSingleFileComplete},
		{"single dir match", testSingleDirComplete},
		{"nested dir completion", testNestedDirComplete},
		{"empty prefix completion", testEmptyPrefixCompletion},
		{"nested dir file completion", testNestedDirFileCompletion},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer require.NoPanic(t)
			fc := &fileCompleter{
				wd: setupDir(t),
			}

			tt.runner(t, fc)
		})
	}
}

func testSingleFileComplete(t *testing.T, fc *fileCompleter) {
	want := "me.txt "

	suffixes, _ := fc.Do([]rune("read"), 4)
	require.EqualM(t, 1, len(suffixes), "expected only one completion")

	got := string(suffixes[0])
	require.Equal(t, want, got)
}

func testSingleDirComplete(t *testing.T, fc *fileCompleter) {
	want := "dir/"

	suffixes, _ := fc.Do([]rune("sub"), 3)
	require.EqualM(t, 1, len(suffixes), "expected only one completion")

	got := string(suffixes[0])
	require.Equal(t, want, got)
}

func testNestedDirComplete(t *testing.T, fc *fileCompleter) {
	want := "subsubdir/"

	suffixes, _ := fc.Do([]rune("subdir/"), 7)
	require.EqualM(t, 1, len(suffixes), "expected only one completion")

	got := string(suffixes[0])
	require.Equal(t, want, got)
}

func testEmptyPrefixCompletion(t *testing.T, fc *fileCompleter) {
	suffixes, _ := fc.Do([]rune(""), 0)
	require.EqualM(t, 2, len(suffixes), "expected exactly two completions")

	require.Equal(t, "readme.txt ", string(suffixes[0]))
	require.Equal(t, "subdir/", string(suffixes[1]))
}

func testNestedDirFileCompletion(t *testing.T, fc *fileCompleter) {
	suffixes, _ := fc.Do([]rune("subdir/subsubdir/"), 17)
	require.EqualM(t, 1, len(suffixes), "expected exactly one completion")

	require.Equal(t, "buried-file.txt ", string(suffixes[0]))

}

func setupDir(t *testing.T) ports.ForManagingCwd {
	tempDir := t.TempDir()

	err := os.WriteFile(filepath.Join(tempDir, "readme.txt"), []byte("Read me first!"), 0600)
	require.NoError(t, err)

	subDir := filepath.Join(tempDir, "subdir")
	subSubDir := filepath.Join(subDir, "subsubdir")
	err = os.MkdirAll(subSubDir, 0700)
	require.NoError(t, err)

	err = os.WriteFile(filepath.Join(subSubDir, "buried-file.txt"), []byte("Hidden!"), 0600)
	require.NoError(t, err)

	return &test.MockForManagingCwd{Cwd: tempDir}
}
