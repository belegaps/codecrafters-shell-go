package builtins

import (
	"fmt"
	"testing"
)

func TestCdExistingDirectory(t *testing.T) {
	wd := &workingDir{
		isAbsolute: true,
		isDir:      true,
		cwd:        "",
	}

	expectedPath := "/some/absolute/path"

	var output []string
	err := Cd(wd, func(value string) (int, error) {
		output = append(output, value)
		return len(value), nil
	}, []string{expectedPath})
	expectNoErr(t, err)

	if len(output) != 0 {
		t.Fatalf("Expected no output but got %v", output)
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

	var output []string
	printFn := func(value string) (int, error) {
		output = append(output, value)
		return len(value), nil
	}

	err := Cd(wd, printFn, []string{"/not/a/directory"})
	expectErr(t, ErrExit, err)

	if len(output) != 1 || output[0] != expectedOutput {
		t.Fatalf("Expected %q but got %q", expectedOutput, output)
	}
}

func TestCdIsDirError(t *testing.T) {
	expectedErr := fmt.Errorf("test error")

	wd := &workingDir{
		isAbsolute: true,
		isDir:      true,
		isDirErr:   expectedErr,
	}

	printFn := func(value string) (int, error) {
		return len(value), nil
	}

	err := Cd(wd, printFn, []string{"/not/a/directory"})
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

	printFn := func(value string) (int, error) {
		return len(value), nil
	}

	err := Cd(wd, printFn, []string{"/failing/directory"})
	expectErr(t, expectedErr, err)
}

func TestRelativeDir(t *testing.T) {
	wd := &workingDir{
		isAbsolute: false,
		isDir:      true,
		cwd:        "/usr",
	}

	printFn := func(value string) (int, error) { return len(value), nil }

	err := Cd(wd, printFn, []string{"./local/bin"})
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

			printFn := func(value string) (int, error) { return len(value), nil }

			err := Cd(wd, printFn, []string{tt.path})
			expectNoErr(t, err)

			if wd.cwd != tt.expected {
				t.Errorf("Expected '%v' but got '%v'", tt.expected, wd.cwd)
			}
		})
	}
}
