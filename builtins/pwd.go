package builtins

import (
	"fmt"

	"github.com/codecrafters-io/shell-starter-go/ports/driven"
)

func Pwd(forManagingCwd driven.ForManagingCwd, print PrintFn) error {
	cwd, err := forManagingCwd.GetCwd()
	if err != nil {
		return err
	}

	_, err = print(fmt.Sprintf("%s\n", cwd))
	return err
}
