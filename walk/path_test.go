package walk

import (
	"os"
	"path"
	"reflect"
	"strings"
	"testing"
)

func TestSearchPath(t *testing.T) {
	tests := []struct {
		name   string
		runner func(t *testing.T, tmpDir string)
	}{
		{"All present", testAllPresent},
		{"None present", testNonePresent},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir, err := os.MkdirTemp(os.TempDir(), "")
			expectNoErr(t, err)

			defer func(path string) {
				_ = os.RemoveAll(path)
			}(tmpDir)

			tt.runner(t, tmpDir)
		})
	}
}

func testAllPresent(t *testing.T, tmpDir string) {
	var searchPaths []string
	var expectedPaths []string

	subPaths := []string{"one", "two", "three"}
	for _, subPath := range subPaths {
		dirPath := path.Join(tmpDir, subPath)

		err := os.Mkdir(dirPath, 0755)
		expectNoErr(t, err)

		searchPaths = append(searchPaths, dirPath)

		filePath := path.Join(dirPath, "file")

		err = os.WriteFile(filePath, []byte("file"), 0644)
		expectNoErr(t, err)

		expectedPaths = append(expectedPaths, filePath)
	}

	var actualPaths []string
	foundFile, err := SearchPath(
		strings.Join(searchPaths, ":"),
		func(path string) (bool, error) {
			actualPaths = append(actualPaths, path)
			return false, nil
		}, "file")
	expectNoErr(t, err)

	if foundFile != "" {
		t.Errorf("expected no file found; got %q", foundFile)
	}

	if !reflect.DeepEqual(expectedPaths, actualPaths) {
		t.Errorf("actualPaths = %v, expectedPaths = %v", actualPaths, expectedPaths)
	}
}

func testNonePresent(t *testing.T, tmpDir string) {
	var searchPaths []string

	subPaths := []string{"one", "two", "three"}
	for _, subPath := range subPaths {
		dirPath := path.Join(tmpDir, subPath)

		err := os.Mkdir(dirPath, 0755)
		expectNoErr(t, err)

		searchPaths = append(searchPaths, dirPath)
	}

	_, err := SearchPath(
		strings.Join(searchPaths, ":"),
		func(path string) (bool, error) {
			_, err := os.Stat(path)
			if !os.IsNotExist(err) {
				t.Fatal("expected file not found")
			}
			return false, nil
		}, "file")
	expectNoErr(t, err)

}

func expectNoErr(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal("unexpected error:", err)
	}
}
