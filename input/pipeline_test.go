package input

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	driven2 "github.com/codecrafters-io/shell-starter-go/adapters/driven"
	"github.com/codecrafters-io/shell-starter-go/adapters/driven/forinout"
	"github.com/codecrafters-io/shell-starter-go/ports/driven"
	"github.com/codecrafters-io/shell-starter-go/require"
)

func TestSimplePipeline(t *testing.T) {
	r := newStringReader("echo hello world | cat")

	p, err := ParsePipeline(r, []rune{'\r', '\n', EOF})
	require.NoError(t, err)

	exprs := p.Expressions()
	if len(exprs) != 2 {
		t.Errorf("expected 2 expressions, got %d", len(exprs))
	}
}

func TestEmptyInput(t *testing.T) {
	r := newStringReader("\n")

	p, err := ParsePipeline(r, []rune{'\n'})
	require.NoError(t, err)

	inout := &forinout.BufferedIO{}
	env := driven2.OsEnvironment()
	history := driven2.NewHistoryRepository()

	err = p.Execute(inout, env, history)
	require.NoError(t, err)
}

func TestExecutePipeline(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "execute-pipeline-")
	require.NoError(t, err)
	defer removeAll(t, tmpDir)

	for _, name := range []string{"1-one", "2-two", "3-three"} {
		err = os.WriteFile(filepath.Join(tmpDir, name), []byte("hello world"), 0600)
		require.NoError(t, err)
	}

	err = os.Chdir(tmpDir)
	require.NoError(t, err)

	r := newStringReader("ls | cat\n")
	pl, err := ParsePipeline(r, []rune{'\n'})
	require.NoError(t, err)

	inout := forinout.BufferedIO{}
	err = pl.Execute(&inout, testEnv{
		"PATH": os.Getenv("PATH"),
	}, driven2.NewHistoryRepository())
	require.NoError(t, err)

	if strings.TrimSpace(inout.Out.String()) != "1-one\n2-two\n3-three" {
		t.Errorf("expected '1-one\\n2-two\\n3-three', got %q", inout.Out.String())
	}
}

func TestFailingPipeline(t *testing.T) {
	tmpDir := t.TempDir()
	nonExistent := filepath.Join(tmpDir, "non-existent")

	r := newStringReader(fmt.Sprintf("ls -1 %s\n", nonExistent))
	pl, err := ParsePipeline(r, []rune{'\n'})
	require.NoError(t, err)

	inout := &forinout.BufferedIO{}
	err = pl.Execute(inout, driven2.OsEnvironment(), driven2.NewHistoryRepository())
	require.Error(t, err)
}

func TestFailingChangeDir(t *testing.T) {
	tmpDir := t.TempDir()
	nonExistent := filepath.Join(tmpDir, "non-existent")

	wantErr := fmt.Sprintf("cd: %s: No such file or directory\n", nonExistent)

	r := newStringReader(fmt.Sprintf("cd %s\n", nonExistent))
	pl, err := ParsePipeline(r, []rune{'\n'})
	require.NoError(t, err)

	inout := &forinout.BufferedIO{}

	err = pl.Execute(inout, driven2.OsEnvironment(), driven2.NewHistoryRepository())
	require.Error(t, err)

	gotErr := inout.Err.String()
	if gotErr != wantErr {
		t.Errorf("expected %q, got %q", wantErr, gotErr)
	}
}

func removeAll(t *testing.T, path string) {
	err := os.RemoveAll(path)
	require.NoError(t, err)
}

type testEnv map[string]string

func (t testEnv) GetEnv(key string) string {
	if val, ok := t[key]; ok {
		return val
	}
	return ""
}

var _ driven.ForReadingEnv = (*testEnv)(nil)
