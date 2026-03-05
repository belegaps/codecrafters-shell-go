package input

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/codecrafters-io/shell-starter-go/adapters/driven"
	"github.com/codecrafters-io/shell-starter-go/adapters/driven/forinout"
	"github.com/codecrafters-io/shell-starter-go/require"
)

func TestExecute(t *testing.T) {
	tests := []struct {
		name   string
		runner func(t *testing.T, tmpdir string)
	}{
		{"waiting for executable", testWait},
		{"multiple waiters", testMultipleWaiters},
		{"waiting after process exit", testWaitingAfterProcessDone},
		{"failing process", testErrorResult},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir, err := os.MkdirTemp("", "execute")
			require.NoError(t, err)
			defer mustRemoveAll(t, tmpDir)

			tt.runner(t, tmpDir)
		})
	}
}

func testWait(t *testing.T, tmpDir string) {
	var err error

	wantFiles := []string{"1-one", "2-two", "3-three"}
	for _, file := range wantFiles {
		err = os.WriteFile(filepath.Join(tmpDir, file), []byte("hello world"), 0600)
		require.NoError(t, err)
	}

	inout := &forinout.BufferedIO{}
	env := driven.OsEnvironment()

	process, err := execute(inout, env, "ls", []string{"-1", tmpDir})
	require.NoError(t, err)

	err = process.Wait()
	require.NoError(t, err)

	gotFiles := strings.Split(strings.TrimSpace(inout.Out.String()), "\n")
	if !slices.Equal(wantFiles, gotFiles) {
		t.Errorf("expected output: %q; got:%q", wantFiles, gotFiles)
	}
}

func testMultipleWaiters(t *testing.T, tmpDir string) {
	inout := &forinout.BufferedIO{}
	env := driven.OsEnvironment()

	process, err := execute(inout, env, "sleep", []string{"0.1"})
	require.NoError(t, err)

	var wg sync.WaitGroup

	wg.Go(func() {
		err = process.Wait()
	})
	wg.Go(func() {
		err = process.Wait()
	})
	wg.Wait()
}

func testWaitingAfterProcessDone(t *testing.T, _ string) {
	inout := &forinout.BufferedIO{}
	env := driven.OsEnvironment()

	process, err := execute(inout, env, "sleep", []string{"0.1"})
	require.NoError(t, err)

	err = process.Wait()

	err2 := process.Wait()
	if !errors.Is(err2, err) {
		t.Errorf("expected error %v; got %v", err, err2)
	}
}

func testErrorResult(t *testing.T, tmpDir string) {
	inout := &forinout.BufferedIO{}
	env := driven.OsEnvironment()

	process, err := execute(inout, env, "ls", []string{filepath.Join(tmpDir, "not-found")})
	require.NoError(t, err)

	err = process.Wait()
	require.Error(t, err)
}

func mustRemoveAll(t *testing.T, dir string) {
	err := os.RemoveAll(dir)
	require.NoError(t, err)
}
