package test

import (
	"errors"
	"path/filepath"

	"github.com/codecrafters-io/shell-starter-go/ports/driven"
)

type MockForManagingCwd struct {
	Cwd string
}

func (wd *MockForManagingCwd) IsAbs(path string) bool {
	return filepath.IsAbs(path)
}

func (wd *MockForManagingCwd) GetCwd() (string, error) {
	return wd.Cwd, nil
}

func (wd *MockForManagingCwd) IsDir(_ string) (bool, error) {
	return false, errors.New("not implemented in test adapter")
}

func (wd *MockForManagingCwd) ChangeDir(path string) error {
	wd.Cwd = path
	return nil
}

func (wd *MockForManagingCwd) GetHomeDir() (string, error) {
	return "", errors.New("not implemented in test adapter")
}

var _ driven.ForManagingCwd = (*MockForManagingCwd)(nil)
