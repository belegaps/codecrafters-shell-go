package builtins

import (
	"fmt"
	"testing"

	"github.com/codecrafters-io/shell-starter-go/adapters/driven/forinout"
)

func TestCdExistingDirectory(t *testing.T) {
	wd := &workingDir{
		isAbsolute: true,
		isDir:      true,
		cwd:        "",
	}

	expectedPath := "/some/absolute/path"

	inout := &forinout.BufferedIO{}
	err := Cd(inout, wd, []string{expectedPath})
	expectNoErr(t, err)

	if inout.Out.Len() != 0 {
		t.Fatalf("Expected no output but got %v", string(inout.Out.Bytes()))
	}

	if wd.cwd != expectedPath {
		t.Fatalf("Expected change directory to %v but got %v", expectedPath, wd.cwd)
	}
}

func TestCdNotDirectory(t *testing.T) {
	wd := &workingDir{
		isAbsolute: true,
		isDir:      false,
	}

	path := "/not/a/directory"
	expectedOutput := fmt.Sprintf("cd: %s: No such file or directory\n", path)

	inout := &forinout.BufferedIO{}

	err := Cd(inout, wd, []string{path})
	expectErr(t, ErrExit, err)

	actualOutput := string(inout.Err.Bytes())
	if expectedOutput != actualOutput {
		t.Fatalf("Expected %q but got %q", expectedOutput, actualOutput)
	}
}

func TestCdIsDirError(t *testing.T) {
	expectedErr := fmt.Errorf("test error")

	wd := &workingDir{
		isAbsolute: true,
		isDir:      true,
		isDirErr:   expectedErr,
	}

	inout := &forinout.BufferedIO{}

	err := Cd(inout, wd, []string{"/not/a/directory"})
	expectErr(t, expectedErr, err)
}

func TestChangeDirError(t *testing.T) {
	expectedErr := fmt.Errorf("change dir error")

	wd := &workingDir{
		isAbsolute:   true,
		isDir:        true,
		isDirErr:     nil,
		changeDirErr: expectedErr,
	}

	inout := &forinout.BufferedIO{}

	err := Cd(inout, wd, []string{"/failing/directory"})
	expectErr(t, expectedErr, err)
}

func TestRelativeDir(t *testing.T) {
	wd := &workingDir{
		isAbsolute: false,
		isDir:      true,
		cwd:        "/usr",
	}

	inout := &forinout.BufferedIO{}

	err := Cd(inout, wd, []string{"./local/bin"})
	expectNoErr(t, err)

	if wd.cwd != "/usr/local/bin" {
		t.Errorf("Expected '/usr/local/bin' but got %v", wd.cwd)
	}
}

func TestHomeDir(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		expected string
	}{
		{"Home", "~", "/home/me"},
		{"Home bin dir", "~/bin", "/home/me/bin"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wd := &workingDir{
				isAbsolute: false,
				isDir:      true,
				cwd:        "/usr",
				home:       "/home/me",
			}

			inout := &forinout.BufferedIO{}

			err := Cd(inout, wd, []string{tt.path})
			expectNoErr(t, err)

			if wd.cwd != tt.expected {
				t.Errorf("Expected '%v' but got '%v'", tt.expected, wd.cwd)
			}
		})
	}
}
