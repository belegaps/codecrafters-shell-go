package builtins

import (
	"fmt"

	"github.com/codecrafters-io/shell-starter-go/ports/driven"
)

func Pwd(inout driven.ForInputOutput, wd driven.ForManagingCwd) error {
	stdout := func(s string) (err error) {
		_, err = inout.Stdout().Write([]byte(s))
		return err
	}

	cwd, err := wd.GetCwd()
	if err != nil {
		return err
	}

	return stdout(fmt.Sprintf("%s\n", cwd))
}
