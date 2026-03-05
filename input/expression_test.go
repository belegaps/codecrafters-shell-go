package input

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/codecrafters-io/shell-starter-go/adapters/driven"
	"github.com/codecrafters-io/shell-starter-go/adapters/driven/forinout"
	"github.com/codecrafters-io/shell-starter-go/require"
)

func TestSimpleTokenizing(t *testing.T) {
	r := newStringReader("hello world")

	exp, err := ParseExpression(r, []rune{'\r', '\n', EOF})
	require.NoError(t, err)

	got := exp.Args()
	if len(got) != 2 {
		t.Errorf("expected 2 arguments, got %q", got)
	}

	if got[0] != "hello" || got[1] != "world" {
		t.Errorf("expected ['hello', 'world'], got %q", got)
	}
}

func TestWithRedirects(t *testing.T) {
	r := newStringReader("echo hello world > /dev/null")

	exp, err := ParseExpression(r, []rune{'\r', '\n', EOF})
	require.NoError(t, err)

	args := exp.Args()
	if len(args) != 3 {
		t.Errorf("expected 3 arguments, got %q", args)
	}

	redirects := exp.Redirects()
	if len(redirects) != 1 {
		t.Errorf("expected 1 redirect, got %d", len(redirects))
	}
}

func TestExecution(t *testing.T) {
	tests := []struct {
		name   string
		runner func(t *testing.T)
	}{
		{"simple execution", testSimpleExecution},
		{"with redirect", testWithRedirect},
		{"with error redirect", testWithErrorRedirect},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.runner(t)
		})
	}
}

func testSimpleExecution(t *testing.T) {
	tmpDir := t.TempDir()

	wantFiles := []string{"1-one", "2-two", "3-three"}
	for _, wantFile := range wantFiles {
		err := os.WriteFile(filepath.Join(tmpDir, wantFile), []byte("hello world"), 0600)
		require.NoError(t, err)
	}

	r := newStringReader(fmt.Sprintf("ls -1 %s", tmpDir))

	exp, err := ParseExpression(r, []rune{'\r', '\n', EOF})
	require.NoError(t, err)

	inout := &forinout.BufferedIO{}
	env := driven.OsEnvironment()

	exe, err := exp.Start(inout, env)
	require.NoError(t, err)
	defer mustClose(t, exe)

	err = exe.Wait()
	require.NoError(t, err)

	gotFiles := strings.Split(strings.TrimSpace(inout.Out.String()), "\n")
	if !slices.Equal(wantFiles, gotFiles) {
		t.Errorf("expected %q, got %q", wantFiles, gotFiles)
	}
}

func testWithRedirect(t *testing.T) {
	tmpDir := t.TempDir()

	wantFiles := []string{"1-huey", "2-dewey", "3-louie"}
	writeFiles(t, tmpDir, wantFiles)

	outFile := filepath.Join(tmpDir, ".out")

	r := newStringReader(fmt.Sprintf("ls -1 %s > %s", tmpDir, outFile))

	exp, err := ParseExpression(r, []rune{'\r', '\n', EOF})
	require.NoError(t, err)

	inout := &forinout.BufferedIO{}
	env := driven.OsEnvironment()

	exe, err := exp.Start(inout, env)
	require.NoError(t, err)
	defer mustClose(t, exe)

	err = exe.Wait()
	require.NoError(t, err)

	if inout.Out.String() != "" {
		t.Errorf("expected no output, got %q", inout.Out.String())
	}

	outFileContents, err := os.ReadFile(outFile)

	gotFiles := strings.Split(strings.TrimSpace(string(outFileContents)), "\n")
	if !slices.Equal(wantFiles, gotFiles) {
		t.Errorf("expected %q, got %q", wantFiles, gotFiles)
	}
}

func testWithErrorRedirect(t *testing.T) {
	tmpDir := t.TempDir()

	notExist := filepath.Join(tmpDir, "not-exist")
	errFile := filepath.Join(tmpDir, ".err")

	exp, err := parseExpresssion(t, fmt.Sprintf("ls -1 %s 2> %s", notExist, errFile))
	require.NoError(t, err)

	inout := &forinout.BufferedIO{}
	env := driven.OsEnvironment()

	exe, err := exp.Start(inout, env)
	require.NoError(t, err)
	defer mustClose(t, exe)

	err = exe.Wait()
	require.Error(t, err)

	if inout.Err.String() != "" {
		t.Errorf("expected no output, got %q", inout.Out.String())
	}

	errFileContents, err := os.ReadFile(errFile)
	require.NoError(t, err)

	errorOutput := strings.TrimSpace(string(errFileContents))
	if errorOutput == "" {
		t.Errorf("expected error output, got %q", errorOutput)
	}
}

func parseExpresssion(t *testing.T, input string) (Expression, error) {
	t.Helper()

	r := newStringReader(input + "\n")

	return ParseExpression(r, []rune{'\r', '\n', EOF})
}

func writeFiles(t *testing.T, dir string, files []string) {
	t.Helper()

	for _, filename := range files {
		err := os.WriteFile(filepath.Join(dir, filename), []byte("hello world"), 0600)
		require.NoError(t, err)
	}
}

func mustClose(t *testing.T, c io.Closer) {
	require.NoError(t, c.Close())
}
