package builtins

import (
	"errors"
	"fmt"
	"os"
	"path"
	"strings"
)

func Type(env map[string]string, args []string, print PrintFn) error {
	if len(args) == 0 {
		return IllegalArgumentError
	}

	for _, arg := range args {
		var err error
		if _, found := Builtins[arg]; found {
			_, err = print(fmt.Sprintf("%s is a shell builtin\n", arg))
		} else {
			if pathEnv, found := env["PATH"]; found {
				for _, pathSegment := range strings.Split(pathEnv, ":") {
					cmd := path.Join(pathSegment, arg)

					stat, err := os.Stat(cmd)
					if err != nil {
						if errors.Is(err, os.ErrNotExist) {
							continue
						} else {
							return err
						}
					}

					if stat.Mode().Perm()&0111 == 0 {
						continue
					}

					_, err = print(fmt.Sprintf("%s is %s\n", arg, cmd))
					if err != nil {
						return err
					}

					break
				}
			}
		}

		if err != nil {
			return err
		}
	}

	return nil
}
