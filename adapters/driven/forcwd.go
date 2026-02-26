package driven

import (
	"os"

	"github.com/codecrafters-io/shell-starter-go/ports/driven"
)

type OsForManagingCwd struct{}

func (_ OsForManagingCwd) ChangeDir(dir string) error {
	return os.ErrNotExist
}

func (_ OsForManagingCwd) GetCwd() (string, error) {
	return os.Getwd()
}

var _ driven.ForManagingCwd = (*OsForManagingCwd)(nil)
var ForManagingCwdAdapter OsForManagingCwd
