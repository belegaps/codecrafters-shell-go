package files

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	ports "github.com/codecrafters-io/shell-starter-go/ports/driven"
	"github.com/codecrafters-io/shell-starter-go/require"
)

func TestAutoCompleter(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "auto-completer")
	require.NoError(t, err)
	defer removeAll(t, tmpDir)

	pathDirs := createPaths(t, tmpDir)
	path := strings.Join(pathDirs, string(os.PathListSeparator))

	env := &fre{path}
	ac := AutoCompleter(env)

	lines, _ := ac.Do([]rune{'t'}, 1)
	if len(lines) != 2 {
		t.Errorf("expected 2 lines, got %q", lines)
	}
}

func TestLongestCommonPrefix(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "auto-completer")
	require.NoError(t, err)
	defer removeAll(t, tmpDir)

	pathDirs := createXyzPaths(t, tmpDir)
	path := strings.Join(pathDirs, string(os.PathListSeparator))

	env := &fre{path}
	ac := AutoCompleter(env)

	_, lcp := ac.Do([]rune("xyz"), 3)
	if lcp != 4 {
		t.Errorf("expected longest common prefix to be 4, got %d", lcp)
	}
}

func TestNonExecutableCompletion(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "non-executable-completion")
	require.NoError(t, err)
	defer removeAll(t, tmpDir)

	pathDirs := createPaths(t, tmpDir)
	path := strings.Join(pathDirs, string(os.PathListSeparator))

	env := &fre{path}
	ac := AutoCompleter(env)

	lines, _ := ac.Do([]rune{'f'}, 1)
	if len(lines) != 0 {
		t.Errorf("expected no lines, got %q", lines)
	}
}

func TestDirectoryCompletion(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "directory-completion")
	require.NoError(t, err)
	defer removeAll(t, tmpDir)

	pathDirs := createPaths(t, tmpDir)

	env := &fre{path: strings.Join(pathDirs, string(os.PathListSeparator))}
	ac := AutoCompleter(env)

	lines, _ := ac.Do([]rune("sub"), 3)
	if len(lines) != 0 {
		t.Errorf("expected no lines, got %q", lines)
	}
}

type fre struct {
	path string
}

func (f *fre) GetEnv(key string) string {
	if key == "PATH" {
		return f.path
	}
	return ""
}

var _ ports.ForReadingEnv = (*fre)(nil)

func createPaths(t *testing.T, tmpDir string) []string {
	dirNames := []string{"one", "two", "three", "four", "five", "six", "seven"}
	paths := make([]string, 0, len(dirNames))
	for _, dirName := range dirNames {
		path := filepath.Join(tmpDir, dirName)
		require.NoError(t, os.MkdirAll(path, 0700))

		require.NoError(t, os.MkdirAll(filepath.Join(path, "subdir"), 0700))

		paths = append(paths, path)

		var permissions os.FileMode = 0700
		if strings.HasPrefix(dirName, "f") {
			permissions = 0600
		}

		err := os.WriteFile(filepath.Join(path, dirName), []byte("#!/usr/bin/env bash"), permissions)
		require.NoError(t, err)
	}
	return paths
}

func createXyzPaths(t *testing.T, tmpDir string) []string {
	dirNames := []string{"one", "two", "three"}
	paths := make([]string, 0, len(dirNames))
	for _, dirName := range dirNames {
		path := filepath.Join(tmpDir, dirName)
		require.NoError(t, os.MkdirAll(path, 0700))

		paths = append(paths, path)

		err := os.WriteFile(
			filepath.Join(path, fmt.Sprintf("xyz_%s", dirName)),
			[]byte("#!/usr/bin/env bash"),
			0755)
		require.NoError(t, err)
	}
	return paths
}

func removeAll(t *testing.T, dir string) {
	require.NoError(t, os.RemoveAll(dir))
}
