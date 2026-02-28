package psh

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/codecrafters-io/shell-starter-go/adapters/driven/forinout"
	"github.com/codecrafters-io/shell-starter-go/ports/driven"
	"github.com/codecrafters-io/shell-starter-go/require"
)

func TestRedirect(t *testing.T) {
	tests := []struct {
		name     string
		operator string
		existing string
		test     func(*testing.T, driven.ForInputOutput) []byte
	}{
		{"Redirect stdout (default)", ">", "", testRedirectStdout},
		{"Redirect stdout (explicit)", "1>", "", testRedirectStdout},
		{"Redirect stderr", "2>", "", testRedirectStderr},
		{"Redirect (append, new file)", ">>", "", testRedirectAppendNewFile},
		{"Redirect (append, existing file)", ">>", "first line\n", testRedirectAppendExistingFile},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir, err := os.MkdirTemp("", "redirect-stdout")
			require.NoError(t, err)
			defer removeAll(t, tmpDir)

			filePath := filepath.Join(tmpDir, "test.out")
			if tt.existing != "" {
				err = os.WriteFile(filePath, []byte(tt.existing), 0644)
				require.NoError(t, err)
			}

			inout := &forinout.BufferedIO{}

			redirect, args, err := Redirect(inout, []string{tt.operator, filePath})
			require.NoError(t, err)

			if len(args) != 0 {
				t.Errorf("Expected no arguments left; got %q", args)
			}

			want := tt.test(t, redirect)

			err = redirect.Close()
			require.NoError(t, err)

			got, err := os.ReadFile(filePath)
			require.NoError(t, err)

			if !bytes.Equal(got, want) {
				t.Errorf("got %q, want %q", got, want)
			}
		})
	}
}

func testRedirectStdout(t *testing.T, redirect driven.ForInputOutput) (want []byte) {
	want = []byte("hello world\n")

	_, err := redirect.Stdout().Write(want)
	require.NoError(t, err)

	_, err = redirect.Stderr().Write([]byte("unwanted\n"))
	require.NoError(t, err)

	return want
}

func testRedirectStderr(t *testing.T, redirect driven.ForInputOutput) (want []byte) {
	want = []byte("hello world\n")

	_, err := redirect.Stderr().Write(want)
	require.NoError(t, err)

	_, err = redirect.Stdout().Write([]byte("unwanted\n"))
	require.NoError(t, err)

	return want
}

func testRedirectAppendNewFile(t *testing.T, redirect driven.ForInputOutput) (want []byte) {
	want = []byte("only line\n")

	_, err := redirect.Stdout().Write(want)
	require.NoError(t, err)

	return want
}

func testRedirectAppendExistingFile(t *testing.T, redirect driven.ForInputOutput) (want []byte) {
	want = []byte("first line\nsecond line\n")

	_, err := redirect.Stdout().Write([]byte("second line\n"))
	require.NoError(t, err)

	return want
}

func removeAll(t *testing.T, path string) {
	t.Helper()

	err := os.RemoveAll(path)
	require.NoError(t, err)
}
