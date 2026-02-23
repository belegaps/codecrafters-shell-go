package builtins

import (
	"fmt"

	"github.com/codecrafters-io/shell-starter-go/files"
	"github.com/codecrafters-io/shell-starter-go/walk"
)

func Type(env map[string]string, args []string, print PrintFn) error {
	if len(args) == 0 {
		return IllegalArgumentError
	}

	for _, arg := range args {
		err := checkType(env, arg, print)
		if err != nil {
			return err
		}
	}

	return nil
}

func checkType(env map[string]string, arg string, print PrintFn) error {
	var err error
	if _, found := Builtins[arg]; found {
		_, err = print(fmt.Sprintf("%s is a shell builtin\n", arg))
	} else {
		var pathEnv string
		if pathEnv, found = env["PATH"]; !found {
			return nil
		}

		executable, err := walk.SearchPath(pathEnv, files.IsExecutable, arg)
		if err != nil {
			return err
		}

		if executable != "" {
			_, err = print(fmt.Sprintf("%s is %s\n", arg, executable))
		} else {
			_, err = print(fmt.Sprintf("%s: not found\n", arg))
		}
	}
	return err
}
