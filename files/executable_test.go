package files

import (
	"os"
	"path"
	"testing"
)

func TestIsExecutable(t *testing.T) {
	tests := []struct {
		name   string
		runner func(t *testing.T, tmpDir string)
	}{
		{"Executable file", testExecutableFile},
		{"Non-executable file", testNonExecutableFile},
		{"Non-existent file", testNonExistentFile},
		{"Directory", testDirectory},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			temp, err := os.MkdirTemp(os.TempDir(), "")
			expectNoError(t, err)

			defer func(path string) {
				_ = os.RemoveAll(path)
			}(temp)

			tt.runner(t, temp)
		})
	}
}

func testExecutableFile(t *testing.T, tmpDir string) {
	filePath := path.Join(tmpDir, "test.sh")

	err := os.WriteFile(filePath, []byte("#!/usr/bin/env bash"), 0755)
	expectNoError(t, err)

	executable, err := IsExecutable(filePath)
	expectNoError(t, err)

	if !executable {
		t.Errorf("executable file is not executable")
	}
}

func testNonExecutableFile(t *testing.T, tmpDir string) {
	filePath := path.Join(tmpDir, "test.txt")

	err := os.WriteFile(filePath, []byte("#!/usr/bin/env bash"), 0644)
	expectNoError(t, err)

	executable, err := IsExecutable(filePath)
	expectNoError(t, err)

	if executable {
		t.Errorf("non-executable file is recognized as executable")
	}
}

func testNonExistentFile(t *testing.T, tmpDir string) {
	filePath := path.Join(tmpDir, "test.txt")

	executable, err := IsExecutable(filePath)
	expectNoError(t, err)

	if executable {
		t.Errorf("non-existent file is recognized as executable")
	}
}

func testDirectory(t *testing.T, tmpDir string) {
	dirPath := path.Join(tmpDir, "conf.d")
	err := os.Mkdir(dirPath, 0755)
	expectNoError(t, err)

	executable, err := IsExecutable(dirPath)
	expectNoError(t, err)

	if executable {
		t.Errorf("directory is recognized as executable")
	}
}

func expectNoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
