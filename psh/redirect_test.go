package psh

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/codecrafters-io/shell-starter-go/adapters/driven/forinout"
	"github.com/codecrafters-io/shell-starter-go/require"
)

func TestRedirectStdout(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "redirect-stdout")
	require.NoError(t, err)
	defer removeAll(t, tmpDir)

	filePath := filepath.Join(tmpDir, "test.out")

	inout := &forinout.BufferedIO{}

	redirect, args, err := Redirect(inout, []string{">", filePath})
	require.NoError(t, err)

	if len(args) != 0 {
		t.Errorf("Expected no arguments left; got %q", args)
	}

	want := []byte("hello world\n")

	_, err = redirect.Stdout().Write(want)
	require.NoError(t, err)

	_, err = redirect.Stderr().Write([]byte("unwanted\n"))
	require.NoError(t, err)

	err = redirect.Close()
	require.NoError(t, err)

	got, err := os.ReadFile(filePath)
	require.NoError(t, err)

	if !bytes.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestRedirectStderr(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "redirect-stdout")
	require.NoError(t, err)
	defer removeAll(t, tmpDir)

	filePath := filepath.Join(tmpDir, "test.err")

	inout := &forinout.BufferedIO{}

	redirect, args, err := Redirect(inout, []string{"2>", filePath})
	require.NoError(t, err)

	if len(args) != 0 {
		t.Errorf("Expected no arguments left; got %q", args)
	}

	want := []byte("hello world\n")

	_, err = redirect.Stderr().Write(want)
	require.NoError(t, err)

	_, err = redirect.Stdout().Write([]byte("unwanted\n"))
	require.NoError(t, err)

	err = redirect.Close()
	require.NoError(t, err)

	got, err := os.ReadFile(filePath)
	require.NoError(t, err)

	if !bytes.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func removeAll(t *testing.T, path string) {
	t.Helper()

	err := os.RemoveAll(path)
	require.NoError(t, err)
}
