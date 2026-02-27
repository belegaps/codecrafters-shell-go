package builtins

import "github.com/codecrafters-io/shell-starter-go/ports/driven"

type workingDir struct {
	isAbsolute   bool
	isDir        bool
	isDirErr     error
	changeDirErr error
	cwd          string
	home         string
}

func (wd *workingDir) IsAbs(_ string) bool {
	return wd.isAbsolute
}

func (wd *workingDir) GetCwd() (string, error) {
	return wd.cwd, nil
}

func (wd *workingDir) IsDir(_ string) (bool, error) {
	return wd.isDir, wd.isDirErr
}

func (wd *workingDir) ChangeDir(dir string) error {
	if wd.changeDirErr != nil {
		return wd.changeDirErr
	}

	wd.cwd = dir
	return nil
}

func (wd *workingDir) GetHomeDir() (string, error) {
	return wd.home, nil
}

var _ driven.ForManagingCwd = (*workingDir)(nil)
