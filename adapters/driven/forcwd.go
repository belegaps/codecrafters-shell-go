package driven

import (
	"os"
	"path/filepath"

	"github.com/codecrafters-io/shell-starter-go/ports/driven"
)

type OsForManagingCwd struct{}

func (_ OsForManagingCwd) IsAbs(path string) bool {
	return filepath.IsAbs(path)
}

func (_ OsForManagingCwd) IsDir(path string) (bool, error) {
	stat, err := os.Stat(path)
	if err != nil {
		return false, err
	}

	return stat.IsDir(), nil
}

func (_ OsForManagingCwd) ChangeDir(dir string) error {
	return os.Chdir(dir)
}

func (_ OsForManagingCwd) GetCwd() (string, error) {
	return os.Getwd()
}

var _ driven.ForManagingCwd = (*OsForManagingCwd)(nil)
var ForManagingCwdAdapter OsForManagingCwd
