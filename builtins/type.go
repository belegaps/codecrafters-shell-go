package builtins

import (
	"fmt"
)

func Type(args []string, print PrintFn) error {
	if len(args) == 0 {
		return IllegalArgumentError
	}

	for _, arg := range args {
		var err error
		if _, found := Builtins[arg]; found {
			_, err = print(fmt.Sprintf("%s is a shell builtin\n", arg))
		} else {
			_, err = print(fmt.Sprintf("%s: not found\n", arg))
		}

		if err != nil {
			return err
		}
	}

	return nil
}
