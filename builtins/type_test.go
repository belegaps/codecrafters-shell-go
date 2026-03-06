package builtins

import (
	"fmt"
	"os"
	"path"
	"strings"
	"testing"

	"github.com/codecrafters-io/shell-starter-go/adapters/driven/forinout"
)

func TestBuiltinType(t *testing.T) {
	builtins := []string{
		"echo",
		"exit",
		"type",
		"pwd",
		"cd",
		"history",
	}

	for _, builtin := range builtins {
		t.Run(fmt.Sprintf("type %s", builtin), func(t *testing.T) {
			want := fmt.Sprintf("%s is a shell builtin\n", builtin)

			inout := &forinout.BufferedIO{}
			err := Type(inout, nil, []string{builtin})
			expectNoErr(t, err)

			got := inout.Out.String()
			if got != want {
				t.Errorf("expected output %q; got %q", want, got)
			}
		})
	}
}

func TestNonBuiltinType(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "non-builtin-type")
	expectNoErr(t, err)
	defer removeDir(t, tmpDir)

	env := mockPathEnv{tmpDir}
	want := "xyz: not found\n"

	inout := &forinout.BufferedIO{}
	err = Type(inout, env, []string{"xyz"})
	expectNoErr(t, err)

	got := inout.Err.String()
	if got != want {
		t.Errorf("expected error output %q; got %q", want, got)
	}
}

func TestExternalCommand(t *testing.T) {
	tempDir := t.TempDir()
	binDir := path.Join(tempDir, "bin")
	testCommand := path.Join(binDir, "test")

	err := os.Mkdir(binDir, 0755)
	if err == nil {
		err = os.WriteFile(testCommand, []byte("#!/bin/bash"), 0755)
	}

	if err != nil {
		t.Fatal("unable to set up test environment:", err)
	}

	env := mockPathEnv{binDir}

	want := fmt.Sprintf("test is %s\n", testCommand)

	inout := &forinout.BufferedIO{}
	err = Type(inout, env, []string{"test"})
	expectNoErr(t, err)

	got := inout.Out.String()
	if got != want {
		t.Errorf("expected output %q; got %q", want, got)
	}
}

func TestMultiPartPath(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "multi-part-path")
	expectNoErr(t, err)
	defer removeDir(t, tempDir)

	dirs := makeDirs(t, tempDir, "one", "two")

	env := mockPathEnv{strings.Join(dirs, string(os.PathListSeparator))}

	twoCommand := path.Join(dirs[1], "cmd")
	err = os.WriteFile(twoCommand, []byte("#!/bin/bash"), 0755)
	if err != nil {
		t.Fatal("unable to create file:", err)
	}

	inout := &forinout.BufferedIO{}
	err = Type(inout, env, []string{"cmd"})
	expectNoErr(t, err)

	want := fmt.Sprintf("cmd is %s\n", twoCommand)
	got := inout.Out.String()
	if got != want {
		t.Errorf("expected output %q; got %q", want, got)
	}
}

func TestMultiMatches(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "multi-part-path")
	expectNoErr(t, err)
	defer removeDir(t, tempDir)

	dirs := makeDirs(t, tempDir, "one", "two")

	env := mockPathEnv{strings.Join(dirs, ":")}

	oneCommand := path.Join(dirs[0], "cmd")
	twoCommand := path.Join(dirs[1], "cmd")

	for _, commandPath := range []string{oneCommand, twoCommand} {
		err := os.WriteFile(commandPath, []byte("#!/bin/bash"), 0755)
		if err != nil {
			t.Fatal("unable to create command file:", err)
		}
	}

	inout := &forinout.BufferedIO{}
	err = Type(inout, env, []string{"cmd"})
	expectNoErr(t, err)

	want := fmt.Sprintf("cmd is %s\n", oneCommand)
	got := inout.Out.String()

	if got != want {
		t.Errorf("expected output %q; got %q", want, got)
	}
}

func TestNotFound(t *testing.T) {
	tempDir := t.TempDir()
	oneDir := path.Join(tempDir, "one")
	twoDir := path.Join(tempDir, "two")

	for _, dir := range []string{oneDir, twoDir} {
		err := os.Mkdir(dir, 0755)
		if err != nil {
			t.Fatal("unable to set up test environment:", err)
		}
	}

	env := mockPathEnv{strings.Join([]string{oneDir, twoDir}, ":")}

	inout := &forinout.BufferedIO{}
	err := Type(inout, env, []string{"cmd"})
	expectNoErr(t, err)

	want := fmt.Sprintf("cmd: not found\n")
	got := inout.Err.String()

	if got != want {
		t.Errorf("expected error output %q; got %q", want, got)
	}
}

func makeDirs(t *testing.T, basedir string, subdirs ...string) (dirs []string) {
	t.Helper()

	for _, subdir := range subdirs {
		dir := path.Join(basedir, subdir)

		err := os.Mkdir(dir, 0755)
		if err != nil {
			t.Fatal("unable to create test directories:", err)
		}

		dirs = append(dirs, dir)
	}
	return dirs
}

func removeDir(t *testing.T, dir string) {
	t.Helper()
	err := os.RemoveAll(dir)
	expectNoErr(t, err)
}

type mockPathEnv struct {
	path string
}

func (m mockPathEnv) GetEnv(key string) string {
	if key == "PATH" {
		return m.path
	}
	return ""
}
