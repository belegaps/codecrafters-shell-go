package builtins

import (
	"fmt"
	"os"

	"github.com/codecrafters-io/shell-starter-go/ports/driven"
)

func Cd(cwd driven.ForManagingCwd, print PrintFn, args []string) error {
	path := args[0]
	if !cwd.IsAbs(path) {
		return os.ErrNotExist
	}

	if dir, err := cwd.IsDir(path); !dir {
		_, _ = print(fmt.Sprintf("cd: %s: No such file or directory\n", path))
		return ErrExit
	} else if err != nil {
		return err
	}

	return cwd.ChangeDir(path)
}
