package input

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/codecrafters-io/shell-starter-go/adapters/driven"
	"github.com/codecrafters-io/shell-starter-go/adapters/driven/forinout"
	driven2 "github.com/codecrafters-io/shell-starter-go/ports/driven"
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

func TestBuiltIn(t *testing.T) {
	want := "echo is a shell builtin\n"
	exp, err := parseExpresssion(t, "type echo")
	require.NoError(t, err)

	inout := &forinout.BufferedIO{}
	env := driven.OsEnvironment()
	history := driven.NewHistoryRepository()

	process, err := exp.Start(inout, env, history)
	require.NoError(t, err)
	defer mustClose(t, process)

	err = process.Wait()
	require.NoError(t, err)

	got := inout.Out.String()
	if got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}

func TestExecution(t *testing.T) {
	tests := []struct {
		name   string
		runner func(*testing.T, *forinout.BufferedIO, driven2.ForReadingEnv)
	}{
		{"simple execution", testSimpleExecution},
		{"with redirect", testWithRedirect},
		{"with error redirect", testWithErrorRedirect},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inout := &forinout.BufferedIO{}
			env := driven.OsEnvironment()

			tt.runner(t, inout, env)
		})
	}
}

func testSimpleExecution(t *testing.T, inout *forinout.BufferedIO, env driven2.ForReadingEnv) {
	tmpDir := t.TempDir()

	wantFiles := []string{"1-one", "2-two", "3-three"}
	writeFiles(t, tmpDir, wantFiles)

	exp, err := parseExpresssion(t, fmt.Sprintf("ls -1 %s", tmpDir))
	require.NoError(t, err)

	history := driven.NewHistoryRepository()

	exe, err := exp.Start(inout, env, history)
	require.NoError(t, err)
	defer mustClose(t, exe)

	err = exe.Wait()
	require.NoError(t, err)

	gotFiles := parseLsOutput(t, inout.Out.String())
	require.SlicesEqual(t, wantFiles, gotFiles)
}

func testWithRedirect(t *testing.T, inout *forinout.BufferedIO, env driven2.ForReadingEnv) {
	tmpDir := t.TempDir()

	wantFiles := []string{"1-huey", "2-dewey", "3-louie"}
	writeFiles(t, tmpDir, wantFiles)

	outFile := filepath.Join(tmpDir, ".out")

	exp, err := parseExpresssion(t, fmt.Sprintf("ls -1 %s > %s", tmpDir, outFile))
	require.NoError(t, err)

	err = runExpression(t, exp, inout, env)
	require.NoError(t, err)

	require.StringEmpty(t, inout.Out.String())

	gotFiles := parseLsOutput(t, readFile(t, outFile))
	require.SlicesEqual(t, wantFiles, gotFiles)
}

func testWithErrorRedirect(t *testing.T, inout *forinout.BufferedIO, env driven2.ForReadingEnv) {
	tmpDir := t.TempDir()

	notExist := filepath.Join(tmpDir, "not-exist")
	errFile := filepath.Join(tmpDir, ".err")

	exp, err := parseExpresssion(t, fmt.Sprintf("ls -1 %s 2> %s", notExist, errFile))
	require.NoError(t, err)

	err = runExpression(t, exp, inout, env)
	require.Error(t, err)

	errFileContents, err := os.ReadFile(errFile)
	require.NoError(t, err)

	errorOutput := strings.TrimSpace(string(errFileContents))
	require.StringNotEmpty(t, errorOutput)
}

// readFile returns the contents of the file at filePath as a string
func readFile(t *testing.T, filePath string) string {
	bytes, err := os.ReadFile(filePath)
	require.NoError(t, err)

	return string(bytes)
}

// parseLsOutput returns a slice of lines parsed from the output of an `ls -1`
// command.
func parseLsOutput(t *testing.T, output string) []string {
	t.Helper()
	return strings.Split(strings.TrimSpace(output), "\n")
}

// runExpression runs the exp expression and waits for it to complete
func runExpression(
	t *testing.T,
	exp Expression,
	inout driven2.ForInputOutput,
	env driven2.ForReadingEnv,
) error {
	t.Helper()

	history := driven.NewHistoryRepository()

	exe, err := exp.Start(inout, env, history)
	require.NoError(t, err)
	defer mustClose(t, exe)

	return exe.Wait()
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
